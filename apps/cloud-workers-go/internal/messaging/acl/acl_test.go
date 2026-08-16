package acl

import (
	"strings"
	"testing"

	"aegisdrive/cloud-workers-go/internal/messaging/topics"
)

func TestForVehicleScopes(t *testing.T) {
	a := ForVehicle("VEH-001")
	if len(a.Publish) != 8 {
		t.Fatalf("publish scope = %d, want 8", len(a.Publish))
	}
	if len(a.Subscribe) != 5 {
		t.Fatalf("subscribe scope = %d, want 5", len(a.Subscribe))
	}
	for _, p := range a.Publish {
		if !strings.HasPrefix(p, "aegisdrive/v1/vehicles/VEH-001/") {
			t.Errorf("publish topic escapes vehicle scope: %s", p)
		}
	}
	for _, s := range a.Subscribe {
		if !strings.HasPrefix(s, "aegisdrive/v1/vehicles/VEH-001/") {
			t.Errorf("subscribe topic escapes vehicle scope: %s", s)
		}
	}
}

func TestAuthorizeTopicScopes(t *testing.T) {
	ok, err := AuthorizeTopic("vehicle_VEH-001", "VEH-001",
		"aegisdrive/v1/vehicles/VEH-001/telemetry", true)
	if err != nil || !ok {
		t.Fatalf("own telemetry publish should be allowed: %v %v", ok, err)
	}
	// Cross-vehicle publish must be denied (topic vehicle_id != bound vehicle_id,
	// ADR-016 §3.1). Denial may surface as err != nil; what matters is !ok.
	ok, err = AuthorizeTopic("vehicle_VEH-001", "VEH-001",
		"aegisdrive/v1/vehicles/VEH-002/telemetry", true)
	if ok {
		t.Fatalf("cross-vehicle publish must be denied: %v %v", ok, err)
	}
	// Wrong direction: vehicle subscribing to telemetry (vehicle→cloud) is denied.
	ok, err = AuthorizeTopic("vehicle_VEH-001", "VEH-001",
		"aegisdrive/v1/vehicles/VEH-001/telemetry", false)
	if err != nil || ok {
		t.Fatalf("vehicle subscribing to its own publish topic must be denied: %v %v", ok, err)
	}
	// Cloud→vehicle topic readable by vehicle.
	ok, err = AuthorizeTopic("vehicle_VEH-001", "VEH-001",
		"aegisdrive/v1/vehicles/VEH-001/commands/request", false)
	if err != nil || !ok {
		t.Fatalf("own commands/request subscribe should be allowed: %v %v", ok, err)
	}
	// Vehicle publishing to a cloud→vehicle topic is denied.
	ok, err = AuthorizeTopic("vehicle_VEH-001", "VEH-001",
		"aegisdrive/v1/vehicles/VEH-001/commands/request", true)
	if err != nil || ok {
		t.Fatalf("vehicle publishing to commands/request must be denied: %v %v", ok, err)
	}
}

func TestMosquittoACLIncludesBothScopes(t *testing.T) {
	out := MosquittoACL("VEH-001")
	if !strings.Contains(out, "topic write aegisdrive/v1/vehicles/VEH-001/telemetry") {
		t.Error("missing publish rule")
	}
	if !strings.Contains(out, "topic read aegisdrive/v1/vehicles/VEH-001/commands/request") {
		t.Error("missing subscribe rule")
	}
	_ = topics.Root
}
