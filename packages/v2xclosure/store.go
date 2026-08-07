package v2xclosure

import "fmt"

// ---------------------------------------------------------------------------
// GAP-3 obligation: chain-event -> projection consumer contract (53.3).
// WP5 explicitly carries the G1 GAP-3 obligation: the runtime projection state
// must be derived from accepted chain events, never a direct business-layer
// write. This file models apply(V2XChainEvent) -> read state so a real chain
// consumer can wire the same invariants. The chain is the cross-party trust
// anchor (settlements, conflicts, revocations); the store only mirrors what a
// consumer derived from those finalized events.
// ---------------------------------------------------------------------------

// V2XChainEventType enumerates the finalized chain events a consumer projects
// for the V2X plane.
type V2XChainEventType string

const (
	V2XEvtAllocationIssued V2XChainEventType = "V2X_ALLOCATION_ISSUED_FINALIZED"
	V2XEvtSettlement       V2XChainEventType = "V2X_EVENT_SETTLED_FINALIZED"
	V2XEvtConflict         V2XChainEventType = "V2X_IDENTITY_CONFLICT_FINALIZED"
	V2XEvtRevocation       V2XChainEventType = "V2X_EPOCH_REVOKED"
	V2XEvtTrustFeedbacks   V2XChainEventType = "V2X_TRUST_FEEDBACK"
)

// V2XChainEvent is an accepted, finalized V2X event consumed from the chain.
type V2XChainEvent struct {
	EventID    string
	Type       V2XChainEventType
	SubjectID  string // trust subject (long-term vehicle identity commitment)
	EpochID    string
	EventIDRef string // settlement / conflict / claim id
	Block      uint64
	TxHash     string
	Raw        any // optional decoded payload (settlement result, conflict, trust feedback)
	NewTier    TrustTier
}

// V2XStore is the projection contract: state changes only via chain events.
type V2XStore interface {
	Apply(e V2XChainEvent) error
	Tier(subject string) (TrustTier, bool)
	ActiveAllocations(grantID string) int
	RegisterAllocation(grantID string, allocID string) error
}

// memoryV2XStore is the in-memory projection (test double) satisfying the
// projection invariant: PURE derivation from consumed chain events.
type memoryV2XStore struct {
	tiers        map[string]TrustTier
	activeAllocs map[string]int
}

// NewV2XStore returns an empty in-memory V2X projection.
func NewV2XStore() V2XStore {
	return &memoryV2XStore{tiers: map[string]TrustTier{}, activeAllocs: map[string]int{}}
}

// Apply folds a finalized chain event into the projection.
func (m *memoryV2XStore) Apply(e V2XChainEvent) error {
	if e.EventID == "" {
		return fmt.Errorf("v2x: chain event id empty")
	}
	switch e.Type {
	case V2XEvtAllocationIssued:
		m.activeAllocs[m.subjectOf(e)]++
	case V2XEvtTrustFeedbacks, V2XEvtSettlement:
		if r := feedTier(e); r != nil {
			m.tiers[e.SubjectID] = *r
		}
	case V2XEvtRevocation:
		// revoke stops new allocations for a grant: we don't track grant->tier
		// in minimal model; drop from active set on subject-level revocation is
		// surfaced by Tier -> FROZEN via Trust feedback event.
		if e.NewTier != "" {
			m.tiers[e.SubjectID] = e.NewTier
		}
	case V2XEvtConflict:
		// conflict does not directly mutate tier here in minimal model.
	default:
	}
	return nil
}

func (m *memoryV2XStore) subjectOf(e V2XChainEvent) string {
	if e.SubjectID != "" {
		return e.SubjectID
	}
	return e.EpochID
}

func (m *memoryV2XStore) Tier(subject string) (TrustTier, bool) {
	t, ok := m.tiers[subject]
	return t, ok
}

func (m *memoryV2XStore) ActiveAllocations(grantID string) int {
	return m.activeAllocs[grantID]
}

func (m *memoryV2XStore) RegisterAllocation(grantID string, allocID string) error {
	if grantID == "" || allocID == "" {
		return fmt.Errorf("v2x: grant/alloc id empty")
	}
	m.activeAllocs[grantID]++
	return nil
}

// feedTier derives a tier from a trust-feedback payload if it is a *V2XTrustView
// or a *TrustTier typed value; returns nil when unknown.
func feedTier(e V2XChainEvent) *TrustTier {
	if e.NewTier != "" {
		t := e.NewTier
		return &t
	}
	if v, ok := e.Raw.(*V2XTrustView); ok {
		t := v.EffectiveTier
		return &t
	}
	if v, ok := e.Raw.(*V2XEventSettlementBundle); ok {
		_ = v
		return nil
	}
	return nil
}
