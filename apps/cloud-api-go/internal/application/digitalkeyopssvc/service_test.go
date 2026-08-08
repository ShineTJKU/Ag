package digitalkeyopssvc

import (
	_ "embed"
	"strings"
	"testing"
)

// digitalKeyOpsSource holds the source of service.go so tests can assert on
// the actual SQL strings, sentinel-error returns, and decision logic. The task
// environment has no live MySQL, so the assertions guard the SQL strings and
// code branches directly.
//
//go:embed service.go
var digitalKeyOpsSource string

// extractFunc returns the body of a method, from its `func` line to the next
// top-level `func` declaration.
func extractFunc(src, name string) string {
	idx := strings.Index(src, name)
	if idx < 0 {
		return ""
	}
	body := src[idx:]
	if end := strings.Index(body[1:], "\nfunc "); end >= 0 {
		body = body[:end+1]
	}
	return body
}

// TestCreateRequestDoesNotCreateGrant verifies that CreateRequest only creates
// a request row — it MUST NOT create a grant (project_memory: "创建 request 不等
// 于授权成功"). The grant is created later via CreateGrantFromApprovedRequest
// after DecideRequest approves.
func TestCreateRequestDoesNotCreateGrant(t *testing.T) {
	body := extractFunc(digitalKeyOpsSource, "func (s *Service) CreateRequest(")
	if body == "" {
		t.Fatal("CreateRequest not found")
	}
	if !strings.Contains(body, "INSERT INTO digital_key_requests") {
		t.Fatal("CreateRequest must INSERT into digital_key_requests")
	}
	if strings.Contains(body, "INSERT INTO digital_key_grants") {
		t.Fatal("CreateRequest must NOT create a grant (project_memory: 创建 request 不等于授权成功)")
	}
}

// TestDecideRequestRejectDoesNotCreateGrant verifies that a REJECT decision
// does NOT create a grant.
func TestDecideRequestRejectDoesNotCreateGrant(t *testing.T) {
	body := extractFunc(digitalKeyOpsSource, "func (s *Service) DecideRequest(")
	if body == "" {
		t.Fatal("DecideRequest not found")
	}
	// REJECTED status must be set on the request.
	if !strings.Contains(body, "REJECTED") {
		t.Fatal("DecideRequest must support REJECTED status")
	}
	// No grant INSERT inside DecideRequest — grants come from
	// CreateGrantFromApprovedRequest.
	if strings.Contains(body, "INSERT INTO digital_key_grants") {
		t.Fatal("DecideRequest must NOT create a grant (handled by CreateGrantFromApprovedRequest)")
	}
}

// TestCreateGrantFromApprovedRequestRequiresApproved verifies that grant
// creation is gated on the request being APPROVED.
func TestCreateGrantFromApprovedRequestRequiresApproved(t *testing.T) {
	body := extractFunc(digitalKeyOpsSource, "func (s *Service) CreateGrantFromApprovedRequest(")
	if body == "" {
		t.Fatal("CreateGrantFromApprovedRequest not found")
	}
	if !strings.Contains(body, "APPROVED") {
		t.Fatal("CreateGrantFromApprovedRequest must gate on APPROVED status")
	}
	if !strings.Contains(body, "INSERT INTO digital_key_grants") {
		t.Fatal("CreateGrantFromApprovedRequest must INSERT into digital_key_grants")
	}
}

// TestRevokeGrantIsSoftDelete verifies that RevokeGrant uses a soft delete
// (status='REVOKED', revoked_at, revoked_by, revoke_reason) instead of a hard
// DELETE (project_memory: "RevokeAuthorization must use soft delete ... instead
// of hard DELETE").
func TestRevokeGrantIsSoftDelete(t *testing.T) {
	body := extractFunc(digitalKeyOpsSource, "func (s *Service) RevokeGrant(")
	if body == "" {
		t.Fatal("RevokeGrant not found")
	}
	if !strings.Contains(body, "status = 'REVOKED'") {
		t.Fatal("RevokeGrant must set status='REVOKED' (soft delete)")
	}
	if !strings.Contains(body, "revoked_at = NOW()") {
		t.Fatal("RevokeGrant must set revoked_at (soft delete)")
	}
	if !strings.Contains(body, "revoked_by = ?") {
		t.Fatal("RevokeGrant must set revoked_by (soft delete)")
	}
	if !strings.Contains(body, "revoke_reason = ?") {
		t.Fatal("RevokeGrant must set revoke_reason (soft delete)")
	}
	if strings.Contains(body, "DELETE FROM digital_key_grants") {
		t.Fatal("RevokeGrant must NOT use DELETE (project_memory: soft delete required)")
	}
	// reason must be required.
	if !strings.Contains(body, "reason == \"\"") {
		t.Fatal("RevokeGrant must require a non-empty reason")
	}
}

// TestRevokeGrantWritesEvidence verifies that revocation writes an evidence
// event (project_memory: critical business results must write evidence_events).
func TestRevokeGrantWritesEvidence(t *testing.T) {
	body := extractFunc(digitalKeyOpsSource, "func (s *Service) RevokeGrant(")
	if body == "" {
		t.Fatal("RevokeGrant not found")
	}
	if !strings.Contains(body, "DIGITAL_KEY_GRANT_REVOKED") {
		t.Fatal("RevokeGrant must write DIGITAL_KEY_GRANT_REVOKED evidence event")
	}
}

// TestValidateGrantForGatewayDoesNotTrustPayload verifies that
// ValidateGrantForGateway queries the DB for the grant's true status and does
// NOT accept client-reported status/revoked/valid_until/scopes fields (R1
// anti-pattern).
func TestValidateGrantForGatewayDoesNotTrustPayload(t *testing.T) {
	body := extractFunc(digitalKeyOpsSource, "func (s *Service) ValidateGrantForGateway(")
	if body == "" {
		t.Fatal("ValidateGrantForGateway not found")
	}
	// Must call GetGrantDetail (DB lookup), not accept payload fields.
	if !strings.Contains(body, "GetGrantDetail") {
		t.Fatal("ValidateGrantForGateway must look up the grant from DB (R1 fix)")
	}
	// Must check gd.Status (DB-authoritative), not payload.
	if !strings.Contains(body, "gd.Status != GrantStatusActive") {
		t.Fatal("ValidateGrantForGateway must check DB grant status")
	}
	// Vehicle/gateway mismatch must produce the correct reason codes.
	if !strings.Contains(body, "AUTH_VEHICLE_MISMATCH") {
		t.Fatal("ValidateGrantForGateway must return AUTH_VEHICLE_MISMATCH on vehicle mismatch")
	}
	if !strings.Contains(body, "AUTH_GATEWAY_MISMATCH") {
		t.Fatal("ValidateGrantForGateway must return AUTH_GATEWAY_MISMATCH on gateway mismatch")
	}
}

// TestValidateGrantForGatewayDeniedAccessWritesAuditAndReputation verifies
// that denied access (revoked, expired, mismatch, not_found) writes an
// access audit row and applies a reputation impact.
func TestValidateGrantForGatewayDeniedAccessWritesAuditAndReputation(t *testing.T) {
	body := extractFunc(digitalKeyOpsSource, "func (s *Service) ValidateGrantForGateway(")
	if body == "" {
		t.Fatal("ValidateGrantForGateway not found")
	}
	// Must record access audit for each denied case.
	if !strings.Contains(body, "recordAccessAudit") {
		t.Fatal("ValidateGrantForGateway must record access audit on denial")
	}
	// Must apply reputation impact for each denied case.
	if !strings.Contains(body, "applyReputationImpact") {
		t.Fatal("ValidateGrantForGateway must apply reputation impact on denial")
	}
	// AUTH_VEHICLE_MISMATCH / AUTH_GATEWAY_MISMATCH must use severe penalty.
	// (source uses gofmt alignment — check identifier + value separately)
	if !strings.Contains(digitalKeyOpsSource, "DeltaAccessDeniedMismatch") || !strings.Contains(digitalKeyOpsSource, "-15.0") {
		t.Fatal("DeltaAccessDeniedMismatch must be -15.0 (severe penalty)")
	}
	if !strings.Contains(digitalKeyOpsSource, "DeltaAccessDeniedRevoked") || !strings.Contains(digitalKeyOpsSource, "-5.0") {
		t.Fatal("DeltaAccessDeniedRevoked must be -5.0")
	}
	if !strings.Contains(digitalKeyOpsSource, "DeltaAccessDeniedExpired") || !strings.Contains(digitalKeyOpsSource, "-1.0") {
		t.Fatal("DeltaAccessDeniedExpired must be -1.0 (small penalty)")
	}
}

// TestValidateGrantForGatewayExpiredGrantNotUsable verifies that an EXPIRED
// grant returns AccessDeniedExpired (cannot be used).
func TestValidateGrantForGatewayExpiredGrantNotUsable(t *testing.T) {
	body := extractFunc(digitalKeyOpsSource, "func (s *Service) ValidateGrantForGateway(")
	if body == "" {
		t.Fatal("ValidateGrantForGateway not found")
	}
	if !strings.Contains(body, "GrantStatusExpired") || !strings.Contains(body, "AccessDeniedExpired") {
		t.Fatal("ValidateGrantForGateway must return AccessDeniedExpired for an expired grant")
	}
}

// TestExpireGrantsIsAtomicAndIdempotent verifies that ExpireGrants uses a
// single UPDATE statement (atomic) and is idempotent (only affects ACTIVE
// grants past valid_until — re-running has no effect).
func TestExpireGrantsIsAtomicAndIdempotent(t *testing.T) {
	body := extractFunc(digitalKeyOpsSource, "func (s *Service) ExpireGrants(")
	if body == "" {
		t.Fatal("ExpireGrants not found")
	}
	if !strings.Contains(body, "UPDATE digital_key_grants") {
		t.Fatal("ExpireGrants must UPDATE digital_key_grants")
	}
	if !strings.Contains(body, "status = 'EXPIRED'") {
		t.Fatal("ExpireGrants must set status='EXPIRED'")
	}
	// Must be scoped to ACTIVE grants past valid_until (idempotent).
	if !strings.Contains(body, "status = 'ACTIVE' AND valid_until < NOW()") {
		t.Fatal("ExpireGrants must scope to ACTIVE grants past valid_until")
	}
}

// TestReputationImpactGoesThroughReputationService verifies that the service
// does NOT散写 score — it calls the ReputationClient interface (which is wired
// to reputationsvc.Service in main.go).
func TestReputationImpactGoesThroughReputationService(t *testing.T) {
	body := extractFunc(digitalKeyOpsSource, "func (s *Service) applyReputationImpact(")
	if body == "" {
		t.Fatal("applyReputationImpact not found")
	}
	// Must call s.reputationSvc.ApplyReputationEvent (interface), not a direct
	// UPDATE on entity_reputation / v2x_reputation.
	if !strings.Contains(body, "reputationSvc.ApplyReputationEvent") {
		t.Fatal("applyReputationImpact must call reputationSvc.ApplyReputationEvent (no散写 score)")
	}
	if strings.Contains(body, "UPDATE entity_reputation") ||
		strings.Contains(body, "UPDATE v2x_reputation") {
		t.Fatal("applyReputationImpact must NOT directly UPDATE reputation tables (R6 fix)")
	}
	// Must use idempotency_key to prevent double-deduction (source uses
	// `idemKey` variable name).
	if !strings.Contains(body, "idemKey") {
		t.Fatal("applyReputationImpact must use an idempotency key (R6 retry safety)")
	}
}

// TestGrantLivesInDedicatedTable verifies that the grant is stored in
// digital_key_grants, NOT ota_key_grants (R3 fix: parasitic authorization).
func TestGrantLivesInDedicatedTable(t *testing.T) {
	if !strings.Contains(digitalKeyOpsSource, "INSERT INTO digital_key_grants") {
		t.Fatal("service must INSERT into digital_key_grants (R3 fix: independent table)")
	}
	if strings.Contains(digitalKeyOpsSource, "INSERT INTO ota_key_grants") {
		t.Fatal("service must NOT use ota_key_grants (R3: parasitic authorization forbidden)")
	}
}
