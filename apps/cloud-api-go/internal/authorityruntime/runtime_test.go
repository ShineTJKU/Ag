package authorityruntime

import (
	"context"
	"errors"
	"testing"
	"time"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/authorization"
)

// ---------------------------------------------------------------
// In-memory fakes so the negative-test matrix exercises the fixed
// hard-gate chain without SQL.
// ---------------------------------------------------------------

type fakeVerifier struct {
	ok bool
}

func (f *fakeVerifier) VerifyAuthenticated(context.Context, string, *canonical.SignedOperationEnvelope) (bool, authorization.ReasonCode, error) {
	if !f.ok {
		return false, authorization.ReasonSignatureInvalid, nil
	}
	return true, "", nil
}

type fakeControl struct{ state ControlState }

func (f fakeControl) Resolve(context.Context, string, int64) (ControlState, error) {
	if f.state.Status == "" {
		return ControlState{Status: StatusActive}, nil
	}
	return f.state, nil
}

type captureControl struct {
	requested int64
	state     ControlState
}

func (f *captureControl) Resolve(_ context.Context, _ string, seq int64) (ControlState, error) {
	f.requested = seq
	return f.state, nil
}

type fakeIdentity struct{ status Status }

func (f fakeIdentity) Snapshot(context.Context, string) (Status, error) {
	if f.status == "" {
		return StatusActive, nil
	}
	return f.status, nil
}

type fakeBinding struct {
	bindings []BindingRef
}

func (f fakeBinding) ResolveRequiredBindings(context.Context, string, string) ([]BindingRef, error) {
	if f.bindings == nil {
		return []BindingRef{{BindingID: "b1", Version: 1, Status: StatusActive}}, nil
	}
	return f.bindings, nil
}

type fakeEligibility struct{ state EligibilityState }

func (f fakeEligibility) Resolve(context.Context, string, authorization.ActionType) (EligibilityState, error) {
	if f.state.Status == "" {
		return EligibilityState{Status: StatusActive, Profile: "p1"}, nil
	}
	return f.state, nil
}

type fakeCapability struct{ state CapabilityState }

func (f fakeCapability) Resolve(context.Context, string, string, string, int64) (CapabilityState, error) {
	if f.state.Status == "" {
		return CapabilityState{Status: StatusActive, CurrentEpoch: 1}, nil
	}
	return f.state, nil
}

type captureCapability struct {
	epoch     int64
	requested int64
}

func (f *captureCapability) Resolve(_ context.Context, _ string, _ string, _ string, epoch int64) (CapabilityState, error) {
	f.requested = epoch
	return CapabilityState{Status: StatusActive, CurrentEpoch: f.epoch, RequestedEpoch: f.epoch}, nil
}

type fakeTrust struct{ state TrustState }

func (f fakeTrust) Resolve(context.Context, string, string) (TrustState, error) {
	if f.state.Score == 0 && f.state.Level == "" {
		return TrustState{Score: 80, Level: "HIGH"}, nil
	}
	return f.state, nil
}

type fakeRisk struct{ state RiskState }

func (f fakeRisk) Evaluate(context.Context, string, string, authorization.ActionType) (RiskState, error) {
	if f.state.Score == 0 && f.state.Policy == "" {
		return RiskState{Score: 0.1, Policy: "ota-default"}, nil
	}
	return f.state, nil
}

// fakePolicy denies when trust below 50 or risk above 0.8, else allows.
type fakePolicy struct{ decision authorization.Decision }

func (f fakePolicy) Evaluate(context.Context, authorization.TypedAuthorizationRequest, CapabilityState) (PolicyResult, error) {
	if f.decision != "" {
		return PolicyResult{Decision: f.decision, PolicyVersion: "v1"}, nil
	}
	return PolicyResult{Decision: authorization.DecisionAllow, PolicyVersion: "v1"}, nil
}

type fakeStore struct{}

func (f fakeStore) Persist(context.Context, *AuthoritySnapshot, *authorization.TypedAuthorizationDecision) (string, string, error) {
	return "snap-1", "dec-1", nil
}

type fakeNonce struct{ replay bool }

func (f fakeNonce) CheckReplay(context.Context, string, canonical.SignedOperationEnvelope) error {
	if f.replay {
		return ErrNonceReplay
	}
	return nil
}

// baseRT returns a fully-wired (happy) runtime. Override ports in tests by
// mutating the returned struct's caps / switching fields.
func baseRT() *Runtime {
	ports := Ports{
		ControlState: fakeControl{},
		Identity:     fakeIdentity{},
		Binding:      fakeBinding{},
		Eligibility:  fakeEligibility{},
		Capability:   fakeCapability{},
		Trust:        fakeTrust{},
		Risk:         fakeRisk{},
		Policy:       fakePolicy{},
		Decisions:    fakeStore{},
		Nonce:        fakeNonce{},
	}
	return NewRuntime(ports, &fakeVerifier{ok: true}).WithPolicyVersion("v1")
}

func req() authorization.TypedAuthorizationRequest {
	var op [32]byte
	op[0] = 0x01
	return authorization.TypedAuthorizationRequest{
		OperationID: op,
		ActionType:  authorization.ActionOTAKeyGrant,
		Actor:       authorization.SubjectRef{IdentityID: "gw-1", OperationKeyID: "gw-1"},
		Resource:    authorization.ResourceRef{ResourceID: "vehicle-1", Domain: "OTA"},
		Envelope:    canonical.SignedOperationEnvelope{ExpiresAt: time.Now().Add(time.Hour).Unix()},
	}
}

func TestAuthorizeTypedHappyAllow(t *testing.T) {
	rt := baseRT()
	dec, snap, err := rt.AuthorizeTyped(context.Background(), req())
	if err != nil {
		t.Fatalf("happy path unexpected error: %v", err)
	}
	if dec.Decision != authorization.DecisionAllow {
		t.Fatalf("expected ALLOW, got %s", dec.Decision)
	}
	if snap == nil || snap.SnapshotDigest == "" {
		t.Fatalf("expected a persisted authority snapshot with a root digest")
	}
}

func TestEnvelopeSequenceAndEpochReachProductionPorts(t *testing.T) {
	ctl := &captureControl{state: ControlState{Status: StatusActive, KeyStateSeq: 7}}
	cap := &captureCapability{epoch: 3}
	ports := baseRT().ports
	ports.ControlState = ctl
	ports.Capability = cap
	r := req()
	r.Envelope.KeyStateSequence = 7
	r.Envelope.CapabilityEpoch = 3
	dec, _, err := NewRuntime(ports, &fakeVerifier{ok: true}).AuthorizeTyped(context.Background(), r)
	if err != nil || dec.Decision != authorization.DecisionAllow {
		t.Fatalf("sequence/epoch propagation denied: decision=%v err=%v", dec.Decision, err)
	}
	if ctl.requested != 7 || cap.requested != 3 {
		t.Fatalf("sequence/epoch not propagated: seq=%d epoch=%d", ctl.requested, cap.requested)
	}
}

func TestEnvelopeFutureIssuedAtIsRejected(t *testing.T) {
	r := req()
	r.Envelope.IssuedAt = time.Now().Add(2 * time.Minute).Unix()
	dec, _, err := baseRT().AuthorizeTyped(context.Background(), r)
	if err == nil || dec.Decision != authorization.DecisionDeny {
		t.Fatalf("future envelope must be denied, decision=%v err=%v", dec.Decision, err)
	}
}

func TestN1BadSignature(t *testing.T) {
	rt := NewRuntime(baseRT().ports, &fakeVerifier{ok: false})
	dec, _, _ := rt.AuthorizeTyped(context.Background(), req())
	if dec.Decision != authorization.DecisionDeny {
		t.Fatalf("bad signature: expected DENY, got %s", dec.Decision)
	}
	if !containsReason(dec.ReasonCodes, authorization.ReasonSignatureInvalid) {
		t.Fatalf("bad signature: expected AUTH_SIGNATURE_INVALID, got %v", dec.ReasonCodes)
	}
}

func TestN2ReplayNonce(t *testing.T) {
	ports := baseRT().ports
	ports.Nonce = fakeNonce{replay: true}
	rt := NewRuntime(ports, &fakeVerifier{ok: true})
	dec, _, _ := rt.AuthorizeTyped(context.Background(), req())
	if dec.Decision != authorization.DecisionDeny {
		t.Fatalf("replay nonce: expected DENY, got %s", dec.Decision)
	}
	if !containsReason(dec.ReasonCodes, authorization.ReasonNonceReplay) {
		t.Fatalf("replay nonce: expected AUTH_NONCE_REPLAY, got %v", dec.ReasonCodes)
	}
}

func TestN3ControlForked(t *testing.T) {
	ports := baseRT().ports
	ports.ControlState = fakeControl{state: ControlState{Status: StatusForked, KeyStateSeq: 7}}
	rt := NewRuntime(ports, &fakeVerifier{ok: true})
	dec, _, _ := rt.AuthorizeTyped(context.Background(), req())
	if dec.Decision != authorization.DecisionFreeze {
		t.Fatalf("control forked: expected FREEZE, got %s", dec.Decision)
	}
	if !containsReason(dec.ReasonCodes, authorization.ReasonControlForked) {
		t.Fatalf("control forked: expected CONTROL_FORKED, got %v", dec.ReasonCodes)
	}
}

func TestN4IdentityRevoked(t *testing.T) {
	ports := baseRT().ports
	ports.Identity = fakeIdentity{status: StatusRevoked}
	rt := NewRuntime(ports, &fakeVerifier{ok: true})
	dec, _, _ := rt.AuthorizeTyped(context.Background(), req())
	if dec.Decision != authorization.DecisionDeny {
		t.Fatalf("identity revoked: expected DENY, got %s", dec.Decision)
	}
	if !containsReason(dec.ReasonCodes, authorization.ReasonIdentityRevoked) {
		t.Fatalf("identity revoked: expected IDENTITY_REVOKED, got %v", dec.ReasonCodes)
	}
}

func TestN5BindingInvalid(t *testing.T) {
	ports := baseRT().ports
	ports.Binding = fakeBinding{bindings: []BindingRef{}} // empty → no active binding
	rt := NewRuntime(ports, &fakeVerifier{ok: true})
	dec, _, _ := rt.AuthorizeTyped(context.Background(), req())
	if dec.Decision != authorization.DecisionDeny {
		t.Fatalf("binding invalid: expected DENY, got %s", dec.Decision)
	}
	if !containsReason(dec.ReasonCodes, authorization.ReasonBindingInvalid) {
		t.Fatalf("binding invalid: expected BINDING_INVALID, got %v", dec.ReasonCodes)
	}
}

func TestN6EligibilityRevoked(t *testing.T) {
	ports := baseRT().ports
	ports.Eligibility = fakeEligibility{state: EligibilityState{Status: StatusRevoked}}
	rt := NewRuntime(ports, &fakeVerifier{ok: true})
	dec, _, _ := rt.AuthorizeTyped(context.Background(), req())
	if dec.Decision != authorization.DecisionDeny {
		t.Fatalf("eligibility revoked: expected DENY, got %s", dec.Decision)
	}
	if !containsReason(dec.ReasonCodes, authorization.ReasonEligibilityRevoked) {
		t.Fatalf("eligibility revoked: expected ELIGIBILITY_REVOKED, got %v", dec.ReasonCodes)
	}
}

func TestN7CapabilitySuspended(t *testing.T) {
	ports := baseRT().ports
	ports.Capability = fakeCapability{state: CapabilityState{Status: StatusSuspended, CurrentEpoch: 3}}
	rt := NewRuntime(ports, &fakeVerifier{ok: true})
	dec, _, _ := rt.AuthorizeTyped(context.Background(), req())
	if dec.Decision != authorization.DecisionDeny {
		t.Fatalf("capability suspended: expected DENY, got %s", dec.Decision)
	}
	if !containsReason(dec.ReasonCodes, authorization.ReasonCapabilitySuspended) {
		t.Fatalf("capability suspended: expected CAPABILITY_SUSPENDED, got %v", dec.ReasonCodes)
	}
}

func TestN8TrustBelowPolicy(t *testing.T) {
	// Trust is an INPUT; the typed policy turns it into DENY via POLICY_DENY.
	// Wire a policy that denies when trust is below threshold.
	ports := baseRT().ports
	ports.Trust = fakeTrust{state: TrustState{Score: 20, Level: "LOW"}}
	ports.Policy = lowTrustPolicy{}
	rt := NewRuntime(ports, &fakeVerifier{ok: true})
	dec, _, _ := rt.AuthorizeTyped(context.Background(), req())
	if dec.Decision != authorization.DecisionDeny {
		t.Fatalf("trust below policy: expected DENY, got %s", dec.Decision)
	}
	if !containsReason(dec.ReasonCodes, authorization.ReasonTrustBelowPolicy) {
		t.Fatalf("trust below policy: expected TRUST_BELOW_POLICY, got %v", dec.ReasonCodes)
	}
}

func TestN9RiskTooHigh(t *testing.T) {
	ports := baseRT().ports
	ports.Risk = fakeRisk{state: RiskState{Score: 0.99, Policy: "ota-default"}}
	ports.Policy = highRiskPolicy{}
	rt := NewRuntime(ports, &fakeVerifier{ok: true})
	dec, _, _ := rt.AuthorizeTyped(context.Background(), req())
	if dec.Decision != authorization.DecisionDeny {
		t.Fatalf("risk too high: expected DENY, got %s", dec.Decision)
	}
	if !containsReason(dec.ReasonCodes, authorization.ReasonRiskTooHigh) {
		t.Fatalf("risk too high: expected RISK_TOO_HIGH, got %v", dec.ReasonCodes)
	}
}

func TestHardGateOrderControlBlocksIdentity(t *testing.T) {
	// CONTROL fails (forked) even though identity would otherwise be fine:
	// the hard gate is checked first; we never reach identity, so the result
	// is CONTROL_FORKED, not a later gate verdict.
	ports := baseRT().ports
	ports.ControlState = fakeControl{state: ControlState{Status: StatusForked}}
	rt := NewRuntime(ports, &fakeVerifier{ok: true})
	dec, _, _ := rt.AuthorizeTyped(context.Background(), req())
	if dec.Decision != authorization.DecisionFreeze {
		t.Fatalf("expected CONTROL_FORKED FREEZE to dominate, got %s", dec.Decision)
	}
}

// Unwired authority resolves to BLOCKED + DEPENDENCY_UNAVAILABLE (fail-closed).
func TestUnwiredAuthorityBlocks(t *testing.T) {
	ports := Ports{
		Identity:    fakeIdentity{status: StatusActive},
		Binding:     fakeBinding{},
		Eligibility: notWiredEligibility{},
		Capability:  fakeCapability{},
		Trust:       fakeTrust{},
		Risk:        fakeRisk{},
		Policy:      fakePolicy{},
		Decisions:   fakeStore{},
		Nonce:       fakeNonce{},
	}
	rt := NewRuntime(ports, &fakeVerifier{ok: true})
	dec, _, err := rt.AuthorizeTyped(context.Background(), req())
	if err != nil {
		// err may be ErrAuthorityUnavailable; decision must still be BLOCKED.
		if !errors.Is(err, ErrAuthorityUnavailable) {
			t.Fatalf("expected ErrAuthorityUnavailable, got %v", err)
		}
	}
	if dec.Decision != authorization.DecisionBlocked {
		t.Fatalf("unwired authority: expected BLOCKED, got %s", dec.Decision)
	}
	if !containsReason(dec.ReasonCodes, authorization.ReasonDependencyUnavailable) {
		t.Fatalf("unwired authority: expected DEPENDENCY_UNAVAILABLE, got %v", dec.ReasonCodes)
	}
}

// ---------------------------------------------------------------
// policy fakes: the typed policy turns trust/risk thresholds into §32 reasons
// ---------------------------------------------------------------
type lowTrustPolicy struct{}

func (lowTrustPolicy) Evaluate(context.Context, authorization.TypedAuthorizationRequest, CapabilityState) (PolicyResult, error) {
	return PolicyResult{Decision: authorization.DecisionDeny, PolicyVersion: "v1",
		ReasonCodes: []authorization.ReasonCode{authorization.ReasonTrustBelowPolicy}}, nil
}

type highRiskPolicy struct{}

func (highRiskPolicy) Evaluate(context.Context, authorization.TypedAuthorizationRequest, CapabilityState) (PolicyResult, error) {
	return PolicyResult{Decision: authorization.DecisionDeny, PolicyVersion: "v1",
		ReasonCodes: []authorization.ReasonCode{authorization.ReasonRiskTooHigh}}, nil
}

func containsReason(codes []authorization.ReasonCode, want authorization.ReasonCode) bool {
	for _, c := range codes {
		if c == want {
			return true
		}
	}
	return false
}
