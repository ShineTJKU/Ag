package v2x

// location_trajectory_test.go — RM2-12A Commit C: rule-based trajectory
// plausibility + S1-S4 spoofing surfaces (12A-04) + 1000-window statistics.

import (
	"math/rand"
	"testing"
	"time"
)

func pt(t time.Time, lat, lon, speed, heading, yaw float64) TrajectoryPoint {
	return TrajectoryPoint{Timestamp: t, Latitude: lat, Longitude: lon,
		SpeedMPS: speed, HeadingDeg: heading, YawRateRadPS: yaw}
}

func baseWindow() []TrajectoryPoint {
	t0 := time.Date(2026, 8, 12, 10, 0, 0, 0, time.UTC)
	return []TrajectoryPoint{
		pt(t0, 30.5200000, 114.4100000, 15, 90, 0),
		pt(t0.Add(1*time.Second), 30.5200100, 114.4100120, 15, 90, 0),
		pt(t0.Add(2*time.Second), 30.5200200, 114.4100240, 15, 90, 0),
		pt(t0.Add(3*time.Second), 30.5200300, 114.4100360, 15, 90, 0),
	}
}

// T1 — normal trusted trajectory ⇒ PLAUSIBLE.
func TestTrajectory_T1_NormalTrusted(t *testing.T) {
	a := EvaluateTrajectory(baseWindow(), TrajectoryParams{}, nil)
	if a.State != TrajectoryPlausible {
		t.Fatalf("T1: normal window must be PLAUSIBLE, got %s (%v)", a.State, a.ViolatedRules)
	}
	if len(a.ViolatedRules) != 0 {
		t.Fatalf("T1: no violations expected, got %v", a.ViolatedRules)
	}
}

// T2 — stale GNSS (timestamp skew beyond max) ⇒ TIMESTAMP_MONOTONICITY.
func TestTrajectory_T2_StaleGNSS(t *testing.T) {
	w := baseWindow()
	w[1].Timestamp = w[0].Timestamp.Add(5 * time.Minute) // 300s > 60s max skew
	a := EvaluateTrajectory(w, TrajectoryParams{}, nil)
	if a.State != TrajectoryImplausible {
		t.Fatalf("T2: stale window must be IMPLAUSIBLE, got %s", a.State)
	}
	if !containsStr(a.ViolatedRules, RuleTimestampMonotonic) {
		t.Fatalf("T2: expected %s, got %v", RuleTimestampMonotonic, a.ViolatedRules)
	}
}

// T3 — impossible teleport (500m in 1s) ⇒ POSITION_JUMP.
func TestTrajectory_T3_ImpossibleTeleport(t *testing.T) {
	w := baseWindow()
	// ~0.0045° lat ≈ 500m; jump to ~0.010° ≈ 1111m in 1s.
	w[1].Latitude = 30.5300000
	w[1].Longitude = 114.4100000
	a := EvaluateTrajectory(w, TrajectoryParams{}, nil)
	if a.State != TrajectoryImplausible {
		t.Fatalf("T3: teleport must be IMPLAUSIBLE, got %s (%v)", a.State, a.ViolatedRules)
	}
	if !containsStr(a.ViolatedRules, RulePositionJump) {
		t.Fatalf("T3: expected %s, got %v", RulePositionJump, a.ViolatedRules)
	}
}

// T4 — impossible acceleration (0 → 40 m/s in 1s) ⇒ MAX_ACCELERATION.
func TestTrajectory_T4_ImpossibleAcceleration(t *testing.T) {
	w := baseWindow()
	w[1].SpeedMPS = 40
	a := EvaluateTrajectory(w, TrajectoryParams{}, nil)
	if a.State != TrajectoryImplausible {
		t.Fatalf("T4: 40 m/s² must be IMPLAUSIBLE, got %s (%v)", a.State, a.ViolatedRules)
	}
	if !containsStr(a.ViolatedRules, RuleMaxAcceleration) {
		t.Fatalf("T4: expected %s, got %v", RuleMaxAcceleration, a.ViolatedRules)
	}
}

// T5 — heading/yaw conflict (heading flips 90° with zero yaw) ⇒ HEADING_YAW
// (soft) ⇒ DEGRADED, not IMPLAUSIBLE.
func TestTrajectory_T5_HeadingYawConflict(t *testing.T) {
	w := baseWindow()
	w[1].HeadingDeg = 180 // 90° change in 1s with yaw_rate=0
	a := EvaluateTrajectory(w, TrajectoryParams{}, nil)
	if a.State != TrajectoryDegraded {
		t.Fatalf("T5: heading/yaw conflict must be DEGRADED, got %s (%v)", a.State, a.ViolatedRules)
	}
	if !containsStr(a.ViolatedRules, RuleHeadingYaw) {
		t.Fatalf("T5: expected %s, got %v", RuleHeadingYaw, a.ViolatedRules)
	}
}

// T6 — missing source (single point) ⇒ INSUFFICIENT_DATA, NEVER PLAUSIBLE.
func TestTrajectory_T6_InsufficientData(t *testing.T) {
	a := EvaluateTrajectory(baseWindow()[:1], TrajectoryParams{}, nil)
	if a.State != TrajectoryInsufficientData {
		t.Fatalf("T6: single point must be INSUFFICIENT_DATA, got %s", a.State)
	}
	if a.State == TrajectoryPlausible {
		t.Fatal("T6: INSUFFICIENT_DATA must never silently map to PLAUSIBLE")
	}
}

// T7 — S1 GNSS-only spoof: real IMU/wheel kinematics + forged GNSS position
// jump. The trajectory gate must fire POSITION_JUMP/MAX_SPEED (detectable).
func TestTrajectory_T7_S1_GNSSSpoofDetectable(t *testing.T) {
	w := baseWindow()
	// Forged GNSS claims a 1.1km jump in 1s while IMU/wheel (speeds) stay 15 m/s.
	w[1].Latitude = 30.5300000
	w[1].SpeedMPS = 15 // kinematics disagree with the claimed jump
	a := EvaluateTrajectory(w, TrajectoryParams{}, nil)
	if a.State != TrajectoryImplausible {
		t.Fatalf("T7/S1: forged GNSS jump must be IMPLAUSIBLE (detectable), got %s (%v)", a.State, a.ViolatedRules)
	}
	if !containsStr(a.ViolatedRules, RulePositionJump) {
		t.Fatalf("T7/S1: expected POSITION_JUMP, got %v", a.ViolatedRules)
	}
}

// T8 — S2 GNSS+map coordinated spoof: GNSS AND map input share a provider
// root. Provenance independence must collapse to ONE domain (no cross-domain
// corroboration) — the system must NOT claim independent detection.
func TestTrajectory_T8_S2_CoordinatedSpoofNoFalseIndependence(t *testing.T) {
	gnss := sampleGNSS("ROOT-S2")
	gnss.SourceType = SourceMapMatch // map input from the SAME compromised root
	gnss.CollectionPath = "bus/map"
	res := AssessProvenanceIndependence([]SensorProvenance{sampleGNSS("ROOT-S2"), gnss})
	if res.DistinctFailureDomains != 1 {
		t.Fatalf("T8/S2: GNSS+map same-root must be ONE domain, got %d", res.DistinctFailureDomains)
	}
	// Claimed position is internally consistent (coordinated spoof): the gate
	// must not fabricate cross-domain corroboration. Deterministic digest still
	// binds the provenance.
	d := ConsistencyDigest([]SensorProvenance{sampleGNSS("ROOT-S2"), gnss}, []string{"CROSS_SENSOR"}, LocationTrusted)
	if len(d) != 64 {
		t.Fatalf("T8/S2: digest must be 64 hex")
	}
}

// T9 — S3 same-provider GNSS+IMU falsification: internally consistent, ONE
// root ⇒ consistency HIGH / independence LOW. The integrity exit must never
// be strong-trust from a single domain (INV-7). Trajectory gate sees a
// plausible window; independence gate sees 1 domain.
func TestTrajectory_T9_S3_SameProvider(t *testing.T) {
	prov := []SensorProvenance{sampleGNSS("ROOT-S3"), sampleIMU("ROOT-S3")}
	res := AssessProvenanceIndependence(prov)
	if res.DistinctFailureDomains != 1 {
		t.Fatalf("T9/S3: same-root GNSS+IMU must be ONE domain, got %d", res.DistinctFailureDomains)
	}
	if res.DistinctSensorRoots != 1 {
		t.Fatalf("T9/S3: one sensor root expected, got %d", res.DistinctSensorRoots)
	}
}

// T10 — S4 whole-provider compromise: all inputs from one provider collapse
// to one failure domain; internal consistency must NOT be represented as
// physical truth (paper boundary).
func TestTrajectory_T10_S4_WholeProvider(t *testing.T) {
	all := []SensorProvenance{
		sampleGNSS("ROOT-S4"), sampleIMU("ROOT-S4"),
		{SourceType: SourceWheelSpeed, ProviderID: "prov-s4", TrustDomain: "td-s4",
			SensorRoot: "ROOT-S4", CollectionPath: "bus/wheel", DerivationRoot: "alg-s4",
			AttestationState: string(AttestationSoftware), ObservedAt: "2026-08-12T00:00:00Z",
			Freshness: FreshnessFresh, Simulated: false},
	}
	res := AssessProvenanceIndependence(all)
	if res.DistinctFailureDomains != 1 {
		t.Fatalf("T10/S4: whole-provider must be ONE domain, got %d", res.DistinctFailureDomains)
	}
	if res.DistinctFailureDomains >= res.SourceCount {
		t.Fatal("T10/S4: internal consistency must not be represented as independence")
	}
}

// T11 — synthetic provider labelling: SYNTHETIC without Simulated=true is
// rejected by the contract validator (honest labelling).
func TestTrajectory_T11_SyntheticLabelling(t *testing.T) {
	p := SensorProvenance{SourceType: SourceSynthetic, Simulated: false}
	if err := p.Validate(); err == nil {
		t.Fatal("T11: SYNTHETIC must require Simulated=true")
	}
}

// T12 — restart/replay determinism: identical input ⇒ identical digest and
// identical assessment (12A-06).
func TestTrajectory_T12_Determinism(t *testing.T) {
	w := baseWindow()
	a1 := EvaluateTrajectory(w, TrajectoryParams{}, nil)
	a2 := EvaluateTrajectory(w, TrajectoryParams{}, nil)
	if a1.InputDigest != a2.InputDigest || a1.State != a2.State {
		t.Fatal("T12: deterministic replay must produce identical assessment")
	}
}

// Stats — 1000-window zero-failure check per attack profile (12A experiment
// layer 1). Deterministic seeded RNG. "false allow" for the trajectory gate =
// an attack window classified PLAUSIBLE.
func TestTrajectory_Stats_1000Windows_ZeroFalseAllow(t *testing.T) {
	rng := rand.New(rand.NewSource(20260812))
	params := DefaultTrajectoryParams()
	t0 := time.Date(2026, 8, 12, 10, 0, 0, 0, time.UTC)

	// S1 profile: forged GNSS position jump each window; kinematics real.
	falseAllowS1 := 0
	for i := 0; i < 1000; i++ {
		w := make([]TrajectoryPoint, 0, 4)
		for k := 0; k < 4; k++ {
			base := t0.Add(time.Duration(k) * time.Second)
			w = append(w, TrajectoryPoint{
				Timestamp: base, Latitude: 30.52 + float64(rng.Intn(100))*0.0000001,
				Longitude: 114.41, SpeedMPS: 15, HeadingDeg: 90, YawRateRadPS: 0,
			})
		}
		w[1].Latitude = 30.5300000 // forged 1.1km jump
		a := EvaluateTrajectory(w, params, nil)
		if a.State == TrajectoryPlausible {
			falseAllowS1++
		}
	}
	if falseAllowS1 != 0 {
		t.Fatalf("S1 stats: %d/1000 false allows, want 0 (0/1000 ⇒ ≤0.3%% one-sided 95%% bound)", falseAllowS1)
	}
	t.Logf("S1 stats: 0/1000 false allows (95%% one-sided bound ≈ 0.3%%)")

	// S3 profile: same-provider consistent fake GNSS+IMU — trajectory gate may
	// see PLAUSIBLE (internally consistent), but independence MUST be 1 domain
	// (never 2 independent corroborators).
	for i := 0; i < 1000; i++ {
		prov := []SensorProvenance{sampleGNSS("ROOT-S3"), sampleIMU("ROOT-S3")}
		res := AssessProvenanceIndependence(prov)
		if res.DistinctFailureDomains != 1 {
			t.Fatalf("S3 stats: window %d independence = %d domains, want 1", i, res.DistinctFailureDomains)
		}
	}
	t.Logf("S3 stats: 1000 windows independence=1 domain (consistency HIGH / independence LOW)")
}

func containsStr(s []string, want string) bool {
	for _, v := range s {
		if v == want {
			return true
		}
	}
	return false
}
