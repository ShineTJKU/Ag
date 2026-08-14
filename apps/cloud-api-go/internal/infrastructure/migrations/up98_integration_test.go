//go:build integration

// up98 real-DB migration verification (PRE-CPDL-SEC-01 identity:control
// permission seed).
//
// Runs the full chain up1..up98 against the REAL RM2 test MySQL and asserts:
//   - fresh database through up98 receives the identity:control permission
//   - the admin role is bound to it
//   - re-running up98 (idempotency) leaves exactly one row and one binding
package migrations

import (
	"database/sql"
	"testing"
)

func TestUp98RealDB(t *testing.T) {
	db, err := sql.Open("mysql", testMigrationDSN())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	resetSchema(t, db)
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := RunMigrations(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// 1. identity:control permission row exists exactly once.
	var permID int64
	err = db.QueryRow(`SELECT id FROM permissions WHERE permission_code = 'identity:control'`).Scan(&permID)
	if err != nil {
		t.Fatalf("identity:control permission missing after fresh migration: %v", err)
	}
	var permCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM permissions WHERE permission_code = 'identity:control'`).Scan(&permCount); err != nil {
		t.Fatalf("count permission: %v", err)
	}
	if permCount != 1 {
		t.Fatalf("identity:control permission count = %d, want 1", permCount)
	}

	// 2. Admin role is bound to it.
	var bindingCount int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM role_permissions rp
		JOIN roles r ON r.id = rp.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE r.role_code = 'admin' AND p.permission_code = 'identity:control'
	`).Scan(&bindingCount); err != nil {
		t.Fatalf("count admin binding: %v", err)
	}
	if bindingCount != 1 {
		t.Fatalf("admin role binding for identity:control = %d, want 1", bindingCount)
	}

	// 3. Idempotency: running up98 again leaves exactly one row + one binding.
	if err := up98(db); err != nil {
		t.Fatalf("up98 re-run: %v", err)
	}
	var permCount2 int
	if err := db.QueryRow(`SELECT COUNT(*) FROM permissions WHERE permission_code = 'identity:control'`).Scan(&permCount2); err != nil {
		t.Fatalf("count permission after re-run: %v", err)
	}
	if permCount2 != 1 {
		t.Fatalf("identity:control permission count after re-run = %d, want 1 (idempotent)", permCount2)
	}
	var bindingCount2 int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM role_permissions rp
		JOIN roles r ON r.id = rp.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE r.role_code = 'admin' AND p.permission_code = 'identity:control'
	`).Scan(&bindingCount2); err != nil {
		t.Fatalf("count admin binding after re-run: %v", err)
	}
	if bindingCount2 != 1 {
		t.Fatalf("admin binding after re-run = %d, want 1 (idempotent)", bindingCount2)
	}
}
