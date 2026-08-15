package handlers

import (
	"os"
	"strings"
	"testing"
)

// TestEnrollBindingGateCoversCanonicalStates guards the enrollment binding
// conflict gate (F-045): a vehicle with a PENDING (DEC-07 write state) or
// BOUND (settled) binding must be refused a SECOND gateway enrollment. The
// historical gate checked only legacy ACTIVE/PENDING_RECEIPT and missed the
// DEC-07 canonical namespace, allowing a bound vehicle to enroll a second
// gateway.
func TestEnrollBindingGateCoversCanonicalStates(t *testing.T) {
	src, err := os.ReadFile("vehicle.go")
	if err != nil {
		t.Fatal(err)
	}
	body := string(src)
	if !strings.Contains(body, "status IN ('BOUND', 'PENDING', 'ACTIVE', 'PENDING_RECEIPT')") {
		t.Fatal("enrollment binding-conflict gate must cover BOUND + PENDING (DEC-07 canonical) + legacy ACTIVE/PENDING_RECEIPT")
	}
}
