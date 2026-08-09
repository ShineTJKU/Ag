package migrations

import (
	"database/sql"
	"fmt"
)

// up85 — RM2-06 CapabilityEpoch productionization (RM2-D2 §19/§20 + RM2-ADR-001
// DECISION-01 frozen model). Governance: RM2_MIGRATION_LINE_DECISION A+ ratifies
// migration 85 = RM2-06 (canonical registry 1..59 merge 64..79 merge 83, RM2
// namespace 80..82 merge 84..89; 85 unused at execution start).
//
// Implements the ADR-001 twin-table model so a CapabilityEpoch is versioned,
// append-only and Settlement-driven:
//   - capability_epoch_records: every epoch one row, UNIQUE on
//     (subject_id, domain, capability_type, epoch) so history is never overwritten;
//     plus the immutable consume-once guard
//     UNIQUE(source_settlement_id, subject_id, domain, capability_type) so a single
//     Settlement can only produce one transition for a given capability
//     (duplicate consumption => ALREADY_APPLIED, never epoch 18 -> 19).
//   - capability_heads: one row per subject/domain/capability type pointing at the
//     current epoch (UNIQUE(subject_id, domain, capability_type)).
//   - transition_requirements: the RM2 TransitionRequirement table with the sect48
//     Transition idempotency guard UNIQUE(settlement_id, target_domain, transition_type).
//   - Alignment/backfill: existing domain_capability_epochs rows (legacy V2.9.2
//     up74 single-table projection) are copied into capability_epoch_records +
//     capability_heads idempotently; legacy rows are RETAINED (no destructive
//     rewrite, per ADR-001 "historical rows kept").
func up85(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS capability_epoch_records (
		record_id            VARCHAR(66)  NOT NULL,
		subject_id           VARCHAR(128) NOT NULL,
		domain               VARCHAR(32)  NOT NULL,
		capability_type      VARCHAR(64)  NOT NULL,
		epoch                BIGINT       NOT NULL,
		status               VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
		scope_json           JSON         NULL,
		valid_from           BIGINT       NOT NULL DEFAULT 0,
		valid_until          BIGINT       NOT NULL DEFAULT 0,
		source_settlement_id VARCHAR(66)  NULL,
		policy_version       BIGINT       NOT NULL DEFAULT 1,
		created_at           DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at           DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (record_id),
		UNIQUE KEY uq_cap_epoch_hist (subject_id, domain, capability_type, epoch),
		UNIQUE KEY uq_cap_epoch_consume_once (source_settlement_id, subject_id, domain, capability_type),
		KEY idx_cap_record_settlement (source_settlement_id),
		KEY idx_cap_record_domain (domain, capability_type)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up85: create capability_epoch_records: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS capability_heads (
		subject_id        VARCHAR(128) NOT NULL,
		domain            VARCHAR(32)  NOT NULL,
		capability_type   VARCHAR(64)  NOT NULL,
		current_epoch     BIGINT       NOT NULL,
		current_status    VARCHAR(24)  NOT NULL,
		current_record_id VARCHAR(66)  NOT NULL,
		updated_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (subject_id, domain, capability_type),
		UNIQUE KEY uq_cap_head (subject_id, domain, capability_type),
		KEY idx_cap_head_domain (domain, capability_type)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up85: create capability_heads: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS transition_requirements (
		requirement_id         VARCHAR(66)  NOT NULL,
		settlement_id          VARCHAR(66)  NOT NULL,
		target_subject         VARCHAR(128) NOT NULL,
		target_domain          VARCHAR(32)  NOT NULL,
		transition_type        VARCHAR(48)  NOT NULL,
		expected_previous_epoch BIGINT      NOT NULL DEFAULT 0,
		payload_json           JSON         NULL,
		status                 VARCHAR(24)  NOT NULL DEFAULT 'PROPOSED',
		created_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (requirement_id),
		UNIQUE KEY uq_transition_requirement_idem (settlement_id, target_domain, transition_type),
		KEY idx_transition_req_settlement (settlement_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up85: create transition_requirements: %w", err)
	}

	// Alignment/backfill (idempotent INSERT IGNORE; legacy rows retained).
	if _, err := db.Exec(`INSERT IGNORE INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status,
		 scope_json, valid_from, valid_until, source_settlement_id, policy_version, created_at, updated_at)
	SELECT
		CONCAT('0x', SUBSTRING(SHA2(CONCAT('AEGIS:CAPEPOCH', subject_id, '|', domain_id, '|', capability_type, '|', CAST(COALESCE(NULLIF(domain_epoch,0),1) AS CHAR)), 256), 1, 64)),
		subject_id,
		domain_id,
		capability_type,
		COALESCE(NULLIF(domain_epoch,0), 1),
		UPPER(status),
		NULL,
		valid_from,
		valid_until,
		NULL,
		COALESCE(policy_epoch, 1),
		CURRENT_TIMESTAMP,
		CURRENT_TIMESTAMP
	FROM domain_capability_epochs
	WHERE subject_id IS NOT NULL AND subject_id <> ''
	  AND domain_id IS NOT NULL AND domain_id <> ''
	  AND capability_type IS NOT NULL AND capability_type <> ''`); err != nil {
		return fmt.Errorf("up85: backfill capability_epoch_records: %w", err)
	}

	// Build the current-head pointer from the LATEST record per (subject,domain,
	// capability_type). Idempotent: re-running recomputes the same head rows.
	if _, err := db.Exec(`INSERT IGNORE INTO capability_heads
		(subject_id, domain, capability_type, current_epoch, current_status, current_record_id, updated_at)
	SELECT r.subject_id, r.domain, r.capability_type, r.epoch, r.status, r.record_id, r.updated_at
	FROM capability_epoch_records r
	JOIN (
		SELECT subject_id, domain, capability_type, MAX(epoch) AS max_epoch
		FROM capability_epoch_records GROUP BY subject_id, domain, capability_type
	) m
		ON m.subject_id = r.subject_id AND m.domain = r.domain
		AND m.capability_type = r.capability_type AND m.max_epoch = r.epoch`); err != nil {
		return fmt.Errorf("up85: build capability_heads: %w", err)
	}

	return nil
}

