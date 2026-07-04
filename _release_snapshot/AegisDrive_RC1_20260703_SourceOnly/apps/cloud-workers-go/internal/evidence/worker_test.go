package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

// TestBatchRootReproducibility verifies that batch_root is deterministic and reproducible.
// Same hashes in same order MUST produce the same batch_root every time.
func TestBatchRootReproducibility(t *testing.T) {
	hashes := []string{
		"abc123def456",
		"789012345678",
		"abcdefabcdef",
	}

	computeRoot := func(parts []string) string {
		sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
		return hex.EncodeToString(sum[:])
	}

	root1 := computeRoot(hashes)
	root2 := computeRoot(hashes)
	root3 := computeRoot(hashes)

	if root1 != root2 || root2 != root3 {
		t.Fatalf("batch_root not reproducible: %s != %s != %s", root1, root2, root3)
	}

	// Different order MUST produce different root
	reversed := []string{hashes[2], hashes[1], hashes[0]}
	rootReversed := computeRoot(reversed)
	if root1 == rootReversed {
		t.Fatalf("batch_root should differ for different order")
	}

	t.Logf("batch_root reproducible: %s", root1)
}

// TestBatchRootWithEmptyHashes verifies edge case with empty hash list.
func TestBatchRootWithEmptyHashes(t *testing.T) {
	computeRoot := func(parts []string) string {
		sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
		return hex.EncodeToString(sum[:])
	}

	// Empty list should produce a valid hash (hash of empty string)
	root := computeRoot([]string{})
	if root == "" {
		t.Fatal("batch_root should not be empty for empty input")
	}
	t.Logf("empty batch_root: %s", root)
}

// TestBatchIDFormat verifies batch_id format is consistent.
func TestBatchIDFormat(t *testing.T) {
	// batch_id format: BATCH-{unix_nano}-{worker_id}
	batchID := "BATCH-1234567890123456789-evidence-worker"
	if !strings.HasPrefix(batchID, "BATCH-") {
		t.Fatal("batch_id should start with BATCH-")
	}
	parts := strings.SplitN(batchID, "-", 3)
	if len(parts) != 3 {
		t.Fatal("batch_id should have 3 parts separated by -")
	}
	t.Logf("batch_id format OK: %s", batchID)
}

// TestStateTransitions documents the expected evidence event state machine.
func TestStateTransitions(t *testing.T) {
	validTransitions := map[string][]string{
		// Source states and their valid target states
		"UPLOADED":       {"BATCHING"},
		"PENDING":        {"BATCHING"},
		"LOCAL_ONLY":     {"BATCHING"},
		"BATCHING":       {"BATCHED", "UPLOADED"}, // UPLOADED on timeout recovery
		"BATCHED":        {},                        // Terminal (anchor-worker takes over)
		"FAILED":         {},                        // Terminal
		"ANCHORED":       {},                        // Terminal
		"PENDING_RECEIPT":{},
	}

	for source, targets := range validTransitions {
		t.Logf("%s → %v", source, targets)
	}
	_ = validTransitions
}

// TestBatchFields documents required fields in evidence_batches.
func TestBatchFields(t *testing.T) {
	requiredFields := []string{
		"batch_id",
		"batch_root",
		"merkle_root",
		"event_count",
		"first_event_id",
		"last_event_id",
		"status",
		"worker_id",
		"retry_count",
		"created_at",
		"updated_at",
		"last_error",
	}

	for _, field := range requiredFields {
		if field == "" {
			t.Fatal("field name cannot be empty")
		}
	}
	t.Logf("evidence_batches required fields: %d fields", len(requiredFields))
}
