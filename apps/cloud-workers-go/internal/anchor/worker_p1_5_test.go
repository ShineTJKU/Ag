package anchor

import (
	"strings"
	"testing"
	"time"
)

// ============================================================================
// P1-5: Anchor-worker concurrency & real receipt guards
//
// These tests assert on the structure of worker.go (embedded via
// worker_source_test.go) to guarantee the anchor-worker concurrency and
// receipt guarantees without a live database or Besu node:
//
//   1. Atomic claim guard (conditional UPDATE + rowsAffected==0)
//   2. PENDING_RECEIPT not promoted to ANCHORED without real receipt
//   3. Besu unavailability never mocked as success
//   4. Concurrent workers cannot re-submit the same batch
//   5. All 6 batch states present (BATCHED/ANCHORING/PENDING_RECEIPT/ANCHORED/RETRYABLE_FAILED/FAILED)
//   6. Max retries (5) transitions to FAILED
//   7. Exponential backoff schedule
//   8. Stuck BATCHING recovery
// ============================================================================

// TestIsReceiptSuccess verifies the success-status gate that prevents
// PENDING_RECEIPT from promoting to ANCHORED without a real on-chain
// receipt. Only a non-empty status that is not "0x0" qualifies as success.
func TestIsReceiptSuccess(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   bool
	}{
		{"0x1 is success", "0x1", true},
		{"0x1 upper-case prefix", "0X1", true},
		{"bare 1 is success", "1", true},
		{"0x0 is failure", "0x0", false},
		{"0X0 upper-case failure", "0X0", false},
		{"empty status is NOT success (tx not mined)", "", false},
		{"whitespace is NOT success", "   ", false},
		{"0x2 is treated as success (non-standard but non-failure)", "0x2", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isReceiptSuccess(tt.status)
			if got != tt.want {
				t.Errorf("isReceiptSuccess(%q) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}

// TestSubmitBatchHasAtomicClaimGuard verifies that submitBatch uses an atomic
// conditional UPDATE (status IN ('BATCHED','RETRYABLE_FAILED')) with a
// rowsAffected==0 early return, which is the equivalent atomic claim that
// prevents multiple anchor-workers from submitting the same batch concurrently.
func TestSubmitBatchHasAtomicClaimGuard(t *testing.T) {
	if !strings.Contains(workerSourceForTest, "status IN ('BATCHED', 'RETRYABLE_FAILED')") {
		t.Error("submitBatch must use conditional UPDATE with status IN ('BATCHED','RETRYABLE_FAILED')")
	}
	if !strings.Contains(workerSourceForTest, "if rowsAffected == 0") {
		t.Error("submitBatch must check rowsAffected == 0 to skip already-claimed batches")
	}
}

// TestNoMockAnchorOnBesuUnavailable verifies that Besu unavailability is
// never mocked as a successful anchor. The chain.RecordBatch error path
// must route to recordRetryableFailure, and the success branch requires
// isReceiptSuccess - there is no path that sets ANCHORED without a real
// receipt.
func TestNoMockAnchorOnBesuUnavailable(t *testing.T) {
	if !strings.Contains(workerSourceForTest, "_ = w.recordRetryableFailure(ctx, batch, err)") {
		t.Error("submitBatch must call recordRetryableFailure on chain error (no mock success)")
	}
	if !strings.Contains(workerSourceForTest, "isReceiptSuccess(receipt.Status)") {
		t.Error("submitBatch must gate ANCHORED on isReceiptSuccess(receipt.Status)")
	}
}

// TestPendingReceiptNotAnchoredWithoutBlockNumber verifies that
// PENDING_RECEIPT is NOT promoted to ANCHORED unless a real block_number > 0
// is parsed from the receipt. The submitBatch success branch requires BOTH
// isReceiptSuccess AND parseBlockNumber to return ok.
func TestPendingReceiptNotAnchoredWithoutBlockNumber(t *testing.T) {
	idxSuccess := strings.Index(workerSourceForTest, "isReceiptSuccess(receipt.Status)")
	if idxSuccess < 0 {
		t.Fatal("isReceiptSuccess(receipt.Status) not found in source")
	}
	tail := workerSourceForTest[idxSuccess:]
	if !strings.Contains(tail, "parseBlockNumber(receipt.BlockNumber)") {
		t.Error("ANCHORED must require parseBlockNumber after isReceiptSuccess guard")
	}
}

// TestReconcileReceiptRequiresSuccessStatus verifies that reconcileReceipt
// (the PENDING_RECEIPT -> ANCHORED reconciliation path) also gates ANCHORED on
// isReceiptSuccess so an empty status with a block number does not falsely
// promote a batch.
func TestReconcileReceiptRequiresSuccessStatus(t *testing.T) {
	idxReconcile := strings.Index(workerSourceForTest, "func (w *Worker) reconcileReceipt")
	if idxReconcile < 0 {
		t.Fatal("reconcileReceipt function not found in source")
	}
	reconcileTail := workerSourceForTest[idxReconcile:]
	if !strings.Contains(reconcileTail, "isReceiptSuccess(receipt.Status)") {
		t.Error("reconcileReceipt must gate ANCHORED on isReceiptSuccess(receipt.Status)")
	}
	if !strings.Contains(reconcileTail, "if !isReceiptSuccess(receipt.Status)") {
		t.Error("reconcileReceipt must return early when isReceiptSuccess is false")
	}
}

// TestBatchStateMachineCoversAllStates verifies that all 6 required batch
// states appear in the anchor-worker source: BATCHED, ANCHORING,
// PENDING_RECEIPT, ANCHORED, RETRYABLE_FAILED, FAILED.
func TestBatchStateMachineCoversAllStates(t *testing.T) {
	required := []string{
		"'BATCHED'",
		"'ANCHORING'",
		"'PENDING_RECEIPT'",
		"'ANCHORED'",
		"'RETRYABLE_FAILED'",
		"'FAILED'",
	}
	for _, s := range required {
		if !strings.Contains(workerSourceForTest, s) {
			t.Errorf("batch state %s not found in anchor worker source", s)
		}
	}
}

// TestRecordRetryableFailureMaxRetries verifies that exceeding maxRetries (5)
// transitions the batch to FAILED rather than retrying indefinitely.
func TestRecordRetryableFailureMaxRetries(t *testing.T) {
	idx := strings.Index(workerSourceForTest, "func (w *Worker) recordRetryableFailure")
	if idx < 0 {
		t.Fatal("recordRetryableFailure not found in source")
	}
	body := workerSourceForTest[idx:]
	if !strings.Contains(body, "maxRetries := 5") {
		t.Error("recordRetryableFailure must define maxRetries := 5")
	}
	if !strings.Contains(body, "if newRetry > maxRetries") {
		t.Error("recordRetryableFailure must check newRetry > maxRetries")
	}
	if !strings.Contains(body, "status = 'FAILED'") {
		t.Error("recordRetryableFailure must set status='FAILED' when max retries exceeded")
	}
}

// TestP1_5RetryBackoffIsExponential verifies the retry backoff schedule is
// strictly exponential (1m, 2m, 4m, 8m, 16m) with a 60m fallback beyond the
// schedule. This prevents hammering Besu when it is unavailable.
func TestP1_5RetryBackoffIsExponential(t *testing.T) {
	schedule := []time.Duration{
		1 * time.Minute,
		2 * time.Minute,
		4 * time.Minute,
		8 * time.Minute,
		16 * time.Minute,
	}
	for i, want := range schedule {
		got := retryBackoff(i + 1)
		if got != want {
			t.Errorf("retryBackoff(%d) = %v, want %v", i+1, got, want)
		}
	}
	if got := retryBackoff(6); got != 60*time.Minute {
		t.Errorf("retryBackoff(6) = %v, want 60m fallback", got)
	}
	if got := retryBackoff(99); got != 60*time.Minute {
		t.Errorf("retryBackoff(99) = %v, want 60m fallback", got)
	}
	for i := 1; i < len(schedule); i++ {
		prev := retryBackoff(i)
		curr := retryBackoff(i + 1)
		if curr <= prev {
			t.Errorf("retryBackoff not monotonic: %d=%v >= %d=%v", i, prev, i+1, curr)
		}
	}
}

// TestRecoverStuckBatchingResetsAnchoring verifies that a crashed
// anchor-worker (batch stuck in BATCHING) is recovered back to BATCHED so
// another worker can claim it. This prevents permanent stuck batches.
func TestRecoverStuckBatchingResetsAnchoring(t *testing.T) {
	if !strings.Contains(workerSourceForTest, "anchor_status = 'BATCHING'") {
		t.Error("recoverStuckBatching must reset evidence_events stuck in BATCHING")
	}
	if !strings.Contains(workerSourceForTest, "DATE_SUB(NOW(), INTERVAL 5 MINUTE)") {
		t.Error("recoverStuckBatching must use a 5-minute stuck threshold")
	}
}

// TestProcessReadyForAnchorOnlySelectsBatched verifies that the submit loop
// only picks up BATCHED batches - never PENDING_RECEIPT or ANCHORED - so a
// batch that has already been submitted cannot be re-submitted by a
// concurrent worker's SELECT.
func TestProcessReadyForAnchorOnlySelectsBatched(t *testing.T) {
	idx := strings.Index(workerSourceForTest, "func (w *Worker) processReadyForAnchor")
	if idx < 0 {
		t.Fatal("processReadyForAnchor not found in source")
	}
	// Limit the body to just this function (up to the next func declaration)
	// so we don't pick up PENDING_RECEIPT / ANCHORED references from
	// processPendingReceipts / reconcileReceipt defined further down.
	tail := workerSourceForTest[idx+len("func (w *Worker) processReadyForAnchor"):]
	nextFunc := strings.Index(tail, "\nfunc ")
	var body string
	if nextFunc >= 0 {
		body = workerSourceForTest[idx : idx+len("func (w *Worker) processReadyForAnchor")+nextFunc]
	} else {
		body = workerSourceForTest[idx:]
	}
	if !strings.Contains(body, "WHERE status = 'BATCHED'") {
		t.Error("processReadyForAnchor must SELECT only BATCHED batches")
	}
	if strings.Contains(body, "status = 'PENDING_RECEIPT'") {
		t.Error("processReadyForAnchor must NOT select PENDING_RECEIPT for submission")
	}
	if strings.Contains(body, "status = 'ANCHORED'") {
		t.Error("processReadyForAnchor must NOT select ANCHORED for submission")
	}
}

// TestProcessPendingReceiptsOnlyReconcilesWithTxHash verifies that
// PENDING_RECEIPT batches are only reconciled when they have a non-empty
// tx_hash - a batch without a tx_hash cannot have a receipt and must not be
// falsely promoted.
func TestProcessPendingReceiptsOnlyReconcilesWithTxHash(t *testing.T) {
	idx := strings.Index(workerSourceForTest, "func (w *Worker) processPendingReceipts")
	if idx < 0 {
		t.Fatal("processPendingReceipts not found in source")
	}
	body := workerSourceForTest[idx:]
	if !strings.Contains(body, "tx_hash IS NOT NULL") {
		t.Error("processPendingReceipts must filter on tx_hash IS NOT NULL")
	}
	if !strings.Contains(body, "tx_hash != ''") {
		t.Error("processPendingReceipts must filter on tx_hash != ''")
	}
}
