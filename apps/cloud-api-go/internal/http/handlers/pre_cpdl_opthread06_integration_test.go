//go:build integration

// PRE-CPDL-OPTHREAD-06 (TASK-06) acceptance — governance business actions
// carry a STABLE canonical operation_id from entry:
//
//   - DK Online: CreateRequest -> Decide -> Grant -> Evidence all share ONE
//     operation (operationssvc canonical lifecycle; RECEIVED -> AUTHORIZING ->
//     AUTHORIZED | DENIED -> EXECUTING -> EXECUTED).
//   - V2X: the FINAL decision (MARK_TRUSTED / MARK_REJECTED) binds an
//     operation and persists it on v2x_candidates (support votes never do).
//   - Governance: Authorize* enters the operation ledger (grant persistence
//     itself is TASK-09).
//   - restart (fresh connection) preserves operation + request linkage.
//
// Real MySQL (aegisdrive_rm2_test @127.0.0.1:33308), real production
// AuthorizationHost, real HTTP routes. SERIAL (-p 1).
package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/canonical/operationstate"
	"aegisdrive/cloud-api-go/internal/application/operationssvc"
	"aegisdrive/cloud-api-go/internal/application/v2xopssvc"
	"aegisdrive/cloud-api-go/internal/authorization"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
)

// t6EnsureSchema applies pending migrations (up101 threads operation_id into
// digital_key_requests / v2x_candidates). Idempotent and fast — only pending
// versions run.
func t6EnsureSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	t.Setenv("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "integration-admin-test-pw")
	if err := migrations.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
}

// wireT6Host extends wireOpsHost with the operations ledger service so the
// governed handlers can thread canonical operations.
func wireT6Host(db *sql.DB) *Handlers {
	h := wireOpsHost(db)
	h.OperationSvc = operationssvc.NewService()
	return h
}

// t6OpIDFromResponse unwraps the response envelope's data.operation_id.
func t6OpIDFromResponse(out map[string]interface{}) string {
	data, _ := out["data"].(map[string]interface{})
	opID, _ := data["operation_id"].(string)
	return opID
}

func t6OpStatus(t *testing.T, db *sql.DB, opID string) string {
	t.Helper()
	var st string
	if err := db.QueryRowContext(context.Background(),
		"SELECT status FROM operations WHERE operation_id = ?", opID).Scan(&st); err != nil {
		t.Fatalf("read operation %s: %v", opID, err)
	}
	return st
}

// TestOpThread_DKOnline_OneOperationPerRequest — the DK online authorization
// is ONE operation from entry: create -> decide -> grant share the SAME
// operation_id, persisted on digital_key_requests, surviving restart.
func TestOpThread_DKOnline_OneOperationPerRequest(t *testing.T) {
	db := wireDB(t)
	wireClean(t, db)
	opsClean(t, db)
	t6EnsureSchema(t, db)
	t.Cleanup(func() { wireClean(t, db); opsClean(t, db) })
	h := wireT6Host(db)
	r := chi.NewRouter()
	r.Post("/digital-key/ops/requests", h.CreateDigitalKeyOpsRequest)
	r.Post("/digital-key/ops/requests/{request_id}/decision", h.DecideDigitalKeyOpsRequest)

	fx := newWireFixture("gw-t6-dk", "veh-t6-dk")
	wireSeedAuthority(t, db, fx, "digital_key", string(authorization.ActionDKControl))
	// Second capability (DK_UNLOCK) — additive, avoids re-inserting the
	// gateway identity (plain INSERT in wireSeedAuthority).
	if _, err := db.Exec("INSERT IGNORE INTO capability_epoch_records (record_id, subject_id, domain, capability_type, epoch, status, scope_json, valid_from, valid_until, policy_version) VALUES (?, ?, 'digital_key', ?, 1, 'ACTIVE', NULL, 0, 0, 1)", "cap-rec-"+fx.gw+"-u", fx.gw, string(authorization.ActionDKUnlock)); err != nil {
		t.Fatalf("seed DK_UNLOCK capability: %v", err)
	}
	if _, err := db.Exec("INSERT IGNORE INTO capability_heads (subject_id, domain, capability_type, current_epoch, current_status, current_record_id, updated_at) VALUES (?, 'digital_key', ?, 1, 'ACTIVE', ?, NOW())", fx.gw, string(authorization.ActionDKUnlock), "cap-rec-"+fx.gw+"-u"); err != nil {
		t.Fatalf("seed DK_UNLOCK head: %v", err)
	}

	// ---- CREATE: operation created + persisted on the request row ----
	envC := wireSignEnvelope(fx, strings.Repeat("71", 32), string(authorization.ActionDKControl), "DIGITAL_KEY", "t6-dkc-1")
	code, out := wireDoJSON(r, http.MethodPost, "/digital-key/ops/requests", envC, map[string]interface{}{
		"request_id": "t6-dk-1", "vehicle_id": fx.veh, "gateway_id": fx.gw,
		"requester_id": "sbj-t6-dk", "device_id": "dev-t6-dk",
		"requested_scopes": []string{"UNLOCK"},
		"valid_until":      time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		"reason":           "task06",
	})
	if code != http.StatusOK {
		t.Fatalf("create must ALLOW(200), got %d %v", code, out)
	}
	opID := t6OpIDFromResponse(out)
	if opID == "" {
		t.Fatalf("create must return operation_id: %v", out)
	}
	if n := wireCount(t, db, "SELECT COUNT(*) FROM digital_key_requests WHERE request_id='t6-dk-1' AND operation_id=?", opID); n != 1 {
		t.Fatalf("request.operation_id must be persisted (got %d)", n)
	}
	if st := t6OpStatus(t, db, opID); st != operationstate.Received {
		t.Fatalf("operation must start RECEIVED, got %s", st)
	}

	// ---- DECIDE APPROVE: same operation -> AUTHORIZED -> grant -> EXECUTED ----
	envD := wireSignEnvelope(fx, strings.Repeat("72", 32), string(authorization.ActionDKUnlock), "DIGITAL_KEY", "t6-dku-1")
	code, out = wireDoJSON(r, http.MethodPost, "/digital-key/ops/requests/t6-dk-1/decision", envD, map[string]interface{}{
		"decision": "APPROVE", "decided_by": "t6-operator", "decision_reason": "ok",
	})
	if code != http.StatusOK {
		t.Fatalf("decide approve must ALLOW(200), got %d %v", code, out)
	}
	if st := t6OpStatus(t, db, opID); st != operationstate.Executed {
		t.Fatalf("operation after grant must be EXECUTED, got %s", st)
	}

	// ---- RESTART: fresh connection preserves operation + linkage ----
	db2 := wireDB(t)
	defer db2.Close()
	if st := t6OpStatus(t, db2, opID); st != operationstate.Executed {
		t.Fatalf("restart: operation status lost, got %s", st)
	}
	if n := wireCount(t, db2, "SELECT COUNT(*) FROM digital_key_requests WHERE request_id='t6-dk-1' AND operation_id=?", opID); n != 1 {
		t.Fatalf("restart: request.operation_id lost")
	}

	// ---- DECIDE REJECT (second request): operation ends DENIED ----
	envC2 := wireSignEnvelope(fx, strings.Repeat("73", 32), string(authorization.ActionDKControl), "DIGITAL_KEY", "t6-dkc-2")
	code, out = wireDoJSON(r, http.MethodPost, "/digital-key/ops/requests", envC2, map[string]interface{}{
		"request_id": "t6-dk-2", "vehicle_id": fx.veh, "gateway_id": fx.gw,
		"requester_id": "sbj-t6-dk", "device_id": "dev-t6-dk",
		"requested_scopes": []string{"UNLOCK"},
		"valid_until":      time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		"reason":           "task06 reject",
	})
	if code != http.StatusOK {
		t.Fatalf("create(2) must ALLOW(200), got %d %v", code, out)
	}
	opID2 := t6OpIDFromResponse(out)
	if opID2 == "" {
		t.Fatalf("create(2) must return operation_id: %v", out)
	}
	envD2 := wireSignEnvelope(fx, strings.Repeat("74", 32), string(authorization.ActionDKUnlock), "DIGITAL_KEY", "t6-dku-2")
	code, out = wireDoJSON(r, http.MethodPost, "/digital-key/ops/requests/t6-dk-2/decision", envD2, map[string]interface{}{
		"decision": "REJECT", "decided_by": "t6-operator", "decision_reason": "no",
	})
	if code != http.StatusOK {
		t.Fatalf("decide reject must ALLOW(200), got %d %v", code, out)
	}
	if st := t6OpStatus(t, db, opID2); st != operationstate.Denied {
		t.Fatalf("rejected operation must end DENIED, got %s", st)
	}
}

// TestOpThread_V2XFinalDecisionBindsOperation — MARK_TRUSTED binds a governance
// operation persisted on v2x_candidates; support votes do NOT create one.
func TestOpThread_V2XFinalDecisionBindsOperation(t *testing.T) {
	db := wireDB(t)
	wireClean(t, db)
	opsClean(t, db)
	t6EnsureSchema(t, db)
	t.Cleanup(func() { wireClean(t, db); opsClean(t, db) })
	h := wireT6Host(db)
	r := chi.NewRouter()
	r.Post("/v2x/ops/candidates/{candidate_id}/action", h.PostV2XOpsCandidateAction)

	fx := newWireFixture("gw-t6-v2x", "veh-t6-v2x")
	wireSeedAuthority(t, db, fx, "v2x", string(authorization.ActionV2XConfirm))

	if _, err := h.V2XOpsSvc.IngestCandidate(context.Background(), db, v2xopssvc.IngestCandidateInput{
		CandidateID: "cand-t6-v2x", EventID: "evt-t6-v2x", SubjectID: "sbj-t6-v2x",
		VehicleID: fx.veh, GatewayID: fx.gw, EventType: "V2X_VEHICLE_BEHAVIOR",
		PayloadHash: "0x" + strings.Repeat("cd", 32), RiskLevel: "LOW", Threshold: 3,
	}); err != nil {
		t.Fatalf("seed candidate: %v", err)
	}

	env := wireSignEnvelope(fx, strings.Repeat("75", 32), string(authorization.ActionV2XConfirm), "V2X", "t6-v2x-1")
	code, out := wireDoJSON(r, http.MethodPost, "/v2x/ops/candidates/cand-t6-v2x/action", env,
		map[string]interface{}{"action": "MARK_TRUSTED", "decision_reason": "confirm"})
	if code != http.StatusOK {
		t.Fatalf("MARK_TRUSTED must ALLOW(200), got %d %v", code, out)
	}
	var opID string
	if err := db.QueryRowContext(context.Background(),
		"SELECT COALESCE(operation_id, '') FROM v2x_candidates WHERE candidate_id = 'cand-t6-v2x'").Scan(&opID); err != nil || opID == "" {
		t.Fatalf("candidate.operation_id must be persisted (err=%v)", err)
	}
	if st := t6OpStatus(t, db, opID); st != operationstate.Executed {
		t.Fatalf("v2x final-decision operation must end EXECUTED, got %s", st)
	}
}
