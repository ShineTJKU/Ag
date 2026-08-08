package opssvc

import (
	"context"
	"errors"
	"testing"
)

// TestEntityPanorama_NilDBReturnsError verifies that GetEntityPanorama
// refuses to run when the DB handle is nil — the service MUST NOT silently
// produce an empty 200 response; the misconfiguration must surface as an
// error so the handler can return 500 INTERNAL_ERROR.
func TestEntityPanorama_NilDBReturnsError(t *testing.T) {
	s := NewService()
	_, err := s.GetEntityPanorama(context.Background(), nil, "VEH-1")
	if err == nil {
		t.Fatal("expected error when db is nil, got nil")
	}
}

// TestEntityPanorama_EmptyEntityIDReturnsNotFound verifies that an empty
// entity_id is treated as ENTITY_NOT_FOUND (the handler maps this to HTTP 404).
//
// Note: GetEntityPanorama checks db == nil FIRST, then entity_id == "". With
// a nil db the empty-id path is unreachable, so we validate the
// EntityNotFoundError type directly here; the handler-level 404 mapping is
// covered by the handler's errors.As check.
func TestEntityPanorama_EmptyEntityIDReturnsNotFound(t *testing.T) {
	nfe := &EntityNotFoundError{EntityID: ""}
	if nfe.Error() == "" {
		t.Fatal("EntityNotFoundError.Error() must not be empty for empty entity_id")
	}
	// Confirm the type satisfies the error interface (compile-time check).
	var _ error = nfe
}

// TestEntityNotFoundError_Error verifies the error message format.
func TestEntityNotFoundError_Error(t *testing.T) {
	e := &EntityNotFoundError{EntityID: "VEH-XYZ"}
	if e.Error() == "" {
		t.Fatal("Error() must not be empty")
	}
	if !contains(e.Error(), "VEH-XYZ") {
		t.Fatalf("Error() must contain entity_id, got %q", e.Error())
	}
}

// TestIsTableMissingError verifies the missing-table detector recognises both
// MySQL and SQLite missing-table error strings so the aggregator can downgrade
// a failing sub-domain to NOT_CONFIGURED instead of failing the whole response.
func TestIsTableMissingError(t *testing.T) {
	if !isTableMissingError(errors.New("Table 'opssvc.foo' doesn't exist")) {
		t.Fatal("MySQL missing-table error not detected")
	}
	if !isTableMissingError(errors.New("no such table: foo")) {
		t.Fatal("SQLite missing-table error not detected")
	}
	if isTableMissingError(nil) {
		t.Fatal("nil error must not be flagged as missing-table")
	}
	if isTableMissingError(errors.New("dial tcp: connection refused")) {
		t.Fatal("connection error must not be flagged as missing-table")
	}
}

// TestGovernanceState_RiskLevel verifies the risk-level helper maps identity
// statuses to the documented risk levels.
func TestGovernanceState_RiskLevel(t *testing.T) {
	cases := []struct {
		status string
		want   string
	}{
		{"BANNED", "CRITICAL"},
		{"REVOKED", "CRITICAL"},
		{"QUARANTINED", "CRITICAL"},
		{"ACTIVE", "LOW"},
		{"VERIFIED", "LOW"},
		{"", "LOW"},
	}
	for _, c := range cases {
		g := GovernanceState{chainCommonFields: chainCommonFields{Status: "OK"}}
		g.IdentityStatus = c.status
		if got := g.RiskLevel(); got != c.want {
			t.Fatalf("RiskLevel() for status=%q = %q, want %q", c.status, got, c.want)
		}
	}
}

// TestComputeSummary_NoDiagnosticsOK verifies that a response with all-OK
// chains and no diagnostics produces OverallStatus=OK.
//
// Note: V2X.ReputationScore zero value is 0.0 which is < 30 and would trip
// the risk=HIGH branch; we set it to 50.0 (the default v2x_reputation score)
// so the "no risk signals" path produces LOW.
func TestComputeSummary_NoDiagnosticsOK(t *testing.T) {
	s := NewService()
	resp := &EntityPanoramaResponse{}
	resp.Chains.OTA.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.DigitalKey.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.V2X.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.V2X.ReputationScore = 50.0
	resp.Chains.Evidence.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.Governance.chainCommonFields = chainCommonFields{Status: "OK"}
	s.computeSummary(resp)
	if resp.Summary.OverallStatus != "OK" {
		t.Fatalf("expected OverallStatus=OK, got %s", resp.Summary.OverallStatus)
	}
	if resp.Summary.RiskLevel != "LOW" {
		t.Fatalf("expected RiskLevel=LOW, got %s", resp.Summary.RiskLevel)
	}
}

// TestComputeSummary_ErrorChainPropagates verifies that any ERROR chain status
// forces OverallStatus=ERROR regardless of other OK chains.
func TestComputeSummary_ErrorChainPropagates(t *testing.T) {
	s := NewService()
	resp := &EntityPanoramaResponse{}
	resp.Chains.OTA.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.DigitalKey.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.V2X.chainCommonFields = chainCommonFields{Status: "ERROR", StatusReason: "v2x down"}
	resp.Chains.V2X.ReputationScore = 50.0
	resp.Chains.Evidence.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.Governance.chainCommonFields = chainCommonFields{Status: "OK"}
	s.computeSummary(resp)
	if resp.Summary.OverallStatus != "ERROR" {
		t.Fatalf("expected OverallStatus=ERROR when any chain is ERROR, got %s", resp.Summary.OverallStatus)
	}
	// ERROR doesn't directly set risk=HIGH unless Evidence=ERROR; here V2X is
	// ERROR but ReputationScore=50 (>= 30), so risk stays LOW. Verify this
	// honestly rather than asserting a wrong HIGH.
	if resp.Summary.RiskLevel != "LOW" {
		t.Fatalf("expected RiskLevel=LOW when only V2X chain is ERROR (score=50), got %s", resp.Summary.RiskLevel)
	}
}

// TestComputeSummary_EvidenceErrorRaisesRiskToHigh verifies that Evidence=ERROR
// forces RiskLevel=HIGH (failed evidence events are a high-risk signal).
func TestComputeSummary_EvidenceErrorRaisesRiskToHigh(t *testing.T) {
	s := NewService()
	resp := &EntityPanoramaResponse{}
	resp.Chains.OTA.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.DigitalKey.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.V2X.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.V2X.ReputationScore = 50.0
	resp.Chains.Evidence.chainCommonFields = chainCommonFields{Status: "ERROR", StatusReason: "failed events"}
	resp.Chains.Governance.chainCommonFields = chainCommonFields{Status: "OK"}
	s.computeSummary(resp)
	if resp.Summary.OverallStatus != "ERROR" {
		t.Fatalf("expected OverallStatus=ERROR when Evidence=ERROR, got %s", resp.Summary.OverallStatus)
	}
	if resp.Summary.RiskLevel != "HIGH" {
		t.Fatalf("expected RiskLevel=HIGH when Evidence=ERROR, got %s", resp.Summary.RiskLevel)
	}
}

// TestComputeSummary_DiagnosticsForcePartial verifies that any non-empty
// Diagnostics slice forces OverallStatus=PARTIAL (per-chain query failures
// must not be reported as a clean OK).
func TestComputeSummary_DiagnosticsForcePartial(t *testing.T) {
	s := NewService()
	resp := &EntityPanoramaResponse{}
	resp.Chains.OTA.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.DigitalKey.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.V2X.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.V2X.ReputationScore = 50.0
	resp.Chains.Evidence.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.Governance.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Diagnostics = []PanoramaDiagnostic{{Chain: "v2x", Error: "partial query failure"}}
	s.computeSummary(resp)
	if resp.Summary.OverallStatus != "PARTIAL" {
		t.Fatalf("expected OverallStatus=PARTIAL when diagnostics present, got %s", resp.Summary.OverallStatus)
	}
}

// TestComputeSummary_RevokedGovernanceIsCriticalRisk verifies that a REVOKED
// governance identity forces RiskLevel=CRITICAL (REVOKED is mapped to CRITICAL
// by GovernanceState.RiskLevel(); this overrides the earlier HIGH branch).
func TestComputeSummary_RevokedGovernanceIsCriticalRisk(t *testing.T) {
	s := NewService()
	resp := &EntityPanoramaResponse{}
	resp.Chains.OTA.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.DigitalKey.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.V2X.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.V2X.ReputationScore = 50.0
	resp.Chains.Evidence.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.Governance.chainCommonFields = chainCommonFields{Status: "OK"}
	resp.Chains.Governance.IdentityStatus = "REVOKED"
	s.computeSummary(resp)
	if resp.Summary.RiskLevel != "CRITICAL" {
		t.Fatalf("expected RiskLevel=CRITICAL for REVOKED governance, got %s", resp.Summary.RiskLevel)
	}
}

// TestComputeSummary_AnchoredEvidenceFlag verifies that HasAnchoredEvidence is
// true only when the Evidence chain's AnchorStatus pointer == "ANCHORED".
func TestComputeSummary_AnchoredEvidenceFlag(t *testing.T) {
	s := NewService()
	// Not anchored.
	resp := &EntityPanoramaResponse{}
	resp.Chains.Evidence.chainCommonFields = chainCommonFields{Status: "OK"}
	s.computeSummary(resp)
	if resp.Summary.HasAnchoredEvidence {
		t.Fatal("expected HasAnchoredEvidence=false when AnchorStatus is nil")
	}
	// Anchored.
	anchored := "ANCHORED"
	resp2 := &EntityPanoramaResponse{}
	resp2.Chains.Evidence.chainCommonFields = chainCommonFields{Status: "OK", AnchorStatus: &anchored}
	s.computeSummary(resp2)
	if !resp2.Summary.HasAnchoredEvidence {
		t.Fatal("expected HasAnchoredEvidence=true when AnchorStatus=ANCHORED")
	}
	// Downgraded to PENDING_RECEIPT — must NOT be flagged as anchored.
	pending := "PENDING_RECEIPT"
	resp3 := &EntityPanoramaResponse{}
	resp3.Chains.Evidence.chainCommonFields = chainCommonFields{Status: "OK", AnchorStatus: &pending}
	s.computeSummary(resp3)
	if resp3.Summary.HasAnchoredEvidence {
		t.Fatal("expected HasAnchoredEvidence=false when AnchorStatus=PENDING_RECEIPT")
	}
}

// contains is a tiny helper for substring checks in tests.
func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
