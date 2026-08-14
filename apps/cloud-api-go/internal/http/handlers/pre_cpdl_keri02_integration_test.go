//go:build integration

// PRE-CPDL-KERI-02: V2ControlEventIngress authority-chain integration tests.
//
// Mounts the production /api/v2 group (JWT + identity:control boundary from
// TASK-01) against a FAKE keri-verifier HTTP endpoint and proves:
//
//   - the Cloud API handler NEVER writes control_events / control_states /
//     governance_subject_projection itself (no verified=1 fabrication)
//   - a verifier "valid" verdict is relayed as accepted
//   - a verifier "invalid" verdict fails closed with zero DB mutation
//   - a verifier that is unreachable fails closed (503, zero DB mutation)
//
// Real-DB integration tests are SERIAL (shared aegisdrive_rm2_test).
//
//   $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//   go test -p 1 -tags=integration -run TestV2KeriAuthority ./internal/http/handlers/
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

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

func keriDSN(t *testing.T) string {
	t.Helper()
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func keriToken(permissions ...string) string {
	claims := middleware.AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        "pre-cpdl-keri-" + time.Now().UTC().Format("150405.000000000"),
			Issuer:    "aegisdrive",
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		},
		Username:    "keri-operator",
		Permissions: permissions,
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString([]byte("pre-cpdl-keri-02-insecure-test-secret-0000000"))
	if err != nil {
		panic("mint jwt: " + err.Error())
	}
	return s
}

// buildKeriRouter mounts /api/v2 with the TASK-01 security boundary and the
// TASK-02 authority-relay handler, pointing at the given verifier URL.
func buildKeriRouter(t *testing.T, db *sql.DB, verifierURL string) http.Handler {
	t.Helper()
	h := &Handlers{
		DB:     db,
		Config: &config.Config{JWTSecret: "pre-cpdl-keri-02-insecure-test-secret-0000000", KeriVerifierURL: verifierURL},
	}
	r := chi.NewRouter()
	r.Route("/api/v2", func(r chi.Router) {
		r.Use(middleware.Auth(h.Config.JWTSecret))
		r.Route("/control", func(r chi.Router) {
			r.Post("/events", middleware.RequirePermission("identity:control")(http.HandlerFunc(h.V2ControlEventIngress)).ServeHTTP)
		})
	})
	return r
}

func keriReq(t *testing.T, h http.Handler, payload interface{}, token string) (int, map[string]interface{}) {
	t.Helper()
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/v2/control/events", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func keriCount(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM `" + table + "`").Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestV2KeriAuthority(t *testing.T) {
	db, err := sql.Open("mysql", keriDSN(t))
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	for _, tbl := range []string{"control_events", "control_states", "governance_subject_projection"} {
		if _, err := db.Exec("DELETE FROM `" + tbl + "`"); err != nil {
			t.Fatalf("clean %s: %v", tbl, err)
		}
	}

	payload := map[string]interface{}{
		"aid":   "AID-KERI-02",
		"event": json.RawMessage(`{"v":"KERI10JSON00011c_","t":"icp","d":"0xkeri02","i":"AID-KERI-02","s":"0"}`),
		"signatures": []map[string]interface{}{
			{"raw": "0xSIG", "index": 0},
		},
		"subject_id": "AID-KERI-02",
	}

	// legacyFlattened is the OLD R1-era body: flattened scalar fields with no
	// event/signatures. RM1 requires an explicit 400 + zero mutation.
	legacyFlattened := map[string]interface{}{
		"aid":              "AID-KERI-02",
		"sequence_number":  5,
		"event_digest":     "0xkeri02",
		"previous_event_digest": "0x000000",
		"ilk":              "rot",
		"keys":             []string{"0xAAA"},
		"key_digest":       "0xkid",
		"subject_id":       "AID-KERI-02",
	}

	t.Run("verifier valid verdict is relayed with COMPLETE envelope, handler writes NO derived state", func(t *testing.T) {
		vs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Transport contract: the relay must forward {aid, event,
			// signatures, receipts, subject_id} — the exact canonical envelope.
			var got canonical.KeriWireEnvelope
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Errorf("relay body is not canonical KeriWireEnvelope: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if len(got.Event) == 0 || len(got.Signatures) == 0 {
				t.Errorf("relay forwarded incomplete envelope (event=%d sigs=%d)", len(got.Event), len(got.Signatures))
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if got.AID != "AID-KERI-02" || got.SubjectID != "AID-KERI-02" {
				t.Errorf("relay envelope aid/subject mismatch: %+v", got)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"valid":true,"aid":"AID-KERI-02","seq":0,"status":"ACTIVE","verification_source":"go"}`))
		}))
		defer vs.Close()
		r := buildKeriRouter(t, db, vs.URL)
		code, resp := keriReq(t, r, payload, keriToken("identity:control"))
		if code != http.StatusOK {
			t.Fatalf("valid verdict = %d, want 200 (body=%v)", code, resp)
		}
		// The Cloud API must NOT have written anything.
		if n := keriCount(t, db, "control_events"); n != 0 {
			t.Fatalf("control_events rows = %d, want 0 (handler must not write derived state)", n)
		}
		if n := keriCount(t, db, "control_states"); n != 0 {
			t.Fatalf("control_states rows = %d, want 0", n)
		}
		if n := keriCount(t, db, "governance_subject_projection"); n != 0 {
			t.Fatalf("governance_subject_projection rows = %d, want 0", n)
		}
	})

	t.Run("legacy flattened body is rejected 400 KERI_EVENT_MATERIAL_REQUIRED with zero mutation", func(t *testing.T) {
		vs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"valid":true,"aid":"AID-KERI-02","seq":5,"status":"ACTIVE"}`))
		}))
		defer vs.Close()
		r := buildKeriRouter(t, db, vs.URL)
		code, resp := keriReq(t, r, legacyFlattened, keriToken("identity:control"))
		if code != http.StatusBadRequest {
			t.Fatalf("legacy flattened = %d, want 400 (body=%v)", code, resp)
		}
		if n := keriCount(t, db, "control_events"); n != 0 {
			t.Fatalf("control_events rows after legacy = %d, want 0", n)
		}
		if n := keriCount(t, db, "governance_subject_projection"); n != 0 {
			t.Fatalf("projection rows after legacy = %d, want 0", n)
		}
	})

	t.Run("subject_id different from aid is rejected 400 SUBJECT_AID_MISMATCH", func(t *testing.T) {
		vs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"valid":true,"aid":"AID-KERI-02","seq":0,"status":"ACTIVE"}`))
		}))
		defer vs.Close()
		r := buildKeriRouter(t, db, vs.URL)
		bad := map[string]interface{}{
			"aid":        "AID-KERI-02",
			"event":      json.RawMessage(`{"v":"KERI10JSON00011c_","t":"icp","d":"0xkeri02","i":"AID-KERI-02","s":"0"}`),
			"signatures": []map[string]interface{}{{"raw": "0xSIG", "index": 0}},
			"subject_id": "VEH-OTHER",
		}
		code, resp := keriReq(t, r, bad, keriToken("identity:control"))
		if code != http.StatusBadRequest {
			t.Fatalf("subject mismatch = %d, want 400 (body=%v)", code, resp)
		}
		if n := keriCount(t, db, "control_events"); n != 0 {
			t.Fatalf("control_events rows after mismatch = %d, want 0", n)
		}
	})

	t.Run("verifier invalid verdict fails closed with zero DB mutation", func(t *testing.T) {
		vs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"valid":false,"aid":"AID-KERI-02","reason":"AUTH_SIGNATURE_INVALID","detail":"bad signature"}`))
		}))
		defer vs.Close()
		r := buildKeriRouter(t, db, vs.URL)
		code, resp := keriReq(t, r, payload, keriToken("identity:control"))
		if code != http.StatusBadRequest {
			t.Fatalf("invalid verdict = %d, want 400 (body=%v)", code, resp)
		}
		if n := keriCount(t, db, "control_events"); n != 0 {
			t.Fatalf("control_events rows after invalid = %d, want 0", n)
		}
		if n := keriCount(t, db, "governance_subject_projection"); n != 0 {
			t.Fatalf("projection rows after invalid = %d, want 0", n)
		}
	})

	t.Run("unreachable verifier fails closed 503 with zero DB mutation", func(t *testing.T) {
		r := buildKeriRouter(t, db, "http://127.0.0.1:1") // closed port
		code, resp := keriReq(t, r, payload, keriToken("identity:control"))
		if code != http.StatusServiceUnavailable {
			t.Fatalf("unreachable verifier = %d, want 503 (body=%v)", code, resp)
		}
		if n := keriCount(t, db, "control_events"); n != 0 {
			t.Fatalf("control_events rows after unreachable = %d, want 0", n)
		}
		if n := keriCount(t, db, "governance_subject_projection"); n != 0 {
			t.Fatalf("projection rows after unreachable = %d, want 0", n)
		}
	})
}
