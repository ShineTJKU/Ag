//go:build integration

// WP1 up68 real-DB migration verification (quality gate ?? B: migration
// must run the real DDL against an isolated test MySQL).
//
// REQUIRES real MySQL (mysql:8.4) reachable via $AEGIS_TEST_MYSQL_DSN. The
// default targets the disposable RM2 test database (127.0.0.1:33308,
// aegisdrive_rm2_test, TEST-ONLY credentials) defined in
// infra/docker/compose.rm2-test.yml. It resets the schema first so the full
// chain up1..up68 runs against a fresh database, then asserts the up68
// projection tables exist with chain-event provenance.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestUp68RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

const (
	defaultTestDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
)

func testMigrationDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return defaultTestDSN
}

// resetSchema drops all application and bookkeeping tables so RunMigrations
// executes against a fresh database.
func resetSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable FK checks: %v", err)
	}
	rows, err := db.Query("SHOW TABLES")
	if err != nil {
		t.Fatalf("SHOW TABLES: %v", err)
	}
	var tables []string
	for rows.Next() {
		var tname string
		if err := rows.Scan(&tname); err != nil {
			t.Fatalf("scan table: %v", err)
		}
		tables = append(tables, tname)
	}
	rows.Close()
	for _, tname := range tables {
		if _, err := db.Exec("DROP TABLE IF EXISTS `" + tname + "`"); err != nil {
			t.Fatalf("drop table %s: %v", tname, err)
		}
	}
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatalf("enable FK checks: %v", err)
	}
}

// TestUp68RealDB runs the entire migration chain against a fresh real MySQL
// and verifies the WP1 identity-foundation projection tables were created by
// up68 with the required chain-event columns.
func TestUp68RealDB(t *testing.T) {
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
		"foundation_chain_events",
		"keri_key_state_refs",
		"governance_projections",
		"root_control_epochs",
		"domain_governance_epochs",
		"domain_capability_epochs",
		"domain_use_key_epochs",
		"effective_authority_snapshots",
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
			t.Fatalf("up68 must create table %s (found %d)", tbl, n)
		}
	}

	// chain_tx_hash provenance must be present on every object table (53.3).
	for _, tbl := range []string{
		"keri_key_state_refs", "governance_projections", "root_control_epochs",
		"domain_governance_epochs", "domain_capability_epochs",
		"domain_use_key_epochs", "effective_authority_snapshots",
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
			t.Fatalf("up68 table %s must carry chain_tx_hash projection provenance", tbl)
		}
	}

	// up68 must be recorded as applied.
	var recorded int
	err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 68").Scan(&recorded)
	if err != nil {
		t.Fatalf("check schema_migrations: %v", err)
	}
	if recorded != 1 {
		t.Fatalf("up68 must be recorded in schema_migrations (found %d)", recorded)
	}

	// Idempotent re-run: applying again must not error nor duplicate.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations should be idempotent: %v", err)
	}
}