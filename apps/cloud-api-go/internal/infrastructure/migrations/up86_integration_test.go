//go:build integration

// up86 real-DB migration verification (RM2-07A Supplier Identity &
// Eligibility). Resets the schema, runs the full chain up1..up86 against a
// fresh database, then asserts:
//
//   - ota_suppliers exists with the RM2-D2 §50 columns (supplier_id /
//     identity_id / status / eligibility_profile_id / organization_digest /
//     created_at / updated_at);
//
//   - the status CHECK rejects an out-of-set value (no admin-role shortcut,
//     B1 fail-closed);
//
//   - UNIQUE uq_ota_suppliers_identity rejects a second supplier bound to the
//     same identity_id (one SUPPLIER identity);
//
//   - a second RunMigrations is a no-op (no duplicated objects).
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -tags=integration -run TestUp86RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp86RealDB(t *testing.T) {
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

	// 1. ota_suppliers exists with §50 columns.
	assertUp86Columns(t, db, "ota_suppliers",
		"supplier_id", "identity_id", "status", "eligibility_profile_id",
		"organization_digest", "created_at", "updated_at")

	// 2. status CHECK rejects an out-of-set status (fail-closed, no shortcut).
	if _, err := db.Exec(
		`INSERT INTO ota_suppliers (supplier_id, identity_id, status) VALUES (?, ?, ?)`,
		"S-86-1", "SUPPLIER_86_a", "ADMIN_ROLE"); err == nil {
		t.Fatalf("status CHECK must reject ADMIN_ROLE (admin-role-supplier shortcut, B1)")
	}
	if _, err := db.Exec(
		`INSERT INTO ota_suppliers (supplier_id, identity_id, status) VALUES (?, ?, ?)`,
		"S-86-2", "SUPPLIER_86_b", "REVOKED"); err != nil {
		t.Fatalf("valid status REVOKED insert: %v", err)
	}

	// 3. UNIQUE(identity_id): a second supplier row for the same identity is rejected.
	if _, err := db.Exec(
		`INSERT INTO ota_suppliers (supplier_id, identity_id, status) VALUES (?, ?, ?)`,
		"S-86-3", "SUPPLIER_86_b", "ACTIVE"); err == nil {
		t.Fatalf("uq_ota_suppliers_identity must reject duplicate identity_id")
	}

	// 4. Idempotent re-run is a no-op.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUp86Columns(t, db, "ota_suppliers", "supplier_id", "identity_id")
}

func assertUp86Columns(t *testing.T, db *sql.DB, table string, want ...string) {
	t.Helper()
	rows, err := db.Query(
		`SELECT COLUMN_NAME FROM information_schema.columns
		 WHERE table_schema = DATABASE() AND table_name = ?`, table)
	if err != nil {
		t.Fatalf("list columns of %s: %v", table, err)
	}
	defer rows.Close()
	have := map[string]bool{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatalf("scan column of %s: %v", table, err)
		}
		have[c] = true
	}
	for _, c := range want {
		if !have[c] {
			t.Fatalf("table %s missing column %q", table, c)
		}
	}
}
