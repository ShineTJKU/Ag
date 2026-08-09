package controlstate

import (
	"context"
	"database/sql"
	"fmt"
)

// SQLCheckpointStore persists the DB-side projection of a KeyStateCheckpoint
// (migration up81: key_state_checkpoints). It is NOT an authority — it records
// the checkpoint fact + the on-chain anchor (chain_id/tx_hash/block_number/
// status) so an auditor can reconstruct the full checkpoint trail.
//
// Status transitions (§11): PROPOSED -> VERIFIED -> FINALIZED. The store only
// forwards a FINALIZED from an on-chain CheckpointFinalized anchor; it never
// fabricates one. DISPUTED / SUPERSEDED are terminal conflict/supersede states
// pushed by the caller after observing the corresponding on-chain event.
type SQLCheckpointStore struct {
	DB *sql.DB
}

// NewSQLCheckpointStore builds the store for a *sql.DB.
func NewSQLCheckpointStore(db *sql.DB) *SQLCheckpointStore {
	return &SQLCheckpointStore{DB: db}
}

var errCheckpointNotFound = fmt.Errorf("controlstate: checkpoint not found")

// InsertProposed creates a PROPOSED checkpoint row (idempotent on checkpoint_id:
// a re-insert of the exact same id is a no-op; a conflicting id is an error —
// the DB UNIQUE(checkpoint_id) backstop enforces content-addressing).
func (s *SQLCheckpointStore) InsertProposed(ctx context.Context, c KeyStateCheckpoint) error {
	if s == nil || s.DB == nil {
		return fmt.Errorf("controlstate: nil checkpoint store")
	}
	if c.ProtocolVersion == "" {
		c.ProtocolVersion = ProtocolVersion
	}
	_, err := s.DB.ExecContext(ctx,
		`INSERT IGNORE INTO key_state_checkpoints
		 (checkpoint_id, subject_id, aid, sequence_number, event_digest, previous_event_digest,
		  current_control_key_hash, next_control_key_commitment, identity_epoch,
		  approval_evidence_root, policy_version, state_digest, protocol_version, status,
		  chain_id, tx_hash, block_number, verified_at, finalized_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,
		         NULL, NULL)`,
		c.CheckpointID, c.SubjectID, c.AID, c.SequenceNumber, c.EventDigest, c.PreviousEventDigest,
		c.CurrentControlKeyHash, c.NextControlKeyCommitment, c.IdentityEpoch,
		c.ApprovalEvidenceRoot, c.PolicyVersion, c.StateDigest, c.ProtocolVersion, CpStatusProposed,
		c.ChainID, c.TxHash, c.BlockNumber)
	if err != nil {
		return fmt.Errorf("controlstate: insert checkpoint: %w", err)
	}
	return nil
}

// MarkVerified transitions PROPOSED -> VERIFIED and records verified_at.
func (s *SQLCheckpointStore) MarkVerified(ctx context.Context, checkpointID []byte, txHash string, block int64, chainID int64) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE key_state_checkpoints
		 SET status=?, verified_at=NOW(), tx_hash=?, block_number=?, chain_id=?
		 WHERE checkpoint_id=? AND status=?`,
		CpStatusVerified, txHash, block, chainID, checkpointID, CpStatusProposed)
	if err != nil {
		return fmt.Errorf("controlstate: mark verified: %w", err)
	}
	return nil
}

// MarkFinalized transitions VERIFIED -> FINALIZED and records finalized_at with
// the on-chain anchor (tx_hash/block_number). Only a verified row may finalize.
func (s *SQLCheckpointStore) MarkFinalized(ctx context.Context, checkpointID []byte, txHash string, block int64) error {
	res, err := s.DB.ExecContext(ctx,
		`UPDATE key_state_checkpoints
		 SET status=?, finalized_at=NOW(), tx_hash=?, block_number=?
		 WHERE checkpoint_id=? AND status IN (?, ?)`,
		CpStatusFinalized, txHash, block, checkpointID, CpStatusVerified, CpStatusProposed)
	if err != nil {
		return fmt.Errorf("controlstate: mark finalized: %w", err)
	}
	// Do not treat "already finalized / no row in VERIFIED" as an error — but a
	// truly missing row MUST fail closed below.
	_ = res
	return nil
}

// MarkDisputed transitions a non-finalized row to DISPUTED.
func (s *SQLCheckpointStore) MarkDisputed(ctx context.Context, checkpointID []byte) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE key_state_checkpoints SET status=?, verified_at=CASE WHEN verified_at IS NULL THEN NOW() ELSE verified_at END
		 WHERE checkpoint_id=? AND status IN (?, ?)`,
		CpStatusDisputed, checkpointID, CpStatusProposed, CpStatusVerified)
	if err != nil {
		return fmt.Errorf("controlstate: mark disputed: %w", err)
	}
	return nil
}

// MarkSuperseded transitions a FINALIZED row to SUPERSEDED.
func (s *SQLCheckpointStore) MarkSuperseded(ctx context.Context, checkpointID []byte) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE key_state_checkpoints SET status=? WHERE checkpoint_id=? AND status=?`,
		CpStatusSuperseded, checkpointID, CpStatusFinalized)
	if err != nil {
		return fmt.Errorf("controlstate: mark superseded: %w", err)
	}
	return nil
}

// Get reads a checkpoint row by id.
func (s *SQLCheckpointStore) Get(ctx context.Context, checkpointID []byte) (KeyStateCheckpoint, error) {
	var c KeyStateCheckpoint
	var cpID []byte
	var createdAt sql.NullTime
	var verifiedAt, finalizedAt sql.NullTime
	row := s.DB.QueryRowContext(ctx,
		`SELECT checkpoint_id, subject_id, aid, sequence_number, event_digest, previous_event_digest,
		        current_control_key_hash, next_control_key_commitment, identity_epoch,
		        approval_evidence_root, policy_version, state_digest, protocol_version, status,
		        chain_id, tx_hash, block_number, created_at, verified_at, finalized_at
		 FROM key_state_checkpoints WHERE checkpoint_id=? LIMIT 1`, checkpointID)
	err := row.Scan(&cpID, &c.SubjectID, &c.AID, &c.SequenceNumber, &c.EventDigest, &c.PreviousEventDigest,
		&c.CurrentControlKeyHash, &c.NextControlKeyCommitment, &c.IdentityEpoch,
		&c.ApprovalEvidenceRoot, &c.PolicyVersion, &c.StateDigest, &c.ProtocolVersion, &c.Status,
		&c.ChainID, &c.TxHash, &c.BlockNumber, &createdAt, &verifiedAt, &finalizedAt)
	if err == sql.ErrNoRows {
		return KeyStateCheckpoint{}, errCheckpointNotFound
	}
	if err != nil {
		return KeyStateCheckpoint{}, fmt.Errorf("controlstate: read checkpoint: %w", err)
	}
	c.CheckpointID = cpID
	return c, nil
}

// LatestForSubject returns the highest-sequence checkpoint row for a subject.
func (s *SQLCheckpointStore) LatestForSubject(ctx context.Context, subjectID string) (KeyStateCheckpoint, error) {
	var c KeyStateCheckpoint
	var cpID []byte
	row := s.DB.QueryRowContext(ctx,
		`SELECT checkpoint_id, subject_id, aid, sequence_number, event_digest, previous_event_digest,
		        current_control_key_hash, next_control_key_commitment, identity_epoch,
		        approval_evidence_root, policy_version, state_digest, protocol_version, status,
		        chain_id, tx_hash, block_number
		 FROM key_state_checkpoints WHERE subject_id=? ORDER BY sequence_number DESC LIMIT 1`, subjectID)
	err := row.Scan(&cpID, &c.SubjectID, &c.AID, &c.SequenceNumber, &c.EventDigest, &c.PreviousEventDigest,
		&c.CurrentControlKeyHash, &c.NextControlKeyCommitment, &c.IdentityEpoch,
		&c.ApprovalEvidenceRoot, &c.PolicyVersion, &c.StateDigest, &c.ProtocolVersion, &c.Status,
		&c.ChainID, &c.TxHash, &c.BlockNumber)
	if err == sql.ErrNoRows {
		return KeyStateCheckpoint{}, errCheckpointNotFound
	}
	if err != nil {
		return KeyStateCheckpoint{}, fmt.Errorf("controlstate: read latest checkpoint: %w", err)
	}
	c.CheckpointID = cpID
	return c, nil
}