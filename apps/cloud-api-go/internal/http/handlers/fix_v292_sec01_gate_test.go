package handlers

import (
	_ "embed"
	"strings"
	"testing"
)

// FIX-V292-SEC-01 / NEW-GAP-D (A8 governance) source guards.
//
// These hermetic tests (no live DB) assert that the production
// GetGatewayProfile read route no longer exposes the authorization surface to
// a caller that has not presented a valid proof-of-possession signature. They
// read vehicle.go directly so they fail loudly if the security boundary is
// reverted, and they run with the default `go test` (no integration tag).

// TestFIXV292SEC01_GatewayProfile_RequiresProofOfPossession verifies that
// GetGatewayProfile reads the verified gateway identity from the request
// context and derives a proof-of-possession authorization flag.
func TestFIXV292SEC01_GatewayProfile_RequiresProofOfPossession(t *testing.T) {
	body := extractHandlerBody(t, vehicleSource, "func (h *Handlers) GetGatewayProfile(")
	if !strings.Contains(body, "middleware.VerifiedGatewayFromContext(r.Context())") {
		t.Fatal("GetGatewayProfile no longer reads the verified gateway identity (FIX-V292-SEC-01)")
	}
	if !strings.Contains(body, "profileAuthorized := verified.GatewayID") {
		t.Fatal("GetGatewayProfile no longer binds proof-of-possession to the requested gateway (FIX-V292-SEC-01)")
	}
	if !strings.Contains(body, "verified.GatewayID == gatewayID") {
		t.Fatal("GetGatewayProfile must require the verified gateway to match the requested gateway (FIX-V292-SEC-01)")
	}
}

// TestFIXV292SEC01_GatewayProfile_UnauthorizedStripsGrants verifies that the
// OTA grant query and the DIGITAL_KEY authorization query are both gated on
// the proof-of-possession authorization flag, and that an unauthorized caller
// sees an explicit AUTH_REQUIRED marker instead of the authorization status.
func TestFIXV292SEC01_GatewayProfile_UnauthorizedStripsGrants(t *testing.T) {
	body := extractHandlerBody(t, vehicleSource, "func (h *Handlers) GetGatewayProfile(")

	// The request-signature gate must be enforced server-side (never UI-only),
	// and it must guard BOTH grant sources (OTA + DIGITAL_KEY).
	if n := strings.Count(body, "if profileAuthorized && vehicleID != \"\" {"); n != 2 {
		t.Fatalf("expected 2 proof-of-possession-gated grant queries, got %d (FIX-V292-SEC-01)", n)
	}

	// An unauthenticated / non-owning caller must receive a non-revealing
	// authorization status (not ACTIVE / BOUND_NO_GRANTS) and an empty grants
	// list.
	if !strings.Contains(body, "authStatus = \"AUTH_REQUIRED\"") {
		t.Fatal("GetGatewayProfile must set AUTH_REQUIRED for an unauthenticated caller (FIX-V292-SEC-01)")
	}
	if !strings.Contains(body, "if !profileAuthorized {") {
		t.Fatal("GetGatewayProfile must gate authorization-status derivation on proof-of-possession (FIX-V292-SEC-01)")
	}
}

// TestFIXV292SEC01_GatewayProfile_ActiveGrantsSerializedFromSlice verifies that
// the active_grants response field is present and sourced from the grants
// slice, which is initialized as a non-nil empty slice so an unauthorized
// response serializes as an empty array (never null) rather than leaking any
// authorization material.
func TestFIXV292SEC01_GatewayProfile_ActiveGrantsSerializedFromSlice(t *testing.T) {
	body := extractHandlerBody(t, vehicleSource, "func (h *Handlers) GetGatewayProfile(")
	if !strings.Contains(body, "grants := []map[string]interface{}{}") {
		t.Fatal("GetGatewayProfile active_grants must initialize to an empty (non-nil) slice (FIX-V292-SEC-01)")
	}
	if !strings.Contains(body, "\"active_grants\":") {
		t.Fatal("GetGatewayProfile must serialize an active_grants field (FIX-V292-SEC-01)")
	}
	if !strings.Contains(body, "\"authorization_status\":") {
		t.Fatal("GetGatewayProfile must serialize an authorization_status field (FIX-V292-SEC-01)")
	}
}
