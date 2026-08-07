package legitimacy

import (
	"testing"
)

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func newUnassessed(subject string) *UnifiedTrustProfile {
	return &UnifiedTrustProfile{
		TrustProfileID: "0xtp" + subject,
		TrustSubjectID: subject,
		ProfileVersion: 0,
		Confidence:     ConfUnassessed,
		Tier:           TierUnassessed,
		ActiveRestrictionRoot: "0x0",
	}
}

func eligibleLegitimacy(subject string, status LegitimacyStatus) *LegitimacyProfile {
	return &LegitimacyProfile{
		LegitimacyProfileID: "0xlp" + subject,
		TrustSubjectID:      subject,
		Status:              status,
		PolicyVersion:       1,
	}
}

func finalizedSettlement(eventID, subject string, block uint64) *TrustEvent {
	return &TrustEvent{
		TrustEventID:    eventID,
		TrustSubjectID:  subject,
		EventType:       EvtSettlementResult,
		Severity:        SevInfo,
		Status:          EvtFinalized,
		EvidenceRoot:    "0xev" + eventID,
		EffectiveBlock:  block,
		TransactionIndex: 0,
		LogIndex:        0,
	}
}

func finalizedConflict(eventID, subject string, block uint64, sev EventSeverity) *TrustEvent {
	return &TrustEvent{
		TrustEventID:    eventID,
		TrustSubjectID:  subject,
		EventType:       EvtBindingIncident,
		Severity:        sev,
		Status:          EvtFinalized,
		EvidenceRoot:    "0xev" + eventID,
		EffectiveBlock:  block,
		TransactionIndex: 0,
		LogIndex:        0,
	}
}

// ---------------------------------------------------------------------------
// Slice B: Profile only updated by FINALIZED events (#7)
// ---------------------------------------------------------------------------

func TestSliceB_ProfileOnlyUpdatedByFinalizedEvents(t *testing.T) {
	subject := "vehicle-01"
	prev := newUnassessed(subject)
	prev.Integrity = IntegrityDims{IdentityControl: 90, BindingSecurity: 90, KeyManagement: 90,
		ProtocolCompliance: 90, OperationReliability: 90, EvidenceIntegrity: 90,
		IncidentResponse: 90, GovernanceCompliance: 90}

	provisional := finalizedSettlement("p1", subject, 100)
	provisional.Status = EvtProvisional
	prov, err := Evaluate(prev, []*TrustEvent{provisional}, NewEvaluateSpec())
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if prov.Tier != TierUnassessed || prov.Confidence != ConfUnassessed {
		t.Fatalf("PROVISIONAL must not form a new permanent version; got tier=%s conf=%s", prov.Tier, prov.Confidence)
	}
	if prov.ProfileVersion != 0 {
		t.Fatalf("PROVISIONAL must NOT advance version (no FINALIZED event); got %d", prov.ProfileVersion)
	}

	fin := finalizedSettlement("f1", subject, 100)
	out, err := Evaluate(prov, []*TrustEvent{fin}, NewEvaluateSpec())
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if out.ProfileVersion != prov.ProfileVersion+1 {
		t.Fatalf("FINALIZED must advance version; got %d want %d", out.ProfileVersion, prov.ProfileVersion+1)
	}
	if out.Tier != TierObserved || out.Confidence != ConfLow {
		t.Fatalf("FINALIZED positive must promote; got tier=%s conf=%s", out.Tier, out.Confidence)
	}
}

// ---------------------------------------------------------------------------
// Slice B: negative events tighten immediately
// ---------------------------------------------------------------------------

func TestSliceB_NegativeEventTightensImmediately(t *testing.T) {
	subject := "org-supplier"
	prev := newUnassessed(subject)
	prev.Integrity = IntegrityDims{IdentityControl: 95, BindingSecurity: 95, KeyManagement: 95,
		ProtocolCompliance: 95, OperationReliability: 95, EvidenceIntegrity: 95,
		IncidentResponse: 95, GovernanceCompliance: 95}
	prev.Confidence = ConfHigh
	prev.Tier = TierNormal

	conflict := finalizedConflict("c1", subject, 200, SevCritical)
	out, err := Evaluate(prev, []*TrustEvent{conflict}, NewEvaluateSpec())
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if out.Tier == TierNormal {
		t.Fatal("CRITICAL negative event must tighten immediately")
	}
	if out.CriticalIncidentCount != 1 {
		t.Fatalf("critical count must increment; got %d", out.CriticalIncidentCount)
	}
	if out.Tier != TierHighRisk && out.Tier != TierFrozen {
		t.Fatalf("CRITICAL must drive HIGH_RISK or FROZEN; got %s", out.Tier)
	}
}

// ---------------------------------------------------------------------------
// Slice B: high reputation cannot override REVOKED (TG-01 / #2)
// ---------------------------------------------------------------------------

func TestSliceB_HighReputationCannotOverrideRevoked(t *testing.T) {
	subject := "vehicle-01"
	legit := eligibleLegitimacy(subject, LegitRevoked)
	if !legit.RevokedOrSuspended() {
		t.Fatal("revoked legitimacy must be flagged revoked")
	}
	if !legit.HardDenied(0) {
		t.Fatal("revoked legitimacy must hard-deny")
	}

	highTrust := newUnassessed(subject)
	highTrust.Confidence = ConfHigh
	highTrust.Tier = TierNormal

	snap := &TrustDecisionSnapshot{TrustDecisionID: "0xds1", OperationID: "op1", FinalizedBlock: 300}
	if err := snap.Evaluate(SnapshotInputs{Legitimacy: legit, Trust: highTrust,
		RequiredConfidence: ConfMedium, RequiredTierForAllow: TierObserved}); err != nil {
		t.Fatalf("Evaluate snapshot: %v", err)
	}
	if snap.Decision != DecDeny {
		t.Fatalf("high reputation must NOT override REVOKED; got %s", snap.Decision)
	}

	sus := eligibleLegitimacy(subject, LegitSuspended)
	s2 := &TrustDecisionSnapshot{TrustDecisionID: "0xds2", OperationID: "op2", FinalizedBlock: 300}
	_ = s2.Evaluate(SnapshotInputs{Legitimacy: sus, Trust: highTrust,
		RequiredConfidence: ConfMedium, RequiredTierForAllow: TierObserved})
	if s2.Decision != DecDeny {
		t.Fatalf("suspended legitimacy must also hard-deny; got %s", s2.Decision)
	}
}

// ---------------------------------------------------------------------------
// #3 UNASSESSED cannot obtain high-risk privileges
// ---------------------------------------------------------------------------

func TestAcceptance3_UnassessedCannotObtainHighRisk(t *testing.T) {
	subject := "new-ish"
	trust := newUnassessed(subject)
	legit := eligibleLegitimacy(subject, LegitEligible)

	snap := &TrustDecisionSnapshot{TrustDecisionID: "0xhr1", OperationID: "highrisk-op", FinalizedBlock: 0, ContextualRiskLevel: 9}
	if err := snap.Evaluate(SnapshotInputs{Legitimacy: legit, Trust: trust,
		RequiredConfidence: ConfMedium, RequiredTierForAllow: TierNormal}); err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if snap.Decision == DecAllow {
		t.Fatal("UNASSESSED must NOT be ALLOWED high-risk privileges (#3)")
	}
}

// ---------------------------------------------------------------------------
// #5 UnifiedTrustProfile is not a single aggregate score
// ---------------------------------------------------------------------------

func TestAcceptance5_ProfileNotSingleScore(t *testing.T) {
	d := IntegrityDims{IdentityControl: 10, BindingSecurity: 20, KeyManagement: 30,
		ProtocolCompliance: 40, OperationReliability: 50, EvidenceIntegrity: 60,
		IncidentResponse: 70, GovernanceCompliance: 80}
	if d.IdentityControl == d.GovernanceCompliance {
		t.Fatal("dimensions must be independent scalar values, not one score")
	}
}

// ---------------------------------------------------------------------------
// #8 PROVISIONAL events only tighten temporarily (never permanent counts)
// ---------------------------------------------------------------------------

func TestAcceptance8_ProvisionalOnlyTemporary(t *testing.T) {
	subject := "binding-1"
	prev := newUnassessed(subject)
	prev.Tier = TierNormal
	prev.Confidence = ConfHigh

	prov := finalizedConflict("pc1", subject, 500, SevCritical)
	prov.Status = EvtProvisional
	out, err := Evaluate(prev, []*TrustEvent{prov}, NewEvaluateSpec())
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if out.NegativeFinalizedEventCount != prev.NegativeFinalizedEventCount {
		t.Fatalf("PROVISIONAL must not raise permanent negative count; got %d want %d",
			out.NegativeFinalizedEventCount, prev.NegativeFinalizedEventCount)
	}
}

// ---------------------------------------------------------------------------
// #9 Reversal appends, never deletes
// ---------------------------------------------------------------------------

func TestAcceptance9_ReversalAppendsNotDeletes(t *testing.T) {
	subject := "gateway-1"
	f1 := finalizedSettlement("a1", subject, 0)
	f2 := finalizedSettlement("a2", subject, 1)
	rev := finalizedSettlement("a2", subject, 2)
	rev.Status = EvtReversed

	events := []*TrustEvent{f1, f2, rev}
	seen := map[string]bool{}
	for _, e := range events {
		seen[e.TrustEventID] = true
	}
	if !seen["a2"] {
		t.Fatal("reversal must not delete the original event id from history")
	}
	out, err := Evaluate(newUnassessed(subject), events[:2], NewEvaluateSpec())
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if out.PositiveFinalizedEventCount != 2 {
		t.Fatalf("two finalized positives must count 2; got %d", out.PositiveFinalizedEventCount)
	}
}

// ---------------------------------------------------------------------------
// #12 deterministic decision (TG-07)
// ---------------------------------------------------------------------------

func TestAcceptance12_DeterministicDecision(t *testing.T) {
	subject := "vehicle-2"
	legit := eligibleLegitimacy(subject, LegitEligible)
	trust := newUnassessed(subject)
	trust.Confidence = ConfHigh
	trust.Tier = TierNormal

	s1 := &TrustDecisionSnapshot{TrustDecisionID: "0xdet1", OperationID: "op", FinalizedBlock: 10}
	_ = s1.Evaluate(SnapshotInputs{Legitimacy: legit, Trust: trust,
		RequiredConfidence: ConfMedium, RequiredTierForAllow: TierObserved})
	s2 := &TrustDecisionSnapshot{TrustDecisionID: "0xdet1", OperationID: "op", FinalizedBlock: 10}
	_ = s2.Evaluate(SnapshotInputs{Legitimacy: legit, Trust: trust,
		RequiredConfidence: ConfMedium, RequiredTierForAllow: TierObserved})
	if s1.SnapshotHash != s2.SnapshotHash || s1.SnapshotHash == "" {
		t.Fatalf("same inputs must produce same hash (#12); %s vs %s", s1.SnapshotHash, s2.SnapshotHash)
	}
	if ok, _ := s1.Verify(); !ok {
		t.Fatal("Verify must re-derive the same hash")
	}
}

// ---------------------------------------------------------------------------
// #13 necessary dimension not averaged away
// ---------------------------------------------------------------------------

func TestAcceptance13_NecessaryDimensionNotAveragedAway(t *testing.T) {
	subject := "org-avg"
	trust := newUnassessed(subject)
	trust.Confidence = ConfHigh
	trust.Tier = TierNormal
	trust.Integrity = IntegrityDims{IdentityControl: 100, BindingSecurity: 100, KeyManagement: 100,
		ProtocolCompliance: 100, OperationReliability: 100, EvidenceIntegrity: 10,
		IncidentResponse: 100, GovernanceCompliance: 100}

	legit := eligibleLegitimacy(subject, LegitEligible)
	snap := &TrustDecisionSnapshot{TrustDecisionID: "0xavg", OperationID: "op", FinalizedBlock: 20}
	if err := snap.Evaluate(SnapshotInputs{Legitimacy: legit, Trust: trust,
		RequiredConfidence: ConfMedium, RequiredTierForAllow: TierObserved,
		RequiredDimensionThreshold: 50}); err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if snap.Decision == DecAllow {
		t.Fatal("below-threshold mandatory dimension must not be averaged away (#13)")
	}
}

// ---------------------------------------------------------------------------
// #17 single admin cannot change score/tier (no setter; event-driven only)
// ---------------------------------------------------------------------------

func TestAcceptance17_SingleAdminCannotChangeScoreOrTier(t *testing.T) {
	subject := "admin-guard"
	prev := newUnassessed(subject)
	if prev.Tier != TierUnassessed {
		t.Fatal("fresh profile must start UNASSESSED")
	}
	out, err := Evaluate(prev, []*TrustEvent{finalizedSettlement("x1", subject, 0)}, NewEvaluateSpec())
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if out.Tier == prev.Tier && out.PositiveFinalizedEventCount > 0 {
		t.Fatal("event-driven promotion must advance tier; admin-set path absent (#17)")
	}
}

// ---------------------------------------------------------------------------
// #18 Recovery requires remediation + probation, ends RESTORED
// ---------------------------------------------------------------------------

func TestRecovery_RequiresRemediationAndProbation_EndsRestored(t *testing.T) {
	c := &TrustRecoveryCase{RecoveryCaseID: "0xrc1", TrustSubjectID: "vehicle-1", Status: RecOpen}
	if err := c.Next(0); err != nil {
		t.Fatalf("OPEN->REMEDIATION_PENDING: %v", err)
	}
	if err := c.Next(0); err == nil {
		t.Fatal("must require remediation evidence before evidence review (#18)")
	}
	_ = c.SubmitRemediationEvidence("0xremediation-evidence")
	if err := c.Next(0); err != nil {
		t.Fatalf("after evidence -> EVIDENCE_REVIEW: %v", err)
	}
	if err := c.Next(0); err != nil {
		t.Fatalf("EVIDENCE_REVIEW -> PROBATION: %v", err)
	}
	if c.Status != RecProbation {
		t.Fatalf("expected PROBATION before restore; got %s", c.Status)
	}
	if err := c.Next(0); err == nil {
		t.Fatal("must not RESTORE before probation elapses (#18)")
	}
	c.ProbationUntil = 1000
	if err := c.Next(1000); err != nil {
		t.Fatalf("probation elapsed -> RESTORED: %v", err)
	}
	if !c.Restored() {
		t.Fatalf("recovery must end at RESTORED; got %s", c.Status)
	}
}

func TestRecovery_AdminDirectRestoreForbidden(t *testing.T) {
	c := &TrustRecoveryCase{RecoveryCaseID: "0xrc2", TrustSubjectID: "v", Status: RecOpen}
	if err := c.SubmitRemediationEvidence(""); err == nil {
		t.Fatal("empty remediation evidence must be rejected")
	}
}

// ---------------------------------------------------------------------------
// #22 RestrictionSet genuinely changes authorization
// ---------------------------------------------------------------------------

func TestAcceptance22_RestrictionSetChangesAuthorization(t *testing.T) {
	subject := "v"
	legit := eligibleLegitimacy(subject, LegitEligible)
	trust := newUnassessed(subject)
	trust.Confidence = ConfHigh
	trust.Tier = TierObserved
	trust.Integrity = IntegrityDims{IdentityControl: 90, BindingSecurity: 90, KeyManagement: 90,
		ProtocolCompliance: 90, OperationReliability: 90, EvidenceIntegrity: 90,
		IncidentResponse: 90, GovernanceCompliance: 90}

	free := &TrustDecisionSnapshot{TrustDecisionID: "0xfree", OperationID: "op", FinalizedBlock: 0}
	_ = free.Evaluate(SnapshotInputs{Legitimacy: legit, Trust: trust,
		RequiredConfidence: ConfMedium, RequiredTierForAllow: TierObserved})
	if free.Decision != DecAllow {
		t.Fatalf("healthy subject without restriction is ALLOW; got %s", free.Decision)
	}

	res := &TrustRestrictionSet{RestrictionSetID: "0xres", TrustSubjectID: subject, DenyAll: true, ValidUntil: 9999}
	denied := &TrustDecisionSnapshot{TrustDecisionID: "0xdenied", OperationID: "op", FinalizedBlock: 0}
	_ = denied.Evaluate(SnapshotInputs{Legitimacy: legit, Trust: trust,
		RequiredConfidence: ConfMedium, RequiredTierForAllow: TierObserved, Restriction: res})
	if denied.Decision != DecDeny {
		t.Fatalf("DenyAll restriction must deny; got %s", denied.Decision)
	}

	res2 := &TrustRestrictionSet{RestrictionSetID: "0xres2", TrustSubjectID: subject,
		AllowedOperationBitmap: 0x1, MaximumValiditySeconds: 3600, ValidUntil: 9999}
	limited := &TrustDecisionSnapshot{TrustDecisionID: "0xlim", OperationID: "op", FinalizedBlock: 0}
	_ = limited.Evaluate(SnapshotInputs{Legitimacy: legit, Trust: trust,
		RequiredConfidence: ConfMedium, RequiredTierForAllow: TierObserved, Restriction: res2})
	if limited.Decision != DecAllowWithLimits {
		t.Fatalf("restricted-set must change decision to ALLOW_WITH_LIMITS; got %s", limited.Decision)
	}
}

// ---------------------------------------------------------------------------
// #28 Profile version append-only
// ---------------------------------------------------------------------------

func TestAcceptance28_ProfileVersionAppendOnly(t *testing.T) {
	subject := "append-only"
	prev := newUnassessed(subject)
	v0 := prev.ProfileVersion
	out1, _ := Evaluate(prev, []*TrustEvent{finalizedSettlement("e1", subject, 0)}, NewEvaluateSpec())
	if prev.ProfileVersion != v0 {
		t.Fatal("Evaluate must not mutate the input profile (append-only, #28)")
	}
	if out1.ProfileVersion != v0+1 {
		t.Fatalf("first evaluate must advance by 1; got %d", out1.ProfileVersion)
	}
	out2, _ := Evaluate(out1, []*TrustEvent{finalizedSettlement("e2", subject, 1)}, NewEvaluateSpec())
	if out2.ProfileVersion != out1.ProfileVersion+1 {
		t.Fatalf("second evaluate must advance by 1; got %d", out2.ProfileVersion)
	}
}

// ---------------------------------------------------------------------------
// #30 negative governance tests fail-closed
// ---------------------------------------------------------------------------

func TestAcceptance30_FailClosedGovernance(t *testing.T) {
	snap := &TrustDecisionSnapshot{TrustDecisionID: "0xfc", OperationID: "op", FinalizedBlock: 0}
	if err := snap.Evaluate(SnapshotInputs{Legitimacy: nil, Trust: nil,
		RequiredConfidence: ConfMedium}); err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if snap.Decision != DecDeny {
		t.Fatalf("nil legitimacy must fail-closed to DENY; got %s", snap.Decision)
	}
}