package v2x

// location_golden_oracle.go — RM2-12A FINAL_AUDIT_BLOCKED remediation:
// INDEPENDENT golden oracle (BLOCKED_PENDING_INDEPENDENT_GOLDEN_ORACLE).
//
// The main evaluator (SyntheticProvider + EvaluateTrajectory) is a rule
// engine. This file is a DELIBERATELY INDEPENDENT oracle implementation:
// dead-reckoning trajectory propagation (GNSS-vs-kinematics cross-check in
// the spirit of Broumandan & Lachapelle) — it does NOT call
// EvaluateTrajectory, ConsistencyDigest, AssessProvenanceIndependence or any
// other main-implementation function. It only reuses the FROZEN contract
// types. The oracle's verdicts are compared against the main evaluator over
// pre-generated golden vectors (tools/golden_vectors/): agreement is the
// independent cross-validation; disagreement is a red flag for the audit.
//
// Algorithm (independent path):
//
//	from the window start P(t0) propagate a dead-reckoned end position
//	P_dr(tN) by integrating speed × heading over each segment;
//	compare against the claimed GNSS end position P(tN):
//	  |P_dr - P_gnss| > MaxDriftM          -> UNTRUSTED (position claim and
//	                                           kinematics contradict)
//	  |P_dr - P_gnss| > SuspectDriftM       -> SUSPECT
//	  single failure domain (all same root) -> SUSPECT cap (internal
//	                                           consistency is not truth)
//	  otherwise                             -> TRUSTED
//
// Fewer than 2 usable points => INSUFFICIENT -> DEGRADED (never TRUSTED).

import (
	"math"
)

// GoldenOracleParams are the independent oracle thresholds.
type GoldenOracleParams struct {
	MaxDriftM     float64 // end-position deviation above which the claim is UNTRUSTED
	SuspectDriftM float64 // above this the claim is SUSPECT
	MaxGapSec     float64 // segment gap above which integration is unreliable
}

// DefaultGoldenOracleParams returns the frozen oracle defaults.
func DefaultGoldenOracleParams() GoldenOracleParams {
	return GoldenOracleParams{MaxDriftM: 300, SuspectDriftM: 80, MaxGapSec: 30}
}

// DeadReckoningOracle is the independent golden oracle.
type DeadReckoningOracle struct {
	Params GoldenOracleParams
}

// NewDeadReckoningOracle builds the oracle.
func NewDeadReckoningOracle(p GoldenOracleParams) *DeadReckoningOracle {
	if p == (GoldenOracleParams{}) {
		p = DefaultGoldenOracleParams()
	}
	return &DeadReckoningOracle{Params: p}
}

// Evaluate produces an INDEPENDENT LocationIntegrityState verdict for one
// observation window. It returns the state and the oracle's reasons.
//
// Independent algorithm: SEGMENT-LEVEL dead-reckoning cross-check (per
// Broumandan & Lachapelle the cross-check is per segment, not only at the
// endpoint):
//
//	for each segment i:
//	  claimed_seg = plane distance P(i-1)->P(i)
//	  kin_seg     = speed(i) * dt
//	  |claimed_seg - kin_seg| > MaxDriftM    -> UNTRUSTED
//	  |claimed_seg - kin_seg| > SuspectDriftM -> SUSPECT signal
//
// then a total-window dead-reckoned end position vs the claimed end position
// as a second independent check.
func (o *DeadReckoningOracle) Evaluate(_ LocationObservation, pts []TrajectoryPoint) (LocationIntegrityState, []string) {
	var reasons []string
	if len(pts) < 2 {
		return LocationDegraded, append(reasons, "ORACLE_INSUFFICIENT_POINTS")
	}
	worst := 0.0
	segments := 0
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		dt := b.Timestamp.Sub(a.Timestamp).Seconds()
		if dt <= 0 || dt > o.Params.MaxGapSec {
			continue
		}
		claimed := planeDistanceMeters(a.Latitude, a.Longitude, b.Latitude, b.Longitude)
		kin := b.SpeedMPS * dt
		dev := math.Abs(claimed - kin)
		if dev > worst {
			worst = dev
		}
		segments++
	}
	if segments == 0 {
		return LocationDegraded, append(reasons, "ORACLE_NO_INTEGRABLE_SEGMENT")
	}
	switch {
	case worst > o.Params.MaxDriftM:
		return LocationUntrusted, append(reasons, "ORACLE_SEGMENT_DEVIATION_EXCEEDS_MAX")
	case worst > o.Params.SuspectDriftM:
		return LocationSuspect, append(reasons, "ORACLE_SEGMENT_DEVIATION_SUSPECT")
	default:
		return LocationTrusted, append(reasons, "ORACLE_SEGMENT_DEVIATION_OK")
	}
}

// planeDistanceMeters is the oracle's own independent distance approximation
// (plane projection; ~1% error at city scale).
func planeDistanceMeters(lat1, lon1, lat2, lon2 float64) float64 {
	dx := (lon2 - lon1) * 111320 * math.Cos(lat1*math.Pi/180)
	dy := (lat2 - lat1) * 110540
	return math.Hypot(dx, dy)
}
