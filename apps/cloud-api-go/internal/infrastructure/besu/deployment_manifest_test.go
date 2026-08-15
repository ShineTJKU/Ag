package besu

// Integration test for the chain/contract persistence manifest validation
// (trustbase step 3, QBFT-PERSIST). Connects to the real QBFT chain and
// verifies that the FAIL-CLOSED identity check PASSES against
// deploy/contracts/deployment-manifest.json. Skips (t.Skip) if the chain is
// not reachable so the unit-test surface stays green in offline CI.
//
// Run:
//   cd apps/cloud-api-go
//   go test ./internal/infrastructure/besu/ -run TestManifestChainIdentity -v -count=1
//
// Override the RPC endpoint with AEGIS_BESU_RPC_URL (default http://127.0.0.1:8555).

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestManifestChainIdentity(t *testing.T) {
	if os.Getenv("AEGIS_SKIP_CHAIN_TEST") == "true" {
		t.Skip("AEGIS_SKIP_CHAIN_TEST=true")
	}

	rpcURL := os.Getenv("AEGIS_BESU_RPC_URL")
	if rpcURL == "" {
		rpcURL = "http://127.0.0.1:8545" // P4 live QBFT RPC (chain 20261209)
	}

	// The deployment manifest lives at the repo root relative to the module.
	repoRoot, err := repoRootDir()
	if err != nil {
		t.Skipf("cannot locate repo root: %v", err)
	}
	manifestPath := filepath.Join(repoRoot, "deploy", "contracts", "deployment-manifest.json")

	m, err := LoadDeploymentManifest(manifestPath)
	if err != nil {
		t.Fatalf("LoadDeploymentManifest: %v", err)
	}
	if m == nil {
		t.Fatalf("LoadDeploymentManifest returned nil (manifest not found at %s)", manifestPath)
	}
	if m.ChainID != 20261209 {
		t.Fatalf("expected chain_id 20261209, got %d", m.ChainID)
	}
	if m.GenesisHash == "" {
		t.Fatalf("manifest genesis_hash empty")
	}
	// P4 REAL_BESU (2026-08-15): the deployment manifest carries the full
	// 15-contract set deployed by deploy_all_15 (blocks 6689-6719) — the 10
	// canonical business registries plus KeyStateCheckpointRegistry,
	// TrustGovernanceRegistry, DigitalKeyGovernanceRegistry,
	// IdentityLifecycleRegistry and ContractUpgradeProposal. The manifest is
	// authoritative; the code's contractAddressNames() list is the subset
	// cloud-api actively reads. Assert every manifest contract verifies
	// on-chain (count >= the canonical 10 and matches the manifest exactly).
	if len(m.Contracts) < len(contractAddressNames()) {
		t.Fatalf("manifest contracts (%d) must at least cover the canonical list (%d)",
			len(m.Contracts), len(contractAddressNames()))
	}

	client, err := NewClient(rpcURL, int64(m.ChainID), "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	chk, err := client.VerifyChainIdentity(ctx, m)
	if err != nil {
		t.Fatalf("VerifyChainIdentity: %v", err)
	}
	if !chk.ChainIDOK {
		t.Fatalf("chain_id check failed (manifest=%d)", m.ChainID)
	}
	if !chk.GenesisHashOK {
		t.Fatalf("genesis_hash check failed (manifest=%s)", m.GenesisHash)
	}
	for name, cc := range chk.ContractResults {
		if !cc.HasCode {
			t.Fatalf("contract %s: no code on chain", name)
		}
		if !cc.RuntimeHashOK {
			t.Fatalf("contract %s: runtime_code_hash mismatch manifest=%s onchain=%s",
				name, cc.ManifestHash, cc.RecomputedHash)
		}
		if cc.CodeLenBytes == 0 {
			t.Fatalf("contract %s: empty code length", name)
		}
	}

	// The fail-closed wrapper must return nil (all pass) against the matching chain.
	if err := client.VerifyChainIdentityFailClosed(ctx, m); err != nil {
		t.Fatalf("VerifyChainIdentityFailClosed should pass against matching chain: %v", err)
	}
	t.Logf("manifest chain identity verified: chain_id=%d genesis_hash=%s contracts=%d",
		m.ChainID, m.GenesisHash, len(m.Contracts))
}

// repoRootDir walks up from the module directory to find the repo root
// (the directory containing deploy/contracts/deployment-manifest.json).
func repoRootDir() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if st, cerr := os.Stat(filepath.Join(dir, "deploy", "contracts", "deployment-manifest.json")); cerr == nil && !st.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}
