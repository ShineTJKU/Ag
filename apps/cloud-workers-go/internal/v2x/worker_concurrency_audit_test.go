package v2x

import (
	"strings"
	"testing"
)

// ============================================================================
// AUD-08: V2X real-concurrency source-level audit tests
// ============================================================================
//
// These tests assert that the V2X worker's source code contains the
// concurrency-protection mechanisms required for safe multi-instance
// operation. They are SOURCE-LEVEL assertions only — they do NOT substitute
// for a real multi-instance MySQL/Redis integration test. See
// CONCURRENCY_TEST_PLAN.md for the real-environment test procedure.
//
// Status: PARTIAL — source-level guards verified; real multi-instance
// MySQL/Redis concurrency NOT exercised (no real environment available).

// extractFunc returns the source body of the named function, trimmed to the
// next top-level func declaration.
func extractFunc(source, funcName string) string {
	idx := strings.Index(source, funcName)
	if idx < 0 {
		return ""
	}
	body := source[idx:]
	if next := strings.Index(body[1:], "\nfunc "); next >= 0 {
		body = body[:next+1]
	}
	return body
}

// TestV2XWorkerUsesForUpdateForSerialization verifies the V2X worker uses
// SELECT ... FOR UPDATE to serialize concurrent access to v2x_events and
// v2x_reputation rows. This is the core concurrency guard: without it, two
// workers could read the same score, apply different deltas, and the last
// write would silently overwrite the first (lost update).
//
// NOTE: The V2X worker does NOT use "FOR UPDATE SKIP LOCKED" for claiming
// (unlike the outbox worker). Instead it uses an atomic UPDATE-based claim
// in claimEvent (tested in TestV2XWorkerUsesAtomicClaim). The FOR UPDATE
// here is for in-transaction row serialization, which is the correct use.
func TestV2XWorkerUsesForUpdateForSerialization(t *testing.T) {
	// handleEvent must re-claim the v2x_events row under FOR UPDATE as an
	// idempotency guard against double-deduct.
	handleBody := extractFunc(workerSourceForTest, "func (w *Worker) handleEvent")
	if handleBody == "" {
		t.Fatal("handleEvent not found in v2x worker source")
	}
	if !strings.Contains(strings.ToUpper(handleBody), "FOR UPDATE") {
		t.Error("handleEvent must use FOR UPDATE on v2x_events for idempotency guard")
	}

	// evaluateTrustInTx must lock the v2x_reputation row under FOR UPDATE so
	// concurrent events for the same entity serialize (no lost score delta).
	evalBody := extractFunc(workerSourceForTest, "func (w *Worker) evaluateTrustInTx")
	if evalBody == "" {
		t.Fatal("evaluateTrustInTx not found in v2x worker source")
	}
	if !strings.Contains(strings.ToUpper(evalBody), "FOR UPDATE") {
		t.Error("evaluateTrustInTx must use FOR UPDATE on v2x_reputation to serialize concurrent events")
	}
}

// TestV2XWorkerUsesAtomicClaim verifies the V2X worker uses an atomic
// UPDATE-based claim to prevent two workers from processing the same event.
// The claim is an UPDATE that transitions status to PROCESSING only if the
// row is still in CLAIMING or RETRYABLE_FAILED, followed by a RowsAffected
// check. This is functionally equivalent to FOR UPDATE SKIP LOCKED — the
// second worker's UPDATE matches 0 rows because the first already changed
// the status.
func TestV2XWorkerUsesAtomicClaim(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) claimEvent")
	if body == "" {
		t.Fatal("claimEvent not found in v2x worker source")
	}
	if !strings.Contains(body, "SET status = 'PROCESSING'") {
		t.Error("claimEvent must atomically set status to PROCESSING")
	}
	if !strings.Contains(body, "status IN ('CLAIMING', 'RETRYABLE_FAILED')") {
		t.Error("claimEvent must only claim rows in CLAIMING or RETRYABLE_FAILED state")
	}
	if !strings.Contains(body, "RowsAffected") {
		t.Error("claimEvent must check RowsAffected to detect a lost claim (another worker won)")
	}
}

// TestV2XWorkerTransactionWrapsEvaluateAndEvidence verifies that
// evaluateTrustInTx + insertEvidenceInTx + the PROCESSED transition all run
// inside a SINGLE transaction in handleEvent. This guarantees:
//   - No double-deduct on retry: if any step fails, the tx rolls back the
//     reputation delta, so a retry re-applies it exactly once.
//   - Atomic visibility: external readers never see a PROCESSED row without
//     the corresponding reputation update and evidence.
func TestV2XWorkerTransactionWrapsEvaluateAndEvidence(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) handleEvent")
	if body == "" {
		t.Fatal("handleEvent not found in v2x worker source")
	}
	// Must begin a transaction.
	if !strings.Contains(body, "BeginTx") {
		t.Error("handleEvent must begin a transaction")
	}
	// Must call evaluateTrustInTx inside the tx.
	if !strings.Contains(body, "evaluateTrustInTx") {
		t.Error("handleEvent must call evaluateTrustInTx inside the transaction")
	}
	// Must call insertEvidenceInTx inside the tx.
	if !strings.Contains(body, "insertEvidenceInTx") {
		t.Error("handleEvent must call insertEvidenceInTx inside the transaction")
	}
	// Must commit the transaction (not the sub-functions — they must NOT commit).
	if !strings.Contains(body, "tx.Commit") {
		t.Error("handleEvent must commit the transaction after all steps succeed")
	}
}

// TestV2XWorkerEvaluateTrustInTxDoesNotCommit verifies evaluateTrustInTx does
// NOT commit — the caller (handleEvent) owns the commit. If
// evaluateTrustInTx committed independently, a subsequent evidence-insert
// failure would leave the reputation delta applied without a corresponding
// evidence row, breaking the atomic guarantee.
func TestV2XWorkerEvaluateTrustInTxDoesNotCommit(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) evaluateTrustInTx")
	if body == "" {
		t.Fatal("evaluateTrustInTx not found in v2x worker source")
	}
	if strings.Contains(body, "tx.Commit") {
		t.Error("evaluateTrustInTx must NOT commit — the caller owns the transaction commit")
	}
}

// TestV2XWorkerHasRetryCountAndNextRetryAt verifies the V2X worker persists
// retry_count and next_retry_at on retryable failures. This prevents a
// failing event from being retried in a tight loop (exponential backoff) and
// caps the total retries (max retries → FAILED).
func TestV2XWorkerHasRetryCountAndNextRetryAt(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) recordRetryableFailure")
	if body == "" {
		t.Fatal("recordRetryableFailure not found in v2x worker source")
	}
	if !strings.Contains(body, "retry_count") {
		t.Error("recordRetryableFailure must persist retry_count")
	}
	if !strings.Contains(body, "next_retry_at") {
		t.Error("recordRetryableFailure must persist next_retry_at for exponential backoff")
	}
	// Must transition to FAILED after max retries.
	if !strings.Contains(body, "FAILED") {
		t.Error("recordRetryableFailure must transition to FAILED after max retries exceeded")
	}
	// Must use RetryBackoff for the next_retry_at computation.
	if !strings.Contains(body, "RetryBackoff") {
		t.Error("recordRetryableFailure must use RetryBackoff for exponential backoff")
	}
}

// TestV2XWorkerHasWorkerIDStamping verifies the V2X worker stamps worker_id
// on every row it touches (claim, PROCESSED, retry, failure). This makes
// every claim attributable to a specific instance and prevents another
// worker from re-claiming a row that is actively being processed.
func TestV2XWorkerHasWorkerIDStamping(t *testing.T) {
	// claimEvent must stamp worker_id when claiming.
	claimBody := extractFunc(workerSourceForTest, "func (w *Worker) claimEvent")
	if claimBody == "" {
		t.Fatal("claimEvent not found")
	}
	if !strings.Contains(claimBody, "worker_id = ?") {
		t.Error("claimEvent must stamp worker_id when claiming")
	}
	if !strings.Contains(claimBody, "w.workerID") {
		t.Error("claimEvent must use the worker's own workerID")
	}

	// handleEvent must stamp worker_id when marking PROCESSED.
	handleBody := extractFunc(workerSourceForTest, "func (w *Worker) handleEvent")
	if handleBody == "" {
		t.Fatal("handleEvent not found")
	}
	if !strings.Contains(handleBody, "worker_id = ?") {
		t.Error("handleEvent must stamp worker_id when marking PROCESSED")
	}

	// recordRetryableFailure must stamp worker_id on retry/failure.
	retryBody := extractFunc(workerSourceForTest, "func (w *Worker) recordRetryableFailure")
	if retryBody == "" {
		t.Fatal("recordRetryableFailure not found")
	}
	if !strings.Contains(retryBody, "worker_id = ?") {
		t.Error("recordRetryableFailure must stamp worker_id on retry/failure transitions")
	}
}

// TestV2XWorkerHasStuckRecovery verifies the V2X worker has a recoverStuck
// method that resets rows abandoned in PROCESSING (by a crashed worker) back
// to CLAIMING so they can be reclaimed. Without this, a worker crash
// mid-processing would leave events permanently stuck.
func TestV2XWorkerHasStuckRecovery(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) recoverStuck")
	if body == "" {
		t.Fatal("recoverStuck not found in v2x worker source")
	}
	// Must reset PROCESSING rows back to CLAIMING.
	if !strings.Contains(body, "status = 'CLAIMING'") {
		t.Error("recoverStuck must reset PROCESSING rows back to CLAIMING")
	}
	// Must clear worker_id so the row is reclaimable.
	if !strings.Contains(body, "worker_id = ''") {
		t.Error("recoverStuck must clear worker_id so the row can be reclaimed")
	}
	// Must use a time threshold (5 minutes).
	if !strings.Contains(body, "INTERVAL 5 MINUTE") {
		t.Error("recoverStuck must use a 5-minute threshold for stuck detection")
	}
}

// TestV2XWorkerRunCallsRecoverStuck verifies the main Run loop calls
// recoverStuck before each batch, so abandoned rows are reclaimed on every
// tick rather than waiting for a manual intervention.
func TestV2XWorkerRunCallsRecoverStuck(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) Run")
	if body == "" {
		t.Fatal("Run not found in v2x worker source")
	}
	if !strings.Contains(body, "w.recoverStuck") {
		t.Error("Run must call recoverStuck before processing each batch")
	}
}

// TestV2XWorkerHasIdempotentInsert verifies the V2X worker uses
// INSERT ... ON DUPLICATE KEY for the initial event enqueue, so a redelivered
// stream message (Redis at-least-once) does not create a duplicate row.
func TestV2XWorkerHasIdempotentInsert(t *testing.T) {
	body := extractFunc(workerSourceForTest, "func (w *Worker) insertV2XEvent")
	if body == "" {
		t.Fatal("insertV2XEvent not found in v2x worker source")
	}
	if !strings.Contains(body, "ON DUPLICATE KEY UPDATE") {
		t.Error("insertV2XEvent must use ON DUPLICATE KEY UPDATE for idempotent enqueue")
	}
}
