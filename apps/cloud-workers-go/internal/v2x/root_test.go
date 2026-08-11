package v2x

import (
	"testing"
)

func TestRootIDFromAnchor_DeterministicAndDomainSeparated(t *testing.T) {
	a := rootIDFromAnchor("vehicle_001")
	b := rootIDFromAnchor("vehicle_001")
	if a != b {
		t.Fatalf("deterministic derivation violated: %s != %s", a, b)
	}
	c := rootIDFromAnchor("vehicle_002")
	if a == c {
		t.Fatalf("different anchors must differ")
	}
	if len(a) != 64 {
		t.Fatalf("expected sha256 hex (64 chars), got %d", len(a))
	}
}

func TestCollapse_INV1_SameRootOneUnit(t *testing.T) {
	// V2X-INV-01: N credentials/gateways/pseudonyms of one physical root must
	// not yield N units of event-confirmation weight.
	refs := make([]RootRef, 5)
	for i := range refs {
		refs[i] = RootRef{RootID: "root-1", VehicleAnchor: "vehicle_001", Status: RootActive, Resolved: true}
	}
	res := Collapse(refs)
	if res.IndependentUnits != 1 {
		t.Fatalf("INV-1: expected 1 independent unit, got %d", res.IndependentUnits)
	}
	if res.SameRootSources != 4 {
		t.Fatalf("INV-1: expected 4 collapsed sources, got %d", res.SameRootSources)
	}
	if res.WeightUnits != 1.0 {
		t.Fatalf("INV-1: expected weight 1.0, got %v", res.WeightUnits)
	}
}

func TestCollapse_INV1_DistinctRoots(t *testing.T) {
	refs := []RootRef{
		{RootID: "root-1", Status: RootActive, Resolved: true},
		{RootID: "root-2", Status: RootActive, Resolved: true},
		{RootID: "root-3", Status: RootActive, Resolved: true},
	}
	res := Collapse(refs)
	if res.IndependentUnits != 3 {
		t.Fatalf("expected 3 independent units, got %d", res.IndependentUnits)
	}
	if res.WeightUnits != 3.0 {
		t.Fatalf("expected weight 3.0, got %v", res.WeightUnits)
	}
}

func TestCollapse_INV2_SuspendedRootDoNotCount(t *testing.T) {
	refs := []RootRef{
		{RootID: "root-sus", Status: RootSuspended, Resolved: true},
		{RootID: "root-sus", Status: RootSuspended, Resolved: true},
	}
	res := Collapse(refs)
	if res.SuspendedSources != 2 {
		t.Fatalf("INV-2: expected 2 suspended sources, got %d", res.SuspendedSources)
	}
	if res.IndependentUnits != 0 {
		t.Fatalf("INV-2: suspended root must not contribute weight, got %d units", res.IndependentUnits)
	}
}

func TestCollapse_INV6_UnresolvedAuxiliaryOnly(t *testing.T) {
	refs := []RootRef{
		{RootID: "root-1", Status: RootActive, Resolved: true},
		{Independence: IndependenceUnresolved},
		{Independence: IndependenceUnresolved},
	}
	res := Collapse(refs)
	if res.IndependentUnits != 1 {
		t.Fatalf("unresolved sources must not count as independent, got %d", res.IndependentUnits)
	}
	if res.UnresolvedSources != 2 {
		t.Fatalf("expected 2 unresolved sources, got %d", res.UnresolvedSources)
	}
}

func TestCollapse_Mixed(t *testing.T) {
	refs := []RootRef{
		{RootID: "root-a", Status: RootActive, Resolved: true},   // unit 1
		{RootID: "root-a", Status: RootActive, Resolved: true},   // collapse
		{RootID: "root-b", Status: RootActive, Resolved: true},   // unit 2
		{RootID: "root-s", Status: RootSuspended, Resolved: true}, // DO_NOT_COUNT
		{Independence: IndependenceUnresolved},                    // auxiliary
	}
	res := Collapse(refs)
	if res.IndependentUnits != 2 {
		t.Fatalf("expected 2 units, got %d", res.IndependentUnits)
	}
	if res.SameRootSources != 1 || res.SuspendedSources != 1 || res.UnresolvedSources != 1 {
		t.Fatalf("collapse counts wrong: %+v", res)
	}
}

func TestAssessIndependence_FourState(t *testing.T) {
	a := RootRef{RootID: "root-1", Resolved: true}
	b := RootRef{RootID: "root-1", Resolved: true}
	if got := AssessIndependence(a, b); got != IndependenceSameRoot {
		t.Fatalf("same root must be SAME_ROOT, got %s", got)
	}
	c := RootRef{RootID: "root-2", Resolved: true}
	if got := AssessIndependence(a, c); got != IndependenceIndependent {
		t.Fatalf("different roots must be INDEPENDENT, got %s", got)
	}
	u := RootRef{Independence: IndependenceUnresolved}
	if got := AssessIndependence(a, u); got != IndependenceUnresolved {
		t.Fatalf("unresolved pair must be UNRESOLVED, got %s", got)
	}
	// PROBABLY_RELATED is reserved: it must never be emitted by the
	// resolver-decidable classifier before RM2-12C wiring.
	if got := AssessIndependence(a, b); got == IndependenceProbablyRelated {
		t.Fatalf("PROBABLY_RELATED must be reserved in 12B")
	}
}

func TestCollapse_EmptyAndNil(t *testing.T) {
	res := Collapse(nil)
	if res.IndependentUnits != 0 || res.WeightUnits != 0 {
		t.Fatalf("nil collapse must be zero, got %+v", res)
	}
}
