// result.go — M5 command result ingestion (TASK-054).
// The vehicle publishes an execution result on
// aegisdrive/v1/vehicles/{id}/commands/result; this module ingests it
// (Inbox dedup → envelope verify → authority HISTORICAL → cloud_commands
// ACKED/FAILED).
package command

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

// ResultPayload is the command execution result body.
type ResultPayload struct {
	CommandID string `json:"command_id"`
	Success   bool   `json:"success"`
	Reason    string `json:"reason,omitempty"`
}

// ResultIngestor handles commands/result messages.
type ResultIngestor struct {
	db      *sql.DB
	inbox   *inbox.Inbox
	engine  *authority.Engine
	timeout time.Duration
}

// NewResultIngestor builds the result ingestor.
func NewResultIngestor(db *sql.DB, ib *inbox.Inbox, engine *authority.Engine) (*ResultIngestor, error) {
	if db == nil {
		return nil, errors.New("command result: nil db")
	}
	return &ResultIngestor{db: db, inbox: ib, engine: engine, timeout: 10 * time.Second}, nil
}

// Ingest processes one result envelope. Returns (processed bool, decisionCode).
func (r *ResultIngestor) Ingest(ctx context.Context, env *envelope.SignedEnvelopeV1, topic string) (bool, authority.DecisionCode, error) {
	// inbox dedup
	err := r.inbox.Insert(ctx, inbox.Message{
		MessageID: env.MessageID, Topic: topic, VehicleID: env.VehicleID,
		MessageType: env.MessageType, Payload: env.Payload, PayloadHash: env.PayloadDigest,
	})
	if errors.Is(err, inbox.ErrDuplicate) {
		return false, "", nil // duplicate result — already processed
	}
	if err != nil {
		return false, "", fmt.Errorf("result inbox: %w", err)
	}

	// envelope + authority (HISTORICAL evidence-class result)
	if err := r.engine.VerifySignature(ctx, env); err != nil {
		_ = r.inbox.MarkRejected(ctx, env.MessageID, string(authority.CodeDenyKERIInvalid))
		return false, authority.CodeDenyKERIInvalid, nil
	}
	decision := r.engine.FastPathAuthorize(ctx, authority.AuthorizationContext{
		SubjectID: env.Issuer.SubjectID, VehicleID: env.VehicleID, AID: env.Issuer.AID,
		Action: "record.command_result", Resource: "vehicle:" + env.VehicleID,
		CapabilityID: env.Authority.CapabilityID, MessageID: env.MessageID,
		Transport: "mqtt", AuthorityMode: string(envelope.ModeHistorical), Topic: topic,
	})
	if !decision.Allowed {
		_ = r.inbox.MarkRejected(ctx, env.MessageID, string(decision.Code))
		return false, decision.Code, nil
	}
	_ = r.inbox.MarkDecision(ctx, env.MessageID, string(decision.Code))

	// parse result payload
	var res ResultPayload
	if err := json.Unmarshal(env.Payload, &res); err != nil {
		_ = r.inbox.MarkRejected(ctx, env.MessageID, string(authority.CodeDenyKERIInvalid))
		return false, authority.CodeDenyKERIInvalid, fmt.Errorf("result payload: %w", err)
	}
	if res.CommandID == "" {
		_ = r.inbox.MarkRejected(ctx, env.MessageID, string(authority.CodeDenyCapabilityInvalid))
		return false, authority.CodeDenyCapabilityInvalid, errors.New("result missing command_id")
	}

	// update cloud_commands (ACKED on success, FAILED on failure)
	status := StatusAcked
	if !res.Success {
		status = StatusFailed
	}
	ackData, _ := json.Marshal(res)
	if err := r.recordResult(ctx, res.CommandID, status, ackData); err != nil {
		_ = r.inbox.MarkRejected(ctx, env.MessageID, string(authority.CodeErrorAuthorityUnavail))
		return false, authority.CodeErrorAuthorityUnavail, err
	}
	_ = r.inbox.MarkProcessed(ctx, env.MessageID)
	return true, authority.CodeAuthorized, nil
}

// recordResult marks the command ACKED (success) or FAILED (execution failure).
func (r *ResultIngestor) recordResult(ctx context.Context, commandID, status string, ackData []byte) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	_, err := r.db.ExecContext(ctx, `
UPDATE cloud_commands SET status = ?, ack_received = 1, ack_data = ?, acked_at = NOW(), updated_at = NOW()
WHERE command_id = ? AND status = ?
`, status, ackData, commandID, StatusDelivered)
	return err
}
