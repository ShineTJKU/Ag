package migrations

import (
	"database/sql"
	"fmt"
)

// up92 — RM2-09 V2X Pseudonym / AllocationEpoch domain model (决策 J/K:
// RM2_P2_SCOPE_DECISIONS J/K + RM2_P2_SEQUENCING_FULL_CLOSURE §6; task
// tasks/active/RM2-09-V2X-PSEUDONYM.md; 开发授权=YES).
//
// The authoritative RM2 V2X allocation lifecycle lives here. Each allocation
// leases a pseudonym to a vehicle for a bounded epoch with a bounded counter
// range and a fixed quota, recording the trust epoch at issue so Settlement
// feedback (RM2-06E LOWER_TRUST) can change the weight of subsequent
// messages for the same source.
//
// Schema ownership:
//   - v2x_allocations is the AUTHORITATIVE message-verification table (pseudonym
//     id, epoch validity, counter monotonicity, quota, revocation). It is
//     intentionally independent from the WP5 chain-projection tables created by
//     up72 (v2x_pseudonym_allocations / v2x_pseudonym_epochs), which are anchored
//     commitment records, not the counter/quota lifecycle used during message
//     verification.
//
// Pseudonym protection mapping:
//   - vehicle_id IS stored here because allocation ISSUANCE is an authoritative
//     authority-side operation (a trusted authority allocates a pseudonym to a
//     known vehicle). But the vehicle↔pseudonym link MUST NOT be resolvable from
//     the message surface. The message verifier reads ONLY the pseudonym-facing
//     fields (pseudonym_id / epoch / counter / quota / status); the resolver that
//     maps a pseudonym back to its vehicle lives behind an authority-gated
//     accessor (internal/v2x protected lookup), never on the message path.
//
// Governance: migration number 92 claimed within the RM2 reserved namespace
// 90..99 (RM2_MIGRATION_LINE_DECISION "RM2 ASSIGNED": 90=RM2-08A, 91=RM2-08H,
// 92=RM2-09). Verified unclaimed via grep up92 / Version: 92 before use.
func up92(db *sql.DB) error {
	// IF NOT EXISTS keeps idempotent re-runs a no-op.
	ddl := `CREATE TABLE IF NOT EXISTS v2x_allocations (
		allocation_id        VARCHAR(64)  NOT NULL PRIMARY KEY,
		pseudonym_id         VARCHAR(64)  NOT NULL,
		vehicle_id           VARCHAR(64)  NOT NULL,
		epoch_id             VARCHAR(64)  NOT NULL,
		valid_from           DATETIME     NOT NULL,
		valid_until          DATETIME     NOT NULL,
		counter_floor        BIGINT       NOT NULL,
		counter_ceiling      BIGINT       NOT NULL,
		quota_remaining      INT UNSIGNED NOT NULL,
		trust_epoch_at_issue BIGINT       NOT NULL,
		status               VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
		created_at           DATETIME     NOT NULL DEFAULT NOW(),
		UNIQUE KEY uq_v2x_alloc_pseudonym (pseudonym_id),
		INDEX idx_v2x_alloc_vehicle (vehicle_id),
		INDEX idx_v2x_alloc_status (status),
		INDEX idx_v2x_alloc_epoch (epoch_id),
		CONSTRAINT chk_v2x_alloc_counter CHECK (counter_ceiling > counter_floor),
		CONSTRAINT chk_v2x_alloc_validity CHECK (valid_until >= valid_from),
		CONSTRAINT chk_v2x_alloc_status CHECK (status IN ('ACTIVE','EXHAUSTED','EXPIRED','REVOKED'))
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

	if _, err := db.Exec(ddl); err != nil {
		return fmt.Errorf("up92: create v2x_allocations: %w", err)
	}

	return nil
}
