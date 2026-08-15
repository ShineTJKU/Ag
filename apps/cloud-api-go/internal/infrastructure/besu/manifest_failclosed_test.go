package besu

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestManifestChainIdentityFailClosed asserts the fail-closed path: when the
// manifest does NOT match the connected chain (wrong genesis hash / wrong
// contract code), VerifyChainIdentityFailClosed MUST return an error. The
// acceptance stack never reaches a "healthy" state against a mismatched chain.
func TestManifestChainIdentityFailClosed(t *testing.T) {
	if os.Getenv("AEGIS_SKIP_CHAIN_TEST") == "true" {
		t.Skip("AEGIS_SKIP_CHAIN_TEST=true")
	}
	rpcURL := os.Getenv("AEGIS_BESU_RPC_URL")
	if rpcURL == "" {
		rpcURL = "http://127.0.0.1:8545" // P4 live QBFT RPC (chain 20261209)
	}
	repoRoot, err := repoRootDir()
	if err != nil {
		t.Skipf("cannot locate repo root: %v", err)
	}
	manifestPath := filepath.Join(repoRoot, "deploy", "contracts", "deployment-manifest.json")
	m, err := LoadDeploymentManifest(manifestPath)
	if err != nil || m == nil {
		t.Fatalf("load manifest: %v (nil=%v)", err, m == nil)
	}
	client, err := NewClient(rpcURL, int64(m.ChainID), "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Negative 1: wrong genesis_hash must be detected as fail-closed.
	bad := *m
	bad.GenesisHash = "0x0000000000000000000000000000000000000000000000000000000000000000"
	if err := client.VerifyChainIdentityFailClosed(ctx, &bad); err == nil {
		t.Fatalf("expected BLOCKED on wrong genesis_hash, got nil")
	} else {
		t.Logf("fail-closed on wrong genesis_hash: %v", err)
	}

	// Negative 2: wrong chain_id must be detected.
	bad2 := *m
	bad2.ChainID = m.ChainID + 1
	if err := client.VerifyChainIdentityFailClosed(ctx, &bad2); err == nil {
		t.Fatalf("expected BLOCKED on wrong chain_id, got nil")
	} else {
		t.Logf("fail-closed on wrong chain_id: %v", err)
	}

	// Negative 3: a contract with a wrong address (no code) must be detected.
	bad3 := *m
	cp := map[string]ManifestContract{}
	for k, v := range m.Contracts {
		cp[k] = v
	}
	first := "EntityIdentityRegistry"
	c0 := cp[first]
	c0.ContractAddress = "0x0000000000000000000000000000000000000000"
	cp[first] = c0
	bad3.Contracts = cp
	if err := client.VerifyChainIdentityFailClosed(ctx, &bad3); err == nil {
		t.Fatalf("expected BLOCKED on empty-code contract, got nil")
	} else {
		t.Logf("fail-closed on no-code contract: %v", err)
	}

	// Sanity: the true manifest still passes (no false negative).
	if err := client.VerifyChainIdentityFailClosed(ctx, m); err != nil {
		t.Fatalf("true manifest should pass: %v", err)
	}
}
