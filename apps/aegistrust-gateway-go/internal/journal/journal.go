package journal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	protocol "aegisdrive/authorityprotocol"
	_ "modernc.org/sqlite"
)

var ErrNonceReplay = errors.New("journal: nonce replay detected")
var ErrOperationExists = errors.New("journal: operation already exists")

type Operation struct {
	OperationID string                  `json:"operation_id"`
	Domain      string                  `json:"domain"`
	Action      string                  `json:"action"`
	ResourceID  string                  `json:"resource_id"`
	Nonce       string                  `json:"nonce"`
	State       protocol.OperationState `json:"state"`
	LastError   string                  `json:"last_error,omitempty"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`
}

type Journal struct {
	db *sql.DB
}

func Open(ctx context.Context, path string) (*Journal, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("journal: database path is required")
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("journal: open: %w", err)
	}
	for _, pragma := range []string{"PRAGMA foreign_keys = ON", "PRAGMA journal_mode = WAL", "PRAGMA synchronous = FULL", "PRAGMA busy_timeout = 5000"} {
		if _, err := db.ExecContext(ctx, pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("journal: %s: %w", pragma, err)
		}
	}
	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return &Journal{db: db}, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS operations (
 operation_id TEXT PRIMARY KEY, domain TEXT NOT NULL, action TEXT NOT NULL,
 resource_id TEXT NOT NULL, nonce TEXT NOT NULL UNIQUE, state TEXT NOT NULL,
 last_error TEXT NOT NULL DEFAULT '', created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS operation_transitions (
 id INTEGER PRIMARY KEY AUTOINCREMENT, operation_id TEXT NOT NULL REFERENCES operations(operation_id),
 from_state TEXT NOT NULL, to_state TEXT NOT NULL, reason TEXT NOT NULL, observed_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS consumed_nonces (
 nonce TEXT PRIMARY KEY, operation_id TEXT NOT NULL, consumed_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS authority_permits (
 permit_id TEXT PRIMARY KEY, operation_id TEXT NOT NULL UNIQUE, expires_at INTEGER NOT NULL,
 permit_json BLOB NOT NULL, consumed_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS execution_attempts (
 id INTEGER PRIMARY KEY AUTOINCREMENT, operation_id TEXT NOT NULL REFERENCES operations(operation_id),
 attempt INTEGER NOT NULL, result TEXT NOT NULL, observed_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS evidence_events (
 id INTEGER PRIMARY KEY AUTOINCREMENT, operation_id TEXT NOT NULL REFERENCES operations(operation_id),
 sequence INTEGER NOT NULL, event_type TEXT NOT NULL, event_hash TEXT NOT NULL, previous_hash TEXT NOT NULL,
 payload BLOB NOT NULL, observed_at INTEGER NOT NULL, UNIQUE(operation_id, sequence)
);
CREATE TABLE IF NOT EXISTS outbox_events (
 id INTEGER PRIMARY KEY AUTOINCREMENT, operation_id TEXT NOT NULL REFERENCES operations(operation_id),
 event_type TEXT NOT NULL, payload BLOB NOT NULL, status TEXT NOT NULL, attempts INTEGER NOT NULL DEFAULT 0,
 next_attempt_at INTEGER NOT NULL, created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS offline_dk_leases (lease_id TEXT PRIMARY KEY, vehicle_id TEXT NOT NULL, status TEXT NOT NULL, lease_json BLOB NOT NULL);
CREATE TABLE IF NOT EXISTS offline_dk_use_slots (lease_id TEXT NOT NULL, slot INTEGER NOT NULL, consumed_at INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(lease_id, slot));
CREATE TABLE IF NOT EXISTS v2x_allocations (allocation_id TEXT PRIMARY KEY, vehicle_id TEXT NOT NULL, epoch INTEGER NOT NULL, allocation_json BLOB NOT NULL);
CREATE TABLE IF NOT EXISTS v2x_counters (sender_id TEXT PRIMARY KEY, counter INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS authority_cache (cache_key TEXT PRIMARY KEY, value BLOB NOT NULL, expires_at INTEGER NOT NULL);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("journal: migrate: %w", err)
	}
	return nil
}

func (j *Journal) Close() error {
	if j == nil || j.db == nil {
		return nil
	}
	return j.db.Close()
}

func (j *Journal) Ready(ctx context.Context) bool {
	if j == nil || j.db == nil {
		return false
	}
	return j.db.PingContext(ctx) == nil
}

func (j *Journal) RecordReceived(ctx context.Context, env protocol.SignedOperationEnvelope, now time.Time) error {
	if err := env.Validate(); err != nil {
		return err
	}
	tx, err := j.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("journal: begin receive: %w", err)
	}
	defer tx.Rollback()
	var nonceOp string
	if err := tx.QueryRowContext(ctx, `SELECT operation_id FROM consumed_nonces WHERE nonce = ?`, env.Nonce).Scan(&nonceOp); err == nil {
		return fmt.Errorf("%w: nonce=%s operation_id=%s", ErrNonceReplay, env.Nonce, nonceOp)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("journal: nonce lookup: %w", err)
	}
	var existing string
	if err := tx.QueryRowContext(ctx, `SELECT operation_id FROM operations WHERE operation_id = ?`, env.OperationID).Scan(&existing); err == nil {
		return fmt.Errorf("%w: operation_id=%s", ErrOperationExists, existing)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("journal: operation lookup: %w", err)
	}
	stamp := now.Unix()
	if _, err := tx.ExecContext(ctx, `INSERT INTO operations(operation_id,domain,action,resource_id,nonce,state,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`, env.OperationID, env.BusinessDomain, env.Action, env.ResourceID, env.Nonce, protocol.StateReceived, stamp, stamp); err != nil {
		return fmt.Errorf("journal: insert operation: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO consumed_nonces(nonce,operation_id,consumed_at) VALUES(?,?,?)`, env.Nonce, env.OperationID, stamp); err != nil {
		return fmt.Errorf("journal: insert nonce: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO operation_transitions(operation_id,from_state,to_state,reason,observed_at) VALUES(?,?,?,?,?)`, env.OperationID, "", protocol.StateReceived, "ingress accepted", stamp); err != nil {
		return fmt.Errorf("journal: insert transition: %w", err)
	}
	return tx.Commit()
}

func (j *Journal) Transition(ctx context.Context, operationID string, to protocol.OperationState, reason string, now time.Time) error {
	tx, err := j.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("journal: begin transition: %w", err)
	}
	defer tx.Rollback()
	var from string
	if err := tx.QueryRowContext(ctx, `SELECT state FROM operations WHERE operation_id = ?`, operationID).Scan(&from); err != nil {
		return fmt.Errorf("journal: operation state: %w", err)
	}
	if err := protocol.ValidateTransition(protocol.OperationState(from), to); err != nil {
		return err
	}
	stamp := now.Unix()
	if _, err := tx.ExecContext(ctx, `UPDATE operations SET state=?,updated_at=?,last_error=? WHERE operation_id=?`, to, stamp, errorText(to, reason), operationID); err != nil {
		return fmt.Errorf("journal: update state: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO operation_transitions(operation_id,from_state,to_state,reason,observed_at) VALUES(?,?,?,?,?)`, operationID, from, to, reason, stamp); err != nil {
		return fmt.Errorf("journal: append transition: %w", err)
	}
	return tx.Commit()
}

func errorText(state protocol.OperationState, reason string) string {
	if state == protocol.StateDenied || state == protocol.StateBlocked || state == protocol.StateFrozen || state == protocol.StateFailed {
		return reason
	}
	return ""
}

func (j *Journal) Get(ctx context.Context, operationID string) (Operation, error) {
	var op Operation
	var state string
	var created, updated int64
	if err := j.db.QueryRowContext(ctx, `SELECT operation_id,domain,action,resource_id,nonce,state,last_error,created_at,updated_at FROM operations WHERE operation_id=?`, operationID).Scan(&op.OperationID, &op.Domain, &op.Action, &op.ResourceID, &op.Nonce, &state, &op.LastError, &created, &updated); err != nil {
		return Operation{}, err
	}
	op.State = protocol.OperationState(state)
	op.CreatedAt = time.Unix(created, 0).UTC()
	op.UpdatedAt = time.Unix(updated, 0).UTC()
	return op, nil
}

func (j *Journal) Integrity(ctx context.Context) error {
	var result string
	if err := j.db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&result); err != nil {
		return err
	}
	if strings.ToLower(result) != "ok" {
		return fmt.Errorf("journal: integrity_check=%s", result)
	}
	return nil
}
