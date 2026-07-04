package chain

import (
	"context"
	"os"
	"testing"
)

// TestVerifyNewBatchOnChain is an E2E test that calls the running Besu node
// to verify the on-chain anchored merkleRoot for the newly created batch
// matches the DB merkle_root (NOT the legacy batch_root).
func TestVerifyNewBatchOnChain(t *testing.T) {
	rpcURL := os.Getenv("AEGIS_BESU_RPC_URL")
	if rpcURL == "" {
		rpcURL = "http://127.0.0.1:8545"
	}
	batchID := os.Getenv("AEGIS_NEW_BATCH_ID")
	if batchID == "" {
		t.Skip("AEGIS_NEW_BATCH_ID not set; skipping live on-chain verification")
	}
	expectedMerkleRoot := os.Getenv("AEGIS_EXPECTED_MERKLE_ROOT")
	if expectedMerkleRoot == "" {
		t.Skip("AEGIS_EXPECTED_MERKLE_ROOT not set; skipping live on-chain verification")
	}
	expectedBatchRoot := os.Getenv("AEGIS_EXPECTED_BATCH_ROOT")
	if expectedBatchRoot == "" {
		t.Skip("AEGIS_EXPECTED_BATCH_ROOT not set; skipping live on-chain verification")
	}

	client, err := NewClient(rpcURL, 20261209, "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()
	onChainMerkleRoot, _, err := client.GetBatchOnChain(ctx, batchID)
	if err != nil {
		t.Fatalf("GetBatchOnChain(%s): %v", batchID, err)
	}
	t.Logf("on-chain merkleRoot for %s = %s", batchID, onChainMerkleRoot)
	t.Logf("expected DB merkle_root   = %s", expectedMerkleRoot)
	t.Logf("expected DB batch_root    = %s", expectedBatchRoot)

	if onChainMerkleRoot != expectedMerkleRoot {
		t.Errorf("on-chain merkleRoot != DB merkle_root: got=%s want=%s",
			onChainMerkleRoot, expectedMerkleRoot)
	}
	if onChainMerkleRoot == expectedBatchRoot && expectedMerkleRoot != expectedBatchRoot {
		t.Errorf("on-chain merkleRoot == DB batch_root: chain anchored legacy concat-hash, got=%s", onChainMerkleRoot)
	}

	ok, err := client.VerifyBatchExistsOnChain(ctx, batchID, expectedMerkleRoot)
	if err != nil {
		t.Fatalf("VerifyBatchExistsOnChain(merkle_root): %v", err)
	}
	if !ok {
		t.Errorf("VerifyBatchExistsOnChain(merkle_root) should be true")
	}
	t.Logf("VerifyBatchExistsOnChain(merkle_root) = %v (expected true)", ok)

	if expectedMerkleRoot != expectedBatchRoot {
		okLegacy, err := client.VerifyBatchExistsOnChain(ctx, batchID, expectedBatchRoot)
		if err != nil {
			t.Logf("VerifyBatchExistsOnChain(batch_root) err (acceptable for new batches): %v", err)
		} else if okLegacy {
			t.Errorf("VerifyBatchExistsOnChain(batch_root) should be false for new batch (chain must anchor true merkle_root, not legacy concat)")
		} else {
			t.Logf("VerifyBatchExistsOnChain(batch_root) = false (correct: chain rejects legacy concat for new batch)")
		}
	}
}
