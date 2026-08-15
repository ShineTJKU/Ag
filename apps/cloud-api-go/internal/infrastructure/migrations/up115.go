package migrations

import (
	"database/sql"
	"fmt"
)

// up115 — api_contract_acceptance_users_failed_login_count.
//
// OWNERSHIP: version 115 allocated by the central migration registry
// (docs/migration/MIGRATION_REGISTRY.json next_available_version=115).
// Owner = BACKEND / MIGRATION_GOVERNANCE.
//
// AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 finding F-001 (P1, 2026-08-16):
// POST /api/v1/auth/users (handlers.CreateUser, auth.go) INSERTs
// failed_login_count into users, but migration up1 creates users WITHOUT that
// column and no historical migration ever added it -> every user creation
// fails HTTP 500 INTERNAL_ERROR ("Unknown column 'failed_login_count'") on a
// Fresh DB. Forward-only reconciliation: add the column when missing
// (idempotent, information_schema guard).
func up115(db *sql.DB) error {
	var cnt int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'users' AND COLUMN_NAME = 'failed_login_count'
	`).Scan(&cnt)
	if err != nil {
		return fmt.Errorf("up115: inspect users.failed_login_count: %w", err)
	}
	if cnt == 0 {
		if _, err := db.Exec(`
			ALTER TABLE users
			ADD COLUMN failed_login_count INT NOT NULL DEFAULT 0
		`); err != nil {
			return fmt.Errorf("up115: add users.failed_login_count: %w", err)
		}
	}
	return nil
}
