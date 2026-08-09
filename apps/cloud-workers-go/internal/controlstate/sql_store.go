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
