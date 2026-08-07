//go:build integration

// WP3 up70 real-DB migration verification (quality gate B: migration must run
// the real DDL against an isolated test MySQL).
//
// REQUIRES real MySQL reachable via $AEGIS_TEST_MYSQL_DSN (default: disposable
// RM2 test database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
// It resets the schema so the full chain up1..up70 runs against a fresh DB,
// then asserts the up70 V2.9.1 digital-key projection tables exist with the
// global-uniqueness and chain-provenance invariants.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestUp70RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// TestUp70RealDB runs the entire migration chain against a fresh real MySQL and
// verifies the WP3 digital-key V2.9.1 projection tables (Slice C) were created
// by up70 with the required invariants.
func TestUp70RealDB(t *testing.T) {
	db, err := sql.Open("mysql", testMigrationDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure `aegisdrive-rm2-mysql` is up): %v", err)
	}

	resetSchema(t, db)

	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	wantTables := []string{
		"dkv29_grants",
		"dkv29_leases",
		"dkv29_use_slots",
		"dkv29_mobile_receipts",
		"dkv29_vehicle_receipts",
		"dkv29_settlements",
	}
	for _, tbl := range wantTables {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?",
			tbl,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check table %s: %v", tbl, err)
		}
		if n != 1 {
			t.Fatalf("up70 must create table %s (found %d)", tbl, n)
		}
	}

	// chain_tx_hash projection provenance on every object table (53.3).
	for _, tbl := range []string{
		"dkv29_grants", "dkv29_leases", "dkv29_use_slots",
		"dkv29_mobile_receipts", "dkv29_vehicle_receipts", "dkv29_settlements",
	} {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = 'chain_tx_hash'",
			tbl,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check column %s.chain_tx_hash: %v", tbl, err)
		}
		if n != 1 {
			t.Fatalf("up70 table %s must carry chain_tx_hash projection provenance", tbl)
		}
	}

	// Global-uniqueness key (13.3) must be a UNIQUE constraint on the use-slot
	// table so a duplicate (grant, capability_epoch, slot_epoch, slot_index) is
	// impossible at the DB layer (double-spend backstop).
	var uq int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'dkv29_use_slots' AND index_name = 'uq_dks_global_key' AND non_unique = 0",
	).Scan(&uq)
	if err != nil {
		t.Fatalf("check use_slots unique key: %v", err)
	}
	if uq < 1 {
		t.Fatalf("dkv29_use_slots must enforce UNIQUE uq_dks_global_key (13.3)")
	}

	// up70 must be recorded as applied.
	var recorded int
	err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 70").Scan(&recorded)
	if err != nil {
		t.Fatalf("check schema_migrations: %v", err)
	}
	if recorded != 1 {
		t.Fatalf("up70 must be recorded in schema_migrations (found %d)", recorded)
	}

	// Idempotent re-run: applying again must not error nor duplicate.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations should be idempotent: %v", err)
	}
}
