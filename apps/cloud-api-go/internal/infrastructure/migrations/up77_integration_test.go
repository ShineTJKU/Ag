//go:build integration

// up77 real-DB migration verification. up77 (AegisTrust V2.9.2 P0-1) creates
// the canonical `operations` table (operation_id primary key) with the P0-1
// REQUESTED..COMPLETED state-machine CHECK constraint, and threads
// operation_id into the production evidence / state-transition tables.
//
// PRE-CPDL TASK-05: up83 upgraded the CHECK to the canonical 16-state machine
// (chk_operations_status_16, entry RECEIVED); this test asserts the CURRENT
// canonical vocabulary from aegisdrive/canonical/operationstate, not the
// legacy 9-state REQUESTED set.
//
// REQUIRES real MySQL via $AEGIS_TEST_MYSQL_DSN (default: isolated RM2 test
// database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/canonical/operationstate"
)

func TestUp77RealDB(t *testing.T) {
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

	// 1. operations table exists with PRIMARY KEY on operation_id.
	var n int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'operations'",
	).Scan(&n); err != nil {
		t.Fatalf("check operations table: %v", err)
	}
	if n != 1 {
		t.Fatalf("up77 must create operations table (found %d)", n)
	}
	var pkCol string
	if err := db.QueryRow(`
		SELECT column_name FROM information_schema.KEY_COLUMN_USAGE
		WHERE table_schema = DATABASE() AND table_name = 'operations'
		  AND constraint_name = 'PRIMARY' AND ordinal_position = 1`,
	).Scan(&pkCol); err != nil {
		t.Fatalf("check operations PK: %v", err)
	}
	if pkCol != "operation_id" {
		t.Fatalf("operations PK must be operation_id, got %s", pkCol)
	}

	// 2. state-machine CHECK constraint present with the canonical 16 states
	// (up83 chk_operations_status_16 — PRE-CPDL TASK-05 canonical vocabulary).
	var checkClause string
	if err := db.QueryRow(`
		SELECT CHECK_CLAUSE FROM information_schema.CHECK_CONSTRAINTS
		WHERE constraint_schema = DATABASE() AND constraint_name = 'chk_operations_status_16'`,
	).Scan(&checkClause); err != nil {
		t.Fatalf("check operations status constraint: %v", err)
	}
	for _, state := range operationstate.AllStates() {
		if !contains(checkClause, state) {
			t.Fatalf("chk_operations_status_16 must admit %s (clause: %s)", state, checkClause)
		}
	}
	if contains(checkClause, "REQUESTED") {
		t.Fatalf("chk_operations_status_16 must not admit legacy REQUESTED (clause: %s)", checkClause)
	}

	// 3. operation_id threaded into production evidence / transition tables.
	for _, tbl := range []string{"evidence_events", "state_transition_requirement"} {
		var c int
		if err := db.QueryRow(`
			SELECT COUNT(*) FROM information_schema.columns
			WHERE table_schema = DATABASE() AND table_name = ? AND column_name = 'operation_id'`,
			tbl,
		).Scan(&c); err != nil {
			t.Fatalf("check column %s.operation_id: %v", tbl, err)
		}
		if c != 1 {
			t.Fatalf("up77 must thread operation_id into %s (found %d)", tbl, c)
		}
	}

	// 4. actual insert of a legal canonical RECEIVED row + CHECK blocks an
	// illegal state (and the legacy REQUESTED vocabulary).
	var opsID = "0000000000000000000000000000000000000000000000000000000000000042"
	if _, err := db.Exec(
		"INSERT INTO operations (operation_id, business_type, subject_id, status) VALUES (?,?,?,?)",
		opsID, "OTA", "vehicle-v1", operationstate.Received,
	); err != nil {
		t.Fatalf("insert legal RECEIVED row: %v", err)
	}
	if _, err := db.Exec(
		"INSERT INTO operations (operation_id, business_type, subject_id, status) VALUES (?,?,?,?)",
		opsID+"REQ", "OTA", "vehicle-v1", "REQUESTED",
	); err == nil {
		t.Fatal("CHECK must reject legacy REQUESTED (canonical entry is RECEIVED)")
	}
	if _, err := db.Exec(
		"INSERT INTO operations (operation_id, business_type, subject_id, status) VALUES (?,?,?,?)",
		opsID+"FF", "OTA", "vehicle-v1", "NOT_A_STATE",
	); err == nil {
		t.Fatal("CHECK must reject illegal operation status")
	}

	// 5. idempotent re-run.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations (2nd, idempotency) failed: %v", err)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}