package v2x

// location_integrity.go — RM2-12A Commit D: LocationIntegrityProvider +
// evaluator + hard gates (FR-1/16, INV-3/7) + trust-factor recording.
//
// Main chain (12A frozen):
//
//	Raw Observation → Sensor Provenance → Freshness/Quality →
//	Cross-sensor Consistency → Trajectory Plausibility →
//	LocationIntegrityState → Risk Class → 12C consumer
//
// The integrity GATE is a pure decision helper (no DB, no message-plane
// changes): UNTRUSTED ⇒ weight 0 (INV-3); SUSPECT ⇒ auxiliary weight only;
// DEGRADED ⇒ reduced weight for R1, broadcast-but-NOT-quorum for R2 (INV-7:
// "allowed to report ≠ allowed to influence global fact"). The raw sample
// VALUES never enter any digest or outbound structure (privacy NFR).

import (
	"context"
	"database/sql"
	"fmt"
)

// LocationIntegrityProvider is the provider boundary (12A: Provider interface;
// SYNTHETIC provider for simulation). A production provider would consume
// real GNSS/IMU/wheel/yaw/map inputs; the SYNTHETIC provider evaluates from
// the supplied observation contract + provenance and labels every output
// SIMULATED/SYNTHETIC.
type LocationIntegrityProvider interface {
	// Evaluate produces the normalized integrity state for one observation.
	Evaluate(ctx context.Context, obs LocationObservation, window []TrajectoryPoint, params TrajectoryParams) (LocationIntegrityAssessment, error)
}

// LocationIntegrityAssessment is the evaluator output (FR-1/2/3/15).
type LocationIntegrityAssessment struct {
	State                 LocationIntegrityState `json:"state"`
	Trajectory            TrajectoryState        `json:"trajectory_state"`
	RiskClass             EventRiskClass         `json:"risk_class"`
	SensorConsistencyDigest string              `json:"sensor_consistency_digest"`
	TrajectoryDigest      string                 `json:"trajectory_digest"`
	DistinctFailureDomains int                  `json:"distinct_failure_domains"`
	Reasons               []string               `json:"reasons,omitempty"`
	Simulated             bool                   `json:"simulated"` // honest labelling: true for SYNTHETIC provider
}

// SyntheticProvider is the SIMULATED/SYNTHETIC LocationIntegrityProvider
// (12A-04). It is deterministic and uses only the observation contract —
// it never fabricates real sensor inputs.
type SyntheticProvider struct {
	ProviderID string
}

var _ LocationIntegrityProvider = (*SyntheticProvider)(nil)

// NewSyntheticProvider returns the labelled simulation provider.
func NewSyntheticProvider(providerID string) *SyntheticProvider {
	return &SyntheticProvider{ProviderID: providerID}
}

// Evaluate implements LocationIntegrityProvider.
func (s *SyntheticProvider) Evaluate(_ context.Context, obs LocationObservation, window []TrajectoryPoint, params TrajectoryParams) (LocationIntegrityAssessment, error) {
	out := LocationIntegrityAssessment{
		State:        LocationTrusted,
		Trajectory:   TrajectoryInsufficientData,
		RiskClass:    EventRiskR1Normal,
		Simulated:    true, // SYNTHETIC provider: honest labelling
	}

	// Freshness (FR-1): expired input cannot be TRUSTED.
	switch obs.Freshness {
	case FreshnessExpired:
		out.State = LocationUntrusted
		out.Reasons = append(out.Reasons, "FRESHNESS_EXPIRED")
	case FreshnessStale:
		if out.State == LocationTrusted {
			out.State = LocationDegraded
		}
		out.Reasons = append(out.Reasons, "FRESHNESS_STALE")
	}

	// Cross-sensor consistency + independence (FR-15 / INV-7, S3-S4):
	// internally consistent values from ONE failure domain cannot raise trust.
	prov := make([]SensorProvenance, 0, len(obs.Provenance))
	for _, p := range obs.Provenance {
		if err := p.Validate(); err != nil {
			return out, fmt.Errorf("synthetic provider: invalid provenance: %w", err)
		}
		prov = append(prov, p)
	}
	indep := AssessProvenanceIndependence(prov)
	out.DistinctFailureDomains = indep.DistinctFailureDomains
	rules := []string{"CROSS_SENSOR", "TRAJECTORY"}
	out.SensorConsistencyDigest = ConsistencyDigest(prov, rules, out.State)

	// Trajectory plausibility (FR-3).
	traj := EvaluateTrajectory(window, params, nil)
	out.Trajectory = traj.State
	out.TrajectoryDigest = traj.InputDigest

	if traj.State == TrajectoryImplausible {
		// Physically impossible motion ⇒ strong invariant violated.
		out.State = LocationUntrusted
		out.Reasons = append(out.Reasons, "TRAJECTORY_IMPLAUSIBLE")
	} else if traj.State == TrajectoryInsufficientData {
		// Not enough data is NOT a vote of confidence.
		if out.State == LocationTrusted {
			out.State = LocationDegraded
		}
		out.Reasons = append(out.Reasons, "TRAJECTORY_INSUFFICIENT")
	} else if traj.State == TrajectoryDegraded {
		if out.State == LocationTrusted {
			out.State = LocationDegraded
		}
		out.Reasons = append(out.Reasons, "TRAJECTORY_DEGRADED")
	}

	// S3/S4 cap: a single failure domain (all same root) can never be
	// TRUSTED — internal consistency cannot prove physical truth.
	if indep.DistinctFailureDomains <= 1 && len(prov) > 1 {
		if out.State == LocationTrusted {
			out.State = LocationSuspect
		} else if out.State == LocationDegraded {
			out.State = LocationSuspect
		}
		out.Reasons = append(out.Reasons, "SINGLE_FAILURE_DOMAIN_CAP")
	} else if indep.DistinctFailureDomains == 0 && len(prov) == 0 {
		if out.State == LocationTrusted {
			out.State = LocationDegraded
		}
		out.Reasons = append(out.Reasons, "NO_PROVENANCE")
	}

	return out, nil
}

// IntegrityGateOutcome is the L2/L3 gate decision for one source (INV-3/7).
type IntegrityGateOutcome struct {
	State        LocationIntegrityState
	RiskClass    EventRiskClass
	WeightFactor float64 // 0 = DO_NOT_COUNT; <1 = reduced/auxiliary
	Countable    bool    // may this source participate in a quorum?
	Reason       string
}

// ApplyIntegrityGate is the PURE hard gate (12A-05): it maps an integrity
// state + risk class to a weight factor and quorum eligibility. It is
// deterministic and testable without a DB.
//
//	UNTRUSTED            ⇒ weight 0, not countable (INV-3)
//	SUSPECT              ⇒ auxiliary only (0.25), countable=false for R2
//	DEGRADED + R1        ⇒ reduced (0.5), countable
//	DEGRADED + R2        ⇒ reduced (0.5) for broadcast, NOT quorum (INV-7)
//	TRUSTED              ⇒ full weight, countable
func ApplyIntegrityGate(state LocationIntegrityState, risk EventRiskClass) IntegrityGateOutcome {
	switch state {
	case LocationUntrusted:
		return IntegrityGateOutcome{State: state, RiskClass: risk, WeightFactor: 0, Countable: false, Reason: "INV3_UNTRUSTED_DO_NOT_COUNT"}
	case LocationSuspect:
		// "仅辅助权重"（frozen）：SUSPECT contributes auxiliary weight only
		// and can never independently count toward a quorum — for R1 it can
		// participate as auxiliary evidence, for R2 it is broadcast-only.
		return IntegrityGateOutcome{State: state, RiskClass: risk, WeightFactor: 0.25, Countable: false, Reason: "SUSPECT_AUXILIARY_ONLY"}
	case LocationDegraded:
		if risk == EventRiskR2HighImpact {
			return IntegrityGateOutcome{State: state, RiskClass: risk, WeightFactor: 0.5, Countable: false, Reason: "INV7_R2_DEGRADED_NOT_QUORUM"}
		}
		return IntegrityGateOutcome{State: state, RiskClass: risk, WeightFactor: 0.5, Countable: true, Reason: "R1_DEGRADED_REDUCED"}
	default: // TRUSTED
		return IntegrityGateOutcome{State: state, RiskClass: risk, WeightFactor: 1.0, Countable: true, Reason: "TRUSTED_FULL"}
	}
}

// RecordTrustFactor persists one Hard Gate / Soft Evidence factor row to
// v2x_trust_factors (FR-7; consumed by 12C). Idempotent per
// (entity, factor_type, computed_at) via the unique key.
func RecordTrustFactor(ctx context.Context, db *sql.DB, entityID, factorType, factorValue string, factorScore float64, evidenceRef string) error {
	if db == nil {
		return fmt.Errorf("location integrity: nil db")
	}
	_, err := db.ExecContext(ctx, `
INSERT INTO v2x_trust_factors (entity_id, factor_type, factor_value, factor_score, computed_at, evidence_ref)
VALUES (?, ?, ?, ?, NOW(), ?)
ON DUPLICATE KEY UPDATE factor_value = VALUES(factor_value), factor_score = VALUES(factor_score)`,
		entityID, factorType, factorValue, factorScore, nullableString(evidenceRef))
	if err != nil {
		return fmt.Errorf("location integrity: record factor: %w", err)
	}
	return nil
}
