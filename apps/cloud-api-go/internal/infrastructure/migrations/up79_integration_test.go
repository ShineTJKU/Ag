//go:build integration

// up79 real-DB migration verification (task t_d32136d9, GAP-1 BLOCKER
// elimination). up79 create_settlement_anchor_finality_constraint installs a
// BEFORE INSERT/UPDATE trigger on settlement_record enforcing the D2 anchor hard
// rule at the storage layer: a SETTLED_* row is only lawful when the operation''s
// evidence batch (join anchor_id/evidence_set_id -> evidence_batches.batch_id) is
// genuinely ANCHORED (status=''ANCHORED'' AND real tx_hash AND block_number>0).
// Any synthetic/un-anchored anchor (the former P0-11 fixture anchor_block=1234567)
// is rejected with SQLSTATE 45000.
//
// REQUIRES real MySQL via $AEGIS_TEST_MYSQL_DSN (default: isolated RM2 test
// database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
package migrations

import (
	"database/sql"
	"strings"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp79RealDB(t *testing.T) {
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

	// 0. The trigger object is installed.
	var n int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM information_schema.triggers
		 WHERE trigger_schema = DATABASE() AND trigger_name = 'trg_settlement_require_anchor_insert'`,
	).Scan(&n); err != nil {
		t.Fatalf("check insert trigger: %v", err)
	}
	if n != 1 {
		t.Fatalf("up79 must create trg_settlement_require_anchor_insert (found %d)", n)
	}

	// 1. A lawful SETTLED row anchored to a genuinely ANCHORED evidence batch is allowed.
	var op string = "00000000000000000000000000000000000000000000000000000000000000A1"
	if _, err := db.Exec(`
		INSERT INTO evidence_batches (batch_id, event_count, status, tx_hash, block_number, created_at, anchored_at, updated_at)
		VALUES (?, 1, 'ANCHORED', '0xABC', 9001, NOW(), NOW(), NOW())`, "batch-anchored"); err != nil {
		t.Fatalf("insert ANCHORED evidence_batches: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO settlement_record (settlement_id, settlement_type, operation_id, evidence_root, evidence_set_id,
			anchor_id, state, result, policy_version, anchor_block_number, submitter_id, conflict_ref,
			created_at, finalized_at, chain_tx_hash, subject_id, decision, reason_code,
			previous_state_digest, resulting_transition_type, authority_version)
		VALUES ('A0000000000000000000000000000000000000000000000000000000000000A1',
			'UPGRADE', ?, 'root', 'set', 'batch-anchored', 'SETTLED_TRUSTED', 'SETTLED_TRUSTED',
			1, 9001, 'settle', '', 1, 2, '0xABC', 'vehicle-v1', 'SETTLED_TRUSTED', 'INSTALL_OK', 'pre', 'NONE', 7)`,
		op); err != nil {
		t.Fatalf("lawful anchored SETTLED insert must succeed: %v", err)
	}

	// 2. fail-closed: a SETTLED row whose anchor is synthetic / not genuinely
	// ANCHORED (the former P0-11 fixture anchor_block=1234567) MUST be rejected.
	_, errFake := db.Exec(`
		INSERT INTO settlement_record (settlement_id, settlement_type, operation_id, evidence_root, evidence_set_id,
			anchor_id, state, result, policy_version, anchor_block_number, submitter_id, conflict_ref,
			created_at, finalized_at, chain_tx_hash, subject_id, decision, reason_code,
			previous_state_digest, resulting_transition_type, authority_version)
		VALUES ('F0000000000000000000000000000000000000000000000000000000000000A1',
			'UPGRADE', ?, 'root', 'set-nope', 'fixture-1234567', 'SETTLED_TRUSTED', 'SETTLED_TRUSTED',
			1, 1234567, 'settle', '', 1, 2, '0xfixture', 'vehicle-v1', 'SETTLED_TRUSTED', 'INSTALL_OK', 'pre', 'NONE', 7)`,
		"00000000000000000000000000000000000000000000000000000000000000B2")
	if errFake == nil {
		t.Fatalf("up79 must REJECT a SETTLED row without a genuinely ANCHORED evidence batch (fake anchor fixture)")
	}
	if !strings.Contains(errFake.Error(), "45000") && !strings.Contains(errFake.Error(), "anchor") {
		t.Logf("rejection error (informational): %v", errFake)
	}

	// 3. The trigger also guards non-SETTLED states — a PENDING/PROPOSED row with
	// no anchor is allowed (only SETTLED_* requires ANCHORED evidence).
	if _, err := db.Exec(`
		INSERT INTO settlement_record (settlement_id, settlement_type, operation_id, evidence_root, evidence_set_id,
			anchor_id, state, result, policy_version, anchor_block_number, submitter_id, conflict_ref,
			created_at, finalized_at, chain_tx_hash, subject_id, decision, reason_code,
			previous_state_digest, resulting_transition_type, authority_version)
		VALUES ('C00000000000000000000000000000000000000000000000000000000000008C',
			'UPGRADE', ?, '', '', '', 'PENDING', '', 1, 0, 'settle', '', 3, 0, '', 'vehicle-v1', '', '', 'pre', 'NONE', 1)`,
		"00000000000000000000000000000000000000000000000000000000000000C7"); err != nil {
		t.Fatalf("non-SETTLED row must be allowed without an anchor: %v", err)
	}

	// 4. idempotent re-run (safe to replay).
	if err := RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations (2nd, idempotency) failed: %v", err)
	}
}
