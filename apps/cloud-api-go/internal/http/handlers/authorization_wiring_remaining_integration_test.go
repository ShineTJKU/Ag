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
		V2XOpsSvc:         v2xopssvc.NewService(nil),
		DigitalKeyOpsSvc:  digitalkeyopssvc.NewService(nil),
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
