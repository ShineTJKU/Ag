package projectioningest

import (
	"context"
	"encoding/json"
	"log"
	"net/http/httptest"
	"strings"
	"testing"

	"aegisdrive/cloud-workers-go/internal/projection"
)

// stubQueryProjector returns a fixed derived state for known subjects.
type stubQueryProjector struct {
	state map[string]interface{}
	err   error
}

func (s *stubQueryProjector) Project(context.Context, projection.ChainEvent) (bool, error) {
	return true, nil
}

func (s *stubQueryProjector) ReadDerivedState(context.Context, projection.Domain, string) (map[string]interface{}, error) {
	return s.state, s.err
}

// TestQueryServer_ReturnsDerivedState: the query server is a production caller
// of ReadDerivedState and returns its JSON result for a valid subject.
func TestQueryServer_ReturnsDerivedState(t *testing.T) {
	srv := NewQueryServer(&stubQueryProjector{state: map[string]interface{}{"status": "KERI_VERIFIED"}},
		"127.0.0.1:0", log.New(&strings.Builder{}, "", 0))
	req := httptest.NewRequest("GET", "/projection/state?domain=foundation&subject=did%3Akeri%3AEKdr...fa1", nil)
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("status=%d want 200 body=%s", w.Code, w.Body.String())
	}
	var out map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	st, ok := out["state"].(map[string]interface{})
	if !ok {
		t.Fatalf("state not object: %v", out["state"])
	}
	if st["status"] != "KERI_VERIFIED" {
		t.Fatalf("status=%v want KERI_VERIFIED", st["status"])
	}
}

// TestQueryServer_NoStateReturnsNull: a subject with no derived state yet must
// return 200 with {"state": null} (nil, nil from ReadDerivedState), not an error.
func TestQueryServer_NoStateReturnsNull(t *testing.T) {
	srv := NewQueryServer(&stubQueryProjector{state: nil}, "127.0.0.1:0", log.New(&strings.Builder{}, "", 0))
	req := httptest.NewRequest("GET", "/projection/state?domain=v2x&subject=veh-000", nil)
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("status=%d want 200", w.Code)
	}
	var out map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	if out["state"] != nil {
		t.Fatalf("state=%v want null", out["state"])
	}
}

// TestQueryServer_BadParams: missing subject or unknown domain -> 400.
func TestQueryServer_BadParams(t *testing.T) {
	srv := NewQueryServer(&stubQueryProjector{state: nil}, "127.0.0.1:0", log.New(&strings.Builder{}, "", 0))

	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/projection/state?domain=foundation", nil))
	if w.Code != 400 {
		t.Fatalf("missing subject status=%d want 400", w.Code)
	}

	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/projection/state?domain=bogus&subject=s", nil))
	if w.Code != 400 {
		t.Fatalf("unknown domain status=%d want 400", w.Code)
	}
}

// TestQueryServer_ProjectError -> 500.
func TestQueryServer_ProjectError(t *testing.T) {
	srv := NewQueryServer(&stubQueryProjector{err: context.DeadlineExceeded},
		"127.0.0.1:0", log.New(&strings.Builder{}, "", 0))
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/projection/state?domain=evidence&subject=b-1", nil))
	if w.Code != 500 {
		t.Fatalf("err status=%d want 500", w.Code)
	}
}
