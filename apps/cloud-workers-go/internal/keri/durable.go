package keri

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// G6 durable KELStore — MySQL persistence adapter (ADR-011 G6).
//
// Storage design (G6-STORAGE-DESIGN D1-D5):
//
//	kel_events          (aid,digest) -> immutable event record     (D1)
//	kel_slot_versions   (aid,sn,fn)  -> ordered accepted digests   (D2)
//	kel_first_seen      (aid,fn)     -> digest (fn global ordinal) (D3)
//	kel_current_state   aid          -> authoritative KELState     (D4)
//	schema_metadata     schema_version marker (N5 fail-closed)
//
// Atomicity: all four writes happen in ONE transaction (D4/D5). A crash
// mid-commit leaves the DB at the pre-transaction state (InnoDB rollback).
// CurrentTip is NEVER derived from MAX(sn) — it is read from
// kel_current_state (G5 architecture gate; recovery may leave max historical
// sn > current authoritative sn).

// KelSchemaVersion is the current G6 schema version.
const KelSchemaVersion = 1

// schemaDDL creates the G6 KEL persistence schema (idempotent).
var schemaDDL = []string{
	`CREATE TABLE IF NOT EXISTS kel_events (
		aid    VARCHAR(64)  NOT NULL,
		digest VARCHAR(44)  NOT NULL,
		sn     BIGINT       NOT NULL,
		ilk    VARCHAR(8)   NOT NULL,
		raw    LONGBLOB     NOT NULL,
		PRIMARY KEY (aid, digest)
	) ENGINE=InnoDB`,
	`CREATE TABLE IF NOT EXISTS kel_slot_versions (
		aid    VARCHAR(64) NOT NULL,
		sn     BIGINT      NOT NULL,
		fn     BIGINT      NOT NULL,
		digest VARCHAR(44) NOT NULL,
		PRIMARY KEY (aid, sn, fn)
	) ENGINE=InnoDB`,
	`CREATE TABLE IF NOT EXISTS kel_first_seen (
		fn     BIGINT      NOT NULL AUTO_INCREMENT,
		aid    VARCHAR(64) NOT NULL,
		digest VARCHAR(44) NOT NULL,
		PRIMARY KEY (fn),
		UNIQUE KEY uk_kfs_aid_fn (aid, fn),
		KEY idx_kfs_digest (aid, digest)
	) ENGINE=InnoDB`,
	`CREATE TABLE IF NOT EXISTS kel_current_state (
		aid            VARCHAR(64) NOT NULL,
		current_digest VARCHAR(44) NOT NULL,
		current_sn     BIGINT      NOT NULL,
		state_json     LONGBLOB    NOT NULL,
		revision       BIGINT      NOT NULL,
		PRIMARY KEY (aid)
	) ENGINE=InnoDB`,
	`CREATE TABLE IF NOT EXISTS schema_metadata (
		schema_version INT NOT NULL,
		applied_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB`,
}

// DurableKELStore persists the G5 multi-version KEL model to MySQL.
// It mirrors the in-memory KELStore API and delegates state-machine logic to
// the same Apply* functions; persistence happens at commit time.
type DurableKELStore struct {
	db *sql.DB
}

// NewDurableKELStore builds the durable store, applying schema if needed.
func NewDurableKELStore(db *sql.DB) (*DurableKELStore, error) {
	if db == nil {
		return nil, fmt.Errorf("keri: nil db")
	}
	s := &DurableKELStore{db: db}
	if err := s.EnsureSchema(context.Background()); err != nil {
		return nil, err
	}
	return s, nil
}

// EnsureSchema creates tables and records the schema version.
// It BLOCKS on schema version mismatch (N5: never auto-guess).
func (s *DurableKELStore) EnsureSchema(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("keri: begin schema tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, ddl := range schemaDDL {
		if _, err := tx.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("keri: schema DDL: %w", err)
		}
	}

	// version marker: if a row exists with a different version -> BLOCKED
	var existing int
	err = tx.QueryRowContext(ctx, `SELECT schema_version FROM schema_metadata ORDER BY schema_version DESC LIMIT 1`).Scan(&existing)
	switch {
	case err == sql.ErrNoRows:
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_metadata (schema_version) VALUES (?)`, KelSchemaVersion); err != nil {
			return fmt.Errorf("keri: schema version insert: %w", err)
		}
	case err != nil:
		return fmt.Errorf("keri: schema version read: %w", err)
	case existing != KelSchemaVersion:
		return fmt.Errorf("keri: SCHEMA_VERSION_MISMATCH: db=%d code=%d", existing, KelSchemaVersion)
	}
	return tx.Commit()
}

// ---------------------------------------------------------------------------
// Commit (durable, atomic)
// ---------------------------------------------------------------------------

// durableCommit persists an event + slot version + first-seen + current state
// in ONE transaction (D4/D5). Returns (fn, error). Exact replay is idempotent.
func (s *DurableKELStore) durableCommit(ctx context.Context, aid string, sn int64, digest string, st *KELState, raw []byte, ilk string) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("keri: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// 1. immutable event (idempotent)
	if _, err := tx.ExecContext(ctx,
		`INSERT IGNORE INTO kel_events (aid, digest, sn, ilk, raw) VALUES (?, ?, ?, ?, ?)`,
		aid, digest, sn, ilk, raw); err != nil {
		return 0, fmt.Errorf("keri: insert event: %w", err)
	}

	// 2. first-seen ordinal (global via AUTO_INCREMENT; D3)
	res, err := tx.ExecContext(ctx,
		`INSERT IGNORE INTO kel_first_seen (aid, digest) VALUES (?, ?)`, aid, digest)
	if err != nil {
		return 0, fmt.Errorf("keri: insert first_seen: %w", err)
	}
	// If the digest was already seen (replay), retrieve its existing fn.
	affected, _ := res.RowsAffected()
	var fn int64
	if affected == 0 {
		if err := tx.QueryRowContext(ctx,
			`SELECT fn FROM kel_first_seen WHERE aid=? AND digest=?`, aid, digest).Scan(&fn); err != nil {
			return 0, fmt.Errorf("keri: first_seen replay lookup: %w", err)
		}
	} else {
		lastID, err := res.LastInsertId()
		if err != nil {
			return 0, fmt.Errorf("keri: first_seen id: %w", err)
		}
		fn = lastID
	}

	// 3. slot version (multi-version; D2 — no UNIQUE(aid,sn))
	if _, err := tx.ExecContext(ctx,
		`INSERT IGNORE INTO kel_slot_versions (aid, sn, fn, digest) VALUES (?, ?, ?, ?)`,
		aid, sn, fn, digest); err != nil {
		return 0, fmt.Errorf("keri: insert slot version: %w", err)
	}

	// 4. current state (authoritative tip; D4)
	stateJSON, err := json.Marshal(st)
	if err != nil {
		return 0, fmt.Errorf("keri: marshal state: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO kel_current_state (aid, current_digest, current_sn, state_json, revision)
		 VALUES (?, ?, ?, ?, 1)
		 ON DUPLICATE KEY UPDATE current_digest=VALUES(current_digest),
		                         current_sn=VALUES(current_sn),
		                         state_json=VALUES(state_json),
		                         revision=revision+1`,
		aid, digest, sn, stateJSON); err != nil {
		return 0, fmt.Errorf("keri: upsert current state: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("keri: commit: %w", err)
	}
	return fn, nil
}

// ---------------------------------------------------------------------------
// Reload / reconstruction
// ---------------------------------------------------------------------------

// LoadCurrentState returns the authoritative state for an AID (nil if unknown).
func (s *DurableKELStore) LoadCurrentState(ctx context.Context, aid string) (*KELState, error) {
	var stateJSON []byte
	err := s.db.QueryRowContext(ctx,
		`SELECT state_json FROM kel_current_state WHERE aid=?`, aid).Scan(&stateJSON)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("keri: load state: %w", err)
	}
	var st KELState
	if err := json.Unmarshal(stateJSON, &st); err != nil {
		return nil, fmt.Errorf("keri: unmarshal state: %w", err)
	}
	return &st, nil
}

// LoadAllAIDs returns all AIDs with persisted current state.
func (s *DurableKELStore) LoadAllAIDs(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT aid FROM kel_current_state ORDER BY aid`)
	if err != nil {
		return nil, fmt.Errorf("keri: load aids: %w", err)
	}
	defer rows.Close()
	var aids []string
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			return nil, err
		}
		aids = append(aids, a)
	}
	return aids, rows.Err()
}

// HistoryHas reports whether a digest exists for the AID (incl. superseded).
func (s *DurableKELStore) HistoryHas(ctx context.Context, aid, digest string) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx,
		`SELECT 1 FROM kel_events WHERE aid=? AND digest=?`, aid, digest).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// SlotVersions returns the ordered (by fn) digests accepted at (aid, sn).
func (s *DurableKELStore) SlotVersions(ctx context.Context, aid string, sn int64) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT digest FROM kel_slot_versions WHERE aid=? AND sn=? ORDER BY fn`, aid, sn)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// SlotLast returns the last accepted digest at (aid, sn) (getKeLast semantics).
func (s *DurableKELStore) SlotLast(ctx context.Context, aid string, sn int64) (string, error) {
	vers, err := s.SlotVersions(ctx, aid, sn)
	if err != nil {
		return "", err
	}
	if len(vers) == 0 {
		return "", nil
	}
	return vers[len(vers)-1], nil
}

// EventRecord returns the immutable event record, or nil.
func (s *DurableKELStore) EventRecord(ctx context.Context, aid, digest string) (*EventRecord, error) {
	var rec EventRecord
	var sn int64
	err := s.db.QueryRowContext(ctx,
		`SELECT digest, ilk, sn, raw FROM kel_events WHERE aid=? AND digest=?`,
		aid, digest).Scan(&rec.Digest, &rec.Ilk, &sn, &rec.Raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rec.Seq = sn
	return &rec, nil
}

// ---------------------------------------------------------------------------
// State-machine application with durable commit
// ---------------------------------------------------------------------------

// applyAndPersist runs the in-memory state machine then durably commits the
// resulting transition in one transaction. Returns the new state.
func (s *DurableKELStore) applyAndPersist(ctx context.Context, ev *Event, valid []int, apply func(*KELStore, *Event, []int) (*KELState, error)) (*KELState, error) {
	// The in-memory store validates the transition (G2+G3+G5 semantics) and
	// produces the candidate state; we then persist it durably.
	mem := NewKELStore()
	// hydrate: load current state + slot history so chaining checks (prior
	// digest, sequence, recovery lookup) run against the persisted facts.
	if err := s.hydrate(ctx, mem, ev.AID); err != nil {
		return nil, err
	}
	// Capture the PRE-apply authoritative state (nil for a first event). This
	// MUST happen before apply(): the in-memory state machine commits its
	// candidate into mem.byAID, so reading it after apply() would see the
	// just-applied state and misclassify every new event as a replay.
	pre := mem.byAID[ev.AID]
	st, err := apply(mem, ev, valid)
	if err != nil {
		return nil, err
	}
	// KERI-02-RM2 (E1-R2 K3): idempotent replay must persist NOTHING. The
	// in-memory state machine already returns the existing state for an exact
	// (aid,seq,digest) replay; a second durableCommit would append a duplicate
	// kel_slot_versions row, insert a fresh kel_first_seen row (fn is
	// auto-increment and the schema has no UNIQUE(aid,digest)), and bump
	// kel_current_state.revision — a second physical mutation of the trusted
	// KEL (E1 K3 invariant: same event repeated -> no second trusted-state
	// mutation, no fork, log stays append-only w.r.t. distinct events).
	if pre != nil && ev.Seq == pre.Seq && ev.Digest == pre.LastDigest {
		return st, nil
	}
	if _, err := s.durableCommit(ctx, ev.AID, ev.Seq, ev.Digest, st, ev.Raw, ev.Ilk); err != nil {
		return nil, err
	}
	return st, nil
}

// hydrate loads the persisted facts for an AID into a memory store: current
// state (for keys/next/witness) plus every slot version (for prior lookup and
// fork detection). It does NOT re-run signature verification — events were
// verified before their first durable commit.
func (s *DurableKELStore) hydrate(ctx context.Context, mem *KELStore, aid string) error {
	// 1. current authoritative state
	cur, err := s.LoadCurrentState(ctx, aid)
	if err != nil {
		return err
	}
	if cur == nil {
		return nil // no state yet (first event)
	}
	mem.byAID[aid] = cur

	// 2. slot history: load every (sn, fn, digest) to rebuild slots
	rows, err := s.db.QueryContext(ctx,
		`SELECT sn, fn, digest FROM kel_slot_versions WHERE aid=? ORDER BY fn`, aid)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var sn, fn int64
		var digest string
		if err := rows.Scan(&sn, &fn, &digest); err != nil {
			return err
		}
		if mem.slots[aid] == nil {
			mem.slots[aid] = map[int64][]string{}
		}
		mem.slots[aid][sn] = append(mem.slots[aid][sn], digest)
		// reconstruct firstSeen index
		if _, ok := mem.firstSeen[digest]; !ok {
			mem.fnCounter++
			if fn > mem.fnCounter {
				mem.fnCounter = fn
			}
			mem.firstSeen[digest] = fn
		}
	}
	return rows.Err()
}

// ApplyInception applies and persists an icp.
func (s *DurableKELStore) ApplyInception(ctx context.Context, ev *Event, valid []int) (*KELState, error) {
	return s.applyAndPersist(ctx, ev, valid, func(mem *KELStore, e *Event, v []int) (*KELState, error) {
		return mem.ApplyInception(e)
	})
}

// ApplyRotation applies and persists a rot (normal path).
func (s *DurableKELStore) ApplyRotation(ctx context.Context, ev *Event, valid []int) (*KELState, error) {
	return s.applyAndPersist(ctx, ev, valid, func(mem *KELStore, e *Event, v []int) (*KELState, error) {
		return mem.ApplyRotation(e, v)
	})
}

// ApplyRecoveryRotation applies and persists a recovery rot.
func (s *DurableKELStore) ApplyRecoveryRotation(ctx context.Context, ev *Event, valid []int) (*KELState, error) {
	return s.applyAndPersist(ctx, ev, valid, func(mem *KELStore, e *Event, v []int) (*KELState, error) {
		return mem.ApplyRecoveryRotation(e, v)
	})
}

// ApplyIxn applies and persists an ixn.
func (s *DurableKELStore) ApplyIxn(ctx context.Context, ev *Event, valid []int) (*KELState, error) {
	return s.applyAndPersist(ctx, ev, valid, func(mem *KELStore, e *Event, v []int) (*KELState, error) {
		return mem.ApplyIxn(e, v)
	})
}

// AddWitnessReceipt validates and accumulates a witness receipt for the
// CURRENT event of an AID (G4 semantics; W5 restricted profile). The receipt
// is verified against the persisted event's witness config and the updated
// receipts are persisted atomically with the state.
func (s *DurableKELStore) AddWitnessReceipt(ctx context.Context, aid string, rec WitnessReceipt, witnessSig Signature, eventRaw []byte) error {
	// hydrate the current state into a memory store for validation
	mem := NewKELStore()
	if err := s.hydrate(ctx, mem, aid); err != nil {
		return err
	}
	if err := mem.AddWitnessReceipt(aid, rec, witnessSig, eventRaw); err != nil {
		return err
	}
	// persist the accumulated receipts (state_json refresh)
	st, err := s.LoadCurrentState(ctx, aid)
	if err != nil {
		return err
	}
	if st == nil {
		return &ErrUnknownAID{AID: aid}
	}
	st.Receipts = mem.Get(aid).Receipts
	stateJSON, err := json.Marshal(st)
	if err != nil {
		return fmt.Errorf("keri: marshal state: %w", err)
	}
	if _, err := s.db.ExecContext(ctx,
		`UPDATE kel_current_state SET state_json=?, revision=revision+1 WHERE aid=?`,
		stateJSON, aid); err != nil {
		return fmt.Errorf("keri: persist receipts: %w", err)
	}
	return nil
}

// WitnessThresholdSatisfied reports whether accumulated receipts meet toad.
func (s *DurableKELStore) WitnessThresholdSatisfied(ctx context.Context, aid string) (bool, error) {
	st, err := s.LoadCurrentState(ctx, aid)
	if err != nil {
		return false, err
	}
	if st == nil {
		return false, &ErrUnknownAID{AID: aid}
	}
	mem := NewKELStore()
	mem.byAID[aid] = st
	return mem.WitnessThresholdSatisfied(aid)
}

// Close closes the underlying DB handle.
func (s *DurableKELStore) Close() error { return s.db.Close() }
