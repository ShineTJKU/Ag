package migrations

import (
	"database/sql"
	"fmt"
)

// up87 — RM2-07B OEM Approval (RM2_07_OTA_GOVERNANCE_SPLIT 07B + RM2-00B
// AUTHORITY_MODEL B1 OEM_APPROVER is a distinct governance identity).
// Governance: numbering follows RM2_MIGRATION_LINE_DECISION reserved namespace
// 80..82 ∪ 84..89; current registry max = 86 (up86 RM2-07A), so 87 is the next
// free reserved number. This card claims 87 (owner RM2-07B, purpose OTA OEM
// Approval). Reserved slots 80-86 remain untouched; up60-62 are not used.
//
// 07B introduces the OEM side of the OTA governance chain. Three tables:
//
//   ota_approvers            — OEM_APPROVER subject registry (B1: a REAL
//                              independent governance identity, Identity ──
//                              OEM_APPROVER, distinct from user/admin/gateway/
//                              SUPPLIER; identity_id namespace OEM_APPROVER_<...>).
//                              No admin(role='oem') shortcut: an OEM approver
//                              principal is its own identity_id, bound by this
//                              registry row, and its OTA eligibility lives in a
//                              separate eligibility_profiles row
//                              (subject_type='OEM_APPROVER', domain='ota').
//
//   ota_release_proposals     — the supplier's Release Proposal record that the
//                              OEM approval references (release_id / supplier_id
//                              / identity_id / release_digest / status). The
//                              proposal is the object the OEM approves; the
//                              approval must match proposal supplier+digest.
//
//   ota_release_approvals     — the OEMApproval registry. APPROVAL BINDS
//                              release_digest + supplier_id + policy_version
//                              (card: "approval 绑定 release_digest+supplier+
//                              policy_version"). UNIQUE(release_digest,
//                              supplier_id, policy_version) is the DB-level
//                              replay guard: a second approval for the same
//                              binding is rejected (replay DENY), never a
//                              duplicate grant.
//
// Fail-closed discipline (RM2-06C DECISION 9 / card REVOKED semantics): an
// OEM approver status is frozen to the RM2-00B §3.3 state set; a REVOKED /
// SUSPENDED / EXPIRED OEM approver MUST deny an approval even when the request
// signature is cryptographically valid — the signature proves the caller holds
// the key; it does NOT prove an active eligibility grant.
func up87(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS ota_approvers (
		oem_approver_id        VARCHAR(128) NOT NULL PRIMARY KEY,
		identity_id            VARCHAR(128) NOT NULL,
		status                 VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
		eligibility_profile_id VARCHAR(66)  NOT NULL DEFAULT '',
		organization_digest    VARCHAR(66)  NOT NULL DEFAULT '',
		created_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		CONSTRAINT chk_ota_approvers_status CHECK (
			status IN ('ACTIVE','RESTRICTED','SUSPENDED','REVOKED','EXPIRED')
		),
		UNIQUE KEY uq_ota_approvers_identity (identity_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up87: create ota_approvers: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS ota_release_proposals (
		proposal_id     VARCHAR(128) NOT NULL PRIMARY KEY,
		release_id      VARCHAR(128) NOT NULL,
		supplier_id     VARCHAR(128) NOT NULL,
		identity_id     VARCHAR(128) NOT NULL,
		release_digest  VARCHAR(66)  NOT NULL,
		status          VARCHAR(24)  NOT NULL DEFAULT 'OPEN',
		created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		CONSTRAINT chk_ota_release_proposals_status CHECK (
			status IN ('OPEN','APPROVED','REJECTED','SUPERSEDED')
		),
		UNIQUE KEY uq_ota_release_proposals_release (release_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up87: create ota_release_proposals: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS ota_release_approvals (
		approval_id           VARCHAR(128) NOT NULL PRIMARY KEY,
		release_id            VARCHAR(128) NOT NULL,
		supplier_id           VARCHAR(128) NOT NULL,
		release_digest        VARCHAR(66)  NOT NULL,
		policy_version        INT          NOT NULL,
		oem_approver_id       VARCHAR(128) NOT NULL,
		identity_id           VARCHAR(128) NOT NULL,
		decision              VARCHAR(24)  NOT NULL DEFAULT 'APPROVED',
		approval_replay_guard VARCHAR(130) NOT NULL,
		approved_at           DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT chk_ota_release_approvals_decision CHECK (
			decision IN ('APPROVED','REJECTED')
		),
		UNIQUE KEY uq_ota_release_approvals_binding (release_digest, supplier_id, policy_version)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up87: create ota_release_approvals: %w", err)
	}
	return nil
}
