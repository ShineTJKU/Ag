package handlers

import (
	_ "embed"
	"strings"
	"testing"
)

// FIX-V292-SEC-02 / audit GAP-1 (MAJOR) source guards.
//
// audit-FIX-V292-SEC-01 (t_1feff114) found that final-report §2 claimed the
// unauthenticated GetGatewayProfile response "does not expose whether
// binding/keys are ACTIVE", but vehicle.go's response.Success unconditionally
// serialized binding_status / identity_status / key_identity_status /
// bind_tx_hash / bind_block_number, so an unauthenticated caller did receive
// binding_status=ACTIVE etc. (self-captured live-unauth-body.json + auditor
// independent probe both confirmed this).
//
// The security-architecture ruling (task card t_97412f74, method b) is to make
// the code match the claim: for !profileAuthorized, the profile response must
// omit the binding/identity lifecycle state and the on-chain bind transaction
// metadata. This file is a hermetic source guard (no live DB) that reads
// vehicle.go directly and fails loudly if anyone re-adds an unconditional
// serialization of those sensitive fields, or strips the active_grants
// NEW-GAP-D protection.

// extractRespMapLit returns the body of the GetGatewayProfile response map
// literal (the block assigned to `resp := map[string]interface{}{ ... }`),
// which holds the fields emitted for every caller. Sensitive lifecycle fields
// must NOT appear here — they are gated behind `if profileAuthorized`.
func extractRespMapLit(t *testing.T, source string) string {
	t.Helper()
	open := strings.Index(source, "resp := map[string]interface{}{")
	if open < 0 {
		t.Fatal("GetGatewayProfile must build its response via a `resp` map literal (FIX-V292-SEC-02)")
	}
	rest := source[open+len("resp := map[string]interface{}{"):]
	close := strings.Index(rest, "\n\t}")
	if close < 0 {
		t.Fatal("GetGatewayProfile resp map literal close brace not found (FIX-V292-SEC-02)")
	}
	return rest[:close]
}

// TestFIXV292SEC02_CommonMetadataEmittedUnconditionally verifies that the
// profile response still carries the public / non-sensitive metadata for every
// caller (proof-of-possession or not). These are the fields the final-report
// honestly labels as public metadata: the EC public key, its fingerprint, the
// key algorithm, software version, and vehicle_id — plus the NEW-GAP-D
// authorization-status surface that stays stripped for unauthenticated callers.
func TestFIXV292SEC02_CommonMetadataEmittedUnconditionally(t *testing.T) {
	lit := extractRespMapLit(t, vehicleSource)
	for _, field := range []string{
		`"profile_version"`,
		`"gateway_id"`,
		`"vehicle_id"`,
		`"public_key"`,
		`"public_key_fingerprint"`,
		`"key_algorithm"`,
		`"software_version"`,
		`"authorization_status"`,
		`"active_grants"`,
		`"last_profile_sync_source"`,
	} {
		if !strings.Contains(lit, field) {
			t.Fatalf("GetGatewayProfile must emit %s for every caller (public metadata, FIX-V292-SEC-02)", field)
		}
	}
}

// TestFIXV292SEC02_SensitiveLifecycleFieldsGatedOnProofOfPossession verifies
// that binding_status / identity_status / key_identity_status / bind_tx_hash /
// bind_block_number are NOT present in the unconditional response map literal,
// and that they are only assigned inside an `if profileAuthorized` guard (the
// strongest, most unambiguous form of masking: the fields are absent from an
// unauthenticated / non-owning caller's response, so ACTIVE can never leak).
func TestFIXV292SEC02_SensitiveLifecycleFieldsGatedOnProofOfPossession(t *testing.T) {
	body := extractHandlerBody(t, vehicleSource, "func (h *Handlers) GetGatewayProfile(")
	lit := extractRespMapLit(t, body)

	// 1. None of the sensitive fields may be unconditional map-literal keys.
	for _, key := range []string{
		`"binding_status"`,
		`"identity_status"`,
		`"key_identity_status"`,
		`"bind_tx_hash"`,
		`"bind_block_number"`,
	} {
		if strings.Contains(lit, key) {
			t.Fatalf("GetGatewayProfile must NOT serialize %s unconditionally — it leaks binding/identity lifecycle state to unauthenticated callers (GAP-1 / FIX-V292-SEC-02)", key)
		}
	}

	// 2. Each sensitive field must be assigned on the resp map inside an
	//    `if profileAuthorized {` guard.
	if !strings.Contains(body, "if profileAuthorized {") {
		t.Fatal("GetGatewayProfile must gate sensitive lifecycle fields behind if profileAuthorized (FIX-V292-SEC-02)")
	}
	for _, key := range []string{
		"binding_status",
		"identity_status",
		"key_identity_status",
		"bind_tx_hash",
		"bind_block_number",
	} {
		if !strings.Contains(body, "resp[\""+key+"\"] = ") {
			t.Fatalf("GetGatewayProfile must assign resp[%q] inside the proof-of-possession guard (GAP-1 / FIX-V292-SEC-02)", key)
		}
	}

	// 3. The guard must correctly place the assignments before the response is
	//    serialized (resp) — i.e. the assignments sit between the guard opening
	//    and the response.Success call that emits `resp`.
	guardIdx := strings.Index(body, "if profileAuthorized {")
	successIdx := strings.Index(body, "response.Success(w, r, resp)")
	if guardIdx < 0 {
		t.Fatal("if profileAuthorized guard not found (FIX-V292-SEC-02)")
	}
	if successIdx < guardIdx {
		t.Fatal("response.Success must run after the sensitive-field guard (FIX-V292-SEC-02)")
	}
	for _, key := range []string{
		"binding_status",
		"identity_status",
		"key_identity_status",
		"bind_tx_hash",
		"bind_block_number",
	} {
		aIdx := strings.Index(body, "resp[\""+key+"\"] = ")
		if aIdx < 0 || aIdx < guardIdx || aIdx > successIdx {
			t.Fatalf("resp[%q] assignment must be inside the proof-of-possession guard block (GAP-1 / FIX-V292-SEC-02)", key)
		}
	}
}

// TestFIXV292SEC02_ActiveGrantsStrippingPreserved verifies the NEW-GAP-D
// protection introduced by FIX-V292-SEC-01 is NOT regressed: the active_grants
// slice still initializes to a non-nil empty slice, and an unauthenticated /
// non-owning caller still receives an explicit AUTH_REQUIRED marker instead of
// the authorization status. Masking the lifecycle fields must not come at the
// cost of the already-closed authorization-surface gap.
func TestFIXV292SEC02_ActiveGrantsStrippingPreserved(t *testing.T) {
	body := extractHandlerBody(t, vehicleSource, "func (h *Handlers) GetGatewayProfile(")
	if !strings.Contains(body, "grants := []map[string]interface{}{}") {
		t.Fatal("GetGatewayProfile active_grants must still initialize to a non-nil empty slice (NEW-GAP-D / FIX-V292-SEC-01)")
	}
	if !strings.Contains(body, `authStatus = "AUTH_REQUIRED"`) {
		t.Fatal("GetGatewayProfile must still set AUTH_REQUIRED for an unauthenticated caller (NEW-GAP-D / FIX-V292-SEC-01)")
	}
	if !strings.Contains(body, "if !profileAuthorized {") {
		t.Fatal("GetGatewayProfile must still gate authorization-status derivation on proof-of-possession (NEW-GAP-D / FIX-V292-SEC-01)")
	}
}
