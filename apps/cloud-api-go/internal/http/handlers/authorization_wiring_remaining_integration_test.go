//go:build integration

// RM2-04P-WIRE — real-HTTP typed-authorization ingress wiring tests for the
// operator/domain business mutation handlers wired in the DK_ISSUE / DK_CONTROL
// / V2X_CONFIRM increment (tech-lead SCOPE RULING 2026-08-11: DECISION-B action
// mapping IS scope; DECISION-A "admin/ops keep JWT/RBAC" exemption applies only
// to real management CRUD, NOT domain business actions). The DK_UNLOCK /
// OTA_PERMIT_ISSUE wiring is proven by build + the shared helpers; the
// destructive and fail-closed proofs for DK_ISSUE / DK_CONTROL / V2X_CONFIRM
// are here, driving the PRODUCTION handlers through their REAL HTTP routes with
// the REAL production AuthorizationHost (NewProductionRuntime) against real
// MySQL (aegisdrive_rm2_test @127.0.0.1:33308).
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -p 1 -tags=integration -run 'TestDKIssueWiringHTTP|TestDKControlWiringHTTP|TestV2XConfirmWiringHTTP' ./internal/http/handlers/
package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/application/digitalkeyopssvc"
	"aegisdrive/cloud-api-go/internal/application/v2xopssvc"
	"aegisdrive/cloud-api-go/internal/authorityruntime"
	"aegisdrive/cloud-api-go/internal/authorization"
)

// wireOpsHost builds a Handlers with the real production AuthorizationHost AND
// the DK ops + V2X ops services so the governed operator/domain handlers can run
// their side effects after the typed-authorization gate.
func wireOpsHost(db *sql.DB) *Handlers {
	return &Handlers{
		DB:                db,
		Config:            wireConfig(),
		AuthorizationHost: authorityruntime.NewAuthorizationHost(authorityruntime.NewProductionRuntime(db)),
		V2XOpsSvc:         v2xopssvc.NewService(nil, nil),
		DigitalKeyOpsSvc:  digitalkeyopssvc.NewService(nil, nil),
	}
}

// opsClean extends wireClean with the DK/V2X operator-side tables this package
// touches (wireClean in the shared helper does not clear them).
func opsClean(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, q := range []string{
		`DELETE FROM digital_key_authorizations`,
		`DELETE FROM digital_key_requests`,
		`DELETE FROM digital_key_grants`,
		`DELETE FROM v2x_candidates`,
		`DELETE FROM v2x_candidate_supports`,
		`DELETE FROM ota_pre_state_snapshots`,
		`DELETE FROM ota_permits`,
		`DELETE FROM operator_audit_logs`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Logf("opsClean %s: %v", q, err)
		}
	}
	wireClean(t, db)
}

// TestDKIssueWiringHTTP — DK_ISSUE ingress gate (CreateDigitalKeyAuthorization):
// fail-closed BLOCKED on missing envelope (no authorization row, no decision);
// ACTIVE + valid envelope -> ALLOW + row persisted; capability N+1 SUSPENDED ->
// DENY, no new row (destructive proof, no irreversibly minted authorization).
func TestDKIssueWiringHTTP(t *testing.T) {
	db := wireDB(t)
	opsClean(t, db)
	t.Cleanup(func() { opsClean(t, db) })
	h := wireOpsHost(db)
	r := chi.NewRouter()
	r.Post("/digital-key/authorizations", h.CreateDigitalKeyAuthorization)

	base := map[string]interface{}{
		"authorization_id": "dka-wire-1",
		"key_id":           "key-wire-1",
		"subject_id":       "sbj-wire-1",
		"vehicle_id":       "veh-wire-dka",
		"gateway_id":       "gw-wire-dka",
		"scopes":           []string{"UNLOCK", "START"},
	}

	// 1) no signed envelope -> BLOCKED(503), no authorization row, no decision.
	code, out := wireDoJSON(r, http.MethodPost, "/digital-key/authorizations", nil, base)
	if code != http.StatusServiceUnavailable {
		t.Fatalf("missing envelope must be BLOCKED(503), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM digital_key_authorizations`); n != 0 {
		t.Fatalf("BLOCKED leg must not persist a DK authorization, got %d", n)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions`); n != 0 {
		t.Fatalf("BLOCKED leg must not persist a decision, got %d", n)
	}
	t.Log("DK_ISSUE gate fail-closed: missing envelope -> BLOCKED(503), no row, no decision")

	// 2) ACTIVE authority + valid envelope -> ALLOW(200) + authorization persisted.
	fx := newWireFixture("gw-wire-dka", "veh-wire-dka")
	wireSeedAuthority(t, db, fx, "digital_key", string(authorization.ActionDKIssue))
	op := strings.Repeat("61", 32)
	env := wireSignEnvelope(fx, op, string(authorization.ActionDKIssue), "DIGITAL_KEY", "nonce-dka-1")
	allowBefore := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision = 'ALLOW'`)
	code, out = wireDoJSON(r, http.MethodPost, "/digital-key/authorizations", env, base)
	if code != http.StatusOK {
		t.Fatalf("ACTIVE + valid envelope must ALLOW(200), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM digital_key_authorizations WHERE authorization_id = 'dka-wire-1'`); n != 1 {
		t.Fatalf("ALLOW leg must persist exactly one DK authorization, got %d", n)
	}
	allowAfter := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision = 'ALLOW'`)
	if allowAfter != allowBefore+1 {
		t.Fatalf("ALLOW decision must be persisted, before=%d after=%d", allowBefore, allowAfter)
	}
	var decID string
	if err := db.QueryRowContext(context.Background(),
		`SELECT decision_id FROM authorization_decisions WHERE operation_id = ? AND decision = 'ALLOW'`, op).Scan(&decID); err != nil {
		t.Fatalf("ALLOW decision must be keyed to caller operation_id: %v", err)
	}
	t.Logf("DK_ISSUE ALLOW: persisted decision=%s op=%s authorization=1", decID, op)

	// 3) destructive proof: capability N+1 SUSPENDED -> same typed request DENY, no new row.
	recID := "cap-rec-" + fx.gw + "-n2dk"
	if _, err := db.Exec(`INSERT INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version)
		VALUES (?, ?, 'digital_key', ?, 2, 'SUSPENDED', NULL, 0, 0, 1)`, recID, fx.gw, string(authorization.ActionDKIssue)); err != nil {
		t.Fatalf("insert capability N+1 SUSPENDED: %v", err)
	}
	if _, err := db.Exec(`UPDATE capability_heads
		SET current_epoch = 2, current_status = 'SUSPENDED', current_record_id = ?, updated_at = NOW()
		WHERE subject_id = ? AND domain = 'digital_key' AND capability_type = ?`, recID, fx.gw, string(authorization.ActionDKIssue)); err != nil {
		t.Fatalf("advance capability head to N+1 SUSPENDED: %v", err)
	}
	opDeny := strings.Repeat("62", 32)
	envDeny := wireSignEnvelope(fx, opDeny, string(authorization.ActionDKIssue), "DIGITAL_KEY", "nonce-dka-deny")
	code, out = wireDoJSON(r, http.MethodPost, "/digital-key/authorizations", envDeny, map[string]interface{}{
		"authorization_id": "dka-wire-deny",
		"key_id":           "key-wire-deny",
		"subject_id":       "sbj-wire-deny",
		"vehicle_id":       "veh-wire-dka",
		"gateway_id":       "gw-wire-dka",
		"scopes":           []string{"UNLOCK"},
	})
	if code == http.StatusOK {
		t.Fatalf("capability N+1 SUSPENDED must NOT ALLOW, got 200 %v", out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM digital_key_authorizations WHERE authorization_id = 'dka-wire-deny'`); n != 0 {
		t.Fatalf("DENY leg must not persist a DK authorization, got %d", n)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE operation_id = ? AND decision = 'ALLOW'`, opDeny); n != 0 {
		t.Fatalf("DENY leg must not persist an ALLOW decision, got %d", n)
	}
	t.Log("DK_ISSUE destructive proof: capability N+1 SUSPENDED -> DENY, no new authorization, no ALLOW")
}

// TestDKControlWiringHTTP — DK_CONTROL ingress gate (CreateDigitalKeyOpsRequest):
// fail-closed BLOCKED on missing envelope; ACTIVE + valid envelope -> ALLOW +
// request persisted; capability N+1 SUSPENDED -> DENY, no new request.
func TestDKControlWiringHTTP(t *testing.T) {
	db := wireDB(t)
	opsClean(t, db)
	t.Cleanup(func() { opsClean(t, db) })
	h := wireOpsHost(db)
	r := chi.NewRouter()
	r.Post("/digital-key/ops/requests", h.CreateDigitalKeyOpsRequest)

	base := map[string]interface{}{
		"request_id":       "dko-wire-1",
		"vehicle_id":       "veh-wire-dkc",
		"gateway_id":       "gw-wire-dkc",
		"requester_id":     "sbj-wire-dkc",
		"device_id":        "dev-wire-dkc",
		"requested_scopes": []string{"UNLOCK"},
		"valid_until":      time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		"reason":           "rm2-04p-wire control test",
	}

	// 1) no envelope -> BLOCKED(503), no request row, no decision.
	code, out := wireDoJSON(r, http.MethodPost, "/digital-key/ops/requests", nil, base)
	if code != http.StatusServiceUnavailable {
		t.Fatalf("missing envelope must be BLOCKED(503), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM digital_key_requests`); n != 0 {
		t.Fatalf("BLOCKED leg must not persist a DK request, got %d", n)
	}
	t.Log("DK_CONTROL gate fail-closed: missing envelope -> BLOCKED(503), no request")

	// 2) ACTIVE + valid envelope -> ALLOW(200) + request persisted.
	fx := newWireFixture("gw-wire-dkc", "veh-wire-dkc")
	wireSeedAuthority(t, db, fx, "digital_key", string(authorization.ActionDKControl))
	op := strings.Repeat("63", 32)
	env := wireSignEnvelope(fx, op, string(authorization.ActionDKControl), "DIGITAL_KEY", "nonce-dkc-1")
	code, out = wireDoJSON(r, http.MethodPost, "/digital-key/ops/requests", env, base)
	if code != http.StatusOK {
		t.Fatalf("ACTIVE + valid envelope must ALLOW(200), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM digital_key_requests WHERE request_id = 'dko-wire-1'`); n != 1 {
		t.Fatalf("ALLOW leg must persist exactly one DK request, got %d", n)
	}
	t.Log("DK_CONTROL ALLOW: request persisted after gate passed")

	// 3) destructive proof: capability N+1 SUSPENDED -> DENY, no new request.
	recID := "cap-rec-" + fx.gw + "-n2dkc"
	if _, err := db.Exec(`INSERT INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version)
		VALUES (?, ?, 'digital_key', ?, 2, 'SUSPENDED', NULL, 0, 0, 1)`, recID, fx.gw, string(authorization.ActionDKControl)); err != nil {
		t.Fatalf("insert capability N+1 SUSPENDED: %v", err)
	}
	if _, err := db.Exec(`UPDATE capability_heads
		SET current_epoch = 2, current_status = 'SUSPENDED', current_record_id = ?, updated_at = NOW()
		WHERE subject_id = ? AND domain = 'digital_key' AND capability_type = ?`, recID, fx.gw, string(authorization.ActionDKControl)); err != nil {
		t.Fatalf("advance capability head to N+1 SUSPENDED: %v", err)
	}
	opDeny := strings.Repeat("64", 32)
	envDeny := wireSignEnvelope(fx, opDeny, string(authorization.ActionDKControl), "DIGITAL_KEY", "nonce-dkc-deny")
	code, out = wireDoJSON(r, http.MethodPost, "/digital-key/ops/requests", envDeny, map[string]interface{}{
		"request_id":       "dko-wire-deny",
		"vehicle_id":       "veh-wire-dkc",
		"gateway_id":       "gw-wire-dkc",
		"requester_id":     "sbj-wire-dkc",
		"device_id":        "dev-wire-dkc",
		"requested_scopes": []string{"START"},
		"valid_until":      time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		"reason":           "deny leg",
	})
	if code == http.StatusOK {
		t.Fatalf("capability N+1 SUSPENDED must NOT ALLOW, got 200 %v", out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM digital_key_requests WHERE request_id = 'dko-wire-deny'`); n != 0 {
		t.Fatalf("DENY leg must not persist a DK request, got %d", n)
	}
	t.Log("DK_CONTROL destructive proof: capability N+1 SUSPENDED -> DENY, no new request")
}

// TestV2XConfirmWiringHTTP — V2X_CONFIRM ingress gate (PostV2XOpsCandidateAction
// MARK_TRUSTED): fail-closed BLOCKED on missing envelope (candidate state
// unchanged); ACTIVE + valid envelope -> ALLOW(200) candidate TRUSTED; capability
// N+1 SUSPENDED -> DENY, candidate not TRUSTED.
func TestV2XConfirmWiringHTTP(t *testing.T) {
	db := wireDB(t)
	opsClean(t, db)
	t.Cleanup(func() { opsClean(t, db) })
	h := wireOpsHost(db)
	r := chi.NewRouter()
	r.Post("/v2x/ops/candidates/{candidate_id}/action", h.PostV2XOpsCandidateAction)

	fx := newWireFixture("gw-wire-v2c", "veh-wire-v2c")
	wireSeedAuthority(t, db, fx, "v2x", string(authorization.ActionV2XConfirm))
	// Seed a CANDIDATE_PENDING candidate via the production service (no gate on
	// direct service call).
	if _, err := h.V2XOpsSvc.IngestCandidate(context.Background(), db, v2xopssvc.IngestCandidateInput{
		CandidateID: "cand-wire-v2c",
		EventID:     "evt-wire-v2c",
		SubjectID:   "sbj-wire-v2c",
		VehicleID:   fx.veh,
		GatewayID:   fx.gw,
		EventType:   "V2X_VEHICLE_BEHAVIOR",
		PayloadHash: "0x" + strings.Repeat("cd", 32),
		RiskLevel:   "LOW",
		Threshold:   3,
	}); err != nil {
		t.Fatalf("seed candidate: %v", err)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM v2x_candidates WHERE candidate_id = 'cand-wire-v2c' AND status = 'CANDIDATE_PENDING'`); n != 1 {
		t.Fatalf("candidate must be seeded CANDIDATE_PENDING, got %d", n)
	}

	// 1) no envelope -> BLOCKED(503), candidate stays CANDIDATE_PENDING.
	code, out := wireDoJSON(r, http.MethodPost, "/v2x/ops/candidates/cand-wire-v2c/action", nil,
		map[string]interface{}{"action": "MARK_TRUSTED", "decision_reason": "confirm"})
	if code != http.StatusServiceUnavailable {
		t.Fatalf("missing envelope must be BLOCKED(503), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM v2x_candidates WHERE candidate_id = 'cand-wire-v2c' AND status = 'TRUSTED'`); n != 0 {
		t.Fatalf("BLOCKED leg must not change candidate to TRUSTED, got %d", n)
	}
	t.Log("V2X_CONFIRM gate fail-closed: missing envelope -> BLOCKED(503), candidate unchanged")

	// 2) ACTIVE + valid envelope -> ALLOW(200) candidate TRUSTED.
	op := strings.Repeat("65", 32)
	env := wireSignEnvelope(fx, op, string(authorization.ActionV2XConfirm), "V2X", "nonce-v2c-1")
	allowBefore := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision = 'ALLOW'`)
	code, out = wireDoJSON(r, http.MethodPost, "/v2x/ops/candidates/cand-wire-v2c/action", env,
		map[string]interface{}{"action": "MARK_TRUSTED", "decision_reason": "confirm allow"})
	if code != http.StatusOK {
		t.Fatalf("ACTIVE + valid envelope must ALLOW(200), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM v2x_candidates WHERE candidate_id = 'cand-wire-v2c' AND status = 'TRUSTED'`); n != 1 {
		t.Fatalf("ALLOW leg must mark candidate TRUSTED, got %d", n)
	}
	allowAfter := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision = 'ALLOW'`)
	if allowAfter != allowBefore+1 {
		t.Fatalf("ALLOW decision must be persisted, before=%d after=%d", allowBefore, allowAfter)
	}
	var decID string
	if err := db.QueryRowContext(context.Background(),
		`SELECT decision_id FROM authorization_decisions WHERE operation_id = ? AND decision = 'ALLOW'`, op).Scan(&decID); err != nil {
		t.Fatalf("ALLOW decision must be keyed to caller operation_id: %v", err)
	}

	// 3) destructive proof: capability N+1 SUSPENDED -> DENY, candidate NOT newly
	// transitioned (a denied confirm must not flip TRUSTED back, and any new
	// candidate must not be trusted).
	recID := "cap-rec-" + fx.gw + "-n2v2c"
	if _, err := db.Exec(`INSERT INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version)
		VALUES (?, ?, 'v2x', ?, 2, 'SUSPENDED', NULL, 0, 0, 1)`, recID, fx.gw, string(authorization.ActionV2XConfirm)); err != nil {
		t.Fatalf("insert capability N+1 SUSPENDED: %v", err)
	}
	if _, err := db.Exec(`UPDATE capability_heads
		SET current_epoch = 2, current_status = 'SUSPENDED', current_record_id = ?, updated_at = NOW()
		WHERE subject_id = ? AND domain = 'v2x' AND capability_type = ?`, recID, fx.gw, string(authorization.ActionV2XConfirm)); err != nil {
		t.Fatalf("advance capability head to N+1 SUSPENDED: %v", err)
	}
	// Seed a second fresh candidate and try to confirm it -> must DENY.
	if _, err := h.V2XOpsSvc.IngestCandidate(context.Background(), db, v2xopssvc.IngestCandidateInput{
		CandidateID: "cand-wire-v2c-deny",
		EventID:     "evt-wire-v2c-deny",
		SubjectID:   "sbj-wire-v2c-deny",
		VehicleID:   fx.veh,
		GatewayID:   fx.gw,
		EventType:   "V2X_VEHICLE_BEHAVIOR",
		PayloadHash: "0x" + strings.Repeat("ef", 32),
		RiskLevel:   "LOW",
		Threshold:   3,
	}); err != nil {
		t.Fatalf("seed deny candidate: %v", err)
	}
	opDeny := strings.Repeat("66", 32)
	envDeny := wireSignEnvelope(fx, opDeny, string(authorization.ActionV2XConfirm), "V2X", "nonce-v2c-deny")
	code, out = wireDoJSON(r, http.MethodPost, "/v2x/ops/candidates/cand-wire-v2c-deny/action", envDeny,
		map[string]interface{}{"action": "MARK_TRUSTED", "decision_reason": "confirm deny"})
	if code == http.StatusOK {
		t.Fatalf("capability N+1 SUSPENDED must NOT ALLOW, got 200 %v", out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM v2x_candidates WHERE candidate_id = 'cand-wire-v2c-deny' AND status = 'TRUSTED'`); n != 0 {
		t.Fatalf("DENY leg must not mark deny candidate TRUSTED, got %d", n)
	}
	t.Log("V2X_CONFIRM destructive proof: capability N+1 SUSPENDED -> DENY, no new TRUSTED candidate")
}

// ===========================================================================
// GAP-3 (audit-round-2/round-3 finding): independent N+1 destructive proofs
// for the two remaining governed endpoints that the closing suite had only
// "build/vet + shared-pattern" coverage for — DK_UNLOCK
// (DecideDigitalKeyOpsRequest) and OTA_PERMIT_ISSUE (IssueOTAPermit). Each
// drives the REAL production handler through its REAL HTTP route against the
// REAL production AuthorizationHost (NewProductionRuntime) + real MySQL,
// proving the card's §6 destructive property on the endpoint itself:
//
//	valid envelope over ACTIVE authority -> ALLOW / 200 + persisted side effect
//	-> ADR-001 twin-table CAS advances the capability to epoch N+1 SUSPENDED
//	-> same-type request -> DENY, no new irreversible business row, no ALLOW
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -p 1 -tags=integration -run 'TestDKUnlockWiringHTTP|TestOTAPermitIssueWiringHTTP' ./internal/http/handlers/
// ===========================================================================

// seedDKRequest inserts a digital_key_requests row so DecideDigitalKeyOpsRequest
// can resolve the gate actor/resource via GetRequestDetail.
func seedDKRequest(t *testing.T, db *sql.DB, reqID string, fx *wireFixture) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO digital_key_requests
		(request_id, vehicle_id, gateway_id, requester_id, device_id,
		 requested_scopes, valid_until, reason, risk_level, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, CAST(? AS JSON), ?, 'rm2 gap3', 'UNKNOWN', 'REQUEST_CREATED', NOW(), NOW())`,
		reqID, fx.veh, fx.gw, "sbj-"+reqID, "dev-"+reqID,
		`["UNLOCK"]`, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatalf("seed DK request %s: %v", reqID, err)
	}
}

// TestDKUnlockWiringHTTP — DK_UNLOCK ingress gate
// (POST /digital-key/ops/requests/{request_id}/decision):
//  1. missing envelope -> BLOCKED(503), no decision, request unchanged
//     (fail-closed, never a fabricated ALLOW);
//  2. ACTIVE authority + valid envelope -> ALLOW(200), request approved + one
//     digital_key_grants row minted, decision keyed to caller op;
//  3. destructive proof: capability N+1 SUSPENDED -> same-type request
//     DENY(403), request NOT transitioned to approved, no new grant, no ALLOW.
func TestDKUnlockWiringHTTP(t *testing.T) {
	db := wireDB(t)
	opsClean(t, db)
	t.Cleanup(func() { opsClean(t, db) })
	h := wireOpsHost(db)
	r := chi.NewRouter()
	r.Post("/digital-key/ops/requests/{request_id}/decision", h.DecideDigitalKeyOpsRequest)

	fx := newWireFixture("gw-wire-dku", "veh-wire-dku")
	wireSeedAuthority(t, db, fx, "digital_key", string(authorization.ActionDKUnlock))
	seedDKRequest(t, db, "dku-req-allow", fx)
	seedDKRequest(t, db, "dku-req-deny", fx)

	// 1) fail-closed: no envelope -> BLOCKED(503), no decision.
	code, out := wireDoJSON(r, http.MethodPost, "/digital-key/ops/requests/dku-req-allow/decision", nil,
		map[string]interface{}{"decision": "APPROVE", "decided_by": "ops"})
	if code != http.StatusServiceUnavailable {
		t.Fatalf("missing envelope must be BLOCKED(503), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions`); n != 0 {
		t.Fatalf("BLOCKED leg must not persist a decision, got %d", n)
	}
	t.Log("DK_UNLOCK gate fail-closed: missing envelope -> BLOCKED(503), no decision")

	// 2) ACTIVE + valid envelope -> ALLOW(200), request approved + grant minted.
	opAllow := strings.Repeat("7a", 32)
	envAllow := wireSignEnvelope(fx, opAllow, string(authorization.ActionDKUnlock), "DIGITAL_KEY", "nonce-dku-allow")
	allowBefore := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision='ALLOW'`)
	code, out = wireDoJSON(r, http.MethodPost, "/digital-key/ops/requests/dku-req-allow/decision", envAllow,
		map[string]interface{}{"decision": "APPROVE", "decided_by": "ops", "decision_reason": "gap3 allow"})
	if code != http.StatusOK {
		t.Fatalf("ACTIVE + valid envelope must ALLOW(200), got %d %v", code, out)
	}
	allowAfter := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision='ALLOW'`)
	if allowAfter != allowBefore+1 {
		t.Fatalf("ALLOW decision must be persisted, before=%d after=%d", allowBefore, allowAfter)
	}
	var decID string
	if err := db.QueryRowContext(context.Background(),
		`SELECT decision_id FROM authorization_decisions WHERE operation_id=? AND decision='ALLOW'`, opAllow).Scan(&decID); err != nil {
		t.Fatalf("ALLOW decision must be keyed to caller operation_id: %v", err)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM digital_key_grants g JOIN digital_key_requests r ON r.grant_id=g.grant_id WHERE r.request_id='dku-req-allow'`); n != 1 {
		t.Fatalf("ALLOW leg must mint exactly one grant for dku-req-allow, got %d", n)
	}
	t.Logf("DK_UNLOCK ALLOW: persisted decision=%s op=%s + grant minted", decID, opAllow)

	// 3) destructive proof: capability N+1 SUSPENDED -> same-type request DENY.
	recID := "cap-rec-" + fx.gw + "-n2dku"
	if _, err := db.Exec(`INSERT INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version)
		VALUES (?, ?, 'digital_key', ?, 2, 'SUSPENDED', NULL, 0, 0, 1)`,
		recID, fx.gw, string(authorization.ActionDKUnlock)); err != nil {
		t.Fatalf("insert capability N+1 SUSPENDED: %v", err)
	}
	if _, err := db.Exec(`UPDATE capability_heads
		SET current_epoch=2, current_status='SUSPENDED', current_record_id=?, updated_at=NOW()
		WHERE subject_id=? AND domain='digital_key' AND capability_type=?`,
		recID, fx.gw, string(authorization.ActionDKUnlock)); err != nil {
		t.Fatalf("advance capability head to N+1 SUSPENDED: %v", err)
	}
	opDeny := strings.Repeat("7b", 32)
	envDeny := wireSignEnvelope(fx, opDeny, string(authorization.ActionDKUnlock), "DIGITAL_KEY", "nonce-dku-deny")
	code, out = wireDoJSON(r, http.MethodPost, "/digital-key/ops/requests/dku-req-deny/decision", envDeny,
		map[string]interface{}{"decision": "APPROVE", "decided_by": "ops", "decision_reason": "gap3 deny"})
	if code == http.StatusOK {
		t.Fatalf("capability N+1 SUSPENDED must NOT ALLOW, got 200 %v", out)
	}
	if code != http.StatusForbidden {
		t.Fatalf("capability SUSPENDED must be DENY(403), got %d %v", code, out)
	}
	var denyStatus string
	_ = db.QueryRow(`SELECT status FROM digital_key_requests WHERE request_id='dku-req-deny'`).Scan(&denyStatus)
	if denyStatus == "APPROVED" || denyStatus == "GRANT_CREATED" {
		t.Fatalf("DENY leg must not transition the request to approved, got %q", denyStatus)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM digital_key_grants g JOIN digital_key_requests r ON r.grant_id=g.grant_id WHERE r.request_id='dku-req-deny'`); n != 0 {
		t.Fatalf("DENY leg must not mint a grant for dku-req-deny, got %d", n)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE operation_id=? AND decision='ALLOW'`, opDeny); n != 0 {
		t.Fatalf("DENY leg must not persist an ALLOW decision, got %d", n)
	}
	t.Log("DK_UNLOCK destructive proof: capability N+1 SUSPENDED -> DENY(403), no new grant, no ALLOW")
}

// otaPermitFixture seeds the full RM2-07D OTA authority chain (minus the RM2
// typed capability, which wireSeedAuthority provides) so IssueOTAPermit can
// actually mint a permit on the ALLOW leg.
type otaPermitFixture struct {
	sup, oem, rel, target, ap, ps, decID string
}

func seedOTAPermitChain(t *testing.T, db *sql.DB, fx *wireFixture, op string) *otaPermitFixture {
	t.Helper()
	of := &otaPermitFixture{
		sup: "SUP-C", oem: "OEM-C", rel: "REL-C",
		target: "TGT-C", ap: "AP-C", ps: "PS-C", decID: "DEC-C",
	}
	now := time.Now().UTC()
	ckptHex := "ab" + strings.Repeat("cd", 31) // 64-hex checkpoint id
	// FINALIZED KERI checkpoint (B3).
	if _, err := db.Exec(`INSERT INTO key_state_checkpoints
		(checkpoint_id, subject_id, aid, sequence_number, event_digest, current_control_key_hash, state_digest, status)
		VALUES (UNHEX(?), 'SUB', 'AID', 1, '0xe', '0xk', '0xs', 'FINALIZED') ON DUPLICATE KEY UPDATE status='FINALIZED'`,
		ckptHex); err != nil {
		t.Fatalf("seed checkpoint: %v", err)
	}
	// Active supplier + OEM approver.
	if _, err := db.Exec(`INSERT INTO ota_suppliers (supplier_id, identity_id, status) VALUES (?, ?, 'ACTIVE') ON DUPLICATE KEY UPDATE status='ACTIVE'`, of.sup, "SI-"+of.sup); err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO ota_approvers (oem_approver_id, identity_id, status) VALUES (?, ?, 'ACTIVE') ON DUPLICATE KEY UPDATE status='ACTIVE'`, of.oem, "OI-"+of.oem); err != nil {
		t.Fatalf("seed approver: %v", err)
	}
	// Release proposal + approved approval.
	if _, err := db.Exec(`INSERT INTO ota_release_proposals
		(proposal_id, release_id, supplier_id, identity_id, release_digest, status)
		VALUES (?, ?, ?, ?, ?, 'APPROVED') ON DUPLICATE KEY UPDATE status='APPROVED'`,
		"prop-"+of.rel, of.rel, of.sup, "SI-"+of.sup, "0x"+of.rel); err != nil {
		t.Fatalf("seed release proposal: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO ota_release_approvals
		(approval_id, release_id, supplier_id, release_digest, policy_version, oem_approver_id, identity_id, decision, approval_replay_guard)
		VALUES (?, ?, ?, ?, 1, ?, ?, 'APPROVED', CONCAT(?, ',', ?)) ON DUPLICATE KEY UPDATE decision='APPROVED'`,
		of.ap, of.rel, of.sup, "0x"+of.rel, of.oem, "OI-"+of.oem, of.rel, of.sup); err != nil {
		t.Fatalf("seed release approval: %v", err)
	}
	// Target ECU BOUND to the release + supplier.
	if _, err := db.Exec(`INSERT INTO ota_target_ecus
		(target_id, release_id, release_digest, supplier_id, target_vehicle, target_ecu,
		 hardware_profile_sha256, from_version, to_version, compatibility_digest, status)
		VALUES (?, ?, ?, ?, ?, 'ecu-adas', '0xhw', '1.0.0', '1.1.0', '0xcompat', 'BOUND')
		ON DUPLICATE KEY UPDATE status='BOUND'`,
		of.target, of.rel, "0x"+of.rel, of.sup, fx.veh); err != nil {
		t.Fatalf("seed target ecu: %v", err)
	}
	// ALLOW authorization decision (OTA_PERMIT_ISSUE) keyed to caller op,
	// capability_ref pinned to epoch 1 = the pre-state capability_epoch.
	refs := `{"control_state_ref":"0xctl","identity_ref":"0xid","binding_refs":["b:1"],"eligibility_ref":"elig:1","capability_ref":"1","trust_ref":"0xt","risk_ref":"0xr"}`
	snapDigest := "0x" + strings.Repeat("c", 64)
	if _, err := db.Exec(`INSERT IGNORE INTO authority_snapshots
		(snapshot_id, operation_id, control_digest, capability_digest, policy_version, decision, reason_root, snapshot_digest)
		VALUES (?, ?, '0xctl', '0xcap', 'v1', 'ALLOW', '0xreason', ?)`,
		"snap-"+of.decID, op, snapDigest); err != nil {
		t.Fatalf("seed authority snapshot: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO authorization_decisions
		(decision_id, operation_id, action_type, decision, refs_json, authority_snapshot_digest, policy_version, created_at)
		VALUES (?, ?, 'OTA_PERMIT_ISSUE', 'ALLOW', ?, ?, 'v1', ?)
		ON DUPLICATE KEY UPDATE decision='ALLOW'`,
		of.decID, "DECISION-OP-1", refs, snapDigest, now); err != nil {
		t.Fatalf("seed decision: %v", err)
	}
	// Pre-state RECORDED for the permit gate + HTTP gate actor/resolution.
	if _, err := db.Exec(`INSERT INTO ota_pre_state_snapshots
		(pre_state_id, operation_id, vehicle_id, gateway_id, capability_epoch, eligibility_version,
		 kernel_state_digest, control_checkpoint_ref, authority_snapshot_digest, status, expires_at)
		VALUES (?, ?, ?, ?, 1, 'elig:1', '0xkernel', ?, ?, 'RECORDED', ?)
		ON DUPLICATE KEY UPDATE status='RECORDED'`,
		of.ps, "PSOP-"+op[:8], fx.veh, fx.gw, "0x"+ckptHex, snapDigest, now.Add(30*time.Minute)); err != nil {
		t.Fatalf("seed pre-state: %v", err)
	}
	return of
}

// TestOTAPermitIssueWiringHTTP — OTA_PERMIT_ISSUE ingress gate
// (POST /ota/permits/issue):
//  1. missing envelope -> BLOCKED(503), no permit, no decision;
//  2. ACTIVE authority + valid envelope + full 07D chain -> ALLOW(200) +
//     one ota_permits row persisted, decision keyed to caller op;
//  3. destructive proof: OTA_PERMIT_ISSUE capability N+1 SUSPENDED ->
//     same-type request DENY(403), no new permit row, no ALLOW decision.
func TestOTAPermitIssueWiringHTTP(t *testing.T) {
	db := wireDB(t)
	opsClean(t, db)
	t.Cleanup(func() { opsClean(t, db) })
	h := wireOpsHost(db)
	h.OTAPermitSigner = authorityruntime.MustPermitSigner("")
	r := chi.NewRouter()
	r.Post("/ota/permits/issue", h.IssueOTAPermit)

	fx := newWireFixture("gw-wire-opi", "veh-wire-opi")
	wireSeedAuthority(t, db, fx, "ota", string(authorization.ActionOTAPermitIssue))
	allowOp := strings.Repeat("8a", 32)
	of := seedOTAPermitChain(t, db, fx, allowOp)

	permitPayload := func(op string) map[string]interface{} {
		return map[string]interface{}{
			"permit_id": "permit-" + op, "operation_id": op,
			"authorization_decision_id": of.decID, "target_ecu_id": of.target,
			"release_id": of.rel, "release_approval_id": of.ap, "pre_state_id": of.ps,
			"supplier_id": of.sup, "oem_approver_id": of.oem, "policy_version": "v1",
			"binding_versions": []string{"b:1"}, "restrictions": []string{"r:ota"},
		}
	}

	// 1) fail-closed: no envelope -> BLOCKED(503), no permit, no decision.
	code, out := wireDoJSON(r, http.MethodPost, "/ota/permits/issue", nil, permitPayload(allowOp+"-blocked"))
	if code != http.StatusServiceUnavailable {
		t.Fatalf("missing envelope must be BLOCKED(503), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM ota_permits`); n != 0 {
		t.Fatalf("BLOCKED leg must not persist a permit, got %d", n)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE operation_id=?`, allowOp+"-blocked"); n != 0 {
		t.Fatalf("BLOCKED leg must not persist a decision, got %d", n)
	}
	t.Log("OTA_PERMIT_ISSUE gate fail-closed: missing envelope -> BLOCKED(503), no permit, no decision")

	// 2) ACTIVE + valid envelope + full chain -> ALLOW(200) + permit persisted.
	envAllow := wireSignEnvelope(fx, allowOp, string(authorization.ActionOTAPermitIssue), "OTA", "nonce-opi-allow")
	origCount := wireCount(t, db, `SELECT COUNT(*) FROM ota_permits`)
	allowBefore := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision='ALLOW'`)
	code, out = wireDoJSON(r, http.MethodPost, "/ota/permits/issue", envAllow, permitPayload(allowOp))
	if code != http.StatusOK {
		t.Fatalf("ACTIVE + valid envelope must ALLOW(200), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM ota_permits`); n != origCount+1 {
		t.Fatalf("ALLOW leg must persist exactly one new permit, before=%d after=%d", origCount, n)
	}
	allowAfter := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE decision='ALLOW'`)
	if allowAfter != allowBefore+1 {
		t.Fatalf("ALLOW decision must be persisted, before=%d after=%d", allowBefore, allowAfter)
	}
	var decID string
	if err := db.QueryRowContext(context.Background(),
		`SELECT decision_id FROM authorization_decisions WHERE operation_id=? AND decision='ALLOW'`, allowOp).Scan(&decID); err != nil {
		t.Fatalf("ALLOW decision must be keyed to caller operation_id: %v", err)
	}
	t.Logf("OTA_PERMIT_ISSUE ALLOW: permit persisted, decision=%s op=%s", decID, allowOp)

	// 3) destructive proof: OTA_PERMIT_ISSUE capability N+1 SUSPENDED -> DENY.
	// The same pre-state is reused (the HTTP gate resolves the actor from it);
	// the typed capability head for the gateway is what moves to N+1 SUSPENDED,
	// so the authorizeOperation gate DENYs BEFORE IssuePermit (no new permit).
	denyOp := strings.Repeat("8b", 32)
	recID := "cap-rec-" + fx.gw + "-n2opi"
	if _, err := db.Exec(`INSERT INTO capability_epoch_records
		(record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version)
		VALUES (?, ?, 'ota', ?, 2, 'SUSPENDED', NULL, 0, 0, 1)`,
		recID, fx.gw, string(authorization.ActionOTAPermitIssue)); err != nil {
		t.Fatalf("insert capability N+1 SUSPENDED: %v", err)
	}
	if _, err := db.Exec(`UPDATE capability_heads
		SET current_epoch=2, current_status='SUSPENDED', current_record_id=?, updated_at=NOW()
		WHERE subject_id=? AND domain='ota' AND capability_type=?`,
		recID, fx.gw, string(authorization.ActionOTAPermitIssue)); err != nil {
		t.Fatalf("advance capability head to N+1 SUSPENDED: %v", err)
	}
	envDeny := wireSignEnvelope(fx, denyOp, string(authorization.ActionOTAPermitIssue), "OTA", "nonce-opi-deny")
	beforeDenyPermits := wireCount(t, db, `SELECT COUNT(*) FROM ota_permits`)
	code, out = wireDoJSON(r, http.MethodPost, "/ota/permits/issue", envDeny, permitPayload(denyOp))
	if code == http.StatusOK {
		t.Fatalf("capability N+1 SUSPENDED must NOT ALLOW, got 200 %v", out)
	}
	if code != http.StatusForbidden {
		t.Fatalf("capability SUSPENDED must be DENY(403), got %d %v", code, out)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM ota_permits`); n != beforeDenyPermits {
		t.Fatalf("DENY leg must not persist a new permit, before=%d after=%d", beforeDenyPermits, n)
	}
	if n := wireCount(t, db, `SELECT COUNT(*) FROM authorization_decisions WHERE operation_id=? AND decision='ALLOW'`, denyOp); n != 0 {
		t.Fatalf("DENY leg must not persist an ALLOW decision, got %d", n)
	}
	t.Log("OTA_PERMIT_ISSUE destructive proof: capability N+1 SUSPENDED -> DENY(403), no new permit, no ALLOW")
}
