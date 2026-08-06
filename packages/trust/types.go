// Package trust implements the public Trust deterministic governance core for
// AegisTrust V2.4 (04 §WP3 / 06 V-TRUST). It is the OFF-CHAIN authoritative
// engine for:
//
//   - TrustEvent                 aggregated, FINALIZED-only scoring, idempotent dedup
//   - TrustEvaluationSpecification  versioned evaluation parameters
//   - UnifiedTrustProfile        multi-dimensional per-subject state (NOT a single
//     universal score that any dimension can game)
//   - DomainTrustView            read-only derived per-domain view with scope propagation
//   - TrustDecisionSnapshot      frozen allowness for a high-risk operation
//   - Restriction / Recovery     restricted subjects recover only via Remediation
//
// Determinism guarantee: Recompute(subject) applied to the same ordered event
// log yields byte-identical UnifiedTrustProfile and TrustDecisionSnapshots.
// The blockchain anchors TrustDecisionSnapshot hashes (see contracts
// TrustAnchoringRegistry) but is NOT an authentication substitute: verification
// happens here; the chain only vouches finality/immutability of the snapshot.
package trust

// Decision enum mirrors schemas/trust-decision-snapshot.schema.json `decision`.
type Decision string

const (
	DecisionAllow              Decision = "ALLOW"
	DecisionAllowWithLimits    Decision = "ALLOW_WITH_LIMITS"
	DecisionRequireStepUp      Decision = "REQUIRE_STEP_UP"
	DecisionRequireMultiDomain Decision = "REQUIRE_MULTI_DOMAIN_APPROVAL"
	DecisionDeny               Decision = "DENY"
	DecisionFreeze             Decision = "FREEZE"
)

// Restriction policy status for a trust subject.
type RestrictionState string

const (
	RestrictionNone       RestrictionState = "NONE"
	RestrictionRestricted RestrictionState = "RESTRICTED"
	RestrictionProbation  RestrictionState = "PROBATION"
	RestrictionRevoked    RestrictionState = "REVOKED" // terminal; not overrideable
)

// Risk level is a bounded 0..255 contextual risk for TrustDecisionSnapshot.
type RiskLevel uint8

// TrustLevel is a bounded categorical trust assessment. The design deliberately
// does NOT collapse to a single float/u64 "universal score" that a single
// malicious dimension could push to an extreme (V-TRUST 共谋背书 / 正向刷分).
type TrustLevel string

const (
	TrustLevelUnassessed TrustLevel = "UNASSESSED" // cold start: restricted
	TrustLevelLow        TrustLevel = "LOW"
	TrustLevelMedium     TrustLevel = "MEDIUM"
	TrustLevelHigh       TrustLevel = "HIGH"
)

// All valid decisions, used for round-trip validation.
var allDecisions = []Decision{
	DecisionAllow, DecisionAllowWithLimits, DecisionRequireStepUp,
	DecisionRequireMultiDomain, DecisionDeny, DecisionFreeze,
}

// validDecision reports whether d is a member of the frozen decision enum.
func validDecision(d Decision) bool {
	for _, v := range allDecisions {
		if v == d {
			return true
		}
	}
	return false
}
