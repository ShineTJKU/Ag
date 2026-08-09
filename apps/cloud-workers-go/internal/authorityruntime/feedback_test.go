package authorityruntime

// feedback_test.go — production call-site tests for the FeedbackPort /
// TransitionAdapter (V2.9.2 §98 + §101.1 G6-FEEDBACK). These prove the
// evidencev29 TransitionCoordinator has a working production caller (G3-WIRING)
// and that the reverse-governance feedback loop runs end-to-end through it.

import (
	"context"
	"testing"

	"aegisdrive/evidencev29"
)

// stubExecutor is the production host's TransitionExecutor test double. When
// `formed` is false, the authority layer reports no formed new state so the
// coordinator must fail closed.
type stubExecutor struct {
	formed int // 0=unformed, else formed
}

func (s *stubExecutor) SuspendOrRestrictCapability(_ context.Context, plan evidencev29.CapabilityTransitionPlan) (evidencev29.CapabilityTransitionResult, error) {
	if s.formed == 0 {
		return evidencev29.CapabilityTransitionResult{CapabilityEpochID: "", NewEpochStatus: "PROPOSED"}, nil
	}
	return evidencev29.CapabilityTransitionResult{
		CapabilityEpochID: hx(9),
		NewEpochStatus:    "SUSPENDED",
		OldEpochStatus:    "SUPERSEDED",
		GovernanceRoot:    hx(8),
		ReadBackBlock:     77,
	}, nil
}

func (s *stubExecutor) ReplaceBinding(_ context.Context, plan evidencev29.BindingReplacementPlan) (evidencev29.BindingReplacementResult, error) {
	return evidencev29.BindingReplacementResult{
		NewBindingID: hx(7), NewBindingStatus: "ACTIVE", OldBindingStatus: "REPLACED",
	}, nil
}

func (s *stubExecutor) RotateUseKey(_ context.Context, plan evidencev29.UseKeyRotationPlan) (evidencev29.UseKeyRotationResult, error) {
	return evidencev29.UseKeyRotationResult{
		NewUseKeyEpochID: hx(6), NewUseKeyEpochStatus: "ACTIVE", OldUseKeyEpochStatus: "RETIRED",
	}, nil
}

func (s *stubExecutor) LowerTrust(_ context.Context, plan evidencev29.TrustLoweringPlan) (evidencev29.TrustLoweringResult, error) {
	return evidencev29.TrustLoweringResult{
		NewTrustEpochID: hx(5), NewScore: 65, NewLevel: "MEDIUM", NewStatus: "ACTIVE_WITH_MONITORING",
		OldStatus: "ACTIVE", ReadBackBlock: 56,
	}, nil
}

func (s *stubExecutor) RestoreTrust(_ context.Context, plan evidencev29.TrustRestorePlan) (evidencev29.TrustRestoreResult, error) {
	return evidencev29.TrustRestoreResult{
		NewTrustEpochID: hx(4), NewScore: 70, NewLevel: "HIGH", NewStatus: "ACTIVE",
		OldStatus: "ACTIVE_WITH_MONITORING", ReadBackBlock: 57,
	}, nil
}

// settledOTA builds a fully settled SETTLED_UNTRUSTED OTA settlement (Case A
// evidence conflict) using the genuine evidencev29 settlement state machine.
func settledOTA(t *testing.T, id string) *evidencev29.Settlement {
	t.Helper()
	s := &evidencev29.Settlement{
		SettlementID:  id,
		Type:          evidencev29.SettlementUpgrade,
		OperationID:   "op-" + id,
		AuthDomain:    "evidence-settlement-plane",
		ConflictRef:   "conflict-" + id,
		PolicyVersion: 7,
	}
	if err := evidencev29.Propose(s); err != nil {
		t.Fatalf("propose: %v", err)
	}
	if err := s.CollectEvidence(hx(1), "es-"+id); err != nil {
		t.Fatalf("collect: %v", err)
	}
	if err := s.CompleteEvidence(); err != nil {
		t.Fatalf("complete: %v", err)
	}
	if err := s.AnchorPending(); err != nil {
		t.Fatalf("anchor pending: %v", err)
	}
	anch := evidencev29.BuildLocalAnchorReceipt("anchor-"+id, s.EvidenceRoot, s.EvidenceRoot,
		"0xTx"+id, "chain-anchor-plane", true, true, 42, s.EvidenceRoot)
	if err := s.ApplyAnchor(anch); err != nil {
		t.Fatalf("apply anchor: %v", err)
	}
	if err := s.Finalize(string(evidencev29.StateSettledUntrusted), 1); err != nil {
		t.Fatalf("finalize: %v", err)
	}
	return s
}

func TestFeedbackAdapter_OTAConflict_CaseA_Satisfied(t *testing.T) {
	ctx := context.Background()
	settled := settledOTA(t, "S-FB-A")
	adapter := NewTransitionAdapter(&stubExecutor{formed: 1})

	req, evid, err := adapter.RunSettlementFeedback(ctx, settled)
	if err != nil {
		t.Fatalf("RunSettlementFeedback: %v", err)
	}
	if req == nil || req.Status != evidencev29.ReqStatusSatisfied {
		t.Fatalf("expected SATISFIED requirement from adapter, got %+v", req)
	}
	if evid == nil || evid.EvidenceID == "" {
		t.Fatalf("expected transition evidence, got nil")
	}
	if evid.RequirementType != evidencev29.ReqSuspendCapability {
		t.Fatalf("Case A must map to SUSPEND_CAPABILITY, got %s", evid.RequirementType)
	}
	if evid.ExecuteResult != "SUSPENDED" {
		t.Fatalf("evidence must bind the formed SUSPENDED new epoch, got %q", evid.ExecuteResult)
	}
}

func TestFeedbackAdapter_FailClosed_StateNotFormed(t *testing.T) {
	ctx := context.Background()
	settled := settledOTA(t, "S-FB-B")
	adapter := NewTransitionAdapter(&stubExecutor{formed: 0})

	_, evid, err := adapter.RunSettlementFeedback(ctx, settled)
	if evid != nil {
		t.Fatalf("no evidence when the state did not form")
	}
	if err == nil {
		t.Fatalf("adapter must fail closed when the new state did not form")
	}
}

func TestFeedbackAdapter_FailClosed_NilExecutor(t *testing.T) {
	adapter := NewTransitionAdapter(nil)
	if _, _, err := adapter.RunSettlementFeedback(context.Background(), settledOTA(t, "S-FB-C")); err == nil {
		t.Fatalf("nil executor adapter must fail closed")
	}
}
