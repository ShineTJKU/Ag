package migrations

import (
	"database/sql"
	"fmt"
)

// up97 — RM2-12C V2X Diversity-aware Settlement (ADR-010 v0.3 RATIFIED;
// design §3.1 up97; task tasks/active/RM2-12C-V2X-DIVERSITY-SETTLEMENT.md).
//
// Tables:
//   - v2x_witness_evidence : LocationWitness evidence rows (FR-11):
//     RSU_SIGNED_LOCATION_WITNESS / CO_LOCATION_EDGE / INFRA_TRAFFIC_STATE;
//     simulated flag is MANDATORY honest labelling.
//   - v2x_events extension: event_class (R1_NORMAL/R2_HIGH_IMPACT, from 12A)
//     + event_state (UNVERIFIED/TENTATIVE/CORROBORATED/CONFIRMED/DISPUTED,
//     FR-9). Existing rows keep their legacy decision semantics (compatible
//     mapping happens in code, not by data migration).
func up97(db *sql.DB) error {
	if _, err := db.Exec(`
CREATE TABLE IF NOT EXISTS v2x_witness_evidence (
    witness_id         VARCHAR(128) NOT NULL PRIMARY KEY,
    witness_class      VARCHAR(40)  NOT NULL,
    subject_pseudonym  VARCHAR(128) NOT NULL,
    road_segment       VARCHAR(128) NOT NULL,
    observed_at        DATETIME     NOT NULL,
    observation_method VARCHAR(64)  NOT NULL,
    uncertainty_m      DOUBLE       NOT NULL DEFAULT 0,
    confidence         DOUBLE       NOT NULL DEFAULT 0,
    provenance_json    JSON         NULL,
    signature          VARCHAR(256) NULL,
    simulated          TINYINT(1)   NOT NULL DEFAULT 0,
    evidence_ref       VARCHAR(128) NULL,
    created_at         DATETIME     NOT NULL DEFAULT NOW(),
    INDEX idx_witness_subject (subject_pseudonym),
    INDEX idx_witness_class (witness_class),
    CONSTRAINT chk_witness_class CHECK (witness_class IN ('RSU_SIGNED_LOCATION_WITNESS','CO_LOCATION_EDGE','INFRA_TRAFFIC_STATE'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`); err != nil {
		return fmt.Errorf("up97 witness table: %w", err)
	}

	// Extend v2x_events with risk class + extended event state. Column adds
	// are idempotent via information_schema check.
	if err := ensureColumn(db, "v2x_events", "event_class", "VARCHAR(24) NOT NULL DEFAULT 'R1_NORMAL'"); err != nil {
		return fmt.Errorf("up97 event_class: %w", err)
	}
	if err := ensureColumn(db, "v2x_events", "event_state", "VARCHAR(24) NOT NULL DEFAULT 'UNVERIFIED'"); err != nil {
		return fmt.Errorf("up97 event_state: %w", err)
	}
	return nil
}

// ensureColumn adds a column when missing (idempotent migration helper).
func ensureColumn(db *sql.DB, table, column, ddl string) error {
	var cnt int
	err := db.QueryRow(`
SELECT COUNT(*) FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?`,
		table, column).Scan(&cnt)
	if err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}
	_, err = db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, ddl))
	return err
}
