package evidence

// State machine for evidence events:
//
//   UPLOADED / PENDING / LOCAL_ONLY  ──►  BATCHING  ──►  BATCHED
//        ▲                                    │
//        └────────── (recoverStuckBatching) ──┘   (if worker crashes)
//
//   Any state  ──►  FAILED  (irrecoverable error)
//
// BATCHING is a transient claim state.  When a worker claims events it sets
// anchor_status = 'BATCHING' and records batching_at = NOW().  If the worker
// crashes before completing the batch, recoverStuckBatching() resets events
// stuck longer than 5 minutes back to UPLOADED.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/cloud-workers-go/internal/protocol"
)

// Batch represents a successfully created evidence batch.
type Batch struct {
	BatchID        string
	BatchRoot      string // legacy linear concat-hash (deprecated, kept for audit compat)
	MerkleRoot     string // true Merkle Tree root (set for new batches)
	FirstEventID   string
	LastEventID    string
	EvidenceIDs    []string
	EventCount     int
	IsLegacyMerkle bool // true = merkle_root holds concat-hash (historical batch)
}

// Worker periodically claims unbatched evidence events and groups them into
// batches with a reproducible merkle root.
type Worker struct {
	cfg config.Config
	db  *sql.DB
	log *log.Logger
}

// NewWorker creates a Worker, opens and pings the database connection.
func NewWorker(ctx context.Context, cfg config.Config, logger *log.Logger) (*Worker, error) {
	if logger == nil {
		logger = log.Default()
	}
	db, err := sql.Open("mysql", cfg.DatabaseDSN)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(12)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Worker{cfg: cfg, db: db, log: logger}, nil
}

// Close releases the database connection pool.
func (w *Worker) Close() error {
	if w.db == nil {
		return nil
	}
	return w.db.Close()
}

// Run is the main worker loop.  It recovers any stuck BATCHING events first,
// then attempts to claim and batch new events.
func (w *Worker) Run(ctx context.Context) error {
	for {
		// Recover events left in BATCHING by a crashed worker before claiming
		// new work so they are available for the next ClaimBatch call.
		if err := w.recoverStuckBatching(ctx); err != nil && ctx.Err() == nil {
			w.log.Printf("evidence-worker recover_error=%v", err)
		}

		batch, err := w.ClaimBatch(ctx, w.cfg.EvidenceBatchSize)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			w.log.Printf("evidence-worker claim_error=%v", err)
		} else if batch != nil {
			w.log.Printf("evidence-worker batched batch_id=%s event_count=%d batch_root=%s first=%s last=%s",
				batch.BatchID, batch.EventCount, batch.BatchRoot, batch.FirstEventID, batch.LastEventID)
		}

		if w.cfg.Once {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.cfg.PollInterval):
		}
	}
}

// recoverStuckBatching finds events that a previous worker left in the
// BATCHING state for more than 5 minutes (crashed / lost lock) and resets
// them to UPLOADED so they can be claimed again.
func (w *Worker) recoverStuckBatching(ctx context.Context) error {
	result, err := w.db.ExecContext(ctx, `
UPDATE evidence_events
SET anchor_status = 'UPLOADED',
    batch_id      = NULL,
    batching_at   = NULL
WHERE anchor_status = 'BATCHING'
  AND batching_at IS NOT NULL
  AND batching_at < NOW() - INTERVAL 5 MINUTE
`)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n > 0 {
		w.log.Printf("evidence-worker recovered_stuck_batching count=%d", n)
	}
	return nil
}

// ClaimBatch atomically claims up to `limit` unbatched evidence events,
// writes a batch record, and transitions them to BATCHED — all within a
// single READ COMMITTED transaction using FOR UPDATE SKIP LOCKED to avoid
// contention with other workers.
//
// State transitions:
//
//	UPLOADED/PENDING/LOCAL_ONLY → BATCHING  (claim)
//	BATCHING                    → BATCHED   (commit batch)
//
// The batch_root is computed via protocol.BatchRoot as
// sha256_hex(join(sorted_by(sequence_number, event_hash), "|")). This is a
// linear concat-hash, NOT a Merkle tree — the field is named batch_root for
// backward compatibility with the evidence_batches table. A real Merkle tree
// is PLANNED for a future protocol version.
func (w *Worker) ClaimBatch(ctx context.Context, limit int) (*Batch, error) {
	if limit <= 0 {
		limit = 64
	}

	tx, err := w.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Step 1 – Lock and select unbatched events that are not already claimed.
	// Select seq (sequence_number) so protocol.BatchRoot can sort by seq.
	rows, err := tx.QueryContext(ctx, `
SELECT evidence_id,
       COALESCE(NULLIF(current_hash, ''), NULLIF(event_hash, ''), evidence_id),
       COALESCE(seq, 0)
FROM evidence_events
WHERE anchor_status IN ('UPLOADED', 'PENDING', 'LOCAL_ONLY')
  AND (batch_id IS NULL OR batch_id = '')
ORDER BY id ASC
LIMIT ?
FOR UPDATE SKIP LOCKED
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var evidenceIDs []string
	var hashEntries []protocol.EventHashEntry
	for rows.Next() {
		var evidenceID string
		var hashValue string
		var seq int64
		if err := rows.Scan(&evidenceID, &hashValue, &seq); err != nil {
			return nil, err
		}
		evidenceIDs = append(evidenceIDs, evidenceID)
		hashEntries = append(hashEntries, protocol.EventHashEntry{
			SequenceNumber: seq,
			EventHash:      hashValue,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Step 2 – No unclaimed events; nothing to do.
	if len(evidenceIDs) == 0 {
		return nil, nil
	}

	// Step 3 – Generate a unique batch ID scoped to this worker.
	batchID := fmt.Sprintf("BATCH-%d-%s", time.Now().UTC().UnixNano(), w.cfg.WorkerName)

	// Step 4 – Compute batch_root via protocol.BatchRoot (sorted by seq).
	// batch_root is the LEGACY linear concat-hash, kept for backward
	// compatibility with historical batches / audits / tests. New code MUST
	// use merkleRoot (true Merkle Tree root) as the integrity proof root.
	batchRoot := protocol.BatchRoot(hashEntries)

	// Compute the true Merkle Tree root + per-leaf proofs. BuildMerkleTree
	// sorts entries by SequenceNumber ASC, hashes leaves with domain separator
	// 0x00, builds pairwise parents with 0x01, and applies duplicate-last for
	// odd layers. See protocol/merkle.go for the full spec.
	merkleRoot, merkleLevels, leafHashes, err := protocol.BuildMerkleTree(hashEntries)
	if err != nil {
		return nil, fmt.Errorf("build merkle tree: %w", err)
	}
	proofs := make([][]protocol.ProofNode, len(hashEntries))
	for i := range hashEntries {
		p, perr := protocol.GenerateMerkleProof(hashEntries, i)
		if perr != nil {
			return nil, fmt.Errorf("generate merkle proof[%d]: %w", i, perr)
		}
		proofs[i] = p
	}
	levelsJSON, err := json.Marshal(merkleLevels)
	if err != nil {
		return nil, fmt.Errorf("marshal merkle levels: %w", err)
	}

	firstEventID := evidenceIDs[0]
	lastEventID := evidenceIDs[len(evidenceIDs)-1]

	// Step 5 – Mark events as BATCHING (transient claim state).
	{
		placeholders := strings.TrimRight(strings.Repeat("?,", len(evidenceIDs)), ",")
		args := make([]interface{}, 0, len(evidenceIDs))
		for _, eid := range evidenceIDs {
			args = append(args, eid)
		}
		query := fmt.Sprintf(`
UPDATE evidence_events
SET anchor_status = 'BATCHING',
    batch_id      = ?,
    batching_at   = NOW()
WHERE evidence_id IN (%s)
`, placeholders)
		allArgs := make([]interface{}, 0, len(args)+1)
		allArgs = append(allArgs, batchID)
		allArgs = append(allArgs, args...)
		if _, err := tx.ExecContext(ctx, query, allArgs...); err != nil {
			return nil, err
		}
	}

	// Step 6 – Insert the batch record.  ON DUPLICATE KEY acts as a safety
	// net in the (extremely unlikely) event of a batch_id collision.
	//
	// batch_root stores the legacy linear concat-hash (deprecated, kept for
	// audit compat). merkle_root stores the TRUE Merkle Tree root — never
	// write batchRoot into merkle_root. is_legacy_merkle=0 marks this batch
	// as a new-protocol batch eligible for Merkle proof verification.
	result, err := tx.ExecContext(ctx, `
INSERT INTO evidence_batches
  (batch_id, batch_root, merkle_root, merkle_levels_json, is_legacy_merkle,
   event_count, first_event_id, last_event_id, status,
   worker_id, retry_count, created_at, updated_at)
VALUES (?, ?, ?, ?, 0, ?, ?, ?, 'BATCHED', ?, 0, NOW(), NOW())
ON DUPLICATE KEY UPDATE updated_at = NOW()
`, batchID, batchRoot, merkleRoot, string(levelsJSON), len(evidenceIDs),
		firstEventID, lastEventID, w.cfg.WorkerName)
	if err != nil {
		return nil, err
	}
	// If the batch_id already existed (collision), ON DUPLICATE KEY would
	// return 2 rows affected.  Roll back so events revert to their original
	// state; the next poll cycle will retry with a fresh batch_id.
	if n, _ := result.RowsAffected(); n != 1 {
		return nil, fmt.Errorf("evidence-worker duplicate batch_id=%s (collision), retrying", batchID)
	}

	// Step 6.5 – Write per-event Merkle leaf hash, leaf index, and proof.
	// leaf_hash = sha256(0x00 || event_hash_bytes); merkle_index is the
	// position in the sorted-by-seq leaf layer; merkle_proof is the JSON
	// sibling path. This enables per-event proof verification without
	// rebuilding the tree.
	for i, eid := range evidenceIDs {
		proofJSON, err := json.Marshal(proofs[i])
		if err != nil {
			return nil, fmt.Errorf("marshal merkle proof for %s: %w", eid, err)
		}
		if _, err := tx.ExecContext(ctx, `
UPDATE evidence_events
SET leaf_hash    = ?,
    merkle_index = ?,
    merkle_proof = ?
WHERE evidence_id = ?
`, leafHashes[i], i, string(proofJSON), eid); err != nil {
			return nil, err
		}
	}

	// Step 7 – Promote events from BATCHING to BATCHED.
	{
		placeholders := strings.TrimRight(strings.Repeat("?,", len(evidenceIDs)), ",")
		args := make([]interface{}, 0, len(evidenceIDs)+1)
		args = append(args, batchID)
		for _, eid := range evidenceIDs {
			args = append(args, eid)
		}
		query := fmt.Sprintf(`
UPDATE evidence_events
SET anchor_status = 'BATCHED',
    batch_id      = ?
WHERE evidence_id IN (%s)
`, placeholders)
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return nil, err
		}
	}

	// Step 8 – Write audit log.
	if _, err := tx.ExecContext(ctx, `
INSERT INTO operator_audit_logs (action, status, actor_id, details, entity_type, entity_id, created_at)
VALUES ('evidence.batch.created', 'SUCCESS', 0, ?, 'evidence_batch', ?, NOW())
`, fmt.Sprintf("Evidence batch %s created with %d events", batchID, len(evidenceIDs)), batchID); err != nil {
		return nil, err
	}

	// Step 9 – Commit the entire state transition atomically.
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &Batch{
		BatchID:        batchID,
		BatchRoot:      batchRoot,
		MerkleRoot:     merkleRoot,
		FirstEventID:   firstEventID,
		LastEventID:    lastEventID,
		EvidenceIDs:    evidenceIDs,
		EventCount:     len(evidenceIDs),
		IsLegacyMerkle: false,
	}, nil
}
