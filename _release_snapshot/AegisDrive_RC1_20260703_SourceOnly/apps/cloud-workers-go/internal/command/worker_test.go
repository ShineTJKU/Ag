package command

import (
	"strings"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/config"
)

// TestRetryBackoff verifies the exponential backoff schedule used by the
// Command worker matches the spec: 1m, 2m, 4m, 8m, 16m for retries 1..5 and
// a 60m fallback for any attempt beyond the schedule.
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
// cloud_commands rows. The persisted states are PENDING, DELIVERING,
// DELIVERED, ACKED, RETRYABLE_FAILED, FAILED; CLAIMING is a transient
// in-transaction phase. This test mirrors the digital-key worker's
// TestStateTransitions pattern.
func TestStateTransitions(t *testing.T) {
	type transition struct {
		from      string
		to        string
		trigger   string
		persisted bool // whether `to` is a persisted state (vs in-tx)
	}

	transitions := []transition{
		{StatusPending, "CLAIMING", "claimPending (FOR UPDATE SKIP LOCKED)", false},
		{StatusRetryableFailed, "CLAIMING", "claimPending (retry after next_retry_at)", false},
		{"CLAIMING", StatusDelivering, "claimPending (in-tx transition)", true},
		{StatusDelivering, StatusDelivered, "processCommand (delivery success)", true},
		{StatusDelivered, StatusAcked, "processAck (gateway ack)", true},
		{StatusDelivering, StatusRetryableFailed, "recordFailure (transient error)", true},
		{"CLAIMING", StatusRetryableFailed, "recordFailure (claim error)", true},
		{StatusRetryableFailed, StatusFailed, "recordFailure (max retries exceeded)", true},
		{StatusDelivering, StatusFailed, "checkTimeouts (timeout_at exceeded)", true},
		{StatusDelivered, StatusFailed, "checkTimeouts (timeout_at exceeded, no ack)", true},
		{StatusDelivering, StatusPending, "recoverStuck (abandoned > 5m)", true},
	}

	// Build the set of persisted states reachable from the transitions so we
	// can sanity-check that every `to` value with persisted=true is one of the
	// known status constants.
	persistedStates := map[string]bool{
		StatusPending:         true,
		StatusDelivering:      true,
		StatusDelivered:       true,
		StatusAcked:           true,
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
	terminal := map[string]bool{StatusAcked: true, StatusFailed: true}
	for _, tr := range transitions {
		if terminal[tr.from] {
			t.Errorf("terminal state %s must not have an outgoing transition to %s", tr.from, tr.to)
		}
	}
}

// TestCommandIdGeneration verifies the MakeCommandID format. The format must
// be deterministic so INSERT ON DUPLICATE KEY UPDATE is a safe no-op when the
// dispatcher re-enqueues the same command.
func TestCommandIdGeneration(t *testing.T) {
	tests := []struct {
		commandType string
		vehicleID   string
		payload     string
	}{
		{"UNLOCK", "veh-001", `{"door":"front_left"}`},
		{"LOCK", "veh-001", `{"door":"all"}`},
		{"CONFIG_UPDATE", "veh-002", `{"key":"value"}`},
		{"DIAGNOSTIC", "veh-003", `{}`},
	}

	// Determinism: the same inputs must always produce the same command_id.
	for _, tt := range tests {
		a := MakeCommandID(tt.commandType, tt.vehicleID, tt.payload)
		b := MakeCommandID(tt.commandType, tt.vehicleID, tt.payload)
		if a != b {
			t.Errorf("MakeCommandID not deterministic: %q vs %q", a, b)
		}
		expectedPrefix := "CMD-" + strings.ToUpper(tt.commandType) + "-" + tt.vehicleID + "-"
		if !strings.HasPrefix(a, expectedPrefix) {
			t.Errorf("MakeCommandID(%q,%q,%q) = %q, want prefix %q",
				tt.commandType, tt.vehicleID, tt.payload, a, expectedPrefix)
		}
	}

	// Distinct payloads must produce distinct command_ids.
	a := MakeCommandID("UNLOCK", "veh-001", `{"door":"front_left"}`)
	b := MakeCommandID("UNLOCK", "veh-001", `{"door":"front_right"}`)
	if a == b {
		t.Errorf("MakeCommandID collided across payloads: %q", a)
	}

	// Distinct vehicles must produce distinct command_ids.
	c := MakeCommandID("UNLOCK", "veh-002", `{"door":"front_left"}`)
	if a == c {
		t.Errorf("MakeCommandID collided across vehicles: %q", a)
	}

	// Distinct command types must produce distinct command_ids.
	d := MakeCommandID("LOCK", "veh-001", `{"door":"front_left"}`)
	if a == d {
		t.Errorf("MakeCommandID collided across command types: %q", a)
	}
}

// TestEvidenceIdGeneration verifies the MakeEvidenceID format is deterministic
// for the same command and distinct for different commands / prefixes.
func TestEvidenceIdGeneration(t *testing.T) {
	a := MakeEvidenceID("TIMEOUT", "CMD-UNLOCK-veh-001-abc", "veh-001")
	b := MakeEvidenceID("TIMEOUT", "CMD-UNLOCK-veh-001-abc", "veh-001")
	if a != b {
		t.Errorf("MakeEvidenceID not deterministic: %q vs %q", a, b)
	}
	if !strings.HasPrefix(a, "EVID-COMMAND-TIMEOUT-CMD-UNLOCK-veh-001-abc-") {
		t.Errorf("MakeEvidenceID unexpected prefix: %q", a)
	}

	c := MakeEvidenceID("TIMEOUT", "CMD-UNLOCK-veh-002-def", "veh-002")
	if a == c {
		t.Errorf("MakeEvidenceID collided across commands: %q", a)
	}

	d := MakeEvidenceID("FAILED", "CMD-UNLOCK-veh-001-abc", "veh-001")
	if a == d {
		t.Errorf("MakeEvidenceID collided across prefixes: %q", a)
	}
}

// TestTimeoutCalculation verifies the timeout_at computation used when a
// command is delivered. The timeout is `now + TimeoutSec`, normalized to UTC.
// A non-positive TimeoutSec falls back to the 300s default.
func TestTimeoutCalculation(t *testing.T) {
	now := time.Date(2026, 7, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		timeoutSec int
		expected   time.Duration
	}{
		{"default 300s", 300, 300 * time.Second},
		{"short 30s", 30, 30 * time.Second},
		{"long 3600s", 3600, 3600 * time.Second},
		{"zero falls back to 300s", 0, 300 * time.Second},
		{"negative falls back to 300s", -5, 300 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeTimeoutAt(now, tt.timeoutSec)
			gotDuration := got.Sub(now)
			if gotDuration != tt.expected {
				t.Errorf("ComputeTimeoutAt(now, %d) delta = %v, want %v", tt.timeoutSec, gotDuration, tt.expected)
			}
			if got.Location() != time.UTC {
				t.Errorf("ComputeTimeoutAt must return UTC, got %v", got.Location())
			}
		})
	}
}

// TestClaimPendingQuery verifies the claimPending query string contains the
// load-bearing clauses that make the worker correct: it must select from
// cloud_commands, filter on status IN (PENDING, RETRYABLE_FAILED), respect
// next_retry_at, be LIMIT-bounded, and use FOR UPDATE SKIP LOCKED to avoid
// contention. We assert on the string rather than executing it so the test
// runs without a live database.
func TestClaimPendingQuery(t *testing.T) {
	q := claimPendingQuerySQL

	mustContain := []string{
		"FROM cloud_commands",
		"status IN ('PENDING', 'RETRYABLE_FAILED')",
		"next_retry_at IS NULL OR next_retry_at <= NOW()",
		"ORDER BY id ASC",
		"LIMIT ?",
		"FOR UPDATE SKIP LOCKED",
		"command_id",
		"vehicle_id",
		"gateway_id",
		"command_type",
		"payload",
		"timeout_at",
	}
	for _, want := range mustContain {
		if !strings.Contains(q, want) {
			t.Errorf("claimPendingQuerySQL missing %q", want)
		}
	}

	// The query must lock rows here — without FOR UPDATE SKIP LOCKED two
	// workers could claim the same command. The clause must be present and
	// must be the SKIP LOCKED variant so contended rows are skipped rather
	// than blocking the second worker.
	if !strings.Contains(strings.ToUpper(q), "FOR UPDATE SKIP LOCKED") {
		t.Error("claimPendingQuerySQL must use FOR UPDATE SKIP LOCKED")
	}
}

// TestFromConfigDefaults verifies that FromConfig fills in sane defaults when
// the upstream Config leaves the command fields at zero values.
func TestFromConfigDefaults(t *testing.T) {
	cfg := FromConfig(config.Config{WorkerName: "command-worker-test"})
	if cfg.BatchSize != 32 {
		t.Errorf("default BatchSize = %d, want 32", cfg.BatchSize)
	}
	if cfg.MaxRetries != 5 {
		t.Errorf("default MaxRetries = %d, want 5", cfg.MaxRetries)
	}
	if cfg.TimeoutSec != 300 {
		t.Errorf("default TimeoutSec = %d, want 300", cfg.TimeoutSec)
	}
	if cfg.PollInterval != 1*time.Second {
		t.Errorf("default PollInterval = %v, want 1s", cfg.PollInterval)
	}
}

// TestFromConfigOverride verifies that FromConfig honors explicit non-zero
// values from the upstream Config.
func TestFromConfigOverride(t *testing.T) {
	cfg := FromConfig(config.Config{
		CommandBatchSize:    64,
		CommandPollInterval: 2 * time.Second,
		CommandMaxRetries:   3,
		CommandTimeoutSec:   120,
	})
	if cfg.BatchSize != 64 {
		t.Errorf("BatchSize = %d, want 64", cfg.BatchSize)
	}
	if cfg.PollInterval != 2*time.Second {
		t.Errorf("PollInterval = %v, want 2s", cfg.PollInterval)
	}
	if cfg.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want 3", cfg.MaxRetries)
	}
	if cfg.TimeoutSec != 120 {
		t.Errorf("TimeoutSec = %d, want 120", cfg.TimeoutSec)
	}
}

// TestStatusConstants verifies the persisted status constants match the
// documented state machine string values.
func TestStatusConstants(t *testing.T) {
	tests := []struct {
		got, want string
	}{
		{StatusPending, "PENDING"},
		{StatusDelivering, "DELIVERING"},
		{StatusDelivered, "DELIVERED"},
		{StatusAcked, "ACKED"},
		{StatusRetryableFailed, "RETRYABLE_FAILED"},
		{StatusFailed, "FAILED"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("status constant = %q, want %q", tt.got, tt.want)
		}
	}
}

// TestStuckThreshold verifies the stuck recovery threshold is 5 minutes, so
// recoverStuck reclaims DELIVERING rows abandoned for longer than that.
func TestStuckThreshold(t *testing.T) {
	if stuckThreshold != 5*time.Minute {
		t.Errorf("stuckThreshold = %v, want 5m", stuckThreshold)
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

// errOf returns a simple error with the given message, for use in truncateErr
// tests.
type stringError string

func (e stringError) Error() string { return string(e) }

func errOf(msg string) error { return stringError(msg) }
