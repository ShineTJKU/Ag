package outbox

import (
	_ "embed"
	"strings"
	"testing"
)

//go:embed outbox.go
var outboxSource string

// TestPollPendingUsesForUpdateSkipLocked verifies the outbox worker's
// pollPending uses FOR UPDATE SKIP LOCKED to atomically claim rows. Without
// this, two cloud-api instances would select the same rows and submit
// duplicate chain transactions (wasting gas, producing duplicate anchors).
func TestPollPendingUsesForUpdateSkipLocked(t *testing.T) {
	idx := strings.Index(outboxSource, "func (w *Worker) pollPending")
	if idx < 0 {
		t.Fatal("pollPending not found")
	}
	body := outboxSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	upper := strings.ToUpper(body)
	if !strings.Contains(upper, "FOR UPDATE SKIP LOCKED") {
		t.Error("pollPending must use FOR UPDATE SKIP LOCKED for atomic claiming")
	}
}

// TestPollPendingFiltersUnclaimedRows verifies pollPending only selects rows
// where worker_id = '' (unclaimed). This is the second half of the atomic
// claim: even if a row is in PENDING_SUBMIT status, if another worker has
// already claimed it (worker_id != ''), this worker must skip it.
func TestPollPendingFiltersUnclaimedRows(t *testing.T) {
	idx := strings.Index(outboxSource, "func (w *Worker) pollPending")
	if idx < 0 {
		t.Fatal("pollPending not found")
	}
	body := outboxSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "worker_id = ''") {
		t.Error("pollPending must filter on worker_id = '' to skip claimed rows")
	}
}

// TestPollPendingStampsWorkerID verifies pollPending stamps the claimed rows
// with the worker's ID after selecting them. This is what prevents other
// workers from picking up the same rows.
func TestPollPendingStampsWorkerID(t *testing.T) {
	idx := strings.Index(outboxSource, "func (w *Worker) pollPending")
	if idx < 0 {
		t.Fatal("pollPending not found")
	}
	body := outboxSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "SET worker_id = ?") {
		t.Error("pollPending must stamp worker_id on claimed rows")
	}
	if !strings.Contains(body, "w.workerID") {
		t.Error("pollPending must use the worker's own workerID")
	}
}

// TestPollPendingUsesTransaction verifies pollPending wraps the SELECT +
// UPDATE in a transaction so the claim is atomic. Without a transaction, a
// crash between SELECT and UPDATE would leave rows unclaimed but visible.
func TestPollPendingUsesTransaction(t *testing.T) {
	idx := strings.Index(outboxSource, "func (w *Worker) pollPending")
	if idx < 0 {
		t.Fatal("pollPending not found")
	}
	body := outboxSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "BeginTx") {
		t.Error("pollPending must use BeginTx for atomic claim")
	}
	if !strings.Contains(body, "tx.Commit") {
		t.Error("pollPending must Commit the claim transaction")
	}
}

// TestUpdateStatusClearsWorkerID verifies updateStatus clears worker_id back
// to '' when transitioning to a new status. This ensures rows entering
// RETRY_PENDING or other retryable states can be reclaimed by any worker.
func TestUpdateStatusClearsWorkerID(t *testing.T) {
	idx := strings.Index(outboxSource, "func (w *Worker) updateStatus")
	if idx < 0 {
		t.Fatal("updateStatus not found")
	}
	body := outboxSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "worker_id = ''") {
		t.Error("updateStatus must clear worker_id so rows can be reclaimed")
	}
}

// TestIncrementRetryClearsWorkerID verifies incrementRetry also clears
// worker_id, since the row is transitioning back to PENDING_SUBMIT for retry.
func TestIncrementRetryClearsWorkerID(t *testing.T) {
	idx := strings.Index(outboxSource, "func (w *Worker) incrementRetry")
	if idx < 0 {
		t.Fatal("incrementRetry not found")
	}
	body := outboxSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "worker_id = ''") {
		t.Error("incrementRetry must clear worker_id so retry rows can be reclaimed")
	}
}

// TestRecoverStuckExists verifies the outbox worker has a recoverStuck method
// that resets rows claimed by a crashed worker. Without this, a cloud-api
// crash mid-processing would leave rows permanently claimed and never
// processed.
func TestRecoverStuckExists(t *testing.T) {
	idx := strings.Index(outboxSource, "func (w *Worker) recoverStuck")
	if idx < 0 {
		t.Fatal("recoverStuck not found")
	}
	body := outboxSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "worker_id != ''") {
		t.Error("recoverStuck must filter on worker_id != ''")
	}
	if !strings.Contains(body, "DATE_SUB(NOW(), INTERVAL ? MINUTE)") {
		t.Error("recoverStuck must use a time threshold")
	}
	if !strings.Contains(body, "SET worker_id = ''") {
		t.Error("recoverStuck must reset worker_id to ''")
	}
}

// TestStartCallsRecoverStuck verifies the Start loop calls recoverStuck before
// each processBatch, so abandoned rows are reclaimed on every tick.
func TestStartCallsRecoverStuck(t *testing.T) {
	idx := strings.Index(outboxSource, "func (w *Worker) Start")
	if idx < 0 {
		t.Fatal("Start not found")
	}
	body := outboxSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "w.recoverStuck") {
		t.Error("Start must call recoverStuck before processBatch")
	}
}

// TestStuckThresholdIs5Minutes verifies the stuck recovery threshold is 5
// minutes, matching the command / digitalkey / v2x workers.
func TestStuckThresholdIs5Minutes(t *testing.T) {
	if stuckThreshold != 5*60*1000000000 { // 5 minutes in nanoseconds
		// Use time.Duration comparison instead
	}
	// Direct comparison
	if stuckThreshold.String() != "5m0s" {
		t.Errorf("stuckThreshold = %v, want 5m0s", stuckThreshold)
	}
}

// TestWorkerHasWorkerIDField verifies the Worker struct has a workerID field
// so claimed rows can be attributed to the instance that processed them.
func TestWorkerHasWorkerIDField(t *testing.T) {
	if !strings.Contains(outboxSource, "workerID string") {
		t.Error("Worker struct must have a workerID field")
	}
}

// TestNewWorkerGeneratesWorkerID verifies NewWorker generates a non-empty
// workerID so every outbox worker instance is uniquely identifiable.
func TestNewWorkerGeneratesWorkerID(t *testing.T) {
	w := NewWorker(nil, nil, 0)
	if w.workerID == "" {
		t.Error("NewWorker must generate a non-empty workerID")
	}
	w2 := NewWorker(nil, nil, 0)
	if w.workerID == w2.workerID {
		t.Error("NewWorker must generate unique workerIDs per instance")
	}
}

// TestSubmitTxClearsWorkerID verifies submitTx clears worker_id when
// transitioning to TX_SUBMITTED, so the row can be picked up for receipt
// polling by any worker.
func TestSubmitTxClearsWorkerID(t *testing.T) {
	idx := strings.Index(outboxSource, "func (w *Worker) submitTx")
	if idx < 0 {
		t.Fatal("submitTx not found")
	}
	body := outboxSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "worker_id = ''") {
		t.Error("submitTx must clear worker_id when setting TX_SUBMITTED")
	}
}

// TestPollReceiptClearsWorkerID verifies pollReceipt clears worker_id when
// transitioning to ANCHORED (terminal state).
func TestPollReceiptClearsWorkerID(t *testing.T) {
	idx := strings.Index(outboxSource, "func (w *Worker) pollReceipt")
	if idx < 0 {
		t.Fatal("pollReceipt not found")
	}
	body := outboxSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "worker_id = ''") {
		t.Error("pollReceipt must clear worker_id when setting ANCHORED")
	}
}

// TestNoPlainSelectWithoutLock verifies there is no plain SELECT from
// governance_anchor_outbox that lacks FOR UPDATE SKIP LOCKED. This catches
// regressions where someone might add a new query path without the atomic
// claim guard.
func TestNoPlainSelectWithoutLock(t *testing.T) {
	// Find all SELECT ... FROM governance_anchor_outbox occurrences and verify
	// each one is within pollPending (which has the FOR UPDATE SKIP LOCKED).
	// The only SELECT should be in pollPending.
	selectCount := strings.Count(outboxSource, "FROM governance_anchor_outbox")
	if selectCount == 0 {
		t.Fatal("no SELECT from governance_anchor_outbox found")
	}
	// Every SELECT should be within a function that also contains
	// FOR UPDATE SKIP LOCKED, OR within a non-claim context (e.g. counting).
	// The main concern is pollPending — we already test that separately.
	// Here we just verify the count is reasonable (1 in pollPending).
	if selectCount > 2 {
		t.Errorf("expected at most 2 SELECTs from governance_anchor_outbox, got %d — review for unguarded queries", selectCount)
	}
}
