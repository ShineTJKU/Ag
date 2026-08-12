package v2x

// location_trajectory.go — RM2-12A Commit C: deterministic, rule-based
// Trajectory Plausibility gate (FR-3 / 12A-03).
//
// Design constraints:
//   - DETERMINISTIC and reproducible: same window ⇒ same assessment (12A-06 T12).
//   - EXPLAINABLE: output carries violated_rules[] — never a black-box score.
//   - INSUFFICIENT_DATA must NEVER be silently mapped to PLAUSIBLE.
//   - S1-S4 profiles (location_attack_profiles_test.go) assert the four
//     spoofing surfaces.
//
// A window is a time-ordered sequence of kinematic samples P(t-n)..P(t):
//   - Δdistance/Δtime vs maximum plausible speed
//   - Δspeed/Δtime vs maximum plausible acceleration/deceleration
//   - heading change vs yaw-rate integration
//   - absolute position jump (teleport)
//   - timestamp monotonicity
//   - map/road-bound constraint (road polygon containment when provided)

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"time"
)

// Rule identifiers — frozen vocabulary, carried in TrajectoryAssessment.
const (
	RuleMaxSpeed          = "MAX_SPEED"
	RuleMaxAcceleration   = "MAX_ACCELERATION"
	RuleHeadingYaw        = "HEADING_YAW"
	RulePositionJump      = "POSITION_JUMP"
	RuleTimestampMonotonic = "TIMESTAMP_MONOTONICITY"
	RuleMapBound          = "MAP_BOUND"
)

// TrajectoryPoint is one kinematic sample in the window.
type TrajectoryPoint struct {
	Timestamp    time.Time
	Latitude     float64
	Longitude    float64
	SpeedMPS     float64
	HeadingDeg   float64
	YawRateRadPS float64
	AccelerationMPS2 float64
}

// TrajectoryParams are the frozen plausibility thresholds (12A-03 minimal
// rule set). Zero values fall back to the defaults.
type TrajectoryParams struct {
	MaxSpeedMPS          float64 // default 80 (≈288 km/h)
	MaxAccelMPS2         float64 // default 12
	MaxYawRateRadPS      float64 // default 1.5
	MaxJumpMeters        float64 // default 500 (1-second teleport bound)
	MaxTimestampSkewSec  float64 // default 60
}

// DefaultTrajectoryParams returns the frozen defaults.
func DefaultTrajectoryParams() TrajectoryParams {
	return TrajectoryParams{
		MaxSpeedMPS:     80,
		MaxAccelMPS2:    12,
		MaxYawRateRadPS: 1.5,
		MaxJumpMeters:   500,
		MaxTimestampSkewSec: 60,
	}
}

// EvaluateTrajectory runs the deterministic rule set over a time-ordered
// window. Fewer than 2 points ⇒ INSUFFICIENT_DATA (never PLAUSIBLE).
func EvaluateTrajectory(pts []TrajectoryPoint, params TrajectoryParams, mapBounds [][2]float64) TrajectoryAssessment {
	if params == (TrajectoryParams{}) {
		params = DefaultTrajectoryParams()
	}
	assess := TrajectoryAssessment{State: TrajectoryPlausible}
	if len(pts) < 2 {
		assess.State = TrajectoryInsufficientData
		assess.InputDigest = trajectoryInputDigest(pts)
		return assess
	}

	// Timestamp monotonicity (strictly increasing).
	for i := 1; i < len(pts); i++ {
		dt := pts[i].Timestamp.Sub(pts[i-1].Timestamp).Seconds()
		if dt <= 0 || dt > params.MaxTimestampSkewSec {
			assess.ViolatedRules = append(assess.ViolatedRules, RuleTimestampMonotonic)
			break
		}
	}

	// Per-segment kinematic checks.
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		dt := b.Timestamp.Sub(a.Timestamp).Seconds()
		if dt <= 0 {
			continue // already flagged by monotonicity
		}
		// MAX_SPEED: Δdistance/Δt must not exceed plausible speed.
		dist := haversineMeters(a.Latitude, a.Longitude, b.Latitude, b.Longitude)
		segSpeed := dist / dt
		if segSpeed > params.MaxSpeedMPS {
			assess.ViolatedRules = append(assess.ViolatedRules, RuleMaxSpeed)
		}
		// MAX_ACCELERATION: Δspeed/Δt.
		segAccel := math.Abs(b.SpeedMPS-a.SpeedMPS) / dt
		if segAccel > params.MaxAccelMPS2 {
			assess.ViolatedRules = append(assess.ViolatedRules, RuleMaxAcceleration)
		}
		// POSITION_JUMP: instantaneous teleport (regardless of claimed speed).
		if dist > params.MaxJumpMeters {
			assess.ViolatedRules = append(assess.ViolatedRules, RulePositionJump)
		}
		// HEADING_YAW: heading change must be consistent with yaw-rate
		// integration (allow ±10° slack).
		headingDelta := math.Abs(normalizeDeg(b.HeadingDeg - a.HeadingDeg))
		yawExpected := math.Abs(b.YawRateRadPS) * 180.0 / math.Pi * dt
		if headingDelta > yawExpected+10.0 {
			assess.ViolatedRules = append(assess.ViolatedRules, RuleHeadingYaw)
		}
	}

	// MAP_BOUND: any point outside the provided road polygon is implausible.
	if len(mapBounds) >= 3 {
		for _, p := range pts {
			if !pointInPolygon(p.Latitude, p.Longitude, mapBounds) {
				assess.ViolatedRules = append(assess.ViolatedRules, RuleMapBound)
				break
			}
		}
	}

	// Classify: implausible if any HARD kinematic rule broke; degraded if only
	// soft inconsistency; plausible otherwise.
	hard := map[string]bool{
		RulePositionJump: true, RuleMaxSpeed: true, RuleMaxAcceleration: true,
		RuleTimestampMonotonic: true,
	}
	implausible := false
	softOnly := true
	for _, r := range assess.ViolatedRules {
		if hard[r] {
			implausible = true
		}
		if r != RuleHeadingYaw && r != RuleMapBound {
			softOnly = false
		}
	}
	switch {
	case implausible:
		assess.State = TrajectoryImplausible
	case len(assess.ViolatedRules) > 0 && softOnly:
		assess.State = TrajectoryDegraded
	default:
		assess.State = TrajectoryPlausible
	}
	assess.Confidence = confidenceFor(len(pts), len(assess.ViolatedRules))
	assess.Uncertainty = math.Min(100, float64(len(assess.ViolatedRules))*10)
	assess.WindowStart = pts[0].Timestamp.UTC().Format(time.RFC3339)
	assess.WindowEnd = pts[len(pts)-1].Timestamp.UTC().Format(time.RFC3339)
	assess.InputDigest = trajectoryInputDigest(pts)
	return assess
}

// trajectoryInputDigest commits to the exact window inputs (deterministic,
// reproducible; never raw outbound).
func trajectoryInputDigest(pts []TrajectoryPoint) string {
	h := sha256.New()
	h.Write([]byte("aegisdrive-v2x-trajectory-v1\x00"))
	// Canonical order: already time-ordered; sort copy for safety.
	sorted := append([]TrajectoryPoint(nil), pts...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Timestamp.Before(sorted[j].Timestamp) })
	for _, p := range sorted {
		fmt.Fprintf(h, "%d|%.7f|%.7f|%.3f|%.3f|%.5f|%.3f|",
			p.Timestamp.UnixNano(), p.Latitude, p.Longitude,
			p.SpeedMPS, p.HeadingDeg, p.YawRateRadPS, p.AccelerationMPS2)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func haversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const r = 6371000.0
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	dphi := (lat2 - lat1) * math.Pi / 180
	dlam := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dphi/2)*math.Sin(dphi/2) +
		math.Cos(phi1)*math.Cos(phi2)*math.Sin(dlam/2)*math.Sin(dlam/2)
	return 2 * r * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func normalizeDeg(d float64) float64 {
	for d > 180 {
		d -= 360
	}
	for d < -180 {
		d += 360
	}
	return d
}

// pointInPolygon uses the ray-casting algorithm on a [lat, lon] ring.
func pointInPolygon(lat, lon float64, poly [][2]float64) bool {
	inside := false
	n := len(poly)
	j := n - 1
	for i := 0; i < n; i++ {
		pi, pj := poly[i], poly[j]
		if (pi[0] > lat) != (pj[0] > lat) &&
			lon < (pj[1]-pi[1])*(lat-pi[0])/(pj[0]-pi[0])+pi[1] {
			inside = !inside
		}
		j = i
	}
	return inside
}

func confidenceFor(points, violations int) float64 {
	if points < 2 {
		return 0
	}
	c := 1.0 - float64(violations)*0.25
	if c < 0 {
		return 0
	}
	return c
}
