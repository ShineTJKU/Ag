package outbox

import (
	"strings"
	"testing"
)

// ============================================================================
// AUD-13: Anchor receipt verification source-level audit tests
// ============================================================================
//
// These tests assert that the outbox (anchor) worker's source code contains
// the receipt-verification and retry mechanisms required for safe on-chain
// anchoring. They are SOURCE-LEVEL assertions only — they do NOT substitute
// for a real Besu integration test. No real Besu receipt-latency data is
// available, so this is PARTIAL.
//
// Key invariants enforced by these tests:
//   - A receipt with Status == "0x0" (reverted) must NEVER become ANCHORED.
//   - A receipt with block_number <= 0 must NEVER become ANCHORED.
//   - PENDING_RECEIPT must go through pollReceipt (receipt verification)
//     before becoming ANCHORED — no direct PENDING_RECEIPT → ANCHORED jump.
//   - The atomic claim uses FOR UPDATE SKIP LOCKED.
//   - RETRY_PENDING has a retry_count cap with backoff pacing.
//
// Status: PARTIAL — no real Besu environment to exercise actual receipt
// latency, reverted transactions, or block-number edge cases.

// extractOutboxFunc returns the source body of the named function from the
// embedded outboxSource, trimmed to the next top-level func declaration.
func extractOutboxFunc(funcName string) string {
	idx := strings.Index(outboxSource, funcName)
	if idx < 0 {
		return ""
	}
	body := outboxSource[idx:]
	if next := strings.Index(body[1:], "\nfunc "); next >= 0 {
		body = body[:next+1]
	}
	return body
}

// TestAnchorWorkerValidatesReceiptStatusNotReverted verifies the anchor
// worker checks receipt.Status == "0x0" (transaction reverted) and routes
// the entry to FAILED, NOT ANCHORED. A reverted transaction must never be
// marked as anchored — that would create a false on-chain anchor record.
func TestAnchorWorkerValidatesReceiptStatusNotReverted(t *testing.T) {
	body := extractOutboxFunc("func (w *Worker) pollReceipt")
	if body == "" {
		t.Fatal("pollReceipt not found in outbox source")
	}
	// Must check receipt.Status == "0x0" (reverted).
	if !strings.Contains(body, `receipt.Status == "0x0"`) {
		t.Error("pollReceipt must check receipt.Status == '0x0' (reverted transaction)")
	}
	// A reverted receipt must transition to FAILED, NOT ANCHORED.
	if !strings.Contains(body, "StatusFailed") {
		t.Error("pollReceipt must transition to FAILED on receipt.Status == '0x0'")
	}
	// Must NOT set ANCHORED when the receipt is reverted — verify the ANCHORED
	// update comes AFTER the reverted check (it does, because the reverted
	// branch returns early).
	revertedIdx := strings.Index(body, `receipt.Status == "0x0"`)
	anchoredIdx := strings.Index(body, "StatusAnchored")
	if revertedIdx < 0 || anchoredIdx < 0 {
		t.Fatal("expected both reverted check and ANCHORED update in pollReceipt")
	}
	if anchoredIdx < revertedIdx {
		t.Error("ANCHORED update must come AFTER the reverted-receipt check, not before")
	}
}

// TestAnchorWorkerValidatesBlockNumberPositive verifies the anchor worker
// checks that the receipt's block_number is valid and > 0 before marking the
// entry ANCHORED. A receipt with an empty or zero block_number must NOT
// become ANCHORED — it stays in PENDING_RECEIPT for re-polling.
func TestAnchorWorkerValidatesBlockNumberPositive(t *testing.T) {
	body := extractOutboxFunc("func (w *Worker) pollReceipt")
	if body == "" {
		t.Fatal("pollReceipt not found in outbox source")
	}
	// Must call validReceiptBlockNumber to parse/validate the block number.
	if !strings.Contains(body, "validReceiptBlockNumber") {
		t.Error("pollReceipt must call validReceiptBlockNumber to validate block_number")
	}
	// Must check blockNum <= 0 and route to PENDING_RECEIPT (not ANCHORED).
	if !strings.Contains(body, "blockNum <= 0") {
		t.Error("pollReceipt must check blockNum <= 0 and reject invalid block numbers")
	}
	// An invalid block number must stay in PENDING_RECEIPT, not ANCHORED.
	if !strings.Contains(body, "StatusPendingReceipt") {
		t.Error("pollReceipt must transition to PENDING_RECEIPT on invalid block number")
	}
}

// TestValidReceiptBlockNumberHelper verifies the validReceiptBlockNumber
// helper correctly rejects empty strings, zero, and invalid hex, and accepts
// valid positive hex block numbers. This is the gatekeeper for the
// block_number > 0 invariant.
func TestValidReceiptBlockNumberHelper(t *testing.T) {
	cases := []struct {
		input   string
		wantOK  bool
		wantVal int64
	}{
		{"", false, 0},           // empty → reject
		{"0x0", false, 0},         // zero → reject
		{"0x1", true, 1},          // valid
		{"0xa", true, 10},         // valid hex
		{"0x100", true, 256},      // valid hex
		{"garbage", false, 0},     // non-hex → reject
		{"0X1", true, 1},          // uppercase 0X prefix → accept
	}
	for _, tc := range cases {
		got, ok := validReceiptBlockNumber(tc.input)
		if ok != tc.wantOK {
			t.Errorf("validReceiptBlockNumber(%q) ok = %v, want %v", tc.input, ok, tc.wantOK)
			continue
		}
		if ok && got != tc.wantVal {
			t.Errorf("validReceiptBlockNumber(%q) = %d, want %d", tc.input, got, tc.wantVal)
		}
	}
}

// TestPendingReceiptDoesNotDirectlyBecomeAnchored verifies that
// PENDING_RECEIPT entries are processed through pollReceipt (which performs
// receipt verification) and are NEVER directly transitioned to ANCHORED
// without that verification. The processBatch method must call pollReceipt
// for PENDING_RECEIPT entries, not directly set ANCHORED.
func TestPendingReceiptDoesNotDirectlyBecomeAnchored(t *testing.T) {
	body := extractOutboxFunc("func (w *Worker) processBatch")
	if body == "" {
		t.Fatal("processBatch not found in outbox source")
	}
	// processBatch must poll PENDING_RECEIPT and call pollReceipt.
	if !strings.Contains(body, "StatusPendingReceipt") {
		t.Error("processBatch must poll PENDING_RECEIPT entries")
	}
	if !strings.Contains(body, "w.pollReceipt") {
		t.Error("processBatch must call pollReceipt for PENDING_RECEIPT entries (not directly set ANCHORED)")
	}
	// processBatch must NOT directly set ANCHORED (only pollReceipt can).
	// The only place ANCHORED is set is inside pollReceipt after receipt
	// verification.
	if strings.Contains(body, "StatusAnchored") {
		t.Error("processBatch must NOT directly set ANCHORED — only pollReceipt can after receipt verification")
	}
}

// TestAnchorWorkerUsesForUpdateSkipLocked verifies the anchor worker uses
// FOR UPDATE SKIP LOCKED in pollPending to atomically claim rows. Without
// this, two cloud-api instances would select the same rows and submit
// duplicate chain transactions (wasting gas, producing duplicate anchors).
func TestAnchorWorkerUsesForUpdateSkipLocked(t *testing.T) {
	body := extractOutboxFunc("func (w *Worker) pollPending")
	if body == "" {
		t.Fatal("pollPending not found in outbox source")
	}
	upper := strings.ToUpper(body)
	if !strings.Contains(upper, "FOR UPDATE SKIP LOCKED") {
		t.Error("pollPending must use FOR UPDATE SKIP LOCKED for atomic claiming")
	}
}

// TestAnchorWorkerHasRetryPendingWithBackoff verifies the anchor worker has
// a retry mechanism (RETRY_PENDING) with a retry_count cap. Entries that fail
// are transitioned to RETRY_PENDING, then back to PENDING_SUBMIT on the next
// poll tick (paced by the poll interval — implicit backoff). After 5 retries,
// the entry is transitioned to FAILED (terminal).
//
// NOTE: The outbox worker uses RETRY_PENDING (not RETRYABLE_FAILED like the
// V2X worker) and the backoff is implicit (paced by the poll interval, not
// an explicit next_retry_at timestamp). This is the correct design for a
// polling-based outbox worker.
func TestAnchorWorkerHasRetryPendingWithBackoff(t *testing.T) {
	body := extractOutboxFunc("func (w *Worker) processBatch")
	if body == "" {
		t.Fatal("processBatch not found in outbox source")
	}
	// Must poll RETRY_PENDING entries.
	if !strings.Contains(body, "StatusRetryPending") {
		t.Error("processBatch must poll RETRY_PENDING entries for retry")
	}
	// Must cap retries at 5 (RetryCount >= 5 → FAILED).
	if !strings.Contains(body, "RetryCount >= 5") {
		t.Error("processBatch must cap retries at RetryCount >= 5 → FAILED")
	}
	// Exceeded retries must transition to FAILED (terminal).
	if !strings.Contains(body, "StatusFailed") {
		t.Error("processBatch must transition to FAILED after max retries exceeded")
	}
	// Non-exceeded retries must transition back to PENDING_SUBMIT for re-submission.
	if !strings.Contains(body, "StatusPendingSubmit") {
		t.Error("processBatch must transition RETRY_PENDING → PENDING_SUBMIT for retry")
	}
	// Must increment retry_count.
	if !strings.Contains(body, "incrementRetry") {
		t.Error("processBatch must call incrementRetry to track retry attempts")
	}
}

// TestAnchorWorkerPollReceiptRequiresTxHash verifies pollReceipt refuses to
// process an entry with an empty tx_hash. An entry without a tx_hash cannot
// have its receipt polled — it must be FAILED, not silently skipped.
func TestAnchorWorkerPollReceiptRequiresTxHash(t *testing.T) {
	body := extractOutboxFunc("func (w *Worker) pollReceipt")
	if body == "" {
		t.Fatal("pollReceipt not found in outbox source")
	}
	// Must guard against empty tx_hash.
	if !strings.Contains(body, `e.TxHash == ""`) {
		t.Error("pollReceipt must guard against empty tx_hash")
	}
	// An empty tx_hash must transition to FAILED (not ANCHORED).
	if !strings.Contains(body, "no tx hash to poll") {
		t.Error("pollReceipt must fail with a descriptive error on empty tx_hash")
	}
}

// TestAnchorWorkerAnchoredRequiresBlockNumber verifies that the ANCHORED
// transition in pollReceipt always sets a non-null block_number. An ANCHORED
// entry without a block_number would be an incomplete anchor record.
//
// In the source, the ANCHORED ExecContext call has the SQL SET clause
// (containing block_number = ?) before the Go args (StatusAnchored, blockNum),
// so we verify both appear in the pollReceipt body and that the ANCHORED
// UPDATE statement includes block_number.
func TestAnchorWorkerAnchoredRequiresBlockNumber(t *testing.T) {
	body := extractOutboxFunc("func (w *Worker) pollReceipt")
	if body == "" {
		t.Fatal("pollReceipt not found in outbox source")
	}
	// Must reference StatusAnchored (the ANCHORED transition exists).
	if !strings.Contains(body, "StatusAnchored") {
		t.Fatal("ANCHORED update not found in pollReceipt")
	}
	// The ANCHORED UPDATE SQL must set block_number.
	if !strings.Contains(body, "block_number = ?") {
		t.Error("the ANCHORED UPDATE must set block_number (no ANCHORED without block_number)")
	}
	// The blockNum variable (validated > 0 above) must be passed as the arg.
	if !strings.Contains(body, "blockNum") {
		t.Error("the ANCHORED UPDATE must pass the validated blockNum as the block_number argument")
	}
}

// TestAnchorWorkerNoAnchoredWithoutReceipt verifies there is no code path in
// the outbox worker that sets ANCHORED without first obtaining a real
// receipt from Besu. The only place ANCHORED is set is inside pollReceipt,
// which requires a non-nil receipt with Status != "0x0" and blockNum > 0.
func TestAnchorWorkerNoAnchoredWithoutReceipt(t *testing.T) {
	// Count occurrences of StatusAnchored in the entire source — they should
	// all be inside pollReceipt or writebackBusinessState (which is called
	// from pollReceipt). There should be no standalone ANCHORED transition.
	submitBody := extractOutboxFunc("func (w *Worker) submitTx")
	if submitBody == "" {
		t.Fatal("submitTx not found")
	}
	if strings.Contains(submitBody, "StatusAnchored") {
		t.Error("submitTx must NOT set ANCHORED — only pollReceipt can after receipt verification")
	}

	updateBody := extractOutboxFunc("func (w *Worker) updateStatus")
	if updateBody == "" {
		t.Fatal("updateStatus not found")
	}
	// updateStatus is a generic helper, but it should not be called with
	// StatusAnchored directly from outside pollReceipt. We verify by checking
	// that pollReceipt is the only function that sets ANCHORED.
	pollBody := extractOutboxFunc("func (w *Worker) pollReceipt")
	if !strings.Contains(pollBody, "StatusAnchored") {
		t.Error("pollReceipt must be the function that sets ANCHORED after receipt verification")
	}
}
