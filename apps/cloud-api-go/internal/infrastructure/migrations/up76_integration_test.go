//go:build integration

// WP-PROJECTION up76 real-DB migration verification (quality gate B: migration
// must run the real DDL against an isolated test MySQL). up76 creates the
// G4-PROJECTION idempotent chain-event inbox + projection cursor +
// chain_projection_state tables (spec §96.2 Projector chain), registered per
// governance-preapprovals A1 (WP-PROJECTION deferred to up76 after WP7 took
// up75).
//
// REQUIRES real MySQL reachable via $AEGIS_TEST_MYSQL_DSN (default: disposable
// RM2 test database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
//
//    $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//    go test -tags=integration -run TestUp76RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// TestUp76RealDB runs the entire migration chain against a fresh real MySQL and
// verifies the WP-PROJECTION tables were created by up76.
func TestUp76RealDB(t *testing.T) {
	db, err := sql.Open("mysql", testMigrationDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure `aegisdrive-rm2-mysql` is up): %v", err)
	}

	resetSchema(t, db)
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")

	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	wantTables := []string{
		"chain_event_inbox",
		"projection_cursor",
		"chain_projection_state",
		// The seven domain event read-models (up76; the foundation/legitimacy/
		// v2x ones already exist from up68/up69/up72 and are no-ops).
		"foundation_chain_events",
		"legitimacy_chain_events",
		"dkv29_chain_events",
		"ota_chain_events",
		"v2x_chain_events",
		"evidence_chain_events",
		"transition_chain_events",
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
			t.Fatalf("up76 must create table %s (found %d)", tbl, n)
		}
	}

	keyCols := []string{
		"chain_id", "contract_address", "tx_hash", "log_index", "event_signature",
		"idempotency_key", "domain", "event_type", "subject_id", "block_number",
		"payload", "finalized",
	}
	for _, col := range keyCols {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'chain_event_inbox' AND column_name = ?",
			col,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check column chain_event_inbox.%s: %v", col, err)
		}
		if n != 1 {
			t.Fatalf("up76 chain_event_inbox must carry %s (section-96.2 idempotency key)", col)
		}
	}

	var uqCount int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'chain_event_inbox' AND index_name = 'uq_cei_idemkey' AND seq_in_index = 1",
	).Scan(&uqCount)
	if err != nil {
		t.Fatalf("check chain_event_inbox unique index: %v", err)
	}
	if uqCount != 1 {
		t.Fatalf("up76 chain_event_inbox must carry unique idempotency index uq_cei_idemkey")
	}

	// Idempotency: a second RunMigrations must succeed without altering schema.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations (2nd, idempotency) failed: %v", err)
	}
}
