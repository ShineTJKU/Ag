//go:build integration

// FIX-WP3-01 up73 real-DB migration verification (quality gate B). GAP-4: the
// dkv29_use_slots state columns (phone_state / vehicle_state) were bare VARCHAR
// in up70 with no CHECK, so the "state machines are monotonic and cannot roll
// back" invariant was unenforceable at the DB layer. up73 adds MySQL-enforced
// enumeration CHECK constraints. This test runs the full chain against a fresh
// isolated test MySQL, then asserts the constraints exist AND an out-of-band
// write with an illegal state value is actually rejected by MySQL.
//
// REQUIRES real MySQL reachable via $AEGIS_TEST_MYSQL_DSN (default: disposable
// RM2 test database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestUp73RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"strings"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp73RealDB(t *testing.T) {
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

	// up73 must be recorded as applied (full chain now runs through up73).
	var recorded int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 73").Scan(&recorded); err != nil {
		t.Fatalf("check schema_migrations: %v", err)
	}
	if recorded != 1 {
		t.Fatalf("up73 must be recorded in schema_migrations (found %d)", recorded)
	}

	// The enumeration CHECK constraints must exist at the DB level.
	for _, cn := range []string{"chk_dks_phone_state", "chk_dks_vehicle_state"} {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.check_constraints WHERE constraint_schema = DATABASE() AND constraint_name = ?",
			cn,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check constraint %s: %v", cn, err)
		}
		if n != 1 {
			t.Fatalf("up73 must create CHECK constraint %s (found %d)", cn, n)
		}
	}

	// A legal state value must be accepted (base row for the negative test).
	legal := `INSERT INTO dkv29_use_slots
		(slot_id, lease_id, grant_id, capability_epoch, slot_epoch, slot_index,
		 vehicle_id, gateway_binding_id, device_binding_id, session_id,
		 start_at, end_at, phone_state, vehicle_state, chain_tx_hash)
		VALUES ('0xslotlegal','0xlease','0xgrant',1,1,0,'0xcar','0xgw','0xphone',
		        '0xsess',1000,1200,'USED','EXECUTED','0xtx')`
	if _, err := db.Exec(legal); err != nil {
		t.Fatalf("legal state insert must succeed: %v", err)
	}

	// sql.DB caches connections; the constraint is on the table so any statement
	// on the pool honours it. Verify with a separate (fresh) connection pool.
	fresh, err := sql.Open("mysql", testMigrationDSN())
	if err != nil {
		t.Fatalf("open fresh mysql: %v", err)
	}
	defer fresh.Close()

	// A bogus phone_state must be rejected by MySQL (GAP-4 DB-level backstop).
	bad := `INSERT INTO dkv29_use_slots
		(slot_id, lease_id, grant_id, capability_epoch, slot_epoch, slot_index,
		 vehicle_id, gateway_binding_id, device_binding_id, session_id,
		 start_at, end_at, phone_state, vehicle_state, chain_tx_hash)
		VALUES ('0xslotbad','0xlease','0xgrant',1,1,1,'0xcar','0xgw','0xphone',
		        '0xsess2',1000,1200,'NOT_A_STATE','EXECUTED','0xtx')`
	if _, err := fresh.Exec(bad); err == nil {
		t.Fatalf("illegal phone_state must be rejected by the DB CHECK constraint (GAP-4)")
	} else if !strings.Contains(err.Error(), "chk_dks_phone_state") &&
		!strings.Contains(err.Error(), "Constraint") &&
		!strings.Contains(err.Error(), "column") {
		// 3819 Check constraint violated reports the constraint name; accept any
		// rejection signal that is clearly the check failing.
		t.Fatalf("phone_state rejection must reference the constraint; got: %v", err)
	}

	// Idempotent re-run must not error nor duplicate.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations should be idempotent: %v", err)
	}
	var dup int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 73").Scan(&dup); err != nil {
		t.Fatalf("recheck schema_migrations: %v", err)
	}
	if dup != 1 {
		t.Fatalf("up73 re-run must not duplicate the schema_migrations row (found %d)", dup)
	}
}
