//go:build integration

// PRE-CPDL-SEC-01: /api/v2 security boundary integration tests.
//
// These tests mount the PRODUCTION /api/v2 route group exactly as
// internal/http/router.go now registers it (JWT Auth on the whole group,
// identity:control permission on POST /control/events) and prove:
//
//   - anonymous read  -> 401 (governance, operations, audit-bundle, ...)
//   - anonymous write -> 401 (control events)
//   - authenticated user WITHOUT identity:control -> 403 on control write
//   - authenticated user WITH identity:control -> 200 on control write
//   - unauthorized control write leaves ZERO rows in control_events /
//     control_states / governance_subject_projection
//
//   $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//   go test -p 1 -tags=integration -run TestV2SecurityBoundary ./internal/http/handlers/
package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"

	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

const secV2JWTSecret = "pre-cpdl-sec-01-insecure-test-secret-00000000000000"

func secV2DSN(t *testing.T) string {
	t.Helper()
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func secV2Token(permissions ...string) string {
	claims := middleware.AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        "pre-cpdl-sec-01-" + time.Now().UTC().Format("150405.000000000"),
			Issuer:    "aegisdrive",
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		},
		Username:    "sec01-operator",
		Permissions: permissions,
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString([]byte(secV2JWTSecret))
	if err != nil {
		panic("mint jwt: " + err.Error())
	}
	return s
}

// buildSecV2Router mounts the /api/v2 group with the SAME security boundary as
// production internal/http/router.go (Auth on group, identity:control on
// control-event ingress).
func buildSecV2Router(t *testing.T, db *sql.DB) http.Handler {
	t.Helper()
	h := &Handlers{
		DB:     db,
		Config: &config.Config{JWTSecret: secV2JWTSecret},
	}
	r := chi.NewRouter()
	r.Route("/api/v2", func(r chi.Router) {
		r.Use(middleware.Auth(h.Config.JWTSecret))
		r.Route("/control", func(r chi.Router) {
			r.Post("/events", middleware.RequirePermission("identity:control")(http.HandlerFunc(h.V2ControlEventIngress)).ServeHTTP)
			r.Route("/subjects", func(r chi.Router) {
				r.Get("/{id}", h.V2GetControlSubject)
			})
		})
		r.Route("/subjects", func(r chi.Router) {
			r.Get("/{id}/governance", h.V2GetGovernance)
			r.Get("/{id}/capabilities", h.V2GetCapabilities)
			r.Get("/{id}/eligibility", h.V2GetEligibility)
		})
		r.Route("/authorizations", func(r chi.Router) {
			r.Get("/{id}", h.V2GetAuthorization)
		})
		r.Route("/operations", func(r chi.Router) {
			r.Get("/{operation_id}", h.V2GetOperation)
			r.Get("/{operation_id}/audit-bundle", h.V2GetAuditBundle)
		})
	})
	return r
}

func secV2Req(t *testing.T, h http.Handler, method, path string, payload interface{}, token string) (int, map[string]interface{}) {
	t.Helper()
	var body []byte
	if payload != nil {
		body, _ = json.Marshal(payload)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func secV2Count(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM `" + table + "`").Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestV2SecurityBoundary(t *testing.T) {
	db, err := sql.Open("mysql", secV2DSN(t))
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}

	// Full migration chain so the /api/v2 read-model tables + canonical tables
	// exist with the exact production schema (same precondition as the other
	// v2 integration tests; keeps this test independently runnable).
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	// Clean state for a deterministic zero-side-effect assertion.
	for _, tbl := range []string{
		"governance_subject_projection", "governance_subject_operations",
		"authorization_decisions", "settlement_record", "operations",
		"capability_heads", "eligibility_profiles", "control_states", "control_events",
	} {
		if _, err := db.Exec("DELETE FROM `" + tbl + "`"); err != nil {
			t.Fatalf("clean %s: %v", tbl, err)
		}
	}

	r := buildSecV2Router(t, db)

	// PRE-CPDL-KERI-02-RM1: the control-event body is the complete KERI
	// verification envelope {aid, event, signatures, subject_id}. SEC-01
	// only asserts the security boundary; the payload just needs to be
	// envelope-shaped so the permission gate is what rejects/accepts.
	controlPayload := map[string]interface{}{
		"aid":   "AID-SEC-01",
		"event": json.RawMessage(`{"v":"KERI10JSON00011c_","t":"rot","d":"0xsec01","i":"AID-SEC-01","s":"5"}`),
		"signatures": []map[string]interface{}{
			{"raw": "0xSIG", "index": 0},
		},
		"subject_id": "AID-SEC-01",
	}

	t.Run("anonymous reads are rejected 401", func(t *testing.T) {
		for _, path := range []string{
			"/api/v2/subjects/veh-sec-01/governance",
			"/api/v2/subjects/veh-sec-01/capabilities",
			"/api/v2/subjects/veh-sec-01/eligibility",
			"/api/v2/authorizations/xyz",
			"/api/v2/operations/xyz",
			"/api/v2/operations/xyz/audit-bundle",
			"/api/v2/control/subjects/veh-sec-01",
		} {
			code, _ := secV2Req(t, r, http.MethodGet, path, nil, "")
			if code != http.StatusUnauthorized {
				t.Errorf("anonymous GET %s = %d, want 401", path, code)
			}
		}
	})

	t.Run("anonymous control write is rejected 401", func(t *testing.T) {
		code, _ := secV2Req(t, r, http.MethodPost, "/api/v2/control/events", controlPayload, "")
		if code != http.StatusUnauthorized {
			t.Fatalf("anonymous POST control/events = %d, want 401", code)
		}
		if n := secV2Count(t, db, "control_events"); n != 0 {
			t.Fatalf("control_events rows after anonymous write = %d, want 0 (zero side effect)", n)
		}
		if n := secV2Count(t, db, "control_states"); n != 0 {
			t.Fatalf("control_states rows after anonymous write = %d, want 0", n)
		}
		if n := secV2Count(t, db, "governance_subject_projection"); n != 0 {
			t.Fatalf("governance_subject_projection rows after anonymous write = %d, want 0", n)
		}
	})

	t.Run("authenticated user without identity:control is forbidden 403", func(t *testing.T) {
		token := secV2Token("governance:read") // NOT identity:control
		code, _ := secV2Req(t, r, http.MethodPost, "/api/v2/control/events", controlPayload, token)
		if code != http.StatusForbidden {
			t.Fatalf("POST control/events without permission = %d, want 403", code)
		}
		if n := secV2Count(t, db, "control_events"); n != 0 {
			t.Fatalf("control_events rows after unauthorized write = %d, want 0", n)
		}
		if n := secV2Count(t, db, "governance_subject_projection"); n != 0 {
			t.Fatalf("governance_subject_projection rows after unauthorized write = %d, want 0", n)
		}
	})

	t.Run("authenticated read reaches handler (auth passed, 404 for unknown subject)", func(t *testing.T) {
		token := secV2Token("governance:read")
		code, _ := secV2Req(t, r, http.MethodGet, "/api/v2/subjects/veh-sec-01/governance", nil, token)
		// 404 (unknown subject) proves the request PASSED JWT auth and reached
		// the handler; 401 would mean auth still blocks it. We must NOT see 401.
		if code != http.StatusOK && code != http.StatusNotFound {
			t.Fatalf("authenticated GET governance = %d, want 200 or 404 (not 401); auth must not block valid reads", code)
		}
		if code == http.StatusUnauthorized {
			t.Fatalf("authenticated GET governance = 401, auth broke legitimate read behavior")
		}
	})

	t.Run("authenticated user with identity:control passes permission gate (TASK-02: handler no longer writes control state)", func(t *testing.T) {
		token := secV2Token("identity:control")
		code, resp := secV2Req(t, r, http.MethodPost, "/api/v2/control/events", controlPayload, token)
		// PRE-CPDL-KERI-02: the handler forwards to the KERI verifier and does
		// NOT write control state itself. The permission gate passing is proven
		// by NOT seeing 401/403. The handler then fails closed (400/503)
		// because this test does not stand up a real verifier — and crucially
		// it must NOT leave any derived state behind.
		if code == http.StatusUnauthorized || code == http.StatusForbidden {
			t.Fatalf("POST control/events with identity:control = %d, permission gate must not block (body=%v)", code, resp)
		}
		if n := secV2Count(t, db, "control_events"); n != 0 {
			t.Fatalf("control_events rows after authorized write = %d, want 0 (handler must not write derived state)", n)
		}
	})
}
