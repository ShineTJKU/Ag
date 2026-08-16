package authority

import (
    "context"
    "crypto/ed25519"
    "errors"
    "testing"
)

func TestAuthorizeAllowsValid(t *testing.T) {
    e := NewEngine(healthyProviders(), nil)
    d := e.Authorize(context.Background(), healthyRequest())
    if !d.Allowed || d.Code != CodeAuthorized {
        t.Fatalf("expected AUTHORIZED, got %s (%s)", d.Code, d.Reason)
    }
}

func TestAuthorizeDeniesForkedKEL(t *testing.T) {
    p := healthyProviders()
    p.KERI = &FakeKERI{tipSeq: 18, keys: map[uint64]ed25519.PublicKey{}, forked: true}
    e := NewEngine(p, nil)
    d := e.Authorize(context.Background(), healthyRequest())
    expectDeny(t, d, CodeDenyKERIForked)
}

func TestAuthorizeDeniesStaleKey(t *testing.T) {
    p := healthyProviders()
    // tip at 20, envelope claims 18 → stale key
    fk := NewFakeKERI(20)
    p.KERI = fk
    e := NewEngine(p, nil)
    d := e.Authorize(context.Background(), healthyRequest())
    expectDeny(t, d, CodeDenyKERIStaleKey)
}

func TestAuthorizeDeniesGovernanceRevoked(t *testing.T) {
    p := healthyProviders()
    p.Governance = &FakeGovernance{state: "REVOKED", epoch: 42}
    e := NewEngine(p, nil)
    d := e.Authorize(context.Background(), healthyRequest())
    expectDeny(t, d, CodeDenyGovernanceRevoked)
}

func TestAuthorizeDeniesStaleControlEpoch(t *testing.T) {
    p := healthyProviders()
    p.Governance = &FakeGovernance{state: "ACTIVE", epoch: 50}
    e := NewEngine(p, nil)
    d := e.Authorize(context.Background(), healthyRequest())
    expectDeny(t, d, CodeDenyStaleControlEpoch)
}

func TestAuthorizeDeniesBindingMismatch(t *testing.T) {
    p := healthyProviders()
    p.Binding = &FakeBinding{bound: false}
    e := NewEngine(p, nil)
    d := e.Authorize(context.Background(), healthyRequest())
    expectDeny(t, d, CodeDenyBindingMismatch)
}

func TestAuthorizeDeniesCapabilityInvalid(t *testing.T) {
    p := healthyProviders()
    p.Capability = &FakeCapability{valid: false, scoped: true}
    e := NewEngine(p, nil)
    d := e.Authorize(context.Background(), healthyRequest())
    expectDeny(t, d, CodeDenyCapabilityInvalid)
}

func TestAuthorizeDeniesCapabilityScope(t *testing.T) {
    p := healthyProviders()
    p.Capability = &FakeCapability{valid: true, scoped: false}
    e := NewEngine(p, nil)
    d := e.Authorize(context.Background(), healthyRequest())
    expectDeny(t, d, CodeDenyCapabilityScope)
}

func TestAuthorizeDeniesReplay(t *testing.T) {
    p := healthyProviders()
    p.ReplayCheck = func(_ context.Context, _ string) (bool, error) { return false, nil }
    e := NewEngine(p, nil)
    d := e.Authorize(context.Background(), healthyRequest())
    expectDeny(t, d, CodeDenyReplay)
}

func TestAuthorizeDeniesTopicScope(t *testing.T) {
    p := healthyProviders()
    e := NewEngine(p, nil)
    req := healthyRequest()
    req.Topic = "aegisdrive/v1/vehicles/VEH-002/commands/request"
    d := e.Authorize(context.Background(), req)
    expectDeny(t, d, CodeDenyBindingMismatch)
}

func TestAuthorizeFailClosedOnProviderError(t *testing.T) {
    p := healthyProviders()
    p.KERI = &FakeKERI{failErr: errors.New("keri down")}
    e := NewEngine(p, nil)
    d := e.Authorize(context.Background(), healthyRequest())
    expectDeny(t, d, CodeErrorAuthorityUnavail)
}

func TestAuthorizeMissingProviderFailsClosed(t *testing.T) {
    e := NewEngine(Providers{}, nil)
    d := e.Authorize(context.Background(), healthyRequest())
    expectDeny(t, d, CodeErrorAuthorityUnavail)
}

func TestVerifySignatureWithResolvedKey(t *testing.T) {
    // Sign an envelope; install its public key at kel_seq 18 in the fake KERI
    // provider; the engine must resolve that key and verify successfully.
    fk := NewFakeKERI(18)
    env, priv := newTestEnvelope()
    fk.keys[env.Authority.KELSequence] = priv.Public().(ed25519.PublicKey)
    p := healthyProviders()
    p.KERI = fk
    e := NewEngine(p, nil)
    if err := e.VerifySignature(context.Background(), env); err != nil {
        t.Fatalf("VerifySignature: %v", err)
    }
}

func expectDeny(t *testing.T, d AuthorizationDecision, want DecisionCode) {
    t.Helper()
    if d.Allowed {
        t.Fatalf("expected denial, got ALLOWED")
    }
    if d.Code != want {
        t.Fatalf("expected %s, got %s (%s)", want, d.Code, d.Reason)
    }
}
