package outbox

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
	"aegisdrive/cloud-api-go/internal/infrastructure/crypto"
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
	PayloadJSON string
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
// It is kept for callers that only carry a payload hash; new identity
// registration callers SHOULD use EnqueueWithPayload so the chain worker can
// resolve the real public key from the trusted identity record.
func (w *Writer) Enqueue(ctx context.Context, subjectType, subjectID string, payloadHash string) (int64, error) {
	return w.EnqueueWithPayload(ctx, subjectType, subjectID, payloadHash, "")
}

// EnqueueWithPayload inserts a new outbox entry with an optional structured
// payload (JSON) carrying the stable identity reference. payloadJSON is stored
// verbatim; the chain worker uses subject_id + payload_json to resolve the
// trusted identity record. payloadHash remains the event digest for integrity
// but is NEVER used as identity material.
func (w *Writer) EnqueueWithPayload(ctx context.Context, subjectType, subjectID string, payloadHash string, payloadJSON string) (int64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	var result sql.Result
	var err error
	if payloadJSON != "" {
		result, err = w.db.ExecContext(ctx, `
			INSERT INTO governance_anchor_outbox (subject_type, subject_id, payload_hash, payload_json, status, retry_count, created_at, updated_at)
			VALUES (?, ?, ?, CAST(? AS JSON), ?, 0, NOW(), NOW())
		`, subjectType, subjectID, payloadHash, payloadJSON, StatusPendingSubmit)
	} else {
		result, err = w.db.ExecContext(ctx, `
			INSERT INTO governance_anchor_outbox (subject_type, subject_id, payload_hash, status, retry_count, created_at, updated_at)
			VALUES (?, ?, ?, ?, 0, NOW(), NOW())
		`, subjectType, subjectID, payloadHash, StatusPendingSubmit)
	}
	if err != nil {
		return 0, fmt.Errorf("outbox enqueue: %w", err)
	}
	id, _ := result.LastInsertId()
	return id, nil
}

// EnqueueWithPayloadTx inserts a new outbox entry inside the caller's
// transaction, so enrollment DB writes and the outbox row commit atomically.
// payloadJSON is stored verbatim (see EnqueueWithPayload).
func (w *Writer) EnqueueWithPayloadTx(ctx context.Context, tx *sql.Tx, subjectType, subjectID string, payloadHash string, payloadJSON string) (int64, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	var result sql.Result
	var err error
	if payloadJSON != "" {
		result, err = tx.ExecContext(ctx, `
			INSERT INTO governance_anchor_outbox (subject_type, subject_id, payload_hash, payload_json, status, retry_count, created_at, updated_at)
			VALUES (?, ?, ?, CAST(? AS JSON), ?, 0, NOW(), NOW())
		`, subjectType, subjectID, payloadHash, payloadJSON, StatusPendingSubmit)
	} else {
		result, err = tx.ExecContext(ctx, `
			INSERT INTO governance_anchor_outbox (subject_type, subject_id, payload_hash, status, retry_count, created_at, updated_at)
			VALUES (?, ?, ?, ?, 0, NOW(), NOW())
		`, subjectType, subjectID, payloadHash, StatusPendingSubmit)
	}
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
		SELECT id, subject_type, subject_id, payload_hash, COALESCE(payload_json, ''), status, COALESCE(tx_hash, ''),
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
		if err := rows.Scan(&e.ID, &e.SubjectType, &e.SubjectID, &e.PayloadHash, &e.PayloadJSON,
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
		// Resolve the REAL public key from the trusted identity record.
		// The outbox event's PayloadHash is an integrity digest of identity
		// metadata — it must NEVER be passed to the contract as the public
		// key. See buildIdentityRegistration.
		rec, loadErr := w.loadGatewayIdentity(ctx, e.SubjectID)
		if loadErr != nil {
			w.updateStatus(ctx, e.ID, StatusFailed, "identity lookup failed: "+loadErr.Error())
			w.updateIdentityChainState(ctx, e.SubjectID, "PERMANENT_FAILED", "", "", "identity lookup failed: "+loadErr.Error())
			return
		}
		entityID, entityType, pubKeyHash, pubKeyPem, permissions, buildErr := buildIdentityRegistration(e.SubjectID, rec)
		if buildErr != nil {
			w.updateStatus(ctx, e.ID, StatusFailed, "identity not verifiable: "+buildErr.Error())
			w.updateIdentityChainState(ctx, e.SubjectID, "PERMANENT_FAILED", "", "", "identity not verifiable: "+buildErr.Error())
			return
		}
		receipt, err = w.registry.RegisterEntity(ctx, entityID, entityType, pubKeyHash, pubKeyPem,
			permissions, time.Now().Unix(), time.Now().AddDate(5, 0, 0).Unix(), 80, 1)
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
		if e.SubjectType == SubjectVehicleBinding || e.SubjectType == SubjectGatewayIdentity {
			w.updateIdentityChainState(ctx, e.SubjectID, "RETRYABLE_FAILED", "", "", "tx submit error: "+err.Error())
		}
		return
	}

	if receipt == nil {
		w.updateStatus(ctx, e.ID, StatusRetryPending, "tx receipt nil")
		if e.SubjectType == SubjectVehicleBinding || e.SubjectType == SubjectGatewayIdentity {
			w.updateIdentityChainState(ctx, e.SubjectID, "RETRYABLE_FAILED", "", "", "tx receipt nil")
		}
		return
	}

	// Update to TX_SUBMITTED with tx hash. Clear worker_id so the row can be
	// reclaimed by any worker for receipt polling.
	w.db.ExecContext(ctx, `
		UPDATE governance_anchor_outbox SET status = ?, tx_hash = ?, worker_id = '', updated_at = NOW() WHERE id = ?
	`, StatusTxSubmitted, receipt.Hash, e.ID)
	if e.SubjectType == SubjectVehicleBinding || e.SubjectType == SubjectGatewayIdentity {
		// Transaction submitted with a real hash: record TX_SUBMITTED on the
		// identity. ACTIVE is only reached after a successful receipt.
		w.updateIdentityChainState(ctx, e.SubjectID, "TX_SUBMITTED", receipt.Hash, "", "tx submitted")
	}
}

// gatewayIdentityRecord is the trusted identity state the outbox worker reads
// from gateway_identities before registering the identity on chain.
type gatewayIdentityRecord struct {
	PublicKeyPem       string
	Fingerprint        string
	KeyStatus          string
	Status             string
	BindingStatus      string
	RevokedAt          sql.NullTime
	ChainRegStatus     string
}

// loadGatewayIdentity reads the trusted gateway identity record for a subject.
func (w *Worker) loadGatewayIdentity(ctx context.Context, gatewayID string) (gatewayIdentityRecord, error) {
	var rec gatewayIdentityRecord
	err := w.db.QueryRowContext(ctx, `
		SELECT COALESCE(public_key_pem, ''), COALESCE(fingerprint, ''),
		       COALESCE(key_status, ''), COALESCE(status, ''), COALESCE(binding_status, ''),
		       revoked_at, COALESCE(chain_registration_status, 'PENDING_CHAIN_REGISTRATION')
		FROM gateway_identities WHERE gateway_id = ?
	`, gatewayID).Scan(&rec.PublicKeyPem, &rec.Fingerprint, &rec.KeyStatus, &rec.Status,
		&rec.BindingStatus, &rec.RevokedAt, &rec.ChainRegStatus)
	return rec, err
}

// buildIdentityRegistration constructs EntityIdentityRegistry.registerEntity
// arguments from the trusted identity record. It FAILS CLOSED when:
//
//   - the identity record is missing/revoked;
//   - the stored public key is not a real parseable key (FINGERPRINT_ONLY,
//     bare fingerprint hash, empty);
//   - the server-recomputed fingerprint does not match the stored fingerprint.
//
// publicKeyHash is the server-computed fingerprint (64 lowercase hex, no 0x
// prefix — the contract requires exactly 64 chars); publicKeyPem is the
// canonical SPKI PEM of the real public key. The outbox event PayloadHash is
// NEVER used as identity material.
func buildIdentityRegistration(subjectID string, rec gatewayIdentityRecord) (entityID, entityType, pubKeyHash, pubKeyPem, permissions string, err error) {
	if rec.KeyStatus == "REVOKED" || rec.RevokedAt.Valid {
		return "", "", "", "", "", errors.New("identity key is revoked")
	}
	if !crypto.IsVerifiablePublicKey(rec.PublicKeyPem) {
		return "", "", "", "", "", fmt.Errorf("stored public key is not a real parseable key (len=%d)", len(rec.PublicKeyPem))
	}
	_, computedFP, pemSPKI, err := crypto.NormalizePublicKey(rec.PublicKeyPem)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("stored public key invalid: %w", err)
	}
	if rec.Fingerprint != "" && !crypto.FingerprintMatches(rec.Fingerprint, computedFP) {
		return "", "", "", "", "", errors.New("stored fingerprint does not match recomputed fingerprint of stored public key")
	}
	return subjectID, "gateway", computedFP, pemSPKI, "gateway:vehicle_binding", nil
}

// updateIdentityChainState writes the on-chain registration lifecycle state
// back to gateway_identities. ACTIVE is only ever written by
// writebackBusinessState after a successful receipt.
func (w *Worker) updateIdentityChainState(ctx context.Context, gatewayID, chainStatus, txHash, blockNumber, lastError string) {
	if gatewayID == "" {
		return
	}
	w.db.ExecContext(ctx, `
		UPDATE gateway_identities
		SET chain_registration_status = ?,
		    chain_tx_hash = COALESCE(NULLIF(?, ''), chain_tx_hash),
		    chain_block_number = COALESCE(?, chain_block_number),
		    chain_registered_at = CASE WHEN ? = 'ACTIVE' THEN NOW() ELSE chain_registered_at END,
		    chain_last_error = CASE WHEN ? != '' THEN ? ELSE chain_last_error END,
		    updated_at = NOW()
		WHERE gateway_id = ?
	`, chainStatus, txHash, nullableBlock(blockNumber), chainStatus, lastError, lastError, gatewayID)
}

// chainStatusForOutboxStatus maps an outbox lifecycle status to the
// gateway_identities.chain_registration_status semantics.
func chainStatusForOutboxStatus(outboxStatus string) string {
	switch outboxStatus {
	case StatusAnchored:
		return "ACTIVE"
	case StatusTxSubmitted, StatusPendingReceipt:
		return "TX_SUBMITTED"
	case StatusRetryPending:
		return "RETRYABLE_FAILED"
	case StatusFailed:
		return "PERMANENT_FAILED"
	default:
		return outboxStatus
	}
}

func nullableBlock(blockNumber string) interface{} {
	if blockNumber == "" {
		return nil
	}
	var n int64
	if _, err := fmt.Sscanf(strings.TrimPrefix(blockNumber, "0x"), "%x", &n); err == nil && n > 0 {
		return n
	}
	return nil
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
			// OWNER DEC-07: GatewayBindingState adopts BOUND; the binding
			// namespace no longer writes ACTIVE (migration up113 converts
			// legacy rows; readers accept BOUND during the compat window).
			w.db.ExecContext(ctx, `
				UPDATE vehicle_gateway_bindings
				SET status = 'BOUND', bind_tx_hash = COALESCE(NULLIF(?, ''), bind_tx_hash),
				    bind_block_number = COALESCE(?, bind_block_number), updated_at = NOW()
				WHERE gateway_id = ? AND status != 'BOUND'
			`, txHash, blockNum, e.SubjectID)
			w.db.ExecContext(ctx, `
				UPDATE gateways SET status = 'ACTIVE' WHERE gateway_id = ? AND status != 'ACTIVE'
			`, e.SubjectID)
			// A real successful receipt is the ONLY path that promotes the
			// identity to ACTIVE. The up50 lifecycle columns are updated
			// together so auth decisions and chain state never diverge.
			// DEC-07: only the binding-status dimension uses BOUND; the other
			// identity dimensions (key_status/status/trust_status/
			// chain_registration_status) legitimately remain ACTIVE/VERIFIED.
			w.db.ExecContext(ctx, `
				UPDATE gateway_identities
				SET key_status = 'ACTIVE', status = 'ACTIVE', binding_status = 'BOUND',
				    trust_status = 'VERIFIED',
				    chain_registration_status = 'ACTIVE',
				    chain_tx_hash = COALESCE(NULLIF(?, ''), chain_tx_hash),
				    chain_block_number = COALESCE(?, chain_block_number),
				    chain_registered_at = NOW(),
				    chain_last_error = NULL,
				    updated_at = NOW()
				WHERE gateway_id = ?
			`, txHash, blockNum, e.SubjectID)
			// CARD-03 / DEC-06: binding finality must NOT mutate the vehicle
			// registration state (VehicleRegistrationState is an independent
			// dimension; REGISTERED != BOUND). The legacy vehicles.status
			// mirror writeback is removed.
		} else {
			// Failure / retry: propagate the failure to the identity lifecycle
			// columns so they never stay at the up50 default ACTIVE.
			chainStatus := chainStatusForOutboxStatus(newStatus)
			w.db.ExecContext(ctx, `
				UPDATE vehicle_gateway_bindings SET status = ? WHERE gateway_id = ?
			`, newStatus, e.SubjectID)
			w.db.ExecContext(ctx, `
				UPDATE gateway_identities
				SET key_status = ?, status = ?, binding_status = ?,
				    chain_registration_status = ?,
				    chain_last_error = CASE WHEN ? != '' THEN ? ELSE chain_last_error END,
				    updated_at = NOW()
				WHERE gateway_id = ?
			`, newStatus, newStatus, newStatus, chainStatus, newStatus, newStatus, e.SubjectID)
		}

	case SubjectAuthorization:
		if newStatus == StatusAnchored {
			w.db.ExecContext(ctx, `
				UPDATE ota_key_grants
				SET status = 'ACTIVE', updated_at = NOW()
				WHERE key_grant_id = ? AND status != 'ACTIVE'
			`, e.SubjectID)
			// PRE-CPDL-GOVAUTH-09: governance authorization grants reach ACTIVE
			// ONLY through this path — a real anchored receipt (the worker's
			// pollReceipt verified receipt success + block>0 before ANCHORED).
			w.db.ExecContext(ctx, `
				UPDATE governance_authorization_grants
				SET state = 'ACTIVE', chain_status = 'ANCHORED',
				    chain_tx_hash = COALESCE(NULLIF(?, ''), chain_tx_hash),
				    chain_block_number = COALESCE(?, chain_block_number),
				    updated_at = NOW()
				WHERE grant_id = ? AND state != 'ACTIVE'
			`, txHash, blockNum, e.SubjectID)
		} else {
			w.db.ExecContext(ctx, `
				UPDATE ota_key_grants SET status = ? WHERE key_grant_id = ?
			`, newStatus, e.SubjectID)
			// Non-anchored: a revert/RPC-down/failed receipt must NEVER promote
			// the grant to ACTIVE — FAILED on terminal failure, otherwise the
			// chain_status reflects the pending/retry state while state stays
			// PENDING_CHAIN.
			grantState := "PENDING_CHAIN"
			if newStatus == StatusFailed {
				grantState = "FAILED"
			}
			w.db.ExecContext(ctx, `
				UPDATE governance_authorization_grants
				SET state = ?, chain_status = ?, updated_at = NOW()
				WHERE grant_id = ? AND state != 'ACTIVE'
			`, grantState, newStatus, e.SubjectID)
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
				WHERE gateway_id = ? AND status IN ('BOUND','ACTIVE')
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
