//go:build integration

// WP6 up74 real-DB migration verification (quality gate B: migration must run
// the real DDL against an isolated test MySQL). up74 creates the shared V2.9.1
// evidence / Merkle / AnchorReceipt / Settlement common tables (appendix L.4),
// registered per governance-preapprovals A1 (up74). This test runs the full
// chain against a fresh isolated test MySQL, asserts the six tables exist with
// the anchoring finality contract (NOT tx_hash only), and proves idempotency.
//
// REQUIRES real MySQL reachable via $AEGIS_TEST_MYSQL_DSN (default: disposable
// RM2 test database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestUp74RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// TestUp74RealDB runs the entire migration chain against a fresh real MySQL and
// verifies the WP6 evidence/settlement common tables were created by up74.
func TestUp74RealDB(t *testing.T) {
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
		"evidence_record",
		"evidence_set",
		"evidence_anchor_receipt",
		"settlement_record",
		"state_transition_requirement",
		"audit_reconstruction_bundle",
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
			t.Fatalf("up74 must create table %s (found %d)", tbl, n)
		}
	}

	// chain_tx_hash provenance must be present on every evidence/settlement table
	// (consistent with the up68 §53.3 projection-provenance convention).
	for _, tbl := range wantTables {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ? AND column_name = 'chain_tx_hash'",
			tbl,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check column %s.chain_tx_hash: %v", tbl, err)
		}
		if n != 1 {
			t.Fatalf("up74 table %s must carry chain_tx_hash projection provenance", tbl)
		}
	}

	// The anchoring contract must NOT be "tx_hash only" (SOP §8.5 / §63.5 #110-111):
	// the anchor receipt table must expose receipt_success, block_number, finalized,
	// on_chain_root and root_equal, so an ANCHORED judgement can require the full
	// finality + root-equality confirmation rather than just a tx hash.
	anchorCols := []string{
		"receipt_success", "block_number", "block_hash", "finalized",
		"on_chain_root", "root_equal", "status", "transaction_hash",
	}
	for _, col := range anchorCols {
		var n int
		err := db.QueryRow(
			"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'evidence_anchor_receipt' AND column_name = ?",
			col,
		).Scan(&n)
		if err != nil {
			t.Fatalf("check column evidence_anchor_receipt.%s: %v", col, err)
		}
		if n != 1 {
			t.Fatalf("evidence_anchor_receipt must carry finality column %s (not tx_hash only)", col)
		}
	}

	// up74 must be recorded as applied.
	var recorded int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 74").Scan(&recorded); err != nil {
		t.Fatalf("check schema_migrations: %v", err)
	}
	if recorded != 1 {
		t.Fatalf("up74 must be recorded in schema_migrations (found %d)", recorded)
	}

	// A settlement_record row round-trip proves the table accepts the state machine
	// columns (PROPOSED -> ... -> SETTLED_TRUSTED transition representation).
	if _, err := db.Exec(`INSERT INTO settlement_record
		(settlement_id, settlement_type, operation_id, evidence_root, evidence_set_id,
		 anchor_id, state, result, policy_version, anchor_block_number, submitter_id,
		 conflict_ref, created_at, finalized_at, chain_tx_hash)
		VALUES ('0xsettle1','DIGITAL_KEY','0xop','0xroot','0xset','0xanchor',
		        'ANCHORED','SETTLED_TRUSTED',1,1234,'0xsubmitter','',
		        1700000000,1700000000,'0xanchortx')`); err != nil {
		t.Fatalf("settlement_record round-trip insert: %v", err)
	}

	// Unique-index conflict on the settlement evidence root leads to an error the
	// engine maps to CONFLICTED (§46.4). Re-insert with a differing settlement_id
	// but same evidence root must violate the anchor unique key (same anchor).
	if _, err := db.Exec(`INSERT INTO evidence_anchor_receipt
		(anchor_id, evidence_root, local_root, transaction_hash, receipt_success,
		 block_number, block_hash, finalized, on_chain_root, root_equal, status,
		 submitted_at, policy_version, chain_tx_hash)
		VALUES ('0xanchor','0xroot','0xroot','0xtx',1,1234,'0xblock',1,'0xroot',1,
		        'ANCHORED',1700000000,1,'0xanchortx')`); err != nil {
		t.Fatalf("anchor receipt insert: %v", err)
	}
	// Duplicate evidence root on a distinct anchor must be rejected (CONFLICTED path).
	if _, err := db.Exec(`INSERT INTO evidence_anchor_receipt
		(anchor_id, evidence_root, local_root, transaction_hash, receipt_success,
		 block_number, block_hash, finalized, on_chain_root, root_equal, status,
		 submitted_at, policy_version, chain_tx_hash)
		VALUES ('0xanchor2','0xroot','0xroot','0xtx2',1,1234,'0xblock',1,'0xroot',1,
		        'ANCHORED',1700000000,1,'0xanchortx2')`); err == nil {
		t.Fatalf("duplicate evidence root must be rejected by uq_anchor_root (CONFLICTED path)")
	}

	// Idempotent re-run must not error nor duplicate.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations should be idempotent: %v", err)
	}
	var dup int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = 74").Scan(&dup); err != nil {
		t.Fatalf("recheck schema_migrations: %v", err)
	}
	if dup != 1 {
		t.Fatalf("up74 re-run must not duplicate the schema_migrations row (found %d)", dup)
	}
}
