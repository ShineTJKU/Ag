package v2x

// witness_test.go — RM2-12C Commit 2: witness contract + six-dimensional
// failure-domain separation.

import "testing"

func TestWitness_Validate(t *testing.T) {
	// Valid non-simulated RSU witness requires a signature.
	w := LocationWitness{WitnessID: "W1", WitnessClass: WitnessClassRSUSigned,
		RoadSegment: "SEG-1", Confidence: 0.9}
	if err := w.Validate(); err == nil {
		t.Fatal("non-simulated RSU witness must require a signature")
	}
	w.Signature = "sig-1"
	if err := w.Validate(); err != nil {
		t.Fatalf("signed RSU witness must be valid: %v", err)
	}
	// Simulated witness carries a labelled signature and is valid.
	ws := LocationWitness{WitnessID: "W2", WitnessClass: WitnessClassRSUSigned,
		RoadSegment: "SEG-1", Simulated: true, Signature: "sim-sig"}
	if err := ws.Validate(); err != nil {
		t.Fatalf("labelled simulated witness must be valid: %v", err)
	}
	// Simulated without signature rejected (honest labelling).
	ws2 := LocationWitness{WitnessID: "W3", WitnessClass: WitnessClassCoLocation, Simulated: true}
	if err := ws2.Validate(); err == nil {
		t.Fatal("simulated witness without labelled signature must be rejected")
	}
	// Unknown class rejected.
	wu := LocationWitness{WitnessID: "W4", WitnessClass: "ALIEN", Simulated: true, Signature: "s"}
	if err := wu.Validate(); err == nil {
		t.Fatal("unknown witness class must be rejected")
	}
}

func TestSyntheticWitnessProvider_Labelled(t *testing.T) {
	ws, err := (SyntheticWitnessProvider{}).Provide("P-1", "SEG-1", "2026-08-12T00:00:00Z")
	if err != nil {
		t.Fatalf("provide: %v", err)
	}
	if len(ws) != 1 || !ws[0].Simulated {
		t.Fatal("synthetic witness must be labelled Simulated=true")
	}
	if err := ws[0].Validate(); err != nil {
		t.Fatalf("synthetic witness must pass validation: %v", err)
	}
}

// INV-5 — six-dimensional keys: same physical root collapses even with
// different sensor roots; different roots sharing an admin domain do NOT
// count as separated (no fabricated diversity).
func TestSixDimensionalKey_Inv5(t *testing.T) {
	provA := &SensorProvenance{SensorRoot: "SR-A", CollectionPath: "bus/gnss", DerivationRoot: "alg-1"}
	provB := &SensorProvenance{SensorRoot: "SR-B", CollectionPath: "bus/imu", DerivationRoot: "alg-2"}
	k1 := SixDimensionalKey("ROOT-1", "ADMIN-1", "CRED-1", provA)
	k2 := SixDimensionalKey("ROOT-1", "ADMIN-1", "CRED-2", provB)
	if k1 != k2 {
		t.Fatalf("INV-5: same physical root must collapse regardless of credential/sensor, keys differ: %s vs %s", k1, k2)
	}
	// Different physical roots stay separated.
	k3 := SixDimensionalKey("ROOT-2", "ADMIN-1", "CRED-1", provA)
	if CountSeparatedDomains([]string{k1, k3}) != 2 {
		t.Fatal("different physical roots must count as 2 domains")
	}
	if CountSeparatedDomains([]string{k1, k2}) != 1 {
		t.Fatal("same physical root must count as 1 domain")
	}
}

// INV-5 — different roots sharing an admin domain are NOT failure-domain
// separated; different roots sharing a sensor root are NOT separated.
func TestSourcesSeparated_Inv5(t *testing.T) {
	// Same root ⇒ not separated.
	if SourcesSeparated(SourceDims{PhysicalRoot: "R1"}, SourceDims{PhysicalRoot: "R1"}) {
		t.Fatal("same physical root must not be separated")
	}
	// Different roots, no shared dimension ⇒ separated.
	if !SourcesSeparated(
		SourceDims{PhysicalRoot: "R1", AdminDomain: "A1", SensorRoot: "S1"},
		SourceDims{PhysicalRoot: "R2", AdminDomain: "A2", SensorRoot: "S2"}) {
		t.Fatal("different roots with no shared dimension must be separated")
	}
	// Different roots but SAME admin domain ⇒ NOT separated (T8 same-operator).
	if SourcesSeparated(
		SourceDims{PhysicalRoot: "R1", AdminDomain: "OP-1"},
		SourceDims{PhysicalRoot: "R2", AdminDomain: "OP-1"}) {
		t.Fatal("same admin domain must not fabricate diversity")
	}
	// Different roots but SAME sensor root ⇒ NOT separated (shared failure domain).
	if SourcesSeparated(
		SourceDims{PhysicalRoot: "R1", SensorRoot: "SR-X"},
		SourceDims{PhysicalRoot: "R2", SensorRoot: "SR-X"}) {
		t.Fatal("same sensor root must not fabricate diversity")
	}
	// Neither root resolved ⇒ cannot claim separation.
	if SourcesSeparated(
		SourceDims{AdminDomain: "A1"},
		SourceDims{AdminDomain: "A2"}) {
		t.Fatal("unresolved roots must not claim separation")
	}
}
