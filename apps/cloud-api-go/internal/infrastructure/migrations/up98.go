package migrations

import (
	"database/sql"
	"fmt"
)

// up98 — PRE-CPDL-SEC-01: seed the identity:control permission that gates
// POST /api/v2/control/events (the /api/v2 group previously had NO
// authentication; the router now enforces JWT for all /api/v2 routes and
// requires identity:control for control-event ingress).
//
// Idempotent: INSERT IGNORE on the permission row, then bind it to the admin
// role if the admin role exists (INSERT IGNORE on the join table). Existing
// deployments that already ran up22 will not re-run that migration, so this
// backfills the new permission without touching any historical data.
func up98(db *sql.DB) error {
	const perm = "identity:control"

	// 1. Ensure the permission row exists (idempotent).
	if _, err := db.Exec(`INSERT IGNORE INTO permissions (permission_code) VALUES (?)`, perm); err != nil {
		return fmt.Errorf("up98: insert permission %s: %w", perm, err)
	}

	// 2. Bind to the admin role when present (idempotent).
	if _, err := db.Exec(`
		INSERT IGNORE INTO role_permissions (role_id, permission_id)
		SELECT r.id, p.id
		FROM roles r, permissions p
		WHERE r.role_code = 'admin' AND p.permission_code = ?
	`, perm); err != nil {
		return fmt.Errorf("up98: bind permission %s to admin role: %w", perm, err)
	}

	return nil
}
