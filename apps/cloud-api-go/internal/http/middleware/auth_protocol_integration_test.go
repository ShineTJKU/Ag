//go:build integration

// AUTH-PROTOCOL-01 contract tests (replay protection) — AegisTrust V2.9.2.
//
// These tests assert the Authentication Protocol Contract documented in
// docs/project-history/2026-08-08_auth-protocol-contract.md against the real
// middleware and a REAL MySQL database (nonce_records + gateway_identities
// tables via the full migration chain).
//
// Audit requirement under test: "an attacker replays a legitimate request —
// does the middleware reject it?"
//   - replay same nonce      -> 401 GATEWAY_SIGNATURE_NONCE_REPLAY
//   - change timestamp       -> 401 GATEWAY_SIGNATURE_TIMESTAMP_STALE
//   - body digest tamper     -> 401 GATEWAY_SIGNATURE_INVALID
//   - expired identity key   -> 401 GATEWAY_SIGNATURE_EXPIRED
//   - revoked identity key   -> 401 GATEWAY_SIGNATURE_KEY_REVOKED
//   - expired JWT            -> 401 UNAUTHORIZED
//   - non-HMAC JWT algorithm -> 401 UNAUTHORIZED (allowlist)
//
// REQUIRES real MySQL reachable via $AEGIS_TEST_MYSQL_DSN (default: disposable
// RM2 test database, 127.0.0.1:33308, aegisdrive_rm2_test, TEST-ONLY creds).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestAuthProto ./internal/http/middleware/ -v
package middleware

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5"

	"aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
	"aegisdrive/cloud-api-go/internal/protocol"
)

const authProtoDefaultDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

func authProtoDSN() string {
	if v, ok := os.LookupEnv("AEGIS_TEST_MYSQL_DSN"); ok {
		return v
	}
	return authProtoDefaultDSN
}

func authProtoResetSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		t.Fatalf("disable FK checks: %v", err)
	}
	rows, err := db.Query("SHOW TABLES")
	if err != nil {
		t.Fatalf("SHOW TABLES: %v", err)
	}
	var tables []string
	for rows.Next() {
		var tname string
		if err := rows.Scan(&tname); err != nil {
			t.Fatalf("scan table: %v", err)
		}
		tables = append(tables, tname)
	}
	rows.Close()
	for _, tname := range tables {
		if _, err := db.Exec("DROP TABLE IF EXISTS `" + tname + "`"); err != nil {
			t.Fatalf("drop table %s: %v", tname, err)
		}
	}
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=1"); err != nil {
		t.Fatalf("enable FK checks: %v", err)
	}
}

func authTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", authProtoDSN())
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	authProtoResetSchema(t, db)
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "auth-proto-integration-admin-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	return db
}

type authProtoKeyPair struct {
	priv         *ecdsa.PrivateKey
	publicKeyStr string
}

func newAuthProtoKeyPair(t *testing.T) authProtoKeyPair {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate P-256 key: %v", err)
	}
	sec1 := elliptic.Marshal(elliptic.P256(), priv.X, priv.Y)
	publicKeyStr := crypto.GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1)
	return authProtoKeyPair{priv: priv, publicKeyStr: publicKeyStr}
}

func seedGateway(t *testing.T, db *sql.DB, gatewayID string, kp authProtoKeyPair) {
	t.Helper()
	now := time.Now()
	_, err := db.Exec(`INSERT INTO gateway_identities
		(gateway_id, public_key_pem, key_algorithm, key_status, status, binding_status, trust_status, revoked_at, expires_at, created_at, updated_at)
		VALUES (?, ?, 'ECDSA_P256', 'ACTIVE', 'ACTIVE', 'ACTIVE', 'VERIFIED', NULL, NULL, ?, ?)`,
		gatewayID, kp.publicKeyStr, now, now)
	if err != nil {
		t.Fatalf("seed gateway_identities: %v", err)
	}
}

func signRequest(kp authProtoKeyPair, method, path, bodyHash, vehicleID, gatewayID, identityID string, timestamp, nonce string) string {
	base := protocol.RequestSigningBase(method, path, bodyHash, vehicleID, gatewayID, identityID, timestamp, nonce)
	sig, _ := crypto.SignGatewaySignature(kp.priv, base)
	return sig
}

func sha256HexStr(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

type gatewayProbeHandler struct{ called bool }

func (p *gatewayProbeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	v, ok := VerifiedGatewayFromContext(r.Context())
	if !ok || v.GatewayID == "" {
		http.Error(w, `{"probe":"unverified"}`, http.StatusBadRequest)
		return
	}
	p.called = true
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"ok":true,"gateway_id":"` + v.GatewayID + `"}`))
}

// reqOpts carries per-request overrides for the signed-request helper.
type reqOpts struct {
	nonce     string
	timestamp string
	body      string
}

func doSignedRequest(t *testing.T, db *sql.DB, kp authProtoKeyPair, o reqOpts) (int, string) {
	t.Helper()
	const (
		method     = "POST"
		path       = "/api/v1/gateways/heartbeat"
		vehicleID  = "veh-proto-1"
		gatewayID  = "gw-proto-1"
		identityID = "id-proto-1"
	)
	nonce := o.nonce
	if nonce == "" {
		nonce = "nonce-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	var timestamp string
	if o.timestamp != "" {
		timestamp = o.timestamp
	} else {
		timestamp = strconv.FormatInt(time.Now().Unix(), 10)
	}
	body := o.body
	if body == "" {
		body = `{"gateway_id":"gw-proto-1"}`
	}
	bodyHash := sha256HexStr(body)
	sig := signRequest(kp, method, path, bodyHash, vehicleID, gatewayID, identityID, timestamp, nonce)

	probe := &gatewayProbeHandler{}
	r := chi.NewRouter()
	r.Use(GatewaySignature(db))
	r.Post(path, probe.ServeHTTP)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set(HeaderVehicleID, vehicleID)
	req.Header.Set(HeaderGatewayID, gatewayID)
	req.Header.Set(HeaderIdentityID, identityID)
	req.Header.Set(HeaderTimestamp, timestamp)
	req.Header.Set(HeaderNonce, nonce)
	req.Header.Set(HeaderSignature, sig)
	req.Header.Set(HeaderSignatureAlgorithm, crypto.SignatureAlgorithm)
	r.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func errCodeFromBody(t *testing.T, body string) string {
	t.Helper()
	var env struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal([]byte(body), &env); err != nil {
		return ""
	}
	return env.Code
}

func TestAuthProto_GatewaySignature_NormalPath_Accepted(t *testing.T) {
	db := authTestDB(t)
	kp := newAuthProtoKeyPair(t)
	seedGateway(t, db, "gw-proto-1", kp)

	code, body := doSignedRequest(t, db, kp, reqOpts{})
	if code != http.StatusOK {
		t.Fatalf("expected 200 for a valid request, got %d (%s)", code, body)
	}
}

func TestAuthProto_GatewaySignature_NonceReplay_Rejected(t *testing.T) {
	db := authTestDB(t)
	kp := newAuthProtoKeyPair(t)
	seedGateway(t, db, "gw-proto-1", kp)

	const nonce = "fixed-nonce-replay"
	code, body := doSignedRequest(t, db, kp, reqOpts{nonce: nonce})
	if code != http.StatusOK {
		t.Fatalf("baseline request should be accepted, got %d (%s)", code, body)
	}
	code2, body2 := doSignedRequest(t, db, kp, reqOpts{nonce: nonce})
	if code2 != http.StatusUnauthorized {
		t.Fatalf("expected 401 on nonce replay, got %d (%s)", code2, body2)
	}
	if got := errCodeFromBody(t, body2); got != "GATEWAY_SIGNATURE_NONCE_REPLAY" {
		t.Fatalf("expected GATEWAY_SIGNATURE_NONCE_REPLAY, got %q (%s)", got, body2)
	}
}

func TestAuthProto_GatewaySignature_StaleTimestamp_Rejected(t *testing.T) {
	db := authTestDB(t)
	kp := newAuthProtoKeyPair(t)
	seedGateway(t, db, "gw-proto-1", kp)

	old := strconv.FormatInt(time.Now().Add(-10*time.Minute).Unix(), 10)
	code, body := doSignedRequest(t, db, kp, reqOpts{timestamp: old})
	if code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on stale timestamp, got %d (%s)", code, body)
	}
	if got := errCodeFromBody(t, body); got != "GATEWAY_SIGNATURE_TIMESTAMP_STALE" {
		t.Fatalf("expected GATEWAY_SIGNATURE_TIMESTAMP_STALE, got %q (%s)", got, body)
	}
}

func TestAuthProto_GatewaySignature_BodyTamper_Rejected(t *testing.T) {
	db := authTestDB(t)
	kp := newAuthProtoKeyPair(t)
	seedGateway(t, db, "gw-proto-1", kp)

	const (
		vehicleID  = "veh-proto-1"
		gatewayID  = "gw-proto-1"
		identityID = "id-proto-1"
		nonce      = "nonce-bod-tamper"
		path       = "/api/v1/gateways/heartbeat"
	)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	bodyA := `{"gateway_id":"gw-proto-1","command":"ping"}`
	bodyB := `{"gateway_id":"gw-proto-1","command":"wipe"}`
	bodyHashA := sha256HexStr(bodyA)
	sig := signRequest(kp, "POST", path, bodyHashA, vehicleID, gatewayID, identityID, timestamp, nonce)

	probe := &gatewayProbeHandler{}
	r := chi.NewRouter()
	r.Use(GatewaySignature(db))
	r.Post(path, probe.ServeHTTP)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", path, bytes.NewBufferString(bodyB))
	req.Header.Set(HeaderVehicleID, vehicleID)
	req.Header.Set(HeaderGatewayID, gatewayID)
	req.Header.Set(HeaderIdentityID, identityID)
	req.Header.Set(HeaderTimestamp, timestamp)
	req.Header.Set(HeaderNonce, nonce)
	req.Header.Set(HeaderSignature, sig)
	req.Header.Set(HeaderSignatureAlgorithm, crypto.SignatureAlgorithm)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on body tamper, got %d (%s)", rec.Code, rec.Body.String())
	}
	if got := errCodeFromBody(t, rec.Body.String()); got != "GATEWAY_SIGNATURE_INVALID" {
		t.Fatalf("expected GATEWAY_SIGNATURE_INVALID, got %q (%s)", got, rec.Body.String())
	}
}

func TestAuthProto_GatewaySignature_ExpiredIdentity_Rejected(t *testing.T) {
	db := authTestDB(t)
	kp := newAuthProtoKeyPair(t)
	seedGateway(t, db, "gw-proto-1", kp)
	if _, err := db.Exec(`UPDATE gateway_identities SET expires_at = ? WHERE gateway_id = ?`,
		time.Now().Add(-time.Hour), "gw-proto-1"); err != nil {
		t.Fatalf("set expires_at: %v", err)
	}

	code, body := doSignedRequest(t, db, kp, reqOpts{})
	if code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on expired identity, got %d (%s)", code, body)
	}
	if got := errCodeFromBody(t, body); got != "GATEWAY_SIGNATURE_EXPIRED" {
		t.Fatalf("expected GATEWAY_SIGNATURE_EXPIRED, got %q (%s)", got, body)
	}
}

func TestAuthProto_GatewaySignature_RevokedIdentity_Rejected(t *testing.T) {
	db := authTestDB(t)
	kp := newAuthProtoKeyPair(t)
	seedGateway(t, db, "gw-proto-1", kp)
	if _, err := db.Exec(`UPDATE gateway_identities SET key_status = 'REVOKED' WHERE gateway_id = ?`, "gw-proto-1"); err != nil {
		t.Fatalf("revoke key: %v", err)
	}

	code, body := doSignedRequest(t, db, kp, reqOpts{})
	if code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on revoked identity, got %d (%s)", code, body)
	}
	if got := errCodeFromBody(t, body); got != "GATEWAY_SIGNATURE_KEY_REVOKED" {
		t.Fatalf("expected GATEWAY_SIGNATURE_KEY_REVOKED, got %q (%s)", got, body)
	}
}

func TestAuthProto_GatewaySignature_MissingSignature_Rejected(t *testing.T) {
	db := authTestDB(t)
	kp := newAuthProtoKeyPair(t)
	seedGateway(t, db, "gw-proto-1", kp)

	probe := &gatewayProbeHandler{}
	r := chi.NewRouter()
	r.Use(GatewaySignature(db))
	r.Post("/api/v1/gateways/heartbeat", probe.ServeHTTP)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/v1/gateways/heartbeat", bytes.NewBufferString(`{}`))
	req.Header.Set(HeaderGatewayID, "gw-proto-1")
	req.Header.Set(HeaderVehicleID, "veh-proto-1")
	req.Header.Set(HeaderTimestamp, strconv.FormatInt(time.Now().Unix(), 10))
	req.Header.Set(HeaderNonce, "nonce-missing-sig")
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing signature, got %d", rec.Code)
	}
	if got := errCodeFromBody(t, rec.Body.String()); got != "GATEWAY_SIGNATURE_MISSING" {
		t.Fatalf("expected GATEWAY_SIGNATURE_MISSING, got %q", got)
	}
}

// --- JWT plane ---

func jwtRouter(secret string) http.Handler {
	r := chi.NewRouter()
	r.Use(Auth(secret))
	r.Get("/auth/me", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	return r
}

func TestAuthProto_JWT_ExpiredToken_Rejected(t *testing.T) {
	secret := "jwt-secret-for-test"
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":      "1",
		"username": "admin",
		"iat":      now.Add(-48 * time.Hour).Unix(),
		"exp":      now.Add(-24 * time.Hour).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign expired jwt: %v", err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+signed)
	jwtRouter(secret).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for expired JWT, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestAuthProto_JWT_BadAlgorithm_Rejected(t *testing.T) {
	secret := "jwt-secret-for-test"
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	claims := jwt.MapClaims{
		"sub":      "1",
		"username": "admin",
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(time.Hour).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signed, err := tok.SignedString(rsaKey)
	if err != nil {
		t.Fatalf("sign rsa jwt: %v", err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+signed)
	jwtRouter(secret).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for non-HMAC JWT, got %d (%s)", rec.Code, rec.Body.String())
	}
}
