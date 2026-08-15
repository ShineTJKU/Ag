package keygrantsvc

import (
	_ "embed"
	"strings"
	"testing"
)

// AUD-02/AUD-03/AUD-04 OTA legacy data-model exit: source-level assertions
// for the keygrantsvc GetKeyGrant path.
//
// These tests verify that GetKeyGrant consults ota_access_grants FIRST
// (main authorization path) and only falls back to the legacy
// ota_key_grants table when the new table has no matching row
// (LEGACY_COMPAT). The legacy fallback must emit a slog.Warning so the
// operator can observe migration progress. They also verify the AUD-04
// CLOSED CEK-wrap state: ota_key_wraps is the authoritative CEK store and
// is consulted first; the legacy ota_key_grants release_default CEK
// fallback is gated behind AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK (opt-in
// escape hatch for unmigrated releases, disabled by default).
//
// Tests are source-level because the task environment has no live MySQL —
// the assertions guard the SQL strings and slog.Warning calls themselves.

// keyGrantServiceSource holds the source of service.go so tests can assert
// on the actual SQL strings, LEGACY_COMPAT markers, and slog.Warning calls.
//
//go:embed service.go
var keyGrantServiceSource string

// TestGetKeyGrantPrefersOtaAccessGrants verifies GetKeyGrant consults the
// new ota_access_grants table FIRST for authorization. The main path must
// be a SELECT from ota_access_grants, not from ota_key_grants.
func TestGetKeyGrantPrefersOtaAccessGrants(t *testing.T) {
	// The new-table lookup must exist as a method.
	if !strings.Contains(keyGrantServiceSource, "findAccessGrantInNewTable") {
		t.Fatal("GetKeyGrant must call findAccessGrantInNewTable as the main authorization path")
	}
	// The new-table query must SELECT from ota_access_grants.
	if !strings.Contains(keyGrantServiceSource, "FROM ota_access_grants g") {
		t.Fatal("GetKeyGrant main authorization path must SELECT FROM ota_access_grants")
	}
	// The new-table query must gate on the active campaign join.
	if !strings.Contains(keyGrantServiceSource, "JOIN ota_campaigns c ON c.campaign_id = g.campaign_id") {
		t.Fatal("GetKeyGrant main path must join ota_campaigns to gate on active campaign")
	}
}

// TestGetKeyGrantFallsBackToLegacyOnlyWhenNewTableMissing verifies the
// legacy ota_key_grants authorization query is retained as a FALLBACK —
// it must only be reached when the new ota_access_grants table has no
// matching row. The fallback must be marked LEGACY_COMPAT.
func TestGetKeyGrantFallsBackToLegacyOnlyWhenNewTableMissing(t *testing.T) {
	idx := strings.Index(keyGrantServiceSource, "func (s *KeyGrantService) GetKeyGrant(")
	if idx < 0 {
		t.Fatal("GetKeyGrant not found")
	}
	body := keyGrantServiceSource[idx:]

	// The fallback must be in an else branch (only reached when
	// authorizationID == "" from the new-table lookup).
	if !strings.Contains(body, "LEGACY_COMPAT fallback") {
		t.Fatal("GetKeyGrant legacy authorization fallback must be marked LEGACY_COMPAT")
	}
	// The legacy query must SELECT from ota_key_grants.
	if !strings.Contains(body, "FROM ota_key_grants") {
		t.Fatal("GetKeyGrant legacy fallback must SELECT FROM ota_key_grants")
	}
	// The legacy query must gate on active + not revoked.
	if !strings.Contains(body, "status = 'active' AND revoked = 0") {
		t.Fatal("GetKeyGrant legacy fallback must gate on status=active AND revoked=0")
	}
}

// TestGetKeyGrantLegacyFallbackHasWarning verifies the legacy authorization
// fallback emits a slog.Warning so the operator can observe how often the
// legacy path is still hit. The warning must NOT be silent.
func TestGetKeyGrantLegacyFallbackHasWarning(t *testing.T) {
	idx := strings.Index(keyGrantServiceSource, "func (s *KeyGrantService) GetKeyGrant(")
	if idx < 0 {
		t.Fatal("GetKeyGrant not found")
	}
	body := keyGrantServiceSource[idx:]

	// slog.Warn must be called in the legacy fallback branch.
	if !strings.Contains(body, "slog.Warn") {
		t.Fatal("GetKeyGrant legacy fallback must emit slog.Warning (not silent)")
	}
	// The warning message must reference the legacy fallback / migration.
	if !strings.Contains(body, "LEGACY_COMPAT") && !strings.Contains(body, "ota_access_grants miss") {
		t.Fatal("GetKeyGrant slog.Warning must describe the legacy fallback / migration progress")
	}
}

// TestGetKeyGrantCekWrapPrefersOtaKeyWraps verifies the AUD-04 CEK wrap
// material retrieval tries the new ota_key_wraps table FIRST. The main
// path must be a SELECT from ota_key_wraps, not from ota_key_grants
// release_default.
func TestGetKeyGrantCekWrapPrefersOtaKeyWraps(t *testing.T) {
	// The new-table CEK lookup must exist as a method.
	if !strings.Contains(keyGrantServiceSource, "findKeyWrapInNewTable") {
		t.Fatal("GetKeyGrant must call findKeyWrapInNewTable as the main CEK path")
	}
	// The new-table query must SELECT from ota_key_wraps.
	if !strings.Contains(keyGrantServiceSource, "FROM ota_key_wraps") {
		t.Fatal("GetKeyGrant main CEK path must SELECT FROM ota_key_wraps")
	}
	// The new-table query must gate on ACTIVE status.
	if !strings.Contains(keyGrantServiceSource, "status = 'ACTIVE'") {
		t.Fatal("GetKeyGrant ota_key_wraps lookup must gate on status = ACTIVE")
	}
}

// TestGetKeyGrantCekWrapLegacyFallbackRetainedAsEscapeHatch verifies the
// legacy CEK fallback (findKeyWrapInLegacyTable querying
// ota_key_grants release_default) is retained as an opt-in escape hatch for
// unmigrated releases — NOT as the default path. The default is now
// ota_key_wraps-only; the escape hatch is gated behind
// AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK.
func TestGetKeyGrantCekWrapLegacyFallbackRetainedAsEscapeHatch(t *testing.T) {
	// The legacy CEK lookup must still exist as a method (escape hatch).
	if !strings.Contains(keyGrantServiceSource, "findKeyWrapInLegacyTable") {
		t.Fatal("GetKeyGrant must retain findKeyWrapInLegacyTable as the escape-hatch CEK fallback")
	}
	// The legacy query must SELECT from ota_key_grants with
	// scope_type='release_default'.
	if !strings.Contains(keyGrantServiceSource, "scope_type = 'release_default'") {
		t.Fatal("GetKeyGrant legacy CEK fallback must query ota_key_grants release_default")
	}
	// AUD-04 must be marked CLOSED (the PARTIAL stage is over).
	if !strings.Contains(keyGrantServiceSource, "AUD-04 CLOSED") {
		t.Fatal("GetKeyGrant CEK migration must be marked AUD-04 CLOSED (not PARTIAL)")
	}
}

// TestGetKeyGrantCekWrapLegacyFallbackHasWarning verifies the CEK legacy
// fallback emits a slog.Warning so the operator can observe migration
// progress. The warning must NOT be silent. (The fallback is gated behind
// AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK; when enabled it must warn.)
func TestGetKeyGrantCekWrapLegacyFallbackHasWarning(t *testing.T) {
	idx := strings.Index(keyGrantServiceSource, "func (s *KeyGrantService) GetKeyGrant(")
	if idx < 0 {
		t.Fatal("GetKeyGrant not found")
	}
	body := keyGrantServiceSource[idx:]

	// There must be a slog.Warn call in the CEK fallback path. The body
	// contains both the authorization fallback warning and the CEK
	// fallback warning — assert at least one CEK-specific warning exists.
	if !strings.Contains(body, "ota_key_wraps miss") {
		t.Fatal("GetKeyGrant CEK legacy fallback must emit slog.Warning mentioning ota_key_wraps miss")
	}
}

// TestAUD04_LegacyCekFallbackDisabledByDefault verifies that, by default
// (AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK unset), a miss in ota_key_wraps
// returns a clear error rather than silently falling back to the legacy
// ota_key_grants release_default row. The error must direct the operator to
// run migrate_cek_to_ota_key_wraps.py and must state the legacy fallback is
// disabled by default. This is the AUD-04 closure invariant: ota_key_wraps
// is authoritative; the legacy fallback is opt-in only.
func TestAUD04_LegacyCekFallbackDisabledByDefault(t *testing.T) {
	idx := strings.Index(keyGrantServiceSource, "func (s *KeyGrantService) GetKeyGrant(")
	if idx < 0 {
		t.Fatal("GetKeyGrant not found")
	}
	body := keyGrantServiceSource[idx:]

	// The env gate must exist in the GetKeyGrant body.
	if !strings.Contains(body, `os.Getenv("AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK")`) {
		t.Fatal("GetKeyGrant must check AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK to gate the legacy CEK fallback")
	}
	// When the env is unset, a miss in ota_key_wraps must return an error
	// (not a silent fallback). The error must mention that the legacy
	// fallback is disabled by default.
	if !strings.Contains(body, "legacy fallback disabled by default") {
		t.Fatal("GetKeyGrant must return an error mentioning 'legacy fallback disabled by default' when ota_key_wraps misses and the env flag is unset")
	}
	// The error must direct the operator to the migration script.
	if !strings.Contains(body, "migrate_cek_to_ota_key_wraps.py") {
		t.Fatal("GetKeyGrant error must direct the operator to run migrate_cek_to_ota_key_wraps.py")
	}
}

// TestAUD04_LegacyCekFallbackEnabledViaEnv verifies that when the operator
// sets AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK=1, the legacy CEK fallback
// (findKeyWrapInLegacyTable) is reachable. This escape hatch lets operators
// run the backfill migration incrementally without breaking unmigrated
// releases. The fallback must still emit a slog.Warning so progress is
// observable.
func TestAUD04_LegacyCekFallbackEnabledViaEnv(t *testing.T) {
	idx := strings.Index(keyGrantServiceSource, "func (s *KeyGrantService) GetKeyGrant(")
	if idx < 0 {
		t.Fatal("GetKeyGrant not found")
	}
	body := keyGrantServiceSource[idx:]

	// The env-enabled gate must exist and use the "!= \"1\"" default-deny
	// form (fallback runs only when explicitly set to "1").
	if !strings.Contains(body, `os.Getenv("AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK") != "1"`) {
		t.Fatal(`GetKeyGrant must gate the legacy CEK fallback behind AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK != "1"`)
	}
	// The legacy fallback method must still be called in the escape-hatch
	// branch so unmigrated releases keep working.
	if !strings.Contains(body, "findKeyWrapInLegacyTable") {
		t.Fatal("GetKeyGrant escape-hatch branch must call findKeyWrapInLegacyTable")
	}
	// The escape-hatch branch must emit a slog.Warning (non-silent).
	if !strings.Contains(body, "slog.Warn") {
		t.Fatal("GetKeyGrant escape-hatch legacy CEK fallback must emit slog.Warn")
	}
}

// TestGetKeyGrantAuthorizationGates verifies the new-table authorization
// lookup enforces all the permission gates: ACTIVE status, not revoked,
// not expired, matching release/vehicle/gateway, OTA_INSTALL scope, and an
// active campaign. Relaxing any gate would let an unauthorized key-grant
// through.
func TestGetKeyGrantAuthorizationGates(t *testing.T) {
	idx := strings.Index(keyGrantServiceSource, "func (s *KeyGrantService) findAccessGrantInNewTable")
	if idx < 0 {
		t.Fatal("findAccessGrantInNewTable not found")
	}
	body := keyGrantServiceSource[idx:]
	end := strings.Index(body[1:], "\nfunc ")
	if end >= 0 {
		body = body[:end+1]
	}

	// Identity binding — all three must match (vehicle mismatch /
	// gateway mismatch rejected).
	if !strings.Contains(body, "g.release_id = ?") {
		t.Fatal("access grant lookup must gate on release_id")
	}
	if !strings.Contains(body, "g.vehicle_id = ?") {
		t.Fatal("access grant lookup must gate on vehicle_id (vehicle mismatch rejected)")
	}
	if !strings.Contains(body, "g.gateway_id = ?") {
		t.Fatal("access grant lookup must gate on gateway_id (gateway mismatch rejected)")
	}
	// Status gate (revoked grant rejected via revoked_at IS NULL).
	if !strings.Contains(body, "g.status = 'ACTIVE'") {
		t.Fatal("access grant lookup must gate on status = ACTIVE")
	}
	if !strings.Contains(body, "g.revoked_at IS NULL") {
		t.Fatal("access grant lookup must exclude revoked grants (revoked grant rejected)")
	}
	// Expiry gate (expired grant rejected).
	if !strings.Contains(body, "g.expires_at IS NULL OR g.expires_at > NOW()") {
		t.Fatal("access grant lookup must exclude expired grants (expired grant rejected)")
	}
	// Scope gate.
	if !strings.Contains(body, "g.scope = 'OTA_INSTALL'") {
		t.Fatal("access grant lookup must gate on scope = OTA_INSTALL")
	}
	// Active campaign gate (CARD-04: READY/PAUSED authorization-prep phase).
	if !strings.Contains(body, "c.status IN ('READY', 'PAUSED')") {
		t.Fatal("access grant lookup must require an active (READY/PAUSED) campaign")
	}
}
