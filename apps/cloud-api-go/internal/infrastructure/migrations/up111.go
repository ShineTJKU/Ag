package migrations

import (
	"database/sql"
	"fmt"
)

// up111 — backend_runtime_convergence_vehicles_status_no_success_default.
//
// OWNERSHIP: version 111 allocated by the central migration registry
// (docs/migration/MIGRATION_REGISTRY.md). Owner = BACKEND / MIGRATION_GOVERNANCE.
//
// BINDING CARD-03 (owner adjudication 2026-08-15): vehicles.status is the
// VehicleRegistrationState dimension (REGISTERED / SUSPENDED / DECOMMISSIONED)
// and must NEVER carry a success default. The up6 DDL default 'ACTIVE' is
// dropped so every row's initial state is written EXPLICITLY by the canonical
// lifecycle service (fail-closed: an INSERT that omits status now errors
// instead of silently creating an ACTIVE vehicle). Existing rows are not
// rewritten (iron rule #12); binding/availability semantics never read
// vehicles.status (fleet derives availability from vehicle_gateway_bindings).
func up111(db *sql.DB) error {
	// Idempotent: only act when the column still carries the 'ACTIVE' default.
	var defaultVal sql.NullString
	err := db.QueryRow(`
		SELECT COLUMN_DEFAULT
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'vehicles' AND COLUMN_NAME = 'status'
	`).Scan(&defaultVal)
	if err != nil {
		return fmt.Errorf("up111: inspect vehicles.status default: %w", err)
	}
	if defaultVal.Valid && defaultVal.String == "ACTIVE" {
		if _, err := db.Exec(`ALTER TABLE vehicles ALTER COLUMN status DROP DEFAULT`); err != nil {
			return fmt.Errorf("up111: drop vehicles.status default 'ACTIVE': %w", err)
		}
	}
	return nil
}
