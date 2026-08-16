package authority

import (
    "context"
    "crypto/ed25519"
    "crypto/rand"
    "errors"
    "fmt"
    "sync"
)

// FakeKERI is an in-memory KERI provider test double (M2). It never
// represents production KERI — production wiring lands in M4+.
type FakeKERI struct {
    mu       sync.Mutex
    tipSeq   uint64
    keys     map[uint64]ed25519.PublicKey // seq -> control key
    forked   bool
    failErr  error
}

func NewFakeKERI(tipSeq uint64) *FakeKERI {
    f := &FakeKERI{tipSeq: tipSeq, keys: map[uint64]ed25519.PublicKey{}}
    for i := uint64(0); i <= tipSeq; i++ {
        pub, _, err := ed25519.GenerateKey(rand.Reader)
        if err != nil {
            panic(err)
        }
        f.keys[i] = pub
    }
    return f
}

func (f *FakeKERI) ControlKeyFor(_ context.Context, _ string, kelSeq uint64) (ed25519.PublicKey, error) {
    f.mu.Lock()
    defer f.mu.Unlock()
    if f.failErr != nil { return nil, f.failErr }
    k, ok := f.keys[kelSeq]
    if !ok {
        return nil, fmt.Errorf("no key at seq %d", kelSeq)
    }
    return k, nil
}

func (f *FakeKERI) IsForked(_ context.Context, _ string, _ uint64) (bool, error) {
    f.mu.Lock()
    defer f.mu.Unlock()
    if f.failErr != nil { return false, f.failErr }
    return f.forked, nil
}

func (f *FakeKERI) IsStaleKey(_ context.Context, _ string, kelSeq uint64) (bool, error) {
    f.mu.Lock()
    defer f.mu.Unlock()
    if f.failErr != nil { return false, f.failErr }
    return kelSeq < f.tipSeq, nil
}

// FakeGovernance is an in-memory governance provider test double.
type FakeGovernance struct {
    state  string
    epoch  uint64
    failErr error
}

func (f *FakeGovernance) ControlState(_ context.Context, _ string) (string, error) {
    if f.failErr != nil { return "", f.failErr }
    return f.state, nil
}

func (f *FakeGovernance) CurrentControlEpoch(_ context.Context, _ string) (uint64, error) {
    if f.failErr != nil { return 0, f.failErr }
    return f.epoch, nil
}

// FakeBinding is an in-memory binding provider test double.
type FakeBinding struct {
    bound   bool
    failErr error
}

func (f *FakeBinding) ValidateBinding(_ context.Context, _, _, _ string) (bool, error) {
    if f.failErr != nil { return false, f.failErr }
    return f.bound, nil
}

// FakeCapability is an in-memory capability provider test double.
type FakeCapability struct {
    valid    bool
    scoped   bool
    failErr  error
}

func (f *FakeCapability) IsValid(_ context.Context, _ string) (bool, error) {
    if f.failErr != nil { return false, f.failErr }
    return f.valid, nil
}

func (f *FakeCapability) AllowsAction(_ context.Context, _, _, _ string) (bool, error) {
    if f.failErr != nil { return false, f.failErr }
    return f.scoped, nil
}

// FakeProjection is an in-memory projection provider test double.
type FakeProjection struct {
    state   string
    failErr error
}

func (f *FakeProjection) ProjectedState(_ context.Context, _ string) (string, error) {
    if f.failErr != nil { return "", f.failErr }
    return f.state, nil
}

// healthyProviders returns a fully-allowing provider set.
func healthyProviders() Providers {
    return Providers{
        KERI:       NewFakeKERI(18),
        Governance: &FakeGovernance{state: "ACTIVE", epoch: 42},
        Binding:    &FakeBinding{bound: true},
        Capability: &FakeCapability{valid: true, scoped: true},
        Projection: &FakeProjection{state: "FINALIZED"},
        ReplayCheck: func(_ context.Context, _ string) (bool, error) { return true, nil },
    }
}

// healthyRequest returns a fully-valid authorization request.
func healthyRequest() AuthorizationContext {
    return AuthorizationContext{
        SubjectID: "sub-VEH-001", VehicleID: "VEH-001", AID: "DAegisDriveTestAID0001",
        Action: "door.unlock", Resource: "vehicle:VEH-001",
        CapabilityID: "CAP-remote-command", ControlEpoch: 42,
        KELSequence: 18, KELEventDigest: "Eabc123",
        MessageID: "01J-msg-001", Transport: "mqtt", AuthorityMode: "CURRENT",
        Topic: "aegisdrive/v1/vehicles/VEH-001/commands/request",
    }
}

var _ = errors.New // keep errors import for future use
