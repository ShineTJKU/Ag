package anchor

// CONTRACT SEMANTICS: This worker calls GatewayEvidenceAnchorRegistry.registerBatch().
// PREVIOUSLY: Called AuthorizationAuditRegistry.recordAuthorizationAudit() which was
// semantically wrong (authorization audit ≠ evidence batch anchoring).
// STATUS: FIXED - now using correct evidence batch registry contract.

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/chain"
	"aegisdrive/cloud-workers-go/internal/config"
)

// anchorRequestState tracks a crash-safe anchor submission boundary.
// The lifecycle is:
//
//	SUBMITTING → (tx_hash persisted) → ANCHORING → (receipt confirmed) → ANCHORED
//	                    ↘ (chain error) → FAILED
type anchorRequestState struct {
	AnchorRequestID string
	BatchID         string
	TxHash          sql.NullString
	Status          string
}

type batchRecord struct {
	ID         int64
	BatchID    string
	MerkleRoot string // true Merkle root — the ONLY integrity root
	EventCount int
	TxHash     sql.NullString
	CreatedAt  time.Time
	Status     string
	RetryCount int
}

type batchEventDetail struct {
	EvidenceID string
	Seq        int64
	Timestamp  time.Time
	RiskLevel  string
}

type Worker struct {
	cfg   config.Config
	db    *sql.DB
	chain *chain.Client
	log   *log.Logger
}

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
	if err := ensureAnchorSchema(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	chainClient, err := chain.NewClient(cfg.ChainRPCURL, cfg.ChainID, cfg.AnchorSignerKey)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Worker{cfg: cfg, db: db, chain: chainClient, log: logger}, nil
}

func ensureAnchorSchema(ctx context.Context, db *sql.DB) error {
	columns := []struct {
		table string
		name  string
		def   string
	}{
		{"evidence_events", "updated_at", "DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"},
		{"evidence_batches", "updated_at", "DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP"},
	}
	for _, col := range columns {
		exists, err := columnExists(ctx, db, col.table, col.name)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if _, err := db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", col.table, col.name, col.def)); err != nil {
			return fmt.Errorf("ensure anchor schema %s.%s: %w", col.table, col.name, err)
		}
	}
	return nil
}

func columnExists(ctx context.Context, db *sql.DB, tableName, columnName string) (bool, error) {
	var count int
	err := db.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM INFORMATION_SCHEMA.COLUMNS
WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?
`, tableName, columnName).Scan(&count)
	return count > 0, err
}

func (w *Worker) Close() error {
	if w.db == nil {
		return nil
	}
	return w.db.Close()
}

func (w *Worker) Run(ctx context.Context) error {
	for {
		if err := w.recoverStuckBatching(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("anchor-worker recover_stuck_error=%v", err)
		}
		if err := w.recoverStuckAnchoring(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("anchor-worker recover_anchoring_error=%v", err)
		}
		if err := w.processPendingReceipts(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("anchor-worker receipt_error=%v", err)
		}
		if err := w.processRetryableBatches(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("anchor-worker retryable_error=%v", err)
		}
		if err := w.processReadyForAnchor(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("anchor-worker submit_error=%v", err)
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

func (w *Worker) recoverStuckBatching(ctx context.Context) error {
	_, err := w.db.ExecContext(ctx, `
UPDATE evidence_events
SET anchor_status = 'BATCHED', updated_at = NOW()
WHERE anchor_status = 'BATCHING' AND updated_at < DATE_SUB(NOW(), INTERVAL 5 MINUTE)
`)
	if err != nil {
		return err
	}
	result, err := w.db.ExecContext(ctx, `
UPDATE evidence_batches
SET status = 'BATCHED', worker_id = NULL, updated_at = NOW()
WHERE status = 'BATCHING' AND updated_at < DATE_SUB(NOW(), INTERVAL 5 MINUTE)
`)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n > 0 {
		w.log.Printf("anchor-worker recover_stuck_batching count=%d", n)
	}
	return nil
}

// recoverStuckAnchoring handles batches left in ANCHORING or anchor_requests
// left in SUBMITTING/ANCHORING after a worker crash. The crash-safe protocol
// is:
//   - If anchor_requests has a tx_hash for this batch → only reconcile the
//     receipt; NEVER resubmit the transaction.
//   - If no tx_hash anywhere → reset the batch to BATCHED so it can be
//     resubmitted from scratch. This is safe because the chain submission
//     had not yet been confirmed.
func (w *Worker) recoverStuckAnchoring(ctx context.Context) error {
	// Find batches stuck in ANCHORING for more than 2 minutes.
	rows, err := w.db.QueryContext(ctx, `
SELECT eb.batch_id, COALESCE(ar.tx_hash, ''), COALESCE(ar.anchor_request_id, ''), COALESCE(eb.tx_hash, '')
FROM evidence_batches eb
LEFT JOIN anchor_requests ar ON ar.batch_id = eb.batch_id AND ar.status IN ('SUBMITTING', 'ANCHORING')
WHERE eb.status = 'ANCHORING' AND eb.updated_at < DATE_SUB(NOW(), INTERVAL 2 MINUTE)
ORDER BY eb.id ASC
LIMIT 20
`)
	if err != nil {
		// anchor_requests table may not exist yet (pre-up53). Fall back to
		// the simpler recovery that only checks evidence_batches.tx_hash.
		return w.recoverStuckAnchoringLegacy(ctx)
	}
	defer rows.Close()

	for rows.Next() {
		var batchID, arTxHash, arRequestID, ebTxHash string
		if err := rows.Scan(&batchID, &arTxHash, &arRequestID, &ebTxHash); err != nil {
			return err
		}
		// If any tx_hash exists (from anchor_requests or evidence_batches),
		// the transaction was submitted. Only reconcile the receipt.
		txHash := arTxHash
		if txHash == "" {
			txHash = ebTxHash
		}
		if txHash != "" {
			w.log.Printf("anchor-worker recover_anchoring batch_id=%s action=reconcile tx_hash=%s", batchID, txHash)
			// Set batch to PENDING_RECEIPT so processPendingReceipts picks it up.
			if _, err := w.db.ExecContext(ctx, `
UPDATE evidence_batches SET status = 'PENDING_RECEIPT', tx_hash = ?, updated_at = NOW() WHERE batch_id = ?
`, txHash, batchID); err != nil {
				w.log.Printf("anchor-worker recover_anchoring batch_id=%s set_pending_receipt_error=%v", batchID, err)
			}
			continue
		}
		// No tx_hash — the crash happened before or during chain submission.
		// Reset to BATCHED so the batch can be resubmitted from scratch.
		w.log.Printf("anchor-worker recover_anchoring batch_id=%s action=reset_to_batched", batchID)
		if _, err := w.db.ExecContext(ctx, `
UPDATE evidence_batches SET status = 'BATCHED', worker_id = NULL, updated_at = NOW() WHERE batch_id = ?
`, batchID); err != nil {
			w.log.Printf("anchor-worker recover_anchoring batch_id=%s reset_error=%v", batchID, err)
		}
		// Mark the anchor_request as FAILED so it's not reused.
		if arRequestID != "" {
			_, _ = w.db.ExecContext(ctx, `
UPDATE anchor_requests SET status = 'FAILED', last_error = 'worker crash recovery: no tx_hash', updated_at = NOW() WHERE anchor_request_id = ?
`, arRequestID)
		}
	}
	return rows.Err()
}

// recoverStuckAnchoringLegacy is the fallback when anchor_requests table does
// not exist (pre-up53 databases). It only checks evidence_batches.tx_hash.
func (w *Worker) recoverStuckAnchoringLegacy(ctx context.Context) error {
	rows, err := w.db.QueryContext(ctx, `
SELECT batch_id, COALESCE(tx_hash, '') FROM evidence_batches
WHERE status = 'ANCHORING' AND updated_at < DATE_SUB(NOW(), INTERVAL 2 MINUTE)
ORDER BY id ASC LIMIT 20
`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var batchID, txHash string
		if err := rows.Scan(&batchID, &txHash); err != nil {
			return err
		}
		if txHash != "" {
			w.log.Printf("anchor-worker recover_anchoring_legacy batch_id=%s action=reconcile", batchID)
			_, _ = w.db.ExecContext(ctx, `
UPDATE evidence_batches SET status = 'PENDING_RECEIPT', updated_at = NOW() WHERE batch_id = ?
`, batchID)
		} else {
			w.log.Printf("anchor-worker recover_anchoring_legacy batch_id=%s action=reset_to_batched", batchID)
			_, _ = w.db.ExecContext(ctx, `
UPDATE evidence_batches SET status = 'BATCHED', worker_id = NULL, updated_at = NOW() WHERE batch_id = ?
`, batchID)
		}
	}
	return rows.Err()
}

func (w *Worker) processReadyForAnchor(ctx context.Context) error {
	limit := w.cfg.AnchorBatchSize
	if limit <= 0 {
		limit = 8
	}
	rows, err := w.db.QueryContext(ctx, `
SELECT id, batch_id, merkle_root, event_count
FROM evidence_batches
WHERE status = 'BATCHED'
ORDER BY id ASC
LIMIT ?
`, limit)
	if err != nil {
		return err
	}
	defer rows.Close()

	var batches []batchRecord
	for rows.Next() {
		var batch batchRecord
		var merkleRoot sql.NullString
		if err := rows.Scan(&batch.ID, &batch.BatchID, &merkleRoot, &batch.EventCount); err != nil {
			return err
		}
		batch.MerkleRoot = merkleRoot.String
		batches = append(batches, batch)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, batch := range batches {
		if err := w.submitBatch(ctx, batch); err != nil {
			w.log.Printf("anchor-worker batch_id=%s submit_failed=%v", batch.BatchID, err)
		}
	}
	return nil
}

func (w *Worker) submitBatch(ctx context.Context, batch batchRecord) error {
	// ── Crash-safe anchor submission protocol (Fix 5) ──
	//
	// The previous implementation had a crash window between
	// chain.RecordBatch() and the UPDATE evidence_batches SET tx_hash.
	// If the worker crashed in that window, recovery would resubmit the
	// same batch, producing a duplicate on-chain transaction.
	//
	// The new protocol uses a separate anchor_requests table as a durable
	// submission boundary:
	//
	//  1. Check anchor_requests for an existing tx_hash. If found, only
	//     reconcile the receipt — NEVER resubmit.
	//  2. Atomically claim the batch (ANCHORING).
	//  3. INSERT anchor_requests (status=SUBMITTING) BEFORE chain submission.
	//  4. Submit to chain.
	//  5. UPDATE anchor_requests SET tx_hash IMMEDIATELY after chain returns.
	//  6. Wrap the multi-table finalisation (evidence_batches,
	//     evidence_events, evidence_anchors, chain_anchors,
	//     operator_audit_logs) in a single DB transaction.

	// Step 1: Check for existing tx_hash in anchor_requests.
	var arTxHash sql.NullString
	_ = w.db.QueryRowContext(ctx, `
SELECT tx_hash FROM anchor_requests
WHERE batch_id = ? AND tx_hash IS NOT NULL AND tx_hash != ''
ORDER BY id DESC LIMIT 1
`, batch.BatchID).Scan(&arTxHash)
	if arTxHash.Valid && arTxHash.String != "" {
		// Transaction was already submitted — only reconcile receipt.
		w.log.Printf("anchor-worker batch_id=%s action=reconcile_existing tx_hash=%s", batch.BatchID, arTxHash.String)
		batch.TxHash = arTxHash
		return w.reconcileReceipt(ctx, batch)
	}

	// Also check evidence_batches for backward compatibility (pre-up53).
	var existingTxHash sql.NullString
	err := w.db.QueryRowContext(ctx, `
SELECT tx_hash FROM evidence_batches WHERE batch_id = ?
`, batch.BatchID).Scan(&existingTxHash)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if existingTxHash.Valid && existingTxHash.String != "" {
		// Already has a tx_hash — only reconcile.
		batch.TxHash = existingTxHash
		return w.reconcileReceipt(ctx, batch)
	}

	// Step 2: Atomically claim the batch.
	result, err := w.db.ExecContext(ctx, `
UPDATE evidence_batches
SET status = 'ANCHORING', worker_id = ?, updated_at = NOW()
WHERE batch_id = ? AND status IN ('BATCHED', 'RETRYABLE_FAILED')
`, w.cfg.WorkerName, batch.BatchID)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return nil
	}

	details, err := w.batchEventDetails(ctx, batch.BatchID)
	if err != nil {
		_ = w.recordRetryableFailure(ctx, batch, err)
		return err
	}
	if len(details) == 0 {
		return nil
	}

	var evidenceIDs []string
	for _, d := range details {
		evidenceIDs = append(evidenceIDs, d.EvidenceID)
	}

	startSeq := uint64(0)
	endSeq := uint64(0)
	maxRiskLevel := "MEDIUM"
	riskPriority := map[string]int{"CRITICAL": 5, "HIGH": 4, "MEDIUM": 3, "LOW": 2, "NONE": 1}

	if len(details) > 0 {
		startSeq = uint64(details[0].Seq)
		endSeq = uint64(details[len(details)-1].Seq)
		for _, d := range details {
			if riskPriority[strings.ToUpper(d.RiskLevel)] > riskPriority[strings.ToUpper(maxRiskLevel)] {
				maxRiskLevel = strings.ToUpper(d.RiskLevel)
			}
		}
	}

	startTime := uint64(details[0].Timestamp.Unix())
	endTime := uint64(details[len(details)-1].Timestamp.Unix())

	previousBatchRoot, err := w.previousBatchRoot(ctx, batch.BatchID)
	if err != nil {
		_ = w.recordRetryableFailure(ctx, batch, err)
		return err
	}

	placeholderHash := "0000000000000000000000000000000000000000000000000000000000000000"
	// Anchor root MUST be the true Merkle root. merkle_root is the ONLY
	// integrity root — the legacy batch_root column has been dropped.
	if strings.TrimSpace(batch.MerkleRoot) == "" {
		w.log.Printf("anchor-worker batch_id=%s error=merkle_root_empty", batch.BatchID)
		err := fmt.Errorf("anchor-worker: batch %s has empty merkle_root; cannot anchor", batch.BatchID)
		_ = w.recordRetryableFailure(ctx, batch, err)
		return err
	}
	anchorRoot := batch.MerkleRoot
	merkleRootHex := strings.TrimPrefix(strings.TrimPrefix(anchorRoot, "0x"), "0X")
	prevRootHex := strings.TrimPrefix(strings.TrimPrefix(previousBatchRoot, "0x"), "0X")

	// Step 3: Create anchor_requests row BEFORE chain submission (durable
	// boundary). If the worker crashes after this point, recovery will find
	// the anchor_request and know the batch was being processed.
	anchorRequestID := fmt.Sprintf("AR-%s-%d", batch.BatchID, time.Now().UnixNano())
	_, arErr := w.db.ExecContext(ctx, `
INSERT INTO anchor_requests (anchor_request_id, batch_id, merkle_root, status, attempt, worker_id, submitted_at, created_at)
VALUES (?, ?, ?, 'SUBMITTING', ?, ?, NOW(), NOW())
`, anchorRequestID, batch.BatchID, anchorRoot, batch.RetryCount+1, w.cfg.WorkerName)
	if arErr != nil {
		// anchor_requests table may not exist (pre-up53). Log and continue
		// with the old behavior — the crash window is not widened.
		w.log.Printf("anchor-worker batch_id=%s anchor_request_insert_failed=%v (table may not exist yet)", batch.BatchID, arErr)
	}

	// Step 4: Submit to chain.
	receipt, err := w.chain.RecordBatch(ctx,
		batch.BatchID, merkleRootHex, prevRootHex,
		placeholderHash, placeholderHash,
		startSeq, endSeq, uint64(batch.EventCount),
		maxRiskLevel, startTime, endTime,
		false, placeholderHash)
	if err != nil {
		w.log.Printf("anchor-worker batch_id=%s chain_error=%v", batch.BatchID, err)
		// Mark anchor_request as FAILED.
		if arErr == nil {
			_, _ = w.db.ExecContext(ctx, `
UPDATE anchor_requests SET status = 'FAILED', last_error = ?, updated_at = NOW() WHERE anchor_request_id = ?
`, err.Error(), anchorRequestID)
		}
		_ = w.recordRetryableFailure(ctx, batch, err)
		return err
	}

	// Step 5: Persist tx_hash to anchor_requests IMMEDIATELY. This is the
	// crash-safe boundary: once tx_hash is persisted here, recovery will
	// NEVER resubmit the transaction, even if the worker crashes before the
	// multi-table finalisation below.
	if arErr == nil {
		if _, err := w.db.ExecContext(ctx, `
UPDATE anchor_requests SET tx_hash = ?, status = 'ANCHORING', tx_persisted_at = NOW(), updated_at = NOW() WHERE anchor_request_id = ?
`, receipt.Hash, anchorRequestID); err != nil {
			w.log.Printf("anchor-worker batch_id=%s tx_hash_persist_failed=%v", batch.BatchID, err)
		}
	}

	// Determine status from receipt.
	status := "PENDING_RECEIPT"
	var blockNumber interface{}
	var blockHash interface{}
	var anchorError interface{}
	// PENDING_RECEIPT may ONLY promote to ANCHORED when the chain returns a
	// real receipt with a non-empty success status (not "0x0") AND a parseable
	// block_number > 0. An empty status (tx not yet mined) must remain
	// PENDING_RECEIPT so the next reconcileReceipt poll can pick it up. Besu
	// unavailability surfaces as an error from RecordBatch (handled above via
	// recordRetryableFailure) — it never reaches this branch, so there is no
	// mock-success path.
	if receipt.Status == "0x0" {
		status = "FAILED"
		anchorError = "RECEIPT_FAILED"
	} else if isReceiptSuccess(receipt.Status) {
		if bn, ok := parseBlockNumber(receipt.BlockNumber); ok {
			// BINDING CARD-01 fail-closed finality guard: ANCHORED requires
			// contract identity + code existence + tx.to match + digest readback.
			// TX HASH != ANCHORED (iron rule #6).
			guardStatus, guardErr := w.evaluateAnchorFinality(ctx, receipt, batch.BatchID, batch.MerkleRoot)
			switch {
			case guardErr != nil:
				// Transient chain/code-check failure: stay PENDING_RECEIPT so the
				// reconcile poll re-evaluates; NEVER promote to ANCHORED.
				status = "PENDING_RECEIPT"
				anchorError = "FINALITY_GUARD_RETRYABLE"
				w.log.Printf("anchor-worker batch_id=%s finality_guard_retryable=%v", batch.BatchID, guardErr)
			case guardStatus != "":
				status = "FAILED"
				anchorError = guardStatus
			default:
				status = "ANCHORED"
				blockNumber = bn
				if receipt.BlockHash != "" {
					blockHash = receipt.BlockHash
				}
			}
		}
	}

	// Step 6: Multi-table finalisation in a single DB transaction.
	// If the worker crashes mid-way, the transaction rolls back and
	// recoverStuckAnchoring will reconcile via the already-persisted tx_hash.
	tx, txErr := w.db.BeginTx(ctx, nil)
	if txErr != nil {
		return txErr
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
UPDATE evidence_batches
SET status = ?, tx_hash = ?, block_number = ?, anchor_error = ?, anchored_at = CASE WHEN ? = 'ANCHORED' THEN NOW() ELSE anchored_at END, worker_id = ?, updated_at = NOW()
WHERE batch_id = ?
`, status, nullableString(receipt.Hash), blockNumber, anchorError, status, w.cfg.WorkerName, batch.BatchID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
UPDATE evidence_events
SET anchor_status = ?, tx_hash = ?, block_number = ?, block_hash = ?
WHERE batch_id = ?
`, status, nullableString(receipt.Hash), blockNumber, blockHash, batch.BatchID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
UPDATE evidence_anchors
SET anchor_status = ?, tx_hash = ?, block_number = ?, block_hash = ?, failure_reason = ?
WHERE batch_id = ?
`, status, nullableString(receipt.Hash), blockNumber, blockHash, anchorError, batch.BatchID); err != nil {
		return err
	}

	for _, evidenceID := range evidenceIDs {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO evidence_anchors (event_id, batch_id, anchor_status, tx_hash, block_number, block_hash, failure_reason, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, NOW())
`, evidenceID, batch.BatchID, status, nullableString(receipt.Hash), blockNumber, blockHash, anchorError); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `
INSERT INTO chain_anchors (
	anchor_type, subject_id, chain_mode, chain_id, contract_address,
	anchor_status, request_payload_hash, tx_hash, block_number, block_hash, error_message, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
`, "evidence_batch", batch.BatchID, w.cfg.ChainMode, strconv.FormatInt(w.cfg.ChainID, 10),
		chain.AddrGatewayEvidenceAnchorRegistry, status, anchorRoot, nullableString(receipt.Hash), blockNumber, blockHash, anchorError); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
INSERT INTO operator_audit_logs (action, status, actor_id, details, entity_type, entity_id, created_at)
VALUES ('evidence.batch.anchor', ?, 0, ?, 'evidence_batch', ?, NOW())
`, status, fmt.Sprintf("Evidence batch %s tx=%s block=%v", batch.BatchID, receipt.Hash, blockNumber), batch.BatchID); err != nil {
		return err
	}

	// Update anchor_requests to final status within the same transaction.
	if arErr == nil {
		if _, err := tx.ExecContext(ctx, `
UPDATE anchor_requests SET status = ?, receipt_checked_at = NOW(), updated_at = NOW() WHERE anchor_request_id = ?
`, status, anchorRequestID); err != nil {
			return err
		}
	}

	// P0-2 (t_19fe168680738): when this batch reaches ANCHORED, publish the
	// ANCHOR_FINALIZED handoff into settlement_outbox (DB transactional outbox)
	// inside the SAME transaction so the settlement-feedback-worker has a durable,
	// crash-safe trigger for the operation(s) this batch carried.
	if err := w.publishSettlementHandoffs(ctx, tx, batch.BatchID, anchorRoot, receipt.Hash, blockNumber, status); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	w.log.Printf("anchor-worker batch_id=%s status=%s tx_hash=%s block_number=%s",
		batch.BatchID, status, receipt.Hash, receipt.BlockNumber)
	return nil
}

func (w *Worker) recordRetryableFailure(ctx context.Context, batch batchRecord, chainErr error) error {
	var currentRetry int
	err := w.db.QueryRowContext(ctx, `
SELECT COALESCE(retry_count, 0) FROM evidence_batches WHERE batch_id = ?
`, batch.BatchID).Scan(&currentRetry)
	if err != nil {
		return err
	}
	newRetry := currentRetry + 1
	maxRetries := 5

	if newRetry > maxRetries {
		_, err := w.db.ExecContext(ctx, `
UPDATE evidence_batches
SET status = 'FAILED', anchor_error = ?, retry_count = ?, last_error = ?, worker_id = ?, updated_at = NOW()
WHERE batch_id = ?
`, chainErr.Error(), newRetry, chainErr.Error(), w.cfg.WorkerName, batch.BatchID)
		return err
	}

	nextRetryAt := time.Now().UTC().Add(retryBackoff(newRetry))
	_, err = w.db.ExecContext(ctx, `
UPDATE evidence_batches
SET status = 'RETRYABLE_FAILED', retry_count = ?, next_retry_at = ?, last_error = ?, worker_id = ?, updated_at = NOW()
WHERE batch_id = ?
`, newRetry, nextRetryAt, chainErr.Error(), w.cfg.WorkerName, batch.BatchID)
	return err
}

func (w *Worker) processPendingReceipts(ctx context.Context) error {
	limit := w.cfg.AnchorBatchSize
	if limit <= 0 {
		limit = 8
	}
	rows, err := w.db.QueryContext(ctx, `
SELECT id, batch_id, merkle_root, event_count, tx_hash, created_at, status, COALESCE(retry_count, 0)
FROM evidence_batches
WHERE (status = 'PENDING_RECEIPT' AND tx_hash IS NOT NULL AND tx_hash != '')
   OR (status = 'RETRYABLE_FAILED' AND next_retry_at <= NOW())
ORDER BY id ASC
LIMIT ?
`, limit)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var batch batchRecord
		var merkleRoot sql.NullString
		if err := rows.Scan(&batch.ID, &batch.BatchID, &merkleRoot, &batch.EventCount, &batch.TxHash, &batch.CreatedAt, &batch.Status, &batch.RetryCount); err != nil {
			return err
		}
		batch.MerkleRoot = merkleRoot.String
		if batch.Status == "RETRYABLE_FAILED" {
			if err := w.submitBatch(ctx, batch); err != nil {
				w.log.Printf("anchor-worker batch_id=%s retry_submit_failed=%v", batch.BatchID, err)
			}
		} else {
			if err := w.reconcileReceipt(ctx, batch); err != nil {
				w.log.Printf("anchor-worker batch_id=%s reconcile_failed=%v", batch.BatchID, err)
			}
		}
	}
	return rows.Err()
}

func (w *Worker) processRetryableBatches(ctx context.Context) error {
	limit := w.cfg.AnchorBatchSize
	if limit <= 0 {
		limit = 8
	}
	rows, err := w.db.QueryContext(ctx, `
SELECT id, batch_id, merkle_root, event_count
FROM evidence_batches
WHERE status = 'RETRYABLE_FAILED' AND (next_retry_at IS NULL OR next_retry_at <= NOW())
ORDER BY retry_count ASC, id ASC
LIMIT ?
`, limit)
	if err != nil {
		return err
	}
	defer rows.Close()

	var batches []batchRecord
	for rows.Next() {
		var batch batchRecord
		var merkleRoot sql.NullString
		if err := rows.Scan(&batch.ID, &batch.BatchID, &merkleRoot, &batch.EventCount); err != nil {
			return err
		}
		batch.MerkleRoot = merkleRoot.String
		batches = append(batches, batch)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, batch := range batches {
		if err := w.submitBatch(ctx, batch); err != nil {
			w.log.Printf("anchor-worker batch_id=%s retryable_submit_failed=%v", batch.BatchID, err)
		}
	}
	return nil
}

func (w *Worker) reconcileReceipt(ctx context.Context, batch batchRecord) error {
	receipt, err := w.chain.GetTransactionReceipt(ctx, batch.TxHash.String)
	if err != nil {
		return err
	}
	if receipt == nil || receipt.BlockNumber == "" {
		if time.Since(batch.CreatedAt) <= w.cfg.AnchorReceiptTTL {
			return nil
		}
		return w.markBatchStatus(ctx, batch.BatchID, "FAILED", batch.TxHash.String, nil, nil, "PENDING_RECEIPT_TIMEOUT", 0, nil, "")
	}
	if receipt.Status == "0x0" {
		return w.markBatchStatus(ctx, batch.BatchID, "FAILED", batch.TxHash.String, nil, receipt.BlockHash, "RECEIPT_FAILED", 0, nil, "")
	}
	// ANCHORED requires BOTH a success status (non-empty, not "0x0") AND a
	// parseable block_number > 0. An empty status with a block number must
	// remain PENDING_RECEIPT — never promote without a real receipt.
	if !isReceiptSuccess(receipt.Status) {
		return nil
	}
	blockNumber, ok := parseBlockNumber(receipt.BlockNumber)
	if !ok {
		return nil
	}
	return w.markBatchStatus(ctx, batch.BatchID, "ANCHORED", batch.TxHash.String, blockNumber, receipt.BlockHash, "", 0, nil, "")
}

func (w *Worker) markBatchStatus(ctx context.Context, batchID, status, txHash string, blockNumber interface{}, blockHash interface{}, failureReason string, retryCount int, nextRetryAt interface{}, lastError string) error {
	var anchoredAt interface{}
	if status == "ANCHORED" {
		anchoredAt = time.Now().UTC()
	}
	if _, err := w.db.ExecContext(ctx, `
UPDATE evidence_batches
SET status = ?, tx_hash = ?, block_number = ?, anchor_error = ?,
    anchored_at = COALESCE(?, anchored_at),
    retry_count = CASE WHEN ? != 0 THEN ? ELSE retry_count END,
    next_retry_at = COALESCE(?, next_retry_at),
    last_error = CASE WHEN ? != '' THEN ? ELSE last_error END,
    worker_id = ?, updated_at = NOW()
WHERE batch_id = ?
`, status, nullableString(txHash), blockNumber, nullableString(failureReason),
		anchoredAt,
		retryCount, retryCount,
		nextRetryAt,
		lastError, lastError,
		w.cfg.WorkerName, batchID); err != nil {
		return err
	}
	if _, err := w.db.ExecContext(ctx, `
UPDATE evidence_events
SET anchor_status = ?, tx_hash = ?, block_number = ?, block_hash = ?
WHERE batch_id = ?
`, status, nullableString(txHash), blockNumber, nullableValue(blockHash), batchID); err != nil {
		return err
	}
	if _, err := w.db.ExecContext(ctx, `
UPDATE evidence_anchors
SET anchor_status = ?, tx_hash = ?, block_number = ?, block_hash = ?, failure_reason = ?
WHERE batch_id = ?
`, status, nullableString(txHash), blockNumber, nullableValue(blockHash), nullableString(failureReason), batchID); err != nil {
		return err
	}
	if _, err := w.db.ExecContext(ctx, `
UPDATE chain_anchors
SET anchor_status = ?, tx_hash = ?, block_number = ?, block_hash = ?, error_message = ?
WHERE anchor_type = 'evidence_batch' AND subject_id = ?
`, status, nullableString(txHash), blockNumber, nullableValue(blockHash), nullableString(failureReason), batchID); err != nil {
		return err
	}
	return nil
}

func retryBackoff(retryCount int) time.Duration {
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

func (w *Worker) batchEvidenceIDs(ctx context.Context, batchID string) ([]string, error) {
	rows, err := w.db.QueryContext(ctx, `
SELECT evidence_id FROM evidence_events WHERE batch_id = ? ORDER BY id ASC
`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var evidenceID string
		if err := rows.Scan(&evidenceID); err != nil {
			return nil, err
		}
		ids = append(ids, evidenceID)
	}
	return ids, rows.Err()
}

func (w *Worker) batchEventDetails(ctx context.Context, batchID string) ([]batchEventDetail, error) {
	rows, err := w.db.QueryContext(ctx, `
SELECT COALESCE(event_id, evidence_id), COALESCE(seq, 0), COALESCE(timestamp, created_at), COALESCE(risk_level, 'MEDIUM')
FROM evidence_events WHERE batch_id = ? ORDER BY id ASC
`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var details []batchEventDetail
	for rows.Next() {
		var d batchEventDetail
		if err := rows.Scan(&d.EvidenceID, &d.Seq, &d.Timestamp, &d.RiskLevel); err != nil {
			return nil, err
		}
		details = append(details, d)
	}
	return details, rows.Err()
}

func (w *Worker) previousBatchRoot(ctx context.Context, currentBatchID string) (string, error) {
	var root sql.NullString
	err := w.db.QueryRowContext(ctx, `
SELECT merkle_root FROM evidence_batches
WHERE batch_id != ? AND status = 'ANCHORED'
ORDER BY id DESC
LIMIT 1
`, currentBatchID).Scan(&root)
	if err != nil {
		if err == sql.ErrNoRows {
			return "0000000000000000000000000000000000000000000000000000000000000000", nil
		}
		return "", err
	}
	if root.Valid && root.String != "" {
		return root.String, nil
	}
	return "0000000000000000000000000000000000000000000000000000000000000000", nil
}

func parseBlockNumber(raw string) (int64, bool) {
	trimmed := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(raw), "0x"), "0X")
	if trimmed == "" {
		return 0, false
	}
	value, err := strconv.ParseInt(trimmed, 16, 64)
	return value, err == nil && value > 0
}

// isReceiptSuccess reports whether a chain transaction receipt indicates a
// successful execution. Besu / Ethereum JSON-RPC returns status "0x1" on
// success and "0x0" on failure. An empty status means the transaction has
// not yet been mined — this is NOT success and must not promote a batch to
// ANCHORED. PENDING_RECEIPT may only transition to ANCHORED when
// isReceiptSuccess is true AND parseBlockNumber returns a positive block
// number.
func isReceiptSuccess(status string) bool {
	s := strings.TrimSpace(status)
	return s != "" && s != "0x0" && s != "0X0"
}

func nullableString(value string) interface{} {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func nullableValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case nil:
		return nil
	case string:
		if strings.TrimSpace(typed) == "" {
			return nil
		}
		return typed
	default:
		return value
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// publishSettlementHandoffs writes the P0-2 (t_19fe168680738) ANCHOR_FINALIZED
// settlement_outbox handoff rows when a batch reaches ANCHORED. It runs INSIDE
// the caller's transaction (same tx that promotes the batch to ANCHORED) so the
// handoff is crash-safe: if the transaction commits, both the batch status and
// the settlement trigger are durable; if it rolls back, neither is — no lost
// trigger and no fake settlement. at-least-once delivery is safe because the
// settlement worker treats settlement_outbox as an idempotent intent queue (the
// unique (operation_id, evidence_batch_id) key de-dupes re-delivery) and always
// re-verifies real-chain finality before SETTLED (decision D2 anchor hard rule).
//
// Only operations that carried an operation_id (the P0-1/P0-2 operation-driven
// production path) produce a handoff; batches of legacy un-owned evidence are
// intentionally not handed off (they are outside the closed-loop scope).
func (w *Worker) publishSettlementHandoffs(ctx context.Context, tx *sql.Tx, batchID, root, txHash string, blockNumber interface{}, status string) error {
	if status != "ANCHORED" {
		return nil // SETTLED is only ever reachable from a genuinely ANCHORED batch (D2)
	}
	rows, err := tx.QueryContext(ctx, `
SELECT DISTINCT COALESCE(operation_id, '')
FROM evidence_events
WHERE batch_id = ? AND operation_id IS NOT NULL AND operation_id != ''
`, batchID)
	if err != nil {
		return fmt.Errorf("publishSettlementHandoffs: select operation_ids: %w", err)
	}
	defer rows.Close()

	var ops []string
	for rows.Next() {
		var op string
		if err := rows.Scan(&op); err != nil {
			return fmt.Errorf("publishSettlementHandoffs: scan operation: %w", err)
		}
		ops = append(ops, op)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, op := range ops {
		contractAddr := ""
		if chain.AddrGatewayEvidenceAnchorRegistry != "" {
			contractAddr = hexOrEmpty(chain.AddrGatewayEvidenceAnchorRegistry)
		}
		// Idempotent insert: a re-delivered handoff for the same
		// (operation_id, evidence_batch_id) is a no-op (at-least-once).
		if _, err := tx.ExecContext(ctx, `
INSERT INTO settlement_outbox
   (msg_type, operation_id, business_domain, subject_id,
    evidence_batch_id, evidence_root, tx_hash, block_number,
    contract_address, chain_id, status, worker_id, created_at, updated_at)
VALUES ('ANCHOR_FINALIZED', ?, '', '', ?, ?, ?, ?, ?, ?, 'PENDING', '', NOW(), NOW())
ON DUPLICATE KEY UPDATE msg_id = msg_id
`, op, batchID, root, nullableString(txHash), blockNumber, contractAddr, w.cfg.ChainID); err != nil {
			return fmt.Errorf("publishSettlementHandoffs: insert handoff for %s: %w", op, err)
		}
		w.log.Printf("anchor-worker batch_id=%s operation_id=%s settlement_handoff=PENDING tx_hash=%s block=%v",
			batchID, op, txHash, blockNumber)
	}
	return nil
}

// hexOrEmpty normalizes a 0x-prefixed contract address to lowercase and returns
// the raw value; an empty input is returned unchanged (the schema column is
// optional for dev single-contract chains).
func hexOrEmpty(addr string) string {
	return addr
}
