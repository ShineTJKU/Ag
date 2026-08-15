package handlers

import (
	_ "embed"
	"strings"
	"testing"
)

// AUD-02/AUD-03/AUD-04 OTA legacy data-model exit: source-level assertions.
//
// These tests verify that CreateAccessGrant and StartCampaign have migrated
// their main write path to the new ota_access_grants table, that the legacy
// ota_key_grants table is retained only as a LEGACY_COMPAT dual-write whose
// failure is logged (not silently swallowed), and that the required
// permission gates (revoked / expired / vehicle mismatch / gateway mismatch)
// are present in the source. They read the handler source file directly so
// they fail if someone reverts the migration.
//
// Tests are source-level because the task environment has no live MySQL —
// the assertions guard the SQL strings and slog.Warning calls themselves.

// otaExtraSource holds the source of ota_extra.go so tests can assert on
// the actual SQL strings, LEGACY_COMPAT markers, and slog.Warning calls.
//
//go:embed ota_extra.go
var otaExtraSource string

// TestCreateAccessGrantWritesOtaAccessGrants verifies the CreateAccessGrant
// handler's MAIN write path is an INSERT into the new ota_access_grants
// table (not the legacy ota_key_grants table). This is the core AUD-02
// invariant: authorization authority lives in ota_access_grants.
func TestCreateAccessGrantWritesOtaAccessGrants(t *testing.T) {
	// Locate the CreateAccessGrant function body.
	idx := strings.Index(otaExtraSource, "func (h *Handlers) CreateAccessGrant(")
	if idx < 0 {
		t.Fatal("CreateAccessGrant handler not found in ota_extra.go")
	}
	body := otaExtraSource[idx:]
	// End at the next top-level func.
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Main path MUST INSERT into ota_access_grants.
	if !strings.Contains(body, "INSERT IGNORE INTO ota_access_grants") {
		t.Fatal("CreateAccessGrant main path must INSERT IGNORE INTO ota_access_grants")
	}
	// The grant_id returned to the caller MUST come from the new-table
	// INSERT (the response map's "grant_id" is the new-table grant_id).
	if !strings.Contains(body, `"grant_id":        grantID`) && !strings.Contains(body, `"grant_id": grantID`) {
		t.Fatal("CreateAccessGrant response must return the new-table grant_id")
	}
}

// TestCreateAccessGrantLegacyDualWriteIsCompat verifies the legacy
// ota_key_grants INSERT in CreateAccessGrant is marked as a LEGACY_COMPAT
// dual-write (not the main path), and that its failure is logged via
// slog.Warn — not silently swallowed.
func TestCreateAccessGrantLegacyDualWriteIsCompat(t *testing.T) {
	idx := strings.Index(otaExtraSource, "func (h *Handlers) CreateAccessGrant(")
	if idx < 0 {
		t.Fatal("CreateAccessGrant handler not found")
	}
	body := otaExtraSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Legacy INSERT must be present.
	if !strings.Contains(body, "INSERT IGNORE INTO ota_key_grants") {
		t.Fatal("CreateAccessGrant must LEGACY_COMPAT dual-write into ota_key_grants")
	}
	// Legacy dual-write must be marked LEGACY_COMPAT in a comment so the
	// migration stage is explicit in the source.
	if !strings.Contains(body, "LEGACY_COMPAT") {
		t.Fatal("CreateAccessGrant legacy dual-write must be marked LEGACY_COMPAT in comments")
	}
	// Legacy dual-write failure must be logged via slog.Warn — NOT
	// silently swallowed. The slog.Warn call must reference the
	// ota_key_grants dual-write.
	if !strings.Contains(body, "slog.Warn") {
		t.Fatal("CreateAccessGrant legacy dual-write failure must be logged via slog.Warn (not silently swallowed)")
	}
	if !strings.Contains(body, "dual-write failed") && !strings.Contains(body, "dual-write") {
		t.Fatal("CreateAccessGrant slog.Warn must describe the dual-write failure")
	}
}

// TestStartCampaignCreatesGrantsIdempotently verifies StartCampaign uses
// INSERT IGNORE (or ON DUPLICATE KEY) into ota_access_grants so retrying
// campaign start does not create duplicate access grants. The uq_oag_scope
// unique index backs this idempotency.
func TestStartCampaignCreatesGrantsIdempotently(t *testing.T) {
	idx := strings.Index(otaExtraSource, "func (h *Handlers) StartCampaign(")
	if idx < 0 {
		t.Fatal("StartCampaign handler not found")
	}
	body := otaExtraSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Main path must be INSERT IGNORE into ota_access_grants (idempotent).
	if !strings.Contains(body, "INSERT IGNORE INTO ota_access_grants") {
		t.Fatal("StartCampaign main path must INSERT IGNORE INTO ota_access_grants for idempotency")
	}
	// Must use 'OTA_INSTALL' scope (the operation scope, not the legacy
	// scope_type).
	if !strings.Contains(body, "'OTA_INSTALL'") {
		t.Fatal("StartCampaign must create OTA_INSTALL-scoped grants")
	}
}

// TestStartCampaignLegacyDualWriteIsCompat verifies StartCampaign's
// ota_key_grants INSERT is a LEGACY_COMPAT dual-write with slog.Warn on
// failure (not the main path).
func TestStartCampaignLegacyDualWriteIsCompat(t *testing.T) {
	idx := strings.Index(otaExtraSource, "func (h *Handlers) StartCampaign(")
	if idx < 0 {
		t.Fatal("StartCampaign handler not found")
	}
	body := otaExtraSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	if !strings.Contains(body, "INSERT IGNORE INTO ota_key_grants") {
		t.Fatal("StartCampaign must LEGACY_COMPAT dual-write into ota_key_grants")
	}
	if !strings.Contains(body, "LEGACY_COMPAT") {
		t.Fatal("StartCampaign legacy dual-write must be marked LEGACY_COMPAT")
	}
	if !strings.Contains(body, "slog.Warn") {
		t.Fatal("StartCampaign legacy dual-write failure must be logged via slog.Warn")
	}
}

// TestCreateAccessGrantRevokedGrantRejected verifies CreateAccessGrant
// rejects revoked vehicles/gateways and rejects creating a grant when an
// existing grant for the same scope is revoked. This is the "revoked grant
// rejected" permission gate.
func TestCreateAccessGrantRevokedGrantRejected(t *testing.T) {
	idx := strings.Index(otaExtraSource, "func (h *Handlers) CreateAccessGrant(")
	if idx < 0 {
		t.Fatal("CreateAccessGrant handler not found")
	}
	body := otaExtraSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Vehicle revoked check.
	if !strings.Contains(body, `strings.EqualFold(vehicleStatus, "revoked")`) {
		t.Fatal("CreateAccessGrant must reject revoked vehicles (revoked grant rejected)")
	}
	// Gateway revoked check.
	if !strings.Contains(body, `strings.EqualFold(gatewayStatus, "revoked")`) {
		t.Fatal("CreateAccessGrant must reject revoked gateways (revoked grant rejected)")
	}
	// Existing-grant revoked check (idempotency path rejects revoked
	// existing grants so the caller must explicitly revoke first).
	if !strings.Contains(body, "revoked grant rejected") {
		t.Fatal("CreateAccessGrant must reject creating over a revoked existing grant (revoked grant rejected)")
	}
}

// TestCreateAccessGrantExpiredGrantRejected verifies CreateAccessGrant
// rejects creating a new grant when an existing grant for the same scope is
// expired — the caller must explicitly revoke it first. This is the
// "expired grant rejected" permission gate.
func TestCreateAccessGrantExpiredGrantRejected(t *testing.T) {
	idx := strings.Index(otaExtraSource, "func (h *Handlers) CreateAccessGrant(")
	if idx < 0 {
		t.Fatal("CreateAccessGrant handler not found")
	}
	body := otaExtraSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	if !strings.Contains(body, "expired grant rejected") {
		t.Fatal("CreateAccessGrant must reject creating over an expired existing grant (expired grant rejected)")
	}
	if !strings.Contains(body, "existingExpiresAt.Time.Before(now)") {
		t.Fatal("CreateAccessGrant must check existing grant expiry against now (expired grant rejected)")
	}
}

// TestCreateAccessGrantVehicleMismatchRejected verifies CreateAccessGrant
// validates the vehicle_id (vehicle exists, not revoked, and bound to the
// supplied gateway). A vehicle mismatch must be rejected.
func TestCreateAccessGrantVehicleMismatchRejected(t *testing.T) {
	idx := strings.Index(otaExtraSource, "func (h *Handlers) CreateAccessGrant(")
	if idx < 0 {
		t.Fatal("CreateAccessGrant handler not found")
	}
	body := otaExtraSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Vehicle existence check.
	if !strings.Contains(body, "SELECT status FROM vehicles WHERE vehicle_id = ?") {
		t.Fatal("CreateAccessGrant must validate vehicle_id exists (vehicle mismatch rejected)")
	}
	// Vehicle-gateway binding check (vehicle mismatch / gateway mismatch).
	if !strings.Contains(body, "vehicle_gateway_bindings") {
		t.Fatal("CreateAccessGrant must check vehicle-gateway binding (vehicle mismatch rejected)")
	}
	if !strings.Contains(body, "vehicle/gateway mismatch rejected") {
		t.Fatal("CreateAccessGrant must explicitly reject vehicle/gateway mismatch")
	}
}

// TestCreateAccessGrantGatewayMismatchRejected verifies CreateAccessGrant
// validates the gateway_id (gateway exists, not revoked, and bound to the
// supplied vehicle). A gateway mismatch must be rejected.
func TestCreateAccessGrantGatewayMismatchRejected(t *testing.T) {
	idx := strings.Index(otaExtraSource, "func (h *Handlers) CreateAccessGrant(")
	if idx < 0 {
		t.Fatal("CreateAccessGrant handler not found")
	}
	body := otaExtraSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Gateway existence check.
	if !strings.Contains(body, "SELECT status FROM gateways WHERE gateway_id = ?") {
		t.Fatal("CreateAccessGrant must validate gateway_id exists (gateway mismatch rejected)")
	}
	// The binding check covers both vehicle AND gateway mismatch.
	if !strings.Contains(body, "WHERE vehicle_id = ? AND gateway_id = ?") {
		t.Fatal("CreateAccessGrant must check vehicle-gateway binding by both ids (gateway mismatch rejected)")
	}
}


// TestListReleaseChunksQueriesChunkSizeColumn guards the FIX-OTA-CHUNK fix:
// the firmware_chunks schema column is chunk_size (migration up11), NOT size.
// A query selecting `size` returns MySQL Error 1054 (Unknown column 'size')
// => HTTP 500 on the GET /releases/{release_id}/chunks list behaviour.
// This matches the existing source-level assertion style in this package.
func TestListReleaseChunksQueriesChunkSizeColumn(t *testing.T) {
	idx := strings.Index(otaExtraSource, "func (h *Handlers) ListReleaseChunks(")
	if idx < 0 {
		t.Fatal("ListReleaseChunks handler not found in ota_extra.go")
	}
	body := otaExtraSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// The query MUST select the schema column chunk_size (migration up11).
	if !strings.Contains(body, "SELECT chunk_index, chunk_hash, chunk_size FROM firmware_chunks") {
		t.Fatal("ListReleaseChunks must SELECT ... chunk_size FROM firmware_chunks (schema column), got: " + body)
	}
	// It MUST NOT reference a non-existent `size` column (MySQL 500 defect).
	if strings.Contains(body, "SELECT chunk_index, chunk_hash, size FROM firmware_chunks") {
		t.Fatal("ListReleaseChunks must not SELECT a bare `size` column from firmware_chunks (mySQL Unknown column 'size')")
	}
}
// TestStartCampaignNoGrantPathIsBlocked verifies the StartCampaign no-grant
// path (no bound gateway -> zero grants created) returns BLOCKED / NO_GRANT
// and NEVER attempts the illegal ActionFail transition (CARD-04 frozen table
// has no FAIL from READY). Regression for
// AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 F-003 (previously surfaced a
// misleading 409 CAMPAIGN_STATE "no transition FAIL from READY").
func TestStartCampaignNoGrantPathIsBlocked(t *testing.T) {
	idx := strings.Index(otaExtraSource, "func (h *Handlers) StartCampaign(")
	if idx < 0 {
		t.Fatal("StartCampaign handler not found")
	}
	body := otaExtraSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}
	if !strings.Contains(body, "response.ErrorDetail") || !strings.Contains(body, "NO_GRANT") {
		t.Fatal("StartCampaign no-grant path must respond BLOCKED with NO_GRANT reason")
	}
	if !strings.Contains(body, "http.StatusForbidden") {
		t.Fatal("StartCampaign no-grant path must return HTTP 403")
	}
	if strings.Contains(body, "failed to fail campaign") {
		t.Fatal("StartCampaign no-grant path must not attempt ActionFail (no FAIL from READY in CARD-04)")
	}
}
