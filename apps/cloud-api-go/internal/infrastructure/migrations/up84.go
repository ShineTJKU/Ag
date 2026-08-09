package migrations

import (
	"database/sql"
	"fmt"
)

// up84 — RM2-05A ContextualRisk production port (RM2-D2 §23-§28 + RM2-00B
// AUTHORITY_MODEL §1 Context Risk row; migration plan RM2-00B MIG v1
// "M5=84 | Risk | risk_snapshots (append-only) + RiskPolicy 元数据 | RM2-05A").
//
// Governance disclosure: slot 84 is part of the RM2 migration plan M1..M10
// (80..89). RM2-04 used 83 (M4, authorization snapshots) and RM2-06 used 85
// (M6, capability twin-table), confirming the plan numbering is followed in
// order; 84 is the vacant M5 slot between them and is unused in the registry.
// Reserved slots 60-62 remain untouched.
//
// Context Risk is the ONE authority row marked "Runtime calculated"
// (AUTHORITY_MODEL §1): writer = RiskPort.Evaluate, reader = AuthorizeTyped
// step 8, persistence = risk_snapshots (append-only), NO chain / NO projection.
// Risk is an INPUT recorded into the authority snapshot; it never overrides a
// failing hard gate and shares an engine framework across OTA/DK/V2X without
// sharing business semantics (RM2-D2 §25).
//
// This migration creates:
//   - risk_snapshots: append-only contextual-risk observations, one row per
//     RiskPort.Evaluate call (§24). level is constrained to the frozen set
//     LOW/MEDIUM/HIGH/CRITICAL. snapshot_digest is the canonical SHA-256 over
//     the row facts so an auditor can rebuild the contextual-risk input from
//     the digest alone. The table is append-only by construction: rows are
//     never UPDATEd or DELETEd by the adapter.
//   - risk_policies: the per-domain RiskPolicy metadata source (the "RiskPolicy
//     元数据" in migration plan M5). It is the SINGLE source that declares a
//     domain is actively risk-scored, forbidding a default-LOW fallback: if a
//     domain has no risk_policies row, SQLRiskAdapter.Evaluate MUST fail-closed
//     (ErrAuthorityUnavailable -> BLOCKED by the runtime), never fabricate a LOW.
func up84(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS risk_snapshots (
		risk_snapshot_id   VARCHAR(66)  NOT NULL PRIMARY KEY,
		operation_id       VARCHAR(66)  NULL,
		domain             VARCHAR(32)  NOT NULL,
		action_type        VARCHAR(48)  NOT NULL,
		score              DECIMAL(8,4) NOT NULL,
		level              VARCHAR(16)  NOT NULL,
		factors_json       JSON         NULL,
		restrictions_json  JSON         NULL,
		observed_at        DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		expires_at         DATETIME     NULL,
		policy_version     BIGINT       NOT NULL DEFAULT 1,
		snapshot_digest    VARCHAR(66)  NOT NULL,
		CONSTRAINT chk_risk_snapshot_level CHECK (
			level IN ('LOW','MEDIUM','HIGH','CRITICAL')
		),
		KEY idx_risk_snap_domain (domain, action_type, observed_at),
		KEY idx_risk_snap_operation (operation_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up84: create risk_snapshots: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS risk_policies (
		policy_id        VARCHAR(66)  NOT NULL PRIMARY KEY,
		domain           VARCHAR(32)  NOT NULL,
		policy_version   BIGINT       NOT NULL DEFAULT 1,
		engine           VARCHAR(32)  NOT NULL,
		base_score       DECIMAL(8,4) NOT NULL DEFAULT 0.0000,
		threshold_med    DECIMAL(8,4) NOT NULL DEFAULT 0.3333,
		threshold_high   DECIMAL(8,4) NOT NULL DEFAULT 0.6667,
		threshold_crit   DECIMAL(8,4) NOT NULL DEFAULT 0.9000,
		enabled          TINYINT(1)   NOT NULL DEFAULT 1,
		created_at       DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at       DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uq_risk_policy_domain (domain, policy_version),
		KEY idx_risk_policy_domain (domain)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up84: create risk_policies: %w", err)
	}

	return nil
}
