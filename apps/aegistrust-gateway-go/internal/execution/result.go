// Package execution defines the Gateway-v2 execution/result plane.
//
// Per RM2_INT_GWV2_APLUS_BOUNDARY.md (RATIFIED), Gateway-v2 is the
// vehicle-side execution / result plane and MUST stop at execution +
// execution result/evidence. AegisTrust owns authorization, evidence
// ingestion, settlement and transition. This package therefore does NOT
// reproduce Eligibility/Capability/Trust/Settlement semantics — it only
// carries an authorized operation to an EXECUTED/FAILED state and returns a
// canonical GatewayExecutionResult envelope whose operation_id is preserved
// verbatim from the original authorization (never regenerated).
package execution

import (
	"errors"
	"time"

	protocol "aegisdrive/authorityprotocol"
)

// ExecutionProvider is a fixed identifier written into every execution
// result/evidence so an auditor can distinguish simulated execution from a
// real ECU write. It is intentionally a constant of the result plane, not a
// per-call flag that could be accidentally omitted.
const (
	ExecutionProviderSimulated = "SIMULATED"
)

// GatewayExecutionResult is the standard envelope a production Gateway-v2
// returns after carrying an authorized operation through the execution plane.
//
// OperationID MUST be passed through unchanged from the enclosing
// SignedOperationEnvelope / AuthorityPermit (the runner enforces this and
// fails closed on any mismatch, so the caller cannot accidentally re-key the
// result to a fresh id).
type GatewayExecutionResult struct {
	OperationID          string                    `json:"operation_id"`
	Domain               string                    `json:"domain"`
	State                protocol.OperationState   `json:"state"`
	ExecutionProvider    string                    `json:"execution_provider"`
	ExecutionOutcome     string                    `json:"execution_outcome,omitempty"`
	ExecutionEvidence    map[string]interface{}    `json:"execution_evidence,omitempty"`
	AuthoritySnapshot    string                    `json:"authority_snapshot_digest,omitempty"`
	ExecutedAt           time.Time                 `json:"executed_at"`
	TransitionCandidates []protocol.OperationState `json:"transition_candidates,omitempty"`
}

// Validate checks the envelope invariants that hold regardless of caller.
// gate-level bindings (OperationID must match the authorization) are enforced
// at construction time by Run.
func (r GatewayExecutionResult) Validate() error {
	if r.OperationID == "" {
		return errors.New("execution: operation_id is required")
	}
	if r.Domain == "" {
		return errors.New("execution: domain is required")
	}
	switch r.State {
	case protocol.StateExecuted, protocol.StateFailed:
	default:
		return errors.New("execution: result must be EXECUTED or FAILED")
	}
	if r.ExecutionProvider != ExecutionProviderSimulated {
		return errors.New("execution: execution_provider must be SIMULATED (no real ECU provider wired in this image)")
	}
	if r.ExecutedAt.IsZero() {
		return errors.New("execution: executed_at is required")
	}
	return nil
}

// VerifiedCanTransitionTo reports whether the produced result is allowed to
// advance to the next canonical operation state under the authorityprotocol
// state machine. A GatewayExecutionResult is the terminal vehicle-side step;
// the only legal forward step is EVIDENCED (AegisTrust ingests this result as
// evidence). Callers use this to build the evidence ingress request.
func (r GatewayExecutionResult) VerifiedCanTransitionTo(next protocol.OperationState) bool {
	return protocol.ValidateTransition(r.State, next) == nil
}
