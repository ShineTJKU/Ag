//go:build integration

// RM2-04P-WIRE — real-HTTP typed-authorization ingress wiring test for the OTA
// KeyGrant business handler (apps/cloud-api-go/internal/http/handlers/ota.go).
//
// It drives the PRODUCTION handler through the REAL HTTP route that router.go
// registers for POST /api/v1/ota/releases/{release_id}/key-grant (under
// middleware.GatewaySignature), with the REAL production AuthorizationHost
// (NewProductionRuntime) against real MySQL (aegisdrive_rm2_test @127.0.0.1:33308).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -p 1 -tags=integration -run TestKeyGrantTypedAuthorizationHTTP ./internal/http/handlers/
package handlers

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/application/keygrantsvc"
	"aegisdrive/cloud-api-go/internal/authorization"
	"aegisdrive/cloud-api-go/internal/authorityruntime"
	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

func kgDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
}

func kgDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", kgDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	return db
}

func kgConfig() *config.Config {
	return &config.Config{
		JWTSecret:                 "rm2-04p-wire-insecure-test-jwt-secret",
		OTAKeyWrapSecret:          "rm2-04p-wire-integration-wrap-secret-0000000000",
		OTAMaxUploadMB:            128,
		OTAPermitSignerPrivateKey: "",
	}
}

func kgHandler(t *testing.T, db *sql.DB) *Handlers {
	t.Helper()
	cfg := kgConfig()
	return &Handlers{
		DB:                db,
		Config:            cfg,
		KeyGrantService:   keygrantsvc.NewKeyGrantService(cfg),
		AuthorizationHost: authorityruntime.NewAuthorizationHost(authorityruntime.NewProductionRuntime(db)),
	}
}

// kgRouter mirrors the real router route for key-grant (router.go).
func kgRouter(h *Handlers) http.Handler {
	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(middleware.GatewaySignature(h.DB))
		r.Post("/ota/releases/{release_id}/key-grant", h.KeyGrant)
	})
	return r
}

type kgFixture struct {
	gw, veh, release string
	priv              *ecdsa.PrivateKey
	pemPKIX           string
	wrapKey           string
}

func newKGFixture(gw, veh, release string) *kgFixture {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	spki, _ := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	pemPKIX := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: spki}))
	sec1 := make([]byte, 65)
	sec1[0] = 0x04
	priv.PublicKey.X.FillBytes(sec1[1:33])
	priv.PublicKey.Y.FillBytes(sec1[33:65])
	return &kgFixture{gw: gw, veh: veh, release: release, priv: priv, pemPKIX: pemPKIX,
		wrapKey: appcrypto.AegisPublicKeyFromSEC1(sec1)}
}

// kgSignEnvelope signs an RM2 envelope as the gateway and returns the wire form.
func kgSignEnvelope(fx *kgFixture, opIDHex, action, domain, nonce string) *OperationRM2Envelope {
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

// kgDoPost sends a real key-grant HTTP request with gateway-signature headers
// exactly as the C++ gateway does, optionally carrying the RM2 envelope in body.
func kgDoPost(rt http.Handler, fx *kgFixture, env *OperationRM2Envelope, extra map[string]interface{}) (int, map[string]interface{}) {
	payload := map[string]interface{}{
		"vehicle_id": fx.veh,
		"gateway_id": fx.gw,
		"public_key": fx.wrapKey,
		"previous_public_key_fingerprint": fx.pemPKIX,
	}
	for k, v := range extra {
		payload[k] = v
	}
	if env != nil {
		payload["authorization_envelope"] = env
	}
	raw, _ := json.Marshal(payload)
	path := "/ota/releases/" + fx.release + "/key-grant"
	tsStr := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := fmt.Sprintf("%d-%s", time.Now().UnixNano(), strings.Repeat("cd", 8))
	sum := sha256.Sum256(raw)
	bodyHash := hex.EncodeToString(sum[:])
	signingBase := appcrypto.RequestSigningBase(http.MethodPost, path, bodyHash, fx.veh, fx.gw, "", tsStr, nonce)
	sig, _ := appcrypto.SignGatewaySignature(fx.priv, signingBase)

	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Aegis-Vehicle-Id", fx.veh)
	req.Header.Set("X-Aegis-Gateway-Id", fx.gw)
	req.Header.Set("X-Aegis-Timestamp", tsStr)
	req.Header.Set("X-Aegis-Nonce", nonce)
	req.Header.Set("X-Aegis-Signature", sig)
	req.Header.Set("X-Aegis-Signature-Algorithm", appcrypto.SignatureAlgorithm)
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, req)
	var out map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// kgSeedAuthority provisions the RM2 production authority for the gateway as ACTIVE.
func kgSeedAuthority(t *testing.T, db *sql.DB, fx *kgFixture) {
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
	if _, err := db.Exec(`INSERT IGNORE INTO vehicle_gateway_bindings (vehicle_id, gateway_id, status) VALUES (?, ?, 'BOUND')`, fx.veh, fx.gw); err != nil {
		t.Fatalf("seed binding: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO eligibility_profiles
		(profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest)
		VALUES (?, ?, 'GATEWAY', 'ota', 'ACTIVE', ?, ?, 1, 1, '0xseed')`,
		"elig-"+fx.gw, fx.gw, now.Add(-time.Hour), now.Add(time.Hour)); err != nil {
		t.Fatalf("seed eligibility: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO risk_policies
		(policy_id, domain, policy_version, engine, base_score, threshold_med, threshold_high, threshold_crit, enabled)
		VALUES (?, 'ota', 1, 'baseline', 0.1, 0.33, 0.66, 0.90, 1)`, "rp-ota-"+fx.gw); err != nil {
		t.Fatalf("seed risk policy: %v", err)
	}
	capType := "OTA_KEY_GRANT"
	if _, err := db.Exec(`INSERT IGNORE INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version)
		VALUES (?, ?, 'ota', ?, 1, 'ACTIVE', NULL, 0, 0, 1)`, "cap-rec-"+fx.gw, fx.gw, capType); err != nil {
		t.Fatalf("seed capability record: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO capability_heads
		(subject_id, domain, capability_type, current_epoch, current_status, current_record_id, updated_at)
		VALUES (?, 'ota', ?, 1, 'ACTIVE', ?, NOW())`, fx.gw, capType, "cap-rec-"+fx.gw); err != nil {
		t.Fatalf("seed capability head: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO entity_reputation (subject_id, subject_type, score, trust_level, service_status)
		VALUES (?, 'GATEWAY', 90, 'HIGH', 'ACTIVE')`, fx.gw); err != nil {
		t.Fatalf("seed trust: %v", err)
	}
}

// kgSeedOTA provisions the OTA business fixtures KeyGrant's pre-gate checks need,
// plus the CEK so the ALLOW leg's GetKeyGrant can complete (200).
func kgSeedOTA(t *testing.T, db *sql.DB, fx *kgFixture) {
	t.Helper()
	if _, err := db.Exec(`INSERT IGNORE INTO firmware_releases
		(release_id, version, publisher, target_vehicle, package_name, status)
		VALUES (?, '1.0.0', 'OTA_PUBLISHER_001', ?, 'pkg.bin', 'PUBLISHED')`, fx.release, fx.veh); err != nil {
		t.Fatalf("seed release: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO ota_encryption_metadata
		(release_id, key_id, encryption_mode, encryption_scope, key_grant_required)
		VALUES (?, 'k-'+?, 'AES-256-GCM', 'vehicle', 1)`, fx.release, fx.release); err != nil {
		t.Fatalf("seed encryption metadata: %v", err)
	}
	// campaign + OTA_INSTALL grant (GetKeyGrant reads this for authorization).
	// CARD-04: the authorization-prep phase is READY/PAUSED (NOT the legacy
	// CREATED status — the CARD-04 state machine replaced it; the keygrant
	// gate requires an active campaign).
	if _, err := db.Exec(`INSERT IGNORE INTO ota_campaigns (campaign_id, release_id, name, status)
		VALUES (?, ?, 'kg-campaign', 'READY')`, "camp-"+fx.release, fx.release); err != nil {
		t.Fatalf("seed campaign: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO ota_access_grants
		(grant_id, release_id, campaign_id, vehicle_id, gateway_id, scope, status)
		VALUES (?, ?, ?, ?, ?, 'OTA_INSTALL', 'ACTIVE')`,
		"grant-install-"+fx.gw, fx.release, "camp-"+fx.release, fx.veh, fx.gw); err != nil {
		t.Fatalf("seed OTA_INSTALL grant (idempotency_key): %v", err)
	}
	// the KeyGrant handler's own pre-gate check requires scope=KEY_DECRYPT
	if _, err := db.Exec(`INSERT IGNORE INTO ota_access_grants
		(grant_id, release_id, campaign_id, vehicle_id, gateway_id, scope, status)
		VALUES (?, ?, ?, ?, ?, 'KEY_DECRYPT', 'ACTIVE')`,
		"grant-decrypt-"+fx.gw, fx.release, "camp-"+fx.release, fx.veh, fx.gw); err != nil {
		t.Fatalf("seed KEY_DECRYPT grant: %v", err)
	}
	// CEK in ota_key_wraps, unwrappable with the test config secret
	kek := appcrypto.DeriveKEK(kgConfig().OTAKeyWrapSecret)
	dataKey := []byte("0123456789abcdef0123456789abcdef")
	wrapped, nonce, tag, err := appcrypto.WrapDataKey(dataKey, kek)
	if err != nil {
		t.Fatalf("wrap data key: %v", err)
	}
	if _, err := db.Exec(`INSERT IGNORE INTO ota_key_wraps
		(wrap_id, release_id, key_id, wrapped_data_key_b64, key_wrap_algorithm, wrap_nonce_b64, wrap_auth_tag_b64, status)
		VALUES (?, ?, ?, ?, 'AES-256-GCM', ?, ?, 'ACTIVE')`,
		"wrap-"+fx.release, fx.release, "key-"+fx.release,
		hex.EncodeToString(wrapped), hex.EncodeToString(nonce), hex.EncodeToString(tag)); err != nil {
		t.Fatalf("seed ota_key_wraps: %v", err)
	}
}

func kgClean(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, q := range []string{
		`DELETE FROM gateway_identities`, `DELETE FROM eligibility_profiles`,
		`DELETE FROM risk_policies`, `DELETE FROM risk_snapshots`,
		`DELETE FROM capability_epoch_records`, `DELETE FROM capability_heads`,
		`DELETE FROM entity_reputation`, `DELETE FROM nonce_records`,
		`DELETE FROM vehicle_gateway_bindings`, `DELETE FROM authority_snapshots`,
		`DELETE FROM authorization_decisions`,
		`DELETE FROM firmware_releases`, `DELETE FROM ota_encryption_metadata`,
		`DELETE FROM ota_campaigns`, `DELETE FROM ota_access_grants`, `DELETE FROM ota_key_wraps`,
		`DELETE FROM vehicles`, `DELETE FROM gateways`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("cleanup %s...: %v", q, err)
		}
	}
}

func kgCount(t *testing.T, db *sql.DB, q string, args ...interface{}) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), q, args...).Scan(&n); err != nil {
		return 0
	}
	return n
}



// TestKeyGrantTypedAuthorizationHTTP is the RM2-04P-WIRE acceptance driver for
// the OTA business ingress. It runs the real HTTP route (GatewaySignature ->
// KeyGrant) against the real production AuthorizationHost and real MySQL.
//
// Two gateways are provisioned IDENTICALLY with ACTIVE authority; G1 performs a
// real ALLOW, then G2's OTA_KEY_GRANT capability is settled to epoch N+1
// SUSPENDED (production CAS closure) so the SAME typed request on G2 is denied
// before any side effect. G2 is a separate identity so the ALLOW-leg gateway-key
// upgrade on G1 cannot corrupt the DENY leg's re-verification.
func TestKeyGrantTypedAuthorizationHTTP(t *testing.T) {
	db := kgDB(t)
	kgClean(t, db)
	t.Cleanup(func() { kgClean(t, db) })
	ctx := context.Background()
	h := kgHandler(t, db)
	rt := kgRouter(h)

	// -- gate-G1: fully-ACTIVE authority, valid envelope -> ALLOW(200) via real HTTP --
	g1 := newKGFixture("kgw-allow-g1", "kgv-allow-g1", "rel-kg-allow")
	kgSeedAuthority(t, db, g1)
	kgSeedOTA(t, db, g1)
	opAllow := strings.Repeat("11", 32)

	// 1) fail-closed: KeyGrant with NO signed envelope is BLOCKED, never ALLOW.
	code, out := kgDoPost(rt, g1, nil, nil)
	if code != http.StatusServiceUnavailable {
		t.Fatalf("no-envelope must be BLOCKED(503), got %d %v", code, out)
	}
	if n := kgCount(t, db, `SELECT COUNT(*) FROM authorization_decisions`); n != 0 {
		t.Fatalf("fail-closed BLOCKED must not persist a decision, got %d", n)
	}
	t.Log("G1 gate-fail-closed: no-envelope -> BLOCKED(503), no decision row")

	// 2) valid envelope over ACTIVE authority -> ALLOW, decision persisted for caller op.
	envAllow := kgSignEnvelope(g1, opAllow, string(authorization.ActionOTAKeyGrant), "OTA", "nonce-allow-g1")
	allowBefore := kgCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision = 'ALLOW'`)
	code, out = kgDoPost(rt, g1, envAllow, nil)
	if code != http.StatusOK {
		t.Fatalf("ACTIVE authority + valid envelope must ALLOW(200), got %d %v", code, out)
	}
	allowAfter := kgCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision = 'ALLOW'`)
	if allowAfter != allowBefore+1 {
		t.Fatalf("ALLOW decision must be persisted, before=%d after=%d", allowBefore, allowAfter)
	}
	var decID string
	if err := db.QueryRowContext(ctx,
		`SELECT decision_id FROM authorization_decisions WHERE operation_id = ? AND decision = 'ALLOW'`,
		opAllow).Scan(&decID); err != nil {
		t.Fatalf("ALLOW decision must be keyed to caller operation_id: %v", err)
	}
	t.Logf("G1 gate-ALLOW: real HTTP -> ALLOW persisted decision=%s op=%s", decID, opAllow)

	// -- gate-G2: destructive proof §6 --
	g2 := newKGFixture("kgw-deny-g2", "kgv-deny-g2", "rel-kg-deny")
	kgSeedAuthority(t, db, g2)
	kgSeedOTA(t, db, g2)
	closure := authorityruntime.NewOTAProductionFeedbackClosure(db)
	sres, err := closure.SuspendOTAKeyGrant(ctx, g2.gw, "settle-kg-deny", 1)
	if err != nil || !sres.Applied || sres.NewStatus != "SUSPENDED" || sres.NewEpoch <= 1 {
		t.Fatalf("settle G2 capability to N+1 SUSPENDED: %+v err=%v", sres, err)
	}
	opDeny := strings.Repeat("22", 32)
	envDeny := kgSignEnvelope(g2, opDeny, string(authorization.ActionOTAKeyGrant), "OTA", "nonce-deny-g2")
	code, out = kgDoPost(rt, g2, envDeny, nil)
	if code == http.StatusOK {
		t.Fatalf("capability N+1 SUSPENDED must NOT ALLOW, got 200 %v", out)
	}
	reason := strings.ToUpper(fmt.Sprintf("%v", out["reason"]))
	if code != http.StatusForbidden {
		t.Fatalf("capability SUSPENDED must be DENY(403), got %d reason=%s %v", code, reason, out)
	}
	if n := kgCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE operation_id = ? AND decision = 'ALLOW'`, opDeny); n != 0 {
		t.Fatalf("DENY leg must not persist an ALLOW decision, got %d", n)
	}
	if n := kgCount(t, db, `SELECT COUNT(*) FROM ota_key_grants WHERE gateway_id = ?`, g2.gw); n != 0 {
		t.Fatalf("DENY leg must not mint a key grant, got %d", n)
	}
	t.Logf("G2 gate-DENY: capability N+1 SUSPENDED -> DENY(%s), no ALLOW, no grant", reason)
}

