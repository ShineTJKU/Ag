// Package truth: demo (SIMULATED) provider.
//
// DemoTruth is a lab-only truth source. It is wired only when
// AEGIS_DEMO_TRUTH=1 so the console can demonstrate the full decision chain
// without the cloud/KERI/Besu stack running. Every fact it produces is
// derived from a mutable in-memory scenario state and every decision it
// feeds carries source=simulated in the verdict. It is never presented as
// cloud-verified truth.
package truth

import (
	"context"
	"fmt"
	"sync"

	"aegisdrive/trusted-gateway-v3/internal/gate"
)

// DemoState is the mutable scenario truth used by the demo provider.
// The console mutates it per scenario; the provider reads it per gate.
type DemoState struct {
	mu sync.Mutex

	// KERI
	KeriStatus      string // ACTIVE | ROTATING | FORKED | REVOKED | UNKNOWN
	KeriSequence    int64
	KeriEventDigest string
	KeriAIDKnown    bool
	KeriKeyDigest   string
	KeriNextCommit  string
	KeriVerifiedAt  string

	// Chain governance
	ChainStatus       string // ACTIVE | PENDING_GOVERNANCE | SUSPENDED | FORKED
	ChainEpoch        int64
	ChainSequence     int64
	ChainEventSaidRef string
	ChainTxHash       string
	ChainBlockNumber  int64
	ChainReceipt      string // SUCCESS | PENDING | FAILED | "" (not provided)

	// Binding
	ExpectedGatewayID string
	ActorBound        bool

	// Trust
	TrustScore     int
	TrustRequired  int
	SecurityEvents int

	// Policy
	PolicyPermitted bool
	Restrictions    []string
}

// NewDemoState returns a state that mirrors the healthy happy path.
func NewDemoState() *DemoState {
	return &DemoState{
		KeriStatus:        "ACTIVE",
		KeriSequence:      7,
		KeriEventDigest:   "0xdemo-kel-head-digest",
		KeriAIDKnown:      true,
		KeriKeyDigest:     "0xdemo-current-key",
		KeriNextCommit:    "0xdemo-next-commit",
		KeriVerifiedAt:    "2026-08-16T00:00:00Z",
		ChainStatus:       "ACTIVE",
		ChainEpoch:        3,
		ChainSequence:     7,
		ChainEventSaidRef: "0xdemo-kel-head-digest",
		ChainTxHash:       "0xdemo-besu-tx",
		ChainBlockNumber:  128,
		ChainReceipt:      "SUCCESS",
		ExpectedGatewayID: "gw-01",
		ActorBound:        true,
		TrustScore:        92,
		TrustRequired:     80,
		PolicyPermitted:   true,
	}
}

// Snapshot returns a copy of the current demo state (no lock is copied).
func (s *DemoState) Snapshot() DemoState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return DemoState{
		KeriStatus:        s.KeriStatus,
		KeriSequence:      s.KeriSequence,
		KeriEventDigest:   s.KeriEventDigest,
		KeriAIDKnown:      s.KeriAIDKnown,
		KeriKeyDigest:     s.KeriKeyDigest,
		KeriNextCommit:    s.KeriNextCommit,
		KeriVerifiedAt:    s.KeriVerifiedAt,
		ChainStatus:       s.ChainStatus,
		ChainEpoch:        s.ChainEpoch,
		ChainSequence:     s.ChainSequence,
		ChainEventSaidRef: s.ChainEventSaidRef,
		ChainTxHash:       s.ChainTxHash,
		ChainBlockNumber:  s.ChainBlockNumber,
		ChainReceipt:      s.ChainReceipt,
		ExpectedGatewayID: s.ExpectedGatewayID,
		ActorBound:        s.ActorBound,
		TrustScore:        s.TrustScore,
		TrustRequired:     s.TrustRequired,
		SecurityEvents:    s.SecurityEvents,
		PolicyPermitted:   s.PolicyPermitted,
		Restrictions:      append([]string(nil), s.Restrictions...),
	}
}

// Update applies a mutation function under the state lock.
func (s *DemoState) Update(fn func(*DemoState)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(s)
}

// DemoProvider implements all five gate provider interfaces from the demo
// state.
type DemoProvider struct {
	State *DemoState
}

func NewDemoProvider(state *DemoState) *DemoProvider {
	return &DemoProvider{State: state}
}

func (p *DemoProvider) ResolveKeri(_ context.Context, aid string, _ int64) (gate.KeriState, error) {
	if p.State == nil {
		return gate.KeriState{}, fmt.Errorf("%w: demo state nil", gate.ErrNotConfirmed)
	}
	st := p.State.Snapshot()
	return gate.KeriState{
		AIDKnown:         st.KeriAIDKnown,
		Status:           st.KeriStatus,
		Sequence:         st.KeriSequence,
		EventDigest:      st.KeriEventDigest,
		CurrentKeyDigest: st.KeriKeyDigest,
		NextCommitment:   st.KeriNextCommit,
		Fork:             st.KeriStatus == "FORKED" || st.KeriStatus == "DISPUTED",
		VerifiedAt:       st.KeriVerifiedAt,
	}, nil
}

func (p *DemoProvider) ResolveGovernance(_ context.Context, _ string, _ int64) (gate.ChainHead, error) {
	if p.State == nil {
		return gate.ChainHead{}, fmt.Errorf("%w: demo state nil", gate.ErrNotConfirmed)
	}
	st := p.State.Snapshot()
	return gate.ChainHead{
		Status:        st.ChainStatus,
		ControlEpoch:  st.ChainEpoch,
		EventSaidRef:  st.ChainEventSaidRef,
		Sequence:      st.ChainSequence,
		TxHash:        st.ChainTxHash,
		BlockNumber:   st.ChainBlockNumber,
		ReceiptStatus: st.ChainReceipt,
	}, nil
}

func (p *DemoProvider) ResolveBinding(_ context.Context, _, _ string) (gate.BindingFacts, error) {
	if p.State == nil {
		return gate.BindingFacts{}, fmt.Errorf("%w: demo state nil", gate.ErrNotConfirmed)
	}
	st := p.State.Snapshot()
	return gate.BindingFacts{ExpectedGatewayID: st.ExpectedGatewayID, ActorBound: st.ActorBound}, nil
}

func (p *DemoProvider) ResolveTrust(_ context.Context, _, _, _ string) (gate.TrustFacts, error) {
	if p.State == nil {
		return gate.TrustFacts{}, fmt.Errorf("%w: demo state nil", gate.ErrNotConfirmed)
	}
	st := p.State.Snapshot()
	return gate.TrustFacts{Score: st.TrustScore, Required: st.TrustRequired, SecurityEvents: st.SecurityEvents}, nil
}

func (p *DemoProvider) ResolvePolicy(_ context.Context, _, _, _, _ string) (gate.PolicyFacts, error) {
	if p.State == nil {
		return gate.PolicyFacts{}, fmt.Errorf("%w: demo state nil", gate.ErrNotConfirmed)
	}
	st := p.State.Snapshot()
	return gate.PolicyFacts{Permitted: st.PolicyPermitted, Restrictions: st.Restrictions}, nil
}
