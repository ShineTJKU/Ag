package deposition

// chainreader_realchain_test.go — G4 GAP-1 REAL-chain wiring regression.
//
// This test proves the production wiring end-to-end against a LIVE Besu chain:
//  1. It GENUINELY anchors a fresh batch on the real chain (calls
//     GatewayEvidenceAnchorRegistry.registerBatch via chain.Client.RecordBatch),
//     so the on-chain root and transaction hash are real.
//  2. It cross-verifies that batch through the deposition.RealChainReader and
//     proves it can reach SETTLED_TRUSTED with an independent settlement platform.
//  3. It proves the SAME batch self-asserted as sourced from the settlement
//     platform (same-platform self-making) is DENIED even though the tx is real.
//
// Required env (real Besu must be running):
//   - AEGIS_BESU_RPC_URL              (default http://127.0.0.1:8545)
//   - AEGIS_BESU_ANCHOR_SIGNER_KEY    funded account private key (hex, no 0x)
//   - AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY  deployed registry address
//
// When these are absent the test is SKIPPED so `go test ./...` stays green on a
// machine without a running chain (the unit fail-closed suite always runs).

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"aegisdrive/cloud-workers-go/internal/chain"
	"aegisdrive/evidencev29"
)

const liveChainID = 20261209

func liveChainOrSkip(t *testing.T) (rpcURL, signerKey string) {
	t.Helper()
	rpcURL = os.Getenv("AEGIS_BESU_RPC_URL")
	if rpcURL == "" {
		rpcURL = "http://127.0.0.1:8545"
	}
	signerKey = os.Getenv("AEGIS_BESU_ANCHOR_SIGNER_KEY")
	if signerKey == "" {
		t.Skip("AEGIS_BESU_ANCHOR_SIGNER_KEY not set; skipping live on-chain wiring regression")
	}
	return rpcURL, signerKey
}

// hex64 returns a 64-hex-char string (32 bytes) from a fixed seed, satisfying
// the GatewayEvidenceAnchorRegistry.registerBatch length requirements.
func hex64(seed string) string {
	h := fmt.Sprintf("%x", []byte(seed))
	if len(h) > 64 {
		h = h[:64]
	}
	return strings.Repeat("0", 64-len(h)) + h
}

// anchorFreshBatch genuinely records a batch on the real chain and returns the
// batch id, the anchored merkle root and the confirmed tx hash. It requires the
// registerBatch transaction to CONFIRM SUCCESSFULLY (status 0x1) so the anchor
// is genuinely on chain.
func anchorFreshBatch(t *testing.T, rpcURL, signerKey string) (batchID, root, txHash string) {
	t.Helper()
	cc, err := chain.NewClient(rpcURL, liveChainID, signerKey)
	if err != nil {
		t.Fatalf("chain client: %v", err)
	}
	stamp := time.Now().Format("150405.0000000")
	batchID = "wire-" + stamp
	root = hex64("merkle-" + stamp)
	prevRoot := hex64("prev-" + stamp)
	gwHash := hex64("gw-" + stamp)
	polHash := hex64("pol-" + stamp)
	sigHash := hex64("sig-" + stamp)
	start := uint64(time.Now().Unix())
	end := start + 1
	txr, err := cc.RecordBatch(context.Background(), batchID, root, prevRoot, gwHash, polHash,
		1, 1, 1, "LOW", start, end, false, sigHash)
	if err != nil {
		t.Fatalf("RecordBatch (real chain anchor): %v", err)
	}
	if txr == nil || txr.Hash == "" {
		t.Fatalf("RecordBatch returned no tx hash")
	}
	// Wait until the anchor is mined AND successful.
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		rc, err := cc.GetTransactionReceipt(context.Background(), txr.Hash)
		if err == nil && rc != nil && rc.BlockNumber != "" {
			if !strings.EqualFold(strings.TrimPrefix(rc.Status, "0x"), "1") {
				t.Fatalf("registerBatch REVERTED (status=%q) — anchor not stored on chain", rc.Status)
			}
			t.Logf("batch %s anchored at block %s root=%s tx=%s", batchID, rc.BlockNumber, root, txr.Hash)
			return batchID, root, txr.Hash
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatalf("anchor tx %s not confirmed in time", txr.Hash)
	return "", "", ""
}

// TestRealChainWiring_AnchoredSettlesTrusted anchors a fresh batch on the live
// chain, then settles it to SETTLED_TRUSTED via the real adapter.
func TestRealChainWiring_AnchoredSettlesTrusted(t *testing.T) {
	rpcURL, signerKey := liveChainOrSkip(t)
	batchID, root, txHash := anchorFreshBatch(t, rpcURL, signerKey)

	cc, err := chain.NewClient(rpcURL, liveChainID, "")
	if err != nil {
		t.Fatalf("chain client: %v", err)
	}
	reader := NewRealChainReader(cc, 1)

	// The on-chain root for this batch must be readable back through the adapter
	// (real chain cross-read).
	onChain := reader.GetOnChainRoot(context.Background(), batchID)
	if onChain == "" {
		t.Fatalf("on-chain root not readable for freshly anchored batch %s", batchID)
	}

	// Wait until the mined block is buried by the finality depth (deep
	// confirmation), so the receipt is genuinely finalized per the adapter.
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		rc := reader.GetTransactionReceipt(context.Background(), txHash)
		if rc.Found && rc.Finalized {
			break
		}
		time.Sleep(1 * time.Second)
	}
	if rc := reader.GetTransactionReceipt(context.Background(), txHash); !rc.Finalized {
		t.Fatalf("receipt never finalized within deadline")
	}

	role := evidencev29.SettlementRole{
		RoleID:       "settlement-service@v1",
		PlatformID:   "evidence-settlement-plane",
		SigningKeyID: "settlement-signing-key-v1",
	}
	cand := AnchorCandidate{AnchorID: batchID, EvidenceRoot: root, TxHash: txHash, Source: "BESU_GATEWAY"}
	vd, err := ProduceSettledTrusted(context.Background(), reader, role, cand, 1, 0)
	if err != nil {
		t.Fatalf("real-chain-anchored batch should settle trusted: %v", err)
	}
	if !vd.Verified || !vd.ChainRootMatch || !vd.PlatformIndependent {
		t.Fatalf("verdict must be fully verified: %+v", vd)
	}
	t.Logf("SETTLED_TRUSTED via real chain: batch=%s root=%s tx=%s", batchID, root, txHash)
}

// TestRealChainWiring_SamePlatformSelfMade_Denied proves the fail-closed branch
// even against a real chain: claiming the settlement platform as the anchor
// source is denied despite the tx being genuinely on chain.
func TestRealChainWiring_SamePlatformSelfMade_Denied(t *testing.T) {
	rpcURL, signerKey := liveChainOrSkip(t)
	batchID, root, txHash := anchorFreshBatch(t, rpcURL, signerKey)

	cc, err := chain.NewClient(rpcURL, liveChainID, "")
	if err != nil {
		t.Fatalf("chain client: %v", err)
	}
	reader := NewRealChainReader(cc, 1)
	role := evidencev29.SettlementRole{RoleID: "s", PlatformID: "evidence-settlement-plane", SigningKeyID: "k"}
	cand := AnchorCandidate{AnchorID: batchID, EvidenceRoot: root, TxHash: txHash, Source: "evidence-settlement-plane"} // SAME platform
	if _, err := ProduceSettledTrusted(context.Background(), reader, role, cand, 1, 0); err == nil {
		t.Fatalf("same-platform self-made anchor must be denied even on a real chain")
	}
}
