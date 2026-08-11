//go:build integration

package handlers

// execution_result_ingress_integration_test.go — RM2-INT-GWV2 (a2) real-DB
// integration proof for the cloud POST /api/v1/gateway/execution-result ingress
// (the AegisTrust evidence/result side of the Gateway-v2 execution plane).
//
// It runs the REAL production route with the REAL GatewaySignature middleware
// (ECDSA P-256 request signature over the canonical base) against REAL MySQL
// (aegisdrive_rm2_test @127.0.0.1:33308). It proves:
//   1. a signed valid GatewayExecutionResult -> 200 + evidence_events row +
//      operation advanced to EVIDENCED (fail-open is impossible);
//   2. execution_provider != SIMULATED -> 422 (no real-ECU result accepted);
//   3. state not EXECUTED/FAILED -> 422 (terminal-only envelope);
//   4. body gateway_id not matching the signed identity -> 403 (never trust
//      body identity alone); and
//   5. an unsigned request -> 401 (fail-closed auth).
//
// Usage:
//   $env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//   go test -p 1 -tags=integration -run TestExecutionResultIngress ./internal/http/handlers/
import (
	"bytes"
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
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/application/evidencesvc"
	"aegisdrive/cloud-api-go/internal/application/operationssvc"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

type exrFixture struct {
	gw, veh string
	priv    *ecdsa.PrivateKey
	pemPKIX string
}

func newExRFixture(gw, veh string) *exrFixture {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	spki, _ := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	pemPKIX := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: spki}))
	return &exrFixture{gw: gw, veh: veh, priv: priv, pemPKIX: pemPKIX}
}

// insertGatewayIdentity enrolls the gateway in gateway_identities as ACTIVE so
// the GatewaySignature middleware can verify a request signed by fx.priv. It
// mirrors kgSeedAuthority in the key-grant wiring suite.
func insertGatewayIdentity(t *testing.T, db *sql.DB, gw, pemPKIX string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO gateway_identities
		(gateway_id, identity_id, public_key_pem, key_algorithm, key_status, status, binding_status, trust_status, fingerprint)
		VALUES (?, ?, ?, 'ECDSA_P256', 'ACTIVE', 'ACTIVE', 'ACTIVE', 'VERIFIED', NULL)`,
		gw, gw, pemPKIX); err != nil {
		t.Fatalf("seed gateway identity: %v", err)
	}
}

// exrHandler builds a Handlers wired with the real OperationSvc + EvidenceService
// needed by PostExecutionResult, plus the DB for GatewaySignature.
func exrHandler(t *testing.T, db *sql.DB) *Handlers {
	t.Helper()
	return &Handlers{
		DB:              db,
		Config:          wireConfig(),
		OperationSvc:    operationssvc.NewService(),
		EvidenceService: evidencesvc.NewEvidenceService(),
	}
}

// exrRouter mirrors the real router route with the GatewaySignature middleware.
func exrRouter(h *Handlers) http.Handler {
	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(middleware.GatewaySignature(h.DB))
		r.Post("/gateway/execution-result", h.PostExecutionResult)
	})
	return r
}

// exrSignAndPost drives a real signed request exactly as the Gateway does and
// returns status + decoded body.
func exrSignAndPost(rt http.Handler, fx *exrFixture, body map[string]interface{}, gatewayIDOverride, vehicleIDOverride string) (int, map[string]interface{}) {
	raw, _ := json.Marshal(body)
	path := "/gateway/execution-result"
	tsStr := strconv.FormatInt(time.Now().Unix(), 10)
	nonce := fmt.Sprintf("%d-%s", time.Now().UnixNano(), strings.Repeat("ef", 8))
	sum := sha256.Sum256(raw)
	bodyHash := hex.EncodeToString(sum[:])
	gw := fx.gw
	veh := fx.veh
	if gatewayIDOverride != "" {
		gw = gatewayIDOverride
	}
	if vehicleIDOverride != "" {
		veh = vehicleIDOverride
	}
	base := appcrypto.RequestSigningBase(http.MethodPost, path, bodyHash, veh, gw, "", tsStr, nonce)
	sig, _ := appcrypto.SignGatewaySignature(fx.priv, base)

	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Aegis-Vehicle-Id", veh)
	req.Header.Set("X-Aegis-Gateway-Id", gw)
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

func TestExecutionResultIngress(t *testing.T) {
	db := wireDB(t)
	wireClean(t, db)
	t.Cleanup(func() { wireClean(t, db) })

	h := exrHandler(t, db)
	rt := exrRouter(h)

	fx := newExRFixture("gw-exr-1", "veh-exr-1")
	insertGatewayIdentity(t, db, fx.gw, fx.pemPKIX)

	validOp := strings.Repeat("5b", 32)
	preCount := wireCount(t, db, `SELECT COUNT(*) FROM evidence_events WHERE operation_id = ?`, validOp)

	// 1) unsigned request -> 401 (GatewaySignature rejects a request with no sig headers).
	raw, _ := json.Marshal(map[string]interface{}{"operation_id": validOp, "domain": "OTA"})
	req := httptest.NewRequest(http.MethodPost, "/gateway/execution-result", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unsigned must be 401, got %d", rec.Code)
	}
	t.Log("unsigned request -> 401 (fail-closed auth)")

	// 2) invalid execution_provider -> 422, nothing persisted.
	code, _ := exrSignAndPost(rt, fx, map[string]interface{}{
		"operation_id": validOp, "domain": "OTA", "state": "EXECUTED", "execution_provider": "REAL_ECU",
	}, "", "")
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("REAL_ECU provider must be 422, got %d", code)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM evidence_events WHERE operation_id = ?`, validOp); n != preCount {
		t.Fatalf("REAL_ECU leg must not persist evidence, got %d rows (pre=%d)", n, preCount)
	}
	t.Log("execution_provider != SIMULATED -> 422, no evidence persisted")

	// 3) invalid terminal state -> 422.
	code, _ = exrSignAndPost(rt, fx, map[string]interface{}{
		"operation_id": validOp, "domain": "OTA", "state": "AUTHORIZED", "execution_provider": "SIMULATED",
	}, "", "")
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("AUTHORIZED state must be 422, got %d", code)
	}
	t.Log("state not EXECUTED/FAILED -> 422")

	// 4) body gateway_id mismatch -> 403 (never trust body identity alone).
	code, _ = exrSignAndPost(rt, fx, map[string]interface{}{
		"operation_id": validOp, "domain": "OTA", "state": "EXECUTED", "execution_provider": "SIMULATED",
		"gateway_id": "gw-imposter",
	}, "", "")
	if code != http.StatusForbidden {
		t.Fatalf("gateway_id mismatch must be 403, got %d", code)
	}
	t.Log("body gateway_id mismatch -> 403 (identity bound to signature)")

	// 5) valid SIMULATED EXECUTED -> 200 + evidence row + operation EVIDENCED.
	code, out := exrSignAndPost(rt, fx, map[string]interface{}{
		"operation_id": validOp, "domain": "OTA", "state": "EXECUTED", "execution_provider": "SIMULATED",
		"execution_outcome":  "INSTALLED",
		"execution_evidence": map[string]interface{}{"provider": "SIMULATED"},
	}, "", "")
	if code != http.StatusOK {
		t.Fatalf("valid result must be 200, got %d body=%v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM evidence_events WHERE operation_id = ?`, validOp); n != preCount+1 {
		t.Fatalf("valid leg must persist exactly 1 evidence row, got %d (pre=%d)", n, preCount)
	}
	opState := ""
	_ = db.QueryRow(`SELECT status FROM operations WHERE operation_id = ?`, validOp).Scan(&opState)
	if opState != "EVIDENCED" {
		t.Fatalf("operation must reach EVIDENCED, got %q", opState)
	}
	t.Log("valid SIMULATED EXECUTED -> 200, 1 evidence row, operation EVIDENCED")
}
