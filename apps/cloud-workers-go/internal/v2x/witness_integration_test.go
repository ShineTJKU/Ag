//go:build integration

// witness_integration_test.go — RM2-12C LocationWitness against the REAL RM2
// test MySQL: SyntheticWitnessProvider evidence persisted + read back.
package v2x

import (
	"context"
	"testing"
)

func TestWitness_RecordAndReadBack(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `DELETE FROM v2x_witness_evidence WHERE witness_id LIKE 'WIT-SIM-%'`); err != nil {
		t.Fatalf("clean: %v", err)
	}

	ws, err := (SyntheticWitnessProvider{}).Provide("P-WIT-1", "SEG-1", "2026-08-12T00:00:00Z")
	if err != nil || len(ws) == 0 {
		t.Fatalf("provide: %v", err)
	}
	w := ws[0]
	if _, err := db.ExecContext(ctx, `
INSERT INTO v2x_witness_evidence
(witness_id, witness_class, subject_pseudonym, road_segment, observed_at,
 observation_method, uncertainty_m, confidence, signature, simulated, evidence_ref)
VALUES (?, ?, ?, ?, NOW(), ?, ?, ?, ?, ?, ?)`,
		w.WitnessID, w.WitnessClass, w.SubjectPseudonym, w.RoadSegment,
		w.ObservationMethod, w.UncertaintyM, w.Confidence, w.Signature, w.Simulated, "EVID-WIT-1"); err != nil {
		t.Fatalf("insert: %v", err)
	}

	var sim bool
	var cls string
	if err := db.QueryRowContext(ctx, `
SELECT witness_class, simulated FROM v2x_witness_evidence WHERE witness_id = ?`, w.WitnessID).Scan(&cls, &sim); err != nil {
		t.Fatalf("readback: %v", err)
	}
	if cls != WitnessClassRSUSigned || !sim {
		t.Fatalf("readback mismatch: class=%s simulated=%v", cls, sim)
	}
}
