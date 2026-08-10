package migrations

import (
	"database/sql"
	"fmt"
)

// up89 — RM2-07D Pre-State + OTAPermit (RM2_07_OTA_GOVERNANCE_SPLIT.md 07D,
// RM2-D2 §52-54). Governance: numbering follows RM2_MIGRATION_LINE_DECISION
// reserved namespace 80..82 ∪ 84..89; assigned so far 80(RM2-02A) 81(RM2-02B)
// 82(RM2-03A) 83(RM2-04) 84(RM2-05A) 85(RM2-06) 86(RM2-07A) 87(RM2-07B)
// 88(RM2-07C), so 89 is the next free reserved number. This card claims 89
// (owner RM2-07D, purpose OTA Pre-State + OTAPermit). Reserved slots 80-88
// and up60-62 remain untouched.
//
// Boundaries: B2 (multi-ECU model) and B3 (KERI + KeyStateCheckpoint reuse)
// from RM2_07_OTA_GOVERNANCE_SPLIT.md. The OTAPermit is the CNfleet oracle for
// 07E/07F (Gateway Accept Recheck / First Irreversible Step Recheck): it BINDS
// every earlier gate output so a later recheck cannot be ambiguous about
// WHICH vehicle/ECU/release/supplier/OEM/approval/checkpoint/epoch a permit
// authorized. Two tables:
//
//	ota_pre_state_snapshots — the operator/vehicle-side Pre-State recorded
//	  before permit issuance (RM2-D2 §53). Carries capability_epoch,
//	  eligibility_version, kernel_state_digest, the KERI control_checkpoint_ref
//	  (key_state_checkpoints.checkpoint_id, RM2-02), authority_snapshot_digest
//	  and an explicit finite lifetime. UNIQUE(vehicle_id, gateway_id) keeps one
//	  live Pre-State per vehicle/gateway.
//
//	ota_permits — the issued OTAPermit (RM2-D2 §54). BINDS the full authority
//	  chain: target_ecu_id + release_id + release_approval_id + pre_state_id +
//	  supplier_id + oem_approver_id + control_state_digest + key_state_sequence
//	  + capability_epoch + eligibility_version + binding_versions[] +
//	  restrictions[] + issued_at/expires_at + policy_version, and carries the
//	  Cloud-authority low-S P-256 signature + permit_digest + authorized
//	  authorization_decision_id. UNIQUE(operation_id) is the DB-level
//	  idempotency/replay guard: one operation issues one permit.
//
// Fail-closed (RM2-06C DECISION 9): a permit is only lawful when every bound
// fact resolves to a CURRENT, ACTIVE, APPROVED or BOUND state at issuance. The
// table itself carries a status CHECK and stores the signed permit so 07E/07F
// can re-verify rather than trust a client-reported flag.
func up89(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS ota_pre_state_snapshots (
		pre_state_id            VARCHAR(128) NOT NULL PRIMARY KEY,
		operation_id            VARCHAR(64)  NOT NULL,
		vehicle_id              VARCHAR(128) NOT NULL,
		gateway_id              VARCHAR(128) NOT NULL,
		capability_epoch        BIGINT       NOT NULL,
		eligibility_version     VARCHAR(64)  NOT NULL DEFAULT '',
		kernel_state_digest     VARCHAR(66)  NOT NULL,
		control_checkpoint_ref  VARCHAR(66)  NOT NULL,
		authority_snapshot_digest VARCHAR(66) NOT NULL DEFAULT '',
		status                  VARCHAR(24)  NOT NULL DEFAULT 'RECORDED',
		created_at              DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		expires_at              DATETIME     NOT NULL,
		CONSTRAINT chk_ota_pre_state_status CHECK (
			status IN ('RECORDED','CONSUMED','EXPIRED','INVALIDATED')
		),
		UNIQUE KEY uq_ota_pre_state_vehicle (vehicle_id, gateway_id),
		UNIQUE KEY uq_ota_pre_state_operation (operation_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up89: create ota_pre_state_snapshots: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS ota_permits (
		permit_id                 VARCHAR(128) NOT NULL PRIMARY KEY,
		operation_id              VARCHAR(64)  NOT NULL,
		authorization_decision_id VARCHAR(128) NOT NULL,
		target_ecu_id             VARCHAR(128) NOT NULL,
		release_id                VARCHAR(128) NOT NULL,
		release_approval_id       VARCHAR(128) NOT NULL,
		pre_state_id              VARCHAR(128) NOT NULL,
		supplier_id               VARCHAR(128) NOT NULL,
		oem_approver_id           VARCHAR(128) NOT NULL,
		control_state_digest      VARCHAR(66)  NOT NULL,
		key_state_sequence        BIGINT       NOT NULL,
		capability_epoch          BIGINT       NOT NULL,
		eligibility_version       VARCHAR(64)  NOT NULL DEFAULT '',
		binding_versions          TEXT         NOT NULL,
		restrictions              TEXT         NOT NULL,
		issued_at                 DATETIME     NOT NULL,
		expires_at                DATETIME     NOT NULL,
		policy_version            VARCHAR(64)  NOT NULL,
		permit_digest             VARCHAR(66)  NOT NULL,
		signature                 VARCHAR(256) NOT NULL,
		status                    VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
		created_at                DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT chk_ota_permits_status CHECK (
			status IN ('ACTIVE','CONSUMED','EXPIRED','REVOKED')
		),
		UNIQUE KEY uq_ota_permits_operation (operation_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up89: create ota_permits: %w", err)
	}
	return nil
}
