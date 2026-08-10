package migrations

import (
	"database/sql"
	"fmt"
)

// up90 — RM2-08A Offline DK data model (RM2_P2_SEQUENCING_FULL_CLOSURE §3,
// RM2-D2 §60-63). Migration governance: RM2_MIGRATION_LINE_DECISION.md
// extended reserved namespace 80..99 on 2026-08-10 and CLAIMED 90 for RM2-08A
// (offline_dk_leases / offline_dk_use_slots). This card owns slot 90 and
// creates exactly the two offline data-model tables — the offline verification
// / receipt / reconciliation logic ships in 08B..08H.
//
// Decision I (final verifier is Gateway/C++-side): the field set below is the
// MINIMUM the Cloud must be able to issue and a Gateway must be able to
// offline-verify WITHOUT any Cloud dependency — device/vehicle/gateway binding
// digest, the authority checkpoint ref (KERI KeyStateCheckpoint, RM2-02 §11,
// so an offline Gateway can re-verify the checkpoint digest locally), the
// bounded action scope, the time validity window, and the use budget with a
// monotonic slot counter.
//
// offline_dk_leases — a single bounded, offline-capable authorization for a
// device on a given vehicle via a given gateway. status: ACTIVE / CONSUMED /
// EXPIRED / REVOKED / EXHAUSTED.
//
//	authority_checkpoint_id  BINARY(32)  references key_state_checkpoints.checkpoint_id (RM2-02).
//	use_slot_counter         the highest slot handed out; monotonic, starts at 0.
//	remaining_use_count / max_use_count  the bounded offline use budget.
//
// offline_dk_use_slots — the fine-grained offline consumption ledger. Each
// offline action consumes one slot. status per RM2-D2 §61: UNUSED / CONSUMED /
// RECONCILED / INVALID.
//
//	UNIQUE(lease_id, sequence_no)   sequence_no unique within a lease -> a slot can
//	                                only ever be consumed once (double-consume denied).
//	UNIQUE(lease_id, counter_value) counter_value unique within a lease -> a lower
//	                                counter can never be replayed after a higher one
//	                                (rollback denied).
//	CHECK counter_value > 0         rollback guard: never carry counter 0.
func up90(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS offline_dk_leases (
		lease_id                VARCHAR(128) NOT NULL PRIMARY KEY,
		device_id               VARCHAR(128) NOT NULL,
		vehicle_id              VARCHAR(128) NOT NULL,
		gateway_id              VARCHAR(128) NOT NULL,
		binding_digest          VARCHAR(66)  NOT NULL,
		authority_checkpoint_id BINARY(32)   NOT NULL,
		allowed_actions         TEXT         NOT NULL,
		validity_start          DATETIME     NOT NULL,
		validity_end            DATETIME     NOT NULL,
		remaining_use_count     INT UNSIGNED NOT NULL,
		max_use_count           INT UNSIGNED NOT NULL,
		use_slot_counter        INT UNSIGNED NOT NULL DEFAULT 0,
		capability_epoch_at_issue BIGINT      NOT NULL,
		trust_epoch_at_issue    BIGINT       NOT NULL,
		status                  VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
		created_at              DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at              DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		KEY idx_odkl_device (device_id),
		KEY idx_odkl_vehicle (vehicle_id),
		KEY idx_odkl_gateway (gateway_id),
		KEY idx_odkl_checkpoint (authority_checkpoint_id),
		KEY idx_odkl_status (status),
		CONSTRAINT chk_odkl_status CHECK (
			status IN ('ACTIVE','CONSUMED','EXPIRED','REVOKED','EXHAUSTED')
		),
		CONSTRAINT chk_odkl_validity CHECK (validity_end > validity_start),
		CONSTRAINT chk_odkl_max_uses CHECK (max_use_count > 0),
		CONSTRAINT chk_odkl_remaining CHECK (remaining_use_count <= max_use_count)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up90: create offline_dk_leases: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS offline_dk_use_slots (
		slot_id          VARCHAR(128) NOT NULL PRIMARY KEY,
		lease_id         VARCHAR(128) NOT NULL,
		sequence_no      INT UNSIGNED NOT NULL,
		counter_value    BIGINT       NOT NULL,
		device_nonce     VARCHAR(128) NOT NULL DEFAULT '',
		requested_action VARCHAR(24)  NOT NULL,
		payload_digest   VARCHAR(66)  NOT NULL DEFAULT '',
		used_at          DATETIME     NULL,
		device_receipt   VARCHAR(128) NOT NULL DEFAULT '',
		gateway_receipt  VARCHAR(128) NOT NULL DEFAULT '',
		status           VARCHAR(24)  NOT NULL DEFAULT 'CONSUMED',
		KEY idx_odkus_lease (lease_id),
		KEY idx_odkus_status (status),
		UNIQUE KEY uq_odkus_lease_sequence (lease_id, sequence_no),
		UNIQUE KEY uq_odkus_lease_counter (lease_id, counter_value),
		CONSTRAINT chk_odkus_counter CHECK (counter_value > 0),
		CONSTRAINT chk_odkus_status CHECK (
			status IN ('UNUSED','CONSUMED','RECONCILED','INVALID')
		)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up90: create offline_dk_use_slots: %w", err)
	}
	return nil
}
