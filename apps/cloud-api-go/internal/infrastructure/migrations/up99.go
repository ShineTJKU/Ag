package migrations

import (
	"database/sql"
	"fmt"
)

// up99 — PRE-CPDL-RBAC-03: seed the backend-enforced RequirePermission points
// for the Digital Key / V2X / OTA / Governance / Audit read+write surface that
// previously carried JWT only (no permission gate).
//
// Additive only — this migration NEVER modifies historical rows or the
// up22 seed; it follows the exact up98 (seed_identity_control_permission)
// pattern: INSERT IGNORE each new permission row, then bind every new
// permission to the admin role (INSERT IGNORE via a SELECT join). Existing
// deployments that already ran up22 keep their admin role binding; fresh
// deployments get the bindings here.
//
// New permissions (domain:action, consistent with the up22 taxonomy):
//
//	digital-key:read    — DK reads (status / authorizations list / ops reads)
//	digital-key:operate — DK non-revoke writes (authz create, ops request +
//	                      decision, offline lease issue/reconcile)
//	digital-key:revoke  — DK revoke writes (ops grant revoke, authz revoke)
//	v2x:read            — V2X reads (candidates / reputation / ops reads)
//	v2x:manage          — V2X writes (ingest, action, support, clear)
//	ota:manage          — OTA campaign/lifecycle writes not covered by the
//	                      existing ota:upload/publish/revoke/anchor points
//	identity:read       — identity reads (governance identities, v2 control
//	                      subject read)
//	binding:revoke      — binding/authorization revocation
//	                      (POST /governance/authorizations/{id}/revoke)
//
// Existing permissions (up22) are reused as-is: ota:upload/publish/revoke/
// anchor/read, governance:read/write, evidence:read/write, audit:read,
// user:manage, vehicle:manage, gateway:manage, fleet:read. identity:control
// (up98) stays containment-only — this migration does not extend its
// semantics.
func up99(db *sql.DB) error {
	perms := []string{
		"digital-key:read",
		"digital-key:operate",
		"digital-key:revoke",
		"v2x:read",
		"v2x:manage",
		"ota:manage",
		"identity:read",
		"binding:revoke",
	}

	for _, p := range perms {
		// 1. Ensure the permission row exists (idempotent).
		if _, err := db.Exec(`INSERT IGNORE INTO permissions (permission_code) VALUES (?)`, p); err != nil {
			return fmt.Errorf("up99: insert permission %s: %w", p, err)
		}
		// 2. Bind to the admin role when present (idempotent).
		if _, err := db.Exec(`
			INSERT IGNORE INTO role_permissions (role_id, permission_id)
			SELECT r.id, p.id
			FROM roles r, permissions p
			WHERE r.role_code = 'admin' AND p.permission_code = ?
		`, p); err != nil {
			return fmt.Errorf("up99: bind permission %s to admin role: %w", p, err)
		}
	}

	return nil
}
