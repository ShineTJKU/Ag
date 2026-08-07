//go:build integration

// WP2 up69 real-DB migration verification (quality gate: migration must run
// the real DDL against an isolated test MySQL).
//
// REQUIRES real MySQL reachable via $AEGIS_TEST_MYSQL_DSN (default: disposable
// RM2 test database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
// It resets the schema so the full chain up1..up69 runs against a fresh DB,
// then asserts the up69 legitimacy-governance projection tables exist with
// chain-event provenance.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestUp69RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// TestUp69RealDB runs the entire migration chain against a fresh real MySQL
// and verifies the WP2 legitimacy-governance projection tables were created
// by up69 with the required chain-event columns (Slice B projection + 53.3).
func TestUp69RealDB(t *testing.T) {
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
		"legitimacy_chain_events",
		"legitimacy_subjects",
		"legitimacy_profiles",
		"unified_trust_profiles",
		"trust_decision_snapshots",
		"trust_restriction_sets",
		"trust_recovery_cases",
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
			t.Fatalf("up69 must create table %s (found %d)", tbl, n)
		}
	}

	// chain_tx_hash projection provenance on every object table (53.3).
	for _, tbl := range []string{
		"legitimacy_subjects", "legitimacy_profiles", "unified_trust_profiles",
		"trust_decision_snapshots", "trust_restriction_sets", "trust_recovery_cases",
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
			t.Fatalf("up69 table %s must carry chain_tx_hash projection provenance", tbl)
		}
	}

	// unified_trust_profiles must default to UNASSESSED (no fabricated rep) and
	// expose the 8 independent integrity dimensions (9.5 / #5 / #13).
	for _, dim := range []string{
		"identity_control_integrity", "binding_security_integrity",
		"key_management_integrity", "protocol_compliance",
		"operation_reliability", "evidence_integrity",
		"incident_response_reliability", "governance_compliance",
	} {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'unified_trust_profiles' AND column_name = ?",
			dim,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check dimension %s: %v", dim, err)
		}
		if n != 1 {
			t.Fatalf("unified_trust_profiles must expose dimension %s (9.5)", dim)
		}
	}
	var defCount int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'unified_trust_profiles' AND column_name = 'confidence_level' AND column_default = 'UNASSESSED'",
	).Scan(&defCount)
	if err != nil {
		t.Fatalf("check UNASSESSED default: %v", err)
	}
	if defCount != 1 {
		t.Fatal("up69 unified_trust_profiles confidence_level must default to UNASSESSED (63.1 #3)")
	}

	// up69 must be recorded as applied.
	var recorded int
	err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 69").Scan(&recorded)
	if err != nil {
		t.Fatalf("check schema_migrations: %v", err)
	}
	if recorded != 1 {
		t.Fatalf("up69 must be recorded in schema_migrations (found %d)", recorded)
	}

	// Idempotent re-run: applying again must not error nor duplicate.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations should be idempotent: %v", err)
	}
}