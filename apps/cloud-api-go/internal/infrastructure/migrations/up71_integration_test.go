//go:build integration

// WP4 up71 real-DB migration verification (quality gate: migration must run
// the real DDL against an isolated test MySQL).
//
// REQUIRES real MySQL reachable via $AEGIS_TEST_MYSQL_DSN (default: disposable
// RM2 test database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
// It resets the schema so the full chain up1..up71 runs against a fresh DB,
// then asserts the up71 OTA-online-closed-loop tables exist with the V2.9.1
// Slice D columns (63.3 #59/#60/#67/#69/#70, 63.5 #112-#114).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestUp71RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// TestUp71RealDB runs the entire migration chain against a fresh real MySQL
// and verifies the WP4 OTA online closed-loop (Slice D) tables were created by
// up71 with the required epoch/index/receipt/settlement semantics.
func TestUp71RealDB(t *testing.T) {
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
		"ota_gateway_auth_epochs",
		"ota_gateway_key_agreement_epochs",
		"ota_execution_indices",
		"ota_dual_receipts",
		"ota_settlements",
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
			t.Fatalf("up71 must create table %s (found %d)", tbl, n)
		}
	}

	// Key/signature isolation (63.3 #67): auth epoch carries a signing key
	// reference; key agreement epoch carries the ECDH pub reference. Each
	// object table must carry chain_tx_hash projection provenance (53.3).
	colChecks := map[string][]string{
		"ota_gateway_auth_epochs":          {"signing_key_ref_hash", "key_kind", "chain_tx_hash"},
		"ota_gateway_key_agreement_epochs": {"ecdh_pub_ref_hash", "key_kind", "cek_wrap_count", "chain_tx_hash"},
		"ota_execution_indices":            {"index_kind", "index_value", "status", "chain_tx_hash"},
		"ota_dual_receipts":                {"receiving_side", "receipt_type", "signature_ref_hash", "chain_tx_hash"},
		"ota_settlements":                  {"evidence_root", "policy_version", "package_sha256", "gateway_receipt_id", "ecu_receipt_id", "chain_tx_hash"},
	}
	for tbl, cols := range colChecks {
		for _, col := range cols {
			var n int
			err := db.QueryRow(
				"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?",
				tbl, col,
			).Scan(&n)
			if err != nil {
				t.Fatalf("check column %s.%s: %v", tbl, col, err)
			}
			if n != 1 {
				t.Fatalf("up71 table %s must carry column %s", tbl, col)
			}
		}
	}

	// Ephemeral indices must be UNIQUE-non-reusable by (kind, vehicle, ecu,
	// value) so a reused GatewayExecutionIndex / ECUAttestationIndex cannot be
	// silently recorded a second time (63.3 #59/#60).
	var uniq1 int
	err = db.QueryRow(
		"SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'ota_execution_indices' AND index_name = 'uq_ota_eidx' AND non_unique = 0",
	).Scan(&uniq1)
	if err != nil {
		t.Fatalf("check execution index unique: %v", err)
	}
	if uniq1 == 0 {
		t.Fatal("up71 ota_execution_indices must have a non-unique=0 index uq_ota_eidx (63.3 #59/#60 non-reuse)")
	}

	// Settlement default is SETTLEMENT_PENDING, not SETTLED_TRUSTED: the final
	// terminal state cannot be written by an admin default (46.4), and the
	// settlement must carry an evidence_root so unanchored evidence cannot be
	// settled (63.5 #112).
	var stDef string
	err = db.QueryRow(
		"SELECT column_default FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'ota_settlements' AND column_name = 'status'",
	).Scan(&stDef)
	if err != nil {
		t.Fatalf("check settlement status default: %v", err)
	}
	if stDef != "SETTLEMENT_PENDING" {
		t.Fatalf("ota_settlements.status must default to SETTLEMENT_PENDING, got %q", stDef)
	}

	// up71 must be recorded as applied.
	var recorded int
	err = db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 71").Scan(&recorded)
	if err != nil {
		t.Fatalf("check schema_migrations: %v", err)
	}
	if recorded != 1 {
		t.Fatalf("up71 must be recorded in schema_migrations (found %d)", recorded)
	}

	// Idempotent re-run: applying again must not error nor duplicate.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations should be idempotent: %v", err)
	}
}
