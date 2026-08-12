//go:build integration

// location_integrity_integration_test.go — RM2-12A Commit D against the REAL
// RM2 test MySQL: v2x_trust_factors recording (FR-7) + up96 constraint
// enforcement on the live schema.
package v2x

import (
	"context"
	"testing"
)

// TestTrustFactor_RecordAndReadBack — RecordTrustFactor persists a Hard Gate
// factor row and the unique (entity, type, computed_at) key keeps it
// idempotent for the same evaluation instant.
func TestTrustFactor_RecordAndReadBack(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	// Ensure a clean factor row space for the test entity.
	if _, err := db.ExecContext(ctx, `DELETE FROM v2x_trust_factors WHERE entity_id = 'ENT-FAC-1'`); err != nil {
		t.Fatalf("clean: %v", err)
	}

	if err := RecordTrustFactor(ctx, db, "ENT-FAC-1", FactorLocationIntegrity, string(LocationUntrusted), 0, "EVID-1"); err != nil {
		t.Fatalf("record: %v", err)
	}
	var value, evidence string
	var score float64
	if err := db.QueryRowContext(ctx, `
SELECT factor_value, factor_score, COALESCE(evidence_ref,'') FROM v2x_trust_factors
WHERE entity_id = 'ENT-FAC-1' AND factor_type = 'LOCATION_INTEGRITY'`).Scan(&value, &score, &evidence); err != nil {
		t.Fatalf("readback: %v", err)
	}
	if value != string(LocationUntrusted) || score != 0 || evidence != "EVID-1" {
		t.Fatalf("readback mismatch: value=%s score=%v evidence=%s", value, score, evidence)
	}

	// Idempotent overwrite within the same computed_at second (upsert).
	if err := RecordTrustFactor(ctx, db, "ENT-FAC-1", FactorLocationIntegrity, string(LocationTrusted), 1.0, "EVID-2"); err != nil {
		t.Fatalf("record 2: %v", err)
	}
	var cnt int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM v2x_trust_factors WHERE entity_id = 'ENT-FAC-1'`).Scan(&cnt); err != nil {
		t.Fatalf("count: %v", err)
	}
	if cnt > 1 {
		t.Fatalf("factor rows must dedupe by (entity, type, computed_at), got %d", cnt)
	}
}
