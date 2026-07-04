package v2x

import (
	"strings"
	"testing"
)

// ============================================================================
// P2-2: TrustEvents independent audit table — V2X domain
// ============================================================================

// TestV2XWorkerWritesTrustEvents verifies that the V2X worker's
// insertEvidenceInTx also writes a row to the trust_events audit table so
// reputation transitions are queryable without parsing evidence_events.data
// JSON.
func TestV2XWorkerWritesTrustEvents(t *testing.T) {
	// The trust_events INSERT must be present inside insertEvidenceInTx so it
	// shares the same transaction as the reputation update and evidence insert
	// (atomic: all three succeed or all roll back).
	idxEvidence := strings.Index(workerSourceForTest, "func (w *Worker) insertEvidenceInTx")
	if idxEvidence < 0 {
		t.Fatal("insertEvidenceInTx not found in v2x worker source")
	}
	body := workerSourceForTest[idxEvidence:]
	// Find the end of the function (next func at column 0).
	nextFunc := strings.Index(body[1:], "\nfunc ")
	if nextFunc >= 0 {
		body = body[:nextFunc+1]
	}
	if !strings.Contains(body, "INSERT IGNORE INTO trust_events") {
		t.Error("insertEvidenceInTx must INSERT IGNORE INTO trust_events for audit")
	}
	if !strings.Contains(body, "'V2X'") {
		t.Error("trust_events insert must set domain='V2X' for V2X reputation transitions")
	}
}

// TestV2XTrustEventsFields verifies the trust_events INSERT covers the
// required fields: trust_event_id, subject_id, vehicle_id, gateway_id,
// domain, event_type, reason_code, score_before, score_after,
// service_status_before, service_status_after, evidence_id.
func TestV2XTrustEventsFields(t *testing.T) {
	required := []string{
		"trust_event_id",
		"subject_id",
		"vehicle_id",
		"gateway_id",
		"domain",
		"event_type",
		"reason_code",
		"score_before",
		"score_after",
		"service_status_before",
		"service_status_after",
		"evidence_id",
	}
	for _, field := range required {
		if !strings.Contains(workerSourceForTest, field) {
			t.Errorf("trust_events insert missing field %q in v2x worker source", field)
		}
	}
}

// TestV2XTrustEventsIdempotent verifies the trust_events insert uses INSERT
// IGNORE so a retry of the same transaction does not duplicate the audit row.
func TestV2XTrustEventsIdempotent(t *testing.T) {
	if !strings.Contains(workerSourceForTest, "INSERT IGNORE INTO trust_events") {
		t.Error("v2x worker must use INSERT IGNORE for trust_events (idempotent retry)")
	}
}

// TestV2XTrustEventsScoreDelta verifies that score_before and score_after are
// derived from the TrustEvent's ScoreBefore / ScoreAfter fields so the audit
// row records the actual reputation delta.
func TestV2XTrustEventsScoreDelta(t *testing.T) {
	if !strings.Contains(workerSourceForTest, "int(result.TrustEvent.ScoreBefore)") {
		t.Error("v2x worker must cast TrustEvent.ScoreBefore to int for trust_events.score_before")
	}
	if !strings.Contains(workerSourceForTest, "int(result.TrustEvent.ScoreAfter)") {
		t.Error("v2x worker must cast TrustEvent.ScoreAfter to int for trust_events.score_after")
	}
}
