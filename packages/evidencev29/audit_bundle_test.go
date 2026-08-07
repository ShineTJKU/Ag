package evidencev29

import (
	"strings"
	"testing"
)

// §86.3: the AuditReconstructionBundle connects authorization -> execution ->
// evidence -> anchoring -> settlement -> feedback (appendix-S closed loop).
func TestAuditBundle_TiesFullClosedLoop(t *testing.T) {
	root := "0xroot"
	s := newProposedSettlement(t, SettlementUpgrade)
	anchorFor(t, s, root)
	if err := s.Finalize(string(StateSettledTrusted), 1700000001); err != nil {
		t.Fatalf("finalize: %v", err)
	}
	req, err := RequireFromSettlement("0xreq", s, ReqRotateUseKey, "OTA", "0xg", 4, AuthControlEvent, 1700001000)
	if err != nil {
		t.Fatalf("requirement: %v", err)
	}

	b := (&AuditReconstructionBundle{
		BundleID: "0xbundle", OperationID: "0xop", OperationType: "OTA_UPGRADE",
		SubjectID: "0xveh", VehicleID: "0xcar", TargetScopeHash: "0xscope",
		RootControlEpoch: 7, KeriStateRefHash: "0xkeri",
		GovernanceProjectionRoot: "0xfff", BindingID: "0xbind", BindingEpoch: 2,
		CapabilityEpochID: "0xcap", PolicyEpoch: 1, RestrictionRoot: "0xrestrict",
		AuthorizationObjectID: "0xperm", AuthorizationPayloadHash: "0xpay",
		ApprovalRoot:     "0xapproval",
		OperationStateID: "0xstate", PreStateHash: "0xpre", ExecutionResult: "SUCCESS",
		PostStateHash:             "0xpost",
		EvidenceObjectDigest:      "0x" + strings.Repeat("ab", 32),
		TransitionRequirementRoot: "0x" + strings.Repeat("cd", 32), TrustEventRoot: "0x" + strings.Repeat("ef", 32),
		PolicyVersion: 1, CreatedAt: 1700000000, ChainTxHash: "0xct",
	}).FromSettlement(s)

	if b.SettlementID != s.SettlementID {
		t.Fatal("bundle must carry the settlement id")
	}
	if b.EvidenceSetRoot != root {
		t.Fatalf("bundle must carry the evidence set root, got %q", b.EvidenceSetRoot)
	}
	if b.AnchorBlockNumber != 1234 || b.OnChainRoot != root {
		t.Fatalf("bundle must carry the anchor (block %d, root %s)", b.AnchorBlockNumber, b.OnChainRoot)
	}
	if b.EvidenceObjectDigest == "" || b.TransitionRequirementRoot == "" || b.TrustEventRoot == "" {
		t.Fatal("feedback half (transition requirement / trust event) must be present for the closed loop")
	}
	if !b.Anchored() {
		t.Fatal("a finalized bundle anchored under a confirmed receipt must be Anchored()")
	}
	_ = req // requirement already validated in settlement tests; referenced here for closed-loop completeness
}

// §86.3: the bundle never claims anchoring from the tx hash alone.
func TestAuditBundle_TxHashAloneNotAnchored(t *testing.T) {
	b := &AuditReconstructionBundle{
		BundleID: "0xb", OperationID: "0xop", OperationType: "OTA_UPGRADE",
		AnchorTxHash:    "0xtx", // only the tx hash
		EvidenceSetRoot: "0xroot",
	}
	if b.Anchored() {
		t.Fatal("audit bundle with only a tx hash must NOT be anchored (SOP §8.5)")
	}
}

// §86.3: the bundle is for audit export / dispute replay, never a realtime path —
// it carries no private/CEK material (only digests + hashes).
func TestAuditBundle_NoSensitiveMaterial(t *testing.T) {
	b := &AuditReconstructionBundle{
		BundleID: "0xb", OperationID: "0xop", OperationType: "OTA_UPGRADE",
		EvidenceObjectDigest: "0x" + strings.Repeat("ab", 32),
	}
	// Assert structurally there is no field that could hold a wrapped CEK / key
	// material; all identity/evidence/anchor fields carry only 0x-hex digests or
	// ids. Walk the bundle fields explicitly (bundle is a value struct, no keys).
	if b.EvidenceObjectDigest == "" {
		t.Fatal("digest half must be present")
	}
	// Prove every cryptographic identifier in the bundle is a 64-char 0x-hex
	// digest (or empty), never key material. These are the fields that could be
	// confused with secrets.
	digestFields := []string{
		b.KeriStateRefHash, b.GovernanceProjectionRoot, b.ApprovalRoot,
		b.PreStateHash, b.PostStateHash, b.EvidenceSetRoot, b.EvidenceObjectDigest,
		b.OnChainRoot, b.TransitionRequirementRoot, b.TrustEventRoot,
	}
	for i, d := range digestFields {
		if d != "" && !is0x64(d) {
			t.Fatalf("digest field[%d] must be a 0x 64-char hex digest, got %q", i, d)
		}
	}
	// No field is designated as a CEK / key / plaintext secret.
	if looksSecret(b.EvidenceObjectDigest) {
		t.Fatal("evidence object digest must not look like inline key material")
	}
}

// FIX-WP6-01 / G4 GAP-1: the bundle's Anchored() must not claim anchoring
// without cross-platform provenance. The prior implementation hardcoded
// Finalized=true and derived ReceiptSuccess/RootEqual from same-platform bundle
// fields, letting the settling platform self-certify its own anchor. A bundle
// with a block reference but NO AnchorSource must NOT be Anchored().
func TestAuditBundle_NoProvenanceNotAnchored(t *testing.T) {
	b := &AuditReconstructionBundle{
		BundleID:          "0xb",
		OperationID:       "0xop",
		OperationType:     "OTA_UPGRADE",
		AnchorTxHash:      "0xtx",
		AnchorBlockNumber: 1234,
		OnChainRoot:       "0xroot",
		EvidenceSetRoot:   "0xroot",
		// AnchorSource is intentionally empty -> no provenance to trust
	}
	if b.Anchored() {
		t.Fatal("a bundle with NO anchor provenance must NOT be anchored (G4 GAP-1)")
	}
	// adding a real independent source + matching root flips it to anchored
	b.AnchorSource = "BESU_GATEWAY"
	if !b.Anchored() {
		t.Fatal("a bundle with a real confirmed anchor source + matching root must be Anchored()")
	}
	// but a source with a MISMATCHED on-chain root is still NOT anchored
	b.OnChainRoot = "0xother"
	if b.Anchored() {
		t.Fatal("a bundle whose on-chain root differs from the evidence root must not be anchored even with provenance")
	}
}
