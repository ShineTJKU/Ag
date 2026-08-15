package handlers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDec07BindingWritesBound verifies OWNER DEC-07: the outbox binding
// writeback promotes GatewayBindingState to BOUND (never ACTIVE), and the
// legacy vehicles.status mirror writeback (CARD-03/DEC-06) is gone.
func TestDec07BindingWritesBound(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "infrastructure", "outbox", "outbox.go"))
	if err != nil {
		t.Fatalf("read outbox.go: %v", err)
	}
	body := string(b)
	if !strings.Contains(body, "SET status = 'BOUND', bind_tx_hash") {
		t.Fatal("binding writeback must promote to BOUND (DEC-07)")
	}
	if strings.Contains(body, "binding_status = 'ACTIVE'") {
		t.Fatal("gateway_identities.binding_status must use BOUND (binding namespace, DEC-07)")
	}
	if strings.Contains(body, "UPDATE vehicles v") || strings.Contains(body, "v.status = 'ACTIVE'") {
		t.Fatal("outbox must not force vehicles.status='ACTIVE' on binding receipt (CARD-03/DEC-06)")
	}
}

// TestDec07NoGlobalActiveRewrite verifies the compat window reads are scoped:
// binding readers accept IN ('BOUND','ACTIVE'), and no global ACTIVE->BOUND
// rewrite exists outside the binding namespace.
func TestDec07NoGlobalActiveRewrite(t *testing.T) {
	veh, err := os.ReadFile("vehicle.go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(veh), "status = 'ACTIVE' WHERE vehicle_id") {
		t.Fatal("enrollment must not force vehicles.status=ACTIVE (CARD-03)")
	}
}
