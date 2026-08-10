package authorityruntime

import (
	"context"
	"testing"
)

// RM2-07C Multi-ECU Target Binding — unit tests for the pure compatibility
// digest and the fail-closed deny paths that need no DB (Boundary B2,
// RM2_07_OTA_GOVERNANCE_SPLIT.md 07C).

func TestCompatDigest_DeterministicAndBindsAllFields(t *testing.T) {
	d1 := CompatDigest("rel-dig", "VEH-A", "ecu-adas", "hw-shaA", "1.0.0", "1.1.0")
	// Same inputs -> same digest.
	d2 := CompatDigest("rel-dig", "VEH-A", "ecu-adas", "hw-shaA", "1.0.0", "1.1.0")
	if d1 != d2 {
		t.Fatalf("compat digest must be deterministic: %s != %s", d1, d2)
	}
	if len(d1) != 64 {
		t.Fatalf("compat digest must be sha256 hex (64 chars), got %d", len(d1))
	}
	// Any single field change -> different digest (the digest BINDS every
	// canonical field; a missing/mistyped field is a different binding).
	cases := map[string]string{
		"release_digest change": CompatDigest("rel-dig-CH", "VEH-A", "ecu-adas", "hw-shaA", "1.0.0", "1.1.0"),
		"vehicle change":        CompatDigest("rel-dig", "VEH-B", "ecu-adas", "hw-shaA", "1.0.0", "1.1.0"),
		"ecu change":            CompatDigest("rel-dig", "VEH-A", "ecu-ivi", "hw-shaA", "1.0.0", "1.1.0"),
		"hardware change":       CompatDigest("rel-dig", "VEH-A", "ecu-adas", "hw-shaB", "1.0.0", "1.1.0"),
		"from change":           CompatDigest("rel-dig", "VEH-A", "ecu-adas", "hw-shaA", "0.9.0", "1.1.0"),
		"to change":             CompatDigest("rel-dig", "VEH-A", "ecu-adas", "hw-shaA", "1.0.0", "2.0.0"),
	}
	for name, got := range cases {
		if got == d1 {
			t.Fatalf("compat digest must differ when %s", name)
		}
	}
}

func TestBindTargetECU_NilDBFailsClosed(t *testing.T) {
	g := &ECUTargetBindingGate{DB: nil}
	res, err := g.BindTargetECU(context.Background(), ECUTargetParams{
		ReleaseDigest: "d", TargetVehicle: "v", TargetECU: "e",
		HardwareProfile: "hw", FromVersion: "1.0", ToVersion: "1.1",
	})
	if err != nil {
		t.Fatalf("nil DB should not return error, got: %v", err)
	}
	if res.Allowed || res.Reason != ECUReasonUnavailable {
		t.Fatalf("nil DB must fail closed with DEPENDENCY_UNAVAILABLE, got %+v", res)
	}
}
