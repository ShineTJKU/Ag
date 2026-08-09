package authorityruntime

import (
	"context"

	"aegisdrive/cloud-api-go/internal/authorization"
)

// host.go — RM2-04P production authorization host. AuthorizationHost is the
// single production boundary business services (OTA / Digital Key / V2X
// handlers) call to run a typed authorization. It exposes ONE AuthorizeTyped
// entry (the same AuthorityRuntime.AuthorizeTyped — no second, drifting entry
// point per the RM2-04P "不得复制第二套 AuthorizeTyped" constraint) and maps the
// decision back to the business caller with a stable reason code.

// AuthorizationResult is what a business handler receives: the persisted
// decision (with DecisionID once the ALLOW path persists), the authority
// snapshot (nil for deny/block/freeze fast-paths, which are not persisted in
// the current runtime), and the primary reason code for operator rendering.
type AuthorizationResult struct {
	Decision   *authorization.TypedAuthorizationDecision
	Snapshot   *AuthoritySnapshot
	ReasonCode authorization.ReasonCode
}

// AuthorizationHost wraps the production Runtime as the business-facing
// authorization boundary.
type AuthorizationHost struct {
	runtime *Runtime
}

// NewAuthorizationHost constructs the production host from a Runtime.
func NewAuthorizationHost(r *Runtime) *AuthorizationHost {
	return &AuthorizationHost{runtime: r}
}

// Authorize runs the full typed-authorization chain on the runtime and returns
// the business-facing result. It returns (nil result, err) only on an internal
// failure; a valid decision (ALLOW / ALLOW_RESTRICTED / DENY / FREEZE / BLOCKED)
// is always returned with a trailing nil error. The reason code is the first
// ReasonCode in the decision for stable operator rendering.
func (h *AuthorizationHost) Authorize(ctx context.Context, req authorization.TypedAuthorizationRequest) (*AuthorizationResult, error) {
	if h == nil || h.runtime == nil {
		return &AuthorizationResult{ReasonCode: authorization.ReasonDependencyUnavailable}, nil
	}
	decision, snap, _ := h.runtime.AuthorizeTyped(ctx, req)
	if decision == nil {
		return &AuthorizationResult{ReasonCode: authorization.ReasonDependencyUnavailable}, nil
	}
	rc := authorization.ReasonDependencyUnavailable
	if len(decision.ReasonCodes) > 0 {
		rc = decision.ReasonCodes[0]
	}
	return &AuthorizationResult{Decision: decision, Snapshot: snap, ReasonCode: rc}, nil
}

// Unauthorized returns whether the decision non-allows (DENY/FREEZE/BLOCKED) so
// a business handler can gate an operation uniformly. This is a convenience on
// top of the single runtime; it does not re-derive any decision semantics.
func (r *AuthorizationResult) Unauthorized() bool {
	if r == nil || r.Decision == nil {
		return true
	}
	return r.Decision.Decision != authorization.DecisionAllow &&
		r.Decision.Decision != authorization.DecisionAllowRestricted
}
