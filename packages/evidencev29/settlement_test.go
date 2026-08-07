package evidencev29

import (
	"testing"
)

// newProposedSettlement builds a settlement ready for the evidence flow.
func newProposedSettlement(t *testing.T, typ SettlementType) *Settlement {
	s := &Settlement{
		SettlementID: "0xsettle", Type: typ, OperationID: "0xop",
		PolicyVersion: 1, SubmitterID: "0xsettlement-service", AuthDomain: "SETTLEMENT",
		CreatedAt: 1700000000,
	}
	if err := Propose(s); err != nil {
		t.Fatalf("propose: %v", err)
	}
	return s
}

// anchorFor drives a settlement through the full happy path to ANCHORED.
func anchorFor(t *testing.T, s *Settlement, root string) {
	if err := s.CollectEvidence(root, "0xset"); err != nil {
		t.Fatalf("collect evidence: %v", err)
	}
	if err := s.CompleteEvidence(); err != nil {
		t.Fatalf("complete evidence: %v", err)
	}
	if err := s.AnchorPending(); err != nil {
		t.Fatalf("anchor pending: %v", err)
	}
	a := BuildLocalAnchorReceipt("0xanchor", root, root, "0xtx", "BESU_GATEWAY", true, true, 1234, root)
	if err := s.ApplyAnchor(a); err != nil {
		t.Fatalf("apply anchor: %v", err)
	}
	if s.State != StateAnchored {
		t.Fatalf("expected ANCHORED state, got %s", s.State)
	}
}

// §46.4 #1 / §63.5 #112: unanchored evidence can never be SETTLED_TRUSTED.
func TestSettlement_UnanchoredCannotBeTrusted(t *testing.T) {
	for _, typ := range []SettlementType{SettlementDigitalKey, SettlementUpgrade, SettlementV2XEvent} {
		s := newProposedSettlement(t, typ)
		// evidence collected but NO anchor applied at all
		if err := s.CollectEvidence("0xroot", "0xset"); err != nil {
			t.Fatalf("%s collect: %v", typ, err)
		}
		if err := s.Finalize(string(StateSettledTrusted), 1700000001); err == nil {
			t.Fatalf("%s: a settlement without a fully-confirmed anchor must NOT finalize as trusted (§46.4 #1)", typ)
		}
	}
}

// §46.4 #1 / §63.5 #112: an anchor that is NOT fully finalized (tx present but
// not confirmed) must fail Finalize even if the caller asks for trusted.
func TestSettlement_PartialAnchorCannotBeTrusted(t *testing.T) {
	s := newProposedSettlement(t, SettlementUpgrade)
	if err := s.CollectEvidence("0xroot", "0xset"); err != nil {
		t.Fatal(err)
	}
	if err := s.CompleteEvidence(); err != nil {
		t.Fatal(err)
	}
	if err := s.AnchorPending(); err != nil {
		t.Fatal(err)
	}
	// tx hash present but transaction NOT finalized -> not ANCHORED.
	partial := BuildLocalAnchorReceipt("0xa", "0xroot", "0xroot", "0xtx", "BESU_GATEWAY", true, false, 1234, "0xroot")
	if err := s.ApplyAnchor(partial); err == nil {
		t.Fatal("a non-anchored receipt must be rejected by ApplyAnchor")
	}
	if err := s.Finalize(string(StateSettledTrusted), 1700000001); err == nil {
		t.Fatal("partial (unanchored) evidence must never settle as trusted (§46.4 #1 / §63.5 #112)")
	}
}

// §46.4 #2 / §63.5 #113: Finalize is the UNIQUE way to a settled terminal state;
// an administrator cannot directly write a final terminal result onto a record.
func TestSettlement_AdminCannotWriteFinalState(t *testing.T) {
	s := newProposedSettlement(t, SettlementDigitalKey)
	s.Result = string(StateSettledTrusted) // admin tries to force the result
	s.State = StateSettledTrusted          // ... and the state
	// There is NO public mutator that accepts a plain final-state write; the only
	// sanctioned path is Propose -> ... -> Finalize. Prove Finalize re-derives and
	// blocks an unanchored forced state.
	if err := s.Finalize(string(StateSettledTrusted), 1700000001); err == nil {
		t.Fatal("Finalize must refuse an unanchored settlement even if state was force-set (§46.4 #2)")
	}
}

// §90.3: the state machine must reject illegal transitions (fail-closed).
func TestSettlement_StateMachineRejectsIllegalTransition(t *testing.T) {
	s := &Settlement{SettlementID: "0xs", Type: SettlementUpgrade, OperationID: "0xop", PolicyVersion: 1}
	if err := Propose(s); err != nil {
		t.Fatalf("propose: %v", err)
	}
	// Jumping straight to anchor-pending without collecting evidence is illegal.
	if err := s.AnchorPending(); err == nil {
		t.Fatal("must reject AnchorPending without collected evidence")
	}
}

// §46.4 #3: a unique-index conflict on the evidence root must enter CONFLICTED.
func TestSettlement_UniqueIndexConflictGoesConflicted(t *testing.T) {
	s := newProposedSettlement(t, SettlementV2XEvent)
	s.Conflict("duplicate evidence root uq_anchor_root")
	if s.State != StateEvidenceConflicted {
		t.Fatalf("conflict path must set EVIDENCE_CONFLICTED, got %s", s.State)
	}
	if s.ConflictRef == "" {
		t.Fatal("conflict reference must be recorded")
	}
}

// §46.4 #4: a settlement must reference a policy version.
func TestSettlement_PolicyVersionMandatory(t *testing.T) {
	s := &Settlement{SettlementID: "0xs", Type: SettlementDigitalKey, OperationID: "0xop"} // PolicyVersion=0
	if err := Propose(s); err == nil {
		t.Fatal("policy_version==0 must be rejected (invariant §46.4 #4)")
	}
}

// §46.4 #5 / §90.4 and §63.5 #113/#114: a trusted settlement generates a bounded
// transition requirement (feedback), NEVER a direct Trust-score rewrite. The
// requirement references the settlement's evidence root, satisfying the
// "Trust 变化必须引用 Settlement 或 Dispute" invariant. Only after Settlement
// finalize is the business terminal state updated (#113).
func TestSettlement_FinalizeThenGenerateRequirement_NotDirectScoreChange(t *testing.T) {
	root := "0xroot"
	for _, typ := range []SettlementType{SettlementDigitalKey, SettlementUpgrade, SettlementV2XEvent} {
		s := newProposedSettlement(t, typ)
		anchorFor(t, s, root)

		// Settlement finalize is the ONLY update to the business terminal state
		// (#113); the Trust/profile change is expressed as a transition requirement,
		// never a direct score write (#114).
		if err := s.Finalize(string(StateSettledTrusted), 1700000001); err != nil {
			t.Fatalf("%s finalize trusted: %v", typ, err)
		}
		if s.State != StateSettledTrusted {
			t.Fatalf("%s must reach SETTLED_TRUSTED, got %s", typ, s.State)
		}
		if s.Result != string(StateSettledTrusted) {
			t.Fatalf("%s result must be SETTLED_TRUSTED", typ)
		}

		// Feedback -> a transition requirement referencing the settlement + evidence root.
		req, err := RequireFromSettlement("0xreq", s, ReqReduceScope, "DIGITAL_KEY", "0xsubject", 3, AuthGovernanceApproval, 1700001000)
		if err != nil {
			t.Fatalf("%s: build transition requirement: %v", typ, err)
		}
		if req.SourceSettlementID != s.SettlementID || req.EvidenceRoot != s.EvidenceRoot {
			t.Fatalf("%s: requirement must reference the settlement evidence root", typ)
		}
		if req.Status != ReqStatusProposed || !req.HoldsOn(1700000002) {
			t.Fatalf("%s: requirement status/deadline anomaly", typ)
		}
	}
}

// §90.4: a requirement with NO settlement or dispute source is rejected.
func TestSettlement_RequirementWithoutSourceRejected(t *testing.T) {
	if _, err := RequireFromSettlement("0xreq", nil, ReqFreezeDomain, "OTA", "0xg", 4, AuthBothSeparate, 0); err == nil {
		t.Fatal("requirement without a source settlement must be rejected (§46.4 #5)")
	}
}

// Evidence / Settlement 角色分离: the settlement cannot substitute a different
// evidence root than the one it was anchored under.
func TestSettlement_EvidenceSettlementRoleSeparation(t *testing.T) {
	s := newProposedSettlement(t, SettlementUpgrade)
	anchorFor(t, s, "0xroot")
	// adversary tries to point the settlement at a different root after anchoring
	s.EvidenceRoot = "0xforged"
	a := BuildLocalAnchorReceipt("0xa2", "0xroot", "0xroot", "0xtx2", "BESU_GATEWAY", true, true, 1234, "0xroot")
	if err := s.ApplyAnchor(a); err == nil {
		t.Fatal("anchor with evidence_root differing from the current settlement root must be rejected (role separation)")
	}
}

// === FIX-WP6-01 / G4 GAP-1: Settlement 出处/独立平台强制 ================
//
// The library previously did shape-only validation: BuildLocalAnchorReceipt +
// ApplyAnchor let a same-platform caller fabricate a fully "valid" receipt
// (passing receiptSuccess/finalized/onChainRoot) and reach
// Finalize(SETTLED_TRUSTED). The settlement AuthDomain was declared but never
// read. These tests lock the cross-platform independence invariant: an anchor
// whose source equals the settlement auth domain (same-platform self-proof)
// must be DENIED, and SETTLED_TRUSTED must be unreachable without an
// independent anchor source.

// Same-platform self-proof: anchor sourced by the SAME platform as the
// settlement must be rejected by ApplyAnchor and cannot reach SETTLED_TRUSTED.
func TestSettlement_SamePlatformSelfProofRejected(t *testing.T) {
	s := newProposedSettlement(t, SettlementUpgrade) // AuthDomain = "SETTLEMENT"
	// adversary is the settling platform itself: it self-authors the anchor
	if err := s.CollectEvidence("0xroot", "0xset"); err != nil {
		t.Fatal(err)
	}
	if err := s.CompleteEvidence(); err != nil {
		t.Fatal(err)
	}
	if err := s.AnchorPending(); err != nil {
		t.Fatal(err)
	}
	self := BuildLocalAnchorReceipt("0xself", "0xroot", "0xroot", "0xtx", "SETTLEMENT", true, true, 1234, "0xroot")
	if err := s.ApplyAnchor(self); err == nil {
		t.Fatal("same-platform self-authored anchor MUST be DENIED by ApplyAnchor (G4 GAP-1: 同平台自证=FAIL)")
	}
	if s.State == StateAnchored {
		t.Fatal("a self-anchored settlement must NOT reach ANCHORED")
	}
	if err := s.Finalize(string(StateSettledTrusted), 1700000001); err == nil {
		t.Fatal("same-platform self-proof must never finalize as SETTLED_TRUSTED (G4 GAP-1)")
	}
}

// No-source anchor (missing provenance) is rejected even if every shape field
// is set.
func TestSettlement_MissingProvenanceRejected(t *testing.T) {
	s := newProposedSettlement(t, SettlementDigitalKey)
	if err := s.CollectEvidence("0xroot", "0xset"); err != nil {
		t.Fatal(err)
	}
	if err := s.CompleteEvidence(); err != nil {
		t.Fatal(err)
	}
	if err := s.AnchorPending(); err != nil {
		t.Fatal(err)
	}
	noSrc := BuildLocalAnchorReceipt("0xnosrc", "0xroot", "0xroot", "0xtx", "", true, true, 1234, "0xroot")
	if err := s.ApplyAnchor(noSrc); err == nil {
		t.Fatal("an anchor with NO source (provenance) must be rejected (fail-closed, G4 GAP-1)")
	}
}

// Fail-closed: if the settlement does not declare its auth domain, cross-
// platform independence cannot be proven, so anchoring is refused.
func TestSettlement_AuthDomainUnsetRejected(t *testing.T) {
	s := newProposedSettlement(t, SettlementUpgrade)
	s.AuthDomain = "" // cannot prove independence
	if err := s.CollectEvidence("0xroot", "0xset"); err != nil {
		t.Fatal(err)
	}
	if err := s.CompleteEvidence(); err != nil {
		t.Fatal(err)
	}
	if err := s.AnchorPending(); err != nil {
		t.Fatal(err)
	}
	a := BuildLocalAnchorReceipt("0xa", "0xroot", "0xroot", "0xtx", "BESU_GATEWAY", true, true, 1234, "0xroot")
	if err := s.ApplyAnchor(a); err == nil {
		t.Fatal("a settlement with empty auth_domain must be refused (cannot prove cross-platform independence, fail-closed)")
	}
}

// Defense-in-depth: even if state is force-set to ANCHORED with a bad-
// provenance anchor, Finalize(SETTLED_TRUSTED) must still refuse.
func TestSettlement_FinalizeBlocksBadProvenance(t *testing.T) {
	s := newProposedSettlement(t, SettlementV2XEvent)
	s.AuthDomain = "SETTLEMENT"
	s.Anchor = &AnchorReceipt{
		AnchorID: "0xbad", EvidenceRoot: "0xroot", LocalRoot: "0xroot",
		TransactionHash: "0xtx", ReceiptSuccess: true, BlockNumber: 1234,
		Finalized: true, Source: "SETTLEMENT", // same domain -> bad provenance
		OnChainRoot: "0xroot", RootEqual: true,
	}
	s.State = StateAnchored // force state (simulating admin bypass)
	if err := s.Finalize(string(StateSettledTrusted), 1700000001); err == nil {
		t.Fatal("Finalize must refuse SETTLED_TRUSTED when anchor provenance is not cross-platform (G4 GAP-1)")
	}
	// a genuinely independent source does allow the trusted result
	s.Anchor = &AnchorReceipt{
		AnchorID: "0xok", EvidenceRoot: "0xroot", LocalRoot: "0xroot",
		TransactionHash: "0xtx2", ReceiptSuccess: true, BlockNumber: 1234,
		Finalized: true, Source: "BESU_GATEWAY",
		OnChainRoot: "0xroot", RootEqual: true,
	}
	if err := s.Finalize(string(StateSettledTrusted), 1700000001); err != nil {
		t.Fatalf("a settlement anchored from an INDEPENDENT source must finalize trusted: %v", err)
	}
	if s.State != StateSettledTrusted {
		t.Fatalf("expected SETTLED_TRUSTED with an independent anchor source, got %s", s.State)
	}
}
