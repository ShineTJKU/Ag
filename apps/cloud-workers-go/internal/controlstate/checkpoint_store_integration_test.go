//go:build integration

// checkpoint_store real-DB verification for the RM2-02 KeyStateCheckpoint
// producer/reader side (apps/cloud-workers-go/internal/controlstate +
// migration up81). Uses the shared isolated test DB aegisdrive_rm2_test
// (port 33308). Applies the authoritative up81 DDL after dropping the
// checkpoint table so it exercises the store SQL against the real table shape,
// THEN asserts the PROPOSED -> VERIFIED -> FINALIZED lifecycle plus DISPUTED /
// SUPERSEDED terminal transitions and fail-closed missing-row behavior.
//
//	go test -tags=integration -run TestSQLCheckpointStore ./internal/controlstate/
package controlstate

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func up81DDL() []string {
	return []string{
		"CREATE TABLE IF NOT EXISTS key_state_checkpoints (" +
			"checkpoint_id BINARY(32) NOT NULL," +
			"subject_id VARCHAR(128) NOT NULL," +
			"aid VARCHAR(64) NOT NULL," +
			"sequence_number BIGINT NOT NULL," +
			"event_digest VARCHAR(64) NOT NULL," +
			"previous_event_digest VARCHAR(64) NOT NULL DEFAULT ''," +
			"current_control_key_hash VARCHAR(64) NOT NULL," +
			"next_control_key_commitment VARCHAR(255) NOT NULL DEFAULT ''," +
			"identity_epoch BIGINT NOT NULL DEFAULT 0," +
			"approval_evidence_root VARCHAR(64) NOT NULL DEFAULT ''," +
			"policy_version VARCHAR(64) NOT NULL DEFAULT ''," +
			"state_digest VARCHAR(64) NOT NULL," +
			"protocol_version VARCHAR(16) NOT NULL DEFAULT 'RM2-CKPT-V1'," +
			"status VARCHAR(16) NOT NULL," +
			"chain_id BIGINT NOT NULL DEFAULT 0," +
			"tx_hash VARCHAR(66) NOT NULL DEFAULT ''," +
			"block_number BIGINT NOT NULL DEFAULT 0," +
			"created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP," +
			"verified_at DATETIME NULL," +
			"finalized_at DATETIME NULL," +
			"UNIQUE KEY uq_key_state_checkpoints_id (checkpoint_id)," +
			"KEY idx_ksc_subject (subject_id, sequence_number)," +
			"KEY idx_ksc_status (status)," +
			"CONSTRAINT chk_key_state_checkpoints_status CHECK (" +
			"  status IN ('PROPOSED','VERIFIED','FINALIZED','DISPUTED','SUPERSEDED'))) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4",
	}
}

func checkpointBootstrap(t *testing.T) *sql.DB {
	t.Helper()
	db := controlBootstrap(t)
	// controlBootstrap drops control_events/control_states and reshapes them.
	// Also drop + recreate the checkpoint table with the authoritative up81 DDL.
	mustExecTest(t, db, "DROP TABLE IF EXISTS key_state_checkpoints")
	for _, ddl := range up81DDL() {
		mustExecTest(t, db, ddl)
	}
	return db
}

func sampleCheckpoint(subject string, seq int64) KeyStateCheckpoint {
	return KeyStateCheckpoint{
		CheckpointID:             EnsureCheckpointID(subject, "EA-ck", seq),
		SubjectID:                subject,
		AID:                      "EA-ck",
		SequenceNumber:           seq,
		EventDigest:              "ED-ck-" + subject,
		PreviousEventDigest:      "",
		CurrentControlKeyHash:    "CK-abcdef0123",
		NextControlKeyCommitment: "NC-xyz",
		IdentityEpoch:            seq,
		ApprovalEvidenceRoot:     "AR-0000000000000000000000000000000000000000000000000000000000000000",
		PolicyVersion:            "RM2-POLICY-v1",
		ProtocolVersion:          ProtocolVersion,
	}
}

func assertCheckpointRows(t *testing.T, db *sql.DB, checkpointID []byte, want int) {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM key_state_checkpoints WHERE checkpoint_id=?`, checkpointID).Scan(&n); err != nil {
		t.Fatalf("count checkpoints: %v", err)
	}
	if n != want {
		t.Fatalf("expected %d checkpoint rows, got %d", want, n)
	}
}

func TestSQLCheckpointStore(t *testing.T) {
	db := checkpointBootstrap(t)
	defer db.Close()
	ctx := context.Background()
	store := NewSQLCheckpointStore(db)

	cp := sampleCheckpoint("SUBJ-CP-1", 3)
	d, err := ComputeStateDigest(cp)
	if err != nil {
		t.Fatalf("ComputeStateDigest: %v", err)
	}
	cp.StateDigest = d

	// 1. InsertProposed -> PROPOSED row (digest persisted).
	if err := store.InsertProposed(ctx, cp); err != nil {
		t.Fatalf("InsertProposed: %v", err)
	}
	got, err := store.Get(ctx, cp.CheckpointID)
	if err != nil {
		t.Fatalf("Get after proposed: %v", err)
	}
	if got.Status != CpStatusProposed {
		t.Fatalf("expected PROPOSED, got %s", got.Status)
	}
	if got.StateDigest != cp.StateDigest {
		t.Fatalf("state_digest not persisted: %s vs %s", got.StateDigest, cp.StateDigest)
	}
	assertCheckpointRows(t, db, cp.CheckpointID, 1)

	// 2. Idempotent re-insert of the SAME checkpoint_id -> no 2nd row.
	if err := store.InsertProposed(ctx, cp); err != nil {
		t.Fatalf("re-InsertProposed should be idempotent no-op: %v", err)
	}
	assertCheckpointRows(t, db, cp.CheckpointID, 1)

	// 3. MarkVerified (PROPOSED->VERIFIED) + verified_at + anchor recorded.
	if err := store.MarkVerified(ctx, cp.CheckpointID, "0xTXV", 100, 20261209); err != nil {
		t.Fatalf("MarkVerified: %v", err)
	}
	got, _ = store.Get(ctx, cp.CheckpointID)
	if got.Status != CpStatusVerified {
		t.Fatalf("expected VERIFIED, got %s", got.Status)
	}
	if got.TxHash != "0xTXV" || got.BlockNumber != 100 || got.ChainID != 20261209 {
		t.Fatalf("anchor not persisted: tx=%s block=%d chain=%d", got.TxHash, got.BlockNumber, got.ChainID)
	}
	var vib sql.NullTime
	if err := db.QueryRow(`SELECT verified_at FROM key_state_checkpoints WHERE checkpoint_id=?`, cp.CheckpointID).Scan(&vib); err != nil {
		t.Fatalf("read verified_at: %v", err)
	}
	if !vib.Valid {
		t.Fatalf("verified_at must be set after MarkVerified")
	}

	// 4. MarkFinalized (VERIFIED->FINALIZED) + finalized_at recorded.
	if err := store.MarkFinalized(ctx, cp.CheckpointID, "0xTXF", 101); err != nil {
		t.Fatalf("MarkFinalized: %v", err)
	}
	got, _ = store.Get(ctx, cp.CheckpointID)
	if got.Status != CpStatusFinalized {
		t.Fatalf("expected FINALIZED, got %s", got.Status)
	}
	var fib sql.NullTime
	if err := db.QueryRow(`SELECT finalized_at FROM key_state_checkpoints WHERE checkpoint_id=?`, cp.CheckpointID).Scan(&fib); err != nil {
		t.Fatalf("read finalized_at: %v", err)
	}
	if !fib.Valid {
		t.Fatalf("finalized_at must be set after MarkFinalized")
	}

	// 5. MarkSuperseded (FINALIZED->SUPERSEDED).
	if err := store.MarkSuperseded(ctx, cp.CheckpointID); err != nil {
		t.Fatalf("MarkSuperseded: %v", err)
	}
	got, _ = store.Get(ctx, cp.CheckpointID)
	if got.Status != CpStatusSuperseded {
		t.Fatalf("expected SUPERSEDED, got %s", got.Status)
	}

	// 6. A separate PROPOSED row can be DISPUTED.
	cp2 := sampleCheckpoint("SUBJ-CP-2", 7)
	cp2.StateDigest, _ = ComputeStateDigest(cp2)
	if err := store.InsertProposed(ctx, cp2); err != nil {
		t.Fatalf("InsertProposed cp2: %v", err)
	}
	if err := store.MarkDisputed(ctx, cp2.CheckpointID); err != nil {
		t.Fatalf("MarkDisputed: %v", err)
	}
	got2, _ := store.Get(ctx, cp2.CheckpointID)
	if got2.Status != CpStatusDisputed {
		t.Fatalf("expected DISPUTED, got %s", got2.Status)
	}

	// 7. Missing checkpoint fails closed (never a fabricated row).
	if _, err := store.Get(ctx, make([]byte, 32)); !errors.Is(err, errCheckpointNotFound) {
		t.Fatalf("expected errCheckpointNotFound for missing checkpoint, got %v", err)
	}

	// 8. LatestForSubject returns the highest-sequence row for a subject.
	latest, err := store.LatestForSubject(ctx, "SUBJ-CP-1")
	if err != nil {
		t.Fatalf("LatestForSubject: %v", err)
	}
	if latest.Status != CpStatusSuperseded {
		t.Fatalf("expected latest subject cp superseded, got %s", latest.Status)
	}
}