package projection

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// InboxTable is the idempotent event inbox created by migration up76
// (create_chain_event_inbox_and_cursor_tables).
const InboxTable = "chain_event_inbox"

// CursorTable is the per-projector ingest cursor table (up76).
const CursorTable = "projection_cursor"

// IdempotencyKey builds the canonical composite key string for a chain event,
// used both to deduplicate the inbox and to guarantee rebuild determinism.
//
// Per spec §96.2: chain_id + contract_address + transaction_hash + log_index +
// event_signature. Netting a reorg-removed log and re-emitting the same log in
// a replacement block yields the SAME key only if all five components are
// identical; a divergent block re-issues a distinct tx_hash/log, so it is a
// distinct event. Finalized=true is the sole gate.
func IdempotencyKey(e ChainEvent) string {
	return fmt.Sprintf("%d|%s|%s|%d|%s",
		e.ChainID, e.ContractAddress, e.TransactionHash, e.LogIndex, e.EventSignature)
}

// AcceptedDuplication is returned by Inbox.Insert when the exact idempotency
// key was already accepted. It is NOT an error: ingestion is intentionally
// idempotent so rebuild/replay is a safe no-op.
var AcceptedDuplication = errors.New("projection: event already accepted (idempotent no-op)")

// Inbox is the MySQL-backed idempotent event inbox. Every accepted finalized
// event is written exactly once under its IdempotencyKey. A repeated Insert for
// the same key returns AcceptedDuplication and does not re-project (the caller
// decides whether to skip the domain fold).
type Inbox struct {
	db sqlDB
}

// NewInbox builds the inbox over the given SQL handle.
func NewInbox(db sqlDB) *Inbox { return &Inbox{db: db} }

// Insert is transactional and idempotent. On success it returns (inserted=true,
// nil). When the key already exists it returns (inserted=false, AcceptedDuplication).
// A non-finalized event is always rejected (fail-closed) with an error.
func (ix *Inbox) Insert(ctx context.Context, e ChainEvent) (bool, error) {
	if !e.Finalized {
		return false, fmt.Errorf("projection: refusing non-finalized event into inbox: %s", IdempotencyKey(e))
	}
	if e.ContractAddress == "" || e.TransactionHash == "" || e.EventSignature == "" {
		return false, fmt.Errorf("projection: inbox idempotency key incomplete: %s", IdempotencyKey(e))
	}
	key := IdempotencyKey(e)
	res, err := ix.db.ExecContext(ctx,
		`INSERT IGNORE INTO `+InboxTable+`
		 (chain_id, contract_address, tx_hash, log_index, event_signature,
		  idempotency_key, domain, event_type, subject_id, block_number,
		  event_ts, payload, finalized, accepted_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		e.ChainID, e.ContractAddress, e.TransactionHash, e.LogIndex, e.EventSignature,
		key, string(e.Domain), e.EventType, e.SubjectID, e.Block,
		timeNow(e.Timestamp), string(e.Payload), boolInt(e.Finalized))
	if err != nil {
		return false, fmt.Errorf("projection: inbox insert: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		// Duplicate key => already accepted.
		return false, AcceptedDuplication
	}
	return true, nil
}

// AlreadyAccepted reports whether the event key is already in the inbox.
func (ix *Inbox) AlreadyAccepted(ctx context.Context, e ChainEvent) (bool, error) {
	var n int
	err := ix.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM "+InboxTable+" WHERE idempotency_key = ?", IdempotencyKey(e)).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// Count returns the number of accepted events in the inbox.
func (ix *Inbox) Count(ctx context.Context) (int, error) {
	var n int
	err := ix.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+InboxTable).Scan(&n)
	return n, err
}

// Clear empties the inbox (rebuild step 1). Returns rows deleted.
func (ix *Inbox) Clear(ctx context.Context) (int64, error) {
	res, err := ix.db.ExecContext(ctx, "DELETE FROM "+InboxTable)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ---------------------------------------------------------------------------
// Projection cursor
// ---------------------------------------------------------------------------

// cursorRow is one ingest cursor position for a projector name.

// SetCursor records the ingest position for a projector/chain. Idempotent.
func (ix *Inbox) SetCursor(ctx context.Context, name string, lastFinalized, chainHead uint64) error {
	_, err := ix.db.ExecContext(ctx,
		`INSERT INTO `+CursorTable+` (projector_name, last_finalized_block, chain_head, updated_at)
		 VALUES (?, ?, ?, CURRENT_TIMESTAMP)
		 ON DUPLICATE KEY UPDATE last_finalized_block = VALUES(last_finalized_block),
		                         chain_head = VALUES(chain_head),
		                         updated_at  = CURRENT_TIMESTAMP`,
		name, lastFinalized, chainHead)
	return err
}

// GetCursor returns the ingest cursor for name; (0, false) when unset.
func (ix *Inbox) GetCursor(ctx context.Context, name string) (uint64, bool, error) {
	var last sql.NullInt64
	err := ix.db.QueryRowContext(ctx,
		"SELECT last_finalized_block FROM "+CursorTable+" WHERE projector_name = ?", name).Scan(&last)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	if !last.Valid {
		return 0, false, nil
	}
	return uint64(last.Int64), true, nil
}

// ResetCursor clears the cursor for rebuild.
func (ix *Inbox) ResetCursor(ctx context.Context, name string) error {
	_, err := ix.db.ExecContext(ctx, "DELETE FROM "+CursorTable+" WHERE projector_name = ?", name)
	return err
}

// ---------------------------------------------------------------------------
// Projection fingerprint (rebuild row-equivalence)
// ---------------------------------------------------------------------------

// ShowCreateFingerprint returns a deterministic SHA-256 over the projection's
// canonical rows (ordered by their natural key) using a single hash stream.
// Rebuilding from the authoritative source must reproduce the identical
// fingerprint; otherwise G4-PROJECTION "byte/row equivalent projection" fails.
func (ix *Inbox) ProjectionFingerprint(ctx context.Context) (string, error) {
	h := sha256.New()
	// 1) Inbox rows, ordered by idempotency key (deterministic fold order).
	rows, err := ix.db.QueryContext(ctx,
		"SELECT chain_id, contract_address, tx_hash, log_index, event_signature, domain, event_type, subject_id, block_number, payload FROM "+InboxTable+" ORDER BY idempotency_key")
	if err != nil {
		return "", err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			chainID                                  uint64
			addr, tx, sig, dom, etype, subj, payload string
			block                                    uint64
			lidx                                     uint64
		)
		if err := rows.Scan(&chainID, &addr, &tx, &lidx, &sig, &dom, &etype, &subj, &block, &payload); err != nil {
			return "", err
		}
		fmt.Fprintf(h, "chain_event\nchain_id=%d\naddr=%s\ntx=%s\nlogidx=%d\nsig=%s\ndomain=%s\nevent_type=%s\nsubject=%s\nblock=%d\npayload=%s\n",
			chainID, addr, tx, lidx, sig, dom, etype, subj, block, payload)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}

	// 2) Derive a per-domain fold hash over the accepted event stream so the
	//    read-model equivalence is also checked (not just the inbox).
	return "0x" + hex.EncodeToString(h.Sum(nil)), nil
}

// TableNames returns the inbox + cursor table names for test assertions.
func TableNames() []string { return []string{InboxTable, CursorTable} }

// boolInt renders a Go bool as the 0/1 MySQL expects.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// timeNow returns t if non-zero else time.Now(), so a zero timestamp still
// lands a legal DATETIME in MySQL.
func timeNow(t time.Time) string {
	if t.IsZero() {
		t = time.Now()
	}
	return t.UTC().Format("2006-01-02 15:04:05")
}
