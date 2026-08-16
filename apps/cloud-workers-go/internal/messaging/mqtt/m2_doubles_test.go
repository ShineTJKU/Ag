//go:build m2integration

// M2 in-memory provider doubles (test-only). Production wiring lands in M4+.
package mqtt

import (
    "context"
    "crypto/ed25519"
    "fmt"
    "math/rand"
)

func randReader() *rand.Rand { return rand.New(rand.NewSource(42)) }

type fakeKERIM2 struct {
    keys   map[uint64]ed25519.PublicKey
    tipSeq uint64
    forked bool
}

func (f *fakeKERIM2) ControlKeyFor(_ context.Context, _ string, kelSeq uint64) (ed25519.PublicKey, error) {
    k, ok := f.keys[kelSeq]
    if !ok { return nil, fmt.Errorf("no key at seq %d", kelSeq) }
    return k, nil
}

func (f *fakeKERIM2) IsForked(_ context.Context, _ string, _ uint64) (bool, error) { return f.forked, nil }

func (f *fakeKERIM2) IsStaleKey(_ context.Context, _ string, kelSeq uint64) (bool, error) {
    return kelSeq < f.tipSeq, nil
}

type fakeGovM2 struct { state string; epoch uint64 }
func (f *fakeGovM2) ControlState(_ context.Context, _ string) (string, error) { return f.state, nil }
func (f *fakeGovM2) CurrentControlEpoch(_ context.Context, _ string) (uint64, error) { return f.epoch, nil }

type fakeBindM2 struct { bound bool }
func (f *fakeBindM2) ValidateBinding(_ context.Context, _, _, _ string) (bool, error) { return f.bound, nil }

type fakeCapM2 struct { valid, scoped bool }
func (f *fakeCapM2) IsValid(_ context.Context, _ string) (bool, error) { return f.valid, nil }
func (f *fakeCapM2) AllowsAction(_ context.Context, _, _, _ string) (bool, error) { return f.scoped, nil }

type fakeProjM2 struct { state string }
func (f *fakeProjM2) ProjectedState(_ context.Context, _ string) (string, error) { return f.state, nil }
