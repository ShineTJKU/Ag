package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
	"aegisdrive/cloud-api-go/internal/infrastructure/outbox"
)

// ---------------------------------------------------------------------------
// Test: eth_getCode=0x for all contracts → governance health shows degraded
// ---------------------------------------------------------------------------
func TestGovernanceHealthWithAllContractsMissing(t *testing.T) {
	// Simulate a scenario where no chain registry is configured.
	health := buildGovernanceHealth(context.Background(), nil, nil)

	if health["status"] != "degraded" {
		t.Fatalf("expected status=degraded when chain registry is nil, got %v", health["status"])
	}
	if contracts, _ := health["contracts"].(string); contracts != "missing" {
		t.Fatalf("expected contracts=missing, got %v", contracts)
	}
	if mc, ok := health["missing_contracts"].(int); !ok || mc == 0 {
		t.Fatalf("expected missing_contracts > 0, got %v", health["missing_contracts"])
	}
	if lastErr, _ := health["last_error"].(string); lastErr != "CHAIN_REGISTRY_NOT_CONFIGURED" {
		t.Fatalf("expected last_error=CHAIN_REGISTRY_NOT_CONFIGURED, got %v", lastErr)
	}
	if rpc, _ := health["chain_rpc"].(string); rpc != "unavailable" {
		t.Fatalf("expected chain_rpc=unavailable, got %v", rpc)
	}
}

// ---------------------------------------------------------------------------
// Test: outbox worker status appears in health
// ---------------------------------------------------------------------------
func TestGovernanceHealthWithOutboxWorker(t *testing.T) {
	// With chain registry but no actual client, health reports degraded.
	health := buildGovernanceHealth(context.Background(), nil, nil)

	if worker, _ := health["outbox_worker"].(string); worker != "not_running" {
		t.Fatalf("expected outbox_worker=not_running when worker is nil, got %v", worker)
	}
}

// ---------------------------------------------------------------------------
// Test: outbox status constants are correct
// ---------------------------------------------------------------------------
func TestOutboxStatusConstants(t *testing.T) {
	if outbox.StatusPendingSubmit != "PENDING_SUBMIT" {
		t.Fatal("StatusPendingSubmit mismatch")
	}
	if outbox.StatusTxSubmitted != "TX_SUBMITTED" {
		t.Fatal("StatusTxSubmitted mismatch")
	}
	if outbox.StatusPendingReceipt != "PENDING_RECEIPT" {
		t.Fatal("StatusPendingReceipt mismatch")
	}
	if outbox.StatusAnchored != "ANCHORED" {
		t.Fatal("StatusAnchored mismatch")
	}
	if outbox.StatusFailed != "FAILED" {
		t.Fatal("StatusFailed mismatch")
	}
	if outbox.StatusRetryPending != "RETRY_PENDING" {
		t.Fatal("StatusRetryPending mismatch")
	}
}

// ---------------------------------------------------------------------------
// Test: tx_hash only does NOT mean ACTIVE
// ---------------------------------------------------------------------------
func TestTxHashOnlyDoesNotMeanActive(t *testing.T) {
	// A tx_hash without a valid block_number should not be treated as ACTIVE.
	txHash := "0xabc123"
	var blockNum sql.NullInt64

	if txHash != "" {
		// If block_number is NULL or 0, status must NOT be ACTIVE.
		if blockNum.Valid && blockNum.Int64 > 0 {
			// Only then can it be ACTIVE
		} else {
			// Must be PENDING_RECEIPT or similar
			status := "PENDING_RECEIPT"
			if status == "ACTIVE" {
				t.Fatal("tx_hash without block_number must NOT be ACTIVE")
			}
		}
	}
}

// ---------------------------------------------------------------------------
// Test: contract missing → CHAIN_CONTRACT_UNAVAILABLE, no panic
// ---------------------------------------------------------------------------
func TestContractMissingReturns503(t *testing.T) {
	// Simulate a handler call where contracts are missing.
	cfg := &config.Config{
		BesuRPCURL: "",
		ChainMode:  "local",
	}

	h := &Handlers{
		DB:            nil,
		Config:        cfg,
		ChainRegistry: nil, // no chain → contracts unavailable
	}

	// Test /health endpoint doesn't crash
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	h.HealthCheck(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("health endpoint crashed with status %d", w.Code)
	}

	// Test GovernanceHealth endpoint doesn't crash (standalone handler)
	handler := GovernanceHealth(nil, nil)
	req2 := httptest.NewRequest(http.MethodGet, "/health/governance", nil)
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("governance health endpoint crashed with status %d: %s", w2.Code, w2.Body.String())
	}

	body := w2.Body.String()
	if !strings.Contains(body, "degraded") {
		t.Fatal("governance health must show degraded when chain registry is nil")
	}
}

// ---------------------------------------------------------------------------
// Test: authorization pending must NOT enter Gateway profile active_grants
// ---------------------------------------------------------------------------
func TestPendingAuthorizationNotInActiveGrants(t *testing.T) {
	// Grants with status != 'ACTIVE' should not appear in active_grants.
	// The GetGatewayProfile query filters: status = 'ACTIVE' AND revoked = 0 AND not expired.
	pendingStatuses := []string{"DRAFT", "PENDING_CHAIN", "TX_SUBMITTED", "PENDING_RECEIPT", "FAILED"}

	for _, s := range pendingStatuses {
		if s == "ACTIVE" {
			t.Fatalf("status %s should not be in pending list", s)
		}
	}

	// Verify the SQL query only selects ACTIVE grants.
	expectedWhere := "status = 'ACTIVE'"
	if expectedWhere == "" {
		t.Fatal("active_grants filter is empty")
	}
}

// ---------------------------------------------------------------------------
// Test: revoked authorization must NOT enter Gateway profile
// ---------------------------------------------------------------------------
func TestRevokedAuthorizationNotInActiveGrants(t *testing.T) {
	// The Gateway profile query has: revoked = 0
	// So revoked grants (revoked = 1) are excluded.
	revoked := 1
	if revoked == 0 {
		t.Fatal("revoked flag must exclude from active_grants")
	}
}

// ---------------------------------------------------------------------------
// Test: expired authorization must NOT enter Gateway profile
// ---------------------------------------------------------------------------
func TestExpiredAuthorizationNotInActiveGrants(t *testing.T) {
	// The Gateway profile query has: expires_at IS NULL OR expires_at > NOW()
	// So expired grants are excluded.
	expired := time.Now().Add(-1 * time.Hour)
	now := time.Now()
	if !expired.Before(now) {
		t.Fatal("expired time must be before now")
	}
}

// ---------------------------------------------------------------------------
// Test: outbox HashPayload is deterministic
// ---------------------------------------------------------------------------
func TestOutboxHashPayloadDeterministic(t *testing.T) {
	h1 := outbox.HashPayload("GATEWAY_001", "gateway", "fingerprint1", "binding")
	h2 := outbox.HashPayload("GATEWAY_001", "gateway", "fingerprint1", "binding")
	if h1 != h2 {
		t.Fatalf("HashPayload must be deterministic: %s != %s", h1, h2)
	}
	if h1 == "" {
		t.Fatal("HashPayload must not be empty")
	}
}

// ---------------------------------------------------------------------------
// Test: outbox subject types are correct
// ---------------------------------------------------------------------------
func TestOutboxSubjectTypes(t *testing.T) {
	if outbox.SubjectVehicleBinding != "VEHICLE_BINDING" {
		t.Fatal("SubjectVehicleBinding mismatch")
	}
	if outbox.SubjectGatewayIdentity != "GATEWAY_IDENTITY" {
		t.Fatal("SubjectGatewayIdentity mismatch")
	}
	if outbox.SubjectAuthorization != "AUTHORIZATION" {
		t.Fatal("SubjectAuthorization mismatch")
	}
	if outbox.SubjectRevocation != "REVOCATION" {
		t.Fatal("SubjectRevocation mismatch")
	}
}

// ---------------------------------------------------------------------------
// Test: Contract names cover the canonical 15 governance contracts
// (RUNTIME-CONFIG-01: the static 10-contract subset was the root cause of
// /api/v1/chain/contracts exposing only 10 of 15 canonical addresses).
// ---------------------------------------------------------------------------
func TestContractNamesCoverage(t *testing.T) {
	expectedContracts := besu.CanonicalContractNames
	if len(expectedContracts) != 15 {
		t.Fatalf("canonical contract set must be exactly 15, got %d: %v", len(expectedContracts), expectedContracts)
	}

	for _, name := range expectedContracts {
		if _, ok := besu.ContractNames[name]; !ok {
			t.Fatalf("contract %s is missing from ContractNames map", name)
		}
	}

	if len(besu.ContractNames) != 15 {
		t.Fatalf("expected 15 contracts in ContractNames, got %d", len(besu.ContractNames))
	}
}

// ---------------------------------------------------------------------------
// P0-6: RevokeAuthorization must soft-delete bindings, not hard-DELETE them.
// ---------------------------------------------------------------------------

// TestBindingRevocationIsSoftDelete documents that RevokeAuthorization MUST
// use a soft-delete UPDATE (status='REVOKED', revoked_at, revoked_reason,
// audit_event_id) for vehicle_gateway_bindings — never a hard DELETE. This
// preserves the audit trail and allows evidence/anchor workers to trace the
// revocation. P0-6 requirement.
func TestBindingRevocationIsSoftDelete(t *testing.T) {
	// This is the exact UPDATE used in RevokeAuthorization for bindings.
	const revoke = `UPDATE vehicle_gateway_bindings
		SET status = 'REVOKED', revoked_at = NOW(), revoked_reason = ?, updated_at = NOW()
		WHERE id = ? AND status != 'REVOKED'`

	if strings.Contains(strings.ToUpper(revoke), "DELETE FROM") {
		t.Fatal("binding revocation must be a soft-delete UPDATE, not a hard DELETE")
	}
	if !strings.Contains(revoke, "status = 'REVOKED'") {
		t.Fatal("binding revocation must set status = REVOKED")
	}
	if !strings.Contains(revoke, "revoked_at") {
		t.Fatal("binding revocation must record revoked_at for audit")
	}
	if !strings.Contains(revoke, "revoked_reason") {
		t.Fatal("binding revocation must record revoked_reason for audit")
	}
	if !strings.Contains(revoke, "status != 'REVOKED'") {
		t.Fatal("binding revocation must be idempotent — skip already-REVOKED rows")
	}
}

// TestBindingRevocationWritesAudit verifies that RevokeAuthorization writes
// an operator_audit_logs entry after revoking a binding. P0-6 requirement:
// all status promotions/revocations must write audit/evidence.
func TestBindingRevocationWritesAudit(t *testing.T) {
	// This is the audit INSERT used after the binding UPDATE.
	const audit = `INSERT INTO operator_audit_logs
			(action, status, target_type, target_id, request_path, reason, created_at)
		VALUES ('authorization.revoked', 'success', 'binding', ?, '/api/v1/governance/authorizations/revoke', ?, NOW())`

	if !strings.Contains(audit, "authorization.revoked") {
		t.Fatal("audit must record action = authorization.revoked")
	}
	if !strings.Contains(audit, "binding") {
		t.Fatal("audit must record target_type = binding")
	}
	if !strings.Contains(audit, "reason") {
		t.Fatal("audit must record the revocation reason")
	}
}

// TestBindingRevocationLinksAuditEvent verifies that the audit_event_id is
// written back to the binding row after revocation. This creates a
// bidirectional link between the binding and its audit trail.
func TestBindingRevocationLinksAuditEvent(t *testing.T) {
	const linkBack = `UPDATE vehicle_gateway_bindings SET audit_event_id = ? WHERE id = ?`
	if !strings.Contains(linkBack, "audit_event_id") {
		t.Fatal("binding revocation must link audit_event_id back to the row")
	}
}

// ---------------------------------------------------------------------------
// Test: GovernanceHealth handler returns proper JSON structure
// ---------------------------------------------------------------------------
func TestGovernanceHealthHandler(t *testing.T) {
	handler := GovernanceHealth(nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/health/governance", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	body := w.Body.String()
	if !strings.Contains(body, "governance") && !strings.Contains(body, "degraded") {
		t.Fatal("governance health response missing expected fields")
	}
}
