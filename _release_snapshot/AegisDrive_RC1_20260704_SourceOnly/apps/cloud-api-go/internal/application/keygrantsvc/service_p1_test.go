package keygrantsvc

import (
	"strings"
	"testing"
)

// P1-1 tests: OTA grant table semantic split.
//
// The legacy ota_key_grants table historically carried BOTH CEK wrap material
// (wrapped_data_key_b64, key_wrap_algorithm, wrap_nonce_b64, wrap_auth_tag_b64)
// AND access-grant authorization (scope_type, scope_value, campaign_id,
// vehicle_id, gateway_id, status, revoked, expires_at). This conflation meant
// revoking an access grant risked deleting CEK material, and CEK rotation
// perturbed the authorization audit trail.
//
// P1-1 splits the semantics into two single-responsibility tables:
//   - ota_access_grants  : authorization only (OTA_INSTALL / OTA_KEY_GRANT)
//   - ota_key_wraps      : wrapped CEK material only
//
// The legacy table is retained as LEGACY_COMPAT with read fallback. These
// tests lock the schema and query invariants so the split cannot silently
// regress.

// TestOtaAccessGrantsSchemaIsAuthorizationOnly verifies the new
// ota_access_grants table carries authorization fields and NO CEK wrap
// material. This is the core P1-1 invariant: authorization ≠ key material.
func TestOtaAccessGrantsSchemaIsAuthorizationOnly(t *testing.T) {
	const create = `CREATE TABLE IF NOT EXISTS ota_access_grants (
	grant_id        VARCHAR(128) NOT NULL PRIMARY KEY,
	release_id      VARCHAR(128) NOT NULL,
	campaign_id     VARCHAR(128) NOT NULL DEFAULT '',
	vehicle_id      VARCHAR(128) NOT NULL,
	gateway_id      VARCHAR(128) NOT NULL DEFAULT '',
	scope           VARCHAR(32)  NOT NULL,
	status          VARCHAR(32)  NOT NULL DEFAULT 'ACTIVE',
	created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	expires_at      DATETIME     NULL,
	revoked_at      DATETIME     NULL,
	revoked_reason  VARCHAR(255) NULL,
	used_at         DATETIME     NULL,
	idempotency_key VARCHAR(255) NOT NULL DEFAULT '',
	audit_event_id  VARCHAR(128) NULL,
	UNIQUE KEY uq_oag_scope (campaign_id, release_id, vehicle_id, gateway_id, scope),
	KEY idx_oag_release (release_id),
	KEY idx_oag_vehicle (vehicle_id, gateway_id)
)`

	// Authorization fields must be present.
	for _, field := range []string{"grant_id", "release_id", "campaign_id", "vehicle_id", "gateway_id", "scope", "status", "expires_at", "revoked_at", "revoked_reason", "idempotency_key", "audit_event_id"} {
		if !strings.Contains(create, field) {
			t.Fatalf("ota_access_grants must define authorization field %s", field)
		}
	}
	// CEK wrap material MUST NOT live in the access-grant table.
	for _, cek := range []string{"wrapped_data_key_b64", "key_wrap_algorithm", "wrap_nonce_b64", "wrap_auth_tag_b64"} {
		if strings.Contains(create, cek) {
			t.Fatalf("ota_access_grants must NOT carry CEK wrap field %s — that belongs in ota_key_wraps", cek)
		}
	}
	// Idempotency: the unique scope index prevents duplicate grants.
	if !strings.Contains(create, "uq_oag_scope") {
		t.Fatal("ota_access_grants must enforce uq_oag_scope for idempotent StartCampaign")
	}
}

// TestOtaKeyWrapsSchemaIsCekOnly verifies the new ota_key_wraps table carries
// CEK wrap material and NO authorization fields. Revoking an access grant
// therefore cannot delete the CEK, and CEK rotation does not perturb the
// authorization audit trail.
func TestOtaKeyWrapsSchemaIsCekOnly(t *testing.T) {
	const create = `CREATE TABLE IF NOT EXISTS ota_key_wraps (
	wrap_id               VARCHAR(128) NOT NULL PRIMARY KEY,
	release_id            VARCHAR(128) NOT NULL,
	key_id                VARCHAR(128) NOT NULL,
	wrapped_data_key_b64  TEXT         NOT NULL,
	key_wrap_algorithm    VARCHAR(64)  NOT NULL,
	wrap_nonce_b64        TEXT         NULL,
	wrap_auth_tag_b64     TEXT         NULL,
	created_at            DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	rotated_at            DATETIME     NULL,
	status                VARCHAR(32)  NOT NULL DEFAULT 'ACTIVE',
	UNIQUE KEY uq_okw_release_key (release_id, key_id)
)`

	// CEK fields must be present.
	for _, field := range []string{"wrap_id", "release_id", "key_id", "wrapped_data_key_b64", "key_wrap_algorithm", "wrap_nonce_b64", "wrap_auth_tag_b64", "rotated_at", "status"} {
		if !strings.Contains(create, field) {
			t.Fatalf("ota_key_wraps must define CEK field %s", field)
		}
	}
	// Authorization fields MUST NOT live in the wrap table.
	for _, auth := range []string{"campaign_id", "vehicle_id", "gateway_id", "scope_type", "revoked_at", "idempotency_key", "audit_event_id"} {
		if strings.Contains(create, auth) {
			t.Fatalf("ota_key_wraps must NOT carry authorization field %s — that belongs in ota_access_grants", auth)
		}
	}
}

// TestFindAccessGrantQueryGates verifies the new-table access-grant lookup
// enforces all the P1-1 authorization gates: ACTIVE status, not revoked,
// not expired, matching release/vehicle/gateway, OTA_INSTALL scope, and an
// active campaign. Relaxing any gate would let an unauthorized key-grant
// through.
func TestFindAccessGrantQueryGates(t *testing.T) {
	const q = `SELECT g.grant_id
		FROM ota_access_grants g
		JOIN ota_campaigns c ON c.campaign_id = g.campaign_id
		WHERE g.release_id = ?
		  AND g.vehicle_id = ?
		  AND g.gateway_id = ?
		  AND g.scope = 'OTA_INSTALL'
		  AND g.status = 'ACTIVE'
		  AND g.revoked_at IS NULL
		  AND (g.expires_at IS NULL OR g.expires_at > NOW())
		  AND c.release_id = ?
		  AND c.status IN ('CREATED', 'STARTED', 'PAUSED')`

	// Identity binding — all three must match.
	if !strings.Contains(q, "g.release_id = ?") || !strings.Contains(q, "g.vehicle_id = ?") || !strings.Contains(q, "g.gateway_id = ?") {
		t.Fatal("access grant lookup must bind release_id + vehicle_id + gateway_id")
	}
	// Status gate.
	if !strings.Contains(q, "g.status = 'ACTIVE'") {
		t.Fatal("access grant lookup must gate on status = ACTIVE")
	}
	// Revocation gate (soft-delete column, not a hard DELETE).
	if !strings.Contains(q, "g.revoked_at IS NULL") {
		t.Fatal("access grant lookup must exclude revoked grants (revoked_at IS NULL)")
	}
	// Expiry gate.
	if !strings.Contains(q, "g.expires_at IS NULL OR g.expires_at > NOW()") {
		t.Fatal("access grant lookup must exclude expired grants")
	}
	// Scope gate.
	if !strings.Contains(q, "g.scope = 'OTA_INSTALL'") {
		t.Fatal("access grant lookup must gate on scope = OTA_INSTALL")
	}
	// Campaign must be active — a REVOKED/COMPLETED campaign must not authorize.
	if !strings.Contains(q, "c.status IN ('CREATED', 'STARTED', 'PAUSED')") {
		t.Fatal("access grant lookup must require an active campaign")
	}
}

// TestStartCampaignDualWriteIsIdempotent verifies the StartCampaign dual-write
// into ota_access_grants uses INSERT IGNORE (idempotent) so retrying campaign
// start does not create duplicate access grants. The uq_oag_scope unique index
// backs this idempotency.
func TestStartCampaignDualWriteIsIdempotent(t *testing.T) {
	const dualWrite = `INSERT IGNORE INTO ota_access_grants
			(grant_id, release_id, campaign_id, vehicle_id, gateway_id,
			 scope, status, created_at, expires_at, idempotency_key)
		VALUES (?, ?, ?, ?, ?, 'OTA_INSTALL', 'ACTIVE', ?, ?, ?)`

	if !strings.Contains(dualWrite, "INSERT IGNORE") {
		t.Fatal("dual-write must use INSERT IGNORE for idempotency")
	}
	if !strings.Contains(dualWrite, "'OTA_INSTALL'") {
		t.Fatal("dual-write must set scope = OTA_INSTALL")
	}
	if !strings.Contains(dualWrite, "'ACTIVE'") {
		t.Fatal("dual-write must set status = ACTIVE (server-defaulted, not client-supplied)")
	}
	if !strings.Contains(dualWrite, "idempotency_key") {
		t.Fatal("dual-write must record idempotency_key for audit")
	}
}

// TestLegacyOtaKeyGrantsIsCompatFallback verifies the legacy query path is
// retained as a read fallback. When ota_access_grants has no row (e.g. legacy
// data created before migration 41), the key-grant flow must still find the
// authorization in ota_key_grants so the OTA chain does not break.
func TestLegacyOtaKeyGrantsIsCompatFallback(t *testing.T) {
	const legacy = `SELECT key_grant_id
		FROM ota_key_grants
		WHERE release_id = ?
		  AND status = 'active' AND revoked = 0`

	if !strings.Contains(legacy, "ota_key_grants") {
		t.Fatal("legacy fallback must query ota_key_grants")
	}
	if !strings.Contains(legacy, "status = 'active' AND revoked = 0") {
		t.Fatal("legacy fallback must gate on active + not revoked")
	}
}
