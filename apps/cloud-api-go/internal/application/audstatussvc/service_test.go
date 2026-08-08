package audstatussvc

import (
	"testing"
)

// TestAudStatus_AuthoritativeCounts verifies the authoritative AUD table
// returns the expected counts: 13 CLOSED, 3 PLANNED, 0 PARTIAL, 0 FAILED,
// total=16, overall=PARTIAL_PASS.
//
// This is the hard constraint from the operations console aggregation spec:
// AUD-01..AUD-08 + AUD-12..AUD-16 = 13 CLOSED; AUD-09/10/11 = 3 PLANNED
// (Command worker full chain not implemented).
func TestAudStatus_AuthoritativeCounts(t *testing.T) {
	s := NewService()
	resp := s.GetAudStatus()

	if resp.Summary.Total != 16 {
		t.Fatalf("expected total=16, got %d", resp.Summary.Total)
	}
	if resp.Summary.Closed != 13 {
		t.Fatalf("expected closed=13, got %d", resp.Summary.Closed)
	}
	if resp.Summary.Planned != 3 {
		t.Fatalf("expected planned=3, got %d", resp.Summary.Planned)
	}
	if resp.Summary.Partial != 0 {
		t.Fatalf("expected partial=0, got %d (AUD table has no PARTIAL items)", resp.Summary.Partial)
	}
	if resp.Summary.Failed != 0 {
		t.Fatalf("expected failed=0, got %d", resp.Summary.Failed)
	}
	if resp.Overall != "PARTIAL_PASS" {
		t.Fatalf("expected overall=PARTIAL_PASS, got %s (3 PLANNED items block FULL_PASS)", resp.Overall)
	}
}

// TestAudStatus_CommandItemsArePlanned verifies AUD-09/10/11 are PLANNED and
// never CLOSED. This is the honesty rule: Command worker create/poll/ack full
// chain is BACKEND_REQUIRED; the API MUST NOT report them as closed.
func TestAudStatus_CommandItemsArePlanned(t *testing.T) {
	s := NewService()
	resp := s.GetAudStatus()

	plannedIDs := map[string]bool{"AUD-09": false, "AUD-10": false, "AUD-11": false}
	for _, it := range resp.Items {
		if _, ok := plannedIDs[it.AudID]; ok {
			if it.Status != "PLANNED" {
				t.Fatalf("%s must be PLANNED, got %s (Command worker not implemented)", it.AudID, it.Status)
			}
			plannedIDs[it.AudID] = true
		}
	}
	for id, found := range plannedIDs {
		if !found {
			t.Fatalf("%s missing from AUD table", id)
		}
	}
}

// TestAudStatus_ReleaseGateHonesty verifies the release-gate summary enforces
// the honesty rules:
//   - GitMetadata BROKEN -> ReleaseTag BLOCKED (never AVAILABLE)
//   - CapacityTest READY_FOR_LOADTEST (never PASS without a real run)
//   - ContractsTest SKIPPED (Hardhat node_modules missing)
//   - GatewayCTest NOT_EXECUTED (CTest "No tests were found")
//   - Overall PARTIAL_PASS (not FULL_PASS)
func TestAudStatus_ReleaseGateHonesty(t *testing.T) {
	s := NewService()
	resp := s.GetAudStatus()
	g := resp.ReleaseGate

	if g.GitMetadata != "BROKEN" {
		t.Fatalf("GitMetadata must be BROKEN, got %s", g.GitMetadata)
	}
	if g.ReleaseTag != "BLOCKED" {
		t.Fatalf("ReleaseTag must be BLOCKED (git metadata BROKEN), got %s", g.ReleaseTag)
	}
	if g.CapacityTest == "PASS" {
		t.Fatalf("CapacityTest must NOT be PASS without a real 100/500/1000 gateway run, got %s", g.CapacityTest)
	}
	if g.CapacityTest != "READY_FOR_LOADTEST" {
		t.Fatalf("CapacityTest must be READY_FOR_LOADTEST, got %s", g.CapacityTest)
	}
	if g.ContractsTest != "SKIPPED" {
		t.Fatalf("ContractsTest must be SKIPPED (Hardhat not run), got %s", g.ContractsTest)
	}
	if g.GatewayCTest != "NOT_EXECUTED" {
		t.Fatalf("GatewayCTest must be NOT_EXECUTED (CTest found no tests), got %s", g.GatewayCTest)
	}
	if g.Overall == "FULL_PASS" {
		t.Fatalf("ReleaseGate.Overall must NOT be FULL_PASS, got %s", g.Overall)
	}
	if g.Overall != "PARTIAL_PASS" {
		t.Fatalf("ReleaseGate.Overall must be PARTIAL_PASS, got %s", g.Overall)
	}
}

// TestAudStatus_SourceIsStaticSnapshot verifies Phase 1 returns
// Source=STATIC_SNAPSHOT so the frontend can label the data origin.
func TestAudStatus_SourceIsStaticSnapshot(t *testing.T) {
	s := NewService()
	resp := s.GetAudStatus()
	if resp.Source != "STATIC_SNAPSHOT" {
		t.Fatalf("expected Source=STATIC_SNAPSHOT (Phase 1), got %s", resp.Source)
	}
	if resp.GeneratedAt == "" {
		t.Fatal("GeneratedAt must not be empty")
	}
}

// TestAudStatus_AllItemsHaveValidStatus verifies each item has a status from
// the allowed enum and a non-empty title / description / aud_id.
func TestAudStatus_AllItemsHaveValidStatus(t *testing.T) {
	s := NewService()
	resp := s.GetAudStatus()

	validStatus := map[string]bool{
		"CLOSED": true, "PLANNED": true, "PARTIAL": true,
		"FAILED": true, "SKIPPED": true, "NOT_EXECUTED": true,
	}
	validSeverity := map[string]bool{
		"success": true, "warning": true, "danger": true, "neutral": true,
	}

	if len(resp.Items) != 16 {
		t.Fatalf("expected 16 items, got %d", len(resp.Items))
	}
	seen := map[string]bool{}
	for _, it := range resp.Items {
		if it.AudID == "" {
			t.Fatal("item missing aud_id")
		}
		if seen[it.AudID] {
			t.Fatalf("duplicate aud_id: %s", it.AudID)
		}
		seen[it.AudID] = true
		if it.Title == "" {
			t.Fatalf("%s missing title", it.AudID)
		}
		if it.Description == "" {
			t.Fatalf("%s missing description", it.AudID)
		}
		if !validStatus[it.Status] {
			t.Fatalf("%s has invalid status %s", it.AudID, it.Status)
		}
		if !validSeverity[it.Severity] {
			t.Fatalf("%s has invalid severity %s", it.AudID, it.Severity)
		}
	}
}
