package migrations

import (
	"database/sql"
	"fmt"
)

// up112 — backend_runtime_convergence_ota_campaign_status.
//
// OWNERSHIP: version 112 allocated by the central migration registry.
// Owner = BACKEND / MIGRATION_GOVERNANCE.
//
// BINDING CARD-04 (owner adjudication 2026-08-15): ota_campaigns.status is the
// canonical OtaCampaignState (DRAFT/READY/RUNNING/PAUSED/COMPLETED/FAILED/
// CANCELLED). There is NO canonical STARTED. Historical values are migrated
// CONTEXT-BASED (per old value — never a blind batch replace):
//
//	CREATED            → DRAFT        (creation state)
//	STARTED            → READY        (authorization-prep / ready-to-run)
//	STARTED_WITH_ERRORS→ FAILED       (error terminal)
//	RUNNING            → RUNNING      (unchanged)
//	PAUSED             → PAUSED       (unchanged)
//	REVOKED            → CANCELLED    (revocation = cancellation)
//	CLOSED             → COMPLETED    (closure = completion)
//
// After migration the frozen enum is enforced by chk_ota_campaigns_status.
// Idempotent: no-op when the CHECK already exists; only unknown/legacy values
// are remapped (values already in the canonical enum are left untouched).
func up112(db *sql.DB) error {
	if _, err := db.Exec(`
		UPDATE ota_campaigns
		SET status = CASE status
			WHEN 'CREATED'              THEN 'DRAFT'
			WHEN 'STARTED'              THEN 'READY'
			WHEN 'STARTED_WITH_ERRORS'  THEN 'FAILED'
			WHEN 'REVOKED'              THEN 'CANCELLED'
			WHEN 'CLOSED'               THEN 'COMPLETED'
			ELSE status
		END
		WHERE status IN ('CREATED','STARTED','STARTED_WITH_ERRORS','REVOKED','CLOSED')
	`); err != nil {
		return fmt.Errorf("up112: migrate campaign status values: %w", err)
	}

	// Add the frozen-enum CHECK (idempotent; guarded via information_schema).
	var exists int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.check_constraints
		WHERE constraint_schema = DATABASE() AND constraint_name = 'chk_ota_campaigns_status'
	`).Scan(&exists); err != nil {
		return fmt.Errorf("up112: inspect campaign status CHECK: %w", err)
	}
	if exists == 0 {
		if _, err := db.Exec(`
			ALTER TABLE ota_campaigns
			ADD CONSTRAINT chk_ota_campaigns_status CHECK (
				status IN ('DRAFT','READY','RUNNING','PAUSED','COMPLETED','FAILED','CANCELLED')
			)
		`); err != nil {
			return fmt.Errorf("up112: add campaign status CHECK: %w", err)
		}
	}
	return nil
}
