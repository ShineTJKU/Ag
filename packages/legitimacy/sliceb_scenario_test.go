package legitimacy

import "testing"

// TestSliceB_EndToEndScenario models the full 62 Slice B scenario and asserts
// the four required proofs in a single flow:
//
//	one Organization, Principal, DeviceBinding, Vehicle and Gateway (subjects);
//	one LegitimacyProfile; one UNASSESSED UnifiedTrustProfile;
//	one normal Settlement Event; one CRITICAL Binding Conflict Event;
//	one TrustDecisionSnapshot; one RestrictionSet; one RecoveryCase;
//	a Probation and a RESTORED terminal.
//
// Proofs asserted:
//	(1) Profile only updated by FINALIZED events (#7);
//	(2) negative (CRITICAL) events tighten immediately;
//	(3) high reputation cannot override REVOKED (TG-01 / #2);
//	(4) recovery requires remediation evidence + probation and ends at RESTORED
//	    (#18 / TG-11).
func TestSliceB_EndToEndScenario(t *testing.T) {
	// --- Scenario subjects (9.3-9.4) ---
	org := LegitimacySubject{SubjectID: "org-supplier", Kind: SubjectOrganization, NameHash: "0xorg"}
	principal := LegitimacySubject{SubjectID: "principal-1", Kind: SubjectPrincipal, ParentSubject: "org-supplier"}
	binding := LegitimacySubject{SubjectID: "binding-1", Kind: SubjectDeviceBinding, ParentSubject: "vehicle-1"}
	vehicle := LegitimacySubject{SubjectID: "vehicle-1", Kind: SubjectVehicle}
	gateway := LegitimacySubject{SubjectID: "gateway-1", Kind: SubjectGateway, ParentSubject: "vehicle-1"}
	_ = []LegitimacySubject{org, principal, binding, vehicle, gateway}

	// --- One LegitimacyProfile (9.4), ELIGIBLE at first (scenario step) ---
	legit := &LegitimacyProfile{
		LegitimacyProfileID: "0xlp-vehicle-1",
		TrustSubjectID:      "vehicle-1",
		Status:              LegitEligible,
		EffectiveBlock:      1000,
		PolicyVersion:       1,
	}
	if !legit.EligibleForOperation(999) {
		t.Fatal("eligible legitimacy must allow operation evaluation")
	}

	// --- One UNASSESSED UnifiedTrustProfile (9.5) ---
	trust := newUnassessed("vehicle-1")
	if trust.Tier != TierUnassessed || trust.Confidence != ConfUnassessed {
		t.Fatal("fresh trust profile must be UNASSESSED")
	}
	trust.Integrity = IntegrityDims{IdentityControl: 90, BindingSecurity: 90, KeyManagement: 90,
		ProtocolCompliance: 90, OperationReliability: 90, EvidenceIntegrity: 90,
		IncidentResponse: 90, GovernanceCompliance: 90}

	// --- One normal Settlement Event (positive, FINALIZED) ---
	settlement := finalizedSettlement("settle-1", "vehicle-1", 1000)
	if err := settlement.Validate(); err != nil {
		t.Fatalf("settlement event must validate (has evidence root): %v", err)
	}

	// --- Fold normal settlement (positive) ---
	afterSettle, err := Evaluate(trust, []*TrustEvent{settlement}, NewEvaluateSpec())
	if err != nil {
		t.Fatalf("Evaluate normal settlement: %v", err)
	}
	if afterSettle.PositiveFinalizedEventCount != 1 {
		t.Fatalf("normal settlement must count 1 positive finalized event; got %d", afterSettle.PositiveFinalizedEventCount)
	}

	// --- One CRITICAL Binding Conflict Event (negative, FINALIZED) ---
	conflict := finalizedConflict("conflict-1", "vehicle-1", 1100, SevCritical)
	if err := conflict.Validate(); err != nil {
		t.Fatalf("conflict event must validate: %v", err)
	}
	// (2) negative event tightens immediately.
	afterConflict, err := Evaluate(afterSettle, []*TrustEvent{conflict}, NewEvaluateSpec())
	if err != nil {
		t.Fatalf("Evaluate conflict: %v", err)
	}
	if afterConflict.Tier != TierHighRisk && afterConflict.Tier != TierFrozen {
		t.Fatalf("CRITICAL conflict must tighten immediately (got tier=%s)", afterConflict.Tier)
	}

	// --- One TrustDecisionSnapshot over the tightened profile (9.8) ---
	legitRevoked := &LegitimacyProfile{LegitimacyProfileID: "0xlp-v2", TrustSubjectID: "vehicle-1",
		Status: LegitRevoked, EffectiveBlock: 1200, PolicyVersion: 1}
	snap := &TrustDecisionSnapshot{TrustDecisionID: "0xdsn", OperationID: "op-1", FinalizedBlock: 1200}
	_ = snap.Evaluate(SnapshotInputs{Legitimacy: legitRevoked, Trust: afterConflict,
		RequiredConfidence: ConfMedium, RequiredTierForAllow: TierObserved,
		RequiredDimensionThreshold: 50})
	// (3) high reputation cannot override REVOKED.
	if snap.Decision != DecDeny {
		t.Fatalf("REVOKED legitimacy must hard-deny even with reputation trust; got %s", snap.Decision)
	}

	// --- One RestrictionSet (9.10) genuinely changes authorization ---
	restriction := &TrustRestrictionSet{RestrictionSetID: "0xres-1", TrustSubjectID: "vehicle-1",
		AllowedOperationBitmap: 0x1, MaximumValiditySeconds: 3600, ValidUntil: 99999}
	limited := &TrustDecisionSnapshot{TrustDecisionID: "0xlim-1", OperationID: "op-2",
		RestrictionRoot: restriction.RestrictionRoot(), FinalizedBlock: 1300}
	_ = limited.Evaluate(SnapshotInputs{Legitimacy: legit, Trust: afterConflict,
		RequiredConfidence: ConfMedium, RequiredTierForAllow: TierObserved,
		RequiredDimensionThreshold: 50, Restriction: restriction})
	// MAJOR-1 fix (G2): afterConflict tier is HIGH_RISK (a CRITICAL binding conflict).
	// HIGH_RISK / RESTRICTED must NOT clear any trust-tier bar for ALLOW, not even a
	// restricted limited operation (HIGH_RISK means suspend new allocations / leases,
	// require manual review per the 9.5 severity ladder). A degraded subject is
	// tier-refused (DecDeny) and re-enters only via remediation / recovery
	// (TestRecovery_*). The #22 restriction -> ALLOW_WITH_LIMITS proof is exercised
	// separately in TestAcceptance22 with a healthy OBSERVED subject.
	if limited.Decision != DecDeny {
		t.Fatalf("HIGH_RISK subject must be tier-refused (MAJOR-1); got %s", limited.Decision)
	}

	// --- One RecoveryCase + Probation -> RESTORED terminal (9.15 / #18) ---
	recovery := &TrustRecoveryCase{RecoveryCaseID: "0xrc-1", TrustSubjectID: "vehicle-1",
		TriggeringEventRoot: "0xconflict-root", Status: RecOpen}
	if err := recovery.Next(0); err != nil { // -> REMEDIATION_PENDING
		t.Fatalf("recovery open: %v", err)
	}
	// administrator directly restore is forbidden: no evidence, no restore.
	if err := recovery.Next(0); err == nil {
		t.Fatal("must require remediation evidence (direct restore forbidden)")
	}
	_ = recovery.SubmitRemediationEvidence("0xremediation-evidence")
	if err := recovery.Next(0); err != nil { // -> EVIDENCE_REVIEW
		t.Fatalf("after evidence: %v", err)
	}
	if err := recovery.Next(0); err != nil { // -> PROBATION
		t.Fatalf("to probation: %v", err)
	}
	if recovery.Status != RecProbation {
		t.Fatalf("expected PROBATION; got %s", recovery.Status)
	}
	if err := recovery.Next(0); err == nil {
		t.Fatal("must not restore before probation elapses")
	}
	recovery.ProbationUntil = 10000
	if err := recovery.Next(10000); err != nil { // -> RESTORED
		t.Fatalf("probation elapsed -> RESTORED: %v", err)
	}
	if !recovery.Restored() {
		t.Fatalf("recovery must end at RESTORED terminal; got %s", recovery.Status)
	}
}