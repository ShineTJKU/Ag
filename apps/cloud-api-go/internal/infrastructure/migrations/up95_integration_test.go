//go:build integration

// up95 real-DB migration verification (RM2-12B physical observation root).
// Runs the full chain up1..up95 against the REAL RM2 test MySQL, then asserts
// the v2x_physical_roots / v2x_root_bindings tables exist with the ADR-010
// D1/D9 columns and CHECK constraints, and that re-running migrations is
// idempotent.
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp95RealDB(t *testing.T) {
	db, err := sql.Open("mysql", testMigrationDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}

	resetSchema(t, db)
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	// 1. v2x_physical_roots exists with ADR-010 D1/D9 columns + status CHECK.
	assertUp93Columns(t, db, "v2x_physical_roots",
		"root_id", "vehicle_anchor_ref", "root_status", "binding_version", "created_at")

	// 2. v2x_root_bindings exists with the epoch-scoped membership + evidence type.
	assertUp93Columns(t, db, "v2x_root_bindings",
		"binding_id", "root_id", "gateway_id", "binding_epoch", "binding_evidence_type", "bound_at")

	// 3. Idempotent re-run.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations second pass: %v", err)
	}

	// 4. Status CHECK constraint rejects an invalid status (fail-closed).
	if _, err := db.Exec(`INSERT INTO v2x_physical_roots (root_id, vehicle_anchor_ref, root_status) VALUES ('r-invalid','v-invalid','BOGUS')`); err == nil {
		t.Fatalf("CHECK(root_status) must reject BOGUS status")
	}
}
