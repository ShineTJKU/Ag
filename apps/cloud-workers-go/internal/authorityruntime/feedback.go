package authorityruntime

// feedback.go — FeedbackPort / TransitionAdapter (V2.9.2 §98 TransitionCoordinator
// + §101.1 G6-FEEDBACK production call site).
//
// The evidencev29.TransitionCoordinator (§98.1) is the orchestrator that turns a
// Settlement-derived StateTransitionRequirement into a real state transition and
// only marks it SATISFIED after the target new state genuinely formed and was
// re-verified. This adapter is the production boundary that gives the coordinator
// a call site inside AuthorityRuntime (G3-WIRING: "每个 P0 规范包有生产调用点"),
// so the orchestrator library is never dead code.
//
// Role separation (consistent with the other AuthorityRuntime adapters):
//   - The adapter does NOT re-implement authority semantics (DEG-1). It maps a
//     settled settlement to the typed requirement and delegates the actual
//     authority command + new-state re-read to the bound TransitionExecutor
//     supplied by the production host (the only place that touches
//     DomainCapabilityEpoch / Binding / DomainUseKeyEpoch state).
//   - Fail-closed: a settlement that is not settled yields an error; it never
//     fabricates a requirement or a SATISFIED outcome.

import (
	"context"
	"errors"
	"fmt"

	"aegisdrive/evidencev29"
)

// FeedbackPort is the production boundary for settlement-driven reverse
// governance (G6-FEEDBACK). It turns a completed settlement into a typed state
// transition and returns the TransitionEvidence that proves the new state
// formed, or fails closed.
type FeedbackPort interface {
	// RunSettlementFeedback drives a settled settlement's derived requirement
	// through the TransitionCoordinator. Returns the (now satisfied) requirement
	// and the transition evidence. Non-nil error means the target new state did
	// NOT form (never a fabricated SATISFIED).
	RunSettlementFeedback(ctx context.Context, settled *evidencev29.Settlement) (*evidencev29.StateTransitionRequirement, *evidencev29.TransitionEvidence, error)
}

// TransitionAdapter is the FeedbackPort backed by evidencev29's
// TransitionCoordinator plus a host-supplied TransitionExecutor.
type TransitionAdapter struct {
	coord *evidencev29.TransitionCoordinator
}

// NewTransitionAdapter builds the feedback adapter. A nil executor/policy yields
// a fail-closed adapter (any RunSettlementFeedback returns an error).
func NewTransitionAdapter(exec evidencev29.TransitionExecutor) *TransitionAdapter {
	if exec == nil {
		return &TransitionAdapter{}
	}
	return &TransitionAdapter{
		coord: evidencev29.NewTransitionCoordinator(exec, &evidencev29.FeedbackPolicy{AllowAuto: true}),
	}
}

var _ FeedbackPort = (*TransitionAdapter)(nil)

// requirementFor maps a settled settlement to the typed transition requirement
// per its domain/result (§101.1 cases). OTA evidence conflict (SETTLED_UNTRUSTED)
// maps to SUSPEND_CAPABILITY (Case A). DigitalKey settlement to REBIND_DEVICE
// (Case B). Unknown settled kinds fail closed.
func requirementFor(settled *evidencev29.Settlement) (evidencev29.RequirementType, error) {
	if settled == nil {
		return "", errors.New("authorityruntime: nil settlement")
	}
	switch {
	case settled.Type == evidencev29.SettlementUpgrade &&
		settled.Result == string(evidencev29.StateSettledUntrusted):
		return evidencev29.ReqSuspendCapability, nil
	case settled.Type == evidencev29.SettlementDigitalKey &&
		settled.Result == string(evidencev29.StateSettledUntrusted):
		return evidencev29.ReqRebindDevice, nil
	case settled.Type == evidencev29.SettlementV2XEvent &&
		settled.Result == string(evidencev29.StateSettledUntrusted):
		// Case V (RM2 D2 §73): an adverse V2X settlement drives LOWER_TRUST — the
		// authoritative V2X trust tier is degraded by the transitionexec so the
		// next evaluation reads a reduced support weight (never direct SQL).
		return evidencev29.ReqLowerTrust, nil
	}
	return "", fmt.Errorf("authorityruntime: no typed transition for settlement type=%s result=%s (fail-closed)",
		settled.Type, settled.Result)
}

// RunSettlementFeedback implements FeedbackPort.
func (a *TransitionAdapter) RunSettlementFeedback(ctx context.Context, settled *evidencev29.Settlement) (*evidencev29.StateTransitionRequirement, *evidencev29.TransitionEvidence, error) {
	if a.coord == nil {
		return nil, nil, errors.New("authorityruntime: feedback adapter has no executor bound — feedback transition is DENIED (fail-closed)")
	}
	if settled == nil {
		return nil, nil, errors.New("authorityruntime: nil settlement")
	}
	typ, err := requirementFor(settled)
	if err != nil {
		return nil, nil, err
	}
	object := settled.OperationID
	if object == "" {
		return nil, nil, errors.New("authorityruntime: settled settlement has no operation id to bind the transition (fail-closed)")
	}
	// For a V2X adverse settlement (LOWER_TRUST) the affected trust subject is the
	// offending V2X source entity (the malicious sender), surfaced via SubjectID by
	// the settlement worker — not the generic operation id. Fall back to the
	// operation id only when the subject was not surfaced.
	if typ == evidencev29.ReqLowerTrust && settled.SubjectID != "" {
		object = settled.SubjectID
	}

	auth := evidencev29.AuthGovernanceApproval
	if typ == evidencev29.ReqRebindDevice {
		auth = evidencev29.AuthBothSeparate
	}
	req, err := evidencev29.RequireFromSettlement("req-"+settled.SettlementID, settled,
		typ, string(settled.Type), object, 8, auth, 0)
	if err != nil {
		return nil, nil, err
	}
	reqResult, evid, err := a.coord.Execute(ctx, req)
	if err != nil {
		return reqResult, nil, err
	}
	if reqResult == nil || reqResult.Status != evidencev29.ReqStatusSatisfied || evid == nil {
		return nil, nil, errors.New("authorityruntime: feedback transition did not reach SATISFIED with evidence (fail-closed)")
	}
	return reqResult, evid, nil
}
