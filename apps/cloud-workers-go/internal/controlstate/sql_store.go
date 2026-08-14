package controlstate

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// SQLControlStateStore persists the VERIFIED control state to MySQL
// (migration up80: control_states + control_events). It is NOT an authority —
// it records the verified verdict of the keri-verifier so AuthorizeTyped and
// the audit trail can read the continuous-control fact.
//
// control_events is append-only with UNIQUE(aid, sequence_number, event_digest).
// A same-(aid, seq) event with a DIFFERENT digest is PERSISTED as a distinct
// fork record (RM2-D2 §10) and the caller (adapter) transitions control_states
// to FORKED. This store surfaces the conflict so the adapter never lets a fork
// silently overwrite a chain slot.
type SQLControlStateStore struct {
	DB *sql.DB
}

// NewSQLControlStateStore builds the store for a *sql.DB.
func NewSQLControlStateStore(db *sql.DB) *SQLControlStateStore {
	return &SQLControlStateStore{DB: db}
}

// ControlEventsDDL / ControlStatesDDL are the PRODUCTION DDL statements for the
// derived control read state (migration up80, owned by cloud-api-go). They are
// exposed here so the keri-verifier can ensure the derived tables exist on a
// fresh database before the first sink write (the verifier is the only
// production writer). The statements are byte-identical to migration up80.
const (
	ControlStatesDDL = `CREATE TABLE IF NOT EXISTS control_states (
		subject_id             VARCHAR(128) NOT NULL PRIMARY KEY,
		aid                    VARCHAR(64)  NOT NULL,
		sequence_number        BIGINT       NOT NULL,
		latest_event_digest    VARCHAR(64)  NOT NULL,
		previous_event_digest  VARCHAR(64)  NOT NULL DEFAULT '',
		current_key_digest     VARCHAR(64)  NOT NULL,
		next_key_commitment    VARCHAR(64)  NOT NULL DEFAULT '',
		witness_state_digest   VARCHAR(64)  NOT NULL DEFAULT '',
		status                 VARCHAR(24)  NOT NULL,
		verified_at            DATETIME     NOT NULL,
		verification_source    VARCHAR(64)  NOT NULL DEFAULT 'keri-verifier',
		version                BIGINT       NOT NULL DEFAULT 1,
		created_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uq_control_states_aid (aid),
		KEY idx_control_states_status (status),
		KEY idx_control_states_seq (sequence_number),
		CONSTRAINT chk_control_states_status CHECK (
			status IN ('ACTIVE','ROTATING','DISPUTED','FORKED','RECOVERY_REQUIRED','REVOKED','CLOSED')
		)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

	ControlEventsDDL = `CREATE TABLE IF NOT EXISTS control_events (
		id                   BIGINT       AUTO_INCREMENT PRIMARY KEY,
		aid                  VARCHAR(64)  NOT NULL,
		sequence_number      BIGINT       NOT NULL,
		event_digest         VARCHAR(64)  NOT NULL,
		previous_event_digest VARCHAR(64) NOT NULL DEFAULT '',
		ilk                  VARCHAR(16)  NOT NULL,
		keys_json            JSON         NOT NULL,
		next_commitment_json JSON         NOT NULL,
		key_digest           VARCHAR(64)  NOT NULL,
		signatures_json      JSON         NULL,
		receipts_json        JSON         NULL,
		verified             TINYINT(1)   NOT NULL DEFAULT 1,
		verified_at          DATETIME     NOT NULL,
		created_at           DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE KEY uq_control_events_aid_seq_digest (aid, sequence_number, event_digest),
		KEY idx_control_events_aid_seq (aid, sequence_number)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`
)

// EnsureSchema creates the derived control read state tables if absent
// (idempotent; mirrors migration up80). The keri-verifier calls this before
// the first sink write so the derived state can be projected even on a fresh
// database that has not yet run the cloud-api-go migration chain.
func (s *SQLControlStateStore) EnsureSchema(ctx context.Context) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("controlstate: nil store")
	}
	for _, ddl := range []string{ControlStatesDDL, ControlEventsDDL} {
		if _, err := s.DB.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("controlstate: ensure schema: %w", err)
		}
	}
	return nil
}

// RecordVerified implements VerifiedControlStateSink: it persists verified KEL
// commits as the derived control read state (control_events + control_states).
//
// It is called by the KERI authority ONLY after a real KEL commit — it never
// verifies, never applies KEL state, and never fabricates a verdict. Semantics:
//
//   - control_events: append-only. Exact replay (same aid/sequence/digest) is
//     an idempotent no-op; a recovery supersede (same aid/sequence with a
//     DIFFERENT digest, already accepted by the KEL) is inserted as a distinct
//     audit row (the UNIQUE key is (aid, sequence_number, event_digest)).
//   - control_states: advanced to the LAST event of each aid in the batch (the
//     authoritative tip the KEL engine just committed).
//
// Unlike UpsertEvents (the adapter's fork-probing variant), this sink performs
// NO fork probe: fork detection is the KEL engine's job (ErrFork etc.) and the
// engine never commits a fork, so the derived projection faithfully records
// whatever the KEL accepted — including recovery rollbacks.
func (s *SQLControlStateStore) RecordVerified(ctx context.Context, events []VerifiedControlEvent) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("controlstate: nil store")
	}
	if len(events) == 0 {
		return nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("controlstate: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, ev := range events {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO control_events (aid, sequence_number, event_digest, ilk, key_digest, keys_json, next_commitment_json, verified, verified_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, 1, NOW())
			 ON DUPLICATE KEY UPDATE event_digest = event_digest`,
			ev.AID, ev.Sequence, ev.EventDigest, ev.Ilk, ev.KeyDigest,
			mustJSONSlice(ev.Keys), mustJSONSlice(ev.NextKeyCommitment)); err != nil {
			return fmt.Errorf("controlstate: record control_event: %w", err)
		}
	}

	// advance control_states to the last event of each aid (batch order is the
	// KEL commit order; the last entry per aid is the authoritative tip).
	lastSeen := make(map[string]VerifiedControlEvent, len(events))
	for _, ev := range events {
		prev, ok := lastSeen[ev.AID]
		if !ok || ev.Sequence > prev.Sequence {
			lastSeen[ev.AID] = ev
		}
	}
	for aid, ev := range lastSeen {
		nextCommit := ""
		if len(ev.NextKeyCommitment) > 0 {
			nextCommit = ev.NextKeyCommitment[0]
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO control_states (subject_id, aid, sequence_number, latest_event_digest, current_key_digest, next_key_commitment, witness_state_digest, status, verified_at, verification_source)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), 'keri-verifier')
			 ON DUPLICATE KEY UPDATE
			   sequence_number=VALUES(sequence_number),
			   latest_event_digest=VALUES(latest_event_digest),
			   current_key_digest=VALUES(current_key_digest),
			   next_key_commitment=VALUES(next_key_commitment),
			   witness_state_digest=VALUES(witness_state_digest),
			   status=VALUES(status),
			   verified_at=VALUES(verified_at)`,
			ev.SubjectID, aid, ev.Sequence, ev.EventDigest, ev.KeyDigest, nextCommit, ev.WitnessStateDigest, string(ev.Status)); err != nil {
			return fmt.Errorf("controlstate: record control_state for aid=%s: %w", aid, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("controlstate: commit: %w", err)
	}
	return nil
}

// ErrControlForked marks a same-(aid, seq) control event with a conflicting
// digest — the DB-level fork backstop / idempotency signal.
var ErrControlForked = fmt.Errorf("controlstate: CONTROL_FORK: conflicting digest for (aid, sequence)")

// UpsertEvents atomically persists a batch of verified control events in one
// transaction and refreshes the control_states projection for the subject.
// Returns nil on success; ErrControlForked when a conflicting (aid, seq) event
// reference is detected by the UNIQUE key on re-application.
func (s *SQLControlStateStore) UpsertEvents(ctx context.Context, events []VerifiedControlEvent) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("controlstate: nil store")
	}
	if len(events) == 0 {
		return nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("controlstate: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, ev := range events {
		// detect fork: an existing row at (aid, seq) with a different digest
		var existingDigest string
		err := tx.QueryRowContext(ctx,
			`SELECT event_digest FROM control_events WHERE aid=? AND sequence_number=? LIMIT 1`,
			ev.AID, ev.Sequence).Scan(&existingDigest)
		switch {
		case err == nil:
			if existingDigest != ev.EventDigest {
				return ErrControlForked
			}
			// idempotent replay of the exact same (aid, seq, digest) — no-op.
			continue
		case err == sql.ErrNoRows:
			// fall through to insert
		default:
			return fmt.Errorf("controlstate: probe control_events: %w", err)
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO control_events (aid, sequence_number, event_digest, ilk, key_digest, keys_json, next_commitment_json, verified, verified_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, 1, NOW())`,
			ev.AID, ev.Sequence, ev.EventDigest, ev.Ilk, ev.KeyDigest,
			mustJSONSlice(ev.Keys), mustJSONSlice(ev.NextKeyCommitment)); err != nil {
			return fmt.Errorf("controlstate: insert control_event: %w", err)
		}
	}

	// refresh control_states projection from the last event of each aid
	lastSeen := make(map[string]VerifiedControlEvent, len(events))
	for _, ev := range events {
		prev, ok := lastSeen[ev.AID]
		if !ok || ev.Sequence > prev.Sequence {
			lastSeen[ev.AID] = ev
		}
	}
	for aid, ev := range lastSeen {
		nextCommit := ""
		if len(ev.NextKeyCommitment) > 0 {
			nextCommit = ev.NextKeyCommitment[0]
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO control_states (subject_id, aid, sequence_number, latest_event_digest, current_key_digest, next_key_commitment, witness_state_digest, status, verified_at, verification_source)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), 'keri-verifier')
			 ON DUPLICATE KEY UPDATE
			   sequence_number=VALUES(sequence_number),
			   latest_event_digest=VALUES(latest_event_digest),
			   current_key_digest=VALUES(current_key_digest),
			   next_key_commitment=VALUES(next_key_commitment),
			   witness_state_digest=VALUES(witness_state_digest),
			   status=VALUES(status),
			   verified_at=VALUES(verified_at)`,
			aid, aid, ev.Sequence, ev.EventDigest, ev.KeyDigest, nextCommit, ev.WitnessStateDigest, string(ev.Status)); err != nil {
			return fmt.Errorf("controlstate: upsert control_state for aid=%s: %w", aid, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("controlstate: commit: %w", err)
	}
	return nil
}

// GetState reads the current VERIFIED control state for a subject.
// sql.ErrNoRows (never recorded / not yet active) is returned so the caller
// fails closed.
func (s *SQLControlStateStore) GetState(ctx context.Context, subjectID string) (ControlState, error) {
	var cs ControlState
	var seq int64
	row := s.DB.QueryRowContext(ctx,
		`SELECT subject_id, aid, sequence_number, latest_event_digest, current_key_digest, next_key_commitment, status
		 FROM control_states WHERE subject_id=? LIMIT 1`, subjectID)
	var subj, aid, edig, kdig, ncom, status string
	if err := row.Scan(&subj, &aid, &seq, &edig, &kdig, &ncom, &status); err != nil {
		return cs, err
	}
	cs = ControlState{
		SubjectID:         subj,
		AID:               aid,
		Sequence:          seq,
		EventDigest:       edig,
		CurrentKeyDigest:  kdig,
		NextKeyCommitment: ncom,
		Status:            Status(status),
	}
	return cs, nil
}

// MarkForked transitions a subject's control state to FORKED (CONTROL_FORK
// detection surfaces at the app layer after the DB records both fork events).
func (s *SQLControlStateStore) MarkForked(ctx context.Context, subjectID string) error {
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE control_states SET status='FORKED', verified_at=NOW() WHERE subject_id=?`,
		subjectID); err != nil {
		return fmt.Errorf("controlstate: mark forked %s: %w", subjectID, err)
	}
	return nil
}

// verifyEventRow is a test/audit read of one control_event row.
type verifyEventRow struct {
	AID         string
	Sequence    int64
	EventDigest string
	Ilk         string
	KeyDigest   string
	Keys        []string
	Verified    bool
}

// ListEvents returns the persisted control_events for an AID (audit/replay).
func (s *SQLControlStateStore) ListEvents(ctx context.Context, aid string) ([]verifyEventRow, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT aid, sequence_number, event_digest, ilk, key_digest, keys_json, verified FROM control_events WHERE aid=? ORDER BY sequence_number ASC`, aid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []verifyEventRow
	for rows.Next() {
		var r verifyEventRow
		var keysJSON []byte
		if err := rows.Scan(&r.AID, &r.Sequence, &r.EventDigest, &r.Ilk, &r.KeyDigest, &keysJSON, &r.Verified); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(keysJSON, &r.Keys)
		out = append(out, r)
	}
	return out, rows.Err()
}

func mustJSONSlice(vals []string) []byte {
	b, err := json.Marshal(vals)
	if err != nil {
		return []byte("[]")
	}
	return b
}

var _ = time.Now
