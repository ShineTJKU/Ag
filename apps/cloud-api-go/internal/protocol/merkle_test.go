package protocol

import (
	"strings"
	"testing"
)

// helper: build n synthetic 64-char hex event hashes
func makeHashes(n int) []string {
	out := make([]string, n)
	hexChars := "0123456789abcdef"
	for i := 0; i < n; i++ {
		// 64-char hex: pattern aaaa...{hex_i}
		s := strings.Repeat("a", 60)
		// vary last 4 chars by index, staying within valid hex range
		s += string(hexChars[(i/16)%16]) + string(hexChars[i%16]) + "00"
		// ensure 64 chars
		if len(s) > 64 {
			s = s[:64]
		}
		for len(s) < 64 {
			s += "0"
		}
		out[i] = s
	}
	return out
}

func entriesFromHashes(hashes []string) []EventHashEntry {
	out := make([]EventHashEntry, len(hashes))
	for i, h := range hashes {
		out[i] = EventHashEntry{SequenceNumber: int64(i + 1), EventHash: h}
	}
	return out
}

// TestMerkleSingleLeaf: 1 event → root == leaf_hash, proof empty, verify true.
func TestMerkleSingleLeaf(t *testing.T) {
	entries := entriesFromHashes(makeHashes(1))
	root, levels, leafHashes, err := BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	if root != leafHashes[0] {
		t.Errorf("single leaf: root must equal leaf_hash, got root=%s leaf=%s", root, leafHashes[0])
	}
	if len(levels) != 1 {
		t.Errorf("single leaf: expected 1 level, got %d", len(levels))
	}
	proof, err := GenerateMerkleProof(entries, 0)
	if err != nil {
		t.Fatalf("GenerateMerkleProof: %v", err)
	}
	if len(proof) != 0 {
		t.Errorf("single leaf: expected empty proof, got %d nodes", len(proof))
	}
	if !VerifyMerkleProof(leafHashes[0], proof, root) {
		t.Errorf("single leaf: VerifyMerkleProof should be true")
	}
}

// TestMerkleTwoLeaves: 2 events → standard left/right parent.
func TestMerkleTwoLeaves(t *testing.T) {
	entries := entriesFromHashes(makeHashes(2))
	root, _, leafHashes, err := BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	expectedRoot := ParentHash(leafHashes[0], leafHashes[1])
	if root != expectedRoot {
		t.Errorf("two leaves: root mismatch got=%s want=%s", root, expectedRoot)
	}
	// proof for leaf 0: sibling is leaf 1 on the right (is_left=false)
	proof0, err := GenerateMerkleProof(entries, 0)
	if err != nil {
		t.Fatalf("proof0: %v", err)
	}
	if len(proof0) != 1 {
		t.Fatalf("expected 1 proof node, got %d", len(proof0))
	}
	if proof0[0].SiblingHash != leafHashes[1] || proof0[0].IsLeft {
		t.Errorf("proof0[0] wrong: %+v", proof0[0])
	}
	if !VerifyMerkleProof(leafHashes[0], proof0, root) {
		t.Errorf("two leaves: VerifyMerkleProof(0) should be true")
	}
	// proof for leaf 1: sibling is leaf 0 on the left (is_left=true)
	proof1, err := GenerateMerkleProof(entries, 1)
	if err != nil {
		t.Fatalf("proof1: %v", err)
	}
	if proof1[0].SiblingHash != leafHashes[0] || !proof1[0].IsLeft {
		t.Errorf("proof1[0] wrong: %+v", proof1[0])
	}
	if !VerifyMerkleProof(leafHashes[1], proof1, root) {
		t.Errorf("two leaves: VerifyMerkleProof(1) should be true")
	}
}

// TestMerkleThreeLeavesOdd: 3 events → duplicate-last on leaf layer.
func TestMerkleThreeLeavesOdd(t *testing.T) {
	entries := entriesFromHashes(makeHashes(3))
	root, levels, leafHashes, err := BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	// leaf layer: 3 nodes; level 1: 2 nodes (parent(0,1), parent(2,2)); level 2: 1 root
	if len(levels) != 3 {
		t.Fatalf("expected 3 levels, got %d", len(levels))
	}
	if len(levels[1]) != 2 {
		t.Errorf("level 1 expected 2 nodes, got %d", len(levels[1]))
	}
	expectedL1_0 := ParentHash(leafHashes[0], leafHashes[1])
	expectedL1_1 := ParentHash(leafHashes[2], leafHashes[2]) // duplicate-last
	if levels[1][0] != expectedL1_0 || levels[1][1] != expectedL1_1 {
		t.Errorf("level 1 mismatch: got %s %s", levels[1][0], levels[1][1])
	}
	expectedRoot := ParentHash(expectedL1_0, expectedL1_1)
	if root != expectedRoot {
		t.Errorf("three leaves root mismatch")
	}
	// verify all 3 proofs
	for i := 0; i < 3; i++ {
		proof, err := GenerateMerkleProof(entries, i)
		if err != nil {
			t.Fatalf("proof[%d]: %v", i, err)
		}
		if !VerifyMerkleProof(leafHashes[i], proof, root) {
			t.Errorf("three leaves: VerifyMerkleProof(%d) should be true", i)
		}
	}
}

// TestMerkleOrderMatters: same hashes different seq order → different root.
func TestMerkleOrderMatters(t *testing.T) {
	h := makeHashes(3)
	a := []EventHashEntry{
		{SequenceNumber: 1, EventHash: h[0]},
		{SequenceNumber: 2, EventHash: h[1]},
		{SequenceNumber: 3, EventHash: h[2]},
	}
	b := []EventHashEntry{
		{SequenceNumber: 1, EventHash: h[2]},
		{SequenceNumber: 2, EventHash: h[1]},
		{SequenceNumber: 3, EventHash: h[0]},
	}
	rootA, _, _, err := BuildMerkleTree(a)
	if err != nil {
		t.Fatalf("a: %v", err)
	}
	rootB, _, _, err := BuildMerkleTree(b)
	if err != nil {
		t.Fatalf("b: %v", err)
	}
	if rootA == rootB {
		t.Errorf("different event order should yield different root, both=%s", rootA)
	}
}

// TestMerkleSortBySeq: input order shuffled but same seq assignment → same root.
func TestMerkleSortBySeq(t *testing.T) {
	h := makeHashes(3)
	ordered := []EventHashEntry{
		{SequenceNumber: 1, EventHash: h[0]},
		{SequenceNumber: 2, EventHash: h[1]},
		{SequenceNumber: 3, EventHash: h[2]},
	}
	shuffled := []EventHashEntry{
		{SequenceNumber: 3, EventHash: h[2]},
		{SequenceNumber: 1, EventHash: h[0]},
		{SequenceNumber: 2, EventHash: h[1]},
	}
	rootA, _, _, err := BuildMerkleTree(ordered)
	if err != nil {
		t.Fatalf("ordered: %v", err)
	}
	rootB, _, _, err := BuildMerkleTree(shuffled)
	if err != nil {
		t.Fatalf("shuffled: %v", err)
	}
	if rootA != rootB {
		t.Errorf("same seq assignment should yield same root regardless of input slice order")
	}
}

// TestMerkleProofTamperFails: tampering a proof sibling → verify fails.
func TestMerkleProofTamperFails(t *testing.T) {
	entries := entriesFromHashes(makeHashes(4))
	root, _, leafHashes, err := BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	proof, err := GenerateMerkleProof(entries, 1)
	if err != nil {
		t.Fatalf("proof: %v", err)
	}
	// tamper first sibling
	proof[0].SiblingHash = strings.Repeat("0", 64)
	if VerifyMerkleProof(leafHashes[1], proof, root) {
		t.Errorf("tampered proof should not verify")
	}
}

// TestMerkleLeafTamperFails: tampering the leaf hash → verify fails.
func TestMerkleLeafTamperFails(t *testing.T) {
	entries := entriesFromHashes(makeHashes(4))
	root, _, leafHashes, err := BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	proof, err := GenerateMerkleProof(entries, 2)
	if err != nil {
		t.Fatalf("proof: %v", err)
	}
	tamperedLeaf := strings.Repeat("f", 64)
	if tamperedLeaf == leafHashes[2] {
		tamperedLeaf = strings.Repeat("e", 64)
	}
	if VerifyMerkleProof(tamperedLeaf, proof, root) {
		t.Errorf("tampered leaf should not verify")
	}
}

// TestMerkleRootTamperFails: wrong root → verify fails.
func TestMerkleRootTamperFails(t *testing.T) {
	entries := entriesFromHashes(makeHashes(4))
	_, _, leafHashes, err := BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	proof, err := GenerateMerkleProof(entries, 0)
	if err != nil {
		t.Fatalf("proof: %v", err)
	}
	wrongRoot := strings.Repeat("9", 64)
	if VerifyMerkleProof(leafHashes[0], proof, wrongRoot) {
		t.Errorf("wrong root should not verify")
	}
}

// TestMerkleEmptyBatchError: empty entries → error.
func TestMerkleEmptyBatchError(t *testing.T) {
	_, _, _, err := BuildMerkleTree(nil)
	if err == nil {
		t.Errorf("empty entries should return error")
	}
	_, err = GenerateMerkleProof(nil, 0)
	if err == nil {
		t.Errorf("empty entries proof should return error")
	}
	_, _, err = VerifyBatch(nil, "abc")
	if err == nil {
		t.Errorf("empty entries VerifyBatch should return error")
	}
}

// TestMerkleLeafIndexOutOfRange.
func TestMerkleLeafIndexOutOfRange(t *testing.T) {
	entries := entriesFromHashes(makeHashes(2))
	if _, err := GenerateMerkleProof(entries, -1); err == nil {
		t.Errorf("negative index should error")
	}
	if _, err := GenerateMerkleProof(entries, 2); err == nil {
		t.Errorf("index == len should error")
	}
}

// TestMerkleVerifyBatch: recompute matches BuildMerkleTree root.
func TestMerkleVerifyBatch(t *testing.T) {
	entries := entriesFromHashes(makeHashes(5))
	root, _, _, err := BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	ok, recomputed, err := VerifyBatch(entries, root)
	if err != nil {
		t.Fatalf("VerifyBatch: %v", err)
	}
	if !ok {
		t.Errorf("VerifyBatch should be true, recomputed=%s root=%s", recomputed, root)
	}
	// wrong expected root
	ok, _, err = VerifyBatch(entries, strings.Repeat("0", 64))
	if err != nil || ok {
		t.Errorf("VerifyBatch with wrong root should be false")
	}
}

// TestMerkleRootDiffersFromBatchRoot: legacy batch_root (concat) != true merkle_root.
func TestMerkleRootDiffersFromBatchRoot(t *testing.T) {
	entries := entriesFromHashes(makeHashes(3))
	batchRoot := BatchRoot(entries)
	merkleRoot, _, _, err := BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	if batchRoot == merkleRoot {
		t.Errorf("legacy batch_root must differ from true merkle_root for >1 events")
	}
	if batchRoot == "" || merkleRoot == "" {
		t.Errorf("roots should be non-empty")
	}
}

// TestIsLegacyBatch: empty or equal → legacy.
func TestIsLegacyBatch(t *testing.T) {
	if !IsLegacyBatch("", "abc") {
		t.Errorf("empty merkle_root should be legacy")
	}
	if !IsLegacyBatch("abc", "abc") {
		t.Errorf("merkle_root == batch_root should be legacy")
	}
	entries := entriesFromHashes(makeHashes(3))
	merkleRoot, _, _, _ := BuildMerkleTree(entries)
	batchRoot := BatchRoot(entries)
	if IsLegacyBatch(merkleRoot, batchRoot) {
		t.Errorf("real merkle_root != batch_root should NOT be legacy")
	}
}

// TestMerklePowerOfTwo: 4, 8 leaves — balanced tree, all proofs verify.
func TestMerklePowerOfTwo(t *testing.T) {
	for _, n := range []int{4, 8} {
		entries := entriesFromHashes(makeHashes(n))
		root, levels, leafHashes, err := BuildMerkleTree(entries)
		if err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
		// expected depth = log2(n) + 1
		expectedLevels := 0
		for x := n; x > 0; x /= 2 {
			expectedLevels++
		}
		if len(levels) != expectedLevels {
			t.Errorf("n=%d: expected %d levels got %d", n, expectedLevels, len(levels))
		}
		for i := 0; i < n; i++ {
			proof, err := GenerateMerkleProof(entries, i)
			if err != nil {
				t.Fatalf("n=%d proof[%d]: %v", n, i, err)
			}
			if !VerifyMerkleProof(leafHashes[i], proof, root) {
				t.Errorf("n=%d: proof[%d] should verify", n, i)
			}
		}
	}
}

// TestMerkleInvalidHexRejected: invalid event_hash hex must return error.
// Ensures no fallback to raw string bytes / ASCII concatenation.
func TestMerkleInvalidHexRejected(t *testing.T) {
	cases := []struct {
		name string
		hash string
	}{
		{"empty", ""},
		{"too short", "abc"},
		{"too long", strings.Repeat("a", 65)},
		{"non-hex char", "gggg" + strings.Repeat("0", 60)},
		{"uppercase not allowed", "AAAA" + strings.Repeat("0", 60)},
		{"odd length", "abc1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			entries := []EventHashEntry{
				{SequenceNumber: 1, EventHash: c.hash},
			}
			_, _, _, err := BuildMerkleTree(entries)
			if err == nil {
				t.Errorf("BuildMerkleTree should reject invalid hex %q", c.hash)
			}
			_, err = GenerateMerkleProof(entries, 0)
			if err == nil {
				t.Errorf("GenerateMerkleProof should reject invalid hex %q", c.hash)
			}
			_, _, err = VerifyBatch(entries, "abc")
			if err == nil {
				t.Errorf("VerifyBatch should reject invalid hex %q", c.hash)
			}
		})
	}
}

// TestVerifyMerkleProofInvalidHexReturnsFalse: invalid hex inputs to
// VerifyMerkleProof must return false (not crash, not fallback).
func TestVerifyMerkleProofInvalidHexReturnsFalse(t *testing.T) {
	validEntries := entriesFromHashes(makeHashes(2))
	root, _, leafHashes, err := BuildMerkleTree(validEntries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	proof, _ := GenerateMerkleProof(validEntries, 0)
	// Invalid leaf hash
	if VerifyMerkleProof("invalid", proof, root) {
		t.Errorf("invalid leaf hash should return false")
	}
	// Invalid root
	if VerifyMerkleProof(leafHashes[0], proof, "invalid") {
		t.Errorf("invalid root should return false")
	}
	// Invalid sibling in proof
	tamperedProof := []ProofNode{{SiblingHash: "invalid", IsLeft: false}}
	if VerifyMerkleProof(leafHashes[0], tamperedProof, root) {
		t.Errorf("invalid sibling hash should return false")
	}
}
