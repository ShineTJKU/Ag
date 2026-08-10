package migrations

import (
	"database/sql"
	"fmt"
)

// up88 — RM2-07C Multi-ECU Target Binding (RM2_07_OTA_GOVERNANCE_SPLIT.md 07C,
// Boundary B2). Governance: numbering follows RM2_MIGRATION_LINE_DECISION
// reserved namespace 80..82 ∪ 84..89; assigned so far 83(RM2-04) 85(RM2-06)
// 86(RM2-07A) 87(RM2-07B), so 88 is the next free reserved number. This card
// claims 88 (owner RM2-07C, purpose OTA multi-ECU target binding). Reserved
// slots and up60-62 remain untouched.
//
// B2: the OTA upgrade governance object is a REAL multi-ECU model
// (vehicle -> gateway -> ecu-adas/body/ivi), and a Release is bound to
// explicit target ECUs carrying target_vehicle / target_ecu / hardware_profile
// / from_version / to_version. Two tables:
//
//	ota_vehicle_ecus       — the vehicle's on-field ECU inventory under a
//	                         gateway (vehicle_id + gateway_id + ecu_id +
//	                         ecu_role + hardware_profile_sha256 +
//	                         current_version). UNIQUE(vehicle_id, ecu_id)
//	                         guarantees each ECU id occurs once per vehicle.
//
//	ota_target_ecus        — the Release->TargetECU binding. BINDS
//	                         release_digest + target_vehicle + target_ecu +
//	                         hardware_profile_sha256 + from_version + to_version
//	                         into a compatibility_digest. UNIQUE(release_digest,
//	                         target_vehicle, target_ecu) is the DB-level
//	                         binding/replay guard: the same release cannot be
//	                         re-bound to the same ECU twice (replay DENY).
//
// Fail-closed discipline (B2 / RM2-06C DECISION 9): a binding is only lawful
// when the target ECU exists in the vehicle's inventory, the hardware profile
// matches, and from_version equals the ECU's installed current_version. The
// compatibility_digest is recomputed by the gate and persisted; the field is
// NOT trusted from the client. Execution of the OTA install is deferred to the
// SIMULATED_ECU_PROVIDER (07D+); this migration only freezes the binding model.
func up88(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS ota_vehicle_ecus (
		vehicle_id             VARCHAR(128) NOT NULL,
		gateway_id             VARCHAR(128) NOT NULL,
		ecu_id                 VARCHAR(128) NOT NULL,
		ecu_role               VARCHAR(24)  NOT NULL,
		hardware_profile_sha256 VARCHAR(66) NOT NULL,
		current_version        VARCHAR(64)  NOT NULL,
		status                 VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
		created_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (vehicle_id, ecu_id),
		KEY idx_ove_gateway (gateway_id),
		KEY idx_ove_ecu_role (ecu_role),
		CONSTRAINT chk_ota_vehicle_ecus_role CHECK (
			ecu_role IN ('ecu-adas','ecu-body','ecu-ivi')
		),
		CONSTRAINT chk_ota_vehicle_ecus_status CHECK (
			status IN ('ACTIVE','SUSPENDED','REVOKED','EXPIRED')
		)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up88: create ota_vehicle_ecus: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS ota_target_ecus (
		target_id              VARCHAR(128) NOT NULL PRIMARY KEY,
		release_id             VARCHAR(128) NOT NULL,
		release_digest         VARCHAR(66)  NOT NULL,
		supplier_id            VARCHAR(128) NOT NULL,
		target_vehicle         VARCHAR(128) NOT NULL,
		target_ecu             VARCHAR(128) NOT NULL,
		hardware_profile_sha256 VARCHAR(66) NOT NULL,
		from_version           VARCHAR(64)  NOT NULL,
		to_version             VARCHAR(64)  NOT NULL,
		compatibility_digest   VARCHAR(66)  NOT NULL,
		status                 VARCHAR(24)  NOT NULL DEFAULT 'BOUND',
		created_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT chk_ota_target_ecus_status CHECK (
			status IN ('BOUND','UNBOUND','EXECUTED')
		),
		UNIQUE KEY uq_ota_target_ecus_binding (release_digest, target_vehicle, target_ecu)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up88: create ota_target_ecus: %w", err)
	}
	return nil
}
