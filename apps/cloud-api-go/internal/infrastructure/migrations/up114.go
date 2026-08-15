package migrations

import (
	"database/sql"
	"fmt"
)

// up114 — backend_runtime_convergence_ota_campaigns_updated_at.
//
// OWNERSHIP: version 114 allocated by the central migration registry
// (docs/migration/MIGRATION_REGISTRY.json next_available_version=114).
// Owner = BACKEND / MIGRATION_GOVERNANCE.
//
// P4 REAL acceptance gate fix (2026-08-15): the historical up27 created
// ota_campaigns WITHOUT updated_at (immutable, iron rule #1 — not rewritten),
// but the CARD-04 transition service (otacampaignsvc, P3-03) writes
// updated_at = NOW() on every state transition. On a Fresh DB the transition
// UPDATE fails with "Unknown column 'updated_at'" (CAMPAIGN_STATE 409).
// Forward-only reconciliation: add the column when missing (idempotent).
func up114(db *sql.DB) error {
	var cnt int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'ota_campaigns' AND COLUMN_NAME = 'updated_at'
	`).Scan(&cnt)
	if err != nil {
		return fmt.Errorf("up114: inspect ota_campaigns.updated_at: %w", err)
	}
	if cnt == 0 {
		if _, err := db.Exec(`
			ALTER TABLE ota_campaigns
			ADD COLUMN updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		`); err != nil {
			return fmt.Errorf("up114: add ota_campaigns.updated_at: %w", err)
		}
	}
	return nil
}
