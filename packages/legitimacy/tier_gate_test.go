package legitimacy

import (
    "testing"
)

// ---------------------------------------------------------------------------
// G2 MAJOR-1 regression: the tier ALLOW gate in Snapshot.Evaluate (check #5)
// uses tierAtLeast(...). The fix normalizes the tier rank so RESTRICTED and
// HIGH_RISK sit BELOW NORMAL on the "trustworthy enough for ALLOW" scale; a
// degraded subject must be tier-refused (DecDeny) at the default NORMAL bar,
// while NORMAL / OBSERVED remain acceptable. Prior to the fix the numeric rank
// put RESTRICTED(3)/HIGH_RISK(4) ABOVE NORMAL(1), so a degraded subject cleared
// ">= NORMAL" and could reach ALLOW / ALLOW_WITH_LIMITS.
// ---------------------------------------------------------------------------

// makeTierGateInputs returns SnapshotInputs that reach the tier gate (#5)
// without tripping an earlier gate: ELIGIBLE legitimacy, a non-frozen profile
// with the given tier and HIGH confidence (so the confidence/#3 gate and the
// FROZEN/#2 gate do not interfere), no dimension threshold, and the requested
// RequiredTierForAllow (zero value "" => default NORMAL). With no restriction
// and no step-up, check #5 is the deciding gate between ALLOW and the
// tier-below-required DENY, so the outcome isolates the tier comparison.
func makeTierGateInputs(subject string, tier TrustTier, requiredForAllow TrustTier) SnapshotInputs {
    trust := &UnifiedTrustProfile{
        TrustProfileID: "0xtp-" + subject,
        TrustSubjectID: subject,
        ProfileVersion: 1,
        Confidence:     ConfHigh,
        Tier:           tier,
        Integrity: IntegrityDims{
            IdentityControl:      90,
            BindingSecurity:      90,
            KeyManagement:        90,
            ProtocolCompliance:   90,
            OperationReliability: 90,
            EvidenceIntegrity:    90,
            IncidentResponse:     90,
            GovernanceCompliance: 90,
        },
    }
    legit := &LegitimacyProfile{
        LegitimacyProfileID: "0xlp-" + subject,
        TrustSubjectID:      subject,
        Status:              LegitEligible,
        PolicyVersion:       1,
    }
    return SnapshotInputs{
        Legitimacy:           legit,
        Trust:                trust,
        RequiredConfidence:   ConfMedium,
        RequiredTierForAllow: requiredForAllow,
    }
}

func runTierGateSnapshot(id, op string, in SnapshotInputs) *TrustDecisionSnapshot {
    s := &TrustDecisionSnapshot{TrustDecisionID: id, OperationID: op, FinalizedBlock: 0}
    _ = s.Evaluate(in)
    return s
}

func assertTierGateDeny(t *testing.T, name string, s *TrustDecisionSnapshot) {
    t.Helper()
    if s.Decision != DecDeny {
        t.Fatalf("%s must be DENY at the tier gate; got %s", name, s.Decision)
    }
    if s.DecisionReasonRoot != reasonRoot("tier-below-required") {
        t.Fatalf("%s deny reason must be tier-below-required; got %s", name, s.DecisionReasonRoot)
    }
}

// HIGH_RISK at the default NORMAL bar must be DENY (MAJOR-1).
func TestTierGate_HighRiskDeniedAtDefaultNormal(t *testing.T) {
    assertTierGateDeny(t, "HIGH_RISK",
        runTierGateSnapshot("0xt-hr", "op", makeTierGateInputs("sbj-hr", TierHighRisk, "")))
}

// RESTRICTED at the default NORMAL bar must be DENY (MAJOR-1).
func TestTierGate_RestrictedDeniedAtDefaultNormal(t *testing.T) {
    assertTierGateDeny(t, "RESTRICTED",
        runTierGateSnapshot("0xt-rs", "op", makeTierGateInputs("sbj-rs", TierRestricted, "")))
}

// UNASSESSED at the default NORMAL bar must be DENY (undetermined trust).
func TestTierGate_UnassessedDeniedAtDefaultNormal(t *testing.T) {
    assertTierGateDeny(t, "UNASSESSED",
        runTierGateSnapshot("0xt-ua", "op", makeTierGateInputs("sbj-ua", TierUnassessed, "")))
}

// NORMAL at the default NORMAL bar must be ALLOW (baseline healthy).
func TestTierGate_NormalAllowedAtDefaultNormal(t *testing.T) {
    s := runTierGateSnapshot("0xt-nm", "op", makeTierGateInputs("sbj-nm", TierNormal, ""))
    if s.Decision != DecAllow {
        t.Fatalf("NORMAL at default NORMAL must be ALLOW; got %s", s.Decision)
    }
}

// OBSERVED at the default NORMAL bar must be ALLOW (healthy promoted subject).
func TestTierGate_ObservedAllowedAtDefaultNormal(t *testing.T) {
    s := runTierGateSnapshot("0xt-ob", "op", makeTierGateInputs("sbj-ob", TierObserved, ""))
    if s.Decision != DecAllow {
        t.Fatalf("OBSERVED at default NORMAL must be ALLOW; got %s", s.Decision)
    }
}

// OBSERVED at an explicit OBSERVED requirement must still pass (locks the
// preserved #22 / healthy-subject semantic after the MAJOR-1 reordering).
func TestTierGate_ObservedPassesObservedRequirement(t *testing.T) {
    s := runTierGateSnapshot("0xt-oo", "op", makeTierGateInputs("sbj-oo", TierObserved, TierObserved))
    if s.Decision != DecAllow {
        t.Fatalf("OBSERVED meeting a required OBSERVED tier must be ALLOW; got %s", s.Decision)
    }
}
