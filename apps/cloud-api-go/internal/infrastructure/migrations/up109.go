package migrations

import (
	"database/sql"
	"fmt"
)

// up109 — BACKEND-BUGFIX-WAVE-A / A06 (GOV-AUTHZ-03): durable JWT revocation.
//
// OWNERSHIP: migration id 109 is owned by BACKEND-BUGFIX-WAVE-A / A06.
// Ids 103-108 are RESERVED for the external KERI workline (kb branches:
// control_state_provenance .. control_remediation_requirements) — they are
// NOT defined in this branch's code and must never be renumbered/forged here.
//
// Before this migration, JWT revocation lived only in an in-memory map
// (internal/http/middleware/token_revocation.go) and was lost on every
// process restart — a logged-out token remained valid after restart.
// revoked_tokens persists each revoked JWT jti with its natural expiry so the
// auth middleware can re-check revocations across restarts (durable DB), while
// expired rows stay queryable only until their expires_at passes.
func up109(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS revoked_tokens (
		jti        VARCHAR(128) NOT NULL PRIMARY KEY,
		expires_at DATETIME     NOT NULL,
		created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		KEY idx_rt_expires (expires_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up109: create revoked_tokens: %w", err)
	}
	return nil
}
