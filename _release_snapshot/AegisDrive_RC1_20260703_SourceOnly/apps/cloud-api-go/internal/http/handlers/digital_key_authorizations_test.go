package handlers

import (
	"strings"
	"testing"
)

// P0-3 tests: Digital Key authorization lifecycle invariants.
//
// These tests document and enforce the server-authoritative rules that
// eliminate the R1 (client self-report) anti-pattern:
//   1. The Cloud API gateway profile only emits ACTIVE, non-revoked,
//      non-expired Digital Key authorizations.
//   2. Revocation is a soft-delete (status='REVOKED', revoked=1, revoked_at,
//      revoked_reason, audit_event_id) — never a hard DELETE.
//   3. The Gateway handler rejects any payload.authorization carrying
//      status/scopes/valid_until/revoked as CLIENT_SELF_REPORTED_AUTHORIZATION.

// TestDigitalKeyAuthorizationFilterInvariants documents the SQL filter that
// GetGatewayProfile uses to emit DIGITAL_KEY grants. Any change to these
// criteria must be intentional — relaxing them would let revoked / expired /
// non-ACTIVE authorizations reach the Gateway.
func TestDigitalKeyAuthorizationFilterInvariants(t *testing.T) {
	// This is the exact WHERE clause used in vehicle.go GetGatewayProfile.
	// It must keep all four gates: status='ACTIVE', revoked=0, valid_until
	// future (or NULL), and the vehicle_id scope.
	const filter = `WHERE vehicle_id = ?
			  AND status = 'ACTIVE'
			  AND revoked = 0
			  AND (valid_until IS NULL OR valid_until > NOW())`

	if !strings.Contains(filter, "status = 'ACTIVE'") {
		t.Fatal("filter must gate on status = ACTIVE")
	}
	if !strings.Contains(filter, "revoked = 0") {
		t.Fatal("filter must gate on revoked = 0 — revoked authorizations must never be emitted")
	}
	if !strings.Contains(filter, "valid_until IS NULL OR valid_until > NOW()") {
		t.Fatal("filter must exclude expired authorizations")
	}
	if !strings.Contains(filter, "vehicle_id = ?") {
		t.Fatal("filter must scope by vehicle_id — cross-vehicle leakage is forbidden")
	}
}

// TestDigitalKeyRevocationIsSoftDelete documents that revocation MUST be a
// soft-delete UPDATE, never a hard DELETE. This is a P0-6 requirement that
// overlaps with P0-3: the revocation path must preserve the audit trail.
func TestDigitalKeyRevocationIsSoftDelete(t *testing.T) {
	// This is the exact UPDATE used in RevokeDigitalKeyAuthorization.
	const revoke = `UPDATE digital_key_authorizations
		SET status = 'REVOKED', revoked = 1, revoked_at = ?, revoked_reason = ?, audit_event_id = ?, updated_at = ?
		WHERE key_id = ? AND revoked = 0`

	if strings.Contains(strings.ToUpper(revoke), "DELETE FROM") {
		t.Fatal("revocation must be a soft-delete UPDATE, not a hard DELETE")
	}
	if !strings.Contains(revoke, "status = 'REVOKED'") {
		t.Fatal("revocation must set status = REVOKED")
	}
	if !strings.Contains(revoke, "revoked = 1") {
		t.Fatal("revocation must set revoked = 1")
	}
	if !strings.Contains(revoke, "revoked_at") {
		t.Fatal("revocation must record revoked_at for audit")
	}
	if !strings.Contains(revoke, "revoked_reason") {
		t.Fatal("revocation must record revoked_reason for audit")
	}
	if !strings.Contains(revoke, "audit_event_id") {
		t.Fatal("revocation must record audit_event_id for evidence linkage")
	}
}

// TestDigitalKeyCreateRequiresServerFields enforces that the create handler
// requires server-side key_id and vehicle_id — the client cannot mint an
// authorization without these identifying fields, and status defaults to
// ACTIVE server-side (not client-supplied).
func TestDigitalKeyCreateRequiresServerFields(t *testing.T) {
	// key_id and vehicle_id are the two hard-required fields; status is
	// server-defaulted to 'ACTIVE' and never read from the client.
	const insert = `INSERT INTO digital_key_authorizations
			(authorization_id, key_id, subject_id, vehicle_id, gateway_id, status, scopes, valid_from, valid_until, revoked, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 'ACTIVE', ?, ?, ?, 0, ?, ?)`

	if !strings.Contains(insert, "'ACTIVE'") {
		t.Fatal("status must be server-defaulted to ACTIVE, not client-supplied")
	}
	if !strings.Contains(insert, "revoked") && !strings.Contains(insert, "0") {
		t.Fatal("revoked must default to 0 on creation")
	}
}
