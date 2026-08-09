package handlers

import (
	_ "embed"
	"strings"
	"testing"
)

// Security regression tests for the 2026-08-02 batch remediation.
//
// These tests guard the P0/P1 security fixes:
//   - KeyGrant enforces authenticated identity (VEHICLE_ID_MISMATCH / GATEWAY_ID_MISMATCH)
//   - GatewayHeartbeat enforces authenticated gateway identity (GATEWAY_ID_MISMATCH)
//   - GatewayHeartbeat does NOT rotate public keys (removed the PublicKey update block)
//   - VerifyBatchIntegrity returns 409 for non-Merkle batches
//
// They are source-level guards because the handlers require a live MySQL +
// GatewaySignature middleware context to exercise end-to-end. The companion
// integration tests (see docs/audit/AegisDrive_Batch_Remediation_2026-08-02.md)
// cover the full request path. These guards ensure the security logic is not
// accidentally removed or weakened in future refactors.
//
// NOTE: These are source-guard tests, NOT real integration tests. They must not
// be reported as integration PASS. They are regression guards only.

//go:embed ota.go
var otaSource string

//go:embed vehicle.go
var vehicleSourceHeartbeat string

//go:embed evidence_merkle.go
var evidenceMerkleSource string

// --- Regression Test 1: KeyGrant checks VEHICLE_ID_MISMATCH ---
// Requirement: Gateway A requesting Vehicle B KeyGrant → 403 + VEHICLE_ID_MISMATCH

func TestRegression_KeyGrant_EnforcesVehicleIDMismatch(t *testing.T) {
	body := extractHandlerBody(t, otaSource, "func (h *Handlers) KeyGrant(")
	if !strings.Contains(body, "VEHICLE_ID_MISMATCH") {
		t.Fatal("KeyGrant must check VEHICLE_ID_MISMATCH: payload vehicle_id must match authenticated gateway identity")
	}
	if !strings.Contains(body, "VerifiedGatewayFromContext") {
		t.Fatal("KeyGrant must call VerifiedGatewayFromContext to get the authenticated identity")
	}
}

// --- Regression Test 2: KeyGrant checks GATEWAY_ID_MISMATCH ---
// Requirement: Gateway A requesting Gateway B KeyGrant → 403 + GATEWAY_ID_MISMATCH

func TestRegression_KeyGrant_EnforcesGatewayIDMismatch(t *testing.T) {
	body := extractHandlerBody(t, otaSource, "func (h *Handlers) KeyGrant(")
	if !strings.Contains(body, "GATEWAY_ID_MISMATCH") {
		t.Fatal("KeyGrant must check GATEWAY_ID_MISMATCH: payload gateway_id must match authenticated gateway identity")
	}
}

// --- Regression Test 3: KeyGrant returns AUTH_REVOKED for revoked vehicle/gateway ---

func TestRegression_KeyGrant_ReturnsAuthRevokedForRevoked(t *testing.T) {
	body := extractHandlerBody(t, otaSource, "func (h *Handlers) KeyGrant(")
	if !strings.Contains(body, "AUTH_REVOKED") {
		t.Fatal("KeyGrant must return AUTH_REVOKED for revoked vehicle/gateway, not generic FORBIDDEN")
	}
}

// --- Regression Test 4: KeyGrant returns AUTH_GATEWAY_MISMATCH for no binding ---

func TestRegression_KeyGrant_ReturnsAuthGatewayMismatchForNoBinding(t *testing.T) {
	body := extractHandlerBody(t, otaSource, "func (h *Handlers) KeyGrant(")
	if !strings.Contains(body, "AUTH_GATEWAY_MISMATCH") {
		t.Fatal("KeyGrant must return AUTH_GATEWAY_MISMATCH when no binding exists between vehicle and gateway")
	}
}

// --- Regression Test 5: GatewayHeartbeat checks GATEWAY_ID_MISMATCH ---
// Requirement: Gateway A heartbeat modifying Gateway B → rejected, no DB change

func TestRegression_GatewayHeartbeat_EnforcesGatewayIDMismatch(t *testing.T) {
	body := extractHandlerBody(t, vehicleSourceHeartbeat, "func (h *Handlers) GatewayHeartbeat(")
	if !strings.Contains(body, "GATEWAY_ID_MISMATCH") {
		t.Fatal("GatewayHeartbeat must check GATEWAY_ID_MISMATCH: payload gateway_id must match authenticated gateway")
	}
	if !strings.Contains(body, "VerifiedGatewayFromContext") {
		t.Fatal("GatewayHeartbeat must call VerifiedGatewayFromContext")
	}
}

// --- Regression Test 6: GatewayHeartbeat does NOT rotate public keys ---
// Requirement: heartbeat is not a key rotation interface

func TestRegression_GatewayHeartbeat_NoPublicKeyRotation(t *testing.T) {
	body := extractHandlerBody(t, vehicleSourceHeartbeat, "func (h *Handlers) GatewayHeartbeat(")
	// The public key update block was removed. If someone re-adds it, this test fails.
	if strings.Contains(body, "UPDATE gateway_identities") && strings.Contains(body, "public_key_pem") {
		t.Fatal("GatewayHeartbeat must NOT update gateway_identities.public_key_pem — key rotation must use a separate audited flow")
	}
}

// --- Regression Test 7: VerifyBatchIntegrity returns 409 for non-Merkle batches ---
// Requirement: non-Merkle batch verify-integrity → HTTP 409 + MERKLE_NOT_ENABLED

func TestRegression_VerifyBatchIntegrity_Returns409ForLegacyBatch(t *testing.T) {
	body := extractHandlerBody(t, evidenceMerkleSource, "func (h *Handlers) VerifyBatchIntegrity(")
	if !strings.Contains(body, "IsLegacy") {
		t.Fatal("VerifyBatchIntegrity must check report.IsLegacy")
	}
	if !strings.Contains(body, "StatusConflict") {
		t.Fatal("VerifyBatchIntegrity must return HTTP 409 (StatusConflict) for non-Merkle batches")
	}
	if !strings.Contains(body, "MERKLE_NOT_ENABLED") {
		t.Fatal("VerifyBatchIntegrity must return error code MERKLE_NOT_ENABLED for non-Merkle batches")
	}
	if !strings.Contains(body, "batch is not merkle-enabled; reset/rebatch required") {
		t.Fatal("VerifyBatchIntegrity must return the canonical message 'batch is not merkle-enabled; reset/rebatch required'")
	}
}

// --- Regression Test 8: VerifyBatchIntegrity does NOT return 200 for legacy ---

func TestRegression_VerifyBatchIntegrity_NoLegacySuccessPath(t *testing.T) {
	body := extractHandlerBody(t, evidenceMerkleSource, "func (h *Handlers) VerifyBatchIntegrity(")
	// The handler must NOT have a path where IsLegacy=true returns response.Success
	// After the IsLegacy check, it should return 409, not fall through to Success.
	idx := strings.Index(body, "IsLegacy")
	if idx < 0 {
		t.Fatal("IsLegacy check not found")
	}
	afterCheck := body[idx:]
	successIdx := strings.Index(afterCheck, "response.Success")
	conflictIdx := strings.Index(afterCheck, "StatusConflict")
	if successIdx >= 0 && (conflictIdx < 0 || successIdx < conflictIdx) {
		// response.Success appears before StatusConflict after IsLegacy check
		// — this means legacy batches can reach the success path
		t.Fatal("VerifyBatchIntegrity must return 409 before any response.Success for IsLegacy batches")
	}
}
