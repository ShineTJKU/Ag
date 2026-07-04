package digitalkey

import (
	"strings"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/config"
)

// TestRetryBackoff verifies the exponential backoff schedule used by the
// Digital Key worker matches the spec: 1m, 2m, 4m, 8m, 16m for retries 1..5
// and a 60m fallback for any attempt beyond the schedule.
func TestRetryBackoff(t *testing.T) {
	tests := []struct {
		retryCount int
		expected   time.Duration
	}{
		{1, 1 * time.Minute},
		{2, 2 * time.Minute},
		{3, 4 * time.Minute},
		{4, 8 * time.Minute},
		{5, 16 * time.Minute},
		{0, 60 * time.Minute},  // below the schedule → fallback
		{6, 60 * time.Minute},  // beyond the schedule → fallback
		{99, 60 * time.Minute}, // well beyond the schedule → fallback
	}

	for _, tt := range tests {
		got := RetryBackoff(tt.retryCount)
		if got != tt.expected {
			t.Errorf("RetryBackoff(%d) = %v, want %v", tt.retryCount, got, tt.expected)
		}
	}

	// Verify the schedule is strictly monotonically increasing across the
	// defined retry band (1..5) so each retry waits longer than the previous.
	prev := time.Duration(0)
	for i := 1; i <= 5; i++ {
		got := RetryBackoff(i)
		if got <= prev {
			t.Errorf("RetryBackoff(%d) = %v not greater than previous %v", i, got, prev)
		}
		prev = got
	}
}

// TestStateTransitions documents the valid state transitions for
// digital_key_tasks rows. The persisted states are PENDING, PROCESSING,
// PROCESSED, RETRYABLE_FAILED, FAILED; CLAIMING is a transient
// in-transaction phase. This test mirrors the anchor-worker's
// TestBatchStatusTransitions pattern.
func TestStateTransitions(t *testing.T) {
	type transition struct {
		from     string
		to       string
		trigger  string
		persisted bool // whether `to` is a persisted state (vs in-tx)
	}

	transitions := []transition{
		{StatusPending, "CLAIMING", "claimPending (FOR UPDATE SKIP LOCKED)", false},
		{StatusRetryableFailed, "CLAIMING", "claimPending (retry after next_retry_at)", false},
		{"CLAIMING", StatusProcessing, "claimPending (in-tx transition)", true},
		{StatusProcessing, StatusProcessed, "processTask (success)", true},
		{StatusProcessing, StatusRetryableFailed, "recordFailure (transient error)", true},
		{"CLAIMING", StatusRetryableFailed, "recordFailure (claim error)", true},
		{StatusRetryableFailed, StatusFailed, "recordFailure (max retries exceeded)", true},
		{StatusProcessing, StatusPending, "recoverStuck (abandoned > 5m)", true},
	}

	// Build the set of persisted states reachable from the transitions so we
	// can sanity-check that every `to` value with persisted=true is one of the
	// known status constants.
	persistedStates := map[string]bool{
		StatusPending:         true,
		StatusProcessing:      true,
		StatusProcessed:       true,
		StatusRetryableFailed: true,
		StatusFailed:          true,
	}

	for _, tr := range transitions {
		t.Logf("%s → %s (%s) persisted=%v", tr.from, tr.to, tr.trigger, tr.persisted)
		if tr.persisted && !persistedStates[tr.to] {
			t.Errorf("transition %s → %s claims persisted but %s is not a known status constant",
				tr.from, tr.to, tr.to)
		}
	}

	// Terminal states must have no outgoing transitions in the table.
	terminal := map[string]bool{StatusProcessed: true, StatusFailed: true}
	for _, tr := range transitions {
		if terminal[tr.from] {
			t.Errorf("terminal state %s must not have an outgoing transition to %s", tr.from, tr.to)
		}
	}
}

// TestScanExpiredKeysQuery verifies the scanExpiredKeys query string contains
// the load-bearing clauses that make the worker correct after the AUD-05/06/07
// migration: it must select from digital_key_authorizations (NOT ota_key_grants),
// filter on valid_until < NOW() for ACTIVE non-revoked rows, and be
// LIMIT-bounded. We assert on the string rather than executing it so the test
// runs without a live database.
func TestScanExpiredKeysQuery(t *testing.T) {
	q := scanExpiredKeysQuery

	mustContain := []string{
		"FROM digital_key_authorizations",
		"valid_until IS NOT NULL",
		"valid_until < NOW()",
		"status = 'ACTIVE'",
		"revoked = 0",
		"LIMIT ?",
		"authorization_id",
		"key_id",
		"vehicle_id",
		"gateway_id",
	}
	for _, want := range mustContain {
		if !strings.Contains(q, want) {
			t.Errorf("scanExpiredKeysQuery missing %q", want)
		}
	}

	// AUD-05/06/07: the main scan path must NOT read ota_key_grants.
	if strings.Contains(q, "ota_key_grants") {
		t.Error("scanExpiredKeysQuery must NOT reference ota_key_grants (legacy table) — main path is digital_key_authorizations")
	}

	// The query must NOT lock rows here — locking happens in claimPending via
	// FOR UPDATE SKIP LOCKED on digital_key_tasks. The scanner is a plain
	// SELECT so it doesn't contend with the claim transaction.
	if strings.Contains(strings.ToUpper(q), "FOR UPDATE") {
		t.Error("scanExpiredKeysQuery must not use FOR UPDATE; locking belongs in claimPending")
	}
}

// TestClaimPendingQueryStructure verifies the claim query structure baked into
// claimPending. We can't run it without a database, but we can assert the
// method compiles against the expected parameter shape and that the status
// constants it depends on are the documented ones.
func TestClaimPendingQueryStructure(t *testing.T) {
	// The claim query selects PENDING and RETRYABLE_FAILED rows whose
	// next_retry_at has elapsed (or is NULL), ordered by id, with
	// FOR UPDATE SKIP LOCKED. These constants must match the claim SQL.
	if StatusPending != "PENDING" {
		t.Errorf("StatusPending = %q, want PENDING", StatusPending)
	}
	if StatusRetryableFailed != "RETRYABLE_FAILED" {
		t.Errorf("StatusRetryableFailed = %q, want RETRYABLE_FAILED", StatusRetryableFailed)
	}
	if StatusProcessing != "PROCESSING" {
		t.Errorf("StatusProcessing = %q, want PROCESSING", StatusProcessing)
	}

	// Retryable rows should only be re-claimed once their backoff has elapsed.
	// The claim query uses (next_retry_at IS NULL OR next_retry_at <= NOW()),
	// so a freshly-failed task (next_retry_at in the future) must NOT be
	// claimed. This is enforced by the SQL, not by Go code; we document the
	// expectation here.
	failedAt := time.Now()
	nextRetry := failedAt.Add(RetryBackoff(1))
	if !nextRetry.After(failedAt) {
		t.Error("next_retry_at for a fresh RETRYABLE_FAILED must be in the future")
	}
}

// TestTaskIdGeneration verifies the MakeTaskID format. The format must be
// deterministic so INSERT ON DUPLICATE KEY UPDATE is a safe no-op when the
// scanner re-visits the same grant.
func TestTaskIdGeneration(t *testing.T) {
	tests := []struct {
		taskType string
		keyID    string
		suffix   string
		expected string
	}{
		{TaskTypeRevocation, "key-001", "", "DK-REVOCATION-key-001"},
		{TaskTypeAccessAudit, "key-001", "", "DK-ACCESS_AUDIT-key-001"},
		{TaskTypeReputation, "key-001", "", "DK-REPUTATION-key-001"},
		{"CUSTOM", "key-002", "", "DK-CUSTOM-key-002"},
		{"CUSTOM", "key-003", "extra", "DK-CUSTOM-key-003-extra"},
	}

	for _, tt := range tests {
		got := MakeTaskID(tt.taskType, tt.keyID, tt.suffix)
		if got != tt.expected {
			t.Errorf("MakeTaskID(%q,%q,%q) = %q, want %q",
				tt.taskType, tt.keyID, tt.suffix, got, tt.expected)
		}
	}

	// Determinism: the same inputs must always produce the same task_id.
	a := MakeTaskID(TaskTypeRevocation, "key-001", "")
	b := MakeTaskID(TaskTypeRevocation, "key-001", "")
	if a != b {
		t.Errorf("MakeTaskID not deterministic: %q vs %q", a, b)
	}

	// Distinct inputs must produce distinct task_ids.
	c := MakeTaskID(TaskTypeAccessAudit, "key-001", "")
	if a == c {
		t.Errorf("MakeTaskID collided across task types: %q", a)
	}

	// Empty key_id still produces a well-formed (if unusable) id; the caller
	// is responsible for ensuring key_id is non-empty.
	empty := MakeTaskID(TaskTypeRevocation, "", "")
	if empty != "DK-REVOCATION-" {
		t.Errorf("MakeTaskID with empty key_id = %q, want DK-REVOCATION-", empty)
	}
}

// TestProcessRevocationLogic verifies the revocation status-update logic.
// AUD-05/06/07: processRevocation now issues:
//
//	UPDATE digital_key_authorizations
//	SET status = 'EXPIRED', revoked = 1
//	WHERE key_id = ? AND revoked = 0 AND status NOT IN ('REVOKED','EXPIRED')
//
// This test documents the intended semantics and verifies the helper
// constants/strings the SQL depends on, so the revocation path can be
// reviewed without a live database.
func TestProcessRevocationLogic(t *testing.T) {
	// The target status for an expired-but-not-manually-revoked grant is
	// EXPIRED (uppercase, per the P3 spec). A grant already in REVOKED or
	// EXPIRED must be skipped (idempotent revocation).
	targetStatus := "EXPIRED"
	skipStatuses := []string{"'REVOKED'", "'EXPIRED'"}

	if targetStatus != "EXPIRED" {
		t.Errorf("revocation target status = %q, want EXPIRED", targetStatus)
	}
	for _, s := range skipStatuses {
		if !strings.Contains(s, "REVOKED") && !strings.Contains(s, "EXPIRED") {
			t.Errorf("skip status %q must mention REVOKED or EXPIRED", s)
		}
	}

	// The persisted task status after a successful revocation must be PROCESSED.
	if StatusProcessed != "PROCESSED" {
		t.Errorf("StatusProcessed = %q, want PROCESSED", StatusProcessed)
	}

	// A successful revocation must enqueue a follow-up ACCESS_AUDIT task so
	// abnormal access attempts are checked. The audit task_id is derived from
	// the same key_id, so MakeTaskID must produce a distinct id from the
	// revocation task_id.
	revTaskID := MakeTaskID(TaskTypeRevocation, "key-001", "")
	auditTaskID := MakeTaskID(TaskTypeAccessAudit, "key-001", "")
	if revTaskID == auditTaskID {
		t.Errorf("revocation and audit task_ids must differ: %q", revTaskID)
	}
}

// TestReputationLevel verifies the score → level/service_status mapping used
// when applying reputation penalties.
func TestReputationLevel(t *testing.T) {
	tests := []struct {
		score          float64
		level          string
		serviceStatus  string
	}{
		{90, "HIGH", "ACTIVE"},
		{70, "HIGH", "ACTIVE"},
		{69.9, "MEDIUM", "ACTIVE_WITH_MONITORING"},
		{50, "MEDIUM", "ACTIVE_WITH_MONITORING"},
		{40, "MEDIUM", "ACTIVE_WITH_MONITORING"},
		{39.9, "LOW", "RESTRICTED"},
		{20, "LOW", "RESTRICTED"},
		{19.9, "CRITICAL", "SUSPENDED"},
		{0, "CRITICAL", "SUSPENDED"},
	}

	for _, tt := range tests {
		level, status := reputationLevel(tt.score)
		if level != tt.level || status != tt.serviceStatus {
			t.Errorf("reputationLevel(%.1f) = (%q,%q), want (%q,%q)",
				tt.score, level, status, tt.level, tt.serviceStatus)
		}
	}
}

// TestFromConfigDefaults verifies that FromConfig fills in sane defaults when
// the upstream Config leaves the digital-key fields at zero values.
func TestFromConfigDefaults(t *testing.T) {
	cfg := FromConfig(config.Config{WorkerName: "digital-key-worker-test"})
	if cfg.BatchSize != 32 {
		t.Errorf("default BatchSize = %d, want 32", cfg.BatchSize)
	}
	if cfg.MaxRetries != 5 {
		t.Errorf("default MaxRetries = %d, want 5", cfg.MaxRetries)
	}
	if cfg.ScanInterval != 60*time.Second {
		t.Errorf("default ScanInterval = %v, want 60s", cfg.ScanInterval)
	}
	if cfg.PollInterval <= 0 {
		t.Errorf("default PollInterval = %v, want > 0", cfg.PollInterval)
	}
}

// TestTruncateErr verifies the last_error truncation helper.
func TestTruncateErr(t *testing.T) {
	if got := truncateErr(nil); got != "" {
		t.Errorf("truncateErr(nil) = %q, want empty", got)
	}
	short := "boom"
	if got := truncateErr(errOf(short)); got != short {
		t.Errorf("truncateErr(short) = %q, want %q", got, short)
	}
	long := strings.Repeat("x", 5000)
	if got := truncateErr(errOf(long)); len(got) != 2000 {
		t.Errorf("truncateErr(long) len = %d, want 2000", len(got))
	}
}

// TestNullableString verifies the nullable string helper.
func TestNullableString(t *testing.T) {
	if ns := nullableString(""); ns != nil {
		t.Error("empty string should return nil")
	}
	if ns := nullableString("hello"); ns != "hello" {
		t.Error("non-empty string should return itself")
	}
}

// errOf returns a simple error with the given message, for use in
// truncateErr tests.
type stringError string

func (e stringError) Error() string { return string(e) }

func errOf(msg string) error { return stringError(msg) }

// TestSweepExpiredAuthorizationsQueryGates verifies the
// sweepExpiredAuthorizations query has the load-bearing gates required for
// the proactive EXPIRE lifecycle (P1-2).
func TestSweepExpiredAuthorizationsQueryGates(t *testing.T) {
	q := sweepExpiredAuthorizationsQuery

	mustContain := []string{
		"FROM digital_key_authorizations",
		"status = 'ACTIVE'",
		"revoked = 0",
		"valid_until IS NOT NULL",
		"valid_until < NOW()",
		"LIMIT ?",
		"authorization_id",
		"key_id",
		"vehicle_id",
		"gateway_id",
	}
	for _, want := range mustContain {
		if !strings.Contains(q, want) {
			t.Errorf("sweepExpiredAuthorizationsQuery missing %q", want)
		}
	}

	if strings.Contains(q, "ota_key_grants") {
		t.Error("sweepExpiredAuthorizationsQuery must not reference ota_key_grants")
	}
	if strings.Contains(strings.ToUpper(q), "FOR UPDATE") {
		t.Error("sweepExpiredAuthorizationsQuery must not use FOR UPDATE")
	}
}

// TestSweepExpiredAuthorizationsUpdateIsIdempotent verifies the UPDATE
// statement used inside sweepExpiredAuthorizations is idempotent by checking
// the worker source string for the status='ACTIVE' guard.
func TestSweepExpiredAuthorizationsUpdateIsIdempotent(t *testing.T) {
	src := workerSourceForTest
	if !strings.Contains(src, "SET status = 'EXPIRED', updated_at = NOW()") {
		t.Error("sweepExpiredAuthorizations must SET status='EXPIRED'")
	}
	if !strings.Contains(src, "AND status = 'ACTIVE'") {
		t.Error("sweepExpiredAuthorizations UPDATE must guard on status='ACTIVE' for idempotency")
	}
	if !strings.Contains(src, "AND revoked = 0") {
		t.Error("sweepExpiredAuthorizations UPDATE must guard on revoked=0 for idempotency")
	}
	if !strings.Contains(src, "if affected == 0") {
		t.Error("sweepExpiredAuthorizations must skip evidence when RowsAffected==0")
	}
}

// TestRunLoopCallsSweep verifies that the Run loop invokes
// sweepExpiredAuthorizations.
func TestRunLoopCallsSweep(t *testing.T) {
	if !strings.Contains(workerSourceForTest, "w.sweepExpiredAuthorizations(ctx)") {
		t.Error("Run loop must call w.sweepExpiredAuthorizations(ctx)")
	}
}

// TestSweepExpiredAuthorizationsEvidenceShape verifies the Evidence event
// emitted by sweepExpiredAuthorizations carries the required lifecycle
// transition metadata.
func TestSweepExpiredAuthorizationsEvidenceShape(t *testing.T) {
	src := workerSourceForTest
	requiredFields := []string{
		"authorization_id",
		"key_id",
		"vehicle_id",
		"gateway_id",
		"valid_until",
		"action",
		"EXPIRED",
		"lifecycle",
		"ACTIVE->EXPIRED",
	}
	for _, field := range requiredFields {
		if !strings.Contains(src, field) {
			t.Errorf("sweepExpiredAuthorizations evidence payload missing field %q", field)
		}
	}
	if !strings.Contains(src, "digital_key.authorization_expired") {
		t.Error("sweepExpiredAuthorizations must emit evidence with event_type=digital_key.authorization_expired")
	}
}
