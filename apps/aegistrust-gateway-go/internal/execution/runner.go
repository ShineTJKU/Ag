package execution

import (
	"context"
	"errors"
	"fmt"
	"time"

	protocol "aegisdrive/authorityprotocol"
)

// DomainExecutor runs a single vehicle-side action for one authorized
// operation. Only the execution/result plane lives in Gateway-v2: the permit
// has already been verified and consumed upstream (service ingress), so the
// executor must not re-verify authority. It returns the produced evidence so
// the runner can embed it into the GatewayExecutionResult envelope.
type DomainExecutor interface {
	Execute(ctx context.Context, env protocol.SignedOperationEnvelope, action string) (outcome string, evidence map[string]interface{}, err error)
}

var (
	ErrMissingExecutor   = errors.New("execution: no executor for domain")
	ErrIllegalTransition = errors.New("execution: illegal state transition")
)

// Run carries an accepted operation through the Gateway-v2 execution plane
// and returns the canonical GatewayExecutionResult envelope.
//
// The result envelope's OperationID is bound verbatim to env.OperationID — it
// is never regenerated at this layer. State advances through the canonical
// authorityprotocol machine: ACCEPTED -> (executor) -> EXECUTING ->
// EXECUTED | FAILED. The produced evidence always carries
// ExecutionProviderSimulated because no real ECU provider is wired into this
// image.
//
// fail-closed: if executors has no handler for env.BusinessDomain, Run returns
// an error; it never silently skips or fabricates an EXECUTED result.
func Run(ctx context.Context, executors map[string]DomainExecutor, env protocol.SignedOperationEnvelope, now func() time.Time) (GatewayExecutionResult, error) {
	if now == nil {
		now = time.Now
	}
	if env.OperationID == "" {
		return GatewayExecutionResult{}, errors.New("execution: operation_id is required")
	}
	if err := protocol.ValidateTransition(protocol.StateAccepted, protocol.StateExecuting); err != nil {
		// defensive: ACCEPTED -> EXECUTING is the canonical gate into the
		// execution plane; a mismatch here would mean the state machine was
		// rewritten incompatible with the result envelope.
		return GatewayExecutionResult{}, fmt.Errorf("%w: ACCEPTED->EXECUTING: %v", ErrIllegalTransition, err)
	}
	executor, ok := executors[env.BusinessDomain]
	if !ok {
		return GatewayExecutionResult{}, fmt.Errorf("%w: domain=%s", ErrMissingExecutor, env.BusinessDomain)
	}
	outcome, evidence, execErr := executor.Execute(ctx, env, env.Action)
	state := protocol.StateExecuted
	if execErr != nil {
		state = protocol.StateFailed
	}
	if err := protocol.ValidateTransition(protocol.StateExecuting, state); err != nil {
		return GatewayExecutionResult{}, fmt.Errorf("%w: EXECUTING->%s: %v", ErrIllegalTransition, state, err)
	}
	return GatewayExecutionResult{
		OperationID:          env.OperationID,
		Domain:               env.BusinessDomain,
		State:                state,
		ExecutionProvider:    ExecutionProviderSimulated,
		ExecutionOutcome:     outcome,
		ExecutionEvidence:    evidence,
		ExecutedAt:           now().UTC(),
		TransitionCandidates: []protocol.OperationState{protocol.StateEvidenced},
	}, nil
}

// VerifyExecuted reports whether the produced result reached the terminal
// vehicle-side EXECUTED state (audit helper).
func VerifyExecuted(r GatewayExecutionResult) bool {
	return r.State == protocol.StateExecuted
}

// EnforceOperationIDPassthrough is a compile-time-style guard used by ingress
// wiring: the result MUST reference the same operation that was authorized
// (returned by the permit). This is separate from construction so the 8081
// handler can assert the invariant just before routing the result to evidence.
func EnforceOperationIDPassthrough(result GatewayExecutionResult, authorizedOperationID string) error {
	if result.OperationID != authorizedOperationID {
		return fmt.Errorf("execution: result operation_id %q != authorized %q", result.OperationID, authorizedOperationID)
	}
	return nil
}
