//go:build integration

// up81 real-DB migration verification (RM2-02 KeyStateCheckpoint, RM2-D2 §11-§12
// + RM2_P2_SCOPE_DECISIONS D/E; migration plan RM2-00B MIG v1 M2=81).
//
// Resets the schema, runs the full chain up1..up85 against a fresh database,
// then asserts:
//
//   - key_state_checkpoints exists with the RM2-D2 §11 columns and the §11
//     status CHECK constraint (PROPOSED/VERIFIED/FINALIZED/DISPUTED/SUPERSEDED)
//     rejecting an out-of-set status;
//
//   - the UNIQUE checkpoint_id key rejects a duplicate checkpoint (idempotency);
//
//   - a second RunMigrations is a no-op (no duplicated objects/indexes).
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -tags=integration -run TestUp81RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp81RealDB(t *testing.T) {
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

	// 1. key_state_checkpoints exists with the RM2-D2 §11 columns.
	assertUp84Columns(t, db, "key_state_checkpoints",
		"checkpoint_id", "subject_id", "aid", "sequence_number", "event_digest",
		"previous_event_digest", "current_control_key_hash", "next_control_key_commitment",
		"identity_epoch", "approval_evidence_root", "policy_version", "state_digest",
		"status", "chain_id", "tx_hash", "block_number", "created_at", "verified_at",
		"finalized_at")

	// 2. status CHECK rejects an out-of-set status (§11 frozen set).
	if _, err := db.Exec(
		`INSERT INTO key_state_checkpoints (checkpoint_id, subject_id, aid, sequence_number, event_digest, current_control_key_hash, state_digest, status)
		 VALUES (UNHEX('aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'), 'subj-bad', 'EA', 0, 'ED', 'EC', 'SD', 'INVALID_STATUS')`); err == nil {
		t.Fatalf("key_state_checkpoints status CHECK must reject 'INVALID_STATUS'")
	}
	if _, err := db.Exec(
		`INSERT INTO key_state_checkpoints (checkpoint_id, subject_id, aid, sequence_number, event_digest, current_control_key_hash, state_digest, status)
		 VALUES (UNHEX('bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb'), 'subj-ok', 'EA', 1, 'ED', 'EC', 'SD', 'PROPOSED')`); err != nil {
		t.Fatalf("key_state_checkpoints status CHECK must accept PROPOSED: %v", err)
	}
	assertUniqueIndex(t, db, "key_state_checkpoints", "uq_key_state_checkpoints_id")

	// 3. UNIQUE checkpoint_id rejects a duplicate (idempotency).
	if _, err := db.Exec(
		`INSERT INTO key_state_checkpoints (checkpoint_id, subject_id, aid, sequence_number, event_digest, current_control_key_hash, state_digest, status)
		 VALUES (UNHEX('bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb'), 'subj-dup', 'EA', 2, 'ED', 'EC', 'SD', 'PROPOSED')`); err == nil {
		t.Fatalf("duplicate key_state_checkpoints checkpoint_id must be rejected")
	}

	// 4. Re-run migrations — idempotent no-op.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUniqueIndex(t, db, "key_state_checkpoints", "uq_key_state_checkpoints_id")
}