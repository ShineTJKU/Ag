//go:build integration

// RM2-07B OEM Approval — HTTP end-to-end over a real database. Boots a minimal
// chi router with the actual production handlers + middleware (the same routes
// wired in internal/http/router.go for the /ota/oem/* surface) and drives the
// live MySQL:
//
//   - admin JWT -> POST /api/v1/ota/oem/approvers   -> 200 (register an OEM)
//   - POST /api/v1/ota/oem/release-proposals        -> 200 (register a proposal)
//   - POST /api/v1/ota/oem/approve (valid signed approval) -> 200 APPROVED
//   - replay (same binding)                    -> 403 REPLAY_DETECTED
//   - wrong release (digest mismatch)          -> 403 RELEASE_MISMATCH
//   - admin JWT on approve (impersonation)     -> 403 IDENTITY_TYPE_MISMATCH
//   - REVOKED OEM + valid signature            -> 403 ELIGIBILITY_REVOKED
//
// This verifies the handler + router + gate + migrations wiring through the
// real HTTP surface against real MySQL — the equivalents of the live-cloud-api
// e2e that does not require the Docker cloud-api container to be rebuilt.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -p 1 -tags=integration -run TestApplyOEMApprovalHTTP ./internal/http/handlers/
package handlers

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"

	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

func oemHTTPDb(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("AEGIS_TEST_MYSQL_DSN")
	if dsn == "" {
		dsn = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("open mysql: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

var testJWTSecret = "rm2-07b-integration-insecure-test-secret-0x0"

// mintAdminJWT returns a valid HS256 admin/operator JWT (same signing method +
// AuthClaims the production middleware + detectAdminJWT verify).
func mintAdminJWT() string {
	claims := middleware.AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        "rm2-07b-admin-" + time.Now().UTC().Format("150405"),
			Issuer:    "aegisdrive",
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		},
		Username:    "admin",
		// BACKEND-BUGFIX-WAVE-A A02: RequirePermission uses EXACT string
		// match (no wildcard), so the admin test token must carry the exact
		// permission codes the wired routes require.
		Permissions: []string{"ota:manage", "ota:upload", "ota:publish", "ota:revoke", "ota:anchor", "ota:read", "ota:anchor"},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString([]byte(testJWTSecret))
	if err != nil {
		panic("mint admin jwt: " + err.Error())
	}
	return s
}

// buildOEMRouter mounts the production OEM handlers + auth middleware the same
// way internal/http/router.go does.
func buildOEMRouter(t *testing.T, db *sql.DB) (http.Handler, *Handlers) {
	t.Helper()
	h := &Handlers{
		DB:     db,
		Config: &config.Config{JWTSecret: testJWTSecret},
	}
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		// OEM-facing (signature-authenticated inside the gate, no admin JWT) —
		// same as router.go.
		r.Post("/ota/oem/approve", h.ApplyOEMApproval)
		// BACKEND-BUGFIX-WAVE-A A02 (OTA-F02): release-proposals was previously
		// registered with NO auth at all. It now requires JWT + ota:manage
		// (the supplier signature mechanism belongs to the OTA protocol CR and
		// does not exist yet; fail-closed interim).
		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(h.Config.JWTSecret))
			r.Use(middleware.RequirePermission("ota:manage"))
			r.Post("/ota/oem/release-proposals", h.RegisterReleaseProposal)
			r.Post("/ota/oem/approvers", h.RegisterOEMApprover)
		})
	})
	return r, h
}

func doReq(t *testing.T, h http.Handler, method, path string, payload interface{}, token string) (int, map[string]interface{}) {
	t.Helper()
	var body []byte
	if payload != nil {
		body, _ = json.Marshal(payload)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestApplyOEMApprovalHTTP(t *testing.T) {
	db := oemHTTPDb(t)
	router, _ := buildOEMRouter(t, db)
	adminTok := mintAdminJWT()
	suffix := time.Now().UTC().Format("150405")

	oemActID := "OA-HTTP-" + suffix
	identityAct := "OEM_APPROVER_HTTP_A_" + suffix
	supplierID := "SUP-HTTP-" + suffix
	proposalIdentity := "SUPPLIER_HTTP_" + suffix
	releaseID := "REL-HTTP-" + suffix
	digest := "aabbccddeeff00112233445566778899aabbccddeeff00112233445566778899"

	privAct, pubAct := keyPair(t)
	privRev, pubRev := keyPair(t)

	// helper
	sign := func(oid, iid, rel, dig, sup string, pv int) string {
		base := "AEGIS-OTA-APPROVE\noem_approver_id=" + oid +
			"\nidentity_id=" + iid +
			"\nrelease_id=" + rel +
			"\nrelease_digest=" + dig +
			"\nsupplier_id=" + sup +
			"\npolicy_version=" + itoa(pv)
		return signLowSHex(privAct, base)
	}

	// ---- setup: register OEM (admin) + proposal (supplier-facing) + eligibility ----
	code, _ := doReq(t, router, "POST", "/api/v1/ota/oem/approvers",
		map[string]interface{}{"oem_approver_id": oemActID, "identity_id": identityAct, "status": "ACTIVE"},
		adminTok)
	if code != 200 {
		t.Fatalf("register oem: want 200 got %d", code)
	}
	code, _ = doReq(t, router, "POST", "/api/v1/ota/oem/release-proposals",
		map[string]interface{}{"proposal_id": "P-" + releaseID, "release_id": releaseID,
			"supplier_id": supplierID, "identity_id": proposalIdentity, "release_digest": digest}, adminTok)
	if code != 200 {
		t.Fatalf("register proposal: want 200 got %d", code)
	}
	seedOEMEligibilityRow(t, db, identityAct, "ACTIVE")

	// ---- case1: valid signed approval -> APPROVED ----
	sig := sign(oemActID, identityAct, releaseID, digest, supplierID, 2)
	code, res := doReq(t, router, "POST", "/api/v1/ota/oem/approve",
		map[string]interface{}{"oem_approver_id": oemActID, "identity_id": identityAct,
			"release_id": releaseID, "release_digest": digest, "supplier_id": supplierID,
			"policy_version": 2, "approval_id": "AP-" + releaseID,
			"approval_public_key_pem": pubAct, "approval_signature_hex": sig}, "")
	d := res["data"].(map[string]interface{})
	if code != 200 || d["allowed"] != true {
		t.Fatalf("case1: valid approval must be APPROVED, code=%d res=%v", code, res)
	}
	var ps string
	if err := db.QueryRow(`SELECT status FROM ota_release_proposals WHERE release_id=?`, releaseID).Scan(&ps); err != nil {
		t.Fatalf("case1 read proposal: %v", err)
	}
	if ps != "APPROVED" {
		t.Fatalf("case1: proposal must be APPROVED after approval, got %s", ps)
	}

	// ---- case2: replay (same binding) -> 403 REPLAY_DETECTED ----
	sig2 := sign(oemActID, identityAct, releaseID, digest, supplierID, 2)
	code, res = doReq(t, router, "POST", "/api/v1/ota/oem/approve",
		map[string]interface{}{"oem_approver_id": oemActID, "identity_id": identityAct,
			"release_id": releaseID, "release_digest": digest, "supplier_id": supplierID,
			"policy_version": 2, "approval_id": "AP-" + releaseID + "-2",
			"approval_public_key_pem": pubAct, "approval_signature_hex": sig2}, "")
	if code != 403 || !strings.Contains(resReason(res), "REPLAY_DETECTED") {
		t.Fatalf("case2: replay must DENY REPLAY_DETECTED, code=%d res=%v", code, res)
	}

	// ---- case3: wrong release (digest mismatch) -> 403 RELEASE_MISMATCH ----
	wrongDigest := "0" + digest[1:]
	sig3 := sign(oemActID, identityAct, releaseID, wrongDigest, supplierID, 3)
	code, res = doReq(t, router, "POST", "/api/v1/ota/oem/approve",
		map[string]interface{}{"oem_approver_id": oemActID, "identity_id": identityAct,
			"release_id": releaseID, "release_digest": wrongDigest, "supplier_id": supplierID,
			"policy_version": 3, "approval_id": "AP-" + releaseID + "-3",
			"approval_public_key_pem": pubAct, "approval_signature_hex": sig3}, "")
	if code != 403 || !strings.Contains(resReason(res), "RELEASE_MISMATCH") {
		t.Fatalf("case3: wrong release must DENY RELEASE_MISMATCH, code=%d res=%v", code, res)
	}

	// ---- case4: admin JWT on approve -> 403 IDENTITY_TYPE_MISMATCH ----
	sig4 := sign(oemActID, identityAct, releaseID, digest, supplierID, 5)
	code, res = doReq(t, router, "POST", "/api/v1/ota/oem/approve",
		map[string]interface{}{"oem_approver_id": oemActID, "identity_id": identityAct,
			"release_id": releaseID, "release_digest": digest, "supplier_id": supplierID,
			"policy_version": 5, "approval_id": "AP-" + releaseID + "-5",
			"approval_public_key_pem": pubAct, "approval_signature_hex": sig4},
		adminTok)
	if code != 403 || !strings.Contains(resReason(res), "IDENTITY_TYPE_MISMATCH") {
		t.Fatalf("case4: admin impersonation must DENY IDENTITY_TYPE_MISMATCH, code=%d res=%v", code, res)
	}

	// ---- case5: REVOKED OEM + valid signature -> 403 ELIGIBILITY_REVOKED ----
	oemRev := "OA-HTTP-RVK-" + suffix
	identityRev := "OEM_APPROVER_HTTP_R_" + suffix
	releaseRev := "REL-HTTP-RVK-" + suffix
	code, _ = doReq(t, router, "POST", "/api/v1/ota/oem/approvers",
		map[string]interface{}{"oem_approver_id": oemRev, "identity_id": identityRev, "status": "REVOKED"},
		adminTok)
	if code != 200 {
		t.Fatalf("register revoked oem: want 200 got %d", code)
	}
	code, _ = doReq(t, router, "POST", "/api/v1/ota/oem/release-proposals",
		map[string]interface{}{"proposal_id": "P-" + releaseRev, "release_id": releaseRev,
			"supplier_id": supplierID, "identity_id": proposalIdentity, "release_digest": digest}, adminTok)
	if code != 200 {
		t.Fatalf("register revoked-proposal: want 200 got %d", code)
	}
	seedOEMEligibilityRow(t, db, identityRev, "ACTIVE")

	// ---- A02 negative auth: anonymous release-proposals -> 401 ----
	code, _ = doReq(t, router, "POST", "/api/v1/ota/oem/release-proposals",
		map[string]interface{}{"proposal_id": "P-ANON-" + suffix, "release_id": "REL-ANON-" + suffix,
			"supplier_id": supplierID, "identity_id": "SUPPLIER_ANON_" + suffix, "release_digest": digest}, "")
	if code != 401 {
		t.Fatalf("A02: anonymous release-proposals must 401, got %d", code)
	}
	sig5 := signLowSHex(privRev, "AEGIS-OTA-APPROVE\noem_approver_id="+oemRev+
		"\nidentity_id="+identityRev+"\nrelease_id="+releaseRev+"\nrelease_digest="+digest+
		"\nsupplier_id="+supplierID+"\npolicy_version=1")
	code, res = doReq(t, router, "POST", "/api/v1/ota/oem/approve",
		map[string]interface{}{"oem_approver_id": oemRev, "identity_id": identityRev,
			"release_id": releaseRev, "release_digest": digest, "supplier_id": supplierID,
			"policy_version": 1, "approval_id": "AP-" + releaseRev,
			"approval_public_key_pem": pubRev, "approval_signature_hex": sig5}, "")
	if code != 403 || !strings.Contains(resReason(res), "ELIGIBILITY_REVOKED") {
		t.Fatalf("case5: REVOKED OEM must DENY ELIGIBILITY_REVOKED, code=%d res=%v", code, res)
	}
}

func seedOEMEligibilityRow(t *testing.T, db *sql.DB, identityID, status string) {
	t.Helper()
	now := time.Now().UTC()
	if _, err := db.Exec(`
INSERT INTO eligibility_profiles (profile_id, subject_id, subject_type, domain, status, valid_from, valid_until, version, policy_version, profile_digest)
VALUES (?, ?, 'OEM_APPROVER', 'ota', ?, ?, DATE_ADD(?, INTERVAL 30 DAY), 1, 1, '0xhttp')`,
		"ep-"+identityID, identityID, status, now.Add(-24*time.Hour), now); err != nil {
		t.Fatalf("seed oem eligibility %s: %v", identityID, err)
	}
}

func resReason(res map[string]interface{}) string {
	if res == nil {
		return ""
	}
	if r, ok := res["reason"].(string); ok {
		return r
	}
	if r, ok := res["reason_code"].(string); ok {
		return r
	}
	b, _ := json.Marshal(res)
	return string(b)
}

// ---- crypto helpers (reuse the codebase low-S / SPKI discipline) ----

func keyPair(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate P-256 key: %v", err)
	}
	pubPEM, err := appcrypto.MarshalSPKIPEM(&priv.PublicKey)
	if err != nil {
		t.Fatalf("marshal SPKI PEM: %v", err)
	}
	return priv, pubPEM
}

// signLowSHex signs base producing hex ASN.1 DER low-S via the shared signer.
func signLowSHex(priv *ecdsa.PrivateKey, base string) string {
	sig, err := appcrypto.SignGatewaySignature(priv, base)
	if err != nil {
		panic("sign: " + err.Error())
	}
	return sig
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
