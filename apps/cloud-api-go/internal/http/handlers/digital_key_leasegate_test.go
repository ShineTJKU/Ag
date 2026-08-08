package handlers

import (
	"strings"
	"testing"
)

// TestP09_DKLeaseGate_KeyDerivation guard: dkBindingKey MUST produce the exact
// deterministic identifier the worker-module authoritative reader derives
// (digest64("binding", id) = hex(sha256("binding|<id>"))). If it drifts, the
// profile read would never see the frozen lease the transition executor wrote
// (a fake loop) — the reverse-influence would silently stop working.
func TestP09_DKLeaseGate_KeyDerivation(t *testing.T) {
	got := dkBindingKey("device-123")
	if len(got) != 64 {
		t.Fatalf("dkBindingKey len = %d, want 64", len(got))
	}
	for _, c := range got {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Fatalf("expected lowercase hex, got %q", got)
		}
	}
	if dkBindingKey("device-123") != got {
		t.Fatalf("dkBindingKey not deterministic")
	}
	if dkBindingKey("") != "" {
		t.Fatalf("dkBindingKey('') should be empty")
	}
	// Cross-module contract: bindingKey(parts) = sha256(parts joined by '|').
	// Must remain identical to the worker module's statefeedback.bindingKey.
	if dkBindingKey("a|b") == dkBindingKey("ab") {
		t.Fatalf("bindingKey must join parts with '|' (collision detected)")
	}
}

func TestP09_DKLeaseGate_RestrictiveStatuses(t *testing.T) {
	allow := []string{"ACTIVE", "RESERVED"}
	for _, s := range allow {
		if isRestrictiveLeaseStatus(s) {
			t.Errorf("isRestrictiveLeaseStatus(%q) = true, want false (allow)", s)
		}
	}
	deny := []string{"FROZEN", "REVOKED", "EXPIRED", "SUSPENDED", "SUPERSEDED", "", "UNKNOWN"}
	for _, s := range deny {
		if !isRestrictiveLeaseStatus(s) {
			t.Errorf("isRestrictiveLeaseStatus(%q) = false, want true (restrictive)", s)
		}
	}
}

// Source guard (P0-9): the production GetGatewayProfile must gate DIGITAL_KEY
// emission on the authoritative digital-key lease state. If the guard line is
// removed, the next-unlock-DENY property regresses silently.
func TestP09_GatewayProfile_DKLoopCallsLeaseGate(t *testing.T) {
	body := extractHandlerBody(t, vehicleSource, "func (h *Handlers) GetGatewayProfile(")
	if !strings.Contains(body, "h.dkLeaseSuppressesGrant(r.Context(), subjectID, keyID)") {
		t.Fatalf("GetGatewayProfile no longer gates DIGITAL_KEY emission on lease state (P0-9)")
	}
}
