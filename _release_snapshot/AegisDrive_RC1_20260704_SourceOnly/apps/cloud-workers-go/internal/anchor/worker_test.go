package anchor

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestParseBlockNumber verifies hex block number parsing.
func TestParseBlockNumber(t *testing.T) {
	tests := []struct {
		input    string
		expected int64
		ok       bool
	}{
		{"0x1", 1, true},
		{"0x0a", 10, true},
		{"0x10", 16, true},
		{"0x1A2B", 6699, true},
		{"", 0, false},
		{"0x", 0, false},
		{"0X0", 0, false},
		{"invalid", 0, false},
		{"0x0", 0, false}, // 0 is not valid per parseBlockNumber
	}

	for _, tt := range tests {
		val, ok := parseBlockNumber(tt.input)
		if ok != tt.ok || (ok && val != tt.expected) {
			t.Errorf("parseBlockNumber(%q) = (%d, %v), want (%d, %v)",
				tt.input, val, ok, tt.expected, tt.ok)
		}
	}
}

// TestNullableString verifies nullable string helper.
func TestNullableString(t *testing.T) {
	if ns := nullableString(""); ns != nil {
		t.Error("empty string should return nil")
	}
	if ns := nullableString("hello"); ns != "hello" {
		t.Error("non-empty string should return itself")
	}
	if ns := nullableString("   "); ns != nil {
		t.Error("whitespace-only should return nil")
	}
}

// TestNullableValue verifies nullable value helper.
func TestNullableValue(t *testing.T) {
	if nv := nullableValue(nil); nv != nil {
		t.Error("nil should return nil")
	}
	if nv := nullableValue(""); nv != nil {
		t.Error("empty string should return nil")
	}
	if nv := nullableValue("hello"); nv != "hello" {
		t.Error("non-empty string should return itself")
	}
}

// TestMin helper.
func TestMin(t *testing.T) {
	if m := min(3, 5); m != 3 {
		t.Error("min(3,5) should be 3")
	}
	if m := min(5, 3); m != 3 {
		t.Error("min(5,3) should be 3")
	}
	if m := min(0, 0); m != 0 {
		t.Error("min(0,0) should be 0")
	}
}

// TestRetryBackoff verifies exponential backoff calculation.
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
		{0, 60 * time.Minute},  // default
		{10, 60 * time.Minute}, // default
	}

	for _, tt := range tests {
		result := retryBackoff(tt.retryCount)
		if result != tt.expected {
			t.Errorf("retryBackoff(%d) = %v, want %v", tt.retryCount, result, tt.expected)
		}
	}
}

// TestStatusTransitions documents the expected batch state machine.
func TestBatchStatusTransitions(t *testing.T) {
	type transition struct {
		from   string
		to     string
		trigger string // evidence-worker / anchor-worker / recovery / manual
	}

	transitions := []transition{
		{"BATCHED", "ANCHORING", "anchor-worker (atomic claim)"},
		{"ANCHORING", "PENDING_RECEIPT", "anchor-worker (tx submitted, no block yet)"},
		{"ANCHORING", "ANCHORED", "anchor-worker (receipt with block)"},
		{"ANCHORING", "FAILED", "anchor-worker (receipt 0x0)"},
		{"ANCHORING", "RETRYABLE_FAILED", "anchor-worker (chain error)"},
		{"PENDING_RECEIPT", "ANCHORED", "anchor-worker (receipt reconciliation)"},
		{"PENDING_RECEIPT", "FAILED", "anchor-worker (receipt timeout)"},
		{"RETRYABLE_FAILED", "ANCHORING", "anchor-worker (retry)"},
		{"RETRYABLE_FAILED", "FAILED", "anchor-worker (max retries exceeded)"},
	}

	for _, tr := range transitions {
		t.Logf("%s → %s (%s)", tr.from, tr.to, tr.trigger)
	}
	_ = transitions
}

// TestTimestampToUnixConversion verifies timestamp handling.
func TestTimestampToUnixConversion(t *testing.T) {
	now := time.Now().UTC()
	unix := now.Unix()

	// Verify round-trip is consistent at second granularity
	back := time.Unix(unix, 0).UTC()
	if back.Unix() != now.Unix() {
		t.Errorf("Unix timestamp round-trip: %d != %d", back.Unix(), now.Unix())
	}
}

// TestBlockNumberFormat verifies block number format expectations.
func TestBlockNumberFormat(t *testing.T) {
	validBlock := "0x1a2b3c"
	trimmed := strings.TrimPrefix(strings.TrimPrefix(validBlock, "0x"), "0X")
	val, err := strconv.ParseInt(trimmed, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	if val <= 0 {
		t.Fatal("block number must be positive")
	}
	t.Logf("block number %s = %d", validBlock, val)
}
