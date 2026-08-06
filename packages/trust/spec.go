package trust

import (
	"aegisdrive/canonical"
	"fmt"
	"sort"
)

// TrustEvaluationSpecification is a versioned, immutable evaluation policy.
// It defines how TrustEvents translate into a UnifiedTrustProfile without
// embedding any per-subject mutable state, so the same spec always evaluates
// the same event log identically (V-TRUST 确定性重算).
//
// All weights are non-negative fixed integers (no float). Severity weights give
// POSITIVE credit only up to a cap and NEGATIVE exposure for adverse events, so
// a single dimension cannot push the profile monotonically up (正向刷分 bounded)
// and colluding endorsements cannot inflate it with no upper bound (共谋背书).
type TrustEvaluationSpecification struct {
	// SpecVersion identifies the spec instance; evaluations reference it and
	// snapshots embed trust_profile_version_root (V-CANON / schema registry).
	SpecVersion uint32

	// SeverityActivityWeights maps a severity string to a bounded per-event
	// activity credit. Only used for benign/positive evidence events.
	SeverityActivityWeights map[string]uint32

	// SeverityExposureWeights maps a severity to adverse exposure added to the
	// subject's negative dimension for FINALIZED adverse TrustEvents.
	SeverityExposureWeights map[string]uint32

	// EvidenceHalflifeSeconds controls how older evidence decays in aggregate
	// recompute; determinism is preserved because decay is a pure function of
	// (occurred_at, now) and spec version.
	EvidenceHalflifeSeconds uint64

	// EndorseWeight is the credit granted per distinct strong endorsement seen
	// in a quorum window; capped by total endorsements any one actor chain can
	// add to prevent sybil/共谋 inflation.
	EndorseWeight uint32

	// MaxAdverseDistinctEpochs bounds how many adverse-epochs feed the negative
	// dimension so a single app/domain cannot saturate the profile.
	MaxAdverseDistinctEpochs uint32

	// NeutralEvaluationIntervalSeconds: subjects with no evaluation in this
	// window and no adverse history decay back toward LOW, but never to a
	// "trusted by default" state (cold start stays UNASSESSED).
	NeutralEvaluationIntervalSeconds uint64

	// HighRiskFreezeSeverity is the minimum severity that triggers a FREEZE
	// decision snapshot regardless of profile (critical event temporary freeze,
	// per V-TRUST 关键事件临时冻结).
	HighRiskFreezeSeverity string
}

// Valid severity strings per schemas/trust-event.schema.json.
var validSeverities = []string{"INFO", "LOW", "MEDIUM", "HIGH", "CRITICAL"}

func validSeverity(s string) bool {
	for _, v := range validSeverities {
		if v == s {
			return true
		}
	}
	return false
}

// Validate enforces that the spec is internally consistent and frozen-able.
func (s *TrustEvaluationSpecification) Validate() error {
	if len(s.SeverityActivityWeights) == 0 || len(s.SeverityExposureWeights) == 0 {
		return fmt.Errorf("trust: spec weights must be non-empty")
	}
	seen := map[string]bool{}
	for sev := range s.SeverityActivityWeights {
		if !validSeverity(sev) {
			return fmt.Errorf("trust: invalid severity %q for activity weights", sev)
		}
		seen[sev] = true
	}
	for sev := range s.SeverityExposureWeights {
		if !validSeverity(sev) {
			return fmt.Errorf("trust: invalid severity %q for exposure weights", sev)
		}
		seen[sev] = true
	}
	// Both maps must cover every severity (determinism: missing → treat as 0,
	// but we require explicit 0 to avoid silent omission).
	for _, sev := range validSeverities {
		if _, ok := s.SeverityActivityWeights[sev]; !ok {
			return fmt.Errorf("trust: severity %q missing from activity weights", sev)
		}
		if _, ok := s.SeverityExposureWeights[sev]; !ok {
			return fmt.Errorf("trust: severity %q missing from exposure weights", sev)
		}
	}
	if !validSeverity(s.HighRiskFreezeSeverity) {
		return fmt.Errorf("trust: invalid HighRiskFreezeSeverity %q", s.HighRiskFreezeSeverity)
	}
	if s.MaxAdverseDistinctEpochs == 0 {
		return fmt.Errorf("trust: MaxAdverseDistinctEpochs must be > 0")
	}
	return nil
}

// Canonical resolves the fixed ordering of severity keys used in derived-hash
// and snapshot inputs (keys sorted bytewise).
func (s *TrustEvaluationSpecification) CanonicalSeverities() []string {
	out := make([]string, 0, len(s.SeverityActivityWeights))
	for sev := range s.SeverityActivityWeights {
		out = append(out, sev)
	}
	sort.Strings(out)
	return out
}

// SeverityOrdinal maps severity to the canonical integer used by the schema
// registry encode (via canonical.CheckEnum). Returns the int and ok flag.
func SeverityOrdinal(sev string) (uint32, error) {
	return canonical.CheckEnum("severity", sev)
}

// GlobalTrustEvaluationSpecV1 is the frozen default evaluation specification
// (spec version 1). It must not be mutated after freeze. New policy lands as a
// NEW spec version plus a governance decision, never in-place (upgrades are
// governed; old snapshots remain verifiable against the old spec version).
func GlobalTrustEvaluationSpecV1() *TrustEvaluationSpecification {
	return &TrustEvaluationSpecification{
		SpecVersion: 1,
		// Activity is bounded per-event credit that never compounds without
		// distinct positive evidence. LOW evidence adds minimal credit; a mere
		// flood of LOW events cannot reach HIGH because it is capped at the
		// activity ceiling (see profile.go).
		SeverityActivityWeights: map[string]uint32{
			"INFO": 1, "LOW": 1, "MEDIUM": 2, "HIGH": 3, "CRITICAL": 0,
		},
		// Adverse exposure: CRITICAL adverse events are severe.
		SeverityExposureWeights: map[string]uint32{
			"INFO": 0, "LOW": 1, "MEDIUM": 4, "HIGH": 8, "CRITICAL": 16,
		},
		EvidenceHalflifeSeconds:          3600 * 24 * 14, // 14 days
		EndorseWeight:                    4,
		MaxAdverseDistinctEpochs:         4,
		NeutralEvaluationIntervalSeconds: 3600 * 24 * 30, // 30 days
		HighRiskFreezeSeverity:           "CRITICAL",
	}
}
