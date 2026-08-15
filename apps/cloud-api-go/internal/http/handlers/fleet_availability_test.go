package handlers

import (
	"os"
	"strings"
	"testing"
)

// TestFleetAvailabilityDerivedFromBinding verifies BINDING CARD-03: fleet
// availability is derived from vehicle_gateway_bindings (receipt-gated), NOT
// from vehicles.status (registration state). vehicles.status must never be
// used as "online".
func TestFleetAvailabilityDerivedFromBinding(t *testing.T) {
	b, err := os.ReadFile("fleet.go")
	if err != nil {
		t.Fatalf("read fleet.go: %v", err)
	}
	body := string(b)
	if strings.Contains(body, `vehicles WHERE status = 'ACTIVE'`) {
		t.Fatal("fleet must not derive availability from vehicles.status (CARD-03)")
	}
	if !strings.Contains(body, `vehicle_gateway_bindings WHERE status IN ('BOUND','ACTIVE')`) {
		t.Fatal("fleet availability must be derived from the binding lifecycle (BOUND compat window, DEC-07)")
	}
	if !strings.Contains(body, "offlineVehicles := totalVehicles - onlineVehicles") {
		t.Fatal("offline must be derived (total - available), not read from legacy status values")
	}
}
