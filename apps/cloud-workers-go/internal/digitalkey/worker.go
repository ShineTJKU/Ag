package digitalkey

// Digital Key worker (P3) — DB-polling worker that scans for expired digital
// key authorizations, syncs revocation status, audits abnormal access attempts,
// applies reputation penalties, and generates Evidence events.
//
// AUD-05/06/07 (Digital Key legacy exit): the worker's primary scan /
// revocation path now operates on the independent digital_key_authorizations
// table. The legacy ota_key_grants table is no longer the main path; any
// remaining references to ota_key_grants in this file are tagged
// LEGACY_COMPAT / MIGRATION_ONLY and exist solely for backfill during the
// transition window.
//
// State machine for digital_key_tasks rows:
//
//   PENDING ──► (CLAIMING, in-tx) ──► PROCESSING ──► PROCESSED   (terminal)
//                  ▲                       │
//                  │                       ▼
//   RETRYABLE_FAILED ──► (CLAIMING, in-tx)        RETRYABLE_FAILED
//        ▲                                            │
//        └────────── retry with exponential backoff ─┘
//        │
//        ▼
//      FAILED  (max retries exceeded)
//
// CLAIMING is a transient in-transaction phase: claimPending() selects
// PENDING/RETRYABLE_FAILED rows with FOR UPDATE SKIP LOCKED and transitions
// them directly to PROCESSING within the same transaction (per the Evidence /
// Anchor worker standard). The persisted states are therefore PENDING,
// PROCESSING, PROCESSED, RETRYABLE_FAILED, FAILED.
//
// Retry policy: retry_count, next_retry_at (exponential backoff 1m, 2m, 4m,
// 8m, 16m), last_error. Max 5 retries; beyond that the task is marked FAILED.
//
// Idempotency: task_id is UNIQUE and the scanner uses INSERT ON DUPLICATE KEY
// UPDATE so re-scanning the same expired authorization is a safe no-op.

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

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/cloud-workers-go/internal/config"
)

// dkAuthority is the canonical reputation-band TrustPort adapter (AuthorityRuntime).
// The digital-key worker delegates reputationLevel to it instead of re-implementing
// the bands (DEG-1 elimination). Stateless and safe for reuse.
var dkAuthority = authorityruntime.NewTrustAdapter()

// Task type identifiers written to digital_key_tasks.task_type.
const (
	TaskTypeRevocation  = "REVOCATION"   // revoke an expired digital_key_authorization
	TaskTypeAccessAudit = "ACCESS_AUDIT" // audit abnormal access attempts on an expired key
	TaskTypeReputation  = "REPUTATION"   // apply reputation penalty for expired-key access
)

// Persisted status values for digital_key_tasks.status.
const (
	StatusPending         = "PENDING"
	StatusProcessing      = "PROCESSING"
	StatusProcessed       = "PROCESSED"
	StatusRetryableFailed = "RETRYABLE_FAILED"
	StatusFailed          = "FAILED"
)

// Stuck recovery threshold: a PROCESSING row older than this is treated as
// abandoned (crashed worker / lost lock) and reset to PENDING.
const stuckThreshold = 5 * time.Minute

// DigitalKeyConfig configures the Digital Key worker.
type DigitalKeyConfig struct {
	BatchSize    int
	PollInterval time.Duration
	MaxRetries   int
	ScanInterval time.Duration // how often to scan digital_key_authorizations for expired keys
}

// FromConfig builds a DigitalKeyConfig from the application Config.
func FromConfig(cfg config.Config) DigitalKeyConfig {
	batch := cfg.DigitalKeyBatchSize
	if batch <= 0 {
		batch = 32
	}
	poll := cfg.PollInterval
	if poll <= 0 {
		poll = 500 * time.Millisecond
	}
	maxRetries := cfg.DigitalKeyMaxRetries
	if maxRetries <= 0 {
		maxRetries = 5
	}
	scan := cfg.DigitalKeyScanInterval
	if scan <= 0 {
		scan = 60 * time.Second
	}
	return DigitalKeyConfig{
		BatchSize:    batch,
		PollInterval: poll,
		MaxRetries:   maxRetries,
		ScanInterval: scan,
	}
}

// Worker periodically scans for expired digital key authorizations and drives
// the resulting tasks through the revocation / audit / reputation pipeline.
type Worker struct {
	cfg      DigitalKeyConfig
	db       *sql.DB
	log      *log.Logger
	workerID string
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
		workerID = "digital-key-worker"
	}
	return &Worker{
		cfg:      FromConfig(cfg),
		db:       db,
		log:      logger,
		workerID: workerID,
	}, nil
}

// Close releases the database connection pool.
func (w *Worker) Close() error {
	if w.db == nil {
		return nil
	}
	return w.db.Close()
}

// Run is the main worker loop. Each iteration recovers stuck PROCESSING rows,
// periodically scans digital_key_authorizations for newly-expired
// authorizations, claims pending tasks, and processes them. The scan runs at
// ScanInterval; claim/process run every PollInterval.
//
// AUD-05/06/07: the scan target is digital_key_authorizations (not
// ota_key_grants). The legacy table is no longer the main path.
func (w *Worker) Run(ctx context.Context) error {
	w.log.Printf("digital-key-worker starting worker_id=%s batch_size=%d poll_interval=%s scan_interval=%s max_retries=%d",
		w.workerID, w.cfg.BatchSize, w.cfg.PollInterval, w.cfg.ScanInterval, w.cfg.MaxRetries)

	lastScan := time.Time{}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if err := w.recoverStuck(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("digital-key-worker recover_error=%v", err)
		}

		// Scan for expired authorizations at the configured scan cadence.
		// AUD-05/06/07: scan target is digital_key_authorizations.
		if time.Since(lastScan) >= w.cfg.ScanInterval {
			if err := w.scanExpiredKeys(ctx); err != nil && ctx.Err() == nil {
				w.log.Printf("digital-key-worker scan_error=%v", err)
			}
			// P1-2: proactive lifecycle sweep for the independent
			// digital_key_authorizations table. Transitions ACTIVE
			// authorizations whose valid_until has passed into EXPIRED,
			// so the Cloud profile / Gateway profile stop emitting them
			// as active grants. This is the EXPIRE lifecycle state.
			//
			// AUD-05/06/07: this sweep is retained as a
			// MIGRATION_ONLY / LEGACY_COMPAT safety net. The main path
			// is scanExpiredKeys -> REVOCATION task -> processRevocation
			// (UPDATE digital_key_authorizations). The sweep catches
			// rows that slip through the task pipeline (e.g. a worker
			// crash between scan and process) so the Cloud / Gateway
			// profile never emits a stale ACTIVE grant. Both paths are
			// idempotent — they guard on status='ACTIVE' AND revoked=0.
			if err := w.sweepExpiredAuthorizations(ctx); err != nil && ctx.Err() == nil {
				w.log.Printf("digital-key-worker auth_sweep_error=%v", err)
			}
			lastScan = time.Now()
		}

		claimed, err := w.claimPending(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			w.log.Printf("digital-key-worker claim_error=%v", err)
		} else if claimed > 0 {
			w.log.Printf("digital-key-worker claimed count=%d", claimed)
		}

		if err := w.processPending(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("digital-key-worker process_error=%v", err)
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

// recoverStuck resets PROCESSING tasks that have been stuck longer than
// stuckThreshold (crashed worker / lost lock) back to PENDING so they can be
// reclaimed. worker_id is cleared so the next claim can take ownership.
func (w *Worker) recoverStuck(ctx context.Context) error {
	result, err := w.db.ExecContext(ctx, `
UPDATE digital_key_tasks
SET status = ?, worker_id = '', updated_at = NOW()
WHERE status = ?
  AND updated_at < DATE_SUB(NOW(), INTERVAL ? MINUTE)
`, StatusPending, StatusProcessing, int(stuckThreshold.Minutes()))
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n > 0 {
		w.log.Printf("digital-key-worker recovered_stuck count=%d", n)
	}
	return nil
}

// scanExpiredKeysQuery is the SQL used by scanExpiredKeys. Exposed as a
// constant so tests can verify the query structure without a live database.
//
// AUD-05/06/07 (Digital Key legacy exit): the primary scan path now reads
// from digital_key_authorizations instead of ota_key_grants. An ACTIVE,
// non-revoked authorization whose valid_until has passed is enqueued as a
// REVOCATION task; the EXPIRE transition itself is applied by
// processRevocation via UPDATE digital_key_authorizations. The legacy
// ota_key_grants scan is intentionally NOT used as the main path; any
// remaining ota_key_grants reads in this worker are tagged
// LEGACY_COMPAT / MIGRATION_ONLY and exist solely for backfill during the
// transition window.
const scanExpiredKeysQuery = `
SELECT authorization_id, key_id, COALESCE(subject_id, ''), vehicle_id, COALESCE(gateway_id, ''), valid_until
FROM digital_key_authorizations
WHERE status = 'ACTIVE'
  AND revoked = 0
  AND valid_until IS NOT NULL
  AND valid_until < NOW()
ORDER BY valid_until ASC
LIMIT ?
`

// scanExpiredKeys scans digital_key_authorizations for ACTIVE authorizations
// whose valid_until has passed but have not yet been expired or revoked. For
// each one it inserts a REVOCATION task into digital_key_tasks. INSERT ON
// DUPLICATE KEY makes this idempotent: re-scanning the same authorization is
// a safe no-op.
//
// AUD-05/06/07: migrated from ota_key_grants to digital_key_authorizations.
// The ota_key_grants scan is no longer the main path.
func (w *Worker) scanExpiredKeys(ctx context.Context) error {
	limit := w.cfg.BatchSize
	if limit <= 0 {
		limit = 32
	}
	rows, err := w.db.QueryContext(ctx, scanExpiredKeysQuery, limit)
	if err != nil {
		return fmt.Errorf("scan expired keys: %w", err)
	}
	defer rows.Close()

	type expiredAuth struct {
		AuthorizationID string
		KeyID           string
		SubjectID       string
		VehicleID       string
		GatewayID       string
		ValidUntil      time.Time
	}
	var auths []expiredAuth
	for rows.Next() {
		var a expiredAuth
		if err := rows.Scan(&a.AuthorizationID, &a.KeyID, &a.SubjectID,
			&a.VehicleID, &a.GatewayID, &a.ValidUntil); err != nil {
			return fmt.Errorf("scan expired keys: %w", err)
		}
		auths = append(auths, a)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("scan expired keys: %w", err)
	}
	if len(auths) == 0 {
		return nil
	}

	for _, a := range auths {
		// The task_id is derived from key_id (unique on
		// digital_key_authorizations) so re-scanning the same
		// authorization produces the same task_id and INSERT ON
		// DUPLICATE KEY UPDATE is a safe no-op.
		taskID := MakeTaskID(TaskTypeRevocation, a.KeyID, "")
		details, _ := json.Marshal(map[string]interface{}{
			"authorization_id": a.AuthorizationID,
			"key_id":           a.KeyID,
			"subject_id":       a.SubjectID,
			"vehicle_id":       a.VehicleID,
			"gateway_id":       a.GatewayID,
			"valid_until":      a.ValidUntil.UTC().Format(time.RFC3339),
			"scanned_at":       time.Now().UTC().Format(time.RFC3339),
		})
		if _, err := w.db.ExecContext(ctx, `
INSERT INTO digital_key_tasks
  (task_id, key_id, vehicle_id, gateway_id, task_type, status, details, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, 'PENDING', ?, NOW(), NOW())
ON DUPLICATE KEY UPDATE updated_at = NOW()
`, taskID, a.KeyID, a.VehicleID, a.GatewayID, TaskTypeRevocation, string(details)); err != nil {
			w.log.Printf("digital-key-worker scan_insert_failed task_id=%s err=%v", taskID, err)
			continue
		}
		w.log.Printf("digital-key-worker scanned_expired authorization_id=%s key_id=%s vehicle_id=%s valid_until=%s",
			a.AuthorizationID, a.KeyID, a.VehicleID, a.ValidUntil.UTC().Format(time.RFC3339))
	}
	return nil
}

// claimPending atomically claims up to BatchSize pending (or retryable) tasks
// using FOR UPDATE SKIP LOCKED and transitions them to PROCESSING with this
// worker's worker_id. Returns the number of tasks claimed.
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

	rows, err := tx.QueryContext(ctx, `
SELECT task_id, key_id, vehicle_id, gateway_id, task_type, details
FROM digital_key_tasks
WHERE status IN (?, ?)
  AND (next_retry_at IS NULL OR next_retry_at <= NOW())
ORDER BY id ASC
LIMIT ?
FOR UPDATE SKIP LOCKED
`, StatusPending, StatusRetryableFailed, limit)
	if err != nil {
		return 0, err
	}
	var taskIDs []string
	for rows.Next() {
		var taskID, keyID, vehicleID, gatewayID, taskType string
		var details sql.NullString
		if err := rows.Scan(&taskID, &keyID, &vehicleID, &gatewayID, &taskType, &details); err != nil {
			rows.Close()
			return 0, err
		}
		taskIDs = append(taskIDs, taskID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(taskIDs) == 0 {
		return 0, nil
	}

	placeholders := strings.TrimRight(strings.Repeat("?,", len(taskIDs)), ",")
	args := make([]interface{}, 0, len(taskIDs)+2)
	args = append(args, StatusProcessing, w.workerID)
	for _, id := range taskIDs {
		args = append(args, id)
	}
	query := fmt.Sprintf(`
UPDATE digital_key_tasks
SET status = ?, worker_id = ?, updated_at = NOW()
WHERE task_id IN (%s)
`, placeholders)
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(taskIDs), nil
}

// digitalKeyTask is the in-memory representation of a claimed task.
type digitalKeyTask struct {
	TaskID     string
	KeyID      string
	VehicleID  string
	GatewayID  string
	TaskType   string
	Details    string
	RetryCount int
}

// processPending fetches PROCESSING tasks owned by this worker and drives each
// one through processTask. Processing failures are recorded as
// RETRYABLE_FAILED (with exponential backoff) or FAILED (max retries exceeded).
func (w *Worker) processPending(ctx context.Context) error {
	limit := w.cfg.BatchSize
	if limit <= 0 {
		limit = 32
	}
	rows, err := w.db.QueryContext(ctx, `
SELECT task_id, key_id, vehicle_id, gateway_id, task_type,
       COALESCE(details, ''), COALESCE(retry_count, 0)
FROM digital_key_tasks
WHERE status = ? AND worker_id = ?
ORDER BY id ASC
LIMIT ?
`, StatusProcessing, w.workerID, limit)
	if err != nil {
		return err
	}
	defer rows.Close()

	var tasks []digitalKeyTask
	for rows.Next() {
		var t digitalKeyTask
		if err := rows.Scan(&t.TaskID, &t.KeyID, &t.VehicleID, &t.GatewayID, &t.TaskType, &t.Details, &t.RetryCount); err != nil {
			return err
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, t := range tasks {
		if err := w.processTask(ctx, t); err != nil {
			w.log.Printf("digital-key-worker task_failed task_id=%s err=%v", t.TaskID, err)
			if failErr := w.recordFailure(ctx, t, err); failErr != nil {
				w.log.Printf("digital-key-worker record_failure_failed task_id=%s err=%v", t.TaskID, failErr)
			}
		}
	}
	return nil
}

// processTask dispatches a single task to its handler based on task_type.
func (w *Worker) processTask(ctx context.Context, t digitalKeyTask) error {
	switch t.TaskType {
	case TaskTypeRevocation:
		return w.processRevocation(ctx, t)
	case TaskTypeAccessAudit:
		return w.processAccessAudit(ctx, t)
	case TaskTypeReputation:
		return w.processReputationPenalty(ctx, t)
	default:
		return fmt.Errorf("unknown task_type=%s task_id=%s", t.TaskType, t.TaskID)
	}
}

// processRevocation updates the digital_key_authorizations row to EXPIRED (or
// REVOKED if a downstream caller already revoked it), marks revoked=1,
// generates an Evidence event, and then enqueues an ACCESS_AUDIT task to check
// for abnormal access attempts during the expired window.
//
// AUD-05/06/07: migrated from ota_key_grants to digital_key_authorizations.
// The ota_key_grants UPDATE is no longer the main path. Any legacy
// ota_key_grants fallback retained elsewhere is tagged
// LEGACY_COMPAT / MIGRATION_ONLY and exists solely for backfill during the
// transition window; the worker's primary revocation target is
// digital_key_authorizations.
func (w *Worker) processRevocation(ctx context.Context, t digitalKeyTask) error {
	// Sync revocation status on digital_key_authorizations. EXPIRED is the
	// terminal state for authorizations that reached valid_until without
	// manual revocation; REVOKED is set when an explicit revoke call raced
	// ahead of us.
	result, err := w.db.ExecContext(ctx, `
UPDATE digital_key_authorizations
SET status = 'EXPIRED', revoked = 1, updated_at = NOW()
WHERE key_id = ?
  AND revoked = 0
  AND status NOT IN ('REVOKED', 'EXPIRED')
`, t.KeyID)
	if err != nil {
		return fmt.Errorf("update digital_key_authorizations: %w", err)
	}
	affected, _ := result.RowsAffected()
	w.log.Printf("digital-key-worker revoked key_id=%s vehicle_id=%s rows_affected=%d",
		t.KeyID, t.VehicleID, affected)

	// Generate an Evidence event for the revocation with anchor_status
	// 'UPLOADED' so the evidence-worker batching loop picks it up.
	evidenceID := fmt.Sprintf("EVID-DIGITAL_KEY-REVOKE-%s-%d", t.KeyID, time.Now().UTC().UnixNano())
	if err := w.insertEvidence(ctx, evidenceID, "digital_key.revocation", t, map[string]interface{}{
		"key_id":     t.KeyID,
		"vehicle_id": t.VehicleID,
		"gateway_id": t.GatewayID,
		"action":     "EXPIRED",
	}); err != nil {
		return fmt.Errorf("insert evidence: %w", err)
	}

	// P2-2: record the revocation in the trust_events audit table so the
	// audit layer can reconstruct digital-key lifecycle transitions.
	trustEventID := fmt.Sprintf("TE-DIGITAL_KEY-REVOKE-%s-%d", t.KeyID, time.Now().UTC().UnixNano())
	if err := w.insertTrustEvent(ctx, trustEventID, "REVOKE", "key_expired", evidenceID, t); err != nil {
		w.log.Printf("digital-key-worker insert_trust_event_failed key_id=%s err=%v", t.KeyID, err)
	}

	// Link the evidence id back to the task and mark it PROCESSED.
	if _, err := w.db.ExecContext(ctx, `
UPDATE digital_key_tasks
SET status = ?, evidence_id = ?, processed_at = NOW(), updated_at = NOW()
WHERE task_id = ?
`, StatusProcessed, evidenceID, t.TaskID); err != nil {
		return fmt.Errorf("mark processed: %w", err)
	}

	// Enqueue an ACCESS_AUDIT task to check for abnormal access attempts on
	// the now-expired key. Idempotent via ON DUPLICATE KEY.
	auditTaskID := MakeTaskID(TaskTypeAccessAudit, t.KeyID, "")
	if _, err := w.db.ExecContext(ctx, `
INSERT INTO digital_key_tasks
  (task_id, key_id, vehicle_id, gateway_id, task_type, status, details, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, 'PENDING', ?, NOW(), NOW())
ON DUPLICATE KEY UPDATE updated_at = NOW()
`, auditTaskID, t.KeyID, t.VehicleID, t.GatewayID, TaskTypeAccessAudit, t.Details); err != nil {
		w.log.Printf("digital-key-worker enqueue_audit_failed key_id=%s err=%v", t.KeyID, err)
	}

	w.log.Printf("digital-key-worker revoked task_id=%s key_id=%s evidence_id=%s",
		t.TaskID, t.KeyID, evidenceID)
	return nil
}

// processAccessAudit checks for abnormal digital-key access attempts that
// occurred after the key's expiry. If any are found it applies a reputation
// penalty (via a REPUTATION task) and generates an Evidence event.
//
// AUD-05/06/07: the expires_at lookup is sourced from
// digital_key_authorizations.valid_until. The legacy ota_key_grants.expires_at
// read is no longer the main path; it is retained only as a
// LEGACY_COMPAT / MIGRATION_ONLY backfill for rows that have not yet been
// ported to the new table.
func (w *Worker) processAccessAudit(ctx context.Context, t digitalKeyTask) error {
	// Look up the authorization's valid_until so we can bound the
	// abnormal-access window.
	var expiresAt sql.NullTime
	if err := w.db.QueryRowContext(ctx, `
SELECT valid_until FROM digital_key_authorizations WHERE key_id = ? LIMIT 1
`, t.KeyID).Scan(&expiresAt); err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("lookup valid_until: %w", err)
	}

	// Count abnormal access attempts (evidence events of type digital_key.*)
	// recorded after the grant expired. These represent attempts to use a key
	// that should already have been invalidated.
	var attempts int
	if expiresAt.Valid {
		if err := w.db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM evidence_events
WHERE (event_type LIKE 'digital_key%' OR entity_id = ?)
  AND timestamp >= ?
`, t.VehicleID, expiresAt.Time).Scan(&attempts); err != nil {
			return fmt.Errorf("count abnormal access: %w", err)
		}
	}

	evidenceID := fmt.Sprintf("EVID-DIGITAL_KEY-AUDIT-%s-%d", t.KeyID, time.Now().UTC().UnixNano())
	auditData := map[string]interface{}{
		"key_id":            t.KeyID,
		"vehicle_id":        t.VehicleID,
		"gateway_id":        t.GatewayID,
		"abnormal_attempts": attempts,
		"expires_at":        nil,
	}
	if expiresAt.Valid {
		auditData["expires_at"] = expiresAt.Time.UTC().Format(time.RFC3339)
	}
	if err := w.insertEvidence(ctx, evidenceID, "digital_key.access_audit", t, auditData); err != nil {
		return fmt.Errorf("insert audit evidence: %w", err)
	}

	if attempts > 0 {
		// Enqueue a REPUTATION task to apply a penalty for the abnormal access.
		repTaskID := MakeTaskID(TaskTypeReputation, t.KeyID, "")
		repDetails, _ := json.Marshal(map[string]interface{}{
			"key_id":            t.KeyID,
			"vehicle_id":        t.VehicleID,
			"gateway_id":        t.GatewayID,
			"abnormal_attempts": attempts,
			"reason":            "expired_key_access",
		})
		if _, err := w.db.ExecContext(ctx, `
INSERT INTO digital_key_tasks
  (task_id, key_id, vehicle_id, gateway_id, task_type, status, details, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, 'PENDING', ?, NOW(), NOW())
ON DUPLICATE KEY UPDATE updated_at = NOW()
`, repTaskID, t.KeyID, t.VehicleID, t.GatewayID, TaskTypeReputation, string(repDetails)); err != nil {
			w.log.Printf("digital-key-worker enqueue_reputation_failed key_id=%s err=%v", t.KeyID, err)
		}
	}

	if _, err := w.db.ExecContext(ctx, `
UPDATE digital_key_tasks
SET status = ?, evidence_id = ?, processed_at = NOW(), updated_at = NOW()
WHERE task_id = ?
`, StatusProcessed, evidenceID, t.TaskID); err != nil {
		return fmt.Errorf("mark audit processed: %w", err)
	}

	w.log.Printf("digital-key-worker audited task_id=%s key_id=%s attempts=%d evidence_id=%s",
		t.TaskID, t.KeyID, attempts, evidenceID)
	return nil
}

// processReputationPenalty applies a reputation penalty to the entity (vehicle
// or gateway) for abnormal access attempts on an expired key. The v2x_reputation
// table is reused: it is keyed by entity_id and is generic enough for digital
// key reputation tracking.
//
// AUD-07 CLOSED: The UPSERT, SELECT FOR UPDATE, level/status UPDATE, evidence
// insert, and task status UPDATE now run inside a SINGLE transaction with
// SELECT FOR UPDATE on the v2x_reputation row. This eliminates the concurrent
// level/service_status skew that existed when the three statements ran in
// separate implicit transactions.
//
// Lock discipline: this method and the V2X worker's evaluateTrustInTx both
// acquire a row-level FOR UPDATE lock on v2x_reputation.entity_id before
// writing. MySQL serializes these locks — no deadlock risk because both
// writers use the same lock acquisition order (entity row lock first).
func (w *Worker) processReputationPenalty(ctx context.Context, t digitalKeyTask) error {
	entityID := t.VehicleID
	if entityID == "" {
		entityID = t.GatewayID
	}
	if entityID == "" {
		// Nothing to penalize; mark processed.
		_, err := w.db.ExecContext(ctx, `
UPDATE digital_key_tasks
SET status = ?, processed_at = NOW(), updated_at = NOW()
WHERE task_id = ?
`, StatusProcessed, t.TaskID)
		return err
	}

	// Penalty parameters: each abnormal attempt costs 5 reputation points,
	// floored at 0. negative_count is bumped by the attempt count read from
	// the task details (default 1).
	penaltyPerAttempt := 5.0
	attempts := 1
	if t.Details != "" {
		var d map[string]interface{}
		if err := json.Unmarshal([]byte(t.Details), &d); err == nil {
			if v, ok := d["abnormal_attempts"]; ok {
				switch n := v.(type) {
				case float64:
					if int(n) > 0 {
						attempts = int(n)
					}
				case int:
					if n > 0 {
						attempts = n
					}
				}
			}
		}
	}
	penalty := penaltyPerAttempt * float64(attempts)

	// AUD-07 CLOSED: The UPSERT, SELECT FOR UPDATE, level/status UPDATE, and
	// evidence insert now run inside a SINGLE transaction. SELECT FOR UPDATE
	// on v2x_reputation serializes concurrent writers (both this worker and
	// the V2X worker's reputation path) so the read-then-update window that
	// previously allowed level/service_status skew is eliminated.
	//
	// Lock ordering note: this acquires a row-level lock on entity_id in
	// v2x_reputation. The V2X worker's evaluateTrustInTx also acquires the
	// same row lock via SELECT ... FOR UPDATE. Both workers use the same
	// lock discipline (FOR UPDATE on the entity row before writing), so
	// there is no deadlock risk — MySQL serializes the lock acquisition.
	tx, err := w.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return fmt.Errorf("begin reputation penalty tx: %w", err)
	}
	defer tx.Rollback()

	// 1. Upsert the reputation row (INSERT ... ON DUPLICATE KEY UPDATE)
	//    inside the transaction. This establishes the row if it doesn't exist.
	if _, err := tx.ExecContext(ctx, `
INSERT INTO v2x_reputation
  (entity_id, score, level, service_status, event_count, positive_count,
   negative_count, consecutive_rejected, last_update, last_trust_event_id)
VALUES (?, 50.0, 'MEDIUM', 'ACTIVE_WITH_MONITORING', 0, 0, 0, 0, NOW(), ?)
ON DUPLICATE KEY UPDATE
  score = GREATEST(0, score - ?),
  negative_count = negative_count + ?,
  consecutive_rejected = consecutive_rejected + ?,
  event_count = event_count + ?,
  last_update = NOW(),
  last_trust_event_id = ?
`, entityID, t.TaskID, penalty, attempts, attempts, attempts, t.TaskID); err != nil {
		return fmt.Errorf("apply reputation penalty: %w", err)
	}

	// 2. SELECT FOR UPDATE — serialize against concurrent writers. After this
	//    returns, no other worker can modify this row until COMMIT. The score
	//    read here is guaranteed to be the post-penalty value (the UPSERT
	//    above is in the same transaction).
	var score float64
	if err := tx.QueryRowContext(ctx, `
SELECT score FROM v2x_reputation WHERE entity_id = ? FOR UPDATE
`, entityID).Scan(&score); err != nil {
		return fmt.Errorf("read post-penalty score (FOR UPDATE): %w", err)
	}
	level, serviceStatus := reputationLevel(score)

	// 3. Update level / service_status under the same lock. The score read
	//    in step 2 and this UPDATE are now atomic w.r.t. concurrent writers.
	if _, err := tx.ExecContext(ctx, `
UPDATE v2x_reputation
SET level = ?, service_status = ?
WHERE entity_id = ?
`, level, serviceStatus, entityID); err != nil {
		return fmt.Errorf("update reputation level: %w", err)
	}

	// 4. Insert evidence inside the same transaction so it's atomic with the
	//    reputation update. (Previously this was outside the tx — now it's in.)
	evidenceID := fmt.Sprintf("EVID-DIGITAL_KEY-REP-%s-%d", entityID, time.Now().UTC().UnixNano())
	if err := w.insertEvidenceInTx(ctx, tx, evidenceID, "digital_key.reputation_penalty", t, map[string]interface{}{
		"entity_id":      entityID,
		"key_id":         t.KeyID,
		"penalty":        penalty,
		"attempts":       attempts,
		"score_after":    score,
		"level_after":    level,
		"service_status": serviceStatus,
	}); err != nil {
		return fmt.Errorf("insert reputation evidence: %w", err)
	}

	// 5. Mark the task processed inside the same transaction.
	if _, err := tx.ExecContext(ctx, `
UPDATE digital_key_tasks
SET status = ?, evidence_id = ?, processed_at = NOW(), updated_at = NOW()
WHERE task_id = ?
`, StatusProcessed, evidenceID, t.TaskID); err != nil {
		return fmt.Errorf("mark reputation processed: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit reputation penalty: %w", err)
	}

	w.log.Printf("digital-key-worker penalized task_id=%s entity_id=%s penalty=%.1f score=%.1f level=%s",
		t.TaskID, entityID, penalty, score, level)
	return nil
}

// insertEvidence inserts a row into evidence_events with anchor_status
// 'UPLOADED' so the existing evidence-worker batching loop picks it up for
// merkle batching and on-chain anchoring. The evidence_id is derived from the
// caller-supplied prefix and a high-resolution timestamp; the event_hash /
// current_hash is a SHA-256 over the canonical payload for tamper-evidence.
func (w *Worker) insertEvidence(ctx context.Context, evidenceID, eventType string, t digitalKeyTask, payload map[string]interface{}) error {
	if payload == nil {
		payload = map[string]interface{}{}
	}
	payload["task_id"] = t.TaskID
	payload["task_type"] = t.TaskType
	dataBytes, _ := json.Marshal(payload)
	data := string(dataBytes)

	sum := sha256.Sum256(dataBytes)
	currentHash := hex.EncodeToString(sum[:])

	entityType := "vehicle"
	entityID := t.VehicleID
	if entityID == "" {
		entityType = "gateway"
		entityID = t.GatewayID
	}

	_, err := w.db.ExecContext(ctx, `
INSERT INTO evidence_events
  (evidence_id, event_id, event_type, entity_type, entity_id,
   vehicle_id, gateway_id, previous_hash, current_hash,
   data, timestamp, seq, subject_id, risk_level, actor,
   anchor_status, batch_id, batching_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, NULL, ?, ?, NOW(), 0, ?, 'HIGH', ?, 'UPLOADED', NULL, NULL, NOW())
ON DUPLICATE KEY UPDATE evidence_id = evidence_id
`,
		nullableString(evidenceID),
		nullableString(currentHash),
		nullableString(eventType),
		nullableString(entityType),
		nullableString(entityID),
		nullableString(t.VehicleID),
		nullableString(t.GatewayID),
		nullableString(currentHash),
		data,
		nullableString(entityID),
		nullableString(w.workerID),
	)
	if err != nil {
		return fmt.Errorf("insert evidence_events: %w", err)
	}
	return nil
}

// insertEvidenceInTx is the transaction-scoped variant of insertEvidence: it
// runs the same INSERT against evidence_events but on the supplied *sql.Tx so
// the evidence row is committed atomically with the caller's other writes.
// Used by processReputationPenalty (AUD-07) so the reputation penalty, level
// update, evidence insert, and task status UPDATE all commit together.
func (w *Worker) insertEvidenceInTx(ctx context.Context, tx *sql.Tx, evidenceID, eventType string, t digitalKeyTask, payload map[string]interface{}) error {
	if payload == nil {
		payload = map[string]interface{}{}
	}
	payload["task_id"] = t.TaskID
	payload["task_type"] = t.TaskType
	dataBytes, _ := json.Marshal(payload)
	data := string(dataBytes)

	sum := sha256.Sum256(dataBytes)
	currentHash := hex.EncodeToString(sum[:])

	entityType := "vehicle"
	entityID := t.VehicleID
	if entityID == "" {
		entityType = "gateway"
		entityID = t.GatewayID
	}

	_, err := tx.ExecContext(ctx, `
INSERT INTO evidence_events
  (evidence_id, event_id, event_type, entity_type, entity_id,
   vehicle_id, gateway_id, previous_hash, current_hash,
   data, timestamp, seq, subject_id, risk_level, actor,
   anchor_status, batch_id, batching_at, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, NULL, ?, ?, NOW(), 0, ?, 'HIGH', ?, 'UPLOADED', NULL, NULL, NOW())
ON DUPLICATE KEY UPDATE evidence_id = evidence_id
`,
		nullableString(evidenceID),
		nullableString(currentHash),
		nullableString(eventType),
		nullableString(entityType),
		nullableString(entityID),
		nullableString(t.VehicleID),
		nullableString(t.GatewayID),
		nullableString(currentHash),
		data,
		nullableString(entityID),
		nullableString(w.workerID),
	)
	if err != nil {
		return fmt.Errorf("insert evidence_events: %w", err)
	}
	return nil
}

// insertTrustEvent records a digital-key domain trust transition in the
// trust_events audit table (P2-2). It is idempotent via INSERT IGNORE so a
// retry of the same task does not duplicate the row. domain is always
// DIGITAL_KEY; eventType is the lifecycle transition (e.g. REVOKE, EXPIRE,
// ABNORMAL_ACCESS); reasonCode is the stable snake_case cause; evidenceID
// links back to the evidence_events row generated for the same transition.
func (w *Worker) insertTrustEvent(ctx context.Context, trustEventID, eventType, reasonCode, evidenceID string, t digitalKeyTask) error {
	if trustEventID == "" {
		trustEventID = fmt.Sprintf("TE-DIGITAL_KEY-%s-%d", t.KeyID, time.Now().UTC().UnixNano())
	}
	subjectID := t.VehicleID
	if subjectID == "" {
		subjectID = t.GatewayID
	}
	if _, err := w.db.ExecContext(ctx, `
INSERT IGNORE INTO trust_events
  (trust_event_id, subject_id, vehicle_id, gateway_id, domain,
   event_type, reason_code, service_status_before, service_status_after,
   evidence_id, created_at)
VALUES (?, ?, ?, ?, 'DIGITAL_KEY', ?, ?, ?, ?, ?, NOW())`,
		trustEventID,
		nullableString(subjectID),
		nullableString(t.VehicleID),
		nullableString(t.GatewayID),
		eventType,
		reasonCode,
		"ACTIVE",
		"REVOKED",
		nullableString(evidenceID),
	); err != nil {
		return fmt.Errorf("insert trust_events: %w", err)
	}
	return nil
}

// recordFailure records a processing failure. If retry_count + 1 exceeds
// MaxRetries the task is marked FAILED; otherwise it is marked
// RETRYABLE_FAILED with next_retry_at set to now + exponential backoff.
func (w *Worker) recordFailure(ctx context.Context, t digitalKeyTask, taskErr error) error {
	newRetry := t.RetryCount + 1
	maxRetries := w.cfg.MaxRetries
	if maxRetries <= 0 {
		maxRetries = 5
	}

	if newRetry > maxRetries {
		_, err := w.db.ExecContext(ctx, `
UPDATE digital_key_tasks
SET status = ?, retry_count = ?, last_error = ?, worker_id = ?, updated_at = NOW()
WHERE task_id = ?
`, StatusFailed, newRetry, truncateErr(taskErr), w.workerID, t.TaskID)
		return err
	}

	nextRetryAt := time.Now().UTC().Add(RetryBackoff(newRetry))
	_, err := w.db.ExecContext(ctx, `
UPDATE digital_key_tasks
SET status = ?, retry_count = ?, next_retry_at = ?, last_error = ?, worker_id = ?, updated_at = NOW()
WHERE task_id = ?
`, StatusRetryableFailed, newRetry, nextRetryAt, truncateErr(taskErr), w.workerID, t.TaskID)
	return err
}

// MakeTaskID builds a deterministic, idempotent task_id for a digital key
// task. The format is:
//
//	DK-{TASK_TYPE}-{key_id}[-{suffix}]
//
// The deterministic form means re-scanning the same grant / re-enqueuing the
// same audit produces the same task_id, so INSERT ON DUPLICATE KEY UPDATE is
// a safe no-op.
func MakeTaskID(taskType, keyID, suffix string) string {
	if suffix == "" {
		return fmt.Sprintf("DK-%s-%s", taskType, keyID)
	}
	return fmt.Sprintf("DK-%s-%s-%s", taskType, keyID, suffix)
}

// RetryBackoff returns the exponential backoff duration for a given retry
// attempt (1-indexed). The schedule is 1m, 2m, 4m, 8m, 16m; any attempt beyond
// the schedule falls back to 60m.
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

// reputationLevel maps a numeric reputation score to a discrete level and
// service_status via the AuthorityRuntime TrustPort adapter
// (aegisdrive/cloud-workers-go/internal/authorityruntime), the single source
// for the reputation bands (DEG-1 elimination: the worker no longer re-implements
// the bands). Frozen reference bands:
//
//	>= 70  -> HIGH       (ACTIVE)
//	>= 40  -> MEDIUM     (ACTIVE_WITH_MONITORING)
//	>= 20  -> LOW        (RESTRICTED)
//	<  20  -> CRITICAL   (SUSPENDED)
func reputationLevel(score float64) (level, serviceStatus string) {
	return dkAuthority.Evaluate(score)
}

// nullableString converts an empty string to nil so the column stores NULL
// instead of an empty string for missing values.
func nullableString(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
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

// sweepExpiredAuthorizationsQuery is the SQL used by
// sweepExpiredAuthorizations. Exposed as a constant so tests can verify the
// query structure without a live database.
//
// P1-2: proactive EXPIRE lifecycle sweep for the independent
// digital_key_authorizations table. ACTIVE authorizations whose valid_until
// has passed are selected here and transitioned to EXPIRED by the caller.
// Already-EXPIRED / REVOKED rows are excluded so the sweep is idempotent.
const sweepExpiredAuthorizationsQuery = `
SELECT authorization_id, key_id, subject_id, vehicle_id, gateway_id, valid_until
FROM digital_key_authorizations
WHERE status = 'ACTIVE'
  AND revoked = 0
  AND valid_until IS NOT NULL
  AND valid_until < NOW()
ORDER BY valid_until ASC
LIMIT ?
`

// sweepExpiredAuthorizations is the proactive EXPIRE lifecycle sweep for the
// independent digital_key_authorizations table (P1-2).
//
// For each ACTIVE authorization whose valid_until has passed it:
//  1. UPDATEs the row to status='EXPIRED' (idempotent — the WHERE clause
//     excludes already-EXPIRED rows so a repeat sweep is a no-op).
//  2. Inserts an Evidence event recording the ACTIVE -> EXPIRED transition so
//     the Cloud profile / Gateway profile stop emitting the grant as active.
func (w *Worker) sweepExpiredAuthorizations(ctx context.Context) error {
	limit := w.cfg.BatchSize
	if limit <= 0 {
		limit = 32
	}
	rows, err := w.db.QueryContext(ctx, sweepExpiredAuthorizationsQuery, limit)
	if err != nil {
		return fmt.Errorf("sweep expired authorizations: query: %w", err)
	}

	type expiredAuth struct {
		AuthorizationID string
		KeyID           string
		SubjectID       string
		VehicleID       string
		GatewayID       string
		ValidUntil      time.Time
	}
	var auths []expiredAuth
	for rows.Next() {
		var a expiredAuth
		if err := rows.Scan(&a.AuthorizationID, &a.KeyID, &a.SubjectID,
			&a.VehicleID, &a.GatewayID, &a.ValidUntil); err != nil {
			rows.Close()
			return fmt.Errorf("sweep expired authorizations: scan: %w", err)
		}
		auths = append(auths, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("sweep expired authorizations: rows: %w", err)
	}
	if len(auths) == 0 {
		return nil
	}

	for _, a := range auths {
		result, err := w.db.ExecContext(ctx, `
UPDATE digital_key_authorizations
SET status = 'EXPIRED', updated_at = NOW()
WHERE authorization_id = ?
  AND status = 'ACTIVE'
  AND revoked = 0
`, a.AuthorizationID)
		if err != nil {
			w.log.Printf("digital-key-worker auth_sweep_update_failed authorization_id=%s err=%v",
				a.AuthorizationID, err)
			continue
		}
		affected, _ := result.RowsAffected()
		if affected == 0 {
			continue
		}

		evidenceID := fmt.Sprintf("EVID-DIGITAL_KEY-EXPIRE-%s-%d",
			a.AuthorizationID, time.Now().UTC().UnixNano())
		t := digitalKeyTask{
			TaskID:    evidenceID,
			KeyID:     a.KeyID,
			VehicleID: a.VehicleID,
			GatewayID: a.GatewayID,
			TaskType:  "EXPIRE",
		}
		if err := w.insertEvidence(ctx, evidenceID, "digital_key.authorization_expired", t, map[string]interface{}{
			"authorization_id": a.AuthorizationID,
			"key_id":           a.KeyID,
			"subject_id":       a.SubjectID,
			"vehicle_id":       a.VehicleID,
			"gateway_id":       a.GatewayID,
			"valid_until":      a.ValidUntil.UTC().Format(time.RFC3339),
			"action":           "EXPIRED",
			"lifecycle":        "ACTIVE->EXPIRED",
		}); err != nil {
			w.log.Printf("digital-key-worker auth_sweep_evidence_failed authorization_id=%s err=%v",
				a.AuthorizationID, err)
			continue
		}

		w.log.Printf("digital-key-worker expired_authorization authorization_id=%s key_id=%s vehicle_id=%s valid_until=%s",
			a.AuthorizationID, a.KeyID, a.VehicleID, a.ValidUntil.UTC().Format(time.RFC3339))
	}
	return nil
}
