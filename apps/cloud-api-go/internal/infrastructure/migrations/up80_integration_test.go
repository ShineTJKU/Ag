//go:build integration

// up80 real-DB migration verification (RM2-01 KERI control state, RM2-D2
// §9-§10 + RM2-ADR-001 DECISION-02; migration plan RM2-00B MIG v1 M1=80).
//
// Resets the schema, runs the full chain up1..up80 against a fresh database,
// then asserts:
//
//   - control_states exists with the RM2-D2 §9 columns and the §9 status CHECK
//     constraint (ACTIVE/ROTATING/DISPUTED/FORKED/RECOVERY_REQUIRED/REVOKED/
//     CLOSED) rejecting an out-of-set status;
//
//   - control_events exists with the RM2-D2 §10 UNIQUE(aid, sequence_number,
//     event_digest) key: exact duplicates are rejected (idempotency), while a
//     same-(aid, seq) DIFFERENT digest is persisted as a distinct fork record
//     that the application layer transitions to FORKED (never overwrites);
//
//   - a second RunMigrations is a no-op (no duplicated objects/indexes).
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -tags=integration -run TestUp80RealDB ./internal/infrastructure/migrations/
package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func TestUp80RealDB(t *testing.T) {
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

	// 1. control_states exists with the RM2-D2 §9 columns.
	assertUp84Columns(t, db, "control_states",
		"subject_id", "aid", "sequence_number", "latest_event_digest",
		"previous_event_digest", "current_key_digest", "next_key_commitment",
		"witness_state_digest", "status", "verified_at", "verification_source",
		"version", "created_at", "updated_at")

	// 2. control_states status CHECK rejects an out-of-set status (§9 frozen set).
	if _, err := db.Exec(
		`INSERT INTO control_states (subject_id, aid, sequence_number, latest_event_digest, current_key_digest, status, verified_at)
		 VALUES ('subj-bad', 'EG', 0, 'ED', 'EC', 'INVALID_STATUS', NOW())`); err == nil {
		t.Fatalf("control_states status CHECK must reject 'INVALID_STATUS'")
	}
	if _, err := db.Exec(
		`INSERT INTO control_states (subject_id, aid, sequence_number, latest_event_digest, current_key_digest, status, verified_at)
		 VALUES ('subj-ok', 'EG', 0, 'ED', 'EC', 'ACTIVE', NOW())`); err != nil {
		t.Fatalf("control_states status CHECK must accept ACTIVE: %v", err)
	}
	assertUniqueIndex(t, db, "control_states", "uq_control_states_aid")

	// 3. control_events: exact-duplicate (aid, seq, digest) is rejected by the
	//    UNIQUE key (idempotency), and a same-(aid, seq) DIFFERENT digest is
	//    PERSISTED as a distinct fork record (RM2-D2 §10 — the app transitions
	//    control_states to FORKED; the DB never overwrites a chain slot).
	const dig1 = "KDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDDD"
	const dig2 = "Kuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuuu"
	if _, err := db.Exec(
		`INSERT INTO control_events (aid, sequence_number, event_digest, key_digest, ilk, keys_json, next_commitment_json, verified_at)
		 VALUES ('aid-1', 1, '` + dig1 + `', 'KB', 'rot', JSON_ARRAY('KV'), JSON_ARRAY(), NOW())`); err != nil {
		t.Fatalf("insert first control_event: %v", err)
	}
	// same (aid, seq) with a DIFFERENT digest => persisted as a fork record.
	if _, err := db.Exec(
		`INSERT INTO control_events (aid, sequence_number, event_digest, key_digest, ilk, keys_json, next_commitment_json, verified_at)
		 VALUES ('aid-1', 1, '` + dig2 + `', 'KB', 'rot', JSON_ARRAY('KV'), JSON_ARRAY(), NOW())`); err != nil {
		t.Fatalf("control_events same (aid, seq) differing digest must persist as fork record: %v", err)
	}
	// exact-idempotent replay (same digest) is rejected as a duplicate (no 2nd row).
	if _, err := db.Exec(
		`INSERT INTO control_events (aid, sequence_number, event_digest, key_digest, ilk, keys_json, next_commitment_json, verified_at)
		 VALUES ('aid-1', 1, '` + dig1 + `', 'KB', 'rot', JSON_ARRAY('KV'), JSON_ARRAY(), NOW())`); err == nil {
		t.Fatalf("duplicate control_event (aid, seq, digest) must be rejected")
	}
	assertUniqueIndex(t, db, "control_events", "uq_control_events_aid_seq_digest")

	// 4. Re-run migrations — idempotent no-op.
	if err := RunMigrations(db); err != nil {
		t.Fatalf("second RunMigrations: %v", err)
	}
	assertUniqueIndex(t, db, "control_events", "uq_control_events_aid_seq_digest")
}
