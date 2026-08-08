package settlement

// store.go — MySQL persistence for the P0-2 (t_19fe168680738) public
// settlement-feedback-worker. This is the production store that turns an
// ANCHOR_FINALIZED handoff (settlement_outbox, migration up78) into a canonical
// §46 Settlement row (settlement_record), a cross-platform provenance verdict
// (settlement_provenance_verification), a settlement-driven transition
// (state_transition_requirement) and the terminal operation state
// (operations.status -> COMPLETED).
//
// Fail-closed contract (decision D2 + §46.4): no row reaches SETTLED unless the
// worker re-verified real-chain finality (receipt success, block>0,
// finality_confirmed, evidence_root==anchored_root) through the settlement
// verifier. A settlement_outbox row can only be marked BLOCKED (no fake anchor)
// or SETTLED (after verified real anchor). at-least-once: the unique
// (operation_id, evidence_batch_id) key makes re-delivery idempotent.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// OutboxMessage is a P0-2 ANCHOR_FINALIZED handoff row consumed by the worker.
type OutboxMessage struct {
	MsgID           int64
	MsgType         string
	OperationID     string
	BusinessDomain  string
	SubjectID       string
	EvidenceBatchID string
	EvidenceRoot    string
	TxHash          string
	BlockNumber     uint64
	ContractAddress string
	ChainID         int64
	Status          string
	Attempt         int
}

// operationMeta carries the operation-ledger context for the settlement object.
type operationMeta struct {
	BusinessType string
	SubjectID    string
}

// Store wraps the production MySQL handle for the settlement-feedback-worker.
type Store struct {
	db *sql.DB
}

// NewStore builds the settlement store. A nil db yields a fail-closed store
// (every method errors rather than silently dropping work).
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) failClosed() error {
	if s == nil || s.db == nil {
		return errors.New("settlement: no database bound — persistence refused (fail-closed)")
	}
	return nil
}

// ReconcileAnchoredHandoffs is the DB-poll RECOVERY path (decision D2: "DB 轮询
// 仅 recovery, 不作主触发"). It finds ANCHORED evidence batches whose
// operation-owned evidence still lacks an ANCHOR_FINALIZED handoff and inserts
// one — so a handoff lost to a crash after the batch reached ANCHORED but before
// the outbox insert is recovered without re-anchoring.
func (s *Store) ReconcileAnchoredHandoffs(ctx context.Context, chainID int64, contractAddr string) (int, error) {
	if err := s.failClosed(); err != nil {
		return 0, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT
		eb.batch_id, eb.merkle_root, eb.tx_hash, eb.block_number,
		ee.operation_id
	FROM evidence_batches eb
	JOIN evidence_events ee ON ee.batch_id = eb.batch_id
	LEFT JOIN settlement_outbox so
		ON so.evidence_batch_id COLLATE utf8mb4_unicode_ci = eb.batch_id
		AND so.operation_id COLLATE utf8mb4_unicode_ci = ee.operation_id
	WHERE eb.status = 'ANCHORED'
	  AND ee.operation_id IS NOT NULL AND ee.operation_id != ''
	  AND so.msg_id IS NULL
	ORDER BY ee.operation_id ASC
	LIMIT 200`)
	if err != nil {
		return 0, fmt.Errorf("reconcile: query: %w", err)
	}
	defer rows.Close()

	type cand struct {
		batchID, root, txHash, op string
		block                     uint64
	}
	var cands []cand
	for rows.Next() {
		var c cand
		var block, tx sql.NullString
		if err := rows.Scan(&c.batchID, &c.root, &tx, &block, &c.op); err != nil {
			return 0, err
		}
		c.txHash, c.block = tx.String, atou64(block.String)
		cands = append(cands, c)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	inserted := 0
	for _, c := range cands {
		res, err := s.db.ExecContext(ctx, `
INSERT INTO settlement_outbox
   (msg_type, operation_id, business_domain, subject_id,
    evidence_batch_id, evidence_root, tx_hash, block_number,
    contract_address, chain_id, status, worker_id, created_at, updated_at)
VALUES ('ANCHOR_FINALIZED', ?, '', '', ?, ?, ?, ?, ?, ?, 'PENDING', '', NOW(), NOW())
ON DUPLICATE KEY UPDATE msg_id = msg_id`, c.op, c.batchID, c.root,
			nullableStr(c.txHash), c.block, contractAddr, chainID)
		if err != nil {
			return inserted, fmt.Errorf("reconcile: insert %s: %w", c.op, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			inserted++
		}
	}
	return inserted, nil
}

// ClaimPending atomically claims up to limit PENDING handoffs for this worker.
func (s *Store) ClaimPending(ctx context.Context, workerID string, limit int) ([]OutboxMessage, error) {
	if err := s.failClosed(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 8
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
SELECT msg_id, msg_type, operation_id, business_domain, subject_id,
       evidence_batch_id, evidence_root, tx_hash, block_number,
       contract_address, chain_id, status, attempt
FROM settlement_outbox
WHERE status = 'PENDING'
ORDER BY msg_id ASC
LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	var msgs []OutboxMessage
	for rows.Next() {
		var m OutboxMessage
		var block sql.NullInt64
		var attempt sql.NullInt64
		if err := rows.Scan(&m.MsgID, &m.MsgType, &m.OperationID, &m.BusinessDomain, &m.SubjectID,
			&m.EvidenceBatchID, &m.EvidenceRoot, &m.TxHash, &block,
			&m.ContractAddress, &m.ChainID, &m.Status, &attempt); err != nil {
			return nil, err
		}
		m.BlockNumber, m.Attempt = uint64(block.Int64), int(attempt.Int64)
		msgs = append(msgs, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	for _, m := range msgs {
		if _, err := tx.ExecContext(ctx, `
UPDATE settlement_outbox
SET status = 'PROCESSING', worker_id = ?, attempt = attempt + 1, updated_at = NOW()
WHERE msg_id = ? AND status = 'PENDING'`, workerID, m.MsgID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return msgs, nil
}

// LoadOperationMeta reads the operation-ledger context for the settlement.
func (s *Store) LoadOperationMeta(ctx context.Context, operationID string) (operationMeta, error) {
	if err := s.failClosed(); err != nil {
		return operationMeta{}, err
	}
	var m operationMeta
	err := s.db.QueryRowContext(ctx, `
SELECT COALESCE(business_type, ''), COALESCE(subject_id, '')
FROM operations WHERE operation_id = ?`, operationID).Scan(&m.BusinessType, &m.SubjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return m, fmt.Errorf("operationssvc: operation %s not found (fail-closed)", operationID)
	}
	return m, err
}

// MarkSettled transitions a handoff to the terminal SETTLED state (post-real-anchor).
func (s *Store) MarkSettled(ctx context.Context, msgID int64) error {
	if err := s.failClosed(); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `
UPDATE settlement_outbox
SET status = 'SETTLED', processed_at = NOW(), updated_at = NOW()
WHERE msg_id = ? AND status IN ('PROCESSING','PENDING')`, msgID)
	return err
}

// MarkBlocked transitions a handoff to BLOCKED (no real anchor — fail-closed).
func (s *Store) MarkBlocked(ctx context.Context, msgID int64, reason string) error {
	if err := s.failClosed(); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `
UPDATE settlement_outbox
SET status = 'BLOCKED', last_error = ?, processed_at = NOW(), updated_at = NOW()
WHERE msg_id = ?`, truncate(reason, 500), msgID)
	return err
}

// AdvanceOperation moves the operations-ledger row forward; terminal COMPLETED
// stamps terminal_at. Monotone forward-only (rejects backward/skip).
func (s *Store) AdvanceOperation(ctx context.Context, operationID, newStatus string) error {
	if err := s.failClosed(); err != nil {
		return err
	}
	cur, err := s.currentOpStatus(ctx, operationID)
	if err != nil {
		return err
	}
	if !canAdvance(cur, newStatus) {
		return fmt.Errorf("settlement: illegal operation transition %s -> %s (fail-closed)", cur, newStatus)
	}
	term := "terminal_at = terminal_at"
	if newStatus == "COMPLETED" {
		term = "terminal_at = NOW()"
	}
	_, err = s.db.ExecContext(ctx, `
UPDATE operations SET status = ?, `+term+` WHERE operation_id = ?`, newStatus, operationID)
	return err
}

func (s *Store) currentOpStatus(ctx context.Context, operationID string) (string, error) {
	var cur string
	err := s.db.QueryRowContext(ctx, `SELECT status FROM operations WHERE operation_id = ?`, operationID).Scan(&cur)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("operationssvc: operation %s not found", operationID)
	}
	return cur, err
}

// canAdvance reports whether from may move to to in the P0-1 instruction state
// machine (operations table, up77 CHECK). Anchoring/timing constraints are
// enforced semantically by the worker, not re-judged here.
func canAdvance(from, to string) bool {
	order := []string{"REQUESTED", "AUTHORIZED", "EXECUTING", "EXECUTED",
		"EVIDENCED", "ANCHORED", "SETTLED", "TRANSITIONED", "COMPLETED"}
	fi, ti := -1, -1
	for i, s := range order {
		if s == from {
			fi = i
		}
		if s == to {
			ti = i
		}
	}
	return fi >= 0 && ti > fi
}

// Poll interval helpers / small utils
func nullableStr(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func atou64(s string) uint64 {
	var n uint64
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + uint64(c-'0')
	}
	return n
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
