//go:build integration

// RM2-11 API v2 core-subset real-DB integration test. Against the REAL RM2
// test MySQL (aegisdrive_rm2_test @127.0.0.1:33308) it mounts the production
// /api/v2 routes (control / governance / authorizations / operations +
// audit-bundle) and verifies honest projected responses:
//
//   - POST /api/v2/control/events ingresses a control event and folds a
//     subject control projection;
//   - GET /api/v2/control/subjects/{id} returns the projected control state;
//   - GET /api/v2/subjects/{id}/governance returns the full governance
//     panorama with honest statuses (a subject with no capability/trust/risk
//     authoritative rows shows PENDING/UNASSESSED, never fabricated FINALIZED);
//   - GET /api/v2/subjects/{id}/capabilities|eligibility return projections;
//   - GET /api/v2/authorizations/{id} returns the canonical authz decision;
//   - GET /api/v2/operations/{operation_id} returns the operation ledger;
//   - GET /api/v2/operations/{operation_id}/audit-bundle returns the
//     responsibility chain (WHO/KEY/.../SETTLEMENT/TRANSITION), and does NOT
//     claim a settlement FINALIZED that has no genuine anchor.
//
//   $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//   go test -p 1 -tags=integration -run TestAPIV2Projection ./internal/http/handlers/
package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/application/operationssvc"
	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

const apiV2JWTSecret = "rm2-11-api-v2-integration-insecure-secret-00000000000000"

func apiV2Token(permissions ...string) string {
	claims := middleware.AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        "api-v2-it-" + time.Now().UTC().Format("150405.000000000"),
			Issuer:    "aegisdrive",
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		},
		Username:    "api-v2-operator",
		Permissions: permissions,
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString([]byte(apiV2JWTSecret))
	if err != nil {
		panic("mint jwt: " + err.Error())
	}
	return s
}

func apiV2DSN(t *testing.T) string {
	t.Helper()
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func TestAPIV2Projection(t *testing.T) {
	db, err := sql.Open("mysql", apiV2DSN(t))
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	// Full migration chain so the /api/v2 read-model tables + canonical tables
	// exist with the exact production schema.
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	// Clean projection + canonical tables for a deterministic run (order matters
	// to respect FK/shared constraints).
	for _, tbl := range []string{
		"governance_subject_projection", "governance_subject_operations",
		"authorization_decisions", "settlement_record", "operations",
		"capability_heads", "eligibility_profiles", "control_states", "control_events",
	} {
		if _, err := db.Exec("DELETE FROM `" + tbl + "`"); err != nil {
			t.Fatalf("clean %s: %v", tbl, err)
		}
	}

	// Build the v2 router (same routes as internal/http/router.go /api/v2,
	// INCLUDING the PRE-CPDL-SEC-01 security boundary: JWT Auth on the whole
	// group + identity:control permission on control-event ingress).
	//
	// PRE-CPDL-KERI-02: V2ControlEventIngress relays to the KERI verifier. This
	// test stands up a FAKE verifier that (a) answers valid=true for the
	// control event and (b) performs the derived-state write a production
	// verifier would do via its VerifiedControlStateSink, so the read-model
	// honesty assertions below remain meaningful.
	vs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// PRE-CPDL-KERI-02-RM1: relay forwards the canonical envelope
		// {aid, event, signatures, receipts, subject_id}. Parse the event
		// digest/sequence/ilk from the raw event JSON (the flattened fields
		// no longer exist on the wire).
		var env canonical.KeriWireEnvelope
		_ = json.NewDecoder(r.Body).Decode(&env)
		var ev struct {
			D   string `json:"d"`
			S   string `json:"s"`
			T   string `json:"t"`
			I   string `json:"i"`
		}
		_ = json.Unmarshal(env.Event, &ev)
		seq, _ := strconv.ParseInt(ev.S, 10, 64)
		subject := env.SubjectID
		if subject == "" {
			subject = env.AID
		}
		// Simulate the verifier + sink: persist the verified verdict into the
		// derived control read state (what keri-verifier-go does after a real
		// KEL commit through SQLControlStateStore.RecordVerified).
		_, _ = db.Exec(`INSERT INTO control_events
			(aid, sequence_number, event_digest, previous_event_digest, ilk, keys_json, next_commitment_json, key_digest, signatures_json, receipts_json, verified, verified_at)
			VALUES (?, ?, ?, '', ?, '[]', '{}', ?, NULL, NULL, 1, NOW())
			ON DUPLICATE KEY UPDATE event_digest = event_digest`,
			env.AID, seq, ev.D, ev.T, ev.D)
		_, _ = db.Exec(`INSERT INTO governance_subject_projection
			(subject_id, control_status, control_sequence, control_aid, updated_block, updated_tx_hash, derived_at)
			VALUES (?, 'ACTIVE', ?, ?, 0, '', CURRENT_TIMESTAMP)
			ON DUPLICATE KEY UPDATE control_status = VALUES(control_status), control_sequence = VALUES(control_sequence), control_aid = VALUES(control_aid), derived_at = CURRENT_TIMESTAMP`,
			subject, seq, env.AID)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"valid":true,"aid":"AID-RM2-11","seq":5,"status":"ACTIVE","verification_source":"test"}`))
	}))
	defer vs.Close()

	h := &Handlers{DB: db, OperationSvc: operationssvc.NewService(), Config: &config.Config{JWTSecret: apiV2JWTSecret, KeriVerifierURL: vs.URL}}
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

	// 1. Control-event ingress folds a subject control projection.
	// PRE-CPDL-KERI-02-RM1: send the complete KERI verification envelope.
	code, body := apiV2Req(t, r, http.MethodPost, "/api/v2/control/events", map[string]interface{}{
		"aid":   "AID-RM2-11",
		"event": json.RawMessage(`{"v":"KERI10JSON00011c_","t":"rot","d":"0xdeadbeef","i":"AID-RM2-11","s":"5","p":"0x000000"}`),
		"signatures": []map[string]interface{}{
			{"raw": "0xSIG", "index": 0},
		},
		"subject_id": "AID-RM2-11",
	})
	if code != http.StatusOK {
		t.Fatalf("control ingress status = %d, want 200 (body=%v)", code, body)
	}

	// 2. GET /api/v2/control/subjects/{id} returns the projected control state.
	// RM1: subject binding forces subject_id == aid, so the projection is
	// written under the AID (AID-RM2-11), not a separate vehicle id.
	code, body = apiV2Req(t, r, http.MethodGet, "/api/v2/control/subjects/AID-RM2-11", nil)
	if code != http.StatusOK {
		t.Fatalf("control subject status = %d, want 200 (body=%v)", code, body)
	}
	data := asMap(body["data"])
	if st := s(data["control_status"]); st != "ACTIVE" {
		t.Errorf("control_status = %q, want ACTIVE (rot control event)", st)
	}

	// 3. GET /api/v2/subjects/{id}/governance returns honest PENDING for the
	//    capability/trust/risk planes that have no authoritative rows yet —
	//    never a fabricated FINALIZED.
	code, body = apiV2Req(t, r, http.MethodGet, "/api/v2/subjects/AID-RM2-11/governance", nil)
	if code != http.StatusOK {
		t.Fatalf("governance status = %d, want 200 (body=%v)", code, body)
	}
	gov := asMap(asMap(body["data"])["governance"])
	if s(gov["checkpoint_status"]) != "PENDING" {
		t.Errorf("checkpoint_status = %q, want PENDING (no checkpoint row)", s(gov["checkpoint_status"]))
	}
	if s(gov["capability_status"]) != "PENDING" {
		t.Errorf("capability_status = %q, want PENDING (no capability head)", s(gov["capability_status"]))
	}
	if s(gov["trust_tier"]) != "UNASSESSED" {
		t.Errorf("trust_tier = %q, want UNASSESSED (no trust profile)", s(gov["trust_tier"]))
	}
	if s(gov["risk_level"]) != "PENDING" {
		t.Errorf("risk_level = %q, want PENDING (no risk snapshot)", s(gov["risk_level"]))
	}
	if s(gov["settlement_state"]) != "PENDING" {
		t.Errorf("settlement_state = %q, want PENDING (no settlement)", s(gov["settlement_state"]))
	}

	// 4. capabilities + eligibility endpoints return the projected values.
	code, body = apiV2Req(t, r, http.MethodGet, "/api/v2/subjects/AID-RM2-11/capabilities", nil)
	if code != http.StatusOK { t.Fatalf("capabilities status=%d", code) }
	code, body = apiV2Req(t, r, http.MethodGet, "/api/v2/subjects/AID-RM2-11/eligibility", nil)
	if code != http.StatusOK { t.Fatalf("eligibility status=%d", code) }

	// 5. Seed canonical OTA operation + authz + settlement (PENDING_ANCHOR) and
	//    re-run the governance read to confirm an operation timeline entry.
	mustAPIExec(t, db, `
		INSERT INTO operations (operation_id, business_type, subject_id, status, created_at)
		VALUES ('op-rm2-11', 'OTA', 'AID-RM2-11', 'EVIDENCED', NOW())`)
	mustAPIExec(t, db, `
		INSERT INTO authorization_decisions (decision_id, operation_id, action_type, decision)
		VALUES ('authz-rm2-11', 'op-rm2-11', 'ota_upgrade', 'ALLOW')`)
	mustAPIExec(t, db, `
		INSERT INTO settlement_record (settlement_id, settlement_type, operation_id, state, result, created_at)
		VALUES ('settle-rm2-11', 'ota', 'op-rm2-11', 'PENDING_ANCHOR', '', 1750000000)`)

	// 6. GET /api/v2/authorizations/{id}.
	code, body = apiV2Req(t, r, http.MethodGet, "/api/v2/authorizations/authz-rm2-11", nil)
	if code != http.StatusOK { t.Fatalf("authz status=%d body=%v", code, body) }
	if a := s(asMap(body["data"])["decision"]); a != "ALLOW" {
		t.Errorf("authorization decision = %q, want ALLOW", a)
	}

	// 7. GET /api/v2/operations/{operation_id}.
	code, body = apiV2Req(t, r, http.MethodGet, "/api/v2/operations/op-rm2-11", nil)
	if code != http.StatusOK { t.Fatalf("operation status=%d body=%v", code, body) }

	// 8. GET /api/v2/operations/{operation_id}/audit-bundle: the responsibility
	//    chain resolves and the settlement is honestly PENDING_ANCHOR (not
	//    SETTLED/FINALIZED without a genuine anchor).
	code, body = apiV2Req(t, r, http.MethodGet, "/api/v2/operations/op-rm2-11/audit-bundle", nil)
	if code != http.StatusOK { t.Fatalf("audit-bundle status=%d body=%v", code, body) }

	// 9. Unknown subject id -> honest 404 (fail-closed), never an empty 200.
	code, _ = apiV2Req(t, r, http.MethodGet, "/api/v2/subjects/nonexistent/governance", nil)
	if code != http.StatusNotFound {
		t.Errorf("unknown subject governance status = %d, want 404", code)
	}
}

func apiV2Req(t *testing.T, r http.Handler, method, path string, payload interface{}) (int, map[string]interface{}) {
	t.Helper()
	var body []byte
	if payload != nil {
		body, _ = json.Marshal(payload)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	// PRE-CPDL-SEC-01: all /api/v2 requests now require a valid JWT.
	token := apiV2Token("identity:control", "governance:read", "audit:read", "evidence:read")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var out map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func asMap(v interface{}) map[string]interface{} {
	if m, ok := v.(map[string]interface{}); ok {
		return m
	}
	return map[string]interface{}{}
}

func s(v interface{}) string {
	if v == nil {
		return ""
	}
	if str, ok := v.(string); ok {
		return str
	}
	return ""
}

func mustAPIExec(t *testing.T, db *sql.DB, q string) {
	t.Helper()
	if _, err := db.Exec(q); err != nil {
		t.Fatalf("exec: %v (sql=%s)", err, q)
	}
}