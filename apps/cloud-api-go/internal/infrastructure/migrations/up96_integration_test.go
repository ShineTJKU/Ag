//go:build integration

// up96 real-DB migration verification (RM2-12A location integrity tables).
// Runs the full chain up1..up96 against the REAL RM2 test MySQL, then asserts
// v2x_observation_locations + v2x_trust_factors exist with the frozen
// vocabulary CHECK constraints.
package migrations

import (
	"database/sql"
	"testing"
)

func TestUp96RealDB(t *testing.T) {
	db, err := sql.Open("mysql", testMigrationDSN())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	resetSchema(t, db)
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := RunMigrations(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// v2x_observation_locations columns (12A-01 contract).
	assertUp93Columns(t, db, "v2x_observation_locations",
		"observation_id", "pseudonym_id", "subject_id", "provider_id", "observed_at",
		"latitude", "longitude", "speed_mps", "heading_deg", "acceleration_mps2",
		"yaw_rate_radps", "uncertainty_m", "freshness_class", "provenance_ref",
		"location_integrity_state", "trajectory_state", "sensor_consistency_digest",
		"trajectory_digest", "event_risk_class", "created_at")

	// v2x_trust_factors columns (FR-7 table).
	assertUp93Columns(t, db, "v2x_trust_factors",
		"entity_id", "factor_type", "factor_value", "factor_score", "computed_at", "evidence_ref")

	// Frozen vocabulary CHECKs are enforced by the schema.
	if err := insertInvalidState(t, db); err == nil {
		t.Fatal("chk_loc_state must reject an unknown integrity state")
	}
}

func insertInvalidState(t *testing.T, db *sql.DB) error {
	_, err := db.Exec(`INSERT INTO v2x_observation_locations
(observation_id, pseudonym_id, subject_id, provider_id, observed_at,
 latitude, longitude, location_integrity_state)
VALUES ('OBS-BAD', 'P', 'S', 'PR', NOW(), 30.5, 114.4, 'BOGUS')`)
	return err
}
