package migrations

import (
	"database/sql"
	"fmt"
)

// up82 — RM2-03A Eligibility production port (RM2-D2 §15-§16 + RM2-00B
// AUTHORITY_MODEL §1 Eligibility row + §3.3 state machine; migration plan
// RM2-00B MIG v1 "M3=82 | Eligibility | eligibility_profiles | RM2-03A").
//
// Governance disclosure: slot 82 is part of the RM2 migration plan M1..M10
// (80..89). RM2-04 used 83 (M4, authorization snapshots), RM2-05A used 84
// (M5, contextual risk) and RM2-06 used 85 (M6, capability twin-table),
// confirming the plan numbering is followed in order (83=M4, 84=M5, 85=M6);
// 82 is the vacant M3 slot and is unused in the registry. Reserved slots
// 60-63 remain untouched.
//
// Eligibility is a Governance authority (AUTHORITY_MODEL §1): writer is the
// eligibility worker / transition (RM2-03B), reader is AuthorizeTyped step 5
// (EligibilityPort.Resolve), persistence = eligibility_profiles (versioned
// rows), source = governance_subject_projection, no chain anchor. A profile
// is the versioned eligibility verdict for one (subject, domain).
//
// Fail-closed contract (RM2-06C DECISION 9): if a (subject, domain) has NO
// current eligibility profile row, SQLEligibilityAdapter.Resolve MUST fail
// closed (ErrAuthorityUnavailable -> BLOCKED by the runtime), never fabricate
// a default-ACTIVE. The eligible/not-eligible fact is only ever derived from
// a real profile row. status is frozen to the RM2-00B §3.3 state set.
func up82(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS eligibility_profiles (
		profile_id           VARCHAR(66)  NOT NULL PRIMARY KEY,
		subject_id           VARCHAR(128) NOT NULL,
		subject_type         VARCHAR(32)  NOT NULL,
		domain               VARCHAR(32)  NOT NULL,
		status               VARCHAR(24)  NOT NULL,
		valid_from           DATETIME     NOT NULL,
		valid_until          DATETIME     NULL,
		restriction_set_json JSON         NULL,
		reason_codes_json    JSON         NULL,
		policy_version       BIGINT       NOT NULL DEFAULT 1,
		source_evidence_root VARCHAR(66)  NOT NULL DEFAULT '',
		version              BIGINT       NOT NULL DEFAULT 1,
		previous_digest      VARCHAR(66)  NOT NULL DEFAULT '',
		profile_digest       VARCHAR(66)  NOT NULL,
		created_at           DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at           DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		CONSTRAINT chk_elig_profile_status CHECK (
			status IN ('ACTIVE','RESTRICTED','PROBATION','SUSPENDED','REVOKED','EXPIRED')
		),
		UNIQUE KEY uq_elig_profile_subject_domain (subject_id, subject_type, domain, version),
		KEY idx_elig_profile_subject_domain (subject_id, domain)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return fmt.Errorf("up82: create eligibility_profiles: %w", err)
	}
	return nil
}
