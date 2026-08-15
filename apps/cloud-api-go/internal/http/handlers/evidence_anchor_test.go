package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestAnchorEvidenceFailClosed verifies the BINDING CARD-01 enforcement:
// the legacy synchronous anchor path must fail closed (410 Gone) and must
// never send a raw transaction or write anchor state from the handler.
func TestAnchorEvidenceFailClosed(t *testing.T) {
	h := &Handlers{}
	req := httptest.NewRequest(http.MethodPost, "/evidence/anchor", strings.NewReader(`{"evidence_id":"ev-1"}`))
	rec := httptest.NewRecorder()
	h.AnchorEvidence(rec, req)
	if rec.Code != http.StatusGone {
		t.Fatalf("expected 410 Gone, got %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"code":"ANCHORING_MOVED_TO_WORKER"`) {
		t.Fatalf("expected ANCHORING_MOVED_TO_WORKER code, body=%s", body)
	}
	if !strings.Contains(body, `"success":false`) {
		t.Fatalf("expected success=false, body=%s", body)
	}
}

func TestAnchorEvidenceRejectsEmptyID(t *testing.T) {
	h := &Handlers{}
	req := httptest.NewRequest(http.MethodPost, "/evidence/anchor", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	h.AnchorEvidence(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
