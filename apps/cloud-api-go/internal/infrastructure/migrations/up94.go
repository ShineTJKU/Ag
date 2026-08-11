package migrations

import "database/sql"

// up94 — RM2-11 Projection + API v2: governance_subject_projection read model.
//
// This is a READ MODEL ONLY (query projection), never an authority source.
// It materialises the subject-centric governance panorama that RM2-11's
// projection-worker folds from the canonical authoritative tables into one
// queryable row per subject, plus a lightweight operation timeline table.
//
// Per RM2_P2_SCOPE_DECISIONS §M/N + RM2_P2_SEQUENCING_FULL_CLOSURE §8 and the
// RM2-D2 baseline §78, this is the "governance read model" the API v2
// (/api/v2/control/* / /api/v2/subjects/* / /api/v2/authorizations/* /
// /api/v2/operations/*) and the Entity Panorama read from. It is derived state:
// DELETE + replay from the authoritative stream reproduces it byte-equivalently.
//
// Migration slot: RM2-11 Projection does NOT consume a business migration
// number (RM2-00B_migration_plan §二尾部 / D2 §77-78). up94 is claimed inside
// the reserved projection range (90..99) as the projection-worker's read-model
// materialisation table, alongside the existing up76 chain_projection_state.
// table names are suffixed so the subject-centric model (RM2 §78) coexists with
// the v29 per-domain event-fold model (chain_projection_state) without drift.
//
// The source columns are folded by the projection worker (see
// apps/cloud-workers-go/internal/projection, RM2-11 fold) and read by
// cloud-api-go internal/application/projectionquery + api_v2 handlers.
func up94(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS governance_subject_projection (
			subject_id            VARCHAR(128) NOT NULL PRIMARY KEY,
			-- KERI control plane (control_states)
			control_status        VARCHAR(24)  NOT NULL DEFAULT 'PENDING',
			control_sequence      BIGINT       NOT NULL DEFAULT 0,
			control_aid           VARCHAR(64)  NOT NULL DEFAULT '',
			-- checkpoint plane (key_state_checkpoints latest)
			checkpoint_status     VARCHAR(16)  NOT NULL DEFAULT 'PENDING',
			checkpoint_epoch      BIGINT       NOT NULL DEFAULT 0,
			-- identity plane (gateway_identities / lifecycle)
			identity_status       VARCHAR(32)  NOT NULL DEFAULT 'PENDING',
			identity_key_status   VARCHAR(32)  NOT NULL DEFAULT 'PENDING',
			-- binding plane (vehicle_gateway_bindings latest)
			binding_status        VARCHAR(32)  NOT NULL DEFAULT 'PENDING',
			binding_gateway_id    VARCHAR(128) NOT NULL DEFAULT '',
			binding_epoch         BIGINT       NOT NULL DEFAULT 0,
			-- eligibility plane (eligibility_profiles latest active per domain)
			eligibility_status    VARCHAR(24)  NOT NULL DEFAULT 'PENDING',
			eligibility_domain    VARCHAR(32)  NOT NULL DEFAULT '',
			-- capability plane (capability_heads)
			capability_ota_epoch  BIGINT       NOT NULL DEFAULT 0,
			capability_dk_epoch   BIGINT       NOT NULL DEFAULT 0,
			capability_v2x_epoch  BIGINT       NOT NULL DEFAULT 0,
			capability_status     VARCHAR(24)  NOT NULL DEFAULT 'PENDING',
			-- trust plane (unified_trust_profiles / v2x_reputation)
			trust_tier            VARCHAR(16)  NOT NULL DEFAULT 'UNASSESSED',
			trust_version         BIGINT       NOT NULL DEFAULT 0,
			-- risk plane (risk_snapshots latest)
			risk_level            VARCHAR(16)  NOT NULL DEFAULT 'PENDING',
			risk_score            DECIMAL(8,4) NOT NULL DEFAULT 0,
			-- settlement plane (settlement_record latest)
			latest_settlement_id  VARCHAR(64)  NOT NULL DEFAULT '',
			settlement_state      VARCHAR(40)  NOT NULL DEFAULT 'PENDING',
			-- provenance
			updated_block         BIGINT UNSIGNED NOT NULL DEFAULT 0,
			updated_tx_hash       VARCHAR(128) NOT NULL DEFAULT '',
			derived_at            DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			KEY idx_gsp_cap (capability_ota_epoch),
			KEY idx_gsp_status (control_status),
			KEY idx_gsp_updated_block (updated_block)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS governance_subject_operations (
			operation_id     VARCHAR(66)  NOT NULL,
			subject_id       VARCHAR(128) NOT NULL,
			business_type    VARCHAR(32)  NOT NULL,
			action_type      VARCHAR(48)  NOT NULL DEFAULT '',
			actor_id         VARCHAR(128) NOT NULL DEFAULT '',
			status           VARCHAR(24)  NOT NULL,
			created_at       DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
			terminal_at      DATETIME     NULL,
			authorization_id VARCHAR(66)  NOT NULL DEFAULT '',
			evidence_root    VARCHAR(66)  NOT NULL DEFAULT '',
			settlement_id    VARCHAR(66)  NOT NULL DEFAULT '',
			PRIMARY KEY (operation_id),
			KEY idx_gso_subject (subject_id, created_at),
			KEY idx_gso_status (status)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return err
		}
	}
	return nil
}