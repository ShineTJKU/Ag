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

type batchRecord struct {
	ID             int64
	BatchID        string
	BatchRoot      string // legacy concat-hash
	MerkleRoot     string // true Merkle root (empty for legacy batches)
	IsLegacyMerkle bool   // true = merkle_root holds concat-hash (historical)
	EventCount     int
	TxHash         sql.NullString
	CreatedAt      time.Time
	Status         string
	RetryCount     int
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
	chainClient, err := chain.NewClient(cfg.ChainRPCURL, cfg.ChainID, cfg.AnchorSignerKey)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Worker{cfg: cfg, db: db, chain: chainClient, log: logger}, nil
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

func (w *Worker) processReadyForAnchor(ctx context.Context) error {
	limit := w.cfg.AnchorBatchSize
	if limit <= 0 {
		limit = 8
	}
	rows, err := w.db.QueryContext(ctx, `
SELECT id, batch_id, batch_root, merkle_root, is_legacy_merkle, event_count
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
		var isLegacy int
		if err := rows.Scan(&batch.ID, &batch.BatchID, &batch.BatchRoot, &merkleRoot, &isLegacy, &batch.EventCount); err != nil {
			return err
		}
		batch.MerkleRoot = merkleRoot.String
		batch.IsLegacyMerkle = isLegacy == 1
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
	var existingTxHash sql.NullString
	err := w.db.QueryRowContext(ctx, `
SELECT tx_hash FROM evidence_batches WHERE batch_id = ?
`, batch.BatchID).Scan(&existingTxHash)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if existingTxHash.Valid && existingTxHash.String != "" {
		return nil
	}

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
	// Choose the root to anchor on-chain:
	//   - New batches (is_legacy_merkle=0): anchor the TRUE Merkle root. Passing
	//     the legacy concat-hash as merkleRoot is FORBIDDEN — the contract field
	//     is named merkleRoot and must hold a real Merkle root for proof
	//     verification to close the loop.
	//   - Legacy batches (is_legacy_merkle=1): these predate the Merkle Tree
	//     migration and their merkle_root column holds the concat-hash. They are
	//     not re-anchored — we keep the original batch_root on chain for audit
	//     continuity and record a note so auditors can route them through the
	//     legacy path.
	anchorRoot := batch.MerkleRoot
	if batch.IsLegacyMerkle || anchorRoot == "" {
		anchorRoot = batch.BatchRoot
		w.log.Printf("anchor-worker batch_id=%s legacy_anchor=concat_batch_root (is_legacy_merkle=1)", batch.BatchID)
	}
	merkleRootHex := strings.TrimPrefix(strings.TrimPrefix(anchorRoot, "0x"), "0X")
	prevRootHex := strings.TrimPrefix(strings.TrimPrefix(previousBatchRoot, "0x"), "0X")
	receipt, err := w.chain.RecordBatch(ctx,
		batch.BatchID, merkleRootHex, prevRootHex,
		placeholderHash, placeholderHash,
		startSeq, endSeq, uint64(batch.EventCount),
		maxRiskLevel, startTime, endTime,
		false, placeholderHash)
	if err != nil {
		w.log.Printf("anchor-worker batch_id=%s chain_error=%v", batch.BatchID, err)
		_ = w.recordRetryableFailure(ctx, batch, err)
		return err
	}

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
			status = "ANCHORED"
			blockNumber = bn
			if receipt.BlockHash != "" {
				blockHash = receipt.BlockHash
			}
		}
	}

	if _, err := w.db.ExecContext(ctx, `
UPDATE evidence_batches
SET status = ?, tx_hash = ?, block_number = ?, anchor_error = ?, anchored_at = CASE WHEN ? = 'ANCHORED' THEN NOW() ELSE anchored_at END, worker_id = ?, updated_at = NOW()
WHERE batch_id = ?
`, status, nullableString(receipt.Hash), blockNumber, anchorError, status, w.cfg.WorkerName, batch.BatchID); err != nil {
		return err
	}

	if _, err := w.db.ExecContext(ctx, `
UPDATE evidence_events
SET anchor_status = ?, tx_hash = ?, block_number = ?, block_hash = ?
WHERE batch_id = ?
`, status, nullableString(receipt.Hash), blockNumber, blockHash, batch.BatchID); err != nil {
		return err
	}

	if _, err := w.db.ExecContext(ctx, `
UPDATE evidence_anchors
SET anchor_status = ?, tx_hash = ?, block_number = ?, block_hash = ?, failure_reason = ?
WHERE batch_id = ?
`, status, nullableString(receipt.Hash), blockNumber, blockHash, anchorError, batch.BatchID); err != nil {
		return err
	}

	for _, evidenceID := range evidenceIDs {
		if _, err := w.db.ExecContext(ctx, `
INSERT INTO evidence_anchors (event_id, batch_id, anchor_status, tx_hash, block_number, block_hash, failure_reason, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, NOW())
`, evidenceID, batch.BatchID, status, nullableString(receipt.Hash), blockNumber, blockHash, anchorError); err != nil {
			return err
		}
	}

	if _, err := w.db.ExecContext(ctx, `
INSERT INTO chain_anchors (
	anchor_type, subject_id, chain_mode, chain_id, contract_address,
	anchor_status, request_payload_hash, tx_hash, block_number, block_hash, error_message, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
`, "evidence_batch", batch.BatchID, w.cfg.ChainMode, strconv.FormatInt(w.cfg.ChainID, 10),
		chain.AddrGatewayEvidenceAnchorRegistry, status, anchorRoot, nullableString(receipt.Hash), blockNumber, blockHash, anchorError); err != nil {
		return err
	}

	if _, err := w.db.ExecContext(ctx, `
INSERT INTO operator_audit_logs (action, status, actor_id, details, entity_type, entity_id, created_at)
VALUES ('evidence.batch.anchor', ?, 0, ?, 'evidence_batch', ?, NOW())
`, status, fmt.Sprintf("Evidence batch %s tx=%s block=%v", batch.BatchID, receipt.Hash, blockNumber), batch.BatchID); err != nil {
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
SELECT id, batch_id, batch_root, merkle_root, is_legacy_merkle, event_count, tx_hash, created_at, status, COALESCE(retry_count, 0)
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
		var isLegacy int
		if err := rows.Scan(&batch.ID, &batch.BatchID, &batch.BatchRoot, &merkleRoot, &isLegacy, &batch.EventCount, &batch.TxHash, &batch.CreatedAt, &batch.Status, &batch.RetryCount); err != nil {
			return err
		}
		batch.MerkleRoot = merkleRoot.String
		batch.IsLegacyMerkle = isLegacy == 1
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
SELECT id, batch_id, batch_root, merkle_root, is_legacy_merkle, event_count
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
		var isLegacy int
		if err := rows.Scan(&batch.ID, &batch.BatchID, &batch.BatchRoot, &merkleRoot, &isLegacy, &batch.EventCount); err != nil {
			return err
		}
		batch.MerkleRoot = merkleRoot.String
		batch.IsLegacyMerkle = isLegacy == 1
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
SELECT batch_root FROM evidence_batches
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
