package soc

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Reconcile finding types.
const (
	FindingMissingChainAnchor = "MISSING_CHAIN_ANCHOR"
	FindingTxWithoutAnchored  = "TX_HASH_NOT_ANCHORED"
	FindingStaleOutboxPending = "STALE_OUTBOX_PENDING"
)

// Reconciler scans the evidence pipeline for lost / inconsistent objects and
// records findings. Its two central guarantees map to the WP9 acceptance
// criteria:
//   - "object loss discoverable": a batch marked ANCHORED with no corresponding
//     chain_anchors record is reported as MISSING_CHAIN_ANCHOR.
//   - "tx_hash != ANCHORED": a batch carrying a tx_hash but not in ANCHORED
//     status is reported as TX_HASH_NOT_ANCHORED, so a recorded transaction
//     without a confirmed receipt is surfaced to operators instead of being
//     silently treated as anchored.
type Reconciler struct {
	db      *sql.DB
	timeout time.Duration
}

// Finding is one reconciliation issue.
type Finding struct {
	ObjectKind  string
	ObjectID    string
	FindingType string
	Message     string
}

// NewReconciler returns a Reconciler backed by db.
func NewReconciler(db *sql.DB) *Reconciler {
	return &Reconciler{db: db, timeout: 15 * time.Second}
}

// Run performs one reconciliation pass: it opens a run, scans for issues, and
// records each finding. It returns the number of issues found. A run with zero
// issues is still recorded so operators can prove the pipeline was checked.
func (r *Reconciler) Run(ctx context.Context) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	findings, err := r.scan(ctx, tx)
	if err != nil {
		return 0, err
	}

	res, err := tx.ExecContext(ctx, `
INSERT INTO anchor_reconcile_runs (total, found_issues, started_at, finished_at)
VALUES (?, ?, NOW(), NOW())
`, totalBatches(ctx, tx), len(findings))
	if err != nil {
		return 0, fmt.Errorf("reconciler insert run: %w", err)
	}
	runID, _ := res.LastInsertId()

	for _, f := range findings {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO anchor_reconcile_findings (run_id, object_kind, object_id, finding_type, message, created_at)
VALUES (?, ?, ?, ?, ?, NOW())
ON DUPLICATE KEY UPDATE message = VALUES(message), run_id = VALUES(run_id)
`, runID, f.ObjectKind, f.ObjectID, f.FindingType, f.Message); err != nil {
			return 0, fmt.Errorf("reconciler insert finding: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(findings), nil
}

func totalBatches(ctx context.Context, tx *sql.Tx) int {
	var n int
	_ = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM evidence_batches`).Scan(&n)
	return n
}

func (r *Reconciler) scan(ctx context.Context, tx *sql.Tx) ([]Finding, error) {
	var findings []Finding

	// 1. Batches marked ANCHORED but missing a chain_anchors record: the
	// on-chain object is lost / was never written.
	rows, err := tx.QueryContext(ctx, `
SELECT eb.batch_id
FROM evidence_batches eb
LEFT JOIN chain_anchors ca
  ON ca.anchor_type = 'evidence_batch' AND ca.subject_id = eb.batch_id
WHERE eb.status = 'ANCHORED' AND ca.id IS NULL
`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var batchID string
		if err := rows.Scan(&batchID); err != nil {
			rows.Close()
			return nil, err
		}
		findings = append(findings, Finding{
			ObjectKind:  "evidence_batch",
			ObjectID:    batchID,
			FindingType: FindingMissingChainAnchor,
			Message:     "evidence_batch is ANCHORED but has no chain_anchors record",
		})
	}
	rows.Close()
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	// 2. Batches carrying a tx_hash but not in ANCHORED status: recorded
	// transaction without a confirmed, anchored receipt.
	rows2, err := tx.QueryContext(ctx, `
SELECT batch_id, tx_hash, status
FROM evidence_batches
WHERE tx_hash IS NOT NULL AND tx_hash != '' AND status != 'ANCHORED'
`)
	if err != nil {
		return nil, err
	}
	for rows2.Next() {
		var batchID, txHash, status string
		if err := rows2.Scan(&batchID, &txHash, &status); err != nil {
			rows2.Close()
			return nil, err
		}
		findings = append(findings, Finding{
			ObjectKind:  "evidence_batch",
			ObjectID:    batchID,
			FindingType: FindingTxWithoutAnchored,
			Message:     fmt.Sprintf("evidence_batch has tx_hash=%s but status=%s (tx_hash present does not imply ANCHORED)", txHash, status),
		})
	}
	rows2.Close()
	if rows2.Err() != nil {
		return nil, rows2.Err()
	}

	// 3. Evidence intents stuck in the outbox (never reached receipt) beyond a
	// freshness window — a supply-side stall that is otherwise silent.
	rows3, err := tx.QueryContext(ctx, `
SELECT intent_id, subject_type, subject_id, status, updated_at
FROM evidence_outbox
WHERE status IN ('PENDING','SUBMITTED','CLAIMED')
  AND updated_at < DATE_SUB(NOW(), INTERVAL 30 MINUTE)
`)
	if err != nil {
		return nil, err
	}
	for rows3.Next() {
		var intentID, subjType, subjID, status string
		var updatedAt time.Time
		if err := rows3.Scan(&intentID, &subjType, &subjID, &status, &updatedAt); err != nil {
			rows3.Close()
			return nil, err
		}
		findings = append(findings, Finding{
			ObjectKind:  "evidence_outbox",
			ObjectID:    intentID,
			FindingType: FindingStaleOutboxPending,
			Message:     fmt.Sprintf("evidence intent %s (%s/%s) stale in %s since %s", intentID, subjType, subjID, status, updatedAt.Format(time.RFC3339)),
		})
	}
	rows3.Close()
	return findings, rows3.Err()
}

// RecentFindings returns the findings from the most recent run.
func (r *Reconciler) RecentFindings(ctx context.Context, limit int) ([]Finding, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT object_kind, object_id, finding_type, message
FROM anchor_reconcile_findings
ORDER BY finding_id DESC
LIMIT ?
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Finding
	for rows.Next() {
		var f Finding
		if err := rows.Scan(&f.ObjectKind, &f.ObjectID, &f.FindingType, &f.Message); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}
