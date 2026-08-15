package migrations

import (
	"database/sql"
	"fmt"
)

// up113 — backend_runtime_convergence_gateway_binding_state.
//
// OWNERSHIP: version 113 allocated by the central migration registry.
// Owner = BACKEND / MIGRATION_GOVERNANCE.
//
// OWNER DECISION DEC-07 (ratified 2026-08-15): GatewayBindingState adopts
// BOUND; the binding namespace retires ACTIVE. This migration is scoped to the
// GatewayBindingState namespace ONLY (vehicle_gateway_bindings.status) —
// never a global ACTIVE→BOUND (e.g. gateways.status.ACTIVE,
// gateway_identities.key_status/status/trust_status/chain_registration_status
// remain legal ACTIVE states).
//
// Context-based mapping (per old value, never a blind batch replace):
//
//	WAITING_GATEWAY     → UNBOUND
//	PENDING_CHAIN       → PENDING
//	PENDING_RECEIPT     → PENDING
//	ACTIVE              → BOUND
//	FAILED              → FAILED
//	REVOKED             → REVOKED
//	SUSPENDED/CHAIN_UNAVAILABLE/PROFILE_STALE/CLOUD_PROFILE_UNAVAILABLE → UNKNOWN
//
// Then the frozen enum is enforced by chk_gateway_binding_status.
// Idempotent: no-op when the CHECK already exists; only legacy values remapped.
func up113(db *sql.DB) error {
	if _, err := db.Exec(`
		UPDATE vehicle_gateway_bindings
		SET status = CASE status
			WHEN 'WAITING_GATEWAY' THEN 'UNBOUND'
			WHEN 'PENDING_CHAIN'   THEN 'PENDING'
			WHEN 'PENDING_RECEIPT' THEN 'PENDING'
			WHEN 'ACTIVE'          THEN 'BOUND'
			WHEN 'SUSPENDED'       THEN 'UNKNOWN'
			WHEN 'CHAIN_UNAVAILABLE' THEN 'UNKNOWN'
			WHEN 'PROFILE_STALE'   THEN 'UNKNOWN'
			WHEN 'CLOUD_PROFILE_UNAVAILABLE' THEN 'UNKNOWN'
			ELSE status
		END
		WHERE status IN ('WAITING_GATEWAY','PENDING_CHAIN','PENDING_RECEIPT','ACTIVE',
		                 'SUSPENDED','CHAIN_UNAVAILABLE','PROFILE_STALE','CLOUD_PROFILE_UNAVAILABLE')
	`); err != nil {
		return fmt.Errorf("up113: migrate gateway binding status: %w", err)
	}

	var exists int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.check_constraints
		WHERE constraint_schema = DATABASE() AND constraint_name = 'chk_gateway_binding_status'
	`).Scan(&exists); err != nil {
		return fmt.Errorf("up113: inspect binding status CHECK: %w", err)
	}
	if exists == 0 {
		if _, err := db.Exec(`
			ALTER TABLE vehicle_gateway_bindings
			ADD CONSTRAINT chk_gateway_binding_status CHECK (
				status IN ('UNBOUND','PENDING','BOUND','FAILED','REVOKED','UNKNOWN')
			)
		`); err != nil {
			return fmt.Errorf("up113: add binding status CHECK: %w", err)
		}
	}
	return nil
}
