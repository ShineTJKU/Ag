package authorityruntime

import (
	"context"
	"database/sql"
	"fmt"

	"aegisdrive/cloud-api-go/internal/authorization"
)

// RM2BasePolicyAdapter is the RM2-04P production PolicyPort (AuthorizeTyped
// step 9, RM2-D2 §34 / RM2-00B §4 step 9 "Policy.Evaluate (typed policy) ->
// ALLOW/DENY/ALLOW_RESTRICTED").
//
// Scope disclosure (RM2-04P conclusion = PRODUCTION_TYPED_AUTHZ_WIRED): this is
// the MINIMAL production typed-policy that lets AuthorizeTyped reach its
// snapshot/decision persistence on a genuinely-allowed operation. It bases its
// decision on the resolved CapabilityState the port receives (RM2-D2 §34 step 9
// passes only the request + the resolved capability):
//   - capability ACTIVE    -> ALLOW
//   - capability RESTRICTED -> ALLOW_RESTRICTED (allow-with-limits)
//   - otherwise            -> POLICY_DENY
//
// The explicit trust/risk threshold policies (TRUST_BELOW_POLICY / RISK_TOO_HIGH)
// require the resolved TrustState/RiskState to be threaded into the policy step,
// which is a later work item (RM2-05B full risk/trust policy); clamping them here
// by re-querying would couple the policy to re-implemented risk/trust evaluation
// (DEG-1). It never fabricates an ALLOW for an unavailable / restricted-authority
// condition — fail-closed to POLICY_DENY.
//
// Fail-closed: a nil DB resolves to ErrAuthorityUnavailable so the runtime
// BLOCKs with DEPENDENCY_UNAVAILABLE (RM2-06C DECISION 9). The DB is held so a
// policy_variable source can be added without a signature change.
type RM2BasePolicyAdapter struct {
	DB *sql.DB
}

// Evaluate returns the typed-policy outcome from the resolved capability.
func (a *RM2BasePolicyAdapter) Evaluate(ctx context.Context, req authorization.TypedAuthorizationRequest, caps CapabilityState) (PolicyResult, error) {
	if a == nil || a.DB == nil {
		return PolicyResult{}, fmt.Errorf("%w: policy/%s", ErrAuthorityUnavailable, "nil-DB PolicyPort")
	}
	switch caps.Status {
	case StatusActive:
		return PolicyResult{Decision: authorization.DecisionAllow, PolicyVersion: "v1-rm2base"}, nil
	case StatusRestricted:
		return PolicyResult{
			Decision:      authorization.DecisionAllowRestricted,
			Restrictions:  []string{"capability_restricted"},
			PolicyVersion: "v1-rm2base",
		}, nil
	default:
		return PolicyResult{Decision: authorization.DecisionDeny, PolicyVersion: "v1-rm2base",
			ReasonCodes: []authorization.ReasonCode{authorization.ReasonPolicyDeny}}, nil
	}
}
