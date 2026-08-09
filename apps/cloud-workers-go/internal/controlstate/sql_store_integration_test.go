//go:build integration

// sql_store real-DB verification for the RM2-01 ControlStatePort producer side
// (apps/cloud-workers-go/internal/controlstate + migration up80).
//
// Uses the shared isolated test DB aegisdrive_rm2_test (port 33308; the
// aegis_rm2_test role's owned database). Applies the authoritative up80 DDL
// (byte-identical to apps/cloud-api-go up80.go) after dropping the two control
// tables so it exercises the store SQL against the real table shape (the full
// migration chain up1..up80 is verified independently by cloud-api-go
// TestUp80RealDB). THEN asserts:
//
//   - UpsertEvents persists a verified event + the control_states projection;
//   - exact-idempotent replay (same aid/seq/digest) is a no-op (no 2nd row);
//   - a same-(aid, seq) DIFFERENT digest surfaces ErrControlForked so the
//     adapter can transition control_states to FORKED;
//   - GetState reads back the VERIFIED verdict; a missing subject fails closed
//     (sql.ErrNoRows) — no fabricated ACTIVE.
//
//   go test -tags=integration -run TestControlStateSQLStore ./internal/controlstate/
package controlstate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

const controlTestDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

func controlBootstrap(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", controlTestDSN)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	// reset only the two control tables (the rest of the shared schema survives)
	mustExecTest(t, db, "DROP TABLE IF EXISTS control_events, control_states")
	for _, ddl := range up80DDL() {
		mustExecTest(t, db, ddl)
	}
	return db
}

func up80DDL() []string {
	return []string{
		"CREATE TABLE IF NOT EXISTS control_states (" +
			"subject_id VARCHAR(128) NOT NULL PRIMARY KEY," +
			"aid VARCHAR(64) NOT NULL," +
			"sequence_number BIGINT NOT NULL," +
			"latest_event_digest VARCHAR(64) NOT NULL," +
			"previous_event_digest VARCHAR(64) NOT NULL DEFAULT ''," +
			"current_key_digest VARCHAR(64) NOT NULL," +
			"next_key_commitment VARCHAR(64) NOT NULL DEFAULT ''," +
			"witness_state_digest VARCHAR(64) NOT NULL DEFAULT ''," +
			"status VARCHAR(24) NOT NULL," +
			"verified_at DATETIME NOT NULL," +
			"verification_source VARCHAR(64) NOT NULL DEFAULT 'keri-verifier'," +
			"version BIGINT NOT NULL DEFAULT 1," +
			"created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP," +
			"updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP," +
			"UNIQUE KEY uq_control_states_aid (aid)," +
			"KEY idx_control_states_status (status)," +
			"KEY idx_control_states_seq (sequence_number)," +
			"CONSTRAINT chk_control_states_status CHECK (status IN ('ACTIVE','ROTATING','DISPUTED','FORKED','RECOVERY_REQUIRED','REVOKED','CLOSED'))" +
			") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
		"CREATE TABLE IF NOT EXISTS control_events (" +
			"id BIGINT AUTO_INCREMENT PRIMARY KEY," +
			"aid VARCHAR(64) NOT NULL," +
			"sequence_number BIGINT NOT NULL," +
			"event_digest VARCHAR(64) NOT NULL," +
			"previous_event_digest VARCHAR(64) NOT NULL DEFAULT ''," +
			"ilk VARCHAR(16) NOT NULL," +
			"keys_json JSON NOT NULL," +
			"next_commitment_json JSON NOT NULL," +
			"key_digest VARCHAR(64) NOT NULL," +
			"signatures_json JSON NULL," +
			"receipts_json JSON NULL," +
			"verified TINYINT(1) NOT NULL DEFAULT 1," +
			"verified_at DATETIME NOT NULL," +
			"created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP," +
			"UNIQUE KEY uq_control_events_aid_seq_digest (aid, sequence_number, event_digest)," +
			"KEY idx_control_events_aid_seq (aid, sequence_number)" +
			") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
	}
}

func mustExecTest(t *testing.T, db *sql.DB, stmt string, args ...interface{}) {
	t.Helper()
	if _, err := db.Exec(stmt, args...); err != nil {
		t.Fatalf("exec %q: %v", stmt, err)
	}
}

func TestControlStateSQLStore(t *testing.T) {
	db := controlBootstrap(t)
	defer db.Close()
	ctx := context.Background()
	store := NewSQLControlStateStore(db)

	ev := VerifiedControlEvent{AID: "EAGGGGGGGGGG1", Sequence: 0, EventDigest: "KDIG0", Status: StatusActive}
	if err := store.UpsertEvents(ctx, []VerifiedControlEvent{ev}); err != nil {
		t.Fatalf("UpsertEvents inception: %v", err)
	}
	rows := mustList(t, store, ctx, ev.AID)
	if len(rows) != 1 || rows[0].Sequence != 0 {
		t.Fatalf("expected 1 control_event row, got %d", len(rows))
	}
	cs, err := store.GetState(ctx, ev.AID)
	if err != nil {
		t.Fatalf("GetState: %v", err)
	}
	if cs.Status != StatusActive || cs.Sequence != 0 || cs.EventDigest != "KDIG0" {
		t.Fatalf("unexpected control_state: %+v", cs)
	}

	// exact-idempotent replay is a no-op
	if err := store.UpsertEvents(ctx, []VerifiedControlEvent{ev}); err != nil {
		t.Fatalf("idempotent replay: %v", err)
	}
	if rows = mustList(t, store, ctx, ev.AID); len(rows) != 1 {
		t.Fatalf("idempotent replay must not add a 2nd row, got %d", len(rows))
	}

	// rotate event advances the projection
	rot := VerifiedControlEvent{AID: ev.AID, Sequence: 1, EventDigest: "KDIG1", Status: StatusActive}
	if err := store.UpsertEvents(ctx, []VerifiedControlEvent{rot}); err != nil {
		t.Fatalf("UpsertEvents rotation: %v", err)
	}
	cs, err = store.GetState(ctx, ev.AID)
	if err != nil {
		t.Fatalf("GetState after rotate: %v", err)
	}
	if cs.Sequence != 1 || cs.EventDigest != "KDIG1" {
		t.Fatalf("control_state projection did not advance: %+v", cs)
	}

	// CONFLICTING digest at same (aid, seq) -> ErrControlForked
	fork := VerifiedControlEvent{AID: ev.AID, Sequence: 1, EventDigest: "KDIGEVIL", Status: StatusDisputed}
	err = store.UpsertEvents(ctx, []VerifiedControlEvent{fork})
	if !errors.Is(err, ErrControlForked) {
		t.Fatalf("expected ErrControlForked for conflicting digest, got %v", err)
	}
	if err := store.MarkForked(ctx, ev.AID); err != nil {
		t.Fatalf("MarkForked: %v", err)
	}
	cs, err = store.GetState(ctx, ev.AID)
	if err != nil {
		t.Fatalf("GetState after fork: %v", err)
	}
	if cs.Status != StatusForked {
		t.Fatalf("expected FORKED control_state, got %s", cs.Status)
	}

	// unknown subject -> sql.ErrNoRows (fail-closed)
	if _, err := store.GetState(ctx, "Eunknownsubject"); err != sql.ErrNoRows {
		t.Fatalf("expected sql.ErrNoRows for unknown subject, got %v", err)
	}
	_ = fmt.Sprint
}

func mustList(t *testing.T, s *SQLControlStateStore, ctx context.Context, aid string) []verifyEventRow {
	t.Helper()
	rows, err := s.ListEvents(ctx, aid)
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	return rows
}
