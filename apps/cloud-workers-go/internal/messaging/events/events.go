// Package events implements the M7 risk/security/v2x event ingestion over
// the MQTT messaging platform (TASK-056). Vehicles publish risk/security
// events and V2X evidence metadata; the ingestors validate envelopes
// (Inbox dedup + signature + FastPathAuthorize HISTORICAL) and persist to
// dedicated tables. Large evidence blobs go over HTTPS (payload_ref) — MQTT
// carries metadata only.
package events

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"aegisdrive/cloud-workers-go/internal/authority"
	"aegisdrive/cloud-workers-go/internal/messaging/envelope"
	"aegisdrive/cloud-workers-go/internal/messaging/inbox"
)

// RiskEvent is the risk/security event body.
type RiskEvent struct {
	EventID   string `json:"event_id"`
	EventType string `json:"event_type"`
	Severity  string `json:"severity"`
}

// V2XEvidenceMeta is the V2X evidence metadata body (blob over HTTPS).
type V2XEvidenceMeta struct {
	EvidenceID   string `json:"evidence_id"`
	PayloadRef   string `json:"payload_ref"`
	PayloadDigest string `json:"payload_digest"`
}

// Ingestor handles risk/security/v2x event messages.
type Ingestor struct {
	db      *sql.DB
	inbox   *inbox.Inbox
	engine  *authority.Engine
	timeout time.Duration
}

// NewIngestor builds the events ingestor.
func NewIngestor(db *sql.DB, ib *inbox.Inbox, engine *authority.Engine) (*Ingestor, error) {
	if db == nil {
		return nil, errors.New("events: nil db")
	}
	return &Ingestor{db: db, inbox: ib, engine: engine, timeout: 10 * time.Second}, nil
}

// EnsureSchema creates the events tables if absent.
func (in *Ingestor) EnsureSchema(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, in.timeout)
	defer cancel()
	for _, ddl := range []string{
		`CREATE TABLE IF NOT EXISTS risk_events (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			vehicle_id VARCHAR(64) NOT NULL,
			event_id VARCHAR(64) NOT NULL UNIQUE,
			event_type VARCHAR(64) NOT NULL,
			severity VARCHAR(16) NOT NULL DEFAULT '',
			payload_digest VARCHAR(64) NOT NULL DEFAULT '',
			received_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB`,
		`CREATE TABLE IF NOT EXISTS security_events (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			vehicle_id VARCHAR(64) NOT NULL,
			event_id VARCHAR(64) NOT NULL UNIQUE,
			event_type VARCHAR(64) NOT NULL,
			severity VARCHAR(16) NOT NULL DEFAULT '',
			payload_digest VARCHAR(64) NOT NULL DEFAULT '',
			received_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB`,
		`CREATE TABLE IF NOT EXISTS v2x_evidence_metadata (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			vehicle_id VARCHAR(64) NOT NULL,
			evidence_id VARCHAR(64) NOT NULL UNIQUE,
			payload_ref VARCHAR(512) NOT NULL DEFAULT '',
			payload_digest VARCHAR(64) NOT NULL DEFAULT '',
			received_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB`,
	} {
		if _, err := in.db.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("events schema: %w", err)
		}
	}
	return nil
}

// verifyEnvelope does the shared dedup + signature + fast-path authz.
func (in *Ingestor) verifyEnvelope(ctx context.Context, env *envelope.SignedEnvelopeV1, topic string, action string) (authority.DecisionCode, bool, error) {
	err := in.inbox.Insert(ctx, inbox.Message{
		MessageID: env.MessageID, Topic: topic, VehicleID: env.VehicleID,
		MessageType: env.MessageType, Payload: env.Payload, PayloadHash: env.PayloadDigest,
	})
	if errors.Is(err, inbox.ErrDuplicate) {
		return "", false, nil // duplicate — already received
	}
	if err != nil {
		return "", false, fmt.Errorf("events inbox: %w", err)
	}
	if err := in.engine.VerifySignature(ctx, env); err != nil {
		_ = in.inbox.MarkRejected(ctx, env.MessageID, string(authority.CodeDenyKERIInvalid))
		return authority.CodeDenyKERIInvalid, false, nil
	}
	decision := in.engine.FastPathAuthorize(ctx, authority.AuthorizationContext{
		SubjectID: env.Issuer.SubjectID, VehicleID: env.VehicleID, AID: env.Issuer.AID,
		Action: action, Resource: "vehicle:" + env.VehicleID,
		CapabilityID: env.Authority.CapabilityID, MessageID: env.MessageID,
		Transport: "mqtt", AuthorityMode: string(envelope.ModeHistorical), Topic: topic,
	})
	if !decision.Allowed {
		_ = in.inbox.MarkRejected(ctx, env.MessageID, string(decision.Code))
		return decision.Code, false, nil
	}
	_ = in.inbox.MarkDecision(ctx, env.MessageID, string(decision.Code))
	return "", true, nil
}

// IngestRisk processes a risk or security event.
func (in *Ingestor) IngestRisk(ctx context.Context, env *envelope.SignedEnvelopeV1, topic, table string) (bool, authority.DecisionCode, error) {
	code, ok, err := in.verifyEnvelope(ctx, env, topic, "ingest.risk_event")
	if err != nil || !ok {
		return ok, code, err
	}
	var ev RiskEvent
	if err := json.Unmarshal(env.Payload, &ev); err != nil {
		return false, authority.CodeDenyKERIInvalid, err
	}
	ctx2, cancel := context.WithTimeout(ctx, in.timeout)
	defer cancel()
	if _, err := in.db.ExecContext(ctx2, `
INSERT INTO `+table+` (vehicle_id, event_id, event_type, severity, payload_digest)
VALUES (?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE event_id = event_id
`, env.VehicleID, ev.EventID, ev.EventType, ev.Severity, env.PayloadDigest); err != nil {
		return false, authority.CodeErrorAuthorityUnavail, fmt.Errorf("events insert: %w", err)
	}
	_ = in.inbox.MarkProcessed(ctx, env.MessageID)
	return true, authority.CodeAuthorized, nil
}

// IngestV2X processes a V2X evidence metadata message.
func (in *Ingestor) IngestV2X(ctx context.Context, env *envelope.SignedEnvelopeV1, topic string) (bool, authority.DecisionCode, error) {
	code, ok, err := in.verifyEnvelope(ctx, env, topic, "ingest.v2x_evidence")
	if err != nil || !ok {
		return ok, code, err
	}
	var m V2XEvidenceMeta
	if err := json.Unmarshal(env.Payload, &m); err != nil {
		return false, authority.CodeDenyKERIInvalid, err
	}
	ctx2, cancel := context.WithTimeout(ctx, in.timeout)
	defer cancel()
	if _, err := in.db.ExecContext(ctx2, `
INSERT INTO v2x_evidence_metadata (vehicle_id, evidence_id, payload_ref, payload_digest)
VALUES (?, ?, ?, ?)
ON DUPLICATE KEY UPDATE evidence_id = evidence_id
`, env.VehicleID, m.EvidenceID, m.PayloadRef, m.PayloadDigest); err != nil {
		return false, authority.CodeErrorAuthorityUnavail, fmt.Errorf("v2x insert: %w", err)
	}
	_ = in.inbox.MarkProcessed(ctx, env.MessageID)
	return true, authority.CodeAuthorized, nil
}
