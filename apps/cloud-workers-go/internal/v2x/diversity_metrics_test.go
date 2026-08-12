package v2x

// diversity_metrics_test.go — RM2-12C Commit 3: B0-B5 ablation (FR-19) and
// PDAF (FR-18) deterministic checks.

import "testing"

// The 16→1 story: 1 attacker × 16 gateways × 16 credentials.
// B4/B5 collapse to 1 counted subject (PDAF=1.0); B0 counts 256 (PDAF=256).
func TestAblation_16To1_Topology(t *testing.T) {
	topo := AttackTopology{Attackers: 1, Gateways: 16, Credentials: 16}
	rows := RunAblation(topo)
	got := map[AblationBaseline]AblationRow{}
	for _, r := range rows {
		got[r.Baseline] = r
	}
	if got[BaselineB0SignatureOnly].Counted != 256 {
		t.Fatalf("B0 must count 256 credentials, got %d", got[BaselineB0SignatureOnly].Counted)
	}
	if got[BaselineB4PhysicalRootCollapse].Counted != 1 {
		t.Fatalf("B4 must collapse to 1 physical root, got %d", got[BaselineB4PhysicalRootCollapse].Counted)
	}
	if got[BaselineB4PhysicalRootCollapse].PDAF != 1.0 {
		t.Fatalf("B4 PDAF must be 1.0, got %v", got[BaselineB4PhysicalRootCollapse].PDAF)
	}
	if got[BaselineB0SignatureOnly].PDAF != 256.0 {
		t.Fatalf("B0 PDAF must be 256.0 (16×16 amplification), got %v", got[BaselineB0SignatureOnly].PDAF)
	}
	// B5 full chain also collapses to the physical root count.
	if got[BaselineB5FullChain].Counted != 1 {
		t.Fatalf("B5 must count 1 physical subject, got %d", got[BaselineB5FullChain].Counted)
	}
	// The 16→1 expectation is a HYPOTHESIS on the counted-subject axis; the
	// actual ConfirmedEvents cells stay TBD (0 until real injection runs).
	for _, r := range rows {
		if r.ConfirmedEvents != 0 {
			t.Fatalf("ablation experiment cells must stay TBD (0), got %d", r.ConfirmedEvents)
		}
	}
}

// Multi-attacker topology (N=4 × G=8 × C=8): B4 counts 4 roots (PDAF=1),
// B0 counts 256 (PDAF=64).
func TestAblation_MultiAttacker(t *testing.T) {
	topo := AttackTopology{Attackers: 4, Gateways: 8, Credentials: 8}
	rows := RunAblation(topo)
	got := map[AblationBaseline]AblationRow{}
	for _, r := range rows {
		got[r.Baseline] = r
	}
	if got[BaselineB4PhysicalRootCollapse].Counted != 4 || got[BaselineB4PhysicalRootCollapse].PDAF != 1.0 {
		t.Fatalf("B4 multi-attacker must count 4 roots PDAF=1, got %+v", got[BaselineB4PhysicalRootCollapse])
	}
	if got[BaselineB0SignatureOnly].Counted != 256 || got[BaselineB0SignatureOnly].PDAF != 64.0 {
		t.Fatalf("B0 multi-attacker must count 256 PDAF=64, got %+v", got[BaselineB0SignatureOnly])
	}
}

// Metric tables start TBD (Measured=false), never pre-written results.
func TestMetrics_TBDDiscipline(t *testing.T) {
	tbl := NewEmptyMetricTable()
	if tbl.Measured {
		t.Fatal("metric table must start unmeasured")
	}
	if len(tbl.Safety) != 7 || len(tbl.Traffic) != 5 {
		t.Fatalf("safety=7 traffic=5 expected, got %d/%d", len(tbl.Safety), len(tbl.Traffic))
	}
	for _, v := range tbl.Safety {
		if v != -1 {
			t.Fatalf("safety cell must be TBD(-1), got %v", v)
		}
	}
}
