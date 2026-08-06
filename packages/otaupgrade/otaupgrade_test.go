package otaupgrade

import (
	"fmt"
	"strings"
	"testing"

	"aegisdrive/trust"
)

// ===========================================================================
// Test helpers
// ===========================================================================

func hx(i int) string { return fmt.Sprintf("0x%064x", i) }

func idx(s string) string {
	// deterministic 0x+64 from a plain label
	return stableHash("TEST", s)
}

func lowRiskAllowDecision(t *testing.T) *trust.TrustDecisionSnapshot {
	t.Helper()
	p := &trust.UnifiedTrustProfile{
		TrustSubjectID: idx("vehicle-1"),
		Aggregate: &trust.Aggregate{
			DistinctFinalizedEvents: 25,
			ActivityCredit:          35_000_000,
		},
		Level:       trust.TrustLevelHigh,
		Restriction: trust.RestrictionNone,
	}
	d, err := trust.MakeTrustDecision(p, trust.DecisionInput{OperationID: hx(7), HighRisk: true}, 1_720_000_000)
	if err != nil {
		t.Fatalf("make trust decision: %v", err)
	}
	if d.Decision != trust.DecisionAllow {
		t.Fatalf("expected ALLOW decision, got %s", d.Decision)
	}
	return d
}

func denyDecision(t *testing.T) *trust.TrustDecisionSnapshot {
	t.Helper()
	p := &trust.UnifiedTrustProfile{
		TrustSubjectID: idx("vehicle-2"),
		Aggregate: &trust.Aggregate{
			DistinctFinalizedEvents: 5,
			ActivityCredit:          5_000_000,
			AdverseExposure:         1,
		},
		Level:       trust.TrustLevelLow,
		Restriction: trust.RestrictionRevoked,
	}
	d, err := trust.MakeTrustDecision(p, trust.DecisionInput{OperationID: hx(8), HighRisk: true}, 1_720_000_000)
	if err != nil {
		t.Fatalf("make deny decision: %v", err)
	}
	return d
}

func newPermit(t *testing.T, view *OtaTrustView, status PermitStatus) *UpgradePermit {
	t.Helper()
	iss, err := IssuePermit(&UpgradePermitAuthorize{
		ReleaseID:                        idx("releaseA"),
		CampaignID:                       idx("campaignA"),
		VehicleID:                        idx("vehicle-1"),
		GatewayBindingID:                 idx("gw-1"),
		TransitionID:                     idx("tran-1"),
		TransitionIntentHash:             idx("intent-1"),
		ManifestHash:                     idx("manifest-1"),
		ReleaseCryptoCommitmentHash:      idx("rcc-1"),
		ChunkMerkleRoot:                  idx("merkle-1"),
		ContentKeyIDHash:                 idx("ckey-1"),
		RequiredGatewayKeyAgreementEpoch: 5,
		TargetEcuSetRoot:                 idx("ecuset-1"),
		ExpectedPostStateHash:            idx("post-1"),
		GatewayExecutionIndex:            9,
		MaximumAttempts:                  3,
		Identity: &IdentitySnapshot{
			LegitimacySnapshotID: idx("legit-1"),
			TrustEventRoot:       idx("te-root-1"),
		},
		View:           view,
		ContextualRisk: 10,
		IssueBlock:     100,
		ValidUntil:     1_730_000_000,
	}, 1_720_000_000)
	if err != nil {
		t.Fatalf("issue permit: %v", err)
	}
	p := iss.Permit
	if status != "" {
		p.Status = status
	}
	return p
}

// ===========================================================================
// V-OTA: Release/Campaign/Permit TrustView
// ===========================================================================

func TestVOTA_PermitTrustView_IssuedOnlyUnderGovernedDecision(t *testing.T) {
	allow := lowRiskAllowDecision(t)
	view, err := BuildOtaTrustView(TrustViewPermit, idx("permit-1"), idx("releaseA"), idx("campaignA"), allow)
	if err != nil {
		t.Fatalf("build trust view: %v", err)
	}
	if !view.AllowedToProceed() {
		t.Fatal("ALLOW view must permit proceeding")
	}
	// Determinism: same inputs -> same view root
	view2, _ := BuildOtaTrustView(TrustViewPermit, idx("permit-1"), idx("releaseA"), idx("campaignA"), allow)
	if view.ViewRoot != view2.ViewRoot {
		t.Fatal("trust view root must be deterministic")
	}
	ok, err := view.ResolveOtaTrustView()
	if err != nil || !ok {
		t.Fatalf("trust view must re-derive consistently: %v", err)
	}
	// A permit issued under this governed view must succeed and bind snapshot.
	iss, err := IssuePermit(&UpgradePermitAuthorize{
		ReleaseID: idx("releaseA"), CampaignID: idx("campaignA"),
		VehicleID: idx("vehicle-1"), GatewayBindingID: idx("gw-1"),
		TransitionID: idx("tran-1"), TransitionIntentHash: idx("intent-1"),
		ManifestHash:                idx("manifest-1"),
		ReleaseCryptoCommitmentHash: idx("rcc-1"),
		ChunkMerkleRoot:             idx("merkle-1"), ContentKeyIDHash: idx("ckey-1"),
		RequiredGatewayKeyAgreementEpoch: 5,
		TargetEcuSetRoot:                 idx("ecuset-1"), ExpectedPostStateHash: idx("post-1"),
		GatewayExecutionIndex: 9, MaximumAttempts: 3,
		Identity: &IdentitySnapshot{LegitimacySnapshotID: idx("legit-1"), TrustEventRoot: idx("te-root-1")},
		View:     view, ContextualRisk: 10, IssueBlock: 100, ValidUntil: 1_730_000_000,
	}, 1_720_000_000)
	if err != nil {
		t.Fatalf("issue permit under ALLOW view: %v", err)
	}
	if iss.Permit.TrustDecisionSnapshotID != allow.SnapshotHash {
		t.Fatal("permit must bind the governing trust decision snapshot")
	}
	if !isIndex(iss.Permit.PermitID) {
		t.Fatal("permit id must be 0x+64")
	}
}

// V-OTA: KeyGrant不是独立授权 — a DENY/REVOKED governing decision must NOT
// yield a permit, and a permit without a governing snapshot must be rejected.
func TestVOTA_KeyGrantNotIndependentAuthorization(t *testing.T) {
	deny := denyDecision(t)
	view, err := BuildOtaTrustView(TrustViewPermit, idx("permit-deny"), idx("releaseA"), idx("campaignA"), deny)
	if err != nil {
		t.Fatalf("build deny view: %v", err)
	}
	if view.AllowedToProceed() {
		t.Fatal("DENY view must NOT allow proceeding")
	}
	// Issuing a permit under a deny view must fail (fail-closed).
	_, err = IssuePermit(&UpgradePermitAuthorize{
		ReleaseID: idx("releaseA"), CampaignID: idx("campaignA"),
		VehicleID: idx("vehicle-2"), GatewayBindingID: idx("gw-1"),
		TransitionID: idx("tran-2"), TransitionIntentHash: idx("intent-2"),
		ManifestHash:                idx("manifest-2"),
		ReleaseCryptoCommitmentHash: idx("rcc-2"),
		ChunkMerkleRoot:             idx("merkle-2"), ContentKeyIDHash: idx("ckey-2"),
		Identity: &IdentitySnapshot{LegitimacySnapshotID: idx("legit-1"), TrustEventRoot: idx("te-root-1")},
		View:     view, ValidUntil: 1_730_000_000,
	}, 1_720_000_000)
	if err == nil {
		t.Fatal("permit must NOT be issued under a DENY governing decision (KeyGrant is not an independent authorization)")
	}
}

// V-OTA: current PACKAGE mode regression — permit flow preserves the legacy
// AES-GCM CEK wrap fields so the existing delivery path is not broken.
func TestVOTA_CEK_KeyGrantPreservesAesGcmCompat(t *testing.T) {
	view, _ := BuildOtaTrustView(TrustViewPermit, idx("permit-compat"), idx("releaseA"), idx("campaignA"), lowRiskAllowDecision(t))
	p := newPermit(t, view, PermitIssued)
	// Legacy-shaped CEK delivery (wrapped_cek, nonce, tag) as produced by the
	// existing AES-256-GCM key-wrap path.
	delivery := &KeyGrantDelivery{
		WrappedCEKB64:      generateB64("32wrapper-bytes-plainAESGCM-cek"),
		EphemeralPublicKey: generateB64("ephemeral-gw-ecdh-public"),
		WrapNonceB64:       generateB64("gcm-nonce"),
		WrapTagB64:         generateB64("gcm-tag"),
		WrapAADHash:        idx("aad-1"),
		WrapAlgorithm:      "ECDH_P256_HKDF_SHA256_AES_256_GCM",
	}
	grant, err := DeriveKeyGrant(p, delivery, 1_721_000_000)
	if err != nil {
		t.Fatalf("derive key grant from permit: %v", err)
	}
	if grant.PermitID != p.PermitID {
		t.Fatal("grant must be bound to the issuing permit")
	}
	if grant.WrappedCEKHash == "" || !isIndex(grant.WrappedCEKHash) {
		t.Fatal("grant must carry a wrapped CEK hash commitment")
	}
	// Audit view must never leak the CEK (CEK不上日志).
	audit := AuditViewOfKeyGrant(delivery)
	if strings.Contains(audit.WrappedCEK, delivery.WrappedCEKB64) || audit.WrappedCEK != "[REDACTED]" {
		t.Fatalf("CEK must be redacted in audit view, got be %q", audit.WrappedCEK)
	}
}

// V-OTA: KeyGrant must not be derivable without a permit (independent
// authorization rejected).
func TestVOTA_KeyGrantRejectedWithoutPermit(t *testing.T) {
	delivery := &KeyGrantDelivery{
		WrappedCEKB64: generateB64("x"), WrapNonceB64: generateB64("n"), WrapTagB64: generateB64("t"),
	}
	if _, err := DeriveKeyGrant(nil, delivery, 1_721_000_000); err == nil {
		t.Fatal("key grant must be rejected without a permit")
	}
}

// V-OTA: GCM tag failure / CEK preservation — a delivery missing the tag is
// rejected (fail-closed) because the wrap fields are mandatory.
func TestVOTA_GCMTagMissingRejected(t *testing.T) {
	view, _ := BuildOtaTrustView(TrustViewPermit, idx("permit-gcm"), idx("releaseA"), idx("campaignA"), lowRiskAllowDecision(t))
	p := newPermit(t, view, PermitIssued)
	bad := &KeyGrantDelivery{WrappedCEKB64: generateB64("w")} // no nonce, no tag
	if _, err := DeriveKeyGrant(p, bad, 1_721_000_000); err == nil {
		t.Fatal("key grant with missing AES-GCM wrap fields must be rejected")
	}
}

// V-OTA: 刷写中撤销 — a revoked permit must not mint a grant nor issue.
func TestVOTA_RevokedPermitCannotIssueGrant(t *testing.T) {
	view, _ := BuildOtaTrustView(TrustViewPermit, idx("permit-revoke"), idx("releaseA"), idx("campaignA"), lowRiskAllowDecision(t))
	p := newPermit(t, view, PermitExecuting)
	if err := p.Revoke(); err != nil {
		t.Fatalf("revoke executing permit: %v", err)
	}
	if p.Status != PermitRevoked {
		t.Fatal("permit must transition to REVOKED")
	}
	delivery := &KeyGrantDelivery{WrappedCEKB64: generateB64("w"), WrapNonceB64: generateB64("n"), WrapTagB64: generateB64("t")}
	if _, err := DeriveKeyGrant(p, delivery, 1_721_000_000); err == nil {
		t.Fatal("revoked permit must not mint a key grant")
	}
}

// ===========================================================================
// V-OTA: 多ECU依赖 / DependencyGraph
// ===========================================================================

func TestVOTA_MultiEcu_DependencyGraph(t *testing.T) {
	// ECU_B depends on ECU_A; ECU_C depends on ECU_B.
	g := &EcuUpdateDependencyGraph{
		ReleaseID:         idx("releaseA"),
		VehiclePlatformID: idx("platform-1"),
		Nodes: []EcuNode{
			{EcuID: idx("ecuA")},
			{EcuID: idx("ecuB")},
			{EcuID: idx("ecuC")},
		},
		Edges: []DependencyEdge{
			{From: idx("ecuB"), To: idx("ecuA")},
			{From: idx("ecuC"), To: idx("ecuB")},
		},
		GraphVersion: 1,
	}
	if err := g.Seal(); err != nil {
		t.Fatalf("seal graph: %v", err)
	}
	if err := g.Validate(); err != nil {
		t.Fatalf("validate graph: %v", err)
	}
	if g.HasCycle() {
		t.Fatal("acyclic graph must not report a cycle")
	}
	order, err := g.TopologicalOrder()
	if err != nil {
		t.Fatalf("topo order: %v", err)
	}
	// A must come before C (transitive dependency respected) in topo order.
	ai, bi, ci := -1, -1, -1
	for i, id := range order {
		switch id {
		case idx("ecuA"):
			ai = i
		case idx("ecuB"):
			bi = i
		case idx("ecuC"):
			ci = i
		}
	}
	if ai < 0 || bi < 0 || ci < 0 {
		t.Fatalf("order missing ECU: %v", order)
	}
	if !(ai < bi && bi < ci) {
		t.Fatalf("topo order must respect dependencies, got %v", order)
	}
}

func TestVOTA_MultiEcu_CycleRejected(t *testing.T) {
	// A<->B cycle.
	g := &EcuUpdateDependencyGraph{
		ReleaseID: idx("releaseA"),
		Nodes:     []EcuNode{{EcuID: idx("ecuA")}, {EcuID: idx("ecuB")}},
		Edges: []DependencyEdge{
			{From: idx("ecuB"), To: idx("ecuA")},
			{From: idx("ecuA"), To: idx("ecuB")},
		},
	}
	if !g.HasCycle() {
		t.Fatal("cyclic graph must report a cycle")
	}
	if _, err := g.TopologicalOrder(); err == nil {
		t.Fatal("topo order must fail for a cyclic graph")
	}
	if err := g.Validate(); err == nil {
		t.Fatal("validate must reject a cyclic graph")
	}
}

func TestVOTA_MultiEcu_DanglingPrerequisiteRejected(t *testing.T) {
	g := &EcuUpdateDependencyGraph{
		ReleaseID: idx("releaseA"),
		Nodes:     []EcuNode{{EcuID: idx("ecuA")}},
		Edges:     []DependencyEdge{{From: idx("ecuA"), To: idx("ghost")}},
	}
	if err := g.Validate(); err == nil {
		t.Fatal("dangling prerequisite edge must be rejected")
	}
}

// ===========================================================================
// V-OTA: 部分成功 / 回滚 / AtomicUpdateGroup
// ===========================================================================

func TestVOTA_PartialSuccess_SafetyCriticalQuarantines(t *testing.T) {
	// A safety-critical atomic group with one failed ECU must quarantine, never
	// settle directly as a trusted vehicle upgrade (V2.4 §78.2).
	grp := &AtomicUpdateGroup{
		AtomicGroupID:  idx("group-critical"),
		EcuSet:         []string{idx("ecuA"), idx("ecuB")},
		SuccessPolicy:  SuccessAllRequired,
		SafetyCritical: true,
	}
	outcome, err := grp.DetermineGroupOutcome([]EcuResult{
		{EcuID: idx("ecuA"), Status: EcuSucceeded},
		{EcuID: idx("ecuB"), Status: EcuFailed},
	})
	if err != nil {
		t.Fatalf("determine outcome: %v", err)
	}
	if outcome != EcuQuarantined {
		t.Fatalf("safety-critical partial success must be QUARANTINED, got %s", outcome)
	}
}

func TestVOTA_PartialSuccess_QuorumPolicy(t *testing.T) {
	// Non-safety-critical group under QUORUM policy may settle partial success.
	grp := &AtomicUpdateGroup{
		AtomicGroupID:         idx("group-quorum"),
		EcuSet:                []string{idx("ecuA"), idx("ecuB"), idx("ecuC")},
		SuccessPolicy:         SuccessQuorum,
		PartialSuccessAllowed: true,
	}
	outcome, err := grp.DetermineGroupOutcome([]EcuResult{
		{EcuID: idx("ecuA"), Status: EcuSucceeded},
		{EcuID: idx("ecuB"), Status: EcuSucceeded},
		{EcuID: idx("ecuC"), Status: EcuFailed},
	})
	if err != nil {
		t.Fatalf("determine quorum: %v", err)
	}
	if outcome != EcuSucceeded {
		t.Fatalf("quorum majority must succeed, got %s", outcome)
	}
}

func TestVOTA_PartialSuccess_AllRequiredFails(t *testing.T) {
	grp := &AtomicUpdateGroup{
		AtomicGroupID: idx("group-allreq"),
		EcuSet:        []string{idx("ecuA"), idx("ecuB")},
		SuccessPolicy: SuccessAllRequired,
	}
	outcome, err := grp.DetermineGroupOutcome([]EcuResult{
		{EcuID: idx("ecuA"), Status: EcuSucceeded},
		{EcuID: idx("ecuB"), Status: EcuFailed},
	})
	if err != nil {
		t.Fatalf("determine: %v", err)
	}
	if outcome != EcuFailed {
		t.Fatalf("ALL_REQUIRED with one failure must fail, got %s", outcome)
	}
}

func TestVOTA_Rollback_PartialStateQuarantined(t *testing.T) {
	view, _ := BuildOtaTrustView(TrustViewPermit, idx("permit-tx"), idx("releaseA"), idx("campaignA"), lowRiskAllowDecision(t))
	p := newPermit(t, view, PermitExecuting)
	vtx, err := NewUpgradeTransaction(p, idx("vehicle-1"))
	if err != nil {
		t.Fatalf("new transaction: %v", err)
	}
	if !strings.Contains(vtx.TransactionID, "0x") {
		t.Fatal("transaction id must be indexed")
	}
	// A quarantined safety-critical group drives PARTIAL_STATE_QUARANTINED.
	_ = vtx.RecordGroupOutcome(idx("g1"), EcuQuarantined)
	_ = vtx.RecordGroupOutcome(idx("g2"), EcuSucceeded)
	if fb := vtx.SettleFinal(); fb != FailurePartialStateQuarantined {
		t.Fatalf("expected PARTIAL_STATE_QUARANTINED, got %s", fb)
	}
	if vtx.Committed {
		t.Fatal("quarantined transaction must not commit the vehicle as trusted")
	}
}

func TestVOTA_Rollback_GroupRollback(t *testing.T) {
	view, _ := BuildOtaTrustView(TrustViewPermit, idx("permit-tx2"), idx("releaseA"), idx("campaignA"), lowRiskAllowDecision(t))
	p := newPermit(t, view, PermitExecuting)
	vtx, _ := NewUpgradeTransaction(p, idx("vehicle-1"))
	_ = vtx.RecordGroupOutcome(idx("g1"), EcuRolledBack)
	if fb := vtx.SettleFinal(); fb != FailureRollbackGroup {
		t.Fatalf("expected ROLLBACK_GROUP, got %s", fb)
	}
}

func TestVOTA_Success_CommitsVehicleState(t *testing.T) {
	view, _ := BuildOtaTrustView(TrustViewPermit, idx("permit-tx3"), idx("releaseA"), idx("campaignA"), lowRiskAllowDecision(t))
	p := newPermit(t, view, PermitExecuting)
	vtx, _ := NewUpgradeTransaction(p, idx("vehicle-1"))
	_ = vtx.RecordGroupOutcome(idx("g1"), EcuSucceeded)
	_ = vtx.RecordGroupOutcome(idx("g2"), EcuSucceeded)
	if fb := vtx.SettleFinal(); fb != "" {
		t.Fatalf("all-success transaction must settle clean, got %s", fb)
	}
	if !vtx.Committed {
		t.Fatal("all-success transaction must commit vehicle state")
	}
}

// V-OTA: Gateway self-update可恢复
func TestVOTA_GatewaySelfUpdate_Recoverable(t *testing.T) {
	rec, err := ValidateGatewaySelfUpdate(&GatewaySelfUpdateRecovery{
		GatewayEcuID:               idx("gateway-self"),
		PermitPreserved:            true,
		ExecutionIndexPreserved:    true,
		EvidenceJournalPreserved:   true,
		RecoveryPartitionAvailable: true,
	})
	if err != nil {
		t.Fatalf("valid self-update recovery: %v", err)
	}
	if rec.GatewayEcuID == "" {
		t.Fatal("self-update recovery must carry gateway ECU id")
	}
}

func TestVOTA_GatewaySelfUpdate_NoRecoveryChannelFails(t *testing.T) {
	_, err := ValidateGatewaySelfUpdate(&GatewaySelfUpdateRecovery{
		GatewayEcuID:               idx("gateway-self"),
		PermitPreserved:            true,
		ExecutionIndexPreserved:    true,
		EvidenceJournalPreserved:   true,
		RecoveryPartitionAvailable: false, // no recovery partition
	})
	if err == nil {
		t.Fatal("gateway self-update without recovery channel must be rejected")
	}
}

func TestVOTA_GatewaySelfUpdate_InGraph(t *testing.T) {
	g := &EcuUpdateDependencyGraph{
		ReleaseID: idx("releaseA"),
		Nodes: []EcuNode{
			{EcuID: idx("ecuA")},
			{EcuID: idx("gateway-self"), IsGatewaySelf: true},
		},
		Edges: []DependencyEdge{{From: idx("gateway-self"), To: idx("ecuA")}},
	}
	if g.GatewaySelfUpdateEcu() != idx("gateway-self") {
		t.Fatal("graph must identify the gateway self-update ECU")
	}
}

// ===========================================================================
// V-OTA: Fleet Wave自动暂停 / CampaignHealthGate
// ===========================================================================

func TestVOTA_FleetWave_AutoPauseOnCriticalFailure(t *testing.T) {
	rollout := &CampaignRolloutState{CampaignID: idx("campaignA")}
	w, err := rollout.NextWavePlanned(10, 100, 2, 3600, idx("pause-policy"))
	if err != nil {
		t.Fatalf("next wave: %v", err)
	}
	w.Status = WaveActive
	now := uint64(1_720_000_000)
	// 2 critical failures => auto-pause.
	_ = w.RecordObservation(RolloutObservation{VehicleID: idx("v1"), CriticalFail: true}, now)
	_ = w.RecordObservation(RolloutObservation{VehicleID: idx("v2"), CriticalFail: true}, now)
	if w.Evaluate(now+10) != WavePaused {
		t.Fatal("wave with critical failures at threshold must auto-pause")
	}
	if !w.AutoPauseTriggered() {
		t.Fatal("auto-pause must be attributable to critical failures")
	}
	// The next wave must be blocked (health gate failure stops the rollout).
	if _, err := rollout.NextWavePlanned(10, 100, 2, 3600, idx("pause-policy")); err == nil {
		t.Fatal("next wave must be blocked after auto-pause")
	}
}

func TestVOTA_FleetWave_PassesWhenHealthy(t *testing.T) {
	rollout := &CampaignRolloutState{CampaignID: idx("campaignB")}
	w, _ := rollout.NextWavePlanned(20, 5, 1, 60, idx("pause-policy"))
	w.Status = WaveActive
	now := uint64(1_720_000_000)
	_ = w.RecordObservation(RolloutObservation{VehicleID: idx("v1"), Succeeded: true}, now)
	_ = w.RecordObservation(RolloutObservation{VehicleID: idx("v2"), Succeeded: true}, now)
	_ = w.RecordObservation(RolloutObservation{VehicleID: idx("v3"), Succeeded: true}, now)
	_ = w.RecordObservation(RolloutObservation{VehicleID: idx("v4"), Succeeded: true}, now)
	_ = w.RecordObservation(RolloutObservation{VehicleID: idx("v5"), Succeeded: true}, now)
	if w.Evaluate(now+120) != WavePassed {
		t.Fatalf("healthy wave must pass, got %s", w.Evaluate(now+120))
	}
}

func TestVOTA_HealthGate_PauseOnHighRollback(t *testing.T) {
	gate := &CampaignHealthGate{
		MaxRollbackRate: 0.2, CriticalSafetyAlerts: 1, MinProcessed: 10,
	}
	health := &CampaignHealth{ProcessedVehicles: 100, InstallSuccess: 70, RollbackCount: 30}
	if v := gate.Evaluate(health); v != HealthPause {
		t.Fatalf("high rollback rate must pause, got %s", v)
	}
}

func TestVOTA_HealthGate_SafetyAlertFails(t *testing.T) {
	gate := &CampaignHealthGate{MaxRollbackRate: 0.2, CriticalSafetyAlerts: 1, MinProcessed: 1}
	health := &CampaignHealth{ProcessedVehicles: 50, SafetyAlerts: 1}
	if v := gate.Evaluate(health); v != HealthFail {
		t.Fatalf("a critical safety alert must fail the gate, got %s", v)
	}
}

func TestVOTA_HealthGate_PassesWithinBounds(t *testing.T) {
	gate := &CampaignHealthGate{MaxRollbackRate: 0.2, CriticalSafetyAlerts: 1, MinProcessed: 5}
	health := &CampaignHealth{ProcessedVehicles: 50, InstallSuccess: 50, RollbackCount: 1}
	if v := gate.Evaluate(health); v != HealthPass {
		t.Fatalf("healthy fleet must pass, got %s", v)
	}
}

func TestVOTA_HealthGate_AutoPausesCampaign(t *testing.T) {
	camp := &UpgradeCampaign{
		CampaignID: idx("campaignC"), ReleaseID: idx("releaseA"),
		Status: CampaignApproved,
	}
	gate := &CampaignHealthGate{MaxRollbackRate: 0.2, MinProcessed: 5}
	v, err := HealthAutoPauseCampaign(camp, gate, &CampaignHealth{ProcessedVehicles: 20, InstallSuccess: 10, RollbackCount: 8})
	if err != nil {
		t.Fatalf("health auto pause: %v", err)
	}
	if v != HealthPause {
		t.Fatalf("expected pause verdict, got %s", v)
	}
	if camp.Status != CampaignPaused {
		t.Fatalf("campaign must be paused by health gate, got %s", camp.Status)
	}
}

// generateB64 returns a deterministic long substitute for base64 secret payload
// (enough entropy to fail the auditor redaction pattern → [REDACTED]).
func generateB64(seed string) string {
	return "b64:" + seed + ":" + strings.Repeat("A1B2C3D4", 4)
}
