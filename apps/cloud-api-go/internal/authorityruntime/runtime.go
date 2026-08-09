package authorityruntime

import (
	"context"
	"errors"
	"fmt"
	"time"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/authorization"
)

// IntegrityVerifier authenticates the signed operation envelope before any
// authority gate runs (RM2-D2 §34 step 1). Returning ErrAuthorityUnavailable
// (no verifier wired) resolves to BLOCKED, never ALLOW.
type IntegrityVerifier interface {
	// VerifyAuthenticated accepts the actor key id + the envelope and returns
	// ok + the reason classification on failure.
	VerifyAuthenticated(ctx context.Context, actorKeyID string, env *canonical.SignedOperationEnvelope) (ok bool, reason authorization.ReasonCode, err error)
}

// Runtime is the RM2 AuthorityRuntime (§33). It wires the fixed hard-gate
// chain + the input trust/risk + typed policy + snapshot/decision persistence.
type Runtime struct {
	ports         Ports
	verifier      IntegrityVerifier
	policyVersion string
}

// NewRuntime constructs an AuthorityRuntime. A nil verifier yields BLOCKED for
// every decision (fail-closed) — the caller must wire a real verifier before
// shipping ALLOW results.
func NewRuntime(ports Ports, verifier IntegrityVerifier) *Runtime {
	return &Runtime{ports: ports, verifier: verifier, policyVersion: "v1"}
}

// WithPolicyVersion sets the policy version recorded into snapshots/decisions.
func (r *Runtime) WithPolicyVersion(v string) *Runtime { r.policyVersion = v; return r }

// AuthorizeTyped runs the full 11-step authorization (RM2-D2 §34 / RM2-00B §4)
// and returns the TypedAuthorizationDecision. Hard-gate order is FIXED:
// CONTROL → IDENTITY → BINDING → ELIGIBILITY → CAPABILITY. Trust/Risk are
// recorded as inputs and never override a failing hard gate (§35).
func (r *Runtime) AuthorizeTyped(ctx context.Context, req authorization.TypedAuthorizationRequest) (*authorization.TypedAuthorizationDecision, *AuthoritySnapshot, error) {
	opID := hexOperationID(req.OperationID)

	// Step 1: envelope integrity + nonce replay + time window.
	if err := r.verifyEnvelope(ctx, req); err != nil {
		return r.deny(req, opID, err), nil, err
	}
	if err := r.ports.Nonce.CheckReplay(ctx, opID+"/"+req.Actor.IdentityID, req.Envelope); err != nil {
		if errors.Is(err, ErrNonceReplay) {
			return r.denyReason(req, opID, authorization.ReasonNonceReplay), nil, err
		}
		return r.blocked(req, opID, err), nil, err
	}
	if !r.withinWindow(req) {
		return r.deny(req, opID, fmt.Errorf("%s", authorization.ReasonControlStale)), nil, fmt.Errorf("envelope time window violated (expires_at=%d)", req.Envelope.ExpiresAt)
	}

	// Step 2: CONTROL (hard gate 1).
	ctl, err := r.resolveControl(ctx, req, opID)
	if err != nil {
		return r.blockedOrFreeze(req, opID, err, authorization.ReasonControlForked), nil, err
	}
	if ctl.Status == StatusForked || ctl.Status == StatusDisputed {
		return r.freeze(req, opID, authorization.ReasonControlForked), nil, nil
	}
	if ctl.Status != StatusActive {
		return r.freeze(req, opID, authorization.ReasonControlStale), nil, nil
	}

	// Step 3: IDENTITY (hard gate 2).
	idStatus, err := r.ports.Identity.Snapshot(ctx, req.Actor.IdentityID)
	if err != nil {
		return r.blockedOrDeny(req, opID, err, authorization.ReasonDependencyUnavailable), nil, err
	}
	if idStatus != StatusActive {
		return r.deny(req, opID, fmt.Errorf("%s", authorization.ReasonIdentityRevoked)), nil, nil
	}

	// Step 4: BINDING (hard gate 3).
	bindings, err := r.ports.Binding.ResolveRequiredBindings(ctx, req.Resource.ResourceID, req.Actor.IdentityID)
	if err != nil {
		return r.blockedOrDeny(req, opID, err, authorization.ReasonDependencyUnavailable), nil, err
	}
	if len(bindings) == 0 || !allBindingsActive(bindings) {
		return r.deny(req, opID, fmt.Errorf("%s", authorization.ReasonBindingInvalid)), nil, nil
	}

	// Step 5: ELIGIBILITY (hard gate 4).
	elig, err := r.ports.Eligibility.Resolve(ctx, req.Actor.IdentityID, req.ActionType)
	if err != nil {
		return r.blockedOrDeny(req, opID, err, authorization.ReasonDependencyUnavailable), nil, err
	}
	if elig.Status == StatusRevoked {
		return r.deny(req, opID, fmt.Errorf("%s", authorization.ReasonEligibilityRevoked)), nil, nil
	}
	if elig.Status == StatusSuspended {
		return r.freeze(req, opID, authorization.ReasonEligibilityRevoked), nil, nil
	}

	// Step 6: CAPABILITY (hard gate 5).
	cap, err := r.ports.Capability.Resolve(ctx, req.Actor.IdentityID, req.Resource.Domain, capabilityName(req.ActionType), requestedEpoch(req))
	if err != nil {
		return r.blockedOrDeny(req, opID, err, authorization.ReasonDependencyUnavailable), nil, err
	}
	if cap.Status == StatusSuspended {
		return r.deny(req, opID, fmt.Errorf("%s", authorization.ReasonCapabilitySuspended)), nil, nil
	}
	if cap.Status != StatusActive && cap.Status != StatusRestricted {
		return r.deny(req, opID, fmt.Errorf("%s", authorization.ReasonCapabilitySuspended)), nil, nil
	}
	if cap.RequestedEpoch != 0 && cap.RequestedEpoch != cap.CurrentEpoch {
		return r.deny(req, opID, fmt.Errorf("%s", authorization.ReasonCapabilityEpochStale)), nil, nil
	}

	// Step 7-8: TRUST / RISK are INPUTS (recorded, never override).
	trust, err := r.ports.Trust.Resolve(ctx, req.Actor.IdentityID, req.Resource.Domain)
	if err != nil {
		return r.blockedOrDeny(req, opID, err, authorization.ReasonDependencyUnavailable), nil, err
	}
	risk, err := r.ports.Risk.Evaluate(ctx, req.Actor.IdentityID, req.Resource.Domain, req.ActionType)
	if err != nil {
		return r.blockedOrDeny(req, opID, err, authorization.ReasonDependencyUnavailable), nil, err
	}

	// Step 9: TYPED POLICY.
	pol, err := r.ports.Policy.Evaluate(ctx, req, cap)
	if err != nil {
		return r.blockedOrDeny(req, opID, err, authorization.ReasonPolicyDeny), nil, err
	}
	if pol.Decision == authorization.DecisionDeny {
		return r.denyWithReasons(req, opID, pol.ReasonCodes, authorization.ReasonPolicyDeny), nil, nil
	}

	// Step 10-11: build + persist snapshot + decision.
	snap := BuildAuthoritySnapshot(opID, ctl, idStatus, bindings, elig, cap, trust, risk,
		pol.Decision, []authorization.ReasonCode{}, r.policyVersion)
	snap.SnapshotID = opID + "-snap"
	decision := &authorization.TypedAuthorizationDecision{
		OperationID:             opID,
		ActionType:              req.ActionType,
		Decision:                pol.Decision,
		ReasonCodes:             nil,
		Restrictions:            pol.Restrictions,
		ControlStateRef:         snap.ControlDigest,
		IdentityRef:             snap.IdentityDigest,
		BindingRefs:             bindingDigests(bindings),
		EligibilityRef:          snap.EligibilityDigest,
		CapabilityRef:           snap.CapabilityDigest,
		TrustRef:                snap.TrustDigest,
		RiskRef:                 snap.RiskDigest,
		PolicyVersion:           r.policyVersion,
		AuthoritySnapshotDigest: snap.SnapshotDigest,
		CreatedAt:               Now(),
	}
	snapshotID, decisionID, err := r.ports.Decisions.Persist(ctx, snap, decision)
	if err != nil {
		return r.blocked(req, opID, fmt.Errorf("decision store: %w", err)), nil, err
	}
	snap.SnapshotID = snapshotID
	decision.DecisionID = decisionID
	return decision, snap, nil
}

func (r *Runtime) verifyEnvelope(ctx context.Context, req authorization.TypedAuthorizationRequest) error {
	if r.verifier == nil {
		return errors.New(string(authorization.ReasonDependencyUnavailable))
	}
	ok, reason, err := r.verifier.VerifyAuthenticated(ctx, req.Actor.OperationKeyID, &req.Envelope)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%s", reason)
	}
	return nil
}

func (r *Runtime) withinWindow(req authorization.TypedAuthorizationRequest) bool {
	now := time.Now().Unix()
	if req.Envelope.IssuedAt > 0 && req.Envelope.IssuedAt > now+30 {
		return false
	}
	if req.Envelope.ExpiresAt == 0 {
		return true
	}
	return now < req.Envelope.ExpiresAt
}

func (r *Runtime) resolveControl(ctx context.Context, req authorization.TypedAuthorizationRequest, opID string) (ControlState, error) {
	if r.ports.ControlState == nil {
		return ControlState{}, ErrAuthorityUnavailable
	}
	return r.ports.ControlState.Resolve(ctx, req.Actor.IdentityID, envelopeKeySeq(req))
}

func envelopeKeySeq(req authorization.TypedAuthorizationRequest) int64 {
	return req.Envelope.KeyStateSequence
}

func requestedEpoch(req authorization.TypedAuthorizationRequest) int64 {
	return req.Envelope.CapabilityEpoch
}

func capabilityName(t authorization.ActionType) string { return string(t) }

func allBindingsActive(bs []BindingRef) bool {
	for _, b := range bs {
		if b.Status != StatusActive {
			return false
		}
	}
	return true
}

func bindingDigests(bs []BindingRef) []string {
	out := make([]string, 0, len(bs))
	for _, b := range bs {
		out = append(out, DigestText("binding:"+b.BindingID+":"+fmt.Sprint(b.Version)))
	}
	return out
}

func hexOperationID(op [32]byte) string {
	const hexChars = "0123456789abcdef"
	b := make([]byte, 64)
	for i, v := range op {
		b[i*2] = hexChars[v>>4]
		b[i*2+1] = hexChars[v&0x0f]
	}
	return string(b)
}

// deny builds and returns a DENY decision (still persisted as a decision row).
func (r *Runtime) deny(req authorization.TypedAuthorizationRequest, opID string, err error) *authorization.TypedAuthorizationDecision {
	return r.decisionWith(req, opID, authorization.DecisionDeny, err)
}

// denyWithReasons builds a DENY decision carrying the policy's specific §32
// reason codes (e.g. TRUST_BELOW_POLICY / RISK_TOO_HIGH), falling back to
// PolicyDeny when the policy supplied none.
func (r *Runtime) denyWithReasons(req authorization.TypedAuthorizationRequest, opID string, reasons []authorization.ReasonCode, fallback authorization.ReasonCode) *authorization.TypedAuthorizationDecision {
	if len(reasons) == 0 {
		reasons = []authorization.ReasonCode{fallback}
	}
	return &authorization.TypedAuthorizationDecision{
		OperationID:   opID,
		ActionType:    req.ActionType,
		Decision:      authorization.DecisionDeny,
		ReasonCodes:   reasons,
		PolicyVersion: r.policyVersion,
		CreatedAt:     Now(),
	}
}

func (r *Runtime) freeze(req authorization.TypedAuthorizationRequest, opID string, rc authorization.ReasonCode) *authorization.TypedAuthorizationDecision {
	return r.decisionWith(req, opID, authorization.DecisionFreeze, fmt.Errorf("%s", rc))
}

func (r *Runtime) denyReason(req authorization.TypedAuthorizationRequest, opID string, rc authorization.ReasonCode) *authorization.TypedAuthorizationDecision {
	return &authorization.TypedAuthorizationDecision{
		OperationID:   opID,
		ActionType:    req.ActionType,
		Decision:      authorization.DecisionDeny,
		ReasonCodes:   []authorization.ReasonCode{rc},
		PolicyVersion: r.policyVersion,
		CreatedAt:     Now(),
	}
}

func (r *Runtime) blocked(req authorization.TypedAuthorizationRequest, opID string, err error) *authorization.TypedAuthorizationDecision {
	return r.decisionWith(req, opID, authorization.DecisionBlocked, err)
}

func (r *Runtime) blockedOrDeny(req authorization.TypedAuthorizationRequest, opID string, err error, rc authorization.ReasonCode) *authorization.TypedAuthorizationDecision {
	if errors.Is(err, ErrAuthorityUnavailable) {
		return r.blocked(req, opID, err)
	}
	return r.deny(req, opID, fmt.Errorf("%s", rc))
}

func (r *Runtime) blockedOrFreeze(req authorization.TypedAuthorizationRequest, opID string, err error, rc authorization.ReasonCode) *authorization.TypedAuthorizationDecision {
	if errors.Is(err, ErrAuthorityUnavailable) {
		return r.blocked(req, opID, err)
	}
	return r.freeze(req, opID, rc)
}

func (r *Runtime) decisionWith(req authorization.TypedAuthorizationRequest, opID string, d authorization.Decision, err error) *authorization.TypedAuthorizationDecision {
	rc := authorization.ReasonCode("POLICY_DENY")
	if err != nil {
		if errors.Is(err, ErrAuthorityUnavailable) {
			return &authorization.TypedAuthorizationDecision{
				OperationID:   opID,
				ActionType:    req.ActionType,
				Decision:      d,
				ReasonCodes:   []authorization.ReasonCode{authorization.ReasonDependencyUnavailable},
				PolicyVersion: r.policyVersion,
				CreatedAt:     Now(),
			}
		}
		if errors.Is(err, ErrNonceReplay) {
			return &authorization.TypedAuthorizationDecision{
				OperationID:   opID,
				ActionType:    req.ActionType,
				Decision:      d,
				ReasonCodes:   []authorization.ReasonCode{authorization.ReasonNonceReplay},
				PolicyVersion: r.policyVersion,
				CreatedAt:     Now(),
			}
		}
		s := err.Error()
		// extract a trailing reason code if the error is just one
		for _, code := range allReasonCodes() {
			if s == string(code) {
				rc = code
				break
			}
		}
	}
	return &authorization.TypedAuthorizationDecision{
		OperationID:   opID,
		ActionType:    req.ActionType,
		Decision:      d,
		ReasonCodes:   []authorization.ReasonCode{rc},
		PolicyVersion: r.policyVersion,
		CreatedAt:     Now(),
	}
}

func allReasonCodes() []authorization.ReasonCode {
	return []authorization.ReasonCode{
		authorization.ReasonSignatureInvalid, authorization.ReasonNonceReplay,
		authorization.ReasonControlForked, authorization.ReasonControlStale,
		authorization.ReasonIdentityRevoked, authorization.ReasonBindingInvalid,
		authorization.ReasonBindingStale, authorization.ReasonEligibilityRevoked,
		authorization.ReasonCapabilitySuspended, authorization.ReasonCapabilityEpochStale,
		authorization.ReasonTrustBelowPolicy, authorization.ReasonRiskTooHigh,
		authorization.ReasonPolicyDeny, authorization.ReasonDependencyUnavailable,
	}
}
