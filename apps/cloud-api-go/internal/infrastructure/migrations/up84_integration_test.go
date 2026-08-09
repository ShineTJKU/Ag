//go:build integration

// up84 real-DB migration verification (RM2-05A ContextualRisk production
// port, RM2-D2 §23-§25 + RM2-00B AUTHORITY_MODEL §1 "Context Risk = Runtime
// calculated"; migration plan RM2-00B MIG v1 M5=84).
//
// Resets the schema, runs the full chain up1..up84 against a fresh database,
// then asserts:
//
//   - risk_snapshots (append-only) exists with the §24 columns and the frozen
//     level CHECK constraint (LOW/MEDIUM/HIGH/CRITICAL) rejecting an invalid
//     level;
//
//   - risk_policies (RiskPolicy metadata source) exists with the per-domain
//     policy config columns and the UNIQUE(domain, policy_version) guard;
//
//   - a second RunMigrations is a no-op (no duplicated objects/indexes).
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -tags=integration -run TestUp84RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp84RealDB(t *testing.T) {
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

	// 1. risk_snapshots exists with the RM2-D2 §24 columns.
	assertUp84Columns(t, db, "risk_snapshots",
		"risk_snapshot_id", "operation_id", "domain", "action_type", "score",
		"level", "factors_json", "restrictions_json", "observed_at", "expires_at",
		"policy_version", "snapshot_digest")

	// 2. The level CHECK rejects an out-of-set level (append-only source of truth
	// is LOW/MEDIUM/HIGH/CRITICAL per §24).
	if _, err := db.Exec(
		`INSERT INTO risk_snapshots (risk_snapshot_id, domain, action_type, score, level, snapshot_digest)
		 VALUES ('risk-bad-level', 'ota', 'OTA_INSTALL', 0.5, 'EXTREME', '0x00')`); err == nil {
		t.Fatalf("risk_snapshots level CHECK must reject 'EXTREME'")
	}
	// A valid level inserts fine (also proves CHECK range is inclusive).
	if _, err := db.Exec(
		`INSERT INTO risk_snapshots (risk_snapshot_id, domain, action_type, score, level, snapshot_digest)
		 VALUES ('risk-ok-level', 'ota', 'OTA_INSTALL', 0.5, 'HIGH', '0x00')`); err != nil {
		t.Fatalf("risk_snapshots level CHECK must accept HIGH: %v", err)
	}

	// 3. risk_policies metadata source exists with per-domain config columns.
	assertUp84Columns(t, db, "risk_policies",
		"policy_id", "domain", "policy_version", "engine", "base_score",
		"threshold_med", "threshold_high", "threshold_crit", "enabled",
		"created_at", "updated_at")
	assertUniqueIndex(t, db, "risk_policies", "uq_risk_policy_domain")

	// 4. UNIQUE(domain, policy_version) guard: two rows for the same
	// (domain, policy_version) are rejected.
	if _, err := db.Exec(
		`INSERT INTO risk_policies (policy_id, domain, policy_version, engine)
		 VALUES ('pol-1', 'ota', 1, 'baseline')`); err != nil {
		t.Fatalf("insert first risk_policy: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO risk_policies (policy_id, domain, policy_version, engine)
		 VALUES ('pol-2', 'ota', 1, 'baseline')`); err == nil {
		t.Fatalf("duplicate (domain, policy_version) must be rejected by uq_risk_policy_domain")
	}

	// 5. Re-run migrations — idempotent no-op (objects/indexes must not duplicate).
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUniqueIndex(t, db, "risk_policies", "uq_risk_policy_domain")
}

// assertUp84Columns verifies the given table has all wanted columns.
func assertUp84Columns(t *testing.T, db *sql.DB, table string, want ...string) {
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
