package v2x

// V2X worker consumes V2X decision events from the vehicle.v2x.decision Redis
// Stream, evaluates the trust policy (a Go reimplementation of the Python
// aegisdrive_v2x.reputation module), updates the entity reputation table,
// generates TrustEvent records, and inserts Evidence events with
// anchor_status='UPLOADED' so the existing evidence-worker batching loop picks
// them up for merkle batching and on-chain anchoring.
//
// State machine for v2x_events rows:
//
//	CLAIMING → PROCESSING → PROCESSED   (terminal, success)
//	    ↓         ↓
//	RETRYABLE_FAILED → PROCESSING       (retry with exponential backoff)
//	    ↓
//	FAILED                              (max retries exceeded)
//
// CLAIMING is the initial state when a stream message is enqueued into the DB.
// PROCESSING is a transient claim state. recoverStuck resets rows stuck in
// PROCESSING for more than 5 minutes back to CLAIMING so they can be reclaimed.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/cloud-workers-go/internal/bus"
	"aegisdrive/cloud-workers-go/internal/config"
)

// Reputation model constants — must match packages/v2x/aegisdrive_v2x/reputation.py.
const (
	InitialScore = 50.0
	MaxScore     = 100.0
	MinScore     = 0.0

	PositiveDelta       = 0.5
	LightNegativeDelta  = -2.0
	SevereNegativeDelta = -15.0
	UnknownDelta        = -0.1

	// Consecutive v2x_rejected thresholds.
	ConsecutiveRejectedMonitoringThreshold = 3 // extra -2.0
	ConsecutiveRejectedLimitedThreshold    = 5 // extra -5.0
)

// Service status values.
const (
	StatusActive               = "ACTIVE"
	StatusActiveWithMonitoring = "ACTIVE_WITH_MONITORING"
	StatusLimited              = "LIMITED"
	StatusIsolated             = "ISOLATED"
	StatusBanned               = "BANNED"
)

// v2xAuthority is the canonical V2X reputation evaluation port (AuthorityRuntime).
// Worker evaluation functions delegate here instead of re-implementing the
// score/delta bands (DEG-1 elimination). Stateless and safe for reuse.
var v2xAuthority = authorityruntime.NewV2XAdapter()

// V2X event row states.
const (
	StateClaiming        = "CLAIMING"
	StateProcessing      = "PROCESSING"
	StateProcessed       = "PROCESSED"
	StateRetryableFailed = "RETRYABLE_FAILED"
	StateFailed          = "FAILED"
)

// TrustEvent represents a trust-state transition record.
type TrustEvent struct {
	EventID             string                 `json:"event_id"`
	EntityID            string                 `json:"entity_id"`
	EventType           string                 `json:"event_type"`
	ScoreDelta          float64                `json:"score_delta"`
	ScoreBefore         float64                `json:"score_before"`
	ScoreAfter          float64                `json:"score_after"`
	ServiceStatusBefore string                 `json:"service_status_before"`
	ServiceStatusAfter  string                 `json:"service_status_after"`
	ReasonCode          string                 `json:"reason_code"`
	Reason              string                 `json:"reason"`
	Timestamp           float64                `json:"timestamp"`
	Metadata            map[string]interface{} `json:"metadata"`
}

// ToEvidencePayload converts the TrustEvent into the payload stored inside
// evidence_events.data (mirrors TrustEvent.to_evidence_payload in Python).
// The payload includes the structured reason_code so downstream consumers
// (frontend, audit) do not need to parse free-text reason.
func (t *TrustEvent) ToEvidencePayload() map[string]interface{} {
	riskLevel := "MEDIUM"
	if t.ScoreDelta < -10 {
		riskLevel = "HIGH"
	}
	return map[string]interface{}{
		"event_type":            "V2X_TRUST_EVENT",
		"entity_id":             t.EntityID,
		"trust_event_id":        t.EventID,
		"trust_event_type":      t.EventType,
		"score_delta":           t.ScoreDelta,
		"score_before":          t.ScoreBefore,
		"score_after":           t.ScoreAfter,
		"service_status_before": t.ServiceStatusBefore,
		"service_status_after":  t.ServiceStatusAfter,
		"reason_code":           t.ReasonCode,
		"reason":                t.Reason,
		"timestamp":             t.Timestamp,
		"metadata":              t.Metadata,
		"risk_level":            riskLevel,
	}
}

// V2XConfig configures the V2X worker.
type V2XConfig struct {
	Stream           string
	Group            string
	Consumer         string
	DeadLetterStream string
	BatchSize        int
	BlockTimeout     time.Duration
	MaxRetries       int
	PollInterval     time.Duration
	Once             bool
	// AuthenticityRequired (RM2-12C RM1-C1, fail-closed policy):
	// when true, evaluateTrustInTx REQUIRES a wired AuthenticityGateChain.
	// A nil chain is a PRODUCTION CONFIGURATION ERROR (CHAIN_NOT_CONFIGURED)
	// — never a silent fallback to the reputation-only path. This is the
	// explicit distinction demanded by the remediation:
	//   CHAIN_NOT_CONFIGURED        != EVENT_HAS_INSUFFICIENT_DATA
	//   (config error -> fail)        (legal business state -> fail-closed
	//                                  assessment inside the chain)
	AuthenticityRequired bool
}

// NewV2XConfig builds a V2XConfig from the application Config.
func NewV2XConfig(cfg config.Config) V2XConfig {
	maxRetries := cfg.V2XMaxRetries
	if maxRetries <= 0 {
		maxRetries = 5
	}
	return V2XConfig{
		Stream:               cfg.V2XStream,
		Group:                cfg.V2XGroup,
		Consumer:             cfg.V2XConsumer,
		DeadLetterStream:     cfg.V2XDeadLetterStream,
		BatchSize:            cfg.BatchSize,
		BlockTimeout:         cfg.BlockTimeout,
		MaxRetries:           maxRetries,
		PollInterval:         cfg.PollInterval,
		Once:                 cfg.Once,
		AuthenticityRequired: cfg.V2XAuthenticityRequired,
	}
}

// Worker consumes V2X events from the Redis Stream, persists them into the
// v2x_events table, and drives them through the trust-evaluation pipeline.
type Worker struct {
	cfg         V2XConfig
	bus         bus.MessageBus
	db          *sql.DB
	log         *log.Logger
	workerID    string
	trustPolicy *TrustPolicy
	authenticity *AuthenticityGateChain // RM2-12C production chain (D1)
}

// NewWorker creates a V2X worker wired to the given bus and database.
func NewWorker(cfg V2XConfig, messageBus bus.MessageBus, db *sql.DB, workerID string, logger *log.Logger) *Worker {
	if logger == nil {
		logger = log.Default()
	}
	if workerID == "" {
		workerID = "v2x-worker"
	}
	// P0-4: The production path MUST call TrustPolicy.Evaluate and use
	// CandidatePool.Vote for BFT quorum decisions. The pool is in-memory;
	// a worker restart loses pending candidates, which is acceptable because
	// BFT quorum is re-established by subsequent votes.
	pool := NewCandidatePool(DefaultCandidatePoolConfig())
	policy := NewTrustPolicy(pool)
	return &Worker{cfg: cfg, bus: messageBus, db: db, log: logger, workerID: workerID, trustPolicy: policy}
}

// TrustPolicy returns the worker's trust policy (for testing).
func (w *Worker) TrustPolicy() *TrustPolicy { return w.trustPolicy }

// Run is the main worker loop. It ensures the consumer group exists, then
// repeatedly recovers stuck rows, processes due retryable rows, and consumes
// new stream messages until the context is cancelled.
func (w *Worker) Run(ctx context.Context) error {
	// RM2-12C RM1-C1 fail-fast: when the production configuration requires
	// the authenticity chain (V2X_AUTHENTICITY_REQUIRED=true, the default),
	// a missing chain is a CONFIGURATION ERROR — the worker refuses to start
	// rather than silently running the reputation-only path. Startup FAIL is
	// the explicit CHAIN_NOT_CONFIGURED signal (distinct from
	// EVENT_HAS_INSUFFICIENT_DATA, which is a legal business state handled
	// inside the chain).
	if w.cfg.AuthenticityRequired && w.authenticity == nil {
		return fmt.Errorf("v2x-worker: RM2-12C authenticity chain not configured (CHAIN_NOT_CONFIGURED, startup FAIL; set V2X_AUTHENTICITY_REQUIRED=false only in test harnesses)")
	}
	if err := w.bus.EnsureGroup(ctx, w.cfg.Stream, w.cfg.Group); err != nil {
		return fmt.Errorf("ensure consumer group: %w", err)
	}
	w.log.Printf("v2x-worker starting worker_id=%s stream=%s group=%s consumer=%s dead_letter=%s",
		w.workerID, w.cfg.Stream, w.cfg.Group, w.cfg.Consumer, w.cfg.DeadLetterStream)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := w.recoverStuck(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("v2x-worker recover_stuck_error=%v", err)
		}
		if err := w.processRetryable(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("v2x-worker retryable_error=%v", err)
		}
		if err := w.ProcessBatch(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("v2x-worker batch_error=%v", err)
		}
		if w.cfg.Once {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.cfg.PollInterval):
		}
	}
}

// ProcessBatch consumes a batch of stream messages, enqueues each into the
// v2x_events table (idempotent via event_id UNIQUE), and ACKs the stream
// message. The DB state machine owns retry semantics, so the stream message is
// always ACKed once it is safely persisted — matching the evidence-ingest
// pattern. Messages that cannot even be parsed/enqueued are routed to the
// dead-letter stream.
func (w *Worker) ProcessBatch(ctx context.Context) error {
	messages, err := w.bus.Consume(ctx, w.cfg.Stream, w.cfg.Group, w.cfg.Consumer, w.cfg.BatchSize, w.cfg.BlockTimeout)
	if err != nil {
		return err
	}
	for _, msg := range messages {
		if err := w.enqueueAndProcess(ctx, msg); err != nil {
			w.log.Printf("v2x-worker message_id=%s stream_id=%s rejected=%v",
				msg.Fields["message_id"], msg.ID, err)
			if dlqErr := w.bus.DeadLetter(ctx, w.cfg.DeadLetterStream, msg, err.Error()); dlqErr != nil {
				return fmt.Errorf("dead-letter %s: %w", msg.ID, dlqErr)
			}
		}
		if err := w.bus.Ack(ctx, w.cfg.Stream, w.cfg.Group, msg.ID); err != nil {
			return fmt.Errorf("ack %s: %w", msg.ID, err)
		}
	}
	return nil
}

// enqueueAndProcess parses a stream message, persists the V2X event row, and
// immediately attempts to process it. If processing fails with a retryable
// error the row is left in RETRYABLE_FAILED state for later retry; if the
// failure is non-retryable (e.g. schema error) the error is returned so the
// caller routes the message to the dead-letter stream.
func (w *Worker) enqueueAndProcess(ctx context.Context, msg bus.Message) error {
	event, err := parseV2XEvent(msg)
	if err != nil {
		return fmt.Errorf("parse: %w", err)
	}
	if err := w.insertV2XEvent(ctx, event); err != nil {
		return fmt.Errorf("enqueue: %w", err)
	}
	if err := w.processEvent(ctx, event.EventID); err != nil {
		// Processing failures are recorded inside processEvent as
		// RETRYABLE_FAILED/FAILED; they are not dead-lettered here because
		// the row is already persisted and will be retried from the DB.
		w.log.Printf("v2x-worker event_id=%s processing_failed=%v", event.EventID, err)
	}
	return nil
}

// processRetryable claims and processes rows in CLAIMING state or
// RETRYABLE_FAILED rows whose next_retry_at has come due.
func (w *Worker) processRetryable(ctx context.Context) error {
	limit := w.cfg.BatchSize
	if limit <= 0 {
		limit = 16
	}
	rows, err := w.db.QueryContext(ctx, `
SELECT event_id FROM v2x_events
WHERE status = 'CLAIMING'
   OR (status = 'RETRYABLE_FAILED' AND (next_retry_at IS NULL OR next_retry_at <= NOW()))
ORDER BY id ASC
LIMIT ?
`, limit)
	if err != nil {
		return err
	}
	defer rows.Close()
	var eventIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		eventIDs = append(eventIDs, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range eventIDs {
		if err := w.processEvent(ctx, id); err != nil {
			w.log.Printf("v2x-worker event_id=%s retry_processing_failed=%v", id, err)
		}
	}
	return nil
}

// recoverStuck resets rows left in PROCESSING for more than 5 minutes (crashed
// / lost worker) back to CLAIMING so they can be reclaimed.
func (w *Worker) recoverStuck(ctx context.Context) error {
	result, err := w.db.ExecContext(ctx, `
UPDATE v2x_events
SET status = 'CLAIMING', worker_id = '', updated_at = NOW()
WHERE status = 'PROCESSING' AND updated_at < NOW() - INTERVAL 5 MINUTE
`)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n > 0 {
		w.log.Printf("v2x-worker recovered_stuck count=%d", n)
	}
	return nil
}

// v2xEvent is the parsed representation of a stream message.
type v2xEvent struct {
	EventID   string `json:"event_id"`
	SourceID  string `json:"source_id"`
	EventType string `json:"event_type"`
	VehicleID string `json:"vehicle_id"`
	GatewayID string `json:"gateway_id"`
	Payload   string `json:"payload"`
}

// parseV2XEvent extracts a v2xEvent from a stream message. Two wire shapes are
// supported, matching the evidence-ingest worker:
//  1. A `body` field containing the v2xEvent JSON directly.
//  2. An `envelope` field containing the vehicle-ingress Envelope JSON whose
//     nested payload carries the event-specific fields.
func parseV2XEvent(msg bus.Message) (v2xEvent, error) {
	var ev v2xEvent
	if body := msg.Fields["body"]; body != "" {
		if err := json.Unmarshal([]byte(body), &ev); err != nil {
			return ev, fmt.Errorf("decode body: %w", err)
		}
	} else if envelopeJSON := msg.Fields["envelope"]; envelopeJSON != "" {
		var env ingressEnvelope
		if err := json.Unmarshal([]byte(envelopeJSON), &env); err != nil {
			return ev, fmt.Errorf("decode envelope: %w", err)
		}
		if len(env.Payload) > 0 {
			if err := json.Unmarshal(env.Payload, &ev); err != nil {
				return ev, fmt.Errorf("decode envelope payload: %w", err)
			}
		}
		// P0-1: Defense-in-depth identity binding. vehicle-ingress already
		// verifies envelope-vs-payload identity at ingress, but the `body`
		// wire shape bypasses that check. When the envelope shape is used,
		// we re-verify here so that a forged payload (e.g. source_id of
		// another vehicle) is rejected before it reaches evaluateTrust and
		// pollutes v2x_reputation.
		if ev.VehicleID != "" && ev.VehicleID != env.VehicleID {
			return ev, fmt.Errorf("payload vehicle_id (%s) does not match envelope (%s)", ev.VehicleID, env.VehicleID)
		}
		if ev.GatewayID != "" && ev.GatewayID != env.GatewayID {
			return ev, fmt.Errorf("payload gateway_id (%s) does not match envelope (%s)", ev.GatewayID, env.GatewayID)
		}
		if ev.SourceID != "" && ev.SourceID != env.VehicleID {
			return ev, fmt.Errorf("payload source_id (%s) does not match envelope vehicle (%s)", ev.SourceID, env.VehicleID)
		}
		if ev.VehicleID == "" {
			ev.VehicleID = env.VehicleID
		}
		if ev.GatewayID == "" {
			ev.GatewayID = env.GatewayID
		}
		if ev.EventType == "" {
			ev.EventType = env.EventType
		}
		ev.Payload = string(env.Payload)
	} else {
		return ev, fmt.Errorf("empty body: message has no body or envelope field")
	}
	if ev.EventID == "" {
		return ev, fmt.Errorf("event_id is required")
	}
	if ev.SourceID == "" {
		return ev, fmt.Errorf("source_id is required")
	}
	if ev.EventType == "" {
		return ev, fmt.Errorf("event_type is required")
	}
	return ev, nil
}

// ingressEnvelope is a minimal decode of the vehicle-ingress wire envelope.
type ingressEnvelope struct {
	EnvelopeVersion string          `json:"envelope_version"`
	VehicleID       string          `json:"vehicle_id"`
	GatewayID       string          `json:"gateway_id"`
	Seq             int64           `json:"seq"`
	Timestamp       int64           `json:"timestamp"`
	EventType       string          `json:"event_type"`
	PayloadHash     string          `json:"payload_hash"`
	Signature       string          `json:"signature"`
	Payload         json.RawMessage `json:"payload"`
}

// insertV2XEvent persists a V2X event row in CLAIMING state. Idempotent via
// INSERT ... ON DUPLICATE KEY UPDATE against the unique event_id index.
func (w *Worker) insertV2XEvent(ctx context.Context, ev v2xEvent) error {
	_, err := w.db.ExecContext(ctx, `
INSERT INTO v2x_events
  (event_id, source_id, event_type, vehicle_id, gateway_id, payload, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, 'CLAIMING', NOW(), NOW())
ON DUPLICATE KEY UPDATE event_id = event_id`,
		ev.EventID, ev.SourceID, ev.EventType, ev.VehicleID, ev.GatewayID, nullableString(ev.Payload))
	return err
}

// processEvent atomically claims a row (CLAIMING/RETRYABLE_FAILED →
// PROCESSING), evaluates trust, updates reputation, inserts evidence, and
// marks the row PROCESSED. On failure the row is transitioned to
// RETRYABLE_FAILED (with exponential backoff) or FAILED after max retries.
func (w *Worker) processEvent(ctx context.Context, eventID string) error {
	event, err := w.claimEvent(ctx, eventID)
	if err != nil {
		return err
	}
	if event == nil {
		// Already claimed/processed by another worker.
		return nil
	}
	if err := w.handleEvent(ctx, event); err != nil {
		return w.recordRetryableFailure(ctx, eventID, err)
	}
	return nil
}

// SetAuthenticityGateChain wires the RM2-12C production authenticity chain
// (D1). The production binary (cmd/v2x-worker/main.go) MUST call this before
// Run — the composition root is the only legitimate wiring point. When
// V2XConfig.AuthenticityRequired is true (production default), a missing
// chain is CHAIN_NOT_CONFIGURED: Run fails at startup and every event fails
// closed; there is no silent reputation-only fallback. Legacy events without
// location data remain explicitly handled inside the chain (FR-14).
func (w *Worker) SetAuthenticityGateChain(c *AuthenticityGateChain) {
	w.authenticity = c
}

// claimedEvent is a v2x_events row that has been claimed for processing.
type claimedEvent struct {
	EventID   string
	SourceID  string
	EventType string
	VehicleID string
	GatewayID string
	Payload   string
}

// claimEvent atomically transitions a row to PROCESSING for this worker.
func (w *Worker) claimEvent(ctx context.Context, eventID string) (*claimedEvent, error) {
	tx, err := w.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
UPDATE v2x_events
SET status = 'PROCESSING', worker_id = ?, updated_at = NOW()
WHERE event_id = ? AND status IN ('CLAIMING', 'RETRYABLE_FAILED')
`, w.workerID, eventID)
	if err != nil {
		return nil, err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return nil, nil
	}

	var ev claimedEvent
	var payload sql.NullString
	if err := tx.QueryRowContext(ctx, `
SELECT event_id, source_id, event_type, vehicle_id, gateway_id, payload
FROM v2x_events WHERE event_id = ?
`, eventID).Scan(&ev.EventID, &ev.SourceID, &ev.EventType, &ev.VehicleID, &ev.GatewayID, &payload); err != nil {
		return nil, err
	}
	if payload.Valid {
		ev.Payload = payload.String
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &ev, nil
}

// handleEvent runs the full trust pipeline for a claimed event and marks the
// row PROCESSED on success.
//
// P0-4: The reputation update, evidence insert, and v2x_events PROCESSED
// transition are executed inside a SINGLE transaction with SELECT ... FOR
// UPDATE on both v2x_events and v2x_reputation. This guarantees:
//   - No double-deduct on retry: if any step fails, the transaction rolls back
//     the reputation delta, so a retry re-applies it exactly once.
//   - No concurrent lost update: FOR UPDATE on v2x_reputation serializes
//     concurrent events for the same entity.
//   - Atomic visibility: external readers never observe a PROCESSED row
//     without the corresponding reputation update and evidence.
//
// The decision recorded in v2x_events.decision now comes from
// TrustPolicy.Evaluate (which uses CandidatePool.Vote for BFT quorum),
// rather than the inline decisionForStatus heuristic. The reputation score
// delta still uses the established computeScoreDelta model.
func (w *Worker) handleEvent(ctx context.Context, event *claimedEvent) error {
	tx, err := w.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Idempotency guard: re-claim the row under FOR UPDATE so a concurrent
	//    recoverStuck cannot steal it mid-processing. If the row is no longer
	//    PROCESSING (e.g. already PROCESSED by a duplicate), bail out — the
	//    reputation delta must not be applied twice.
	//
	// AUD-08 CLOSED: Also read evidence_id. If it is already non-NULL, the
	// event was successfully processed before (even if status was manually
	// reset to CLAIMING/PROCESSING to simulate redelivery). In that case skip
	// evaluateTrustInTx + insertEvidenceInTx entirely — no re-deduction, no
	// duplicate evidence, no duplicate trust_event. This is the redelivery
	// idempotency anchor; the deterministic-ID derivation in
	// evaluateTrustInTx is the second line of defense.
	var currentStatus string
	var existingEvidenceID sql.NullString
	err = tx.QueryRowContext(ctx, `
SELECT status, evidence_id FROM v2x_events WHERE event_id = ? FOR UPDATE
`, event.EventID).Scan(&currentStatus, &existingEvidenceID)
	if err != nil {
		return fmt.Errorf("re-claim v2x_events: %w", err)
	}
	if currentStatus != StateProcessing {
		// Not ours anymore (already PROCESSED or recovered to CLAIMING by
		// another worker). Skip — idempotency guard against double-deduct.
		return nil
	}
	if existingEvidenceID.Valid && existingEvidenceID.String != "" {
		// AUD-08: redelivery detected — this event already produced evidence
		// on a prior successful processing. Do NOT re-apply the reputation
		// delta, do NOT insert a duplicate evidence/trust_event row. Mark
		// PROCESSED (idempotent) and return. The deterministic evidence_id
		// derived from event_id would also make ON DUPLICATE KEY a no-op,
		// but skipping the evaluation entirely is stronger: it prevents the
		// score delta from being computed at all, so event_count and
		// consecutive_rejected are not double-incremented either.
		if _, err := tx.ExecContext(ctx, `
UPDATE v2x_events
SET status = 'PROCESSED', processed_at = COALESCE(processed_at, NOW()),
    updated_at = NOW(), last_error = NULL, worker_id = ?
WHERE event_id = ?
`, w.workerID, event.EventID); err != nil {
			return fmt.Errorf("mark redelivered event PROCESSED: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit redelivered event PROCESSED: %w", err)
		}
		return nil
	}

	result, evidenceID, err := w.evaluateTrustInTx(ctx, tx, event)
	if err != nil {
		return err
	}
	if err := w.insertEvidenceInTx(ctx, tx, event, result, evidenceID); err != nil {
		return fmt.Errorf("insert evidence: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE v2x_events
SET status = 'PROCESSED',
    trust_event_id = ?,
    reputation_score_before = ?,
    reputation_score_after = ?,
    service_status_before = ?,
    service_status_after = ?,
    decision = ?,
    reason_code = ?,
    evidence_id = ?,
    processed_at = NOW(),
    updated_at = NOW(),
    last_error = NULL,
    worker_id = ?
WHERE event_id = ?
`,
		nullableString(result.TrustEventID),
		result.ScoreBefore,
		result.ScoreAfter,
		nullableString(result.StatusBefore),
		nullableString(result.StatusAfter),
		nullableString(result.Decision),
		nullableString(result.ReasonCode),
		nullableString(evidenceID),
		w.workerID,
		event.EventID,
	); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	w.log.Printf("v2x-worker processed event_id=%s source_id=%s event_type=%s decision=%s reason_code=%s score_before=%.2f score_after=%.2f",
		event.EventID, event.SourceID, event.EventType, result.Decision, result.ReasonCode, result.ScoreBefore, result.ScoreAfter)
	return nil
}

// trustResult is the outcome of evaluateTrust.
type trustResult struct {
	ScoreBefore  float64
	ScoreAfter   float64
	StatusBefore string
	StatusAfter  string
	Decision     string
	ReasonCode   string
	TrustEventID string
	TrustEvent   *TrustEvent
}

// evaluateTrustInTx runs the trust pipeline inside the caller's transaction.
//
// P0-4 changes from the legacy evaluateTrust:
//  1. Uses SELECT ... FOR UPDATE on v2x_reputation to serialize concurrent
//     events for the same entity (no lost-update on score delta).
//  2. Does NOT commit — the caller commits the whole tx (reputation + evidence
//     + PROCESSED) atomically, so a retry never double-applies the delta.
//  3. Integrates TrustPolicy.Evaluate (CandidatePool.Vote) for the decision
//     recorded in v2x_events.decision. The inline decisionForStatus is only
//     used as the fallback when no supporter is available.
//
// Returns the trustResult and the evidenceID (empty if no TrustEvent emitted).
func (w *Worker) evaluateTrustInTx(ctx context.Context, tx *sql.Tx, event *claimedEvent) (*trustResult, string, error) {
	// P0-4: Ensure the reputation row exists and acquire the row lock via
	// INSERT ... ON DUPLICATE KEY (a no-op update that still takes the
	// next-key lock), then SELECT ... FOR UPDATE. This serializes concurrent
	// events for the same entity so two workers cannot lose each other's
	// score delta.
	if _, err := tx.ExecContext(ctx, `
INSERT INTO v2x_reputation
  (entity_id, score, level, service_status, event_count,
   positive_count, negative_count, consecutive_rejected,
   last_update, identity_status)
VALUES (?, ?, 'MEDIUM', 'ACTIVE', 0, 0, 0, 0, NOW(), 'ACTIVE')
ON DUPLICATE KEY UPDATE entity_id = entity_id
`, event.SourceID, InitialScore); err != nil {
		return nil, "", err
	}

	var (
		score               float64
		consecutiveRejected int
		lastUpdate          sql.NullTime
		identityStatus      string
	)
	err := tx.QueryRowContext(ctx, `
SELECT score, consecutive_rejected, last_update, COALESCE(identity_status, 'ACTIVE')
FROM v2x_reputation WHERE entity_id = ? FOR UPDATE
`, event.SourceID).Scan(&score, &consecutiveRejected, &lastUpdate, &identityStatus)
	if err != nil {
		return nil, "", err
	}

	// Apply time decay (24h regression toward mean 50.0).
	now := time.Now().UTC()
	if lastUpdate.Valid {
		score = applyDecay(score, lastUpdate.Time, now)
	}

	scoreBefore := score
	statusBefore := ServiceStatusForScore(scoreBefore)

	// Compute the score delta and new consecutive count for this event type.
	// Severe events return structured ReasonCode as reason (e.g. SPOOFING_DETECTED).
	delta, newConsecutive, reason := computeScoreDelta(event.EventType, consecutiveRejected)
	scoreAfter := clampScore(scoreBefore + delta)
	statusAfter := ServiceStatusForScore(scoreAfter)
	// Determine the structured ReasonCode for this event based on type + transition + delta.
	reasonCode := reasonCodeForEvent(event.EventType, statusBefore, statusAfter, delta)
	level := LevelForScore(scoreAfter)

	// P0-4: Determine the decision via TrustPolicy.Evaluate (which uses
	// CandidatePool.Vote for BFT quorum). Severe events force DENY
	// regardless of BFT quorum — spoofing/replay/false_report/deception can
	// never be washed clean by supporter votes.
	var decision string
	policyReasonCode := reasonCode
	if IsSevereEvent(event.EventType) {
		decision = "DENY"
		policyReasonCode = severeEventReasonCode(event.EventType)
		if policyReasonCode == "" {
			policyReasonCode = ReasonDeceptionDetected
		}
	} else {
		messageHash := computeMessageHash(event)
		nowTs := float64(now.UnixNano()) / 1e9
		pd := w.trustPolicy.Evaluate(
			event.SourceID, // sourceID (sender)
			statusBefore,   // serviceStatus (pre-event)
			scoreBefore,    // score (pre-event)
			identityStatus, // identityStatus
			messageHash,    // messageHash (BFT dedup key)
			event.SourceID, // supporterID (self-vouch on single-event path)
			scoreBefore,    // supporterScore
			nowTs,          // now
		)
		decision = pd.Decision
		policyReasonCode = pd.ReasonCode
	}

	// RM2-12C D1 (RM1-C1): production authenticity gate chain — the REAL
	// caller for the 12B→12A→12C chain in the production decision path.
	// Fail-closed policy (CHAIN_NOT_CONFIGURED ≠ EVENT_INSUFFICIENT_DATA):
	//   - AuthenticityRequired=true and chain nil  → HARD ERROR (production
	//     configuration error; startup must have failed, this is the
	//     last-line guard — never a silent reputation-only bypass)
	//   - legacy events without location metadata: explicitly handled
	//     inside the chain (Skipped, decision unchanged — FR-14)
	//   - any chain error: propagated (event fails closed, no fake PASS)
	//   - hard gate deny: overrides decision to DENY (INV-3/INV-4)
	//   - non-denied: event_state + trust factor persisted (same tx)
	if w.authenticity == nil {
		if w.cfg.AuthenticityRequired {
			return nil, "", fmt.Errorf("authenticity chain not configured (CHAIN_NOT_CONFIGURED, fail-closed)")
		}
	} else {
		meta := extractMetaFromPayload(event.Payload)
		gRes, gErr := w.authenticity.Evaluate(ctx, event.EventID, event.SourceID, meta)
		if gErr != nil {
			return nil, "", fmt.Errorf("authenticity chain: %w", gErr)
		}
		if gRes.Denied {
			decision = "DENY"
			policyReasonCode = gRes.Reason
		}
		if !gRes.Skipped {
			if err := persistAuthenticityResult(ctx, tx, event.EventID, gRes); err != nil {
				return nil, "", err
			}
		}
	}

	// Persist the updated reputation atomically (same tx, holding FOR UPDATE).
	if _, err := tx.ExecContext(ctx, `
UPDATE v2x_reputation
SET score = ?, level = ?, service_status = ?,
    event_count = event_count + 1,
    positive_count = positive_count + CASE WHEN ? > 0 THEN 1 ELSE 0 END,
    negative_count = negative_count + CASE WHEN ? < 0 THEN 1 ELSE 0 END,
    consecutive_rejected = ?,
    last_update = NOW()
WHERE entity_id = ?
`, scoreAfter, level, statusAfter, delta, delta, newConsecutive, event.SourceID); err != nil {
		return nil, "", err
	}

	// Decide whether a TrustEvent should be emitted (matches Python).
	emitTrustEvent := statusBefore != statusAfter ||
		IsSevereEvent(event.EventType) ||
		delta < -5

	result := &trustResult{
		ScoreBefore:  scoreBefore,
		ScoreAfter:   scoreAfter,
		StatusBefore: statusBefore,
		StatusAfter:  statusAfter,
		Decision:     decision,
		ReasonCode:   policyReasonCode,
	}

	var evidenceID string
	if emitTrustEvent {
		// AUD-08 CLOSED: derive trust_event_id and evidence_id DETERMINISTICALLY
		// from the source v2x_event.event_id (SHA-256), so a retry / redelivery
		// of the same event produces the SAME IDs. This makes the
		// INSERT ... ON DUPLICATE KEY (evidence_events) and INSERT IGNORE
		// (trust_events) truly idempotent: a redelivery after crash-rollback
		// or manual status reset does NOT insert a second evidence row, does
		// NOT insert a second trust_event row, and does NOT re-apply the
		// reputation delta (the latter is already prevented by the FOR UPDATE
		// idempotency guard in handleEvent when status is already PROCESSED;
		// the deterministic-ID guard covers the edge case where status was
		// manually reset to CLAIMING to simulate redelivery).
		te := &TrustEvent{
			EventID:             deterministicTrustEventID(event.EventID),
			EntityID:            event.SourceID,
			EventType:           normalizeEventType(event.EventType),
			ScoreDelta:          delta,
			ScoreBefore:         scoreBefore,
			ScoreAfter:          scoreAfter,
			ServiceStatusBefore: statusBefore,
			ServiceStatusAfter:  statusAfter,
			ReasonCode:          policyReasonCode,
			Reason:              reason,
			Timestamp:           float64(time.Now().UTC().UnixNano()) / 1e9,
			Metadata:            map[string]interface{}{"event_id": event.EventID},
		}
		if _, err := tx.ExecContext(ctx, `
UPDATE v2x_reputation SET last_trust_event_id = ? WHERE entity_id = ?
`, te.EventID, event.SourceID); err != nil {
			return nil, "", err
		}
		result.TrustEvent = te
		result.TrustEventID = te.EventID
		evidenceID = fmt.Sprintf("EVID-V2X-%s-%s", event.SourceID, te.EventID)
	}

	// No commit — the caller (handleEvent) commits the whole tx atomically
	// (reputation + evidence + PROCESSED) so a retry never double-applies.
	return result, evidenceID, nil
}

// insertEvidenceInTx writes a TrustEvent-derived evidence row into
// evidence_events with anchor_status='UPLOADED' so the evidence-worker
// batching loop picks it up. The TrustEvent payload is stored in the data
// JSON column. Uses the caller's transaction so the evidence insert is atomic
// with the reputation update and the v2x_events PROCESSED transition.
func (w *Worker) insertEvidenceInTx(ctx context.Context, tx *sql.Tx, event *claimedEvent, result *trustResult, evidenceID string) error {
	if result.TrustEvent == nil {
		return nil
	}
	if evidenceID == "" {
		evidenceID = fmt.Sprintf("EVID-V2X-%s-%s", event.SourceID, result.TrustEvent.EventID)
	}
	payload := result.TrustEvent.ToEvidencePayload()
	payloadJSON, _ := json.Marshal(payload)

	riskLevel := "MEDIUM"
	if result.TrustEvent.ScoreDelta < -10 {
		riskLevel = "HIGH"
	}
	currentHash := computeMessageHash(event) // 64-hex sha256 of message; the
	// evidence-worker merkle builder requires a 64-hex event_hash (a TrustEvent
	// ID like TE-... is NOT a valid merkle leaf hash and was rejected with
	// "merkle: event_hash must be 64 hex chars" -> V2X evidence never anchored).
	// This mirrors OTA evidence which writes a proper sha256 event_hash.

	if _, err := tx.ExecContext(ctx, `
INSERT INTO evidence_events
  (evidence_id, event_id, event_type, entity_type, entity_id,
   vehicle_id, gateway_id, previous_hash, current_hash,
   data, timestamp, seq, subject_id, risk_level, actor,
   anchor_status, batch_id, batching_at, created_at)
VALUES (?, ?, 'V2X_TRUST_EVENT', 'vehicle', ?, ?, ?, NULL, ?, ?, ?, 0, ?, ?, ?, 'UPLOADED', NULL, NULL, NOW())
ON DUPLICATE KEY UPDATE evidence_id = evidence_id`,
		evidenceID,
		nullableString(result.TrustEvent.EventID),
		nullableString(event.SourceID),
		nullableString(event.VehicleID),
		nullableString(event.GatewayID),
		nullableString(currentHash),
		string(payloadJSON),
		time.Now().UTC(),
		nullableString(event.SourceID),
		nullableString(riskLevel),
		nullableString(event.GatewayID),
	); err != nil {
		return err
	}

	// P2-2: also record the transition in the dedicated trust_events audit
	// table so the audit layer can reconstruct score / service-status history
	// without parsing evidence_events.data JSON. This is idempotent via
	// INSERT IGNORE so a retry of the same tx does not duplicate the row.
	scoreBefore := int(result.TrustEvent.ScoreBefore)
	scoreAfter := int(result.TrustEvent.ScoreAfter)
	if _, err := tx.ExecContext(ctx, `
INSERT IGNORE INTO trust_events
  (trust_event_id, subject_id, vehicle_id, gateway_id, domain,
   event_type, reason_code, score_before, score_after,
   service_status_before, service_status_after, evidence_id, created_at)
VALUES (?, ?, ?, ?, 'V2X', ?, ?, ?, ?, ?, ?, ?, NOW())`,
		result.TrustEvent.EventID,
		nullableString(event.SourceID),
		nullableString(event.VehicleID),
		nullableString(event.GatewayID),
		result.TrustEvent.EventType,
		result.TrustEvent.ReasonCode,
		scoreBefore,
		scoreAfter,
		result.TrustEvent.ServiceStatusBefore,
		result.TrustEvent.ServiceStatusAfter,
		nullableString(evidenceID),
	); err != nil {
		return err
	}
	return nil
}

// computeMessageHash derives a deterministic hash for a V2X event to use as
// the CandidatePool BFT dedup key. The hash covers source_id + event_type +
// payload so that the same message reported by multiple supporters collapses
// to one candidate (preventing duplicate votes).
func computeMessageHash(event *claimedEvent) string {
	h := sha256.Sum256([]byte(event.SourceID + ":" + event.EventType + ":" + event.Payload))
	return hex.EncodeToString(h[:])
}

// recordRetryableFailure transitions a row to RETRYABLE_FAILED with an
// exponential backoff, or to FAILED once max retries are exceeded.
func (w *Worker) recordRetryableFailure(ctx context.Context, eventID string, cause error) error {
	var retryCount int
	err := w.db.QueryRowContext(ctx, `
SELECT COALESCE(retry_count, 0) FROM v2x_events WHERE event_id = ?
`, eventID).Scan(&retryCount)
	if err != nil {
		return err
	}
	newRetry := retryCount + 1
	maxRetries := w.cfg.MaxRetries
	if maxRetries <= 0 {
		maxRetries = 5
	}
	errMsg := ""
	if cause != nil {
		errMsg = cause.Error()
	}
	if newRetry > maxRetries {
		if _, err := w.db.ExecContext(ctx, `
UPDATE v2x_events
SET status = 'FAILED', retry_count = ?, last_error = ?, worker_id = ?, updated_at = NOW()
WHERE event_id = ?
`, newRetry, errMsg, w.workerID, eventID); err != nil {
			return err
		}
		w.log.Printf("v2x-worker event_id=%s failed max_retries_exceeded retry_count=%d", eventID, newRetry)
		return nil
	}
	nextRetryAt := time.Now().UTC().Add(RetryBackoff(newRetry))
	if _, err := w.db.ExecContext(ctx, `
UPDATE v2x_events
SET status = 'RETRYABLE_FAILED', retry_count = ?, next_retry_at = ?, last_error = ?, worker_id = ?, updated_at = NOW()
WHERE event_id = ?
`, newRetry, nextRetryAt, errMsg, w.workerID, eventID); err != nil {
		return err
	}
	return nil
}

// --- Pure logic (reimplementation of the Python reputation model) ---

// positiveEvents maps event types that add to the score.
var positiveEvents = map[string]struct{}{
	"BSM": {}, "CAM": {}, "DENM": {}, "CPM": {}, "MCM": {},
	"heartbeat": {}, "trust_check": {},
}

// severeEvents maps event types that trigger a large score penalty.
var severeEvents = map[string]struct{}{
	"misbehavior": {}, "false_report": {}, "spoofing": {}, "replay": {},
	"deception": {}, "anomaly": {}, "risk_escalation": {},
}

// IsSevereEvent reports whether the event type is a severe violation.
func IsSevereEvent(eventType string) bool {
	_, ok := severeEvents[eventType]
	return ok
}

// IsPositiveEvent reports whether the event type is a positive trust signal.
func IsPositiveEvent(eventType string) bool {
	_, ok := positiveEvents[eventType]
	return ok
}

// computeScoreDelta returns (delta, newConsecutiveRejected, reason) for an
// event type. The evaluation semantics are owned by the AuthorityRuntime V2X
// adapter (aegisdrive/cloud-workers-go/internal/authorityruntime), which is the
// single source for the V2X reputation model (DEG-1 elimination: the worker no
// longer re-implements the score/delta bands). This is a thin delegation shim
// so existing call-sites and tests remain stable.
func computeScoreDelta(eventType string, consecutiveRejected int) (float64, int, string) {
	return v2xAuthority.ScoreDelta(eventType, consecutiveRejected)
}

// clampScore bounds a score to [MinScore, MaxScore] via the AuthorityRuntime
// V2X adapter (DEG-1 elimination).
func clampScore(score float64) float64 {
	return v2xAuthority.ClampScore(score)
}

// ServiceStatusForScore maps a reputation score to a service permission
// status via the AuthorityRuntime V2X adapter (DEG-1 elimination):
//
//	score <= 0 -> BANNED
//	score < 20 -> ISOLATED
//	score < 40 -> LIMITED
//	score < 70 -> ACTIVE_WITH_MONITORING
//	score >= 70 -> ACTIVE
func ServiceStatusForScore(score float64) string {
	return v2xAuthority.ServiceStatusForScore(score)
}

// LevelForScore maps a reputation score to a trust level (HIGH/MEDIUM/LOW) via
// the AuthorityRuntime V2X adapter (DEG-1 elimination).
func LevelForScore(score float64) string {
	return v2xAuthority.LevelForScore(score)
}

// decisionForStatus maps a service status to a V2X participation decision via
// the AuthorityRuntime V2X adapter (DEG-1 elimination):
//
//	BANNED / ISOLATED        -> DENY
//	LIMITED                  -> CANDIDATE (observer only)
//	ACTIVE_WITH_MONITORING   -> CANDIDATE (reduced weight)
//	ACTIVE                   -> ALLOW
func decisionForStatus(status string) string {
	return v2xAuthority.DecisionForStatus(status)
}

// normalizeEventType returns "unknown_event" for empty/unrecognized types,
// matching TrustEventType fallback in Python.
func normalizeEventType(eventType string) string {
	if eventType == "" {
		return "unknown_event"
	}
	return eventType
}

// RetryBackoff returns the exponential backoff duration for a given retry
// attempt number (1m, 2m, 4m, 8m, 16m, then 60m), matching the anchor worker.
func RetryBackoff(retryCount int) time.Duration {
	switch retryCount {
	case 1:
		return 1 * time.Minute
	case 2:
		return 2 * time.Minute
	case 3:
		return 4 * time.Minute
	case 4:
		return 8 * time.Minute
	case 5:
		return 16 * time.Minute
	default:
		return 60 * time.Minute
	}
}

// newTrustEventID generates a TE- prefixed identifier (mirrors Python
// f"TE-{uuid.uuid4().hex[:16]}").
func newTrustEventID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "TE-" + hex.EncodeToString(b)
}

// deterministicTrustEventID derives a stable trust_event_id from the source
// v2x_event.event_id (SHA-256, truncated to 16 hex chars, TE- prefixed to keep
// the same shape as newTrustEventID). This is the AUD-08 idempotency anchor:
// a retry / redelivery of the same v2x_event produces the SAME trust_event_id,
// so INSERT IGNORE on trust_events.trust_event_id (PK) becomes a true no-op
// instead of inserting a duplicate row with a fresh random ID.
//
// The same determinism flows into evidence_id via
// `EVID-V2X-<source_id>-<trust_event_id>`, so evidence_events'
// ON DUPLICATE KEY UPDATE also becomes a true no-op on redelivery.
func deterministicTrustEventID(eventID string) string {
	h := sha256.Sum256([]byte("v2x-trust-event:" + eventID))
	return "TE-" + hex.EncodeToString(h[:8])
}

// nullableString converts an empty string to nil so the column stores NULL.
func nullableString(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}

// extractMetaFromPayload pulls the documented authenticity metadata keys
// from the event payload envelope (payload JSON, optionally nested under
// "metadata"). Returns nil when no metadata is present — the caller treats
// that as the explicit legacy path (FR-14).
func extractMetaFromPayload(payload string) map[string]interface{} {
	if payload == "" {
		return nil
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(payload), &m); err != nil {
		return nil
	}
	if md, ok := m["metadata"].(map[string]interface{}); ok {
		return md
	}
	return m
}

// persistAuthenticityResult records the RM2-12C gate outcome inside the same
// transaction as the reputation update (transaction semantics preserved):
// v2x_events.event_state + a v2x_trust_factors row (LOCATION_INTEGRITY).
func persistAuthenticityResult(ctx context.Context, tx *sql.Tx, eventID string, r GateResult) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE v2x_events SET event_state = ?, updated_at = NOW() WHERE event_id = ?`,
		string(r.EventState), eventID); err != nil {
		return fmt.Errorf("persist event_state: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO v2x_trust_factors (entity_id, factor_type, factor_value, factor_score, computed_at, evidence_ref)
VALUES (?, 'LOCATION_INTEGRITY', ?, ?, NOW(), ?)
ON DUPLICATE KEY UPDATE factor_value = VALUES(factor_value), factor_score = VALUES(factor_score)`,
		eventID, string(r.State), r.WeightFactor, eventID); err != nil {
		return fmt.Errorf("persist trust factor: %w", err)
	}
	return nil
}
