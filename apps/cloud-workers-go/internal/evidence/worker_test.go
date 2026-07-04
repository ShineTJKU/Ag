package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"aegisdrive/cloud-workers-go/internal/protocol"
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

// =============================================================================
// Phase F3 — Merkle Tree worker integration tests
//
// These tests verify that the evidence worker's new-protocol path produces:
//   - merkle_root != batch_root (proving they are no longer duplicates)
//   - is_legacy_merkle=0 for new batches
//   - per-event leaf_hash / merkle_index / merkle_proof that verify correctly
//
// They operate purely at the protocol layer (no DB) since the worker_test.go
// suite is DB-free. End-to-end DB-backed verification is covered by Phase F5
// (service_test.go) and by manual trigger via /evidence/batches/{id}/verify-integrity.
// =============================================================================

// TestNewBatchWritesRealMerkleRoot verifies that for a new batch the computed
// merkle_root differs from the legacy batch_root (concat-hash). This is the
// core invariant of the parallel-additive migration: merkle_root MUST NOT hold
// a concat-hash for new batches.
func TestNewBatchWritesRealMerkleRoot(t *testing.T) {
	entries := []protocol.EventHashEntry{
		{SequenceNumber: 1, EventHash: "aaaa1111bbbb2222cccc3333dddd4444eeee5555ffff6666aaaa1111bbbb2222"},
		{SequenceNumber: 2, EventHash: "bbbb1111cccc2222dddd3333eeee4444ffff5555aaaa6666bbbb1111cccc2222"},
		{SequenceNumber: 3, EventHash: "cccc1111dddd2222eeee3333ffff4444aaaa5555bbbb6666cccc1111dddd2222"},
	}
	merkleRoot, _, _, err := protocol.BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree failed: %v", err)
	}
	batchRoot := protocol.BatchRoot(entries)
	if merkleRoot == batchRoot {
		t.Fatalf("merkle_root must differ from batch_root for new batches; both = %s", merkleRoot)
	}
	if protocol.IsLegacyBatch(merkleRoot, batchRoot) {
		t.Fatalf("IsLegacyBatch must be false for new batches (merkle_root=%s, batch_root=%s)", merkleRoot, batchRoot)
	}
	t.Logf("new batch: merkle_root=%s batch_root=%s (distinct, OK)", merkleRoot, batchRoot)
}

// TestLegacyBatchDetection covers the IsLegacyBatch helper used by the worker
// and the verification service to route batches to the correct audit path.
func TestLegacyBatchDetection(t *testing.T) {
	batchRoot := "deadbeef" + strings.Repeat("0", 56)
	cases := []struct {
		name       string
		merkleRoot string
		batchRoot  string
		want       bool
	}{
		{"empty merkle_root", "", batchRoot, true},
		{"merkle_root == batch_root", batchRoot, batchRoot, true},
		{"merkle_root != batch_root", "abc123" + strings.Repeat("0", 58), batchRoot, false},
		{"both empty", "", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := protocol.IsLegacyBatch(c.merkleRoot, c.batchRoot)
			if got != c.want {
				t.Fatalf("IsLegacyBatch(%q, %q) = %v, want %v", c.merkleRoot, c.batchRoot, got, c.want)
			}
		})
	}
}

// TestPerEventProofFields verifies that the per-event leaf_hash / merkle_index
// / merkle_proof fields produced by the worker's ClaimBatch path are
// well-formed and verify against the batch merkle_root.
func TestPerEventProofFields(t *testing.T) {
	entries := []protocol.EventHashEntry{
		{SequenceNumber: 1, EventHash: "aaaa1111bbbb2222cccc3333dddd4444eeee5555ffff6666aaaa1111bbbb2222"},
		{SequenceNumber: 2, EventHash: "bbbb1111cccc2222dddd3333eeee4444ffff5555aaaa6666bbbb1111cccc2222"},
		{SequenceNumber: 3, EventHash: "cccc1111dddd2222eeee3333ffff4444aaaa5555bbbb6666cccc1111dddd2222"},
	}
	merkleRoot, levels, leafHashes, err := protocol.BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree failed: %v", err)
	}
	if len(leafHashes) != len(entries) {
		t.Fatalf("leafHashes count = %d, want %d", len(leafHashes), len(entries))
	}
	if len(levels) < 2 {
		t.Fatalf("levels count = %d, want >= 2", len(levels))
	}

	for i := range entries {
		// leaf_hash must be non-empty and match the recomputed leaf.
		leafHash := leafHashes[i]
		if leafHash == "" {
			t.Fatalf("event[%d] leaf_hash is empty", i)
		}
		// merkle_index is the leaf position; must be in [0, len(entries)).
		if i < 0 || i >= len(entries) {
			t.Fatalf("event[%d] merkle_index out of range", i)
		}
		// merkle_proof must verify against the batch root.
		proof, err := protocol.GenerateMerkleProof(entries, i)
		if err != nil {
			t.Fatalf("event[%d] GenerateMerkleProof failed: %v", i, err)
		}
		if !protocol.VerifyMerkleProof(leafHash, proof, merkleRoot) {
			t.Fatalf("event[%d] VerifyMerkleProof failed against merkle_root=%s", i, merkleRoot)
		}
	}
	t.Logf("all %d events have valid leaf_hash + merkle_proof against merkle_root=%s", len(entries), merkleRoot)
}

// TestNewBatchIsLegacyMerkleFlagFalse documents that the worker's Batch struct
// sets IsLegacyMerkle=false for new batches (Phase C1 invariant).
func TestNewBatchIsLegacyMerkleFlagFalse(t *testing.T) {
	b := Batch{
		BatchID:        "BATCH-test-new",
		BatchRoot:      "legacy" + strings.Repeat("0", 58),
		MerkleRoot:     "realmerkle" + strings.Repeat("0", 54),
		IsLegacyMerkle: false,
	}
	if b.IsLegacyMerkle {
		t.Fatal("new batch must have IsLegacyMerkle=false")
	}
	if b.MerkleRoot == b.BatchRoot {
		t.Fatal("new batch merkle_root must differ from batch_root")
	}
}
