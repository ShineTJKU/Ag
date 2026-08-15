package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"aegisdrive/cloud-api-go/internal/application/evidencesvc"
)

// TestPostEvidenceEventRejectsCallerSuppliedField verifies BINDING CARD-02
// STRICT at the HTTP boundary: a request that supplies a canonical field
// (seq/hash/anchor_status/evidence_id) is rejected (400 VALIDATION_ERROR)
// before any DB write.
func TestPostEvidenceEventRejectsCallerSuppliedField(t *testing.T) {
	h := &Handlers{EvidenceService: evidencesvc.NewEvidenceService()}
	body := `{"event_type":"OTA_EVENT","data":"{}","seq":7}`
	req := httptest.NewRequest(http.MethodPost, "/evidence/events", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.PostEvidenceEvent(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"VALIDATION_ERROR"`) {
		t.Fatalf("expected VALIDATION_ERROR, body=%s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "seq") {
		t.Fatalf("expected seq in message, body=%s", rec.Body.String())
	}
}

func TestPostEvidenceEventRejectsSuppliedAnchorStatus(t *testing.T) {
	h := &Handlers{EvidenceService: evidencesvc.NewEvidenceService()}
	body := `{"event_type":"OTA_EVENT","data":"{}","anchor_status":"ANCHORED"}`
	req := httptest.NewRequest(http.MethodPost, "/evidence/events", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.PostEvidenceEvent(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "anchor_status") {
		t.Fatalf("expected anchor_status in message, body=%s", rec.Body.String())
	}
}
