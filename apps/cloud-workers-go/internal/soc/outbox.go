package soc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Evidence outbox statuses.
const (
	OutboxStatusPending   = "PENDING"
	OutboxStatusClaimed   = "CLAIMED"
	OutboxStatusSubmitted = "SUBMITTED"
	OutboxStatusAnchored  = "ANCHORED"
	OutboxStatusFailed    = "FAILED"
)

// EvidenceOutboxEntry is a row of the evidence_outbox durable intent queue.
type EvidenceOutboxEntry struct {
	ID          int64
	IntentID    string
	SubjectType string
	SubjectID   string
	PayloadHash string
	Status      string
	TxHash      sql.NullString
	Attempt     int
	LastError   sql.NullString
	CreatedAt   time.Time
}

// EvidenceOutbox is a crash-safe durable queue of evidence-anchor intents. A
// row persists in PENDING across a worker restart: restarting the process does
// not lose the intent, and a fresh consumer can reclaim it. Rows are claimed
// atomically (FOR UPDATE SKIP LOCKED + worker_id) to support multi-instance
// deployments without duplicate anchoring.
type EvidenceOutbox struct {
	db      *sql.DB
	timeout time.Duration
}

// NewEvidenceOutbox returns an EvidenceOutbox backed by db.
func NewEvidenceOutbox(db *sql.DB) *EvidenceOutbox {
	return &EvidenceOutbox{db: db, timeout: 10 * time.Second}
}

// Enqueue inserts an evidence-anchor intent as PENDING. It is idempotent on
// (subject_type, subject_id, payload_hash): a duplicate insert is a no-op that
// returns the existing row's ID, so retried callers cannot enqueue twice.
func (o *EvidenceOutbox) Enqueue(ctx context.Context, intentID, subjectType, subjectID, payloadHash string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	res, err := o.db.ExecContext(ctx, `
INSERT INTO evidence_outbox (intent_id, subject_type, subject_id, payload_hash, status, attempt)
VALUES (?, ?, ?, ?, ?, 0)
ON DUPLICATE KEY UPDATE intent_id = intent_id
`, intentID, subjectType, subjectID, payloadHash, OutboxStatusPending)
	if err != nil {
		return 0, fmt.Errorf("evidence outbox enqueue: %w", err)
	}
	if id, err := res.LastInsertId(); err == nil && id > 0 {
		return id, nil
	}
	// Duplicate (ON DUPLICATE KEY with no-op update returns LastInsertId 0 on
	// some drivers) — resolve the canonical id by payload.
	var id int64
	err = o.db.QueryRowContext(ctx, `
SELECT id FROM evidence_outbox WHERE subject_type = ? AND subject_id = ? AND payload_hash = ?
`, subjectType, subjectID, payloadHash).Scan(&id)
	return id, err
}

// ClaimBatch atomically claims up to limit PENDING rows for workerID. Each
// claimed row moves to CLAIMED with the worker recorded, so a crash after claim
// but before completion leaves the row recoverable by RecoverStuck.
func (o *EvidenceOutbox) ClaimBatch(ctx context.Context, workerID string, limit int) ([]EvidenceOutboxEntry, error) {
	tx, err := o.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
SELECT id, intent_id, subject_type, subject_id, payload_hash, status, COALESCE(tx_hash,''), attempt, COALESCE(last_error,'')
FROM evidence_outbox
WHERE status = ?
ORDER BY id ASC
LIMIT ? FOR UPDATE SKIP LOCKED
`, OutboxStatusPending, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []EvidenceOutboxEntry
	var txHash string
	var lastErr string
	for rows.Next() {
		var e EvidenceOutboxEntry
		if err := rows.Scan(&e.ID, &e.IntentID, &e.SubjectType, &e.SubjectID, &e.PayloadHash, &e.Status, &txHash, &e.Attempt, &lastErr); err != nil {
			return nil, err
		}
		if txHash != "" {
			e.TxHash = sql.NullString{String: txHash, Valid: true}
		}
		if lastErr != "" {
			e.LastError = sql.NullString{String: lastErr, Valid: true}
		}
		entries = append(entries, e)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	if len(entries) == 0 {
		return nil, nil
	}
	for _, e := range entries {
		if _, err := tx.ExecContext(ctx, `
UPDATE evidence_outbox SET status = ?, worker_id = ?, attempt = attempt + 1, updated_at = NOW() WHERE id = ?
`, OutboxStatusClaimed, workerID, e.ID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return entries, nil
}

// Complete marks a claimed row as SUBMITTED (tx submitted) or ANCHORED
// (receipt confirmed). Recording the tx_hash makes the row reconcile-able; a
// subsequent worker must never resubmit an intent with a tx_hash.
func (o *EvidenceOutbox) Complete(ctx context.Context, intentID, status, txHash string, blockNumber interface{}) error {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	_, err := o.db.ExecContext(ctx, `
UPDATE evidence_outbox
SET status = ?, tx_hash = ?, block_number = ?, worker_id = '', last_error = NULL, updated_at = NOW()
WHERE intent_id = ?
`, status, nullableString(txHash), blockNumber, intentID)
	if err != nil {
		return fmt.Errorf("evidence outbox complete: %w", err)
	}
	return nil
}

// Fail marks a claimed row FAILED with the error and clears the worker lock so
// a later run may retry (or the operator can inspect it).
func (o *EvidenceOutbox) Fail(ctx context.Context, intentID string, cause error) error {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	_, err := o.db.ExecContext(ctx, `
UPDATE evidence_outbox
SET status = ?, last_error = ?, worker_id = '', updated_at = NOW()
WHERE intent_id = ?
`, OutboxStatusFailed, cause.Error(), intentID)
	if err != nil {
		return fmt.Errorf("evidence outbox fail: %w", err)
	}
	return nil
}

// RecoverStuck resets rows that are CLAIMED by a worker but have not been
// updated within threshold back to PENDING so another worker (e.g. a fresh
// process after a restart) can take them over. This is the "pending across
// restart" recovery path: a PENDING row is never lost, and a CLAIMED row whose
// owner died becomes reclaimable.
func (o *EvidenceOutbox) RecoverStuck(ctx context.Context, threshold time.Duration) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	res, err := o.db.ExecContext(ctx, `
UPDATE evidence_outbox
SET status = ?, worker_id = '', updated_at = NOW()
WHERE status = ? AND worker_id != '' AND updated_at < DATE_SUB(NOW(), INTERVAL ? SECOND)
`, OutboxStatusPending, OutboxStatusClaimed, int64(threshold.Seconds()))
	if err != nil {
		return 0, fmt.Errorf("evidence outbox recover stuck: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// CountPending returns the number of rows currently in PENDING.
func (o *EvidenceOutbox) CountPending(ctx context.Context) (int64, error) {
	return o.countByStatus(ctx, OutboxStatusPending)
}

// CountByStatus returns the number of rows in the given status.
func (o *EvidenceOutbox) CountByStatus(ctx context.Context, status string) (int64, error) {
	return o.countByStatus(ctx, status)
}

func (o *EvidenceOutbox) countByStatus(ctx context.Context, status string) (int64, error) {
	var n int64
	err := o.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM evidence_outbox WHERE status = ?`, status).Scan(&n)
	return n, err
}

// ErrNotFound is returned when a row is unexpectedly absent.
var ErrNotFound = errors.New("soc: object not found")

func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
