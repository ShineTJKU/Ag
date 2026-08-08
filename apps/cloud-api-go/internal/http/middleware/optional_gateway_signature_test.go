package middleware

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	// Register the mysql driver so we can exercise the OptionalGatewaySignature
	// failure path (unreachable DB) without a live database.
	_ "github.com/go-sql-driver/mysql"
)

// FIX-V292-SEC-01 / NEW-GAP-D (A8 governance) — OptionalGatewaySignature
// hermetic behavior tests (no live DB).
//
// These assert the request-side routing decision of the optional
// proof-of-possession gate:
//   - NO signature headers  -> request passes through unauthenticated (the
//     downstream handler then decides how much to disclose).
//   - SOME signature header -> the MANDATORY GatewaySignature verification is
//     applied verbatim, so an incomplete/invalid signature is rejected 401
//     and never silently downgraded to a partial read.

func TestFIXV292SEC01_hasAnySignatureHeader(t *testing.T) {
	h := func(vals ...string) http.Header {
		hh := http.Header{}
		for i := 0; i+1 < len(vals); i += 2 {
			hh.Set(vals[i], vals[i+1])
		}
		return hh
	}
	cases := []struct {
		name   string
		header http.Header
		want   bool
	}{
		{"all-empty", h(), false},
		{"gateway-id-only", h(HeaderGatewayID, "GW-1"), true},
		{"signature-only", h(HeaderSignature, "abc"), true},
		{"timestamp-only", h(HeaderTimestamp, "1700000000"), true},
		{"full-vehicle-only", h(HeaderVehicleID, "VEH-1"), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/gateways/x/profile", nil)
			r.Header = tc.header
			if got := hasAnySignatureHeader(r); got != tc.want {
				t.Fatalf("hasAnySignatureHeader = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestFIXV292SEC01_Optional_NoHeadersPassesThrough verifies that a request
// carrying no signature headers is passed through unauthenticated: the next
// handler runs and no verified identity is placed in the context.
func TestFIXV292SEC01_Optional_NoHeadersPassesThrough(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if _, ok := VerifiedGatewayFromContext(r.Context()); ok {
			t.Fatal("no-headers request must NOT carry a verified gateway identity")
		}
		w.WriteHeader(http.StatusOK)
	})
	mw := OptionalGatewaySignature(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateways/x/profile", nil)
	rec := httptest.NewRecorder()
	mw(next).ServeHTTP(rec, req)

	if !called {
		t.Fatal("next handler was not invoked for a no-headers request")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

// TestFIXV292SEC01_Optional_PartialHeaderEnforcesMandatory verifies that the
// presence of ANY signature header triggers the full mandatory verification:
// an unreachable backend DB (nonce claim fails) yields HTTP 401 and the next
// handler must NOT run (fail-closed, never downgraded to a partial read).
func TestFIXV292SEC01_Optional_PartialHeaderEnforcesMandatory(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})
	db, err := sql.Open("mysql", "aegis_rm2_test:bad@tcp(127.0.0.1:1)/aegisdrive_rm2_test?parseTime=true")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()
	mw := OptionalGatewaySignature(db)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateways/P08-GW1/profile", nil)
	req.Header.Set(HeaderGatewayID, "P08-GW1") // partial signature set -> mandatory enforced
	rec := httptest.NewRecorder()
	mw(next).ServeHTTP(rec, req)

	if called {
		t.Fatal("next handler must NOT run when a partial signature is presented")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 (mandatory enforcement)", rec.Code)
	}
}
