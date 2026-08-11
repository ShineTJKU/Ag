package migrations

import (
	"database/sql"
	"fmt"
)

// up95 — RM2-12B V2X Physical Observation Root model (ADR-010 v0.3 RATIFIED;
// design docs/project-history/design/2026-08-12_V2X-AUTHENTICITY-CHAIN_design.md
// §3.1; task tasks/active/RM2-12B-V2X-PHYSICAL-ROOT.md; 开发授权=YES).
//
// The physical observation root is the authority-resolved object that lets
// multiple credentials / gateways / pseudonyms of ONE physical vehicle collapse
// to a single event-confirmation weight (V2X-INV-01). root_id is derived by the
// AUTHORITY from the vehicle registration anchor — the client can never
// self-declare a root (D1 Authority-bound; a client-supplied root is always
// overwritten / rejected).
//
//   - v2x_physical_roots: one row per physical root. vehicle_anchor_ref is the
//     authority-side vehicle identity anchor (NOT surfaced on the message
//     plane — INV-8: root identity is never derivable from messages).
//   - v2x_root_bindings: epoch-scoped gateway → root membership. binding_evidence_type
//     reserves the hardware-attestation enhancement profile (R-Q1 frozen:
//     ENROLLMENT now, HARDWARE_ATTESTATION later); the binding-proof-chain logic
//     itself is NOT implemented in this task (interface reserved only).
//
// Governance: migration 95 claimed within the RM2 reserved namespace 90..99
// (90=08A, 91=08H, 92=09, 93=10, 94=11). Verified unclaimed on a CLEAN tree at
// BASE_COMMIT 31cbb37 (2026-08-12: no up95/up96/up97 files, zero refs in
// migrations.go) before writing this file.
func up95(db *sql.DB) error {
	ddl := []string{
		`CREATE TABLE IF NOT EXISTS v2x_physical_roots (
			root_id            VARCHAR(64)  NOT NULL PRIMARY KEY,
			vehicle_anchor_ref VARCHAR(128) NOT NULL,
			root_status        VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
			binding_version    BIGINT       NOT NULL DEFAULT 1,
			created_at         DATETIME     NOT NULL DEFAULT NOW(),
			UNIQUE KEY uq_physical_root_anchor (vehicle_anchor_ref),
			INDEX idx_root_status (root_status),
			CONSTRAINT chk_root_status CHECK (root_status IN ('ACTIVE','MONITORED','SUSPENDED'))
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
		`CREATE TABLE IF NOT EXISTS v2x_root_bindings (
			binding_id           VARCHAR(64)  NOT NULL PRIMARY KEY,
			root_id              VARCHAR(64)  NOT NULL,
			gateway_id           VARCHAR(128) NOT NULL,
			binding_epoch        BIGINT       NOT NULL,
			binding_evidence_type VARCHAR(24) NOT NULL DEFAULT 'ENROLLMENT',
			bound_at             DATETIME     NOT NULL DEFAULT NOW(),
			UNIQUE KEY uq_root_binding (root_id, gateway_id, binding_epoch),
			INDEX idx_root_binding_root (root_id),
			CONSTRAINT chk_root_binding_evtype CHECK (binding_evidence_type IN ('ENROLLMENT','HARDWARE_ATTESTATION'))
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}
	for _, stmt := range ddl {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("up95: %w", err)
		}
	}
	return nil
}
