package migrations

import (
	"database/sql"
	"fmt"
)

// up102 — PRE-CPDL-GOVAUTH-09 (TASK-09): persist Publisher / Vehicle
// Governance Authorization grants.
//
// Before up102, AuthorizePublisher / AuthorizeVehicle returned a fabricated
// GRANT-PUB-/GRANT-VEH- id with status PENDING_CHAIN and wrote NOTHING to
// the DB (Phase-1 finding 2.6). This table is the single authority for
// governance authorization grants: state is promoted to ACTIVE ONLY by a
// real anchored chain receipt (outbox SubjectAuthorization writeback); a
// revert / RPC-down keeps it PENDING_CHAIN / FAILED - never ACTIVE.
func up102(db *sql.DB) error {
	const ddl = "CREATE TABLE IF NOT EXISTS governance_authorization_grants (" +
		"grant_id VARCHAR(66) NOT NULL PRIMARY KEY, " +
		"subject_type VARCHAR(24) NOT NULL, " +
		"subject_id VARCHAR(128) NOT NULL, " +
		"domain VARCHAR(64) NOT NULL, " +
		"state VARCHAR(32) NOT NULL DEFAULT 'PENDING_CHAIN', " +
		"chain_status VARCHAR(32) NOT NULL DEFAULT 'PENDING', " +
		"chain_tx_hash VARCHAR(66) NULL, " +
		"chain_block_number BIGINT NULL, " +
		"granted_by VARCHAR(128) NULL, " +
		"granted_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, " +
		"expires_at DATETIME NULL, " +
		"operation_id VARCHAR(66) NULL, " +
		"revoked_at DATETIME NULL, " +
		"revoked_by VARCHAR(128) NULL, " +
		"revoked_reason VARCHAR(256) NULL, " +
		"created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, " +
		"updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP, " +
		"INDEX idx_gag_subject (subject_id), " +
		"INDEX idx_gag_state (state), " +
		"INDEX idx_gag_operation (operation_id)" +
		") ENGINE=InnoDB DEFAULT CHARSET=utf8mb4"
	_, err := db.Exec(ddl)
	if err != nil {
		return fmt.Errorf("up102: create governance_authorization_grants: %w", err)
	}
	return nil
}
