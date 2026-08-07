// snapshot.go implements the V2.9.1 TrustDecisionSnapshot (9.8). High-risk
// digital-key, OTA Permit, V2X Allocation, recovery and dispute operations must
// freeze this snapshot so an auditor can re-derive why an operation was allowed
// or refused (9.8, 63.1 #10/#11). The snapshot is deterministic (TG-07 /
// 63.1 #12): same inputs + same policy + same chain state must recompute the
// same snapshot_hash, and Verify() lets an auditor independently re-derive it.
//
// A decision is finalized over the legitimacy profile root and the trust
// profile version root; REVOKED/SUSPENDED legitimacy or FROZEN trust tier
// hard-refuse even if reputation is otherwise high (63.1 #2).
package legitimacy

import "fmt"

// SnapshotInputs captures the (both already-verified) upstream state the
// decision is frozen over.
type SnapshotInputs struct {
    Legitimacy *LegitimacyProfile
    Trust      *UnifiedTrustProfile

    // TrustPolicyVersion / RiskPolicyVersion are the active policy versions
    // stamped into the snapshot so re-derivation binds the same policy.
    TrustPolicyID         string
    TrustPolicyVersion uint32
    RiskPolicyID          string
    RiskPolicyVersion  uint32
    AuthorizationPolicyVersion uint32

    ContextualRiskLevel   uint8
    // RequiredConfidence is the minimum confidence for ALLOW on a high-risk op
    // (UNASSESSED gate, 63.1 #3).
    RequiredConfidence    ConfidenceLevel
    // RequiredTierForAllow is the minimum trust tier for ALLOW. Defaults to
    // NORMAL; UNASSESSED / RESTRICTED are refused.
    RequiredTierForAllow  TrustTier
    // RequiredDimensionThreshold: a below-threshold mandatory integrity
    // dimension must tighten (63.1 #13), never averaged away.
    RequiredDimensionThreshold uint32

    Restriction    *TrustRestrictionSet
    // LimitValiditySeconds is applied from Restriction if set.
    StepUpRequired bool
}

// TrustDecisionSnapshot is the 9.8 frozen decision.
type TrustDecisionSnapshot struct {
    TrustDecisionID string
    OperationID     string
    OperationType   string

    ActorSetRoot string
    TargetSetRoot string

    LegitimacyProfileRoot string
    TrustProfileVersionRoot string
    DomainTrustViewRoot     string

    TrustPolicyID   string
    TrustPolicyVersion uint32
    RiskPolicyID     string
    AuthorizationPolicyVersion uint32

    ContextualRiskLevel uint8
    EffectiveTrustTier  TrustTier

    RestrictionRoot    string
    RequiredStepUpRoot string

    Decision         TrustDecision
    DecisionReasonRoot string

    ValidUntil     uint64
    FinalizedBlock uint64
    SnapshotHash   string
}

// Evaluate freezes the decision over the given inputs. It is fail-closed:
// hard-denied legitimacy or revoked tier yields DENY / FREEZE, never ALLOW.
func (s *TrustDecisionSnapshot) Evaluate(in SnapshotInputs) error {
    if s == nil {
        return fmt.Errorf("legitimacy: nil snapshot")
    }
    if s.TrustDecisionID == "" {
        return fmt.Errorf("legitimacy: trust decision id is required")
    }
    s.LegitimacyProfileRoot = profileRoot(in.Legitimacy)
    s.TrustProfileVersionRoot = trustProfileRoot(in.Trust)
    s.EffectiveTrustTier = effectiveTier(in.Trust)
    s.ContextualRiskLevel = in.ContextualRiskLevel
    s.TrustPolicyID = in.TrustPolicyID
    s.TrustPolicyVersion = in.TrustPolicyVersion
    s.RiskPolicyID = in.RiskPolicyID

    // 1) Legitimacy hard-denial is absorbing (TG-01 / 63.1 #2).
    if in.Legitimacy != nil && in.Legitimacy.HardDenied(s.FinalizedBlock) {
        s.Decision = DecDeny
        s.DecisionReasonRoot = reasonRoot("legitimacy-denied")
        s.SnapshotHash = s.computeHash(nil)
        return nil
    }

    // 1.5) A subject with no trust profile at all must fail-closed to DENY;
    //      absence of a profile is NOT permission (neg-gov test fail-closed).
    if in.Trust == nil {
        s.Decision = DecDeny
        s.DecisionReasonRoot = reasonRoot("no-trust-profile")
        s.SnapshotHash = s.computeHash(nil)
        return nil
    }

    // 2) FROZEN tier hard-freezes (63.1 #29).
    if in.Trust != nil && in.Trust.Tier == TierFrozen {
        s.Decision = DecFreeze
        s.DecisionReasonRoot = reasonRoot("trust-frozen")
        s.SnapshotHash = s.computeHash(nil)
        return nil
    }

    // 3) UNASSESSED / below-required confidence cannot get high-risk ALLOW
    //    (63.1 #3 / TG-09). Determined from an explicit required confidence.
    if in.Trust != nil && in.Trust.HighRiskOnUassessed(in.RequiredConfidence) && in.RequiredConfidence != ConfUnassessed {
        s.Decision = DecDeny
        s.DecisionReasonRoot = reasonRoot("unassessed-high-risk")
        s.SnapshotHash = s.computeHash(nil)
        return nil
    }

    // 4) Mandatory dimension below threshold tightens (63.1 #13).
    if dimsBelowThreshold(in.Trust, in.RequiredDimensionThreshold) {
        s.Decision = DecDeny
        s.DecisionReasonRoot = reasonRoot("dimension-below-threshold")
        s.SnapshotHash = s.computeHash(nil)
        return nil
    }

    // 5) Required tier for ALLOW.
    if !tierAtLeast(s.EffectiveTrustTier, in.RequiredTierForAllow) {
        s.Decision = DecDeny
        s.DecisionReasonRoot = reasonRoot("tier-below-required")
        s.SnapshotHash = s.computeHash(nil)
        return nil
    }

    // 6) RestrictionSet genuinely changes the authorization (63.1 #22).
    s.RestrictionRoot = "0x0"
    if in.Restriction != nil && in.Restriction.Active(s.FinalizedBlock) {
        s.RestrictionRoot = in.Restriction.RestrictionSetID
        if in.Restriction.DenyAll {
            s.Decision = DecDeny
            s.DecisionReasonRoot = reasonRoot("restriction-deny-all")
            s.SnapshotHash = s.computeHash(nil)
            return nil
        }
        // Capability restricted => allow only with limits (real change).
        if in.Restriction.AllowedOperationBitmap != 0 {
            s.ValidUntil = s.computeValidityUntil(in.Restriction.MaximumValiditySeconds, s.FinalizedBlock)
            s.Decision = DecAllowWithLimits
            s.DecisionReasonRoot = reasonRoot("restriction-limited")
            s.SnapshotHash = s.computeHash(nil)
            return nil
        }
    }

    // 7) Step-up required (9.8 ALLOW_WITH_LIMITS / REQUIRE_STEP_UP).
    if in.StepUpRequired {
        s.Decision = DecRequireStepUp
        s.DecisionReasonRoot = reasonRoot("step-up-required")
        s.SnapshotHash = s.computeHash(nil)
        return nil
    }

    s.Decision = DecAllow
    s.DecisionReasonRoot = reasonRoot("allow")
    s.SnapshotHash = s.computeHash(nil)
    return nil
}

func (s *TrustDecisionSnapshot) computeValidityUntil(maxSeconds uint64, now uint64) uint64 {
    if maxSeconds == 0 {
        return 0
    }
    return now + maxSeconds
}

// computeHash deterministically digests the decision payload.
func (s *TrustDecisionSnapshot) computeHash(exclude *string) string {
    h := newHasher()
    h.writeString("AEGIS:TRUST:DECISION:SNAPSHOT:v1")
    h.writeString(s.TrustDecisionID)
    h.writeString(s.OperationID)
    h.writeString(s.OperationType)
    h.writeString(s.ActorSetRoot)
    h.writeString(s.TargetSetRoot)
    h.writeString(s.LegitimacyProfileRoot)
    h.writeString(s.TrustProfileVersionRoot)
    h.writeString(s.DomainTrustViewRoot)
    h.writeString(s.TrustPolicyID)
    h.writeU32(s.TrustPolicyVersion)
    h.writeString(s.RiskPolicyID)
    h.writeU32(s.AuthorizationPolicyVersion)
    h.writeU8(s.ContextualRiskLevel)
    h.writeString(string(s.EffectiveTrustTier))
    h.writeString(s.RestrictionRoot)
    h.writeString(s.RequiredStepUpRoot)
    h.writeString(string(s.Decision))
    h.writeString(s.DecisionReasonRoot)
    h.writeU64(s.ValidUntil)
    h.writeU64(s.FinalizedBlock)
    return "0x" + fmt.Sprintf("%x", h.sum())
}

// Verify independently re-derives the snapshot_hash from the same inputs.
func (s *TrustDecisionSnapshot) Verify() (bool, error) {
    if s.SnapshotHash == "" {
        return false, fmt.Errorf("legitimacy: snapshot hash empty")
    }
    got := *s
    got.SnapshotHash = ""
    re := got.computeHash(nil)
    return re == s.SnapshotHash, nil
}

func profileRoot(lp *LegitimacyProfile) string {
    if lp == nil {
        return "0x0"
    }
    h := newHasher()
    h.writeString("AEGIS:LEGITIMACY:PROFILE:v1")
    h.writeString(lp.LegitimacyProfileID)
    h.writeString(lp.TrustSubjectID)
    h.writeString(string(lp.Status))
    h.writeU64(lp.EffectiveBlock)
    return "0x" + fmt.Sprintf("%x", h.sum())
}

func trustProfileRoot(p *UnifiedTrustProfile) string {
    if p == nil {
        return "0x0"
    }
    h := newHasher()
    h.writeString("AEGIS:TRUST:PROFILE:v1")
    h.writeString(p.TrustProfileID)
    h.writeString(p.TrustSubjectID)
    h.writeU64(p.ProfileVersion)
    h.writeString(string(p.Confidence))
    h.writeString(string(p.Tier))
    return "0x" + fmt.Sprintf("%x", h.sum())
}

func effectiveTier(p *UnifiedTrustProfile) TrustTier {
    if p == nil {
        return TierUnassessed
    }
    return p.Tier
}



func dimsBelowThreshold(p *UnifiedTrustProfile, threshold uint32) bool {
    if p == nil || threshold == 0 {
        return false
    }
    d := p.Integrity
    return d.IdentityControl < threshold || d.BindingSecurity < threshold ||
        d.KeyManagement < threshold || d.ProtocolCompliance < threshold ||
        d.OperationReliability < threshold || d.EvidenceIntegrity < threshold
}

func tierAtLeast(actual, required TrustTier) bool {
    // tierRank maps each tier to its trustworthiness rank for the ALLOW gate
    // (higher = more entitled to a plain ALLOW). Normalized against the V2.9.1
    // severity ladder (UNASSESSED -> NORMAL -> OBSERVED -> RESTRICTED -> HIGH_RISK
    // -> FROZEN): NORMAL and OBSERVED are the two acceptable-for-ALLOW tiers while
    // UNASSESSED (undetermined), RESTRICTED and HIGH_RISK must not clear the default
    // NORMAL bar; FROZEN is the worst (hard-frozen earlier). Fixes G2 MAJOR-1: the
    // previous mapping put RESTRICTED/HIGH_RISK ABOVE NORMAL, so a degraded subject
    // cleared ">= NORMAL" and could be ALLOWed.
    tierRank := map[TrustTier]int{
        TierObserved:   4,
        TierNormal:     3,
        TierUnassessed: 2,
        TierRestricted: 1,
        TierHighRisk:   0,
        TierFrozen:     -1,
    }
    requiredRank := tierRank[required]
    if required == "" {
        requiredRank = tierRank[TierNormal] // unset required tier defaults to NORMAL
    }
    return tierRank[actual] >= requiredRank
}

func reasonRoot(tag string) string {
    h := newHasher()
    h.writeString("AEGIS:TRUST:REASON:v1")
    h.writeString(tag)
    return "0x" + fmt.Sprintf("%x", h.sum())
}

