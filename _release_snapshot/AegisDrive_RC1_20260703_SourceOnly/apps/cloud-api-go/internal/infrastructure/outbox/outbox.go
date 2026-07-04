package outbox

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
)

// Status enums for outbox entries.
const (
	StatusPendingSubmit = "PENDING_SUBMIT"
	StatusTxSubmitted   = "TX_SUBMITTED"
	StatusPendingReceipt = "PENDING_RECEIPT"
	StatusAnchored      = "ANCHORED"
	StatusFailed        = "FAILED"
	StatusRetryPending  = "RETRY_PENDING"
)

// SubjectType enums.
const (
	SubjectVehicleBinding   = "VEHICLE_BINDING"
	SubjectGatewayIdentity  = "GATEWAY_IDENTITY"
	SubjectAuthorization    = "AUTHORIZATION"
	SubjectRevocation       = "REVOCATION"
)

// Entry represents a row in governance_anchor_outbox.
type Entry struct {
	ID          int64
	SubjectType string
	SubjectID   string
	PayloadHash string
	Status      string
	TxHash      string
	BlockNumber sql.NullInt64
	RetryCount  int
	LastError   sql.NullString
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Writer inserts outbox entries for deferred chain anchoring.
type Writer struct {
	db *sql.DB
	mu sync.Mutex
}

// NewWriter creates an outbox writer.
func NewWriter(db *sql.DB) *Writer {
	return &Writer{db: db}
}

// Enqueue inserts a new outbox entry and returns its ID.
func (w *Writer) Enqueue(ctx context.Context, subjectType, subjectID string, payloadHash string) (int64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	result, err := w.db.ExecContext(ctx, `
		INSERT INTO governance_anchor_outbox (subject_type, subject_id, payload_hash, status, retry_count, created_at, updated_at)
		VALUES (?, ?, ?, ?, 0, NOW(), NOW())
	`, subjectType, subjectID, payloadHash, StatusPendingSubmit)
	if err != nil {
		return 0, fmt.Errorf("outbox enqueue: %w", err)
	}
	id, _ := result.LastInsertId()
	return id, nil
}

// HashPayload computes a SHA-256 hash of the concatenated payload parts.
func HashPayload(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Worker polls the outbox table and processes entries through the chain registry.
type Worker struct {
	db       *sql.DB
	registry *besu.Registry
	interval time.Duration
	workerID string
	ctx      context.Context
	cancel   context.CancelFunc
}

// workerIDCounter ensures each outbox worker gets a unique ID even if two are
// created within the same nanosecond (e.g. in tests or rapid restarts).
var workerIDCounter uint64

// nextWorkerID returns a process-unique worker ID for the outbox worker.
func nextWorkerID() string {
	n := atomic.AddUint64(&workerIDCounter, 1)
	return fmt.Sprintf("outbox-%d-%d", time.Now().UnixNano(), n)
}

// NewWorker creates an outbox worker.
func NewWorker(db *sql.DB, registry *besu.Registry, interval time.Duration) *Worker {
	ctx, cancel := context.WithCancel(context.Background())
	if interval <= 0 {
		interval = 10 * time.Second
	}
	return &Worker{
		db:       db,
		registry: registry,
		interval: interval,
		workerID: nextWorkerID(),
		ctx:      ctx,
		cancel:   cancel,
	}
}

// stuckThreshold is how long a row may stay claimed by a worker before it is
// considered abandoned (crashed / lost lock) and reset for re-claiming.
const stuckThreshold = 5 * time.Minute

// Start begins the background polling loop. Call in a goroutine.
func (w *Worker) Start() {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			// Recover stuck rows (abandoned by crashed workers) before
			// processing new ones so they are not orphaned indefinitely.
			if err := w.recoverStuck(w.ctx); err != nil {
				// Log but continue — stuck recovery is best-effort.
				_ = err
			}
			w.processBatch()
		}
	}
}

// recoverStuck resets rows claimed by a worker (worker_id != '') that have
// not been updated within stuckThreshold. This handles the case where a
// cloud-api instance crashed or lost its DB connection mid-processing,
// leaving rows stranded in a claimed state.
func (w *Worker) recoverStuck(ctx context.Context) error {
	result, err := w.db.ExecContext(ctx, `
UPDATE governance_anchor_outbox
SET worker_id = '', updated_at = NOW()
WHERE worker_id != ''
  AND updated_at < DATE_SUB(NOW(), INTERVAL ? MINUTE)
`, int(stuckThreshold.Minutes()))
	if err != nil {
		return err
	}
	_ = result // rowsAffected not needed; recovery is idempotent
	return nil
}

// Stop shuts down the worker gracefully.
func (w *Worker) Stop() {
	w.cancel()
}

func (w *Worker) processBatch() {
	ctx, cancel := context.WithTimeout(w.ctx, 30*time.Second)
	defer cancel()

	// 1. Process PENDING_SUBMIT -> TX_SUBMITTED / CHAIN_UNAVAILABLE
	entries, err := w.pollPending(ctx, StatusPendingSubmit, 10)
	if err != nil {
		return
	}
	for _, e := range entries {
		w.submitTx(ctx, e)
	}

	// 2. Process TX_SUBMITTED -> ANCHORED / FAILED / PENDING_RECEIPT
	entries, err = w.pollPending(ctx, StatusTxSubmitted, 10)
	if err != nil {
		return
	}
	for _, e := range entries {
		w.pollReceipt(ctx, e)
	}

	// 2b. Retry PENDING_RECEIPT (stuck due to transient block number parsing or polling)
	entries, err = w.pollPending(ctx, StatusPendingReceipt, 10)
	if err != nil {
		return
	}
	for _, e := range entries {
		w.pollReceipt(ctx, e)
	}

	// 3. Process RETRY_PENDING -> PENDING_SUBMIT (retry)
	entries, err = w.pollPending(ctx, StatusRetryPending, 5)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.RetryCount >= 5 {
			w.updateStatus(ctx, e.ID, StatusFailed, "max retries exceeded")
			continue
		}
		w.updateStatus(ctx, e.ID, StatusPendingSubmit, "")
		w.incrementRetry(ctx, e.ID)
	}
}

func (w *Worker) pollPending(ctx context.Context, status string, limit int) ([]Entry, error) {
	// P4-1: Atomic claim with FOR UPDATE SKIP LOCKED + worker_id stamping.
	// This prevents multiple cloud-api instances from selecting the same rows
	// and submitting duplicate chain transactions. The claim is performed in a
	// short transaction: SELECT rows → UPDATE SET worker_id → COMMIT. After
	// processing, updateStatus clears worker_id back to ''.
	tx, err := w.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT id, subject_type, subject_id, payload_hash, status, COALESCE(tx_hash, ''),
		       block_number, retry_count, COALESCE(last_error, ''), created_at, updated_at
		FROM governance_anchor_outbox
		WHERE status = ?
		  AND worker_id = ''
		ORDER BY id ASC
		LIMIT ?
		FOR UPDATE SKIP LOCKED
	`, status, limit)
	if err != nil {
		return nil, err
	}

	var entries []Entry
	var ids []int64
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.SubjectType, &e.SubjectID, &e.PayloadHash,
			&e.Status, &e.TxHash, &e.BlockNumber, &e.RetryCount,
			&e.LastError, &e.CreatedAt, &e.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		entries = append(entries, e)
		ids = append(ids, e.ID)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}

	// Stamp the claimed rows with this worker's ID so no other instance can
	// pick them up while we process them.
	placeholders := make([]string, len(ids))
	args := make([]interface{}, 0, len(ids)+1)
	args = append(args, w.workerID)
	for i, id := range ids {
		placeholders[i] = "?"
		args = append(args, id)
	}
	query := fmt.Sprintf(`
UPDATE governance_anchor_outbox
SET worker_id = ?, updated_at = NOW()
WHERE id IN (%s)
`, strings.Join(placeholders, ","))
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return entries, nil
}

func (w *Worker) submitTx(ctx context.Context, e Entry) {
	if w.registry == nil {
		w.updateStatus(ctx, e.ID, StatusFailed, "CHAIN_CONTRACT_UNAVAILABLE: no chain registry")
		return
	}

	// Verify contracts are deployed
	contractResults := w.registry.VerifyContracts(ctx)
	allMissing := true
	for _, ok := range contractResults {
		if ok {
			allMissing = false
			break
		}
	}
	if allMissing {
		w.updateStatus(ctx, e.ID, StatusFailed, "CHAIN_CONTRACT_UNAVAILABLE: 0 contracts deployed on chain")
		return
	}

	var receipt *besu.TxReceipt
	var err error

	switch e.SubjectType {
	case SubjectVehicleBinding, SubjectGatewayIdentity:
		// Register entity on-chain. Contract requires non-empty publicKeyPem (max 2048 chars).
		receipt, err = w.registry.RegisterEntity(ctx, e.SubjectID, "gateway",
			e.PayloadHash, e.PayloadHash, "gateway:vehicle_binding",
			time.Now().Unix(), time.Now().AddDate(5, 0, 0).Unix(), 80, 1)
	case SubjectAuthorization:
		receipt, err = w.registry.GrantAccess(ctx, e.SubjectID, e.PayloadHash, e.SubjectID, 0)
	case SubjectRevocation:
		receipt, err = w.registry.RevokeEntity(ctx, e.SubjectID, "outbox revocation")
	default:
		w.updateStatus(ctx, e.ID, StatusFailed, "unknown subject_type: "+e.SubjectType)
		return
	}

	if err != nil {
		w.updateStatus(ctx, e.ID, StatusRetryPending, "tx submit error: "+err.Error())
		return
	}

	if receipt == nil {
		w.updateStatus(ctx, e.ID, StatusRetryPending, "tx receipt nil")
		return
	}

	// Update to TX_SUBMITTED with tx hash. Clear worker_id so the row can be
	// reclaimed by any worker for receipt polling.
	w.db.ExecContext(ctx, `
		UPDATE governance_anchor_outbox SET status = ?, tx_hash = ?, worker_id = '', updated_at = NOW() WHERE id = ?
	`, StatusTxSubmitted, receipt.Hash, e.ID)
}

func (w *Worker) pollReceipt(ctx context.Context, e Entry) {
	if w.registry == nil || e.TxHash == "" {
		w.updateStatus(ctx, e.ID, StatusFailed, "no tx hash to poll")
		return
	}

	client := w.registry.Client()
	if client == nil {
		w.updateStatus(ctx, e.ID, StatusFailed, "no chain client")
		return
	}

	receipt, err := client.GetTransactionReceipt(ctx, e.TxHash)
	if err != nil {
		w.updateStatus(ctx, e.ID, StatusPendingReceipt, "receipt polling: "+err.Error())
		return
	}
	if receipt == nil {
		w.updateStatus(ctx, e.ID, StatusPendingReceipt, "receipt not yet available")
		return
	}

	if receipt.Status == "0x0" {
		w.updateStatus(ctx, e.ID, StatusFailed, "transaction reverted")
		w.writebackBusinessState(ctx, e, StatusFailed, receipt)
		return
	}

	// receipt.Status == "0x1" -> success
	blockNum, ok := validReceiptBlockNumber(receipt.BlockNumber)
	if !ok || blockNum <= 0 {
		w.updateStatus(ctx, e.ID, StatusPendingReceipt, "invalid block number in receipt")
		return
	}

	// ✅ ANCHORED — clear worker_id (terminal state, no further processing).
	w.db.ExecContext(ctx, `
		UPDATE governance_anchor_outbox
		SET status = ?, block_number = ?, worker_id = '', updated_at = NOW()
		WHERE id = ?
	`, StatusAnchored, blockNum, e.ID)

	// Write back to business tables
	w.writebackBusinessState(ctx, e, StatusAnchored, receipt)
}

func (w *Worker) writebackBusinessState(ctx context.Context, e Entry, newStatus string, receipt *besu.TxReceipt) {
	txHash := ""
	blockNum := sql.NullInt64{}
	if receipt != nil {
		txHash = receipt.Hash
		if bn, ok := validReceiptBlockNumber(receipt.BlockNumber); ok && bn > 0 {
			blockNum = sql.NullInt64{Int64: bn, Valid: true}
		}
	}

	switch e.SubjectType {
	case SubjectVehicleBinding, SubjectGatewayIdentity:
		if newStatus == StatusAnchored {
			w.db.ExecContext(ctx, `
				UPDATE vehicle_gateway_bindings
				SET status = 'ACTIVE', bind_tx_hash = COALESCE(NULLIF(?, ''), bind_tx_hash),
				    bind_block_number = COALESCE(?, bind_block_number), updated_at = NOW()
				WHERE gateway_id = ? AND status != 'ACTIVE'
			`, txHash, blockNum, e.SubjectID)
			w.db.ExecContext(ctx, `
				UPDATE gateways SET status = 'ACTIVE' WHERE gateway_id = ? AND status != 'ACTIVE'
			`, e.SubjectID)
			w.db.ExecContext(ctx, `
				UPDATE gateway_identities SET key_status = 'ACTIVE', updated_at = NOW()
				WHERE gateway_id = ? AND key_status != 'ACTIVE'
			`, e.SubjectID)
			w.db.ExecContext(ctx, `
				UPDATE vehicles v
				JOIN vehicle_gateway_bindings b ON b.vehicle_id = v.vehicle_id
				SET v.status = 'ACTIVE'
				WHERE b.gateway_id = ? AND v.status != 'ACTIVE' AND b.status = 'ACTIVE'
			`, e.SubjectID)
		} else {
			w.db.ExecContext(ctx, `
				UPDATE vehicle_gateway_bindings SET status = ? WHERE gateway_id = ?
			`, newStatus, e.SubjectID)
			w.db.ExecContext(ctx, `
				UPDATE gateway_identities SET key_status = ? WHERE gateway_id = ?
			`, newStatus, e.SubjectID)
		}

	case SubjectAuthorization:
		if newStatus == StatusAnchored {
			w.db.ExecContext(ctx, `
				UPDATE ota_key_grants
				SET status = 'ACTIVE', updated_at = NOW()
				WHERE key_grant_id = ? AND status != 'ACTIVE'
			`, e.SubjectID)
		} else {
			w.db.ExecContext(ctx, `
				UPDATE ota_key_grants SET status = ? WHERE key_grant_id = ?
			`, newStatus, e.SubjectID)
		}

	case SubjectRevocation:
		if newStatus == StatusAnchored {
			w.db.ExecContext(ctx, `
				UPDATE ota_key_grants
				SET revoked = 1, status = 'REVOKED', updated_at = NOW()
				WHERE key_grant_id = ?
			`, e.SubjectID)
			w.db.ExecContext(ctx, `
				UPDATE vehicle_gateway_bindings
				SET status = 'REVOKED', updated_at = NOW()
				WHERE gateway_id = ? AND status = 'ACTIVE'
			`, e.SubjectID)
		}
	}
}

func (w *Worker) updateStatus(ctx context.Context, id int64, status, lastError string) {
	// P4-1: Clear worker_id when updating status so the row can be reclaimed
	// by any worker if it enters a retryable state (RETRY_PENDING, etc.).
	if lastError != "" {
		w.db.ExecContext(ctx, `
		UPDATE governance_anchor_outbox SET status = ?, worker_id = '', last_error = ?, updated_at = NOW() WHERE id = ?
	`, status, lastError, id)
	} else {
		w.db.ExecContext(ctx, `
		UPDATE governance_anchor_outbox SET status = ?, worker_id = '', updated_at = NOW() WHERE id = ?
	`, status, id)
	}
}

func (w *Worker) incrementRetry(ctx context.Context, id int64) {
	w.db.ExecContext(ctx, `
		UPDATE governance_anchor_outbox SET retry_count = retry_count + 1, worker_id = '', updated_at = NOW() WHERE id = ?
	`, id)
}

func validReceiptBlockNumber(bn string) (int64, bool) {
	if bn == "" {
		return 0, false
	}
	// Strip 0x prefix for hex parsing (Sscanf %d would parse "0xNNN" as 0, never reaching the fallback).
	bn = strings.TrimPrefix(bn, "0x")
	bn = strings.TrimPrefix(bn, "0X")
	var n int64
	_, err := fmt.Sscanf(bn, "%x", &n)
	return n, err == nil && n > 0
}
