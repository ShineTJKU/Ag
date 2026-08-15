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
	// Governance authorize gates read the binding status from the JOIN result;
	// the post-scan check must accept BOUND (DEC-07 compat window) or a
	// fresh-DB binding (stored BOUND by up113) fails "no ACTIVE binding".
	gov, err := os.ReadFile("governance_extra.go")
	if err != nil {
		t.Fatal(err)
	}
	govBody := string(gov)
	if !strings.Contains(govBody, `bindStatus.String != "ACTIVE" && bindStatus.String != "BOUND"`) {
		t.Fatal("governance authorize gates must accept BOUND binding status (DEC-07 compat window)")
	}
}

// TestDec07EnrollmentWritesNewEnum verifies the enrollment writer emits the
// frozen GatewayBindingState enum (up113 CHECK: UNBOUND/PENDING/BOUND/FAILED/
// REVOKED/UNKNOWN), never the legacy values the CHECK rejects. Without this,
// a Fresh DB (up113 CHECK live) fails every enrollment with
// chk_gateway_binding_status violation (P4 REAL acceptance gate FAIL).
func TestDec07EnrollmentWritesNewEnum(t *testing.T) {
	veh, err := os.ReadFile("vehicle.go")
	if err != nil {
		t.Fatal(err)
	}
	body := string(veh)
	if !strings.Contains(body, `bindingStatus = "PENDING"`) {
		t.Fatal("enrollment must set binding status to PENDING (new GatewayBindingState enum, DEC-07)")
	}
	if !strings.Contains(body, `bindingStatus = "UNKNOWN"`) {
		t.Fatal("chain-unavailable enrollment must set binding status to UNKNOWN (new enum, DEC-07)")
	}
	if strings.Contains(body, `bindingStatus = "PENDING_RECEIPT"`) || strings.Contains(body, `bindingStatus = "CHAIN_UNAVAILABLE"`) {
		t.Fatal("enrollment must not write legacy binding status values rejected by chk_gateway_binding_status (DEC-07)")
	}
	// The gateway profile read must default to UNBOUND (WAITING_GATEWAY was
	// remapped to UNBOUND by up113; the response speaks the new enum).
	if strings.Contains(body, "COALESCE(status, 'WAITING_GATEWAY')") || strings.Contains(body, `bindingStatus = "WAITING_GATEWAY"`) {
		t.Fatal("gateway profile read must default to UNBOUND (up113 remap, DEC-07)")
	}
}

// TestDec07OutboxRevokeMatchesNewEnum verifies the outbox revocation writeback
// targets BOUND bindings (the enum ACTIVE no longer exists on a fresh DB).
func TestDec07OutboxRevokeMatchesNewEnum(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "infrastructure", "outbox", "outbox.go"))
	if err != nil {
		t.Fatalf("read outbox.go: %v", err)
	}
	body := string(b)
	if !strings.Contains(body, "WHERE gateway_id = ? AND status IN ('BOUND','ACTIVE')") {
		t.Fatal("outbox revoke must match BOUND bindings (legacy ACTIVE no longer exists; DEC-07)")
	}
}
