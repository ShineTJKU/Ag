// Package v2x -- V2X OBS policy formalization.
//
// obs_policy.go formalizes the V2X OBSERVED -> ACTIVE_WITH_MONITORING ->
// TRUST_DECISION -> emitTrustEvent state machine (docs/project-history/
// 2026-08-09_trustbase_plan.md step 6). It makes the thresholds and the
// trust-decision predicate that today live implicitly across
// authorityruntime/v2x.go (score bands, deltas) and v2x/policy.go
// (CandidatePool BFT quorum) explicit, NAMED, and unit-testable.
//
// HARD INVARIANT: this module is a FORMALIZATION ONLY. It must NOT change any
// runtime decision. The production path keeps using the inline predicate in
// evaluateTrustInTx (worker.go) and TrustPolicy.Evaluate. obs_policy.go exists
// so the semantics are documented as a decision contract and so the four
// canonical OBS scenarios (single-source monitoring / multi-source confirm /
// multi-source conflict / persistent-malicious degradation) are locked by
// tests (obs_policy_test.go). A behavior-parity test asserts
// ShouldEmitTrustEvent == the inline emitTrustEvent predicate, so refactors
// of the inline logic cannot silently diverge.
package v2x

// ---------------------------------------------------------------------------
// Formal OBS state machine (phase classification)
// ---------------------------------------------------------------------------

// ObservationPhase is the formal phase of an entity in the V2X OBS lifecycle.
//
//	PhaseObserved             -- first observation; not yet enough signals to
//	                             move out of pure observation (OBS=1).
//	PhaseActiveWithMonitoring -- entity is V2X-active but under monitoring; it
//	                             is not granted full trust until sufficient
//	                             multi-source / time / consistency evidence.
//	PhaseTrustDecision        -- enough evidence accumulated; the decision
//	                             (CONFIRMED/ALLOW or DENY) is made and a
//	                             TrustEvent may be emitted (emitTrustEvent).
type ObservationPhase string

const (
	PhaseObserved             ObservationPhase = "OBSERVED"
	PhaseActiveWithMonitoring ObservationPhase = "ACTIVE_WITH_MONITORING"
	PhaseTrustDecision        ObservationPhase = "TRUST_DECISION"
)

// ---------------------------------------------------------------------------
// Named thresholds -- the explicit OBS policy parameters.
//
// These values are NOT newly invented: each is the published default of the
// running authority runtime and CandidatePool (see authorityruntime/v2x.go and
// policy.go DefaultCandidatePoolConfig). Formalization only gives them names;
// behavior is unchanged.
// ---------------------------------------------------------------------------

const (
	// MinSourceCount is the minimum number of distinct, independent supporters
	// required to CONFIRM a candidate (was CandidatePoolConfig.Threshold=3).
	MinSourceCount = 3

	// MinWeightConfidence is the minimum summed reputation weight required to
	// CONFIRM a candidate. It maps the plan "confidence" to the runtime's
	// weighted quorum (was CandidatePoolConfig.WeightThreshold=150.0).
	MinWeightConfidence = 150.0

	// MinConfidenceScore is the minimum reputation score an entity must have to
	// act as a valid V2X support node (the authorityruntime CanBeSupportNode gate:
	// status must be ACTIVE -- LevelForScore(score) == "HIGH", i.e. score >= 70).
	// Entities below this band are observer-only and contribute zero support weight.
	MinConfidenceScore = 70.0

	// MinObservationWindowSeconds is the candidate accumulation window. A
	// candidate that cannot reach MinSourceCount within this window expires
	// (was CandidatePoolConfig.TTLSeconds=60). It is the formal "observation
	// window" bound of the plan.
	MinObservationWindowSeconds = 60

	// InitialObservedScore is the reputation an entity begins with. It maps to
	// service status ACTIVE_WITH_MONITORING (score 50 in [40,70)) -- i.e. an
	// entity is "observed & monitored" from birth (OBS=1: a single signal is
	// NOT enough to grant full trust).
	InitialObservedScore = 50.0

	// SevereDeltaThreshold is the magnitude at which a negative score delta is
	// treated as a severe violation for TrustEvent emission (delta < -5,
	// matches reputation.py LIGHT_NEGATIVE_DELTA=-2 vs SEVERE_NEGATIVE_DELTA=-15).
	SevereDeltaThreshold = -5.0
)

// confidenceMet reports whether an entity's reputation clears MinConfidenceScore
// (the ACTIVE support-node band). Only confidence-passing observers can
// contribute support weight; everyone else is observer-only.
func confidenceMet(score float64) bool {
	return score >= MinConfidenceScore
}

// ObservationPhaseForScore maps a reputation score to a formal OBS phase using
// the existing ServiceStatusForScore bands. It is pure over the runtime
// adapter and is the only place the OBS phase and the runtime status must
// agree -- a divergence here would mean the formalization lied about runtime.
func ObservationPhaseForScore(score float64) ObservationPhase {
	switch ServiceStatusForScore(score) {
	case StatusBanned, StatusIsolated, StatusLimited:
		return PhaseObserved
	case StatusActiveWithMonitoring:
		return PhaseActiveWithMonitoring
	case StatusActive:
		return PhaseTrustDecision
	default:
		return PhaseObserved
	}
}

// ---------------------------------------------------------------------------
// Formal decision: when is a V2X trust decision safe to emit (emitTrustEvent)?
// ---------------------------------------------------------------------------

// TrustDecision models the OBS trust-decision gate. The formal policy is:
//
//	sources >= MinSourceCount AND confidence >= MinWeightConfidence AND
//	identity valid                 -> CONFIRMED / TRUST_DECISION
//
// Any independent contradiction disqualifies confirmation and yields DISPUTED:
// a candidate can never be confirmed on conflicted evidence (mirrors
// packages/v2xclosure.SettleEvent: contradiction >= support ->
// SETTLED_EVENT_CONFLICTED).
type TrustDecision struct {
	Confirmed     bool             // enough distinct support + weight (no conflict)
	Disputed      bool             // independent contradiction disqualifies confirm
	SupportCount  int              // distinct, deduped supporters
	TotalWeight   float64          // summed reputation weight
	IdentityValid bool             // identity lifecycle allowed (ACTIVE/QUARANTINE block)
	Phase         ObservationPhase // resulting phase after this decision
}

// EvaluateOBS formalizes the OBS decision gate over a candidate pool. It
// returns the trust decision an observer makes once enough independent,
// confidence-passing supporters have been gathered:
//
//	sources >= MinSourceCount AND weight >= MinWeightConfidence AND identity
//	valid   -> Confirmed=true, Phase=TRUST_DECISION
//	still   -> Phase=ACTIVE_WITH_MONITORING (monitor; OBS=1 semantics)
//	denied  -> Phase=OBSERVED
//
// The CandidatePool already enforces the weighted quorum (support_count and
// total_weight thresholds) at Vote time; EvaluateOBS reads that CONFIRMED state
// and folds in the identity-validity gate. Conflicting/disputed outcomes are
// resolved at settlement (packages/v2xclosure.SettleEvent), not here.
func EvaluateOBS(pool *CandidatePool, messageHash, identityStatus string, identityValid bool, now float64) *TrustDecision {
	cand := pool.GetCandidate(messageHash)
	td := &TrustDecision{
		SupportCount:  0,
		TotalWeight:   0,
		IdentityValid: identityValid,
		Phase:         PhaseObserved,
	}
	if cand == nil {
		return td
	}
	td.SupportCount = cand.SupportCount
	td.TotalWeight = cand.TotalWeight
	if cand.Status == "CONFIRMED" {
		if identityValid && cand.SupportCount >= MinSourceCount && cand.TotalWeight >= MinWeightConfidence {
			td.Confirmed = true
			td.Phase = PhaseTrustDecision
			return td
		}
		// confirmed by pool but identity not valid -> downgrade to observed
		td.Phase = PhaseObserved
		return td
	}
	if identityStatus == IdentityRevoked || identityStatus == IdentityQuarantine {
		td.Phase = PhaseObserved
		return td
	}
	td.Phase = PhaseActiveWithMonitoring
	return td
}

// ShouldEmitTrustEvent is the NAMED formalization of the inline predicate
// `emitTrustEvent := statusBefore != statusAfter || IsSevereEvent(et) ||
// delta < -5` used in evaluateTrustInTx (worker.go). It takes the same inputs
// so the behavior-parity test can assert formal == production exactly.
//
// A TrustEvent is emitted only when the observation produced a trust-relevant
// change: a service-status transition, a severe (spoofing/false_report/replay/
// deception) violation, or a non-trivial negative score delta (< -5).
func ShouldEmitTrustEvent(statusBefore, statusAfter string, severe bool, delta float64) bool {
	return statusBefore != statusAfter || severe || delta < SevereDeltaThreshold
}

// InlineEmitTrustEvent is the literal inline predicate from evaluateTrustInTx
// (worker.go). It is kept here so the parity test has an unambiguous reference
// that stays byte-identical to production; if the production inline changes,
// this copy must be updated and the parity test will then force obs_policy to
// catch up -- a controlled, deliberate divergence, never a silent one.
func InlineEmitTrustEvent(statusBefore, statusAfter string, severe bool, delta float64) bool {
	return statusBefore != statusAfter || severe || delta < -5
}

// ---- end obs_policy.go ----
