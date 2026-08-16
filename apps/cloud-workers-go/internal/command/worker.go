package command

// Command worker (P4) — DB-polling worker that drives cloud → vehicle commands
// through their delivery / ack / timeout lifecycle. It mirrors the Evidence /
// Digital Key worker standard: FOR UPDATE SKIP LOCKED claiming, stuck-row
// recovery, exponential backoff retries, and Evidence generation on terminal
// failures.
//
// PLANNED (P0-5 Option B): The consumer-side state machine is complete, but
// the producer/dispatcher side is NOT implemented:
//
//   - No Cloud API handler enqueues commands (no INSERT INTO cloud_commands).
//   - No Cloud API route for /commands* (create/status/list).
//   - vehicle-ingress commandsPoll is a stub (always returns empty).
//   - /vehicle/commands/ack is not wired to processAck.
//
// Status: PLANNED — do NOT mark as PASS, do NOT display as a completed
// capability in the Web Console. The worker will spin idle unless rows are
// manually inserted into cloud_commands.
//
// State machine for cloud_commands rows:
//
//	PENDING ──► (CLAIMING, in-tx) ──► DELIVERING ──► DELIVERED ──► ACKED (terminal)
//	                                 │                │
//	                                 ▼                ▼
//	                           RETRYABLE_FAILED ──► CLAIMING (retry after backoff)
//	                                 │
//	                                 ▼
//	                               FAILED  (max retries exceeded)
//	                              TIMEOUT ──► FAILED
//
// CLAIMING is a transient in-transaction phase: claimPending() selects
// PENDING/RETRYABLE_FAILED rows with FOR UPDATE SKIP LOCKED and transitions
// them directly to DELIVERING within the same transaction. The persisted
// states are therefore PENDING, DELIVERING, DELIVERED, ACKED,
// RETRYABLE_FAILED, FAILED.
//
// Retry policy: retry_count, next_retry_at (exponential backoff 1m, 2m, 4m,
// 8m, 16m), last_error. Max 5 retries; beyond that the command is marked FAILED.
//
// Idempotency: command_id is UNIQUE and the dispatcher uses INSERT ON DUPLICATE
// KEY UPDATE so re-enqueuing the same command is a safe no-op.
//
// Timeout: each command carries a timeout_at; checkTimeouts() transitions any
// DELIVERING/DELIVERED command past its timeout_at without an ack to FAILED
// (and emits an Evidence event for the failure).
//
// Evidence events for failed / timeout commands are inserted with
// anchor_status='UPLOADED' so the existing evidence-worker batching loop
// picks them up for merkle batching and on-chain anchoring.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/cloud-workers-go/internal/messaging/outbox"
)

// Persisted status values for cloud_commands.status.
const (
	StatusPending         = "PENDING"
	StatusDelivering      = "DELIVERING"
	StatusDelivered       = "DELIVERED"
	StatusAcked           = "ACKED"
	StatusRetryableFailed = "RETRYABLE_FAILED"
	StatusFailed          = "FAILED"
)

// Stuck recovery threshold: a DELIVERING row older than this is treated as
// abandoned (crashed worker / lost lock) and reset to PENDING.
const stuckThreshold = 5 * time.Minute

// CommandConfig configures the Command worker.
type CommandConfig struct {
	BatchSize    int
	PollInterval time.Duration
	MaxRetries   int
	TimeoutSec   int
}

// FromConfig builds a CommandConfig from the application Config.
func FromConfig(cfg config.Config) CommandConfig {
	batch := cfg.CommandBatchSize
	if batch <= 0 {
		batch = 32
	}
	poll := cfg.CommandPollInterval
	if poll <= 0 {
		poll = 1 * time.Second
	}
	maxRetries := cfg.CommandMaxRetries
	if maxRetries <= 0 {
		maxRetries = 5
	}
	timeoutSec := cfg.CommandTimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = 300
	}
	return CommandConfig{
		BatchSize:    batch,
		PollInterval: poll,
		MaxRetries:   maxRetries,
		TimeoutSec:   timeoutSec,
	}
}

// Worker periodically claims pending cloud commands, simulates delivery to the
// gateway, processes acks, recovers stuck rows, and times out stale commands.
// CommandDispatcher delivers a command to the vehicle over the real MQTT
// channel (TASK-054 M5). The M5 production implementation enqueues the signed
// envelope into the outbox (real broker); tests may inject a recording double.
type CommandDispatcher interface {
	// Dispatch delivers the command envelope bytes for commandID/vehicleID.
	Dispatch(ctx context.Context, commandID, vehicleID string, envelopeBytes []byte) error
}

// OutboxDispatcher publishes through the MQTT outbox (real downstream).
type OutboxDispatcher struct {
	ob *outbox.Outbox
}

// NewOutboxDispatcher builds the real dispatcher.
func NewOutboxDispatcher(ob *outbox.Outbox) *OutboxDispatcher {
	return &OutboxDispatcher{ob: ob}
}

// Dispatch enqueues the command envelope into the outbox (message_id =
// command_id; the publisher delivers it over real MQTT).
func (d *OutboxDispatcher) Dispatch(ctx context.Context, commandID, vehicleID string, envelopeBytes []byte) error {
	_, err := d.ob.Enqueue(ctx, outbox.Message{
		MessageID: commandID, Topic: "aegisdrive/v1/vehicles/" + vehicleID + "/commands/request",
		MessageType: "command.request", VehicleID: vehicleID, Payload: envelopeBytes, QoS: 1,
	})
	return err
}

type Worker struct {
	cfg        CommandConfig
	db         *sql.DB
	log        *log.Logger
	workerID   string
	dispatcher CommandDispatcher
}

// NewWorker creates a Worker, opens and pings the database connection.
func NewWorker(ctx context.Context, cfg config.Config, logger *log.Logger) (*Worker, error) {
	if logger == nil {
		logger = log.Default()
	}
	db, err := sql.Open("mysql", cfg.DatabaseDSN)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(12)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	workerID := cfg.WorkerName
	if workerID == "" {
		workerID = "command-worker"
	}
	return &Worker{
		cfg:      FromConfig(cfg),
		db:       db,
		log:      logger,
		workerID: workerID,
	}, nil
}

// SetDispatcher injects the command delivery dispatcher (M5). Without it the
// worker keeps the legacy simulated-delivery path (tests / old deployments).
func (w *Worker) SetDispatcher(d CommandDispatcher) {
	w.dispatcher = d
}

// Close releases the database connection pool.
func (w *Worker) Close() error {
	if w.db == nil {
		return nil
	}
	return w.db.Close()
}

// Run is the main worker loop. Each iteration recovers stuck DELIVERING rows,
// times out stale commands, claims pending commands, and processes them.
func (w *Worker) Run(ctx context.Context) error {
	w.log.Printf("command-worker starting worker_id=%s batch_size=%d poll_interval=%s max_retries=%d timeout_sec=%d",
		w.workerID, w.cfg.BatchSize, w.cfg.PollInterval, w.cfg.MaxRetries, w.cfg.TimeoutSec)

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if err := w.recoverStuck(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("command-worker recover_error=%v", err)
		}
		if err := w.checkTimeouts(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("command-worker timeout_error=%v", err)
		}

		claimed, err := w.claimPending(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			w.log.Printf("command-worker claim_error=%v", err)
		} else if claimed > 0 {
			w.log.Printf("command-worker claimed count=%d", claimed)
		}

		if err := w.processPending(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("command-worker process_error=%v", err)
		}

		// Once-mode lets tests / one-shot runs exit after a single pass.
		if w.cfg.PollInterval == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.cfg.PollInterval):
		}
	}
}

// recoverStuck resets DELIVERING commands that have been stuck longer than
// stuckThreshold (crashed worker / lost lock) back to PENDING so they can be
// reclaimed. worker_id is cleared so the next claim can take ownership.
func (w *Worker) recoverStuck(ctx context.Context) error {
	result, err := w.db.ExecContext(ctx, `
UPDATE cloud_commands
SET status = ?, worker_id = '', updated_at = NOW()
WHERE status = ?
  AND updated_at < DATE_SUB(NOW(), INTERVAL ? MINUTE)
`, StatusPending, StatusDelivering, int(stuckThreshold.Minutes()))
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n > 0 {
		w.log.Printf("command-worker recovered_stuck count=%d", n)
	}
	return nil
}

// checkTimeouts transitions any DELIVERING or DELIVERED command whose
// timeout_at has passed (and which has not yet been acked) to FAILED and
// emits an Evidence event recording the timeout. The command is considered
// timed out once NOW() > timeout_at.
func (w *Worker) checkTimeouts(ctx context.Context) error {
	rows, err := w.db.QueryContext(ctx, `
SELECT command_id, vehicle_id, gateway_id, command_type, COALESCE(payload, '')
FROM cloud_commands
WHERE status IN (?, ?)
  AND ack_received = 0
  AND timeout_at IS NOT NULL
  AND timeout_at < NOW()
LIMIT ?
`, StatusDelivering, StatusDelivered, w.cfg.BatchSize)
	if err != nil {
		return err
	}
	defer rows.Close()

	type timedOut struct {
		CommandID   string
		VehicleID   string
		GatewayID   string
		CommandType string
		Payload     string
	}
	var cmds []timedOut
	for rows.Next() {
		var c timedOut
		if err := rows.Scan(&c.CommandID, &c.VehicleID, &c.GatewayID, &c.CommandType, &c.Payload); err != nil {
			return err
		}
		cmds = append(cmds, c)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, c := range cmds {
		if _, err := w.db.ExecContext(ctx, `
UPDATE cloud_commands
SET status = ?, last_error = ?, worker_id = ?, updated_at = NOW()
WHERE command_id = ? AND status IN (?, ?) AND ack_received = 0
`, StatusFailed, "command timeout", w.workerID, c.CommandID, StatusDelivering, StatusDelivered); err != nil {
			w.log.Printf("command-worker timeout_mark_failed command_id=%s err=%v", c.CommandID, err)
			continue
		}
		// Emit an Evidence event for the timeout failure so it is anchored.
		evidenceID := MakeEvidenceID("TIMEOUT", c.CommandID, c.VehicleID)
		if err := w.insertEvidence(ctx, evidenceID, "command.timeout", c.CommandID, c.VehicleID, c.GatewayID, c.CommandType, c.Payload, map[string]interface{}{
			"command_id":   c.CommandID,
			"vehicle_id":   c.VehicleID,
			"gateway_id":   c.GatewayID,
			"command_type": c.CommandType,
			"reason":       "timeout",
			"risk_level":   "HIGH",
		}); err != nil {
			w.log.Printf("command-worker timeout_evidence_failed command_id=%s err=%v", c.CommandID, err)
			continue
		}
		if _, err := w.db.ExecContext(ctx, `
UPDATE cloud_commands SET evidence_id = ? WHERE command_id = ?
`, evidenceID, c.CommandID); err != nil {
			w.log.Printf("command-worker timeout_link_evidence_failed command_id=%s err=%v", c.CommandID, err)
		}
		w.log.Printf("command-worker timed_out command_id=%s vehicle_id=%s", c.CommandID, c.VehicleID)
	}
	return nil
}

// claimPending atomically claims up to BatchSize pending (or retryable)
// commands using FOR UPDATE SKIP LOCKED and transitions them to DELIVERING
// with this worker's worker_id. Returns the number of commands claimed.
//
// The claim query is exposed via claimPendingQuerySQL so tests can verify the
// FOR UPDATE SKIP LOCKED + status IN (...) + next_retry_at structure without a
// live database.
const claimPendingQuerySQL = `
SELECT command_id, vehicle_id, gateway_id, command_type, payload, timeout_at
FROM cloud_commands
WHERE status IN ('PENDING', 'RETRYABLE_FAILED')
  AND (next_retry_at IS NULL OR next_retry_at <= NOW())
ORDER BY id ASC
LIMIT ?
FOR UPDATE SKIP LOCKED
`

func (w *Worker) claimPending(ctx context.Context) (int, error) {
	limit := w.cfg.BatchSize
	if limit <= 0 {
		limit = 32
	}
	tx, err := w.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, claimPendingQuerySQL, limit)
	if err != nil {
		return 0, err
	}
	var commandIDs []string
	for rows.Next() {
		var commandID, vehicleID, gatewayID, commandType string
		var payload sql.NullString
		var timeoutAt sql.NullTime
		if err := rows.Scan(&commandID, &vehicleID, &gatewayID, &commandType, &payload, &timeoutAt); err != nil {
			rows.Close()
			return 0, err
		}
		commandIDs = append(commandIDs, commandID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(commandIDs) == 0 {
		return 0, nil
	}

	placeholders := strings.TrimRight(strings.Repeat("?,", len(commandIDs)), ",")
	args := make([]interface{}, 0, len(commandIDs)+2)
	args = append(args, StatusDelivering, w.workerID)
	for _, id := range commandIDs {
		args = append(args, id)
	}
	query := fmt.Sprintf(`
UPDATE cloud_commands
SET status = ?, worker_id = ?, updated_at = NOW()
WHERE command_id IN (%s)
`, placeholders)
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(commandIDs), nil
}

// cloudCommand is the in-memory representation of a claimed command.
type cloudCommand struct {
	CommandID   string
	VehicleID   string
	GatewayID   string
	CommandType string
	Payload     string
	RetryCount  int
	TimeoutAt   sql.NullTime
}

// processPending fetches DELIVERING commands owned by this worker and drives
// each one through processCommand. Processing failures are recorded as
// RETRYABLE_FAILED (with exponential backoff) or FAILED (max retries exceeded).
func (w *Worker) processPending(ctx context.Context) error {
	limit := w.cfg.BatchSize
	if limit <= 0 {
		limit = 32
	}
	rows, err := w.db.QueryContext(ctx, `
SELECT command_id, vehicle_id, gateway_id, command_type,
       COALESCE(payload, ''), COALESCE(retry_count, 0), timeout_at
FROM cloud_commands
WHERE status = ? AND worker_id = ?
ORDER BY id ASC
LIMIT ?
`, StatusDelivering, w.workerID, limit)
	if err != nil {
		return err
	}
	defer rows.Close()

	var cmds []cloudCommand
	for rows.Next() {
		var c cloudCommand
		if err := rows.Scan(&c.CommandID, &c.VehicleID, &c.GatewayID, &c.CommandType, &c.Payload, &c.RetryCount, &c.TimeoutAt); err != nil {
			return err
		}
		cmds = append(cmds, c)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, c := range cmds {
		if err := w.processCommand(ctx, c); err != nil {
			w.log.Printf("command-worker command_failed command_id=%s err=%v", c.CommandID, err)
			if failErr := w.recordFailure(ctx, c, err); failErr != nil {
				w.log.Printf("command-worker record_failure_failed command_id=%s err=%v", c.CommandID, failErr)
			}
		}
	}
	return nil
}

// processCommand simulates delivery of a command to the gateway. In a real
// system this would publish to the gateway's command channel (e.g. a Redis
// Stream or MQTT topic); here we record the delivery by transitioning the row
// to DELIVERED and stamping delivered_at. The gateway's COMMAND_ACK flows
// back through processAck.
func (w *Worker) processCommand(ctx context.Context, c cloudCommand) error {
	// Ensure a timeout_at is set so checkTimeouts can expire this command if
	// no ack arrives in time.
	timeoutAt := c.TimeoutAt
	if !timeoutAt.Valid || timeoutAt.Time.IsZero() {
		timeoutAt = sql.NullTime{Time: time.Now().UTC().Add(time.Duration(w.cfg.TimeoutSec) * time.Second), Valid: true}
	}

	// M5: when a dispatcher is injected, deliver the command envelope over the
	// REAL MQTT channel (outbox -> broker -> vehicle). The row is marked
	// DELIVERED only after the envelope is successfully dispatched; a dispatch
	// failure surfaces as a processing error so recordFailure retries it.
	if w.dispatcher != nil {
		payload := []byte(c.Payload)
		if err := w.dispatcher.Dispatch(ctx, c.CommandID, c.VehicleID, payload); err != nil {
			return fmt.Errorf("command dispatch: %w", err)
		}
	}

	if _, err := w.db.ExecContext(ctx, `
UPDATE cloud_commands
SET status = ?, delivered_at = NOW(), timeout_at = ?, updated_at = NOW()
WHERE command_id = ? AND status = ? AND worker_id = ?
`, StatusDelivered, timeoutAt.Time, c.CommandID, StatusDelivering, w.workerID); err != nil {
		return fmt.Errorf("mark delivered: %w", err)
	}
	w.log.Printf("command-worker delivered command_id=%s vehicle_id=%s command_type=%s timeout_at=%s",
		c.CommandID, c.VehicleID, c.CommandType, timeoutAt.Time.Format(time.RFC3339))
	return nil
}

// processAck processes a COMMAND_ACK from a gateway, marking the command as
// ACKED and recording the ack payload. This is the terminal success state.
// Idempotent: re-acking an already-ACKED command is a safe no-op.
func (w *Worker) processAck(ctx context.Context, commandID, ackData string) error {
	result, err := w.db.ExecContext(ctx, `
UPDATE cloud_commands
SET status = ?, ack_received = 1, ack_data = ?, acked_at = NOW(), updated_at = NOW()
WHERE command_id = ? AND status = ?
`, StatusAcked, ackData, commandID, StatusDelivered)
	if err != nil {
		return fmt.Errorf("process ack: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		// Either the command doesn't exist, isn't DELIVERED, or was already
		// acked. Treat as a no-op so the caller can ACK the stream message.
		return nil
	}
	w.log.Printf("command-worker acked command_id=%s", commandID)
	return nil
}

// recordFailure records a processing failure. If retry_count + 1 exceeds
// MaxRetries the command is marked FAILED (and an Evidence event is emitted);
// otherwise it is marked RETRYABLE_FAILED with next_retry_at set to now +
// exponential backoff.
func (w *Worker) recordFailure(ctx context.Context, c cloudCommand, cmdErr error) error {
	newRetry := c.RetryCount + 1
	maxRetries := w.cfg.MaxRetries
	if maxRetries <= 0 {
		maxRetries = 5
	}

	if newRetry > maxRetries {
		if _, err := w.db.ExecContext(ctx, `
UPDATE cloud_commands
SET status = ?, retry_count = ?, last_error = ?, worker_id = ?, updated_at = NOW()
WHERE command_id = ?
`, StatusFailed, newRetry, truncateErr(cmdErr), w.workerID, c.CommandID); err != nil {
			return err
		}
		// Emit an Evidence event for the terminal failure so it is anchored.
		evidenceID := MakeEvidenceID("FAILED", c.CommandID, c.VehicleID)
		if err := w.insertEvidence(ctx, evidenceID, "command.failed", c.CommandID, c.VehicleID, c.GatewayID, c.CommandType, c.Payload, map[string]interface{}{
			"command_id":   c.CommandID,
			"vehicle_id":   c.VehicleID,
			"gateway_id":   c.GatewayID,
			"command_type": c.CommandType,
			"reason":       "max_retries_exceeded",
			"retry_count":  newRetry,
			"last_error":   truncateErr(cmdErr),
			"risk_level":   "HIGH",
		}); err != nil {
			w.log.Printf("command-worker failed_evidence_failed command_id=%s err=%v", c.CommandID, err)
			return nil
		}
		if _, err := w.db.ExecContext(ctx, `
UPDATE cloud_commands SET evidence_id = ? WHERE command_id = ?
`, evidenceID, c.CommandID); err != nil {
			w.log.Printf("command-worker failed_link_evidence_failed command_id=%s err=%v", c.CommandID, err)
		}
		return nil
	}

	nextRetryAt := time.Now().UTC().Add(RetryBackoff(newRetry))
	_, err := w.db.ExecContext(ctx, `
UPDATE cloud_commands
SET status = ?, retry_count = ?, next_retry_at = ?, last_error = ?, worker_id = ?, updated_at = NOW()
WHERE command_id = ?
`, StatusRetryableFailed, newRetry, nextRetryAt, truncateErr(cmdErr), w.workerID, c.CommandID)
	return err
}

// insertEvidence inserts a row into evidence_events with anchor_status
// 'UPLOADED' so the existing evidence-worker batching loop picks it up for
// merkle batching and on-chain anchoring. The evidence_id is derived from the
// caller-supplied prefix and a SHA-256 over the canonical payload, so the same
// failure always produces the same evidence_id (idempotent).
func (w *Worker) insertEvidence(ctx context.Context, evidenceID, eventType, commandID, vehicleID, gatewayID, commandType, payload string, extra map[string]interface{}) error {
	if extra == nil {
		extra = map[string]interface{}{}
	}
	extra["event_type"] = eventType
	extra["source_worker"] = w.workerID
	dataBytes, _ := json.Marshal(extra)
	data := string(dataBytes)

	sum := sha256.Sum256([]byte(payload + "|" + evidenceID))
	currentHash := hex.EncodeToString(sum[:])

	entityType := "vehicle"
	entityID := vehicleID
	if entityID == "" {
		entityType = "gateway"
		entityID = gatewayID
	}

	risk := "HIGH"
	if r, ok := extra["risk_level"].(string); ok && r != "" {
		risk = strings.ToUpper(r)
	}

	_, err := w.db.ExecContext(ctx, `
INSERT INTO evidence_events
  (evidence_id, event_id, event_type, entity_type, entity_id,
   vehicle_id, gateway_id, previous_hash, current_hash,
   data, timestamp, seq, subject_id, risk_level, actor,
   anchor_status, batch_id, batching_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, NULL, ?, ?, NOW(), 0, ?, ?, ?, 'UPLOADED', NULL, NULL, NOW())
ON DUPLICATE KEY UPDATE evidence_id = evidence_id
`,
		nullableString(evidenceID),
		nullableString(currentHash),
		nullableString(eventType),
		nullableString(entityType),
		nullableString(entityID),
		nullableString(vehicleID),
		nullableString(gatewayID),
		nullableString(currentHash),
		data,
		nullableString(commandID),
		nullableString(risk),
		nullableString(w.workerID),
	)
	if err != nil {
		return fmt.Errorf("insert evidence_events: %w", err)
	}
	return nil
}

// MakeCommandID builds a deterministic, idempotent command_id for a cloud
// command. The format is:
//
//	CMD-{COMMAND_TYPE}-{vehicle_id}-{hash}
//
// where hash is the first 8 bytes of SHA-256(command_type|vehicle_id|payload).
// The deterministic form means re-enqueuing the same command produces the same
// command_id, so INSERT ON DUPLICATE KEY UPDATE is a safe no-op.
func MakeCommandID(commandType, vehicleID, payload string) string {
	sum := sha256.Sum256([]byte(commandType + "|" + vehicleID + "|" + payload))
	return fmt.Sprintf("CMD-%s-%s-%s", strings.ToUpper(commandType), vehicleID, hex.EncodeToString(sum[:8]))
}

// MakeEvidenceID builds a deterministic evidence_id for a command failure /
// timeout. The hash component makes distinct commands produce distinct ids
// while keeping the id reproducible for the same command (idempotency).
func MakeEvidenceID(prefix, commandID, vehicleID string) string {
	sum := sha256.Sum256([]byte(commandID + "|" + vehicleID))
	return fmt.Sprintf("EVID-COMMAND-%s-%s-%s", prefix, commandID, hex.EncodeToString(sum[:8]))
}

// RetryBackoff returns the exponential backoff duration for a given retry
// attempt (1-indexed). The schedule is 1m, 2m, 4m, 8m, 16m; any attempt beyond
// the schedule falls back to 60m, matching the anchor / v2x / digital-key
// workers.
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

// ComputeTimeoutAt returns the timeout_at timestamp for a command created at
// `now` given the worker's configured TimeoutSec. Exposed so tests can verify
// the timeout calculation without a live worker.
func ComputeTimeoutAt(now time.Time, timeoutSec int) time.Time {
	if timeoutSec <= 0 {
		timeoutSec = 300
	}
	return now.UTC().Add(time.Duration(timeoutSec) * time.Second)
}

// truncateErr limits the error message stored in last_error so a single
// pathological failure can't blow up the column.
func truncateErr(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if len(msg) > 2000 {
		msg = msg[:2000]
	}
	return msg
}

// nullableString converts an empty string to nil so the column stores NULL
// instead of an empty string for missing values.
func nullableString(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}
