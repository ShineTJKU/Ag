//go:build integration

// RM2-06C-B (task card RM2-06C-B-PRODUCTION.md) — OTA production write-side
// closure through the REAL settlement path on the PRODUCTION orchestrator.
//
// The cloud-api host test (TestRM206CB_OTAProductionFeedback_HostDeny) proves Op
// A ALLOW -> CAS SUSPEND -> Op B DENY through the RM2-04P host. This test proves
// the production orchestrator actually DRIVES that CAS write from a real
// settlement: the OTA E2E orchestrator (internal/ota) with the REAL transitionexec
// executor + the RM2-06C-B OTAProductionCAS closure runs an execution-failure OTA
// (receipt mismatch) -> untrusted settlement -> feedback transition -> the closure
// advances the ADR-001 twin-table OTA_KEY_GRANT head N -> N+1 SUSPENDED.
//
// This is the production worker/settlement->CAS leg the card names ("CapabilityEpoch
// N+1 SUSPENDED (transitionexec CAS)") — no internal test orchestrator, no manual
// UPDATE: the write is the atomic ApplyCapabilityEpochCAS engine driven by the
// settlement feedback.
//
//	$env:AEGIS_TEST_MYSQL_DSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
//	go test -tags=integration -run TestRM206CB_OTASettlementDrivesCAS ./internal/ota/
package ota

import (
	"context"
	"testing"

	"aegisdrive/cloud-workers-go/internal/transitionexec"
	"aegisdrive/evidencev29"
)

// TestRM206CB_OTASettlementDrivesCAS proves the settlement -> transitionexec CAS
// write-side closure: an OTA execution-failure lands untrusted and the production
// orchestrator advances the OTA_KEY_GRANT twin-table head N -> N+1 SUSPENDED.
func TestRM206CB_OTASettlementDrivesCAS(t *testing.T) {
	db := openE2EDB(t)
	bootstrapOTAE2ESchema(t, db)
	cleanupOTAE2EStageOps(t, db)
	// Clear the RM2 twin-table for the deterministic test subject so the advance
	// is provably from a seeded N (ACTIVE) to N+1 SUSPENDED.
	const gw = "gw-rm2-06cb-worker"
	// Reset this test's owned stage rows (the operations ledger + trace tables)
	// so the run is fully repeatable from a clean EVIDENCED-free baseline. The
	// twin-table head for the gateway is reset below as well.
	opOwned := hexID("op", "rm2-06cb-worker")
	for _, tbl := range []string{"audit_reconstruction_bundle", "state_transition_requirement",
		"settlement_record", "settlement_provenance_verification", "evidence_events", "operations"} {
		_, _ = db.Exec("DELETE FROM "+tbl+" WHERE operation_id = ?", opOwned)
	}
	clearTwinTableFor(t, db, gw, "ota", OTAKeyGrantCapabilityType)
	seedTwinHeadActive(t, db, gw, "ota", OTAKeyGrantCapabilityType, 7)

	ctx := context.Background()
	cfg := E2EConfig{
		OperationID:       hexID("op", "rm2-06cb-worker"),
		ReleaseID:         hexID("release", "rm2-06cb-worker"),
		CampaignID:        hexID("campaign", "rm2-06cb-worker"),
		VehicleID:         hexID("vehicle", "v1"),
		GatewayID:         gw, // the RM2-04P host authorizes this as the actor subject
		GatewayBindingID:  hexID("gateway-binding", "gw-1"),
		ManifestHash:      hexID("manifest", "rel-1"),
		PackageSHA256:     hexID("manifest", "rel-1"),
		ExpectedPostState: hexID("poststate", "rel-1-ok"),
		IssueTime:         1_900_000_500,
		PolicyVersion:     7,
		ChainMode:         "archived-besu",
	}
	scenario := E2EScenario{ReceiptMismatch: true}

	// Precompute the deterministic evidence root so the archived chain reader
	// confirms the exact on-chain root (G4 archived evidence).
	_, evidenceRoot, err := buildE2EEvidence(cfg, scenario)
	if err != nil {
		t.Fatalf("precompute evidence root: %v", err)
	}
	arch := &archivedChainReader{
		knownEvidenceID: hexID("evidence", cfg.OperationID),
		root:            evidenceRoot,
		block:           1_234_567 + cfg.IssueTime%100,
		txHash:          hexID("tx", cfg.OperationID),
	}

	realExec := transitionexec.New(db)
	orch := NewE2EOrchestrator(realExec, db)
	orch.WithChainReader(arch)
	orch.WithOTAProductionCAS(realExec) // the RM2-06C-B write-side closure

	res, err := orch.Run(ctx, cfg, scenario)
	if err != nil {
		t.Fatalf("orchestrator Run (execution failure): %v", err)
	}
	if res.SettlementState != evidencev29.StateSettledUntrusted {
		t.Fatalf("execution failure must settle untrusted, got %s", res.SettlementState)
	}
	if res.TransitionRequirementStatus != "SATISFIED" {
		t.Fatalf("untrusted settlement must reach SATISFIED feedback, got %q", res.TransitionRequirementStatus)
	}

	// The production orchestrator's write-side closure advanced the twin-table
	// head N (ACTIVE) -> N+1 (SUSPENDED) for the gateway's OTA_KEY_GRANT.
	var epoch int64
	var status string
	if err := db.QueryRowContext(ctx, `
SELECT current_epoch, current_status FROM capability_heads
WHERE subject_id = ? AND domain = 'ota' AND capability_type = ?`,
		gw, OTAKeyGrantCapabilityType).Scan(&epoch, &status); err != nil {
		t.Fatalf("read twin-table head after orchestrated settlement: %v", err)
	}
	if status != "SUSPENDED" {
		t.Fatalf("settlement must SUSPEND the OTA_KEY_GRANT twin-table head, got status=%s", status)
	}
	if epoch != 2 { // seeded ACTIVE = epoch 1, settlement CAS advance -> 2 (N+1)
		t.Fatalf("twin-table head must advance N -> N+1 (SUSPENDED), got epoch=%d", epoch)
	}
	t.Logf("settlement -> CAS: OTA_KEY_GRANT head = epoch %d SUSPENDED (loop write-side closed)", epoch)
}
