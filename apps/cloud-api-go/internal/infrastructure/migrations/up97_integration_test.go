//go:build integration

// up97 real-DB migration verification (RM2-12C witness + event state).
// Runs the full chain up1..up97 against the REAL RM2 test MySQL.
package migrations

import (
	"database/sql"
	"testing"
)

func TestUp97RealDB(t *testing.T) {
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

	assertUp93Columns(t, db, "v2x_witness_evidence",
		"witness_id", "witness_class", "subject_pseudonym", "road_segment",
		"observed_at", "observation_method", "uncertainty_m", "confidence",
		"provenance_json", "signature", "simulated", "evidence_ref", "created_at")

	// v2x_events has the extended columns (event_class + event_state).
	assertUp93Columns(t, db, "v2x_events", "event_class", "event_state")

	// Witness class CHECK rejects unknown classes.
	if _, err := db.Exec(`INSERT INTO v2x_witness_evidence
(witness_id, witness_class, subject_pseudonym, road_segment, observed_at,
 observation_method, confidence, simulated)
VALUES ('W-BAD', 'ALIEN', 'P', 'SEG', NOW(), 'M', 0.9, 0)`); err == nil {
		t.Fatal("chk_witness_class must reject unknown class")
	}
}
