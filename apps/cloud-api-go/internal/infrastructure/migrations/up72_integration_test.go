//go:build integration

// WP5 up72 real-DB migration verification (quality gate: migration must run
// the real DDL against an isolated test MySQL, GAP-3 end-to-end real DB test).
//
// REQUIRES real MySQL reachable via $AEGIS_TEST_MYSQL_DSN (default: disposable
// RM2 test database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
// It resets the schema so the full chain up1..up72 runs against a fresh DB,
// then asserts the up72 V2X closed-loop projection tables exist with chain-event
// provenance.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestUp72RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// TestUp72RealDB runs the entire migration chain against a fresh real MySQL
// and verifies the WP5 V2X closed-loop projection tables were created by up72
// with the required chain-event columns (62 Slice E + 53.3 + GAP-3).
func TestUp72RealDB(t *testing.T) {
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

	// 62 Slice E object tables expected by up72.
	wantTables := []string{
		"v2x_chain_events",
		"v2x_communication_bindings",
		"v2x_communication_grants",
		"v2x_pseudonym_allocations",
		"v2x_pseudonym_epochs",
		"v2x_trust_checkpoints",
		"v2x_observation_receipts",
		"v2x_event_claims",
		"v2x_evidence_batches",
		"v2x_event_settlements",
		"v2x_trust_views",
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
			t.Fatalf("up72 must create table %s (found %d)", tbl, n)
		}
	}

	// chain_tx_hash projection provenance on every object table (53.3 / GAP-3).
	for _, tbl := range []string{
		"v2x_communication_bindings", "v2x_communication_grants",
		"v2x_pseudonym_allocations", "v2x_pseudonym_epochs",
		"v2x_trust_checkpoints", "v2x_observation_receipts",
		"v2x_event_claims", "v2x_evidence_batches",
		"v2x_event_settlements", "v2x_trust_views",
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
			t.Fatalf("up72 table %s must carry chain_tx_hash projection provenance", tbl)
		}
	}

	// v2x_trust_views must default to UNASSESSED (no fabricated V2X trust, 63.1 #3).
	var defCount int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'v2x_trust_views' AND column_name = 'effective_tier' AND column_default = 'UNASSESSED'",
	).Scan(&defCount)
	if err != nil {
		t.Fatalf("check UNASSESSED default: %v", err)
	}
	if defCount != 1 {
		t.Fatal("up72 v2x_trust_views effective_tier must default to UNASSESSED (63.1 #3)")
	}

	// v2x_evidence_batches must enforce a unique recomputable merkle root (#101).
	var uniqCount int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'v2x_evidence_batches' AND index_name = 'uq_v2xeb_root' AND non_unique = 0",
	).Scan(&uniqCount)
	if err != nil {
		t.Fatalf("check uq_v2xeb_root: %v", err)
	}
	if uniqCount == 0 {
		t.Fatal("up72 v2x_evidence_batches must have unique index uq_v2xeb_root (#101)")
	}

	// up72 must be recorded as applied.
	var recorded int
	err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 72").Scan(&recorded)
	if err != nil {
		t.Fatalf("check schema_migrations: %v", err)
	}
	if recorded != 1 {
		t.Fatalf("up72 must be recorded in schema_migrations (found %d)", recorded)
	}

	// Idempotent re-run: applying again must not error nor duplicate.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations should be idempotent: %v", err)
	}
}