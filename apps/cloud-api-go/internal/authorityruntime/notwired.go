package authorityruntime

import (
	"context"
	"fmt"

	"aegisdrive/cloud-api-go/internal/authorization"
)

// Fail-closed stand-ins for authorities whose real production adapter lands
// in a later RM2 work package (control=RM2-01/02, eligibility=RM2-03,
// capability=RM2-06, trust/risk=RM2-05). Each returns ErrAuthorityUnavailable
// so the runtime resolves it to BLOCKED + DEPENDENCY_UNAVAILABLE (§35) — never
// a fabricated ALLOW. The auditor can grep these to see exactly which
// authorities are NOT yet production-wired for RM2-04.
const notWired = "not-production-wired"

type notWiredControl struct{}

func (notWiredControl) Resolve(context.Context, string, int64) (ControlState, error) {
	return ControlState{}, fmt.Errorf("%w: control/%s", ErrAuthorityUnavailable, notWired)
}

type notWiredEligibility struct{}

func (notWiredEligibility) Resolve(context.Context, string, authorization.ActionType) (EligibilityState, error) {
	return EligibilityState{}, fmt.Errorf("%w: eligibility/%s", ErrAuthorityUnavailable, notWired)
}

type notWiredCapability struct{}

func (notWiredCapability) Resolve(context.Context, string, string, string, int64) (CapabilityState, error) {
	return CapabilityState{}, fmt.Errorf("%w: capability/%s", ErrAuthorityUnavailable, notWired)
}

type notWiredTrust struct{}

func (notWiredTrust) Resolve(context.Context, string, string) (TrustState, error) {
	return TrustState{}, fmt.Errorf("%w: trust/%s", ErrAuthorityUnavailable, notWired)
}

type notWiredRisk struct{}

func (notWiredRisk) Evaluate(context.Context, string, string, authorization.ActionType) (RiskState, error) {
	return RiskState{}, fmt.Errorf("%w: risk/%s", ErrAuthorityUnavailable, notWired)
}

type notWiredPolicy struct{}

func (notWiredPolicy) Evaluate(context.Context, authorization.TypedAuthorizationRequest, CapabilityState) (PolicyResult, error) {
	return PolicyResult{}, fmt.Errorf("%w: policy/%s", ErrAuthorityUnavailable, notWired)
}

// NotWired returns the full set of fail-closed stand-ins for the not-yet-wired
// authority ports. Wire the real adapters (live control / eligibility /
// capability / trust / risk / policy) into a production Runtime as their OWN
// work packages land; until then RM2-04 authorizes nothing to ALLOW.
func NotWired() (ControlStatePort, EligibilityPort, CapabilityPort, TrustPort, RiskPort, PolicyPort) {
	return notWiredControl{}, notWiredEligibility{}, notWiredCapability{},
		notWiredTrust{}, notWiredRisk{}, notWiredPolicy{}
}
