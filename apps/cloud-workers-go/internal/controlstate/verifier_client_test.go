package controlstate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Hermetic unit tests for VerifierClient (no DB, no keri container): verifies
// the wire request/response contract and the fail-closed mapping of a rejected
// event (valid=false) into VerifierRejectedError with the reason code.

func postJSON(t *testing.T, status int, body interface{}) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}))
}

func TestVerifierClientVerifyValid(t *testing.T) {
	srv := postJSON(t, http.StatusOK, verifyResponse{
		Valid: true, AID: "EBv", Seq: 1, EventDigest: "EDIG",
		CurrentKeyDigest: "EK", NextCommitment: []string{},
		Status: "ACTIVE",
	})
	defer srv.Close()
	c := NewVerifierClient(srv.URL)
	got, err := c.VerifyEvent(context.Background(), ControlEvent{AID: "EBv", Event: map[string]interface{}{"t": "rot"}})
	if err != nil {
		t.Fatalf("VerifyEvent: %v", err)
	}
	if !got.Valid || got.Status != "ACTIVE" || got.Seq != 1 {
		t.Fatalf("unexpected valid response: %+v", got)
	}
}

func TestVerifierClientVerifyRejectedFailClosed(t *testing.T) {
	srv := postJSON(t, http.StatusBadRequest, verifyResponse{
		Valid: false, AID: "EBv", Reason: "CONTROL_FORKED", Detail: "same seq conflicting digest",
	})
	defer srv.Close()
	c := NewVerifierClient(srv.URL)
	_, err := c.VerifyEvent(context.Background(), ControlEvent{AID: "EBv", Event: map[string]interface{}{}})
	rej, ok := err.(*VerifierRejectedError)
	if !ok {
		t.Fatalf("expected VerifierRejectedError, got %T: %v", err, err)
	}
	if rej.Reason != "CONTROL_FORKED" {
		t.Fatalf("expected reason CONTROL_FORKED, got %q", rej.Reason)
	}
}

// A 500 returning a non-verify body is still fail-closed: the client treats a
// non-valid verdict as a rejection (it never fabricates a valid=true).
func TestVerifierClientVerifyServerErrorStillRejected(t *testing.T) {
	srv := postJSON(t, http.StatusInternalServerError, map[string]string{"error": "boom"})
	defer srv.Close()
	c := NewVerifierClient(srv.URL)
	_, err := c.VerifyEvent(context.Background(), ControlEvent{AID: "EBv", Event: map[string]interface{}{}})
	if err == nil {
		t.Fatalf("expected an error for a non-valid server response (fail-closed)")
	}
}


