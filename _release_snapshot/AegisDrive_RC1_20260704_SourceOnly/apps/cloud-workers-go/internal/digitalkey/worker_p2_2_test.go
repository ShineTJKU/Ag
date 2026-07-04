package digitalkey

import (
	"strings"
	"testing"
)

// ============================================================================
// P2-2: TrustEvents independent audit table — Digital Key domain
// ============================================================================

// TestDigitalKeyWorkerWritesTrustEventsOnRevoke verifies that processRevocation
// calls insertTrustEvent so the revocation is recorded in the trust_events
// audit table.
func TestDigitalKeyWorkerWritesTrustEventsOnRevoke(t *testing.T) {
	// The insertTrustEvent call must be inside processRevocation.
	idxRevoke := strings.Index(workerSourceForTest, "func (w *Worker) processRevocation")
	if idxRevoke < 0 {
		t.Fatal("processRevocation not found in digital key worker source")
	}
	body := workerSourceForTest[idxRevoke:]
	nextFunc := strings.Index(body[1:], "\nfunc ")
	if nextFunc >= 0 {
		body = body[:nextFunc+1]
	}
	if !strings.Contains(body, "w.insertTrustEvent(") {
		t.Error("processRevocation must call w.insertTrustEvent to audit the revocation")
	}
	if !strings.Contains(body, "key_expired") {
		t.Error("processRevocation must pass reason_code='key_expired' to insertTrustEvent")
	}
}

// TestDigitalKeyWorkerHasInsertTrustEvent verifies the insertTrustEvent helper
// exists and writes to the trust_events table with domain='DIGITAL_KEY'.
func TestDigitalKeyWorkerHasInsertTrustEvent(t *testing.T) {
	if !strings.Contains(workerSourceForTest, "func (w *Worker) insertTrustEvent(") {
		t.Error("digital key worker must define insertTrustEvent helper")
	}
	if !strings.Contains(workerSourceForTest, "INSERT IGNORE INTO trust_events") {
		t.Error("insertTrustEvent must use INSERT IGNORE INTO trust_events (idempotent)")
	}
	if !strings.Contains(workerSourceForTest, "'DIGITAL_KEY'") {
		t.Error("insertTrustEvent must set domain='DIGITAL_KEY'")
	}
}

// TestDigitalKeyTrustEventsFields verifies the trust_events INSERT covers the
// required fields for the digital key domain.
func TestDigitalKeyTrustEventsFields(t *testing.T) {
	idx := strings.Index(workerSourceForTest, "func (w *Worker) insertTrustEvent")
	if idx < 0 {
		t.Fatal("insertTrustEvent not found in source")
	}
	body := workerSourceForTest[idx:]
	nextFunc := strings.Index(body[1:], "\nfunc ")
	if nextFunc >= 0 {
		body = body[:nextFunc+1]
	}
	required := []string{
		"trust_event_id",
		"subject_id",
		"vehicle_id",
		"gateway_id",
		"domain",
		"event_type",
		"reason_code",
		"service_status_before",
		"service_status_after",
		"evidence_id",
	}
	for _, field := range required {
		if !strings.Contains(body, field) {
			t.Errorf("insertTrustEvent missing field %q", field)
		}
	}
}

// TestDigitalKeyTrustEventsIdempotent verifies INSERT IGNORE is used so a
// retry of the same revocation task does not duplicate the audit row.
func TestDigitalKeyTrustEventsIdempotent(t *testing.T) {
	if !strings.Contains(workerSourceForTest, "INSERT IGNORE INTO trust_events") {
		t.Error("digital key worker must use INSERT IGNORE for trust_events (idempotent retry)")
	}
}

// TestDigitalKeyTrustEventsServiceStatusTransition verifies the
// service_status_before/after reflect the ACTIVE -> REVOKED transition.
func TestDigitalKeyTrustEventsServiceStatusTransition(t *testing.T) {
	idx := strings.Index(workerSourceForTest, "func (w *Worker) insertTrustEvent")
	if idx < 0 {
		t.Fatal("insertTrustEvent not found in source")
	}
	body := workerSourceForTest[idx:]
	nextFunc := strings.Index(body[1:], "\nfunc ")
	if nextFunc >= 0 {
		body = body[:nextFunc+1]
	}
	if !strings.Contains(body, `"ACTIVE"`) {
		t.Error("insertTrustEvent must set service_status_before='ACTIVE'")
	}
	if !strings.Contains(body, `"REVOKED"`) {
		t.Error("insertTrustEvent must set service_status_after='REVOKED'")
	}
}
