//go:build integration

// up83 real-DB migration verification (RM2-04 TypedAuthorization core).
//
// REQUIRES real MySQL via $AEGIS_TEST_MYSQL_DSN (default: isolated RM2 test
// database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds). Resets the
// schema first so the full chain up1..up83 runs against a fresh database, then
// asserts the RM2-04 objects exist and the operations status CHECK enforces the
// RM2-D2 §41 16-state machine.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestUp83RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp83RealDB(t *testing.T) {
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

	// 1. authority_snapshots table exists with the RM2-D2 §36 columns.
	assertUp83Columns(t, db, "authority_snapshots",
		"snapshot_id", "operation_id", "control_digest", "identity_digest",
		"binding_root", "eligibility_digest", "capability_digest", "trust_digest",
		"risk_digest", "policy_version", "decision", "reason_root",
		"snapshot_digest", "created_at")

	// 2. authorization_decisions table exists with the §31 columns + the
	// idempotency unique key (UNIQUE per operation + action).
	assertUp83Columns(t, db, "authorization_decisions",
		"decision_id", "operation_id", "action_type", "decision",
		"reason_codes_json", "restrictions_json", "refs_json",
		"authority_snapshot_digest", "policy_version", "created_at")
	var uk int
	if err := db.QueryRow(
		`SELECT COUNT(DISTINCT index_name) FROM information_schema.statistics
		 WHERE table_schema = DATABASE() AND table_name = 'authorization_decisions'
		   AND index_name = 'uq_decisions_operation_action'`,
	).Scan(&uk); err != nil {
		t.Fatalf("inspect uniq key: %v", err)
	}
	if uk != 1 {
		t.Fatalf("authorization_decisions must have uq_decisions_operation_action (found %d)", uk)
	}

	// 3. operations has the RM2 §40 extension columns.
	assertUp83Columns(t, db, "operations",
		"domain", "action_type", "actor_id", "resource_id",
		"authorization_decision_id", "authority_snapshot_id",
		"execution_result_ref", "evidence_root", "anchor_tx_hash",
		"settlement_id", "transition_id")

	// 4. The RM2 §41 16-state CHECK is installed.
	var n int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM information_schema.check_constraints
		 WHERE constraint_schema = DATABASE() AND constraint_name = 'chk_operations_status_16'`,
	).Scan(&n); err != nil {
		t.Fatalf("inspect chk_operations_status_16: %v", err)
	}
	if n != 1 {
		t.Fatalf("chk_operations_status_16 must be installed (found %d)", n)
	}

	// 5. Enforcement: every one of the 16 legal statuses inserts; a status that
	// was removed from the machine (legacy 'REQUESTED') is rejected.
	valid := []string{"RECEIVED", "AUTHORIZING", "AUTHORIZED", "DENIED", "EXECUTING",
		"EXECUTED", "EVIDENCED", "ANCHOR_PENDING", "ANCHORED", "SETTLEMENT_PENDING",
		"SETTLED", "TRANSITION_PENDING", "TRANSITIONED", "COMPLETED", "BLOCKED", "FAILED"}
	for i, s := range valid {
		if _, err := db.Exec(
			`INSERT INTO operations (operation_id, business_type, subject_id, status) VALUES (?, 'TEST', 'subj-83', ?)`,
			up83OpID(i), s); err != nil {
			t.Fatalf("legal status %q must insert: %v", s, err)
		}
	}
	if _, err := db.Exec(
		`INSERT INTO operations (operation_id, business_type, subject_id, status) VALUES (?, 'TEST', 'subj-83', 'REQUESTED')`,
		up83OpID(1000)); err == nil {
		t.Fatalf("removed status 'REQUESTED' must be rejected by the 16-state CHECK")
	}

	// 6. Idempotent re-run: applying again leaves the 16-state CHECK in place.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	var n2 int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM information_schema.check_constraints
		 WHERE constraint_schema = DATABASE() AND constraint_name = 'chk_operations_status_16'`,
	).Scan(&n2); err != nil {
		t.Fatalf("re-inspect chk_operations_status_16: %v", err)
	}
	if n2 != 1 {
		t.Fatalf("second run must not duplicate the 16-state CHECK (found %d)", n2)
	}
}

// up83OpID returns a 66-char hex-like operation_id unique per seed.
func up83OpID(seed int) string {
	return fmt.Sprintf("%064x%02d", seed, 1)
}

func assertUp83Columns(t *testing.T, db *sql.DB, table string, want ...string) {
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
