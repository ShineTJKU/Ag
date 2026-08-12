package v2x

// golden_oracle_test.go — RM2-12A FINAL_AUDIT_BLOCKED remediation:
// INDEPENDENT golden-oracle cross-validation over the hand-annotated golden
// vectors (tools/golden_vectors/generate_golden_vectors.py).
//
// Two independent verdicts are asserted per vector:
//   - oracle_state : the DeadReckoningOracle (independent algorithm,
//     motion-kinematics dimension)
//   - main_state   : the SyntheticProvider main evaluator (motion +
//     freshness + single-failure-domain dimensions)
//
// Where they intentionally diverge (S2/S3/S4 single-domain cap, STALE
// freshness) the golden vector's note records WHY; each side must still match
// ITS OWN expectation. The dataset is hand-annotated, not computed by the
// implementation (no circularity).

import (
	"context"
	"embed"
	"encoding/json"
	"testing"
	"time"
)

//go:embed testdata/golden_vectors.json
var goldenVectorsFS embed.FS

type goldenVector struct {
	ID           string `json:"id"`
	Scenario     string `json:"scenario"`
	Freshness    string `json:"freshness"`
	Provenance   []struct {
		SourceType      string `json:"source_type"`
		ProviderID      string `json:"provider_id"`
		TrustDomain     string `json:"trust_domain"`
		SensorRoot      string `json:"sensor_root"`
		CollectionPath  string `json:"collection_path"`
		DerivationRoot  string `json:"derivation_root"`
		AttestationState string `json:"attestation_state"`
		ObservedAt      string `json:"observed_at"`
		Freshness       string `json:"freshness"`
		Simulated       bool   `json:"simulated"`
	} `json:"provenance"`
	Points []struct {
		Timestamp string  `json:"timestamp"`
		Sec       int     `json:"sec"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		SpeedMPS  float64 `json:"speed_mps"`
		HeadingDeg float64 `json:"heading_deg"`
		YawRate   float64 `json:"yaw_rate_radps"`
	} `json:"points"`
	OracleState string `json:"oracle_state"`
	MainState   string `json:"main_state"`
	Note        string `json:"note"`
}

func loadGoldenVectors(t *testing.T) []goldenVector {
	t.Helper()
	b, err := goldenVectorsFS.ReadFile("testdata/golden_vectors.json")
	if err != nil {
		t.Fatalf("read golden vectors: %v", err)
	}
	var vs []goldenVector
	if err := json.Unmarshal(b, &vs); err != nil {
		t.Fatalf("unmarshal golden vectors: %v", err)
	}
	if len(vs) < 7 {
		t.Fatalf("expected >=7 golden vectors, got %d", len(vs))
	}
	return vs
}

func gvToObservation(v goldenVector) LocationObservation {
	prov := make([]SensorProvenance, 0, len(v.Provenance))
	for _, p := range v.Provenance {
		prov = append(prov, SensorProvenance{
			SourceType: p.SourceType, ProviderID: p.ProviderID, TrustDomain: p.TrustDomain,
			SensorRoot: p.SensorRoot, CollectionPath: p.CollectionPath, DerivationRoot: p.DerivationRoot,
			AttestationState: p.AttestationState, ObservedAt: p.ObservedAt,
			Freshness: p.Freshness, Simulated: p.Simulated,
		})
	}
	return LocationObservation{
		ObservationID: v.ID, SubjectID: "SUB-GOLDEN", PseudonymID: "P-GOLDEN",
		ProviderID: "golden", Timestamp: "2026-08-12T00:00:00Z",
		Latitude: v.Points[0].Latitude, Longitude: v.Points[0].Longitude,
		SpeedMPS: v.Points[0].SpeedMPS, HeadingDeg: v.Points[0].HeadingDeg,
		Freshness: v.Freshness, Provenance: prov,
	}
}

func gvToWindow(v goldenVector) []TrajectoryPoint {
	base := time.Date(2026, 8, 12, 10, 0, 0, 0, time.UTC)
	pts := make([]TrajectoryPoint, 0, len(v.Points))
	for _, p := range v.Points {
		pts = append(pts, TrajectoryPoint{
			Timestamp: base.Add(time.Duration(p.Sec) * time.Second),
			Latitude: p.Latitude, Longitude: p.Longitude,
			SpeedMPS: p.SpeedMPS, HeadingDeg: p.HeadingDeg, YawRateRadPS: p.YawRate,
		})
	}
	return pts
}

// TestGoldenOracle_IndependentCrossValidation — every golden vector must be
// matched by BOTH the independent oracle and the main evaluator against their
// own hand-annotated expectations.
func TestGoldenOracle_IndependentCrossValidation(t *testing.T) {
	vs := loadGoldenVectors(t)
	oracle := NewDeadReckoningOracle(DefaultGoldenOracleParams())
	ctx := context.Background()
	disagreements := 0
	for _, v := range vs {
		obs := gvToObservation(v)
		win := gvToWindow(v)

		ostate, _ := oracle.Evaluate(obs, win)
		if string(ostate) != v.OracleState {
			t.Errorf("[%s] oracle = %s, expected %s (note: %s)", v.ID, ostate, v.OracleState, v.Note)
		}
		main, err := NewSyntheticProvider("golden-main").Evaluate(ctx, obs, win, TrajectoryParams{})
		if err != nil {
			t.Errorf("[%s] main evaluate error: %v", v.ID, err)
			continue
		}
		if string(main.State) != v.MainState {
			t.Errorf("[%s] main = %s, expected %s (reasons %v; note: %s)",
				v.ID, main.State, v.MainState, main.Reasons, v.Note)
		}
		if v.OracleState != v.MainState {
			disagreements++
			t.Logf("[%s] intentional divergence oracle=%s main=%s (%s)", v.ID, v.OracleState, v.MainState, v.Note)
		}
	}
	// Cross-validation is meaningful only if at least the agreeing scenarios
	// exist AND the intentional divergences are recorded (S2/S3/S4/STALE).
	if disagreements < 3 {
		t.Fatalf("expected >=3 intentional divergences (S2/S3/S4/STALE), got %d", disagreements)
	}
	t.Logf("golden oracle cross-validation: %d vectors, %d intentional divergences", len(vs), disagreements)
}
