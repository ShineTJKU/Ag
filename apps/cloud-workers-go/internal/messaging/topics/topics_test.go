package topics

import "testing"

func TestRegistryHasFrozenCount(t *testing.T) {
	if len(Registry) != 13 {
		t.Fatalf("V1 registry must have exactly 13 kinds, got %d", len(Registry))
	}
}

func TestVehicleTopicRoundTrip(t *testing.T) {
	cases := []struct {
		vehicle string
		kind    Kind
	}{
		{"VEH-001", KindTelemetry},
		{"VEH-001", KindCommandResult},
		{"VEH-001", KindCommandRequest},
		{"VEH-001", KindOTANotify},
		{"VEH-001", KindDigitalKeyNotify},
		{"VEH-002", KindEventRisk},
	}
	for _, c := range cases {
		topic, err := VehicleTopic(c.vehicle, c.kind)
		if err != nil {
			t.Fatalf("VehicleTopic(%s,%s): %v", c.vehicle, c.kind, err)
		}
		want := "aegisdrive/v1/vehicles/" + c.vehicle + "/" + string(c.kind)
		if topic != want {
			t.Fatalf("topic = %q, want %q", topic, want)
		}
		veh, kind, err := ParseVehicleTopic(topic)
		if err != nil {
			t.Fatalf("ParseVehicleTopic(%q): %v", topic, err)
		}
		if veh != c.vehicle || kind != c.kind {
			t.Fatalf("round trip = (%s,%s), want (%s,%s)", veh, kind, c.vehicle, c.kind)
		}
	}
}

func TestParseRejectsForeignTopics(t *testing.T) {
	bad := []string{
		"ota/update",
		"car/123",
		"test/abc",
		"aegisdrive/v2/vehicles/VEH-001/telemetry",
		"aegisdrive/v1/vehicles/VEH-001/keri/verify",
		"aegisdrive/v1/vehicles//telemetry",
		"aegisdrive/v1/vehicles/VEH-001",
	}
	for _, b := range bad {
		if _, _, err := ParseVehicleTopic(b); err == nil {
			t.Errorf("ParseVehicleTopic(%q) should fail", b)
		}
	}
}

func TestKindForMessageType(t *testing.T) {
	k, err := KindForMessageType("ota.install.progress")
	if err != nil || k != KindOTAProgress {
		t.Fatalf("KindForMessageType(ota.install.progress) = %v,%v", k, err)
	}
	if _, err := KindForMessageType("keri.verify"); err == nil {
		t.Error("keri.verify must not be registered (KERI is internal)")
	}
}

func TestDirectionSplit(t *testing.T) {
	var v2c, c2v int
	for _, s := range Registry {
		switch s.Direction {
		case VehicleToCloud:
			v2c++
		case CloudToVehicle:
			c2v++
		}
	}
	if v2c != 8 || c2v != 5 {
		t.Fatalf("expect 8 vehicle→cloud and 5 cloud→vehicle, got %d/%d", v2c, c2v)
	}
}
