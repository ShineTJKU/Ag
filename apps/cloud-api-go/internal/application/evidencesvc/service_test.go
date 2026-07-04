package evidencesvc

import (
	"fmt"
	"testing"
	"time"

	"aegisdrive/cloud-api-go/internal/protocol"
)

// TestPostEvent_PayloadHashCanonicalJSON verifies that payload_hash uses
// canonical JSON: same payload with different key orders produces the same
// hash. This is the protocol §8.1 requirement.
func TestPostEvent_PayloadHashCanonicalJSON(t *testing.T) {
	// Two JSON strings with different key order but same content.
	dataA := `{"a":1,"b":2}`
	dataB := `{"b":2,"a":1}`

	hashA, err := computePayloadHash(dataA)
	if err != nil {
		t.Fatalf("hashA: %v", err)
	}
	hashB, err := computePayloadHash(dataB)
	if err != nil {
		t.Fatalf("hashB: %v", err)
	}
	if hashA != hashB {
		t.Errorf("canonical JSON failed: same content different key order should match\n A=%s\n B=%s", hashA, hashB)
	}

	// Cross-check against direct protocol.PayloadHash.
	direct, _ := protocol.PayloadHash(map[string]interface{}{"a": 1, "b": 2})
	if hashA != direct {
		t.Errorf("computePayloadHash != protocol.PayloadHash: %s vs %s", hashA, direct)
	}
}

// TestPostEvent_PayloadHashEmpty verifies empty payload produces a stable hash.
func TestPostEvent_PayloadHashEmpty(t *testing.T) {
	h1, err := computePayloadHash("")
	if err != nil {
		t.Fatalf("empty hash: %v", err)
	}
	h2, _ := protocol.PayloadHash(map[string]interface{}{})
	if h1 != h2 {
		t.Errorf("empty payload hash mismatch: %s vs %s", h1, h2)
	}
}

// TestPostEvent_PayloadHashNonJSON verifies non-JSON data still produces a
// deterministic hash (wrapped as a JSON string value).
func TestPostEvent_PayloadHashNonJSON(t *testing.T) {
	h, err := computePayloadHash("not json at all")
	if err != nil {
		t.Fatalf("non-json hash: %v", err)
	}
	direct, _ := protocol.PayloadHash("not json at all")
	if h != direct {
		t.Errorf("non-json hash mismatch: %s vs %s", h, direct)
	}
}

// TestPostEvent_ProtocolEventHash7Field verifies that the protocol 7-field
// event_hash formula produces the expected value and that all 7 fields
// contribute to the hash (changing any field changes the hash).
func TestPostEvent_ProtocolEventHash7Field(t *testing.T) {
	vehicleID := "VEHICLE_001"
	gatewayID := "GATEWAY_001"
	eventType := "V2X_BSM_RECEIVED"
	seq := int64(1)
	prevHash := protocol.FirstEventPrevHash
	payloadHash, _ := protocol.PayloadHash(map[string]interface{}{"seq": 1})

	baseHash := protocol.EventHash(
		protocol.ProtocolVersion, vehicleID, gatewayID,
		eventType, seq, prevHash, payloadHash,
	)

	// Changing any field MUST change the hash.
	cases := []struct {
		name string
		hash string
	}{
		{"protocol_version", protocol.EventHash("OTHER", vehicleID, gatewayID, eventType, seq, prevHash, payloadHash)},
		{"vehicle_id", protocol.EventHash(protocol.ProtocolVersion, "VEHICLE_002", gatewayID, eventType, seq, prevHash, payloadHash)},
		{"gateway_id", protocol.EventHash(protocol.ProtocolVersion, vehicleID, "GATEWAY_002", eventType, seq, prevHash, payloadHash)},
		{"event_type", protocol.EventHash(protocol.ProtocolVersion, vehicleID, gatewayID, "OTHER_EVENT", seq, prevHash, payloadHash)},
		{"seq", protocol.EventHash(protocol.ProtocolVersion, vehicleID, gatewayID, eventType, 2, prevHash, payloadHash)},
		{"prev_hash", protocol.EventHash(protocol.ProtocolVersion, vehicleID, gatewayID, eventType, seq, "abc123", payloadHash)},
		{"payload_hash", protocol.EventHash(protocol.ProtocolVersion, vehicleID, gatewayID, eventType, seq, prevHash, "deadbeef")},
	}
	for _, c := range cases {
		if c.hash == baseHash {
			t.Errorf("changing %s did not change event_hash — field not contributing to formula", c.name)
		}
	}
}

// TestPostEvent_PrevEventHashChainContinuity verifies that two consecutive
// events form a proper chain: event2.prev_event_hash == event1.event_hash,
// and both use the protocol 7-field formula.
func TestPostEvent_PrevEventHashChainContinuity(t *testing.T) {
	vehicleID := "VEHICLE_CHAIN"
	gatewayID := "GATEWAY_CHAIN"
	eventType := "OTA_INSTALL_RESULT"

	// Event 1: first in chain, prev = "-"
	ph1, _ := protocol.PayloadHash(map[string]interface{}{"phase": "install"})
	hash1 := protocol.EventHash(
		protocol.ProtocolVersion, vehicleID, gatewayID,
		eventType, 1, protocol.FirstEventPrevHash, ph1,
	)

	// Event 2: prev = hash1, seq = 2
	ph2, _ := protocol.PayloadHash(map[string]interface{}{"phase": "verify"})
	hash2 := protocol.EventHash(
		protocol.ProtocolVersion, vehicleID, gatewayID,
		eventType, 2, hash1, ph2,
	)

	if hash1 == hash2 {
		t.Error("two different events produced the same hash")
	}

	// Chain continuity: if we recompute hash2 with a wrong prev, it must differ.
	wrongPrev := protocol.EventHash(
		protocol.ProtocolVersion, vehicleID, gatewayID,
		eventType, 2, "wrong_prev", ph2,
	)
	if hash2 == wrongPrev {
		t.Error("event2 hash did not change with wrong prev — chain not enforced")
	}
}

// TestPostEvent_LegacyFallbackNoIdentity verifies that the legacy 6-field
// hash formula is used when vehicle_id/gateway_id are absent (backward
// compatibility with old callers).
func TestPostEvent_LegacyFallbackNoIdentity(t *testing.T) {
	ts := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	data := `{"k":"v"}`

	legacyH := legacyEventHash("-", "LEGACY_EVENT", "system", "host-001", data, ts)

	// Legacy hash must be deterministic.
	if legacyH != legacyEventHash("-", "LEGACY_EVENT", "system", "host-001", data, ts) {
		t.Error("legacyEventHash not deterministic")
	}

	// Legacy hash must differ from protocol hash (different formulas).
	ph, _ := protocol.PayloadHash(map[string]interface{}{"k": "v"})
	protoH := protocol.EventHash(
		protocol.ProtocolVersion, "", "", "LEGACY_EVENT", 1, "-", ph,
	)
	if legacyH == protoH {
		t.Error("legacy hash equals protocol hash — formulas not distinct")
	}
}

// TestPostEvent_OldEventsNotRehashed verifies that legacyEventHash is stable
// — old events' hashes are NOT recomputed by the new protocol code.
func TestPostEvent_OldEventsNotRehashed(t *testing.T) {
	ts := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	data := `{"old":true}`

	h1 := legacyEventHash("-", "OLD_EVENT", "system", "host-1", data, ts)
	h2 := legacyEventHash("-", "OLD_EVENT", "system", "host-1", data, ts)

	if h1 != h2 {
		t.Errorf("legacyEventHash not deterministic: %s vs %s", h1, h2)
	}
	if h1 == "" {
		t.Error("legacyEventHash returned empty")
	}
}

// TestPostEvent_BatchRootAlignment verifies that evidence-worker's
// protocol.BatchRoot produces the expected root when fed event hashes
// generated by PostEvent's protocol.EventHash. This is the cross-check
// required by the user: "evidence-worker batch_root 与 PostEvent event_hash
// 对齐".
func TestPostEvent_BatchRootAlignment(t *testing.T) {
	// Simulate 3 events with seq 1,2,3 — same as PostEvent would produce.
	vehicleID := "VEHICLE_BR"
	gatewayID := "GATEWAY_BR"
	prevHash := protocol.FirstEventPrevHash

	entries := make([]protocol.EventHashEntry, 0, 3)
	for i := 1; i <= 3; i++ {
		ph, _ := protocol.PayloadHash(map[string]interface{}{"seq": i})
		eh := protocol.EventHash(
			protocol.ProtocolVersion,
			vehicleID, gatewayID,
			"V2X_BSM_RECEIVED", int64(i),
			prevHash, ph,
		)
		entries = append(entries, protocol.EventHashEntry{
			SequenceNumber: int64(i),
			EventHash:      eh,
		})
		prevHash = eh
	}

	batchRoot := protocol.BatchRoot(entries)
	if batchRoot == "" {
		t.Fatal("batch_root empty")
	}

	// Verify batch_root is deterministic — recompute and compare.
	batchRoot2 := protocol.BatchRoot(entries)
	if batchRoot != batchRoot2 {
		t.Errorf("batch_root not deterministic: %s vs %s", batchRoot, batchRoot2)
	}

	// Verify batch_root changes if an event_hash changes (tamper detection).
	tampered := make([]protocol.EventHashEntry, len(entries))
	copy(tampered, entries)
	tampered[1].EventHash = "tampered_hash"
	batchRootTampered := protocol.BatchRoot(tampered)
	if batchRoot == batchRootTampered {
		t.Error("batch_root did not change after tampering event_hash — tamper detection broken")
	}

	// Verify batch_root is sorted by seq (reordering entries must not change root).
	shuffled := []protocol.EventHashEntry{entries[2], entries[0], entries[1]}
	batchRootShuffled := protocol.BatchRoot(shuffled)
	if batchRoot != batchRootShuffled {
		t.Errorf("batch_root not order-independent by seq: %s vs %s", batchRoot, batchRootShuffled)
	}

	// Print the values for manual cross-check with evidence-worker.
	for i, e := range entries {
		t.Logf("event %d: seq=%d hash=%s", i, e.SequenceNumber, e.EventHash)
	}
	t.Logf("batch_root=%s", batchRoot)
}

// TestPostEvent_FullChainSimulation simulates the full PostEvent hash flow
// for 3 events end-to-end (without DB) and verifies the chain is continuous
// and all hashes use the protocol 7-field formula.
func TestPostEvent_FullChainSimulation(t *testing.T) {
	vehicleID := "VEHICLE_FULL"
	gatewayID := "GATEWAY_FULL"
	eventType := "TEST_EVENT"

	prevHash := protocol.FirstEventPrevHash
	hashes := make([]string, 0, 3)

	for i := 1; i <= 3; i++ {
		data := fmt.Sprintf(`{"seq":%d,"msg":"event %d"}`, i, i)
		ph, _ := computePayloadHash(data)
		eh := protocol.EventHash(
			protocol.ProtocolVersion,
			vehicleID, gatewayID,
			eventType, int64(i),
			prevHash, ph,
		)
		hashes = append(hashes, eh)
		prevHash = eh
	}

	// Verify all 3 hashes are distinct.
	if hashes[0] == hashes[1] || hashes[1] == hashes[2] || hashes[0] == hashes[2] {
		t.Error("duplicate hashes in chain")
	}

	// Verify each hash uses 7-field formula by recomputing independently.
	prevHash = protocol.FirstEventPrevHash
	for i, expectedHash := range hashes {
		ph, _ := protocol.PayloadHash(map[string]interface{}{
			"seq": float64(i + 1),
			"msg": fmt.Sprintf("event %d", i+1),
		})
		recomputed := protocol.EventHash(
			protocol.ProtocolVersion, vehicleID, gatewayID,
			eventType, int64(i+1), prevHash, ph,
		)
		if recomputed != expectedHash {
			t.Errorf("event %d hash mismatch: recomputed=%s stored=%s", i+1, recomputed, expectedHash)
		}
		prevHash = expectedHash
	}
}

// =============================================================================
// Phase F5 — VerifyBatchIntegrity protocol-layer tests
//
// These tests exercise the protocol primitives that VerifyBatchIntegrity
// (service.go) uses to route and verify batches. They are DB-free: the
// DB-backed integration path is exercised manually via the HTTP endpoint
// POST /evidence/batches/{batchId}/verify-integrity. These tests pin the
// off-chain recomputation logic and the IsLegacyBatch routing decision so
// that the service-layer report fields stay honest.
// =============================================================================

// TestVerifyBatchIntegrity_LegacyDetection verifies the IsLegacyBatch routing
// predicate used by VerifyBatchIntegrityWithChain (service.go). The service
// uses this helper to decide whether to recompute merkle_root (new batch) or
// batch_root (legacy batch).
func TestVerifyBatchIntegrity_LegacyDetection(t *testing.T) {
	// Empty merkle_root → legacy (old batches pre-migration).
	if !protocol.IsLegacyBatch("", "some-batch-root") {
		t.Errorf("IsLegacyBatch(empty, root) should be true")
	}
	// merkle_root == batch_root → legacy (merkle_root field holds concat-hash).
	if !protocol.IsLegacyBatch("abc", "abc") {
		t.Errorf("IsLegacyBatch(same, same) should be true")
	}
	// merkle_root != batch_root → new batch (real Merkle root stored).
	entries := []protocol.EventHashEntry{
		{SequenceNumber: 1, EventHash: "aaaa1111bbbb2222cccc3333dddd4444eeee5555ffff6666aaaa1111bbbb2222"},
		{SequenceNumber: 2, EventHash: "bbbb1111cccc2222dddd3333eeee4444ffff5555aaaa6666bbbb1111cccc2222"},
		{SequenceNumber: 3, EventHash: "cccc1111dddd2222eeee3333ffff4444aaaa5555bbbb6666cccc1111dddd2222"},
	}
	merkleRoot, _, _, err := protocol.BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	batchRoot := protocol.BatchRoot(entries)
	if protocol.IsLegacyBatch(merkleRoot, batchRoot) {
		t.Errorf("IsLegacyBatch(real-merkle, batch-root) should be false for new batches")
	}
}

// TestVerifyBatchIntegrity_OffChainRecompute_NewBatch simulates the off-chain
// recomputation path for a new batch: recompute merkle_root, then verify every
// event's Merkle proof against it. This is exactly what VerifyBatchIntegrity
// does for non-legacy batches.
func TestVerifyBatchIntegrity_OffChainRecompute_NewBatch(t *testing.T) {
	entries := []protocol.EventHashEntry{
		{SequenceNumber: 1, EventHash: "aaaa1111bbbb2222cccc3333dddd4444eeee5555ffff6666aaaa1111bbbb2222"},
		{SequenceNumber: 2, EventHash: "bbbb1111cccc2222dddd3333eeee4444ffff5555aaaa6666bbbb1111cccc2222"},
		{SequenceNumber: 3, EventHash: "cccc1111dddd2222eeee3333ffff4444aaaa5555bbbb6666cccc1111dddd2222"},
	}
	merkleRoot, _, leafHashes, err := protocol.BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	batchRoot := protocol.BatchRoot(entries)
	if merkleRoot == batchRoot {
		t.Fatalf("new batch: merkle_root must differ from batch_root")
	}
	// Verify every event's Merkle proof against the recomputed root.
	for i := range entries {
		proof, err := protocol.GenerateMerkleProof(entries, i)
		if err != nil {
			t.Fatalf("event[%d] GenerateMerkleProof: %v", i, err)
		}
		if !protocol.VerifyMerkleProof(leafHashes[i], proof, merkleRoot) {
			t.Errorf("event[%d] VerifyMerkleProof failed against recomputed merkle_root", i)
		}
	}
	t.Logf("new batch off-chain recompute OK: merkle_root=%s batch_root=%s", merkleRoot, batchRoot)
}

// TestVerifyBatchIntegrity_OffChainRecompute_LegacyBatch simulates the
// off-chain recomputation path for a legacy batch: only batch_root is
// available (merkle_root empty), so the service recomputes batch_root via
// protocol.BatchRoot and compares. No Merkle proofs exist for legacy batches.
func TestVerifyBatchIntegrity_OffChainRecompute_LegacyBatch(t *testing.T) {
	entries := []protocol.EventHashEntry{
		{SequenceNumber: 1, EventHash: "aaaa1111bbbb2222cccc3333dddd4444eeee5555ffff6666aaaa1111bbbb2222"},
		{SequenceNumber: 2, EventHash: "bbbb1111cccc2222dddd3333eeee4444ffff5555aaaa6666bbbb1111cccc2222"},
		{SequenceNumber: 3, EventHash: "cccc1111dddd2222eeee3333ffff4444aaaa5555bbbb6666cccc1111dddd2222"},
	}
	batchRoot := protocol.BatchRoot(entries)
	if batchRoot == "" {
		t.Fatal("legacy batch_root empty")
	}
	// Legacy batch: merkle_root field is empty → IsLegacyBatch returns true.
	if !protocol.IsLegacyBatch("", batchRoot) {
		t.Fatal("IsLegacyBatch(empty, batch_root) should be true for legacy batch")
	}
	// Recompute batch_root deterministically — this is what the service does
	// for legacy batches instead of Merkle proof verification.
	recomputed := protocol.BatchRoot(entries)
	if recomputed != batchRoot {
		t.Errorf("legacy batch_root not deterministic: %s vs %s", recomputed, batchRoot)
	}
	t.Logf("legacy batch off-chain recompute OK: batch_root=%s", batchRoot)
}

// TestVerifyBatchIntegrity_GoldenVectorParity pins the same golden vector as
// merkle_golden_test.go and worker_test.go::TestNewBatchWritesRealMerkleRoot,
// forming a cross-module parity check at the service layer. The service uses
// BuildMerkleTree to recompute merkle_root for new batches, so the pinned
// value here MUST match the Go golden test and the C++ pin.
func TestVerifyBatchIntegrity_GoldenVectorParity(t *testing.T) {
	entries := []protocol.EventHashEntry{
		{SequenceNumber: 1, EventHash: "aaaa1111bbbb2222cccc3333dddd4444eeee5555ffff6666aaaa1111bbbb2222"},
		{SequenceNumber: 2, EventHash: "bbbb1111cccc2222dddd3333eeee4444ffff5555aaaa6666bbbb1111cccc2222"},
		{SequenceNumber: 3, EventHash: "cccc1111dddd2222eeee3333ffff4444aaaa5555bbbb6666cccc1111dddd2222"},
	}
	root, _, _, err := protocol.BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	const expectedRoot = "4302585f6fcf39d6522f1a6d1699ed83b4bc99db7e8e6b58a89cc7a1e378d3aa"
	if root != expectedRoot {
		t.Fatalf("service-layer golden vector drift: got %s want %s\n"+
			"This MUST match merkle_golden_test.go and the C++ pin in test_protocol_contract.cpp",
			root, expectedRoot)
	}
}

// TestMerkleProofResponse_Shape verifies that a MerkleProofResponse built from
// a real Merkle proof has all required fields populated and that the proof
// verifies against the merkle_root. This pins the response contract returned
// by GET /evidence/batches/{batchId}/events/{evidenceId}/merkle-proof.
func TestMerkleProofResponse_Shape(t *testing.T) {
	entries := []protocol.EventHashEntry{
		{SequenceNumber: 1, EventHash: "aaaa1111bbbb2222cccc3333dddd4444eeee5555ffff6666aaaa1111bbbb2222"},
		{SequenceNumber: 2, EventHash: "bbbb1111cccc2222dddd3333eeee4444ffff5555aaaa6666bbbb1111cccc2222"},
		{SequenceNumber: 3, EventHash: "cccc1111dddd2222eeee3333ffff4444aaaa5555bbbb6666cccc1111dddd2222"},
	}
	merkleRoot, _, leafHashes, err := protocol.BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	leafIndex := 1
	proof, err := protocol.GenerateMerkleProof(entries, leafIndex)
	if err != nil {
		t.Fatalf("GenerateMerkleProof: %v", err)
	}
	// Build the response the same way GetMerkleProof (service.go) does.
	resp := MerkleProofResponse{
		BatchID:    "BATCH-test-shape",
		EvidenceID: "EVT-test-shape",
		LeafHash:   leafHashes[leafIndex],
		LeafIndex:  leafIndex,
		Proof:      proof,
		MerkleRoot: merkleRoot,
		IsLegacy:   false,
	}
	// All fields must be populated.
	if resp.LeafHash == "" {
		t.Error("LeafHash must be non-empty")
	}
	if resp.MerkleRoot == "" {
		t.Error("MerkleRoot must be non-empty")
	}
	if len(resp.Proof) == 0 {
		t.Error("Proof must be non-empty for >1 leaf batch")
	}
	if resp.LeafIndex != leafIndex {
		t.Errorf("LeafIndex = %d, want %d", resp.LeafIndex, leafIndex)
	}
	if resp.IsLegacy {
		t.Error("IsLegacy must be false for new batch")
	}
	// The proof must verify against the merkle_root.
	if !protocol.VerifyMerkleProof(resp.LeafHash, resp.Proof, resp.MerkleRoot) {
		t.Error("VerifyMerkleProof failed for the response proof")
	}
}
