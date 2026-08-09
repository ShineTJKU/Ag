package migrations

import (
	"database/sql"
	"fmt"
)

// up81 — RM2-02 KeyStateCheckpoint persistence (RM2-D2 §11-§12 + RM2_P2_SCOPE_DECISIONS
// D/E + RM2-00B AUTHORITY_MODEL §1). Migration plan RM2-00B MIG v1: "M2=81 |
// KeyState Checkpoint | key_state_checkpoints (+ KeyStateCheckpointRegistry.sol
// 合约侧单独部署) | RM2-02B/02C | G1".
//
// key_state_checkpoints is the DB-side projection of a KeyStateCheckpoint
// (RM2-D2 §11): a VERIFIED KERI continuous-control event checkpointed for
// business authorization, whose state_digest is independently recomputed
// (canonical SHA256, RM2-D2 §12) and anchored on chain by
// KeyStateCheckpointRegistry. The full KEL is NEVER persisted here (RM2-D2 §13)
// — only the checkpoint summary fact + the on-chain anchor (chain_id/tx_hash/
// block_number/status).
//
// Status machine (RM2-D2 §11): PROPOSED -> VERIFIED -> FINALIZED; DISPUTED and
// SUPERSEDED are terminal conflict/supersede states. The FINALIZED state is
// reached only after the on-chain CheckpointFinalized event is observed on a
// QBFT-finalized block (verified_at/finalized_at recorded). An un-anchored row
// stays PROPOSED/VERIFIED — the DB is never a fabricated FINALIZED without an
// on-chain anchor.
func up81(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS key_state_checkpoints (
		checkpoint_id            BINARY(32)       NOT NULL,           -- BINARY(32) checkpoint 标识哈希
		subject_id               VARCHAR(128) NOT NULL,
		aid                      VARCHAR(64)  NOT NULL,
		sequence_number          BIGINT       NOT NULL,
		event_digest             VARCHAR(64)  NOT NULL,
		previous_event_digest    VARCHAR(64)  NOT NULL DEFAULT '',
		current_control_key_hash VARCHAR(64)  NOT NULL,
		next_control_key_commitment VARCHAR(255) NOT NULL DEFAULT '',
		identity_epoch           BIGINT       NOT NULL DEFAULT 0,
		approval_evidence_root   VARCHAR(64)  NOT NULL DEFAULT '',
		policy_version           VARCHAR(64)  NOT NULL DEFAULT '',
		state_digest             VARCHAR(64)  NOT NULL,          -- canonical SHA256 + protocol_version 域拼接
		protocol_version         VARCHAR(16)  NOT NULL DEFAULT 'RM2-CKPT-V1',
		status                   VARCHAR(16)  NOT NULL,          -- PROPOSED/VERIFIED/FINALIZED/DISPUTED/SUPERSEDED
		chain_id                 BIGINT       NOT NULL DEFAULT 0,
		tx_hash                  VARCHAR(66)  NOT NULL DEFAULT '',
		block_number             BIGINT       NOT NULL DEFAULT 0,
		created_at               DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		verified_at              DATETIME     NULL,
		finalized_at             DATETIME     NULL,
		UNIQUE KEY uq_key_state_checkpoints_id (checkpoint_id),
		KEY idx_ksc_subject (subject_id, sequence_number),
		KEY idx_ksc_status (status),
		CONSTRAINT chk_key_state_checkpoints_status CHECK (
			status IN ('PROPOSED','VERIFIED','FINALIZED','DISPUTED','SUPERSEDED')
		)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up81: create key_state_checkpoints: %w", err)
	}
	return nil
}
