package migrations

import (
	"os"
	"strings"
	"testing"
)

// TestUp113Registered verifies the GatewayBindingState BOUND migration (up113)
// is registered after up112.
func TestUp113Registered(t *testing.T) {
	if !strings.Contains(migrationsSource, `{Version: 113, Name: "gateway_binding_state_bound", Up: up113},`) {
		t.Fatal("up113 must be registered in the migration list")
	}
	if !strings.Contains(migrationsSource, `{Version: 112, Name: "ota_campaign_status_canonical", Up: up112},`) {
		t.Fatal("up112 must precede up113")
	}
}

// TestUp113BindingNamespaceScoped verifies DEC-07: up113 maps legacy binding
// statuses context-based (ACTIVE->BOUND, PENDING_*->PENDING, WAITING_GATEWAY->
// UNBOUND, legacy-unknown->UNKNOWN), enforces the frozen enum via CHECK, and
// never performs a global ACTIVE->BOUND rewrite.
func TestUp113BindingNamespaceScoped(t *testing.T) {
	b, err := os.ReadFile("up113.go")
	if err != nil {
		t.Fatalf("read up113.go: %v", err)
	}
	body := string(b)
	for _, want := range []string{
		`WHEN 'ACTIVE'          THEN 'BOUND'`,
		`WHEN 'PENDING_RECEIPT' THEN 'PENDING'`,
		`WHEN 'WAITING_GATEWAY' THEN 'UNBOUND'`,
		`chk_gateway_binding_status`,
		`'UNBOUND','PENDING','BOUND','FAILED','REVOKED','UNKNOWN'`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("up113 must contain %q", want)
		}
	}
	if strings.Contains(body, "UPDATE gateways") || strings.Contains(body, "UPDATE gateway_identities") {
		t.Fatal("up113 must only touch the GatewayBindingState namespace (vehicle_gateway_bindings.status)")
	}
	if !strings.Contains(body, "WHERE status IN ('WAITING_GATEWAY','PENDING_CHAIN','PENDING_RECEIPT','ACTIVE'") {
		t.Fatal("up113 must scope the UPDATE to legacy values only (context-based, no blind replace)")
	}
}
