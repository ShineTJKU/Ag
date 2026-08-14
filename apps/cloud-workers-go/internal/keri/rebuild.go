package keri

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"aegisdrive/cloud-workers-go/internal/controlstate"
)

// RebuildDerivedControlState (PRE-CPDL-KERI-02) re-derives the compatible
// control read state (control_events + control_states, migration up80) from
// the AUTHORITATIVE KEL (kel_events + kel_current_state).
//
// Authority invariants (frozen): kel_* is the single KERI truth; the derived
// control state is a projection of committed KEL facts. This function is the
// deterministic rebuild path used for:
//
//   - historical-data migration: legacy verified=1 rows whose (aid,digest) can
//     be linked to the KEL are re-derived here (rows that cannot be linked are
//     isolated fail-closed by migration up99 — never auto-trusted);
//   - self-healing: a sink write that failed after a KEL commit is repaired on
//     the next verifier startup (KEL commit + derived projection converge).
//
// It is idempotent: running it twice yields the same derived state. It NEVER
// fabricates a verdict — every row originates from a committed KEL event.
func RebuildDerivedControlState(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("keri: rebuild: nil db")
	}
	// The derived tables must exist (idempotent; mirrors migration up80).
	store := controlstate.NewSQLControlStateStore(db)
	if err := store.EnsureSchema(ctx); err != nil {
		return fmt.Errorf("keri: rebuild: ensure derived schema: %w", err)
	}

	// 1. control_events: replay every committed KEL event (fn order per AID)
	//    as a VERIFIED derived row. Exact replay is a no-op; a KEL-linked row
	//    that a fail-closed migration had un-verified is restored to verified.
	rows, err := db.QueryContext(ctx, `
		SELECT k.aid, k.sn, k.digest, k.raw
		FROM kel_events k
		JOIN kel_first_seen f ON f.aid = k.aid AND f.digest = k.digest
		ORDER BY f.fn`)
	if err != nil {
		return fmt.Errorf("keri: rebuild: read kel_events: %w", err)
	}
	defer rows.Close()
	var evRows []struct {
		AID  string
		SN   int64
		D    string
		Raw  []byte
		Ilk  string
		Keys []string
		Next []string
		Prev string
		KD   string
	}
	for rows.Next() {
		var r struct {
			AID string
			SN  int64
			D   string
			Raw []byte
		}
		if err := rows.Scan(&r.AID, &r.SN, &r.D, &r.Raw); err != nil {
			return fmt.Errorf("keri: rebuild: scan kel_event: %w", err)
		}
		evRows = append(evRows, struct {
			AID  string
			SN   int64
			D    string
			Raw  []byte
			Ilk  string
			Keys []string
			Next []string
			Prev string
			KD   string
		}{AID: r.AID, SN: r.SN, D: r.D, Raw: r.Raw})
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("keri: rebuild: kel_events iteration: %w", err)
	}
	for i := range evRows {
		var m map[string]interface{}
		if err := json.Unmarshal(evRows[i].Raw, &m); err != nil {
			return fmt.Errorf("keri: rebuild: parse raw %s: %w", evRows[i].D, err)
		}
		evRows[i].Ilk, _ = m["t"].(string)
		evRows[i].Prev, _ = m["p"].(string)
		if k, ok := m["k"].([]interface{}); ok {
			for _, kv := range k {
				if s, ok := kv.(string); ok {
					evRows[i].Keys = append(evRows[i].Keys, s)
				}
			}
		}
		if n, ok := m["n"].([]interface{}); ok {
			for _, nv := range n {
				if s, ok := nv.(string); ok {
					evRows[i].Next = append(evRows[i].Next, s)
				}
			}
		}
		if len(evRows[i].Keys) > 0 {
			evRows[i].KD, _ = DigestFromBytes([]byte(evRows[i].Keys[0]))
		}
		if _, err := db.ExecContext(ctx, `
			INSERT INTO control_events
				(aid, sequence_number, event_digest, previous_event_digest, ilk,
				 keys_json, next_commitment_json, key_digest, verified, verified_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, NOW())
			ON DUPLICATE KEY UPDATE verified = 1, verified_at = NOW()`,
			evRows[i].AID, evRows[i].SN, evRows[i].D, evRows[i].Prev, evRows[i].Ilk,
			mustJSONStrings(evRows[i].Keys), mustJSONStrings(evRows[i].Next), evRows[i].KD); err != nil {
			return fmt.Errorf("keri: rebuild: upsert control_event %s/%d: %w", evRows[i].AID, evRows[i].SN, err)
		}
	}

	// 2. control_states: derive the CURRENT state from kel_current_state (the
	//    authoritative tip). The subject_id is preserved from an existing row
	//    (the ingress-resolved binding) or falls back to the AID itself —
	//    never a fabricated vehicle binding.
	cur, err := db.QueryContext(ctx, `
		SELECT aid, current_sn, current_digest, state_json FROM kel_current_state ORDER BY aid`)
	if err != nil {
		return fmt.Errorf("keri: rebuild: read kel_current_state: %w", err)
	}
	defer cur.Close()
	for cur.Next() {
		var aid, digest string
		var sn int64
		var stateJSON []byte
		if err := cur.Scan(&aid, &sn, &digest, &stateJSON); err != nil {
			return fmt.Errorf("keri: rebuild: scan kel_current_state: %w", err)
		}
		var st KELState
		if err := json.Unmarshal(stateJSON, &st); err != nil {
			return fmt.Errorf("keri: rebuild: unmarshal state %s: %w", aid, err)
		}
		// resolve the existing subject binding (or fall back to the AID)
		var subjectID string
		err := db.QueryRowContext(ctx,
			`SELECT subject_id FROM control_states WHERE aid = ? LIMIT 1`, aid).Scan(&subjectID)
		if err == sql.ErrNoRows {
			subjectID = aid
		} else if err != nil {
			return fmt.Errorf("keri: rebuild: resolve subject %s: %w", aid, err)
		}
		nextCommit := ""
		if len(st.Next) > 0 {
			nextCommit = st.Next[0].QB64
		}
		if _, err := db.ExecContext(ctx, `
			INSERT INTO control_states
				(subject_id, aid, sequence_number, latest_event_digest, current_key_digest,
				 next_key_commitment, witness_state_digest, status, verified_at, verification_source)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), 'keri-verifier')
			ON DUPLICATE KEY UPDATE
			   sequence_number=VALUES(sequence_number),
			   latest_event_digest=VALUES(latest_event_digest),
			   current_key_digest=VALUES(current_key_digest),
			   next_key_commitment=VALUES(next_key_commitment),
			   witness_state_digest=VALUES(witness_state_digest),
			   status=VALUES(status),
			   verified_at=VALUES(verified_at)`,
			subjectID, aid, sn, digest, keyDigestOf(&st), nextCommit, witnessStateDigestOf(&st),
			string(controlstate.Status(st.Status))); err != nil {
			return fmt.Errorf("keri: rebuild: upsert control_state %s: %w", aid, err)
		}
	}
	if err := cur.Err(); err != nil {
		return fmt.Errorf("keri: rebuild: kel_current_state iteration: %w", err)
	}
	return nil
}

func mustJSONStrings(vals []string) []byte {
	b, err := json.Marshal(vals)
	if err != nil {
		return []byte("[]")
	}
	return b
}
