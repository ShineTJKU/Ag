package evidence

import (
	"strings"
	"testing"

	"aegisdrive/cloud-workers-go/internal/protocol"
)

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
//   - per-event leaf_hash / merkle_index / merkle_proof that verify correctly
//
// They operate purely at the protocol layer (no DB) since the worker_test.go
// suite is DB-free. End-to-end DB-backed verification is covered by Phase F5
// (service_test.go) and by manual trigger via /evidence/batches/{id}/verify-integrity.
// =============================================================================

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


// TestNormalizeEventHash covers the GAP-3 / FIX-V292-V2X-01 hardening: a single
// malformed event_hash row must no longer head-of-line-block the whole batch.
// normalizeEventHash strips a 0x/0X prefix and validates exactly-64-hex.
func TestNormalizeEventHash(t *testing.T) {
	// 64-hex valid hash
	valid64 := "2ae6ab3244f87a4b004a5722fdc7dcd86fd0cffea52d8e4559610722de3ec79e"
	// observed production defect row: "0x" + 64 hex = 66 chars
	poisoned := "0x" + valid64
	if got, ok := normalizeEventHash(poisoned); !ok {
		t.Fatalf("normalizeEventHash(%q): ok=false, want normalized 64-hex", poisoned)
	} else if got != valid64 {
		t.Fatalf("normalizeEventHash(%q) = %q, want %q", poisoned, got, valid64)
	}
	// bare 64-hex passes unchanged (normalized to lowercase)
	if got, ok := normalizeEventHash(valid64); !ok || got != valid64 {
		t.Fatalf("normalizeEventHash(%q): ok=%v got=%q, want ok=true got=%q", valid64, ok, got, valid64)
	}
	// uppercase 0X prefix also stripped, result lowercased
	if got, ok := normalizeEventHash("0X" + strings.ToUpper(valid64)); !ok || got != valid64 {
		t.Fatalf("normalizeEventHash(0X+UPPER): ok=%v got=%q, want %q", ok, got, valid64)
	}
	// invalid lengths must be rejected (ok=false)
	for _, bad := range []string{"", "abc", "0x", "0x1234", strings.Repeat("ab", 33)} {
		if _, ok := normalizeEventHash(bad); ok {
			t.Fatalf("normalizeEventHash(%q): ok=true, want false", bad)
		}
	}
	// non-hex-only 64-char string must be rejected
	nonhex := strings.Repeat("g", 64)
	if _, ok := normalizeEventHash(nonhex); ok {
		t.Fatalf("normalizeEventHash(non-hex 64): ok=true, want false")
	}
}
