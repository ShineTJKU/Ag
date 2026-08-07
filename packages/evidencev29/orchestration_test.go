package evidencev29

// orchestration_test.go — G4 GAP-1 regression tests for the cloud-orchestration
// provenance wiring (orchestration.go). Proves that SETTLED_TRUSTED is only
// reachable through the orchestration path when the anchor's provenance is
// cross-verified against a real chain reader plus an independent settlement role.

import (
	"context"
	"strings"
	"testing"
)

// fakeChainReader models the real Besu chain read path. It lets a test act as
// either a genuine independent chain (real on-chain confirmations) or a
// pathological node that reports a fabricated/unconfirmed receipt — so we can
// prove the orchestrator FAILS CLOSED before trusting it.
type fakeChainReader struct {
	receipts map[string]ChainReceipt
	roots    map[string]string
}

var _ ChainReader = (*fakeChainReader)(nil)

func (f *fakeChainReader) GetTransactionReceipt(_ context.Context, txHash string) ChainReceipt {
	if r, ok := f.receipts[txHash]; ok {
		return r
	}
	return ChainReceipt{Found: false}
}

func (f *fakeChainReader) GetOnChainRoot(_ context.Context, anchorID string) string {
	return f.roots[anchorID]
}

func realChainReader(localRoot string, block uint64) *fakeChainReader {
	return &fakeChainReader{
		receipts: map[string]ChainReceipt{
			"0xabc": {Found: true, Success: true, BlockNumber: block, BlockHash: "0xb1", Finalized: true},
		},
		roots: map[string]string{"anchor-1": localRoot},
	}
}

// realAnchored builds a genuinely cross-platform-anchored settlement through the
// evidencev29 state machine with a separate source platform.
func realAnchored(t *testing.T, localRoot string) *Settlement {
	t.Helper()
	s := &Settlement{
		SettlementID:  "s-1",
		Type:          SettlementUpgrade,
		OperationID:   "op-1",
		PolicyVersion: 1,
		AuthDomain:    "evidence-settlement-plane", // settlement role platform
	}
	if err := Propose(s); err != nil {
		t.Fatalf("propose: %v", err)
	}
	if err := s.CollectEvidence(localRoot, "set-1"); err != nil {
		t.Fatalf("collect: %v", err)
	}
	_ = s.CompleteEvidence()
	if err := s.AnchorPending(); err != nil {
		t.Fatalf("anchor pending: %v", err)
	}
	a := BuildLocalAnchorReceipt(
		"anchor-1",              // anchor id
		localRoot,               // evidence root
		localRoot,               // local root
		"0xabc",                 // tx hash observed on chain
		"aegisdrive-besu-chain", // independent anchor source platform (NOT the settlement plane)
		true,                    // receipt success
		true,                    // finalized
		100,                     // block number
		localRoot,               // on-chain root
	)
	if err := s.ApplyAnchor(a); err != nil {
		t.Fatalf("apply anchor: %v", err)
	}
	return s
}

func TestSettleTrusted_RealChainVerified_AllowsTrusted(t *testing.T) {
	localRoot := "0x" + strings.Repeat("a", 64)
	s := realAnchored(t, localRoot)
	reader := realChainReader(localRoot, 100)
	role := SettlementRole{RoleID: "settle@v1", PlatformID: "evidence-settlement-plane", SigningKeyID: "pk-settle-1"}

	vd, err := SettleTrusted(context.Background(), reader, role, s, 1700)
	if err != nil {
		t.Fatalf("SettleTrusted should pass for real-chain-verified cross-platform anchor, got: %v", err)
	}
	if !vd.Verified || !vd.PlatformIndependent || !vd.ChainRootMatch {
		t.Fatalf("verdict should be fully verified, got %+v", vd)
	}
	if s.State != StateSettledTrusted {
		t.Fatalf("expected SETTLED_TRUSTED, got %s", s.State)
	}
}

func TestSettleTrusted_SamePlatformSelfAnchoring_Denied(t *testing.T) {
	// The auditor GAP-1 scenario: an orchestrator that is ALSO the anchor platform
	// tries to settle its own evidence as trusted. The settlement role platform
	// equals the anchor source -> must be DENIED.
	localRoot := "0x" + strings.Repeat("b", 64)
	s := realAnchored(t, localRoot) // anchor Source = aegisdrive-besu-chain
	reader := realChainReader(localRoot, 100)
	// Role reused on the SAME platform as the anchor source:
	role := SettlementRole{RoleID: "besu-node-9", PlatformID: "aegisdrive-besu-chain", SigningKeyID: "pk-node-9"}

	_, err := SettleTrusted(context.Background(), reader, role, s, 1700)
	if err == nil {
		t.Fatal("settlement must be DENIED when the settlement role shares the anchor platform (G4 GAP-1)")
	}
	if s.State == StateSettledTrusted {
		t.Fatal("same-platform self-settlement must NOT reach SETTLED_TRUSTED")
	}
	if !strings.Contains(err.Error(), "not independent") {
		t.Fatalf("error should cite platform independence, got: %v", err)
	}
}

func TestSettleTrusted_FabricatedTx_NotOnChain_Denied(t *testing.T) {
	// Cross-platform role + broad Source, but the tx hash never existed on chain.
	localRoot := "0x" + strings.Repeat("c", 64)
	s := realAnchored(t, localRoot)
	reader := &fakeChainReader{roots: map[string]string{"anchor-1": localRoot}} // no receipts at all
	role := SettlementRole{RoleID: "settle@v1", PlatformID: "evidence-settlement-plane", SigningKeyID: "pk-settle-1"}

	_, err := SettleTrusted(context.Background(), reader, role, s, 1700)
	if err == nil {
		t.Fatal("must be DENIED when the anchor tx was never observed on chain")
	}
	if s.State == StateSettledTrusted {
		t.Fatal("fabricated anchor must NOT reach SETTLED_TRUSTED")
	}
	if !strings.Contains(err.Error(), "not found on chain") {
		t.Fatalf("error should cite fabricated/unfound tx, got: %v", err)
	}
}

func TestSettleTrusted_UnfinalizedReceipt_Denied(t *testing.T) {
	localRoot := "0x" + strings.Repeat("d", 64)
	s := realAnchored(t, localRoot)
	reader := &fakeChainReader{
		receipts: map[string]ChainReceipt{
			"0xabc": {Found: true, Success: true, BlockNumber: 100, BlockHash: "0xb1", Finalized: false},
		},
		roots: map[string]string{"anchor-1": localRoot},
	}
	role := SettlementRole{RoleID: "settle@v1", PlatformID: "evidence-settlement-plane", SigningKeyID: "pk-settle-1"}
	_, err := SettleTrusted(context.Background(), reader, role, s, 1700)
	if err == nil {
		t.Fatal("must be DENIED while the on-chain receipt is not finalized")
	}
	if s.State == StateSettledTrusted {
		t.Fatal("unfinalized receipt must NOT reach SETTLED_TRUSTED")
	}
}

func TestSettleTrusted_OnChainRootMismatch_Denied(t *testing.T) {
	localRoot := "0x" + strings.Repeat("e", 64)
	s := realAnchored(t, localRoot)
	reader := &fakeChainReader{
		receipts: map[string]ChainReceipt{
			"0xabc": {Found: true, Success: true, BlockNumber: 100, BlockHash: "0xb1", Finalized: true},
		},
		roots: map[string]string{"anchor-1": "0x" + strings.Repeat("f", 64)}, // chain recorded a DIFFERENT root
	}
	role := SettlementRole{RoleID: "settle@v1", PlatformID: "evidence-settlement-plane", SigningKeyID: "pk-settle-1"}
	_, err := SettleTrusted(context.Background(), reader, role, s, 1700)
	if err == nil {
		t.Fatal("must be DENIED when the on-chain root differs from the local root")
	}
	if s.State == StateSettledTrusted {
		t.Fatal("root-mismatched anchor must NOT reach SETTLED_TRUSTED")
	}
}

func TestSettleTrusted_NoChainReader_Denied(t *testing.T) {
	localRoot := "0x" + strings.Repeat("10", 32)
	s := realAnchored(t, localRoot)
	role := SettlementRole{RoleID: "settle@v1", PlatformID: "evidence-settlement-plane", SigningKeyID: "pk-settle-1"}
	_, err := SettleTrusted(context.Background(), nil, role, s, 1700)
	if err == nil {
		t.Fatal("must be DENIED without a real chain reader (cannot prove cross-platform provenance)")
	}
	if s.State == StateSettledTrusted {
		t.Fatal("missing chain reader must NOT reach SETTLED_TRUSTED")
	}
}

func TestVerifyAnchorProvenance_EmptySource_Denied(t *testing.T) {
	localRoot := "0x" + strings.Repeat("aa", 32)
	a := BuildLocalAnchorReceipt("anchor-1", localRoot, localRoot, "0xabc", "", true, true, 100, localRoot)
	role := SettlementRole{RoleID: "settle@v1", PlatformID: "evidence-settlement-plane", SigningKeyID: "pk-settle-1"}
	_, err := VerifyAnchorProvenance(context.Background(), realChainReader(localRoot, 100), role, a)
	if err == nil || !strings.Contains(err.Error(), "source") {
		t.Fatalf("empty source must be rejected, got: %v", err)
	}
}
