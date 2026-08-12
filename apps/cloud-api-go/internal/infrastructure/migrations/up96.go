package migrations

import (
	"database/sql"
	"fmt"
)

// up96 — RM2-12A V2X Location Integrity (ADR-010 v0.3 RATIFIED;
// design docs/project-history/design/2026-08-12_V2X-AUTHENTICITY-CHAIN_design.md
// §3.1 up96; task tasks/active/RM2-12A-V2X-LOCATION-INTEGRITY.md).
//
// Two tables:
//   - v2x_observation_locations : normalized LocationObservation contract
//     (FR-1 state, FR-3 trajectory, FR-15 provenance ref, FR-16 risk class)
//     plus the produced digests. The raw sensor VALUES never leave the
//     vehicle (digest-only outbound); this table stores the assessment
//     outcome, not the raw IMU/wheel/steering samples.
//   - v2x_trust_factors          : Hard Gates / Soft Evidence factor rows
//     (FR-7) — table created here (12A), decision path implemented by 12C.
//
// State vocabularies are FROZEN (named enums, no numeric scores as the
// governance exit): TRUSTED/DEGRADED/SUSPECT/UNTRUSTED,
// PLAUSIBLE/DEGRADED/IMPLAUSIBLE/INSUFFICIENT_DATA,
// R1_NORMAL/R2_HIGH_IMPACT.
func up96(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS v2x_observation_locations (
    observation_id            VARCHAR(128)  NOT NULL PRIMARY KEY,
    pseudonym_id              VARCHAR(128)  NOT NULL,
    subject_id                VARCHAR(128)  NOT NULL,
    provider_id               VARCHAR(128)  NOT NULL,
    observed_at               DATETIME      NOT NULL,
    latitude                  DECIMAL(10,7) NOT NULL,
    longitude                 DECIMAL(10,7) NOT NULL,
    speed_mps                 DOUBLE        NOT NULL DEFAULT 0,
    heading_deg               DOUBLE        NOT NULL DEFAULT 0,
    acceleration_mps2         DOUBLE        NOT NULL DEFAULT 0,
    yaw_rate_radps            DOUBLE        NOT NULL DEFAULT 0,
    uncertainty_m             DOUBLE        NOT NULL DEFAULT 0,
    freshness_class           VARCHAR(24)   NOT NULL DEFAULT 'FRESH',
    provenance_ref            VARCHAR(128)  NULL,
    location_integrity_state  VARCHAR(24)   NOT NULL DEFAULT 'TRUSTED',
    trajectory_state          VARCHAR(24)   NOT NULL DEFAULT 'INSUFFICIENT_DATA',
    sensor_consistency_digest VARCHAR(64)   NULL,
    trajectory_digest         VARCHAR(64)   NULL,
    event_risk_class          VARCHAR(24)   NOT NULL DEFAULT 'R1_NORMAL',
    created_at                DATETIME      NOT NULL DEFAULT NOW(),
    INDEX idx_loc_pseudonym (pseudonym_id),
    INDEX idx_loc_state (location_integrity_state),
    INDEX idx_loc_observed (observed_at),
    CONSTRAINT chk_loc_state CHECK (location_integrity_state IN ('TRUSTED','DEGRADED','SUSPECT','UNTRUSTED')),
    CONSTRAINT chk_traj_state CHECK (trajectory_state IN ('PLAUSIBLE','DEGRADED','IMPLAUSIBLE','INSUFFICIENT_DATA')),
    CONSTRAINT chk_risk_class CHECK (event_risk_class IN ('R1_NORMAL','R2_HIGH_IMPACT'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS v2x_trust_factors (
    id            BIGINT       NOT NULL AUTO_INCREMENT PRIMARY KEY,
    entity_id     VARCHAR(128) NOT NULL,
    factor_type   VARCHAR(40)  NOT NULL,
    factor_value  VARCHAR(64)  NOT NULL,
    factor_score  DOUBLE       NULL,
    computed_at   DATETIME     NOT NULL DEFAULT NOW(),
    evidence_ref  VARCHAR(128) NULL,
    UNIQUE KEY uq_entity_factor (entity_id, factor_type, computed_at),
    INDEX idx_factor_type (factor_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
`)
	if err != nil {
		return fmt.Errorf("up96: %w", err)
	}
	return nil
}
