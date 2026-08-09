package migrations

import (
	"database/sql"
	"fmt"
)

// up86 — RM2-07A Supplier Identity & Eligibility (RM2-D2 §50 ota_suppliers +
// RM2-00B AUTHORITY_MODEL B1 Supplier is a distinct governance identity).
// Governance: numbering follows RM2-00B migration plan "M7 domain", number 86
// (domain = OTA Governance; current max in registry = 85, next free per the
// plan; reserved slots 60-63 and the M1..M6 numbers 80-85 remain untouched).
// This is the FIRST OTA-Governance table registered for RM2-07A; 07B..07F add
// the remaining M7 tables (release_approvals / release_targets / pre_state /
// permits).
//
// Boundary B1 (RATIFIED in RM2_07_OTA_GOVERNANCE_SPLIT.md): Supplier is a REAL
// independent governance subject (Identity ── SUPPLIER), NOT an admin role
// label. There is no admin(role=supplier) shortcut: a supplier principal is its
// own identity_id (SUPPLIER_<...> namespace, distinct from user/admin/gateway),
// bound by this registry row, and its OTA-domain eligibility lives in a
// separate eligibility_profiles row (subject_type='SUPPLIER', domain='ota',
// RM2-03A up82) referenced by eligibility_profile_id.
//
// Fail-closed discipline (RM2-06C DECISION 9 / card REVOKED semantics): the
// supplier's own status is frozen to the RM2-00B §3.3 state set. A REVOKED /
// SUSPENDED / EXPIRED supplier MUST deny a Release Proposal even when the
// request signature is cryptographically valid — the signature proves the
// caller holds the key; it does NOT prove an active eligibility grant.
func up86(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS ota_suppliers (
		supplier_id            VARCHAR(128) NOT NULL PRIMARY KEY,
		identity_id            VARCHAR(128) NOT NULL,
		status                 VARCHAR(24)  NOT NULL DEFAULT 'ACTIVE',
		eligibility_profile_id VARCHAR(66)  NOT NULL DEFAULT '',
		organization_digest    VARCHAR(66)  NOT NULL DEFAULT '',
		created_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at             DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		CONSTRAINT chk_ota_suppliers_status CHECK (
			status IN ('ACTIVE','RESTRICTED','SUSPENDED','REVOKED','EXPIRED')
		),
		UNIQUE KEY uq_ota_suppliers_identity (identity_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up86: create ota_suppliers: %w", err)
	}
	return nil
}
