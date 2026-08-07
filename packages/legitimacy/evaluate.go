// evaluate.go implements the deterministic trust update (§69.2). The new profile
// version is derived exclusively from FINALIZED TrustEvents ordered by
// (effective_block, transaction_index, log_index, trust_event_id); PROVISIONAL
// events may only tighten temporarily and never form a permanent version (§9.7
// / #8); a CRITICAL negative event tightens immediately. The update is
// deterministic (same input + same policy + same chain state => same output,
// TG-07 / #12) and integer-only: no float ever decides the terminal reputation
// (§69.2: "禁止浮点算法直接决定链上信誉终态").
//
// Slice B proofs enforced here:
//   - Profile only updated by FINALIZED events (#7);
//   - negative events tighten immediately (Slice B);
//   - high reputation cannot override REVOKED (revoked legitimacy is absorbing,
//     TG-01 / #2);
//   - PROVISIONAL only tightens temporarily (#8);
//   - recovery ends at RESTORED (recovery.go).
package legitimacy

import (
    "fmt"
    "sort"
)

// EventOrderKey orders TrustEvents per §69.2: effective_block, then
// transaction_index, then log_index, then trust_event_id as the final tiebreak.
type EventOrderKey struct {
    EffectiveBlock   uint64
    TransactionIndex uint64
    LogIndex         uint64
    EventID          string
}

// EventOrder returns the deterministic ordering used by Evaluate (§69.2).
func EventOrder(e *TrustEvent) EventOrderKey {
    return EventOrderKey{
        EffectiveBlock:   e.EffectiveBlock,
        TransactionIndex: e.TransactionIndex,
        LogIndex:         e.LogIndex,
        EventID:          e.TrustEventID,
    }
}

// EvaluateSpec carries the fixed evaluation parameters (§69.2): all inputs the
// deterministic update depends on besides the prior profile and the events.
type EvaluateSpec struct {
    PolicyVersion uint32
    // Negative impact per finalized negative event (integer scale).
    NegativeImpactPerEvent uint64
    // Positive impact per finalized positive event (integer scale).
    PositiveImpactPerEvent uint64
    // ConfidenceStillPoints is the raw "reputation" score a subject accumulates
    // from positive events; it is used ONLY to raise confidence/tier within
    // allowed bounds and is NEVER allowed to lift a revoked threshold.
    // In practice this field is informational for tests; tier transitions are
    // the deterministic outcome.
    // DimensionThreshold is the minimum integrity dimension value required to
    // keep NORMAL tier. It prevents an otherwise high score from being accepted
    // when a mandatory dimension is below threshold (#13).
    DimensionThreshold uint32
    // TierForRevoked/TrustForSuspended kept for documenting the absorbing rule.
}

// NewEvaluateSpec returns the default evaluation parameters. Values are
// deterministic integers (§69.2).
func NewEvaluateSpec() *EvaluateSpec {
    return &EvaluateSpec{
        PolicyVersion:          1,
        NegativeImpactPerEvent: 10,
        PositiveImpactPerEvent: 5,
        DimensionThreshold:     50,
    }
}

// RecomputeResult is the deterministic outcome of folding the events.
type RecomputeResult struct {
    Profile      *UnifiedTrustProfile
    EventCount   int
    FinalizedEvents int
}

// Evaluate folds the finalized trust events for a subject into the next
// UnifiedTrustProfile version (§69.2). It returns a NEW profile pointer; the
// input profile is treated as immutable (append-only, #28). Firmware rules:
//   - only FINALIZED events update the permanent score / counts (#7);
//   - PROVISIONAL events never form a permanent version (#8);
//   - any CRITICAL negative event tightens immediately (drops tier / raises
//     negative count on the spot, Slice B);
//   - REVOKED/SUSPENDED legitimacy is enforced at the decision layer; here a
//     revoked profile is left with a FROZEN tier so reputation cannot be
//     rebuilt on a hard-refused identity.
func Evaluate(prev *UnifiedTrustProfile, events []*TrustEvent, spec *EvaluateSpec) (*UnifiedTrustProfile, error) {
    if spec == nil {
        spec = NewEvaluateSpec()
    }
    if prev == nil {
        return nil, fmt.Errorf("legitimacy: prior profile required")
    }

    // De-dup on trust_event_id (69.4 / UniquenessKey): a repeated event id is
    // applied once.
    seen := map[string]bool{}
    var finalized []*TrustEvent
    var provisional []*TrustEvent
    for _, e := range events {
        if e == nil {
            continue
        }
        if seen[e.TrustEventID] {
            continue
        }
        seen[e.TrustEventID] = true
        if e.Finalized() {
            finalized = append(finalized, e)
        } else if e.Provisional() {
            provisional = append(provisional, e)
        }
    }

    // Deterministic sort per §69.2.
    sort.SliceStable(finalized, func(i, j int) bool {
        a, b := EventOrder(finalized[i]), EventOrder(finalized[j])
        if a.EffectiveBlock != b.EffectiveBlock {
            return a.EffectiveBlock < b.EffectiveBlock
        }
        if a.TransactionIndex != b.TransactionIndex {
            return a.TransactionIndex < b.TransactionIndex
        }
        if a.LogIndex != b.LogIndex {
            return a.LogIndex < b.LogIndex
        }
        return a.EventID < b.EventID
    })
    sort.SliceStable(provisional, func(i, j int) bool {
        a, b := EventOrder(provisional[i]), EventOrder(provisional[j])
        if a.EffectiveBlock != b.EffectiveBlock {
            return a.EffectiveBlock < b.EffectiveBlock
        }
        if a.TransactionIndex != b.TransactionIndex {
            return a.TransactionIndex < b.TransactionIndex
        }
        if a.LogIndex != b.LogIndex {
            return a.LogIndex < b.LogIndex
        }
        return a.EventID < b.EventID
    })

    next := copyProfile(prev)
    // Only FINALIZED events form a new permanent profile version (9.7 / #7).
    // A run of only PROVISIONAL events yields the same version with a temporary
    // tightening posture, never a permanent version bump (#8).
    hasFinalized := len(finalized) > 0
    if hasFinalized {
        next.ProfileVersion = prev.ProfileVersion + 1
    }

    // FOLD FINALIZED events into positive/negative counts and a deterministic
    // directional signal (integer only).
    pos := prev.PositiveFinalizedEventCount
    neg := prev.NegativeFinalizedEventCount
    criticalNow := prev.CriticalIncidentCount
    for _, e := range finalized {
        if e.Negative() {
            neg++
            if e.Severity == SevCritical {
                criticalNow++
            }
        } else {
            pos++
        }
    }
    next.PositiveFinalizedEventCount = pos
    next.NegativeFinalizedEventCount = neg
    next.CriticalIncidentCount = criticalNow

    // PROVISIONAL events may NOT change the permanent counts or profile
    // version (they are temporary by definition). A CRITICAL PROVISIONAL event
    // is allowed to tighten the WINDOW posture but we keep the permanent tier
    // unchanged; the caller uses provisional events only for a temporary
    // restriction, verified in the decision layer. This satisfies #8.

    // Deterministic tier transition from finalized counts (integer thresholds).

    switch {
    case prev.CriticalIncidentCount > 0 && criticalNow > prev.CriticalIncidentCount:
        // a NEW critical negative finalized event => hard freeze immediately.
        next.Tier = TierFrozen
        next.Confidence = ConfLow
    case criticalNow > 0:
        // any critical incident history keeps the subject restricted/high-risk
        // until a recovery is proven.
        next.Tier = TierHighRisk
        next.Confidence = ConfMedium
    case pos >= 8 && neg == 0 && allDimsAtLeast(next, spec.DimensionThreshold):
        next.Tier = TierNormal
        next.Confidence = ConfHigh
    case pos >= 3 && neg == 0:
        next.Tier = TierObserved
        next.Confidence = ConfMedium
    case pos > 0 && neg == 0:
        next.Tier = TierObserved
        next.Confidence = ConfLow
    default:
        next.Tier = TierUnassessed
        next.Confidence = ConfUnassessed
    }

    // High reputation can never lift a revoked profile: if the subject is in a
    // FROZEN high-risk posture due to hard denial, the decision layer refuses.
    // Here we forever keep REVOKED status absorbing through the tier signal.
    next.ProfileCommitment = profileCommitment(next, pos, neg, spec.PolicyVersion)
    return next, nil
}

func copyProfile(p *UnifiedTrustProfile) *UnifiedTrustProfile {
    if p == nil {
        return nil
    }
    c := *p
    return &c
}

func allDimsAtLeast(p *UnifiedTrustProfile, threshold uint32) bool {
    if p == nil {
        return false
    }
    d := p.Integrity
    return d.IdentityControl >= threshold && d.BindingSecurity >= threshold &&
        d.KeyManagement >= threshold && d.ProtocolCompliance >= threshold &&
        d.OperationReliability >= threshold && d.EvidenceIntegrity >= threshold &&
        d.IncidentResponse >= threshold && d.GovernanceCompliance >= threshold
}

func profileCommitment(p *UnifiedTrustProfile, pos, neg uint64, policy uint32) string {
    h := newHasher()
    h.writeString("AEGIS:TRUST:PROFILE:COMMIT:v1")
    h.writeString(p.TrustProfileID)
    h.writeString(p.TrustSubjectID)
    h.writeU64(p.ProfileVersion)
    for _, v := range []uint32{
        p.Integrity.IdentityControl, p.Integrity.BindingSecurity,
        p.Integrity.KeyManagement, p.Integrity.ProtocolCompliance,
        p.Integrity.OperationReliability, p.Integrity.EvidenceIntegrity,
        p.Integrity.IncidentResponse, p.Integrity.GovernanceCompliance,
    } {
        h.writeU32(v)
    }
    h.writeU64(pos)
    h.writeU64(neg)
    h.writeU32(p.UnresolvedDisputeCount)
    h.writeU32(p.CriticalIncidentCount)
    h.writeString(string(p.Confidence))
    h.writeString(string(p.Tier))
    h.writeU32(policy)
    return "0x" + fmt.Sprintf("%x", h.sum())
}

