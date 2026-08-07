package evidencev29

import (
	"testing"
)

// §63.5 #110: a transaction hash ALONE is never proof of anchoring (SOP §8.5).
// Even a present tx_hash with every other confirmation field absent/missing must
// NOT be ANCHORED and must surface a non-anchored status.
func TestAnchorReceipt_TxHashAloneNotAnchored(t *testing.T) {
	r := &AnchorReceipt{
		AnchorID: "a1", EvidenceRoot: "0xroot", LocalRoot: "0xroot",
		TransactionHash: "0xtxhash", // only this is set
	}
	if r.Anchored() {
		t.Fatal("tx_hash alone must NOT make a receipt ANCHORED (SOP §8.5 / §63.5 #110)")
	}
	st := r.StatusOf()
	if st == AnchorAnchored || st == AnchorPending {
		t.Fatalf("tx_hash-only receipt must be PENDING_RECEIPT or FAILED, got %s", st)
	}
	if _, why := r.Check(); len(why) == 0 {
		t.Fatal("Check must explain why not anchored")
	}
}

// §63.5 #111: anchoring verifies the RECEIPT, the BLOCK, FINALITY and the ROOT.
// Every combination below must flip the ANCHORED predicate — full confirmation
// is required, not any single field.
func TestAnchorReceipt_FullCondition(t *testing.T) {
	base := func(tweak func(*AnchorReceipt)) *AnchorReceipt {
		r := &AnchorReceipt{
			AnchorID: "a1", EvidenceRoot: "0xroot", LocalRoot: "0xroot",
			TransactionHash: "0xtx", ReceiptSuccess: true, BlockNumber: 1234,
			BlockHash: "0xblock", Finalized: true, OnChainRoot: "0xroot",
		}
		r.RootEqual = r.OnChainRoot == r.LocalRoot // yes for base
		tweak(r)
		return r
	}
	full := base(func(*AnchorReceipt) {})
	if !full.Anchored() {
		t.Fatal("full §45 confirmation must be ANCHORED")
	}
	cases := []struct {
		name string
		tw   func(*AnchorReceipt)
	}{
		{"receipt not successful", func(r *AnchorReceipt) { r.ReceiptSuccess = false }},
		{"block_number == 0", func(r *AnchorReceipt) { r.BlockNumber = 0 }},
		{"transaction not finalized", func(r *AnchorReceipt) { r.Finalized = false }},
		{"on_chain_root mismatch", func(r *AnchorReceipt) { r.OnChainRoot = "0xother"; r.RootEqual = false }},
		{"root_equal flag false", func(r *AnchorReceipt) { r.RootEqual = false }},
	}
	for _, c := range cases {
		r := base(c.tw)
		if r.Anchored() {
			t.Fatalf("case %q must NOT be ANCHORED", c.name)
		}
		if r.StatusOf() == AnchorAnchored {
			t.Fatalf("case %q must not report ANCHORED status", c.name)
		}
	}
}

// §45 status mapping: a missing tx hash -> PENDING_RECEIPT; a failed tx or
// block_number 0 -> ANCHOR_FAILED; root mismatch -> EVIDENCE_ROOT_MISMATCH.
func TestAnchorReceipt_StatusMapping(t *testing.T) {
	if r := (&AnchorReceipt{EvidenceRoot: "0xr", LocalRoot: "0xr"}); r.StatusOf() != AnchorPendingReceipt {
		t.Fatalf("no tx hash -> PENDING_RECEIPT, got %s", r.StatusOf())
	}
	if r := (&AnchorReceipt{TransactionHash: "0xtx", ReceiptSuccess: false, EvidenceRoot: "0xr", LocalRoot: "0xr"}); r.StatusOf() != AnchorFailed {
		t.Fatalf("failed receipt -> ANCHOR_FAILED, got %s", r.StatusOf())
	}
	if r := (&AnchorReceipt{TransactionHash: "0xtx", ReceiptSuccess: true, BlockNumber: 0, EvidenceRoot: "0xr", LocalRoot: "0xr"}); r.StatusOf() != AnchorFailed {
		t.Fatalf("block_number 0 -> ANCHOR_FAILED, got %s", r.StatusOf())
	}
	if r := (&AnchorReceipt{TransactionHash: "0xtx", ReceiptSuccess: true, BlockNumber: 5, Finalized: true, EvidenceRoot: "0xr", LocalRoot: "0xr", OnChainRoot: "0xother", RootEqual: false}); r.StatusOf() != AnchorRootMismatch {
		t.Fatalf("root mismatch -> EVIDENCE_ROOT_MISMATCH, got %s", r.StatusOf())
	}
}

// §90.2 helper: BuildLocalAnchorReceipt must derive the correct status.
func TestAnchorReceipt_BuildHelper(t *testing.T) {
	ok := BuildLocalAnchorReceipt("a1", "0xroot", "0xroot", "0xtx", "BESU_GATEWAY", true, true, 100, "0xroot")
	if !ok.Anchored() || ok.Status != AnchorAnchored {
		t.Fatalf("fully-confirmed local anchor must be ANCHORED, got %s", ok.Status)
	}
	if ok.Source != "BESU_GATEWAY" {
		t.Fatalf("BuildLocalAnchorReceipt must carry the anchor source (provenance), got %q", ok.Source)
	}
	noFinal := BuildLocalAnchorReceipt("a2", "0xroot", "0xroot", "0xtx", "BESU_GATEWAY", true, false, 100, "0xroot")
	if noFinal.Anchored() || noFinal.Status == AnchorAnchored {
		t.Fatalf("non-finalized local anchor must NOT be anchored, got %s", noFinal.Status)
	}
	txOnly := BuildLocalAnchorReceipt("a3", "0xroot", "0xroot", "0xtx", "BESU_GATEWAY", false, false, 0, "")
	if txOnly.Anchored() {
		t.Fatal("tx-hash-only local anchor must never be anchored")
	}
}

// §46.4 #1 / §63.5 #112 link: an unanchored receipt can never allow a trusted
// settlement. Proven in settlement_test.go via Finalize(); this test documents
// the anchor-side guard.
func TestAnchorReceipt_NoneverTrustedWithoutFullConfirm(t *testing.T) {
	partial := BuildLocalAnchorReceipt("a", "0xroot", "0xroot", "0xtx", "BESU_GATEWAY", true, false, 100, "0xroot") // not finalized
	if partial.Anchored() {
		t.Fatal("partial anchor must never be trusted")
	}
}
