package evidencev29

// coordinator_test.go — G6-FEEDBACK (V2.9.2 §98 / §101.1) contract tests for the
// TransitionCoordinator. Case A (OTA evidence conflict -> SUSPEND_CAPABILITY ->
// new DomainCapabilityEpoch) is exercised end-to-end through a fake
// TransitionExecutor that faithfully re-reads the "authority" state, and the
// fail-closed boundary is proven: the requirement is NEVER marked SATISFIED
// unless the target new state really formed and a TransitionEvidence was produced.

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// fix returns a deterministic 0x-hex digest for a label.
func txDigest(label string) string {
	return h256Hex("AEGIS:TEST:DIGEST", []byte(label))
}

// buildSettledConflict drives a settlement to a terminal SETTLED_UNTRUSTED result
// (the Case A OTA evidence-conflict outcome) through the genuine state machine.
func buildSettledConflict(t *testing.T, id string) *Settlement {
	t.Helper()
	s := &Settlement{
		SettlementID:  id,
		Type:          SettlementUpgrade,
		OperationID:   "op-ota-" + id,
		AuthDomain:    "evidence-settlement-plane",
		PolicyVersion: 7,
	}
	if err := Propose(s); err != nil {
		t.Fatalf("Propose: %v", err)
	}
	if err := s.CollectEvidence(txDigest("root-"+id), "evset-"+id); err != nil {
		t.Fatalf("CollectEvidence: %v", err)
	}
	if err := s.CompleteEvidence(); err != nil {
		t.Fatalf("CompleteEvidence: %v", err)
	}
	if err := s.AnchorPending(); err != nil {
		t.Fatalf("AnchorPending: %v", err)
	}
	anch := BuildLocalAnchorReceipt("anchor-"+id, s.EvidenceRoot, s.EvidenceRoot, "0xTx"+id,
		"chain-anchor-plane", true, true, 42, s.EvidenceRoot)
	if err := s.ApplyAnchor(anch); err != nil {
		t.Fatalf("ApplyAnchor: %v", err)
	}
	// OTA evidence conflict => SETTLED_UNTRUSTED (not trusted).
	if err := s.Finalize(string(StateSettledUntrusted), 1); err != nil {
		t.Fatalf("Finalize: %v", err)
	}
	return s
}

// fakeExecutor is a TransitionExecutor that simulates the AuthorityRuntime
// performing typed authority commands. `formed` controls whether the reported
// new state really formed (re-read from an in-memory "authority" table).
type fakeExecutor struct {
	formed    bool
	lastPlan  CapabilityTransitionPlan
	callCount int
}

func (f *fakeExecutor) SuspendOrRestrictCapability(_ context.Context, plan CapabilityTransitionPlan) (CapabilityTransitionResult, error) {
	f.lastPlan = plan
	f.callCount++
	if !f.formed {
		// Simulates the authority layer NOT having persisted the new epoch
		// (e.g. governance proposal pending / re-read shows no formed state).
		return CapabilityTransitionResult{CapabilityEpochID: "", NewEpochStatus: "PROPOSED"}, nil
	}
	// Faithful Case A: new DomainCapabilityEpoch really formed (SUSPENDED),
	// old epoch SUPERSEDED, governance root recorded.
	return CapabilityTransitionResult{
		CapabilityEpochID: txDigest("cap-epoch-" + plan.AffectedObjectID),
		NewEpochStatus:    "SUSPENDED",
		OldEpochStatus:    "SUPERSEDED",
		GovernanceRoot:    txDigest("gov-" + plan.AffectedObjectID),
		ReadBackBlock:     88,
	}, nil
}

func (f *fakeExecutor) ReplaceBinding(_ context.Context, plan BindingReplacementPlan) (BindingReplacementResult, error) {
	return BindingReplacementResult{NewBindingID: txDigest("bind-" + plan.AffectedObjectID),
		NewBindingStatus: "ACTIVE", OldBindingStatus: "REPLACED", ReadBackBlock: 91}, nil
}

func (f *fakeExecutor) RotateUseKey(_ context.Context, plan UseKeyRotationPlan) (UseKeyRotationResult, error) {
	return UseKeyRotationResult{NewUseKeyEpochID: txDigest("key-" + plan.AffectedObjectID),
		NewUseKeyEpochStatus: "ACTIVE", OldUseKeyEpochStatus: "RETIRED", ReadBackBlock: 95}, nil
}

// LowerTrust / RestoreTrust satisfy the TransitionExecutor interface for the
// V2X G6-FEEDBACK legs (RM2 D2 §73). They mirror the formed/unformed stub
// semantics above; no test in this file exercises the V2X trust legs directly.
// NOTE: the vendor copy of this test never compiled (vendor packages are not
// test roots); the missing methods were added here so the synced source-module
// test compiles and passes.
func (f *fakeExecutor) LowerTrust(_ context.Context, plan TrustLoweringPlan) (TrustLoweringResult, error) {
	f.callCount++
	if !f.formed {
		return TrustLoweringResult{NewTrustEpochID: "", NewStatus: "PROPOSED"}, nil
	}
	return TrustLoweringResult{NewTrustEpochID: txDigest("trust-low-" + plan.AffectedObjectID),
		NewScore: 30, NewLevel: "LOW", NewStatus: "ACTIVE_WITH_MONITORING", OldStatus: "ACTIVE", ReadBackBlock: 99}, nil
}

func (f *fakeExecutor) RestoreTrust(_ context.Context, plan TrustRestorePlan) (TrustRestoreResult, error) {
	f.callCount++
	if !f.formed {
		return TrustRestoreResult{NewTrustEpochID: "", NewStatus: "PROPOSED"}, nil
	}
	return TrustRestoreResult{NewTrustEpochID: txDigest("trust-res-" + plan.AffectedObjectID),
		NewScore: 80, NewLevel: "HIGH", NewStatus: "ACTIVE", OldStatus: "ACTIVE_WITH_MONITORING", ReadBackBlock: 101}, nil
}

func TestCaseA_OTAConflict_SuspendCapability_RealLoop(t *testing.T) {
	ctx := context.Background()
	settled := buildSettledConflict(t, "S-A")
	exec := &fakeExecutor{formed: true}
	coord := NewTransitionCoordinator(exec, &FeedbackPolicy{AllowAuto: true})

	req, err := RequireFromSettlement("REQ-A", settled, ReqSuspendCapability,
		"OTA", txDigest("veh-ota-1"), 9, AuthGovernanceApproval, 0)
	if err != nil {
		t.Fatalf("RequireFromSettlement: %v", err)
	}

	done, evid, err := coord.Execute(ctx, req)
	if err != nil {
		t.Fatalf("Case A Execute: %v", err)
	}
	// The only correct SATISFIED is after the new state really formed.
	if done.Status != ReqStatusSatisfied {
		t.Fatalf("expected SATISFIED, got %s", done.Status)
	}
	if evid == nil {
		t.Fatalf("SATISFIED must carry a TransitionEvidence (hard boundary)")
	}
	if evid.TargetNewStateView == "" || evid.ExecuteResult != "SUSPENDED" {
		t.Fatalf("evidence must bind the formed new state, got result=%q", evid.ExecuteResult)
	}
	if !strings.HasPrefix(evid.EvidenceID, "0x") || len(evid.EvidenceID) != 66 {
		t.Fatalf("evidence id not a canonical 0x-64hex digest: %q", evid.EvidenceID)
	}
	// The executor was called exactly once with the typed capability plan, and
	// the new capability epoch really formed (old SUPERSEDED).
	if exec.callCount != 1 {
		t.Fatalf("expected exactly 1 capability execution, got %d", exec.callCount)
	}
	if exec.lastPlan.AffectedObjectID != txDigest("veh-ota-1") {
		t.Fatalf("plan bound wrong object: %q", exec.lastPlan.AffectedObjectID)
	}
	if strings.TrimSpace(evid.GovernanceRoot) == "" {
		t.Fatalf("governance root must be recorded for a capability transition")
	}
}

func Test_Requirement_NeverSatisfied_WhenStateNotFormed(t *testing.T) {
	// The core G6-FEEDBACK acceptance: a requirement is NEVER marked SATISFIED
	// when the target new state did not really form (e.g. the authority layer
	// returned PROPOSED / no epoch). fail-closed.
	ctx := context.Background()
	settled := buildSettledConflict(t, "S-B")
	exec := &fakeExecutor{formed: false}
	coord := NewTransitionCoordinator(exec, &FeedbackPolicy{AllowAuto: true})

	req, _ := RequireFromSettlement("REQ-B", settled, ReqSuspendCapability,
		"OTA", txDigest("veh-ota-2"), 8, AuthGovernanceApproval, 0)

	done, evid, err := coord.Execute(ctx, req)
	if evid != nil {
		t.Fatalf("no evidence may exist for an unformed state")
	}
	if err == nil {
		t.Fatalf("expected fail-closed error when target state did not form")
	}
	if !errors.Is(err, ErrUnsatisfiableState) {
		t.Fatalf("expected ErrUnsatisfiableState, got %v", err)
	}
	_ = done
	if req.Status == ReqStatusSatisfied {
		t.Fatalf("requirement must NEVER be SATISFIED before the target state really forms")
	}
}

func Test_ExpiredRequirement_NeverSatisfied_TR06(t *testing.T) {
	ctx := context.Background()
	settled := buildSettledConflict(t, "S-C")
	exec := &fakeExecutor{formed: true}
	coord := NewTransitionCoordinator(exec, &FeedbackPolicy{AllowAuto: true})

	req, _ := RequireFromSettlement("REQ-C", settled, ReqSuspendCapability,
		"OTA", txDigest("veh-ota-3"), 9, AuthGovernanceApproval, 10) // deadline in the past

	_, evid, err := coord.Execute(ctx, req)
	if evid != nil || err == nil {
		t.Fatalf("expired requirement must fail closed with no evidence")
	}
	if !errors.Is(err, ErrExpiredRequirement) {
		t.Fatalf("expected ErrExpiredRequirement, got %v", err)
	}
	if req.Status == ReqStatusSatisfied {
		t.Fatalf("expired requirement must never be SATISFIED (TR-06)")
	}
	if req.Status != ReqStatusExpired {
		t.Fatalf("expired requirement should be marked EXPIRED, got %s", req.Status)
	}
}

func Test_IdempotencyDedup_TR01(t *testing.T) {
	ctx := context.Background()
	settled := buildSettledConflict(t, "S-D")
	exec := &fakeExecutor{formed: true}
	coord := NewTransitionCoordinator(exec, &FeedbackPolicy{AllowAuto: true})

	req, _ := RequireFromSettlement("REQ-D", settled, ReqSuspendCapability,
		"OTA", txDigest("veh-ota-4"), 8, AuthGovernanceApproval, 0)

	if _, _, err := coord.Execute(ctx, req); err != nil {
		t.Fatalf("first execute: %v", err)
	}
	// TR-01: a duplicate requirement on the same source_settlement + object + type
	// is deduped and must NOT re-execute.
	req2, _ := RequireFromSettlement("REQ-D-dup", settled, ReqSuspendCapability,
		"OTA", txDigest("veh-ota-4"), 8, AuthGovernanceApproval, 0)
	_, _, err := coord.Execute(ctx, req2)
	if err == nil {
		t.Fatalf("duplicate execution must be rejected (TR-01)")
	}
	if !errors.Is(err, ErrDuplicateExecution) {
		t.Fatalf("expected ErrDuplicateExecution, got %v", err)
	}
	if exec.callCount != 1 {
		t.Fatalf("duplicate must not trigger a second authority command, got %d calls", exec.callCount)
	}
}

func Test_TypedDispatch_RebindAndRotate(t *testing.T) {
	ctx := context.Background()

	bind := buildSettledConflict(t, "S-E")
	exec := &fakeExecutor{formed: true}
	coord := NewTransitionCoordinator(exec, &FeedbackPolicy{AllowAuto: true})
	breq, _ := RequireFromSettlement("REQ-E1", bind, ReqRebindDevice,
		"DIGITAL_KEY", txDigest("dev-1"), 7, AuthBothSeparate, 0)
	finalReq, evid, err := coord.Execute(ctx, breq)
	if err != nil || finalReq.Status != ReqStatusSatisfied || evid == nil {
		t.Fatalf("REBIND execute: status=%v err=%v evid=%v", finalReq.Status, err, evid != nil)
	}
	if evid.ExecuteResult != "ACTIVE" {
		t.Fatalf("rebind evidence must bind ACTIVE new binding, got %q", evid.ExecuteResult)
	}

	rot := buildSettledConflict(t, "S-F")
	exec2 := &fakeExecutor{formed: true}
	coord2 := NewTransitionCoordinator(exec2, &FeedbackPolicy{AllowAuto: true})
	rreq, _ := RequireFromSettlement("REQ-F1", rot, ReqRotateUseKey,
		"OTA", txDigest("key-1"), 7, AuthGovernanceApproval, 0)
	finalR, evidR, err := coord2.Execute(ctx, rreq)
	if err != nil || finalR.Status != ReqStatusSatisfied || evidR == nil {
		t.Fatalf("ROTATE execute: status=%v err=%v evid=%v", finalR.Status, err, evidR != nil)
	}
	if evidR.ExecuteResult != "ACTIVE" {
		t.Fatalf("rotate evidence must bind ACTIVE new epoch, got %q", evidR.ExecuteResult)
	}
}

func Test_UnsupportedType_NotAutomation(t *testing.T) {
	ctx := context.Background()
	settled := buildSettledConflict(t, "S-G")
	exec := &fakeExecutor{formed: true}
	coord := NewTransitionCoordinator(exec, &FeedbackPolicy{AllowAuto: true})
	req, _ := RequireFromSettlement("REQ-G", settled, ReqManualReview,
		"OTA", txDigest("man-1"), 9, AuthLocalHardware, 0)
	_, evid, err := coord.Execute(ctx, req)
	if evid != nil {
		t.Fatalf("MANUAL_REVIEW must not auto-produce evidence")
	}
	if err == nil || !errors.Is(err, ErrUnsupportedType) {
		t.Fatalf("expected ErrUnsupportedType, got %v", err)
	}
	if req.Status == ReqStatusSatisfied {
		t.Fatalf("MANUAL_REVIEW must never be auto-SATISFIED (TR-03 monotonic-safe only)")
	}
}
