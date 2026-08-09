package migrations

import (
	"database/sql"
	"fmt"
)

// up83 — RM2-04 TypedAuthorization core (RM2-D2 §31/§36/§40/§41 + RM2-00B
// AUTHORITY_MODEL §5 Auth domain). Governance: numbering follows RM2-00B
// migration plan "M4 domain", number 83 (current max = 79, next free per
// RM2-D2 §95; 80-82/84-89 reserved for M1-M3/M5-M10; reserved slots 60-62
// remain untouched).
//
// Adds:
//   - authority_snapshots: the frozen effective-authority snapshot taken for
//     one authorization decision (RM2-D2 §36). Every digest is a canonical
//     SHA-256 so an auditor can rebuild the authorization fact from the refs
//     alone. snapshot_digest is the root over the component digests.
//   - authorization_decisions: the persisted TypedAuthorizationDecision
//     (§31/§40). decision_id is the idempotency key (UNIQUE per operation +
//     action). reason_codes/restrictions are JSON arrays.
//   - operations extension columns (§40): domain/action_type/actor_id/
//     resource_id/authorization_decision_id/authority_snapshot_id/
//     execution_result_ref/evidence_root/anchor_tx_hash/settlement_id/
//     transition_id so the operation ledger threads the full responsibility
//     chain. Existing business_type/subject_id are retained (backward compat).
//   - operations status CHECK upgraded from the V2.9.2 P0-1 9-state machine to
//     the RM2-D2 §41 16-state machine (adds AUTHORIZING/DENIED/ANCHOR_PENDING/
//     SETTLEMENT_PENDING/BLOCKED/FAILED) so illegal jumps are rejected at the
//     storage layer (RM2-00B §3.6).
func up83(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS authority_snapshots (
		snapshot_id        VARCHAR(66)  NOT NULL PRIMARY KEY,
		operation_id       VARCHAR(66)  NOT NULL,
		control_digest     VARCHAR(66)  NULL,
		identity_digest    VARCHAR(66)  NULL,
		binding_root       VARCHAR(66)  NULL,
		eligibility_digest VARCHAR(66)  NULL,
		capability_digest  VARCHAR(66)  NULL,
		trust_digest       VARCHAR(66)  NULL,
		risk_digest        VARCHAR(66)  NULL,
		policy_version     VARCHAR(32)  NOT NULL DEFAULT 'v1',
		decision           VARCHAR(24)  NOT NULL,
		reason_root        VARCHAR(66)  NULL,
		snapshot_digest    VARCHAR(66)  NOT NULL,
		created_at         DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		INDEX idx_auth_snap_operation (operation_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up83: create authority_snapshots: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS authorization_decisions (
		decision_id               VARCHAR(66)  NOT NULL PRIMARY KEY,
		operation_id              VARCHAR(66)  NOT NULL,
		action_type               VARCHAR(48)  NOT NULL,
		decision                  VARCHAR(24)  NOT NULL,
		reason_codes_json         JSON         NULL,
		restrictions_json         JSON         NULL,
		refs_json                 JSON         NULL,
		authority_snapshot_digest VARCHAR(66)  NULL,
		policy_version            VARCHAR(32)  NOT NULL DEFAULT 'v1',
		created_at                DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE KEY uq_decisions_operation_action (operation_id, action_type),
		INDEX idx_decisions_snapshot (authority_snapshot_digest)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up83: create authorization_decisions: %w", err)
	}

	// operations extension columns per RM2-D2 §40.
	cols := []struct {
		col string
		def string
	}{
		{"domain", "VARCHAR(24) DEFAULT NULL"},
		{"action_type", "VARCHAR(48) DEFAULT NULL"},
		{"actor_id", "VARCHAR(128) DEFAULT NULL"},
		{"resource_id", "VARCHAR(128) DEFAULT NULL"},
		{"authorization_decision_id", "VARCHAR(66) DEFAULT NULL"},
		{"authority_snapshot_id", "VARCHAR(66) DEFAULT NULL"},
		{"execution_result_ref", "VARCHAR(66) DEFAULT NULL"},
		{"evidence_root", "VARCHAR(66) DEFAULT NULL"},
		{"anchor_tx_hash", "VARCHAR(66) DEFAULT NULL"},
		{"settlement_id", "VARCHAR(66) DEFAULT NULL"},
		{"transition_id", "VARCHAR(66) DEFAULT NULL"},
	}
	for _, c := range cols {
		if err := addColumnIfMissing(db, "operations", c.col, c.def); err != nil {
			return fmt.Errorf("up83: thread %s into operations: %w", c.col, err)
		}
	}

	// Upgrade the status CHECK from the P0-1 9-state machine to RM2-D2 §41
	// 16-state machine. Idempotent: if the new constraint already exists skip.
	var n int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM information_schema.check_constraints
		 WHERE constraint_schema = DATABASE() AND constraint_name = 'chk_operations_status_16'`,
	).Scan(&n); err != nil {
		return fmt.Errorf("up83: inspect new operations CHECK: %w", err)
	}
	if n == 0 {
		// Drop the legacy 9-state CHECK if present (idempotent; MySQL errors if
		// it does not exist, so only drop when information_schema shows it).
		var legacy int
		if err := db.QueryRow(
			`SELECT COUNT(*) FROM information_schema.check_constraints
			 WHERE constraint_schema = DATABASE() AND constraint_name = 'chk_operations_status'`,
		).Scan(&legacy); err != nil {
			return fmt.Errorf("up83: inspect legacy operations CHECK: %w", err)
		}
		if legacy > 0 {
			if _, err := db.Exec(`ALTER TABLE operations DROP CHECK chk_operations_status`); err != nil {
				return fmt.Errorf("up83: drop legacy operations CHECK: %w", err)
			}
		}
		if _, err := db.Exec(`ALTER TABLE operations
			ADD CONSTRAINT chk_operations_status_16 CHECK (
				status IN ('RECEIVED','AUTHORIZING','AUTHORIZED','DENIED','EXECUTING','EXECUTED',
				           'EVIDENCED','ANCHOR_PENDING','ANCHORED','SETTLEMENT_PENDING','SETTLED',
				           'TRANSITION_PENDING','TRANSITIONED','COMPLETED','BLOCKED','FAILED')
			)`); err != nil {
			return fmt.Errorf("up83: add RM2 operations status CHECK: %w", err)
		}
	}
	return nil
}
