package http

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/http/handlers"
	"aegisdrive/cloud-api-go/internal/http/middleware"
)

// BACKEND-BUGFIX-WAVE-A A04 (R4): router authorization matrix. Walks the real
// production router and asserts:
//   - every protected mutation (POST/PATCH/DELETE) rejects unauthenticated
//     callers (401) — no mutation may silently accept anonymous input;
//   - every sensitive read endpoint rejects unauthenticated callers (401) and
//     rejects callers WITHOUT the required permission (403), while a caller
//     WITH the required permission passes the gate (code != 401).
//
// Public/self-authenticating routes (enrollment, OEM signature approval,
// supplier precheck, login, Besu permissioning proposals) are explicitly
// listed as exemptions with their reason. GOV-AUTHZ-04 (Besu permissioning
// POST without auth) is a separate finding NOT in BACKEND-BUGFIX-WAVE-A scope.

const matrixJWTSecret = "router-authz-matrix-test-secret"

func matrixRouter(t *testing.T) http.Handler {
	t.Helper()
	// A non-nil but unreachable DB: sql.Open is lazy (no connect), so handler
	// DB probes fail fast with an error instead of nil-panicking (e.g.
	// /runtime/matrix spawns a background refresh goroutine that pings h.DB).
	db, err := sql.Open("mysql", "matrix:matrix@tcp(127.0.0.1:1)/matrix?parseTime=true")
	if err != nil {
		t.Fatalf("open matrix db: %v", err)
	}
	h := &handlers.Handlers{
		DB:     db,
		Config: &config.Config{JWTSecret: matrixJWTSecret},
	}
	return NewRouter(h, nil, nil)
}

func mintMatrixJWT(t *testing.T, perms ...string) string {
	t.Helper()
	claims := middleware.AuthClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        "matrix-" + time.Now().UTC().Format("150405000"),
			Issuer:    "aegisdrive",
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		},
		Username:    "matrix-operator",
		Permissions: perms,
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString([]byte(matrixJWTSecret))
	if err != nil {
		t.Fatalf("sign matrix jwt: %v", err)
	}
	return s
}

func matrixDo(router http.Handler, method, path, token string) int {
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec.Code
}

// mutationsRequiringAuth: every mutation that must reject an anonymous caller.
//
// BACKEND-BUGFIX-WAVE-A-R1 (audit evidence completeness): the list is verified
// to enumerate ALL 55 protected production mutations (49 explicit
// RequirePermission + 2 Auth-group-only auth/logout + vehicles/register + 4
// GatewaySignature). Previously 4 evidence POST mutations (verify-chain /
// tamper-check / verify-integrity / verify-proof — all RequirePermission
// "evidence:read" in the production router) were missing from the mirror; the
// independent audit flagged 51/53/55 discrepancy. R1 closes it to 55/55.
var mutationsRequiringAuth = []struct{ method, path string }{
	{"POST", "/api/v1/auth/logout"},
	{"POST", "/api/v1/auth/users"},
	{"PATCH", "/api/v1/auth/users/{id}/status"},
	{"DELETE", "/api/v1/auth/users/{id}"},
	{"POST", "/api/v1/vehicles/register"},
	{"POST", "/api/v1/v2x/candidates/clear"},
	{"POST", "/api/v1/digital-key/authorizations"},
	{"POST", "/api/v1/digital-key/authorizations/{key_id}/revoke"},
	{"POST", "/api/v1/digital-key/offline-lease/issue"},
	{"POST", "/api/v1/digital-key/offline-lease/reconcile"},
	{"POST", "/api/v1/digital-key/ops/requests"},
	{"POST", "/api/v1/digital-key/ops/requests/{request_id}/decision"},
	{"POST", "/api/v1/digital-key/ops/grants/{grant_id}/revoke"},
	{"POST", "/api/v1/ota/releases/upload"},
	{"POST", "/api/v1/ota/releases/{release_id}/publish"},
	{"POST", "/api/v1/ota/releases/{release_id}/revoke"},
	{"POST", "/api/v1/ota/releases/{release_id}/anchor"},
	{"DELETE", "/api/v1/ota/releases/{release_id}"},
	{"POST", "/api/v1/ota/suppliers"},
	{"POST", "/api/v1/ota/oem/approvers"},
	{"POST", "/api/v1/ota/oem/release-proposals"},
	{"POST", "/api/v1/ota/ecus"},
	{"POST", "/api/v1/ota/ecus/bind-target"},
	{"POST", "/api/v1/ota/permits/pre-state"},
	{"POST", "/api/v1/ota/permits/issue"},
	{"POST", "/api/v1/ota/access-grants"},
	{"POST", "/api/v1/ota/campaigns"},
	{"POST", "/api/v1/ota/campaigns/{campaignId}/start"},
	{"POST", "/api/v1/ota/campaigns/{campaignId}/pause"},
	{"POST", "/api/v1/ota/campaigns/{campaignId}/revoke"},
	{"POST", "/api/v1/ota/campaigns/{campaignId}/actions"},
	{"POST", "/api/v1/ota/campaigns/precheck"},
	{"POST", "/api/v1/evidence/anchor"},
	{"POST", "/api/v1/evidence/batch-anchor"},
	{"POST", "/api/v1/evidence/recover-pending"},
	// R1: previously omitted evidence mutations — all wrapped with
	// RequirePermission("evidence:read") inside the Auth group in router.go.
	{"POST", "/api/v1/evidence/verify-chain"},
	{"POST", "/api/v1/evidence/tamper-check"},
	{"POST", "/api/v1/evidence/batches/{batchId}/verify-integrity"},
	{"POST", "/api/v1/evidence/batches/{batchId}/events/{evidenceId}/verify-proof"},
	{"POST", "/api/v1/governance/audit"},
	{"POST", "/api/v1/governance/entities/register"},
	{"POST", "/api/v1/governance/entities/{id}/revoke"},
	{"POST", "/api/v1/governance/authorizations/{id}/revoke"},
	{"POST", "/api/v1/governance/publishers/authorize"},
	{"POST", "/api/v1/governance/vehicles/authorize"},
	{"POST", "/api/v1/governance/ops/reputation/{subject_id}/checkpoint"},
	{"POST", "/api/v1/governance/ops/reputation/{subject_id}/event"},
	{"POST", "/api/v1/v2x/ops/candidates"},
	{"POST", "/api/v1/v2x/ops/candidates/{candidate_id}/action"},
	{"POST", "/api/v1/v2x/ops/candidates/{candidate_id}/support"},
	{"POST", "/api/v2/control/events"},
	// GatewaySignature-protected mutations (401 without a request signature).
	{"POST", "/api/v1/gateways/heartbeat"},
	{"POST", "/api/v1/evidence/events"},
	{"POST", "/api/v1/gateway/execution-result"},
	{"POST", "/api/v1/ota/releases/{release_id}/key-grant"},
}

// publicOrSelfAuthenticatingMutations: mutations that intentionally accept
// anonymous/self-authenticating callers. Each is documented.
var publicOrSelfAuthenticatingMutations = []struct{ method, path, why string }{
	{"POST", "/api/v1/gateways/enroll", "proof-of-possession verified inside the handler"},
	{"POST", "/api/v1/ota/oem/approve", "OEM_APPROVER signature verified inside the gate"},
	{"POST", "/api/v1/ota/suppliers/precheck-proposal", "supplier precheck (self-authenticating)"},
	{"POST", "/api/v1/auth/login", "public login"},
	{"POST", "/api/v1/besu/permissioning/nodes/propose-add", "GOV-AUTHZ-04 — separate finding, out of BACKEND-BUGFIX-WAVE-A scope"},
	{"POST", "/api/v1/besu/permissioning/nodes/propose-remove", "GOV-AUTHZ-04 — separate finding, out of BACKEND-BUGFIX-WAVE-A scope"},
}

// sensitiveReads: read endpoints that must require Auth + a specific
// permission. perm "" means Auth-only (still must reject anonymous).
var sensitiveReads = []struct{ method, path, perm string }{
	{"GET", "/api/v1/auth/roles", "user:manage"},
	{"GET", "/api/v1/auth/users", "user:manage"},
	{"GET", "/api/v1/auth/permissions", "user:manage"},
	{"GET", "/api/v1/fleet/vehicles", "fleet:read"},
	{"GET", "/api/v1/fleet/gateways", "fleet:read"},
	{"GET", "/api/v1/fleet/topology", "fleet:read"},
	{"GET", "/api/v1/fleet/live-status", "fleet:read"},
	{"GET", "/api/v1/fleet/gateway-bindings", "fleet:read"},
	{"GET", "/api/v1/fleet/status", "fleet:read"},
	{"GET", "/api/v1/fleet/ota-distribution", "fleet:read"},
	{"GET", "/api/v1/fleet/security-stream", "fleet:read"},
	{"GET", "/api/v1/gateways/{gateway_id}/runtime", "fleet:read"},
	{"GET", "/api/v1/runtime/matrix", "governance:read"},
	{"GET", "/api/v1/deployment/status", "governance:read"},
	{"GET", "/api/v1/ops/entities/{entity_id}/panorama", "governance:read"},
	{"GET", "/api/v1/operations/{operation_id}", "governance:read"},
	{"GET", "/api/v1/system/ops/health-matrix", "governance:read"},
	{"GET", "/api/v1/reports/runs", "audit:read"},
	{"GET", "/api/v1/reports/latest", "audit:read"},
	{"GET", "/api/v1/reports/files/{filename}", "audit:read"},
}

func TestRouterAuthzMatrix_MutationsRequireAuth(t *testing.T) {
	router := matrixRouter(t)
	for _, r := range mutationsRequiringAuth {
		code := matrixDo(router, r.method, r.path, "")
		if code != http.StatusUnauthorized {
			t.Errorf("%s %s: anonymous caller must get 401, got %d", r.method, r.path, code)
		}
	}
}

func TestRouterAuthzMatrix_SensitiveReadsRequireAuthAndPermission(t *testing.T) {
	router := matrixRouter(t)
	noPermTok := mintMatrixJWT(t, "v2x:read") // unrelated permission

	for _, r := range sensitiveReads {
		// 1. anonymous -> 401
		code := matrixDo(router, r.method, r.path, "")
		if code != http.StatusUnauthorized {
			t.Errorf("%s %s: anonymous must get 401, got %d", r.method, r.path, code)
		}
		// 2. authenticated but WITHOUT the required permission -> 403
		code = matrixDo(router, r.method, r.path, noPermTok)
		if code != http.StatusForbidden {
			t.Errorf("%s %s: missing %s permission must get 403, got %d", r.method, r.path, r.perm, code)
		}
		// 3. authenticated WITH the required permission -> passes auth (any
		// code != 401; handlers may 500 with nil DB — the gate is what matters).
		code = matrixDo(router, r.method, r.path, mintMatrixJWT(t, r.perm))
		if code == http.StatusUnauthorized || code == http.StatusForbidden {
			t.Errorf("%s %s: holder of %s must pass the gate, got %d", r.method, r.path, r.perm, code)
		}
	}
}
