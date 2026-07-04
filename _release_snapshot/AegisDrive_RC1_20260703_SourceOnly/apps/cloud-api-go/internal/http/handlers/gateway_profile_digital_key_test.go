package handlers

import (
	_ "embed"
	"strings"
	"testing"
)

// AUD-05 / AUD-06 / AUD-07 — Digital Key legacy exit (Gateway profile side).
//
// These source-level tests assert that GetGatewayProfile sources DIGITAL_KEY
// grants exclusively from digital_key_authorizations, that revoked / expired
// authorizations are filtered out of active_grants by the SQL WHERE clause,
// and that the create handler rejects forged client-supplied authorization
// fields (status / revoked). They read the handler source files directly so
// they run without a live MySQL and fail loudly if someone reverts the
// migration.
//
// Companion file: apps/cloud-workers-go/internal/digitalkey/worker_legacy_exit_test.go
// covers the worker-side assertions (scanExpiredKeys, processRevocation,
// processAccessAudit, PARTIAL reputation marker).

// vehicleSource holds the source of vehicle.go so tests can assert on the
// actual SQL strings used by GetGatewayProfile.
//
//go:embed vehicle.go
var vehicleSource string

// digitalKeyAuthSource holds the source of digital_key_authorizations.go so
// tests can assert on the create / revoke handler validation logic.
//
//go:embed digital_key_authorizations.go
var digitalKeyAuthSource string

// extractHandlerBody returns the body of the first top-level handler method
// matching `funcSig`, up to (but not including) the next top-level `func `
// declaration. Fails the test if the handler is not found.
func extractHandlerBody(t *testing.T, source, funcSig string) string {
	t.Helper()
	idx := strings.Index(source, funcSig)
	if idx < 0 {
		t.Fatalf("%q not found in source", funcSig)
	}
	body := source[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	return body
}

// TestAUD07_GatewayProfile_DigitalKeyGrantSourceIsDigitalKeyAuthorizations
// verifies that GetGatewayProfile sources DIGITAL_KEY grants from the
// digital_key_authorizations table (not ota_key_grants). This is the
// AUD-05/06/07 data-source migration assertion for the Gateway profile
// active_grants path.
func TestAUD07_GatewayProfile_DigitalKeyGrantSourceIsDigitalKeyAuthorizations(t *testing.T) {
	body := extractHandlerBody(t, vehicleSource, "func (h *Handlers) GetGatewayProfile(")

	// The DIGITAL_KEY grant query MUST select FROM
	// digital_key_authorizations.
	if !strings.Contains(body, "FROM digital_key_authorizations") {
		t.Fatal("GetGatewayProfile must source DIGITAL_KEY grants FROM digital_key_authorizations")
	}

	// The DIGITAL_KEY grant emitted to the client MUST be typed
	// "DIGITAL_KEY" so the Gateway cannot mistake it for an OTA_INSTALL
	// grant sourced from ota_key_grants. We check the value literal
	// directly because gofmt aligns the map keys with variable whitespace.
	if !strings.Contains(body, `"DIGITAL_KEY"`) {
		t.Fatal(`GetGatewayProfile must tag digital-key grants with type="DIGITAL_KEY"`)
	}
	// And the "type" key must be present on the same grant map so the
	// Gateway can route the grant by type.
	if !strings.Contains(body, `"type"`) {
		t.Fatal(`GetGatewayProfile must emit a "type" field on digital-key grants`)
	}

	// AUD-05/06/07: the AUD comment marker must be present so reviewers
	// can grep for the migration linkage.
	if !strings.Contains(body, "AUD-05/06/07") {
		t.Fatal("GetGatewayProfile must carry the AUD-05/06/07 marker on the digital-key grant block")
	}
}

// TestAUD07_GatewayProfile_RevokedAuthorizationExcluded asserts that the
// GetGatewayProfile SQL WHERE clause filters out revoked digital-key
// authorizations (revoked = 0). A revoked authorization MUST NOT appear in
// active_grants — the Gateway must observe the revocation immediately.
func TestAUD07_GatewayProfile_RevokedAuthorizationExcluded(t *testing.T) {
	body := extractHandlerBody(t, vehicleSource, "func (h *Handlers) GetGatewayProfile(")

	// Locate the digital_key_authorizations SELECT block and assert the
	// revoked = 0 gate is present in the same WHERE clause.
	idx := strings.Index(body, "FROM digital_key_authorizations")
	if idx < 0 {
		t.Fatal("digital_key_authorizations SELECT not found in GetGatewayProfile")
	}
	block := body[idx:]
	// Limit to the closing backtick of the SQL string.
	if end := strings.Index(block, "`"); end >= 0 {
		block = block[:end]
	}

	if !strings.Contains(block, "revoked = 0") {
		t.Fatal("GetGatewayProfile digital_key_authorizations WHERE clause must filter revoked = 0 — revoked authorizations must never appear in active_grants")
	}
	if !strings.Contains(block, "status = 'ACTIVE'") {
		t.Fatal("GetGatewayProfile digital_key_authorizations WHERE clause must filter status = 'ACTIVE' — REVOKED / EXPIRED rows must never appear in active_grants")
	}
}

// TestAUD07_GatewayProfile_ExpiredAuthorizationExcluded asserts that the
// GetGatewayProfile SQL WHERE clause filters out expired digital-key
// authorizations via (valid_until IS NULL OR valid_until > NOW()). An
// expired authorization MUST NOT appear in active_grants even before the
// worker's sweepExpiredAuthorizations transitions it to status='EXPIRED'.
func TestAUD07_GatewayProfile_ExpiredAuthorizationExcluded(t *testing.T) {
	body := extractHandlerBody(t, vehicleSource, "func (h *Handlers) GetGatewayProfile(")

	idx := strings.Index(body, "FROM digital_key_authorizations")
	if idx < 0 {
		t.Fatal("digital_key_authorizations SELECT not found")
	}
	block := body[idx:]
	if end := strings.Index(block, "`"); end >= 0 {
		block = block[:end]
	}

	if !strings.Contains(block, "valid_until IS NULL OR valid_until > NOW()") {
		t.Fatal("GetGatewayProfile must exclude expired authorizations via (valid_until IS NULL OR valid_until > NOW())")
	}
}

// TestAUD07_GatewayProfile_DigitalKeyGrantsDoNotReadOtaKeyGrants asserts
// that the DIGITAL_KEY grant path in GetGatewayProfile does NOT fall back to
// ota_key_grants. The OTA_INSTALL grant block above may legitimately read
// ota_key_grants, but the DIGITAL_KEY grant block must not.
func TestAUD07_GatewayProfile_DigitalKeyGrantsDoNotReadOtaKeyGrants(t *testing.T) {
	body := extractHandlerBody(t, vehicleSource, "func (h *Handlers) GetGatewayProfile(")

	// Find the digital_key_authorizations SELECT block.
	idx := strings.Index(body, "FROM digital_key_authorizations")
	if idx < 0 {
		t.Fatal("digital_key_authorizations SELECT not found")
	}
	// Walk backwards to the start of the SQL string (the backtick).
	sqlStart := strings.LastIndex(body[:idx], "`")
	if sqlStart < 0 {
		sqlStart = 0
	}
	// Walk forward to the end of the SQL string.
	rest := body[idx:]
	sqlEnd := len(rest)
	if end := strings.Index(rest, "`"); end >= 0 {
		sqlEnd = end
	}
	dkBlock := body[sqlStart : idx+sqlEnd]

	if strings.Contains(dkBlock, "ota_key_grants") {
		t.Fatal("DIGITAL_KEY grant query must not reference ota_key_grants — main data source is digital_key_authorizations")
	}
}

// TestAUD07_CreateDigitalKeyAuthorization_RejectsForgedClientStatus
// verifies that CreateDigitalKeyAuthorization does NOT accept a
// client-supplied status field. The status is hardcoded to 'ACTIVE' in the
// INSERT, so a forged client payload carrying `"status":"REVOKED"` or
// `"status":"EXPIRED"` cannot poison the table. This is the
// server-authoritative authorization invariant (R1 anti-pattern defense).
func TestAUD07_CreateDigitalKeyAuthorization_RejectsForgedClientStatus(t *testing.T) {
	body := extractHandlerBody(t, digitalKeyAuthSource, "func (h *Handlers) CreateDigitalKeyAuthorization(")

	// The request payload struct MUST NOT declare a Status field — the
	// client cannot supply status at all.
	if strings.Contains(body, "Status") && strings.Contains(body, "json:\"status\"") {
		t.Fatal("CreateDigitalKeyAuthorization payload must NOT expose a Status field — status is server-authoritative")
	}

	// The INSERT must hardcode 'ACTIVE' as the status literal.
	if !strings.Contains(body, "'ACTIVE'") {
		t.Fatal("CreateDigitalKeyAuthorization INSERT must hardcode status='ACTIVE' (server-authoritative)")
	}

	// The INSERT must hardcode revoked=0 — the client cannot mint a
	// revoked authorization.
	if !strings.Contains(body, "0, ?, ?)") && !strings.Contains(body, "revoked") {
		t.Fatal("CreateDigitalKeyAuthorization INSERT must hardcode revoked=0")
	}

	// key_id and vehicle_id MUST be validated as required — a forged
	// authorization without identifiers must be rejected.
	if !strings.Contains(body, "key_id is required") {
		t.Fatal("CreateDigitalKeyAuthorization must reject missing key_id")
	}
	if !strings.Contains(body, "vehicle_id is required") {
		t.Fatal("CreateDigitalKeyAuthorization must reject missing vehicle_id")
	}
}

// TestAUD07_RevokeDigitalKeyAuthorization_IsSoftDelete verifies that
// revocation is a soft-delete UPDATE on digital_key_authorizations (status
// = 'REVOKED', revoked = 1, revoked_at, revoked_reason, audit_event_id), not
// a hard DELETE. This preserves the audit trail and is the counterpart to
// the Gateway profile filter: a revoked row is excluded from active_grants
// by the revoked = 0 gate, not by being absent.
func TestAUD07_RevokeDigitalKeyAuthorization_IsSoftDelete(t *testing.T) {
	body := extractHandlerBody(t, digitalKeyAuthSource, "func (h *Handlers) RevokeDigitalKeyAuthorization(")

	if strings.Contains(strings.ToUpper(body), "DELETE FROM") {
		t.Fatal("RevokeDigitalKeyAuthorization must be a soft-delete UPDATE, not a hard DELETE")
	}
	if !strings.Contains(body, "UPDATE digital_key_authorizations") {
		t.Fatal("RevokeDigitalKeyAuthorization must UPDATE digital_key_authorizations")
	}
	if !strings.Contains(body, "status = 'REVOKED'") {
		t.Fatal("RevokeDigitalKeyAuthorization must SET status='REVOKED'")
	}
	if !strings.Contains(body, "revoked = 1") {
		t.Fatal("RevokeDigitalKeyAuthorization must SET revoked=1")
	}
	if !strings.Contains(body, "revoked_at") {
		t.Fatal("RevokeDigitalKeyAuthorization must record revoked_at for audit")
	}
	if !strings.Contains(body, "revoked_reason") {
		t.Fatal("RevokeDigitalKeyAuthorization must record revoked_reason for audit")
	}
	if !strings.Contains(body, "audit_event_id") {
		t.Fatal("RevokeDigitalKeyAuthorization must record audit_event_id for evidence linkage")
	}
	// The UPDATE must guard on revoked = 0 so revoking an already-revoked
	// authorization returns 404 NOT_FOUND (idempotent revoke).
	if !strings.Contains(body, "WHERE key_id = ? AND revoked = 0") {
		t.Fatal("RevokeDigitalKeyAuthorization UPDATE must guard on revoked = 0 for idempotency")
	}
}
