package deposition

// settle_test.go — fail-closed wiring registration tests for the G4 GAP-1
// production boundary. These deliberately exercise the ATTACK / FAIL-CLOSED
// cases the orchestrator must reject, mirroring packages/evidencev29 own
// orchestration tests but at the Apps wiring boundary.

import (
	"context"
	"testing"

	"aegisdrive/evidencev29"
)

// fakeChainReader mirrors packages/evidencev29 fakeChainReader: it acts as the
// real chain read path for tests that do not require a live node.
type fakeChainReader struct {
	receipts map[string]evidencev29.ChainReceipt
	roots    map[string]string
}

var _ evidencev29.ChainReader = (*fakeChainReader)(nil)

func (f *fakeChainReader) GetTransactionReceipt(_ context.Context, txHash string) evidencev29.ChainReceipt {
	if r, ok := f.receipts[txHash]; ok {
		return r
	}
	return evidencev29.ChainReceipt{} // not on chain
}

func (f *fakeChainReader) GetOnChainRoot(_ context.Context, anchorID string) string {
	return f.roots[anchorID]
}

// realChainReader returns a fake reader whose transaction is fully confirmed and
// whose on-chain root equals localRoot (the legitimate real-chain case).
func realChainReader(localRoot string, block uint64, finalized bool) *fakeChainReader {
	return &fakeChainReader{
		receipts: map[string]evidencev29.ChainReceipt{
			"0xtx": {Found: true, Success: true, BlockNumber: block, BlockHash: "0xblk", Finalized: finalized},
		},
		roots: map[string]string{"anchor-1": localRoot},
	}
}

const (
	settlementPlatform = "evidence-settlement-plane"
	anchorSource       = "BESU_GATEWAY" // independent platform
)

func validCand() AnchorCandidate {
	return AnchorCandidate{
		AnchorID:     "anchor-1",
		EvidenceRoot: "0xroot",
		TxHash:       "0xtx",
		Source:       anchorSource,
	}
}

func assertDenied(t *testing.T, err error, scenario string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected a fail-closed denial, got nil error (must not reach SETTLED_TRUSTED)", scenario)
	}
}

// TestProduceSettledTrusted_NilReader_Denied — no real chain reader => a trusted
// settlement must be impossible (fail-closed, G4 hard constraint).
func TestProduceSettledTrusted_NilReader_Denied(t *testing.T) {
	role := evidencev29.SettlementRole{RoleID: "settlement@v1", PlatformID: settlementPlatform, SigningKeyID: "key-1"}
	_, err := ProduceSettledTrusted(context.Background(), nil, role, validCand(), 1, 100)
	assertDenied(t, err, "nil reader")
}

// TestProduceSettledTrusted_SamePlatformSelfMade_Denied — source equals the
// settlement platform => same-platform self-anchoring denied.
func TestProduceSettledTrusted_SamePlatformSelfMade_Denied(t *testing.T) {
	reader := realChainReader("0xroot", 100, true)
	role := evidencev29.SettlementRole{RoleID: "settlement@v1", PlatformID: settlementPlatform, SigningKeyID: "key-1"}
	cand := validCand()
	cand.Source = settlementPlatform // self-made anchor on the SAME platform
	_, err := ProduceSettledTrusted(context.Background(), reader, role, cand, 1, 100)
	assertDenied(t, err, "same-platform self-made anchor")
}

// TestProduceSettledTrusted_EmptySource_Denied — an anchor with no provenance
// cannot be trusted.
func TestProduceSettledTrusted_EmptySource_Denied(t *testing.T) {
	reader := realChainReader("0xroot", 100, true)
	role := evidencev29.SettlementRole{RoleID: "settlement@v1", PlatformID: settlementPlatform, SigningKeyID: "key-1"}
	cand := validCand()
	cand.Source = ""
	_, err := ProduceSettledTrusted(context.Background(), reader, role, cand, 1, 100)
	assertDenied(t, err, "empty anchor source")
}

// TestProduceSettledTrusted_FabricatedTx_Denied — transaction does not exist on
// chain (reader returns no receipt) => fabricated anchor denied.
func TestProduceSettledTrusted_FabricatedTx_Denied(t *testing.T) {
	reader := &fakeChainReader{receipts: map[string]evidencev29.ChainReceipt{}} // no tx at all
	role := evidencev29.SettlementRole{RoleID: "settlement@v1", PlatformID: settlementPlatform, SigningKeyID: "key-1"}
	cand := validCand()
	cand.TxHash = "0xfake"
	_, err := ProduceSettledTrusted(context.Background(), reader, role, cand, 1, 100)
	assertDenied(t, err, "fabricated transaction")
}

// TestProduceSettledTrusted_Unfinalized_Denied — receipt mined but not finalized
// => cannot be SETTLED_TRUSTED.
func TestProduceSettledTrusted_Unfinalized_Denied(t *testing.T) {
	reader := realChainReader("0xroot", 100, false)
	role := evidencev29.SettlementRole{RoleID: "settlement@v1", PlatformID: settlementPlatform, SigningKeyID: "key-1"}
	_, err := ProduceSettledTrusted(context.Background(), reader, role, validCand(), 1, 100)
	assertDenied(t, err, "unfinalized receipt")
}

// TestProduceSettledTrusted_RootMismatch_Denied — on-chain root differs from the
// evidence root => root mismatch denied.
func TestProduceSettledTrusted_RootMismatch_Denied(t *testing.T) {
	reader := realChainReader("0xroot", 100, true)
	reader.roots["anchor-1"] = "0xDIFFERENT"
	role := evidencev29.SettlementRole{RoleID: "settlement@v1", PlatformID: settlementPlatform, SigningKeyID: "key-1"}
	_, err := ProduceSettledTrusted(context.Background(), reader, role, validCand(), 1, 100)
	assertDenied(t, err, "on-chain root mismatch")
}

// TestProduceSettledTrusted_RealChainVerified_Allows — the wiring regression:
// a fully-confirmed anchor whose on-chain root matches the evidence root, with
// an independent settlement platform, IS trusted (real-chain anchored ->
// SETTLED_TRUSTED).
func TestProduceSettledTrusted_RealChainVerified_Allows(t *testing.T) {
	reader := realChainReader("0xroot", 100, true)
	role := evidencev29.SettlementRole{RoleID: "settlement@v1", PlatformID: settlementPlatform, SigningKeyID: "key-1"}
	vd, err := ProduceSettledTrusted(context.Background(), reader, role, validCand(), 1, 100)
	if err != nil {
		t.Fatalf("real-chain-verified trust should succeed: %v", err)
	}
	if !vd.Verified {
		t.Fatalf("verdict should be verified: %+v", vd)
	}
	if !vd.PlatformIndependent {
		t.Fatalf("role platform must be independent: %+v", vd)
	}
	if !vd.ChainRootMatch {
		t.Fatalf("on-chain root must match: %+v", vd)
	}
}

// TestVerifyProvenance_NilReader_Denied — even a read-only provenance check
// refuses without a real chain reader.
func TestVerifyProvenance_NilReader_Denied(t *testing.T) {
	role := evidencev29.SettlementRole{RoleID: "settlement@v1", PlatformID: settlementPlatform, SigningKeyID: "key-1"}
	_, err := VerifyProvenance(context.Background(), nil, role, &evidencev29.AnchorReceipt{
		AnchorID: "a", Source: anchorSource, TransactionHash: "0xtx", LocalRoot: "0xroot", OnChainRoot: "0xroot",
	})
	assertDenied(t, err, "nil reader provenance check")
}
