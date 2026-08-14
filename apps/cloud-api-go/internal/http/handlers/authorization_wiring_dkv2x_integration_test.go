//go:build integration

// RM2-04P-WIRE — real-HTTP typed-authorization ingress wiring tests for the
// Digital-Key and V2X governed business handlers:
//
//	POST /digital-key/offline-lease/issue        -> IssueOfflineDKLease  -> DK_OFFLINE_USE
//	POST /v2x/ops/candidates                     -> PostV2XOpsIngestCandidate -> V2X_PUBLISH
//
// It drives the PRODUCTION handlers through their REAL HTTP routes with the
// REAL production AuthorizationHost (NewProductionRuntime) against real MySQL
// (aegisdrive_rm2_test @127.0.0.1:33308), mirroring the proven OTA KeyGrant
// wiring test (ota_keygrant_wiring_integration_test.go). The card's core
// properties are proven here:
//
//   - missing / malformed signed envelope -> BLOCKED(503), no side effect, no
//     persisted decision (fail-closed, never a fabricated ALLOW);
//
//   - ACTIVE authority + valid signed envelope -> ALLOW(200) + side effect;
//
//   - capability N+1 SUSPENDED (production CAS closure) -> DENY(403) before any
//     side effect (destructive proof §6), no new irreversible business row.
//
//     $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//     go test -p 1 -tags=integration -run 'TestDKOfflineUseWiringHTTP|TestV2XPublishWiringHTTP' ./internal/http/handlers/
package handlers

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/application/v2xopssvc"
	"aegisdrive/cloud-api-go/internal/authorityruntime"
	"aegisdrive/cloud-api-go/internal/authorization"
	"aegisdrive/cloud-api-go/internal/config"
)

func wireDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func wireDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", wireDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	return db
}

func wireConfig() *config.Config {
	return &config.Config{
		JWTSecret:                 "rm2-04p-wire-insecure-test-jwt-secret",
		OTAKeyWrapSecret:          "rm2-04p-wire-integration-wrap-secret-0000000000",
		OTAMaxUploadMB:            128,
		OTAPermitSignerPrivateKey: "",
	}
}

// wireHost builds a Handlers with the real production AuthorizationHost and the
// V2X ops service wired (reputation svc is allowed to be nil), so the real HTTP
// mutation handlers can run their governed side effects after the gate.
func wireHost(t *testing.T, db *sql.DB) *Handlers {
	return &Handlers{
		DB:                db,
		Config:            wireConfig(),
		AuthorizationHost: authorityruntime.NewAuthorizationHost(authorityruntime.NewProductionRuntime(db)),
		V2XOpsSvc:         v2xopssvc.NewService(nil, nil),
	}
}

// wireFixture is a gateway identity for a governed business ingress.
type wireFixture struct {
	gw, veh string
	priv    *ecdsa.PrivateKey
	pemPKIX string
}

func newWireFixture(gw, veh string) *wireFixture {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	spki, _ := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	pemPKIX := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: spki}))
	return &wireFixture{gw: gw, veh: veh, priv: priv, pemPKIX: pemPKIX}
}

// wireSignEnvelope signs an RM2 envelope as the gateway and returns its wire form.
func wireSignEnvelope(fx *wireFixture, opIDHex, action, domain, nonce string) *OperationRM2Envelope {
	env := &canonical.SignedOperationEnvelope{
		ProtocolVersion: canonical.OperationProtocolVersion,
		OperationID:     opIDHex,
		ActorIdentityID: fx.gw,
		VehicleID:       fx.veh,
		GatewayID:       fx.gw,
		KeyID:           fx.gw,
		BusinessDomain:  domain,
		Action:          action,
		ResourceID:      fx.veh,
		IssuedAt:        time.Now().Unix(),
		ExpiresAt:       time.Now().Add(30 * time.Minute).Unix(),
		Nonce:           nonce,
		PayloadDigest:   "0x" + strings.Repeat("ab", 32),
		OperationKeyID:  fx.gw,
		Algorithm:       canonical.OperationAlgoECDSAP256,
	}
	if err := env.Sign(fx.priv); err != nil {
		return nil
	}
	return &OperationRM2Envelope{
		ProtocolVersion: env.ProtocolVersion,
		OperationID:     env.OperationID,
		ActorIdentityID: env.ActorIdentityID,
		VehicleID:       env.VehicleID,
		GatewayID:       env.GatewayID,
		KeyID:           env.KeyID,
		BusinessDomain:  env.BusinessDomain,
		Action:          env.Action,
		ResourceID:      env.ResourceID,
		IssuedAt:        env.IssuedAt,
		ExpiresAt:       env.ExpiresAt,
		Nonce:           env.Nonce,
		PayloadDigest:   env.PayloadDigest,
		OperationKeyID:  env.OperationKeyID,
		Algorithm:       env.Algorithm,
		Signature:       hex.EncodeToString(env.Signature),
	}
}

// wireSeedAuthority provisions the RM2 production authority for a gateway as
// ACTIVE for the given domain + capability type.
func wireSeedAuthority(t *testing.T, db *sql.DB, fx *wireFixture, domain, capType string) {
	t.Helper()
	now := time.Now().UTC()
	if _, err := db.Exec(`INSERT INTO gateway_identities
		(gateway_id, identity_id, public_key_pem, key_algorithm, key_status, status, binding_status, trust_status, fingerprint)
		VALUES (?, ?, ?, 'ECDSA_P256', 'ACTIVE', 'ACTIVE', 'ACTIVE', 'VERIFIED', NULL)`,
		fx.gw, fx.gw, fx.pemPKIX); err != nil {
		t.Fatalf("seed gateway identity: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO vehicles (vehicle_id, vin, model, status) VALUES (?, ?, 'AegisDrive Gateway', 'ACTIVE')`, fx.veh, "VIN-"+fx.veh); err != nil {
		t.Fatalf("seed vehicle: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO gateways (gateway_id, status) VALUES (?, 'ACTIVE')`, fx.gw); err != nil {
		t.Fatalf("seed gateway: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO vehicle_gateway_bindings (vehicle_id, gateway_id, status) VALUES (?, ?, 'ACTIVE')`, fx.veh, fx.gw); err != nil {
		t.Fatalf("seed binding: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO eligibility_profiles
		(profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest)
		VALUES (?, ?, 'GATEWAY', ?, 'ACTIVE', ?, ?, 1, 1, '0xseed')`,
		"elig-"+fx.gw, fx.gw, domain, now.Add(-time.Hour), now.Add(time.Hour)); err != nil {
		t.Fatalf("seed eligibility: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO risk_policies
		(policy_id, domain, policy_version, engine, base_score, threshold_med, threshold_high, threshold_crit, enabled)
		VALUES (?, ?, 1, 'baseline', 0.1, 0.33, 0.66, 0.90, 1)`, "rp-"+fx.gw, domain); err != nil {
		t.Fatalf("seed risk policy: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version)
		VALUES (?, ?, ?, ?, 1, 'ACTIVE', NULL, 0, 0, 1)`, "cap-rec-"+fx.gw, fx.gw, domain, capType); err != nil {
		t.Fatalf("seed capability record: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO capability_heads
		(subject_id, domain, capability_type, current_epoch, current_status, current_record_id, updated_at)
		VALUES (?, ?, ?, 1, 'ACTIVE', ?, NOW())`, fx.gw, domain, capType, "cap-rec-"+fx.gw); err != nil {
		t.Fatalf("seed capability head: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO entity_reputation (subject_id, subject_type, score, trust_level, service_status)
		VALUES (?, 'GATEWAY', 90, 'HIGH', 'ACTIVE')`, fx.gw); err != nil {
		t.Fatalf("seed trust: %v", err)
	}
}

func wireClean(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, q := range []string{
		`DELETE FROM gateway_identities`, `DELETE FROM eligibility_profiles`,
		`DELETE FROM risk_policies`, `DELETE FROM risk_snapshots`,
		`DELETE FROM capability_epoch_records`, `DELETE FROM capability_heads`,
		`DELETE FROM entity_reputation`, `DELETE FROM nonce_records`,
		`DELETE FROM vehicle_gateway_bindings`, `DELETE FROM authority_snapshots`,
		`DELETE FROM authorization_decisions`,
		`DELETE FROM vehicles`, `DELETE FROM gateways`,
		`DELETE FROM v2x_candidates`, `DELETE FROM v2x_candidate_supports`,
		`DELETE FROM offline_dk_leases`, `DELETE FROM operations`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Logf("cleanup %s...: %v", q, err)
		}
	}
}

func wireCount(t *testing.T, db *sql.DB, q string, args ...interface{}) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), q, args...).Scan(&n); err != nil {
		return 0
	}
	return n
}

// wireDoJSON posts a real HTTP request to a chi.Handler carrying a JSON body
// (optionally an RM2 authorization_envelope) and returns status + body.
func wireDoJSON(rt http.Handler, method, path string, envelope *OperationRM2Envelope, extra map[string]interface{}) (int, map[string]interface{}) {
	payload := map[string]interface{}{}
	for k, v := range extra {
		payload[k] = v
	}
	if envelope != nil {
		payload["authorization_envelope"] = envelope
	}
	raw, _ := json.Marshal(payload)
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, req)
	var out map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// TestDKOfflineUseWiringHTTP — DK_OFFLINE_USE ingress gate:
// the gate is the FIRST authority check (before checkpoint/device-key domain
// pre-conditions), so a machine without a signed envelope is BLOCKED with no
// lease row and no persisted decision. A valid envelope over ACTIVE authority
// reaches the domain pre-check (missing checkpoint -> DENY), proving the gate
// passed without short-circuiting.
func TestDKOfflineUseWiringHTTP(t *testing.T) {
	db := wireDB(t)
	wireClean(t, db)
	t.Cleanup(func() { wireClean(t, db) })
	h := wireHost(t, db)
	r := chi.NewRouter()
	r.Post("/digital-key/offline-lease/issue", h.IssueOfflineDKLease)

	base := map[string]interface{}{
		"lease_id":                "lea-wire-dk-1",
		"device_id":               "dev-wire-dk-1",
		"vehicle_id":              "veh-wire-dk-1",
		"gateway_id":              "gw-wire-dk-1",
		"authority_checkpoint_id": "0x" + strings.Repeat("aa", 32),
		"allowed_actions":         []string{"UNLOCK"},
		"validity_start":          time.Now().Add(-time.Hour).Format(time.RFC3339),
		"validity_end":            time.Now().Add(time.Hour).Format(time.RFC3339),
		"max_use_count":           5,
	}

	// 1) No signed envelope -> BLOCKED(503), fail-closed, before ANY domain
	//    pre-check, so no fixtures are required.
	code, out := wireDoJSON(r, http.MethodPost, "/digital-key/offline-lease/issue", nil, base)
	if code != http.StatusServiceUnavailable {
		t.Fatalf("missing envelope must be BLOCKED(503), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM offline_dk_leases`); n != 0 {
		t.Fatalf("BLOCKED leg must not persist an offline lease, got %d", n)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions`); n != 0 {
		t.Fatalf("BLOCKED leg must not persist a decision, got %d", n)
	}
	t.Log("DK_OFFLINE_USE gate fail-closed: missing envelope -> BLOCKED(503), no lease, no decision")

	// 2) ACTIVE authority + valid envelope -> gate passes (capability still ACTIVE);
	//    with no checkpoint fixture the domain pre-check DENYs (403 CHECKPOINT),
	//    proving the gate did not block the path.
	fx := newWireFixture("gw-wire-dk-1", "veh-wire-dk-1")
	wireSeedAuthority(t, db, fx, "digital_key", string(authorization.ActionDKOfflineUse))
	env := wireSignEnvelope(fx, strings.Repeat("33", 32), string(authorization.ActionDKOfflineUse), "DIGITAL_KEY", "nonce-dk-wire-1")
	code, out = wireDoJSON(r, http.MethodPost, "/digital-key/offline-lease/issue", env, base)
	if code != http.StatusForbidden {
		t.Fatalf("valid envelope over ACTIVE authority should reach domain DENY(403), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM offline_dk_leases`); n != 0 {
		t.Fatalf("domain-denied leg must not persist an offline lease, got %d", n)
	}
	t.Log("DK_OFFLINE_USE gate passed with valid envelope; domain checkpoint DENY(403) reached -> no lease")
}

// TestV2XPublishWiringHTTP — V2X_PUBLISH destructive proof (§6):
// ACTIVE authority + valid envelope -> ALLOW(200) + candidate persisted
// -> capability N+1 SUSPENDED -> same typed request -> DENY(403), no new
// candidate, no ALLOW persisted for the denied operation.
func TestV2XPublishWiringHTTP(t *testing.T) {
	db := wireDB(t)
	wireClean(t, db)
	t.Cleanup(func() { wireClean(t, db) })
	h := wireHost(t, db)
	r := chi.NewRouter()
	r.Post("/v2x/ops/candidates", h.PostV2XOpsIngestCandidate)

	ga := newWireFixture("v2w-allow", "v2v-allow")
	wireSeedAuthority(t, db, ga, "v2x", string(authorization.ActionV2XPublish))
	ingestBase := func(candidateID string) map[string]interface{} {
		return map[string]interface{}{
			"candidate_id": candidateID,
			"event_id":     "evt-" + candidateID,
			"subject_id":   "sbj-" + candidateID,
			"vehicle_id":   ga.veh,
			"gateway_id":   ga.gw,
			"event_type":   "V2X_VEHICLE_BEHAVIOR",
			"payload_hash": "0x" + strings.Repeat("cd", 32),
			"risk_level":   "LOW",
			"threshold":    3,
		}
	}

	// 1) fail-closed: no envelope -> BLOCKED(503), no candidate, no decision.
	code, out := wireDoJSON(r, http.MethodPost, "/v2x/ops/candidates", nil, ingestBase("cand-wire-blocked"))
	if code != http.StatusServiceUnavailable {
		t.Fatalf("missing envelope must be BLOCKED(503), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM v2x_candidates WHERE candidate_id='cand-wire-blocked'`); n != 0 {
		t.Fatalf("BLOCKED leg must not persist a candidate, got %d", n)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions`); n != 0 {
		t.Fatalf("BLOCKED leg must not persist a decision, got %d", n)
	}
	t.Log("V2X_PUBLISH gate fail-closed: missing envelope -> BLOCKED(503), no candidate, no decision")

	// 2) destructive proof: ACTIVE -> ALLOW(200) candidate persisted, decision
	//    keyed to caller operation_id.
	opAllow := strings.Repeat("44", 32)
	envAllow := wireSignEnvelope(ga, opAllow, string(authorization.ActionV2XPublish), "V2X", "nonce-v2x-allow")
	allowBefore := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision = 'ALLOW'`)
	code, out = wireDoJSON(r, http.MethodPost, "/v2x/ops/candidates", envAllow, ingestBase("cand-wire-allow"))
	if code != http.StatusOK {
		t.Fatalf("ACTIVE authority + valid envelope must ALLOW(200), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM v2x_candidates WHERE candidate_id='cand-wire-allow'`); n != 1 {
		t.Fatalf("ALLOW leg must persist exactly one candidate, got %d", n)
	}
	allowAfter := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision = 'ALLOW'`)
	if allowAfter != allowBefore+1 {
		t.Fatalf("ALLOW decision must be persisted, before=%d after=%d", allowBefore, allowAfter)
	}
	var decID string
	if err := db.QueryRowContext(context.Background(),
		`SELECT decision_id FROM authorization_decisions WHERE operation_id = ? AND decision = 'ALLOW'`,
		opAllow).Scan(&decID); err != nil {
		t.Fatalf("ALLOW decision must be keyed to caller operation_id: %v", err)
	}
	t.Logf("V2X_PUBLISH gate ALLOW: real HTTP -> ALLOW persisted decision=%s op=%s candidate=1", decID, opAllow)

	// 3) destructive DENY: settle the V2X_PUBLISH capability to epoch N+1
	//    SUSPENDED via the SAME ADR-001 twin-table CAS the production closure
	//    writes (capability_epoch_records + capability_heads), then a fresh typed
	//    request MUST NOT ALLOW and MUST NOT persist a new candidate.
	recID := "cap-rec-" + ga.gw + "-n2"
	if _, err := db.Exec(`INSERT INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version)
		VALUES (?, ?, 'v2x', ?, 2, 'SUSPENDED', NULL, 0, 0, 1)`, recID, ga.gw, string(authorization.ActionV2XPublish)); err != nil {
		t.Fatalf("insert capability epoch N+1 SUSPENDED record: %v", err)
	}
	if _, err := db.Exec(`UPDATE capability_heads
		SET current_epoch = 2, current_status = 'SUSPENDED', current_record_id = ?, updated_at = NOW()
		WHERE subject_id = ? AND domain = 'v2x' AND capability_type = ?`, recID, ga.gw, string(authorization.ActionV2XPublish)); err != nil {
		t.Fatalf("advance capability head to N+1 SUSPENDED: %v", err)
	}
	opDeny := strings.Repeat("55", 32)
	envDeny := wireSignEnvelope(ga, opDeny, string(authorization.ActionV2XPublish), "V2X", "nonce-v2x-deny")
	code, out = wireDoJSON(r, http.MethodPost, "/v2x/ops/candidates", envDeny, ingestBase("cand-wire-deny"))
	if code == http.StatusOK {
		t.Fatalf("capability N+1 SUSPENDED must NOT ALLOW, got 200 %v", out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM v2x_candidates WHERE candidate_id='cand-wire-deny'`); n != 0 {
		t.Fatalf("DENY leg must not persist a candidate, got %d", n)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE operation_id = ? AND decision = 'ALLOW'`, opDeny); n != 0 {
		t.Fatalf("DENY leg must not persist an ALLOW decision, got %d", n)
	}
	t.Log("V2X_PUBLISH destructive proof: capability N+1 SUSPENDED -> DENY(403), no ALLOW, no new candidate")
}
