package protocol

import (
	"testing"
)

// TestMerkleGoldenVector_PinnedForCppParity verifies the pinned Merkle root for
// a fixed 3-leaf input. The expected value is duplicated into
// apps/gateway-cpp/tests/test_protocol_contract.cpp::test_merkle_golden_vector_parity
// so any drift between Go and C++ is caught immediately.
//
// If this test is updated, the C++ pin MUST be updated to match.
func TestMerkleGoldenVector_PinnedForCppParity(t *testing.T) {
	entries := []EventHashEntry{
		{SequenceNumber: 1, EventHash: "aaaa1111bbbb2222cccc3333dddd4444eeee5555ffff6666aaaa1111bbbb2222"},
		{SequenceNumber: 2, EventHash: "bbbb1111cccc2222dddd3333eeee4444ffff5555aaaa6666bbbb1111cccc2222"},
		{SequenceNumber: 3, EventHash: "cccc1111dddd2222eeee3333ffff4444aaaa5555bbbb6666cccc1111dddd2222"},
	}
	root, _, leafHashes, err := BuildMerkleTree(entries)
	if err != nil {
		t.Fatalf("BuildMerkleTree: %v", err)
	}
	// Pinned root — DO NOT recompute at runtime in the assertion; the whole
	// point is to catch drift. If Go's implementation changes, this test fails
	// and the C++ pin must be updated in lockstep.
	const expectedRoot = "4302585f6fcf39d6522f1a6d1699ed83b4bc99db7e8e6b58a89cc7a1e378d3aa"
	if root != expectedRoot {
		t.Fatalf("pinned root drift: got %s want %s\n"+
			"If you intentionally changed the Merkle algorithm, update this "+
			"constant AND the C++ pin in test_protocol_contract.cpp::test_merkle_golden_vector_parity",
			root, expectedRoot)
	}
	// Pin leaf hashes too — these are the SHA256(0x00 || event_hash_bytes)
	// values for the 3 inputs above. C++ parity test checks the same.
	expectedLeaves := []string{
		"98522b22b5d3632464471b1ea2666eefd72e87d5813dde2206cbe74b4a32e063",
		"0575af6e77e9c30b5896a39d2ea992fd16de685037041f1172c4fabba20e17a0",
		"941754ed4c2a24d53cd935dc4f0bf8b8e8d835478abd6dc3dd203fb67ec9a57d",
	}
	for i, lh := range leafHashes {
		if lh != expectedLeaves[i] {
			t.Errorf("leaf[%d] drift: got %s want %s", i, lh, expectedLeaves[i])
		}
	}
	t.Logf("golden vector: root=%s leaves=%v", root, leafHashes)
}

