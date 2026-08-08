//go:build integration

// up78 real-DB migration verification. up78 (AegisTrust V2.9.2 P0-2, task
// t_19fe168680738) creates the settlement_feedback worker storage:
//   - settlement_outbox: the DB transactional outbox the anchor worker writes an
//     ANCHOR_FINALIZED handoff into, and the settlement-feedback-worker consumes
//     (at-least-once, unique (operation_id, evidence_batch_id)).
//   - settlement_record extended P0-2 §46 carrier fields (subject_id, decision,
//     reason_code, previous_state_digest, resulting_transition_type,
//     authority_version).
//
// REQUIRES real MySQL via $AEGIS_TEST_MYSQL_DSN (default: isolated RM2 test
// database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp78RealDB(t *testing.T) {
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

	// 1. settlement_outbox table exists with the D2 ANCHOR_FINALIZED carrier
	// columns and the unique (operation_id, evidence_batch_id) delivery key.
	var n int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = 'settlement_outbox'",
	).Scan(&n); err != nil {
		t.Fatalf("check settlement_outbox table: %v", err)
	}
	if n != 1 {
		t.Fatalf("up78 must create settlement_outbox table (found %d)", n)
	}
	for _, col := range []string{"operation_id", "evidence_batch_id", "evidence_root", "tx_hash", "block_number", "contract_address", "chain_id", "status", "worker_id"} {
		var c int
		if err := db.QueryRow(`
			SELECT COUNT(*) FROM information_schema.columns
			WHERE table_schema = DATABASE() AND table_name = 'settlement_outbox' AND column_name = ?`,
			col).Scan(&c); err != nil {
			t.Fatalf("check settlement_outbox.%s: %v", col, err)
		}
		if c != 1 {
			t.Fatalf("up78 must carry settlement_outbox.%s (found %d)", col, c)
		}
	}
	if _, err := db.Exec(`
		INSERT INTO settlement_outbox (operation_id, evidence_batch_id, evidence_root, tx_hash, block_number, status)
		VALUES (?, ?, ?, ?, ?, 'PENDING')`,
		"0000000000000000000000000000000000000000000000000000000000000042",
		"batch-x", "root-x", "tx-x", 42,
	); err != nil {
		t.Fatalf("insert settlement_outbox PENDING row: %v", err)
	}
	// Duplicate (operation_id, evidence_batch_id) must be rejected (idempotent delivery).
	if _, err := db.Exec(`
		INSERT INTO settlement_outbox (operation_id, evidence_batch_id, evidence_root, tx_hash, block_number, status)
		VALUES (?, ?, ?, ?, ?, 'PENDING')`,
		"0000000000000000000000000000000000000000000000000000000000000042",
		"batch-x", "root-x2", "tx-x2", 43,
	); err == nil {
		t.Fatal("uq_settle_outbox must reject duplicate (operation_id, evidence_batch_id)")
	}

	// 2. settlement_record extended P0-2 §46 carrier fields.
	for _, col := range []string{"subject_id", "decision", "reason_code", "previous_state_digest", "resulting_transition_type", "authority_version"} {
		var c int
		if err := db.QueryRow(`
			SELECT COUNT(*) FROM information_schema.columns
			WHERE table_schema = DATABASE() AND table_name = 'settlement_record' AND column_name = ?`,
			col).Scan(&c); err != nil {
			t.Fatalf("check settlement_record.%s: %v", col, err)
		}
		if c != 1 {
			t.Fatalf("up78 must extend settlement_record.%s (found %d)", col, c)
		}
	}

	// 3. a P0-2 settlement_record row carries the full §46 object keyed by
	// operation_id (P0-11 audit-reconstruction reachable via operation_id).
	sid := "00000000000000000000000000000000000000000000000000000000000000AA"
	if _, err := db.Exec(`
		INSERT INTO settlement_record (settlement_id, settlement_type, operation_id, evidence_root, evidence_set_id,
			anchor_id, state, result, policy_version, anchor_block_number, submitter_id, conflict_ref,
			created_at, finalized_at, chain_tx_hash, subject_id, decision, reason_code,
			previous_state_digest, resulting_transition_type, authority_version)
		VALUES (?, 'UPGRADE', ?, 'root', 'set', 'anchor', 'SETTLED_TRUSTED', 'SETTLED_TRUSTED',
			1, 42, 'settle-role', '', 1, 2, '0xtx', 'vehicle-v1', 'SETTLED_TRUSTED', 'INSTALL_OK',
			'pre', 'NONE', 7)`,
		sid, "0000000000000000000000000000000000000000000000000000000000000042",
	); err != nil {
		t.Fatalf("insert full §46 settlement_record row: %v", err)
	}
	var gotSubject string
	if err := db.QueryRow(`SELECT subject_id FROM settlement_record WHERE settlement_id = ?`, sid).Scan(&gotSubject); err != nil {
		t.Fatalf("select settlement_record.subject_id: %v", err)
	}
	if gotSubject != "vehicle-v1" {
		t.Fatalf("settlement_record.subject_id = %q, want vehicle-v1", gotSubject)
	}

	// 4. idempotent re-run: up78 is safe to replay (IF NOT EXISTS / add-if-missing).
	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations (2nd, idempotency) failed: %v", err)
	}
}
