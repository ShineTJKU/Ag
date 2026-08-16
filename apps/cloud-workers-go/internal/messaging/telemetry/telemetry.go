// Package telemetry implements the MQTT telemetry fast path (TASK-053 M4).
// Chain: MQTT → Inbox dedup → envelope verify + Authority (FAST path:
// identity binding + signature + cached/projected authority — NOT the full
// 11-step sequence, ADR-017 §决策 5) → ingest to telemetry_summaries /
// gateways.last_seen_at (reusing existing table semantics; the Redis-stream
// worker is untouched — M4 adds a parallel MQTT channel).
package telemetry

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"aegisdrive/cloud-workers-go/internal/authority"
	"aegisdrive/cloud-workers-go/internal/messaging/envelope"
	"aegisdrive/cloud-workers-go/internal/messaging/inbox"
)

// Ingestor is the fast-path telemetry handler.
type Ingestor struct {
	db      *sql.DB
	inbox   *inbox.Inbox
	engine  *authority.Engine
	timeout time.Duration
}

// NewIngestor builds the telemetry ingestor.
func NewIngestor(db *sql.DB, ib *inbox.Inbox, engine *authority.Engine) (*Ingestor, error) {
	if db == nil {
		return nil, errors.New("telemetry: nil db")
	}
	return &Ingestor{db: db, inbox: ib, engine: engine, timeout: 10 * time.Second}, nil
}

// Ingest processes one telemetry envelope:
//  1. Inbox insert (message_id dedup) — duplicate → skip (no re-ingest)
//  2. envelope.VerifySignature (KERI provider) + payload digest
//  3. fast-path authority: binding + governance (cached/projected)
//  4. ingest: upsert telemetry_summaries + touch gateways.last_seen_at
//
// Returns (ingested bool, decision authority.DecisionCode, err).
func (in *Ingestor) Ingest(ctx context.Context, env *envelope.SignedEnvelopeV1, topic string) (bool, authority.DecisionCode, error) {
	// 1. inbox dedup
	err := in.inbox.Insert(ctx, inbox.Message{
		MessageID:   env.MessageID,
		Topic:       topic,
		VehicleID:   env.VehicleID,
		MessageType: env.MessageType,
		Payload:     env.Payload,
		PayloadHash: env.PayloadDigest,
	})
	if errors.Is(err, inbox.ErrDuplicate) {
		return false, "", nil // QoS1 redelivery — already received, skip
	}
	if err != nil {
		return false, "", fmt.Errorf("telemetry inbox: %w", err)
	}

	// 2. signature (KERI provider resolves the control key)
	if err := in.engine.VerifySignature(ctx, env); err != nil {
		_ = in.inbox.MarkRejected(ctx, env.MessageID, string(authority.CodeDenyKERIInvalid))
		return false, authority.CodeDenyKERIInvalid, nil
	}

	// 3. fast-path authority: binding + governance projected state only.
	// Telemetry is HISTORICAL (evidence-like) — no stale-key / epoch checks.
	decision := in.engine.FastPathAuthorize(ctx, authority.AuthorizationContext{
		SubjectID:     env.Issuer.SubjectID,
		VehicleID:     env.VehicleID,
		AID:           env.Issuer.AID,
		Action:        "ingest.telemetry",
		Resource:      "vehicle:" + env.VehicleID,
		CapabilityID:  env.Authority.CapabilityID,
		MessageID:     env.MessageID,
		Transport:     "mqtt",
		AuthorityMode: string(envelope.ModeHistorical),
		Topic:         topic,
	})
	if !decision.Allowed {
		_ = in.inbox.MarkRejected(ctx, env.MessageID, string(decision.Code))
		return false, decision.Code, nil
	}
	_ = in.inbox.MarkDecision(ctx, env.MessageID, string(decision.Code))

	// 4. ingest
	if err := in.ingest(ctx, env); err != nil {
		_ = in.inbox.MarkRejected(ctx, env.MessageID, string(authority.CodeErrorAuthorityUnavail))
		return false, authority.CodeErrorAuthorityUnavail, err
	}
	_ = in.inbox.MarkProcessed(ctx, env.MessageID)
	return true, authority.CodeAuthorized, nil
}

// ingest upserts telemetry_summaries and touches gateways.last_seen_at.
// The M4 channel writes low-frequency aggregated rows (same semantics as the
// existing worker): one summary per vehicle per day.
func (in *Ingestor) ingest(ctx context.Context, env *envelope.SignedEnvelopeV1) error {
	ctx, cancel := context.WithTimeout(ctx, in.timeout)
	defer cancel()
	day := time.Now().UTC().Format("2006-01-02")

	// telemetry_summaries upsert (idempotent on vehicle+day)
	if _, err := in.db.ExecContext(ctx, `
INSERT INTO telemetry_summaries (vehicle_id, summary_date, message_count, updated_at)
VALUES (?, ?, 1, NOW())
ON DUPLICATE KEY UPDATE message_count = message_count + 1, updated_at = NOW()
`, env.VehicleID, day); err != nil {
		return fmt.Errorf("telemetry summary: %w", err)
	}
	// gateways.last_seen_at touch (dedup: only when stale > 60s)
	if _, err := in.db.ExecContext(ctx, `
UPDATE gateways g
JOIN vehicle_gateway_bindings b ON b.vehicle_id = ? AND b.gateway_id = g.gateway_id
SET g.last_seen_at = NOW()
WHERE g.last_seen_at IS NULL OR g.last_seen_at < DATE_SUB(NOW(), INTERVAL 60 SECOND)
`, env.VehicleID); err != nil {
		return fmt.Errorf("gateway last_seen: %w", err)
	}
	return nil
}
