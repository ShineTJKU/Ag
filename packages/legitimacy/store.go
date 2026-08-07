// store.go models the persistence boundary of the legitimacy plane. Per the
// shared projection rule (53.3, mirrored by WP1 identityfoundation), MySQL is a
// query projection after chain-event consumption, NOT the authority. The chain
// is the cross-party trust anchor for finalized legitimacy/trust state and
// evidence; MySQL only stores what a consumer derived from accepted chain
// events. This file therefore models apply(LegitimacyChainEvent) -> read state
// so a real chain-event consumer can wire the same invariants later (Slice B
// acceptance "MySQL state from chain events": no direct business-layer writes).
package legitimacy

import "fmt"

// LegitChainEventType enumerates the finalized chain events a consumer projects.
type LegitChainEventType string

const (
    LegitEvtSettlement     LegitChainEventType = "SETTLEMENT_RESULT_FINALIZED"
    LegitEvtConflict       LegitChainEventType = "BINDING_CONFLICT_FINALIZED"
    LegitEvtRecovery       LegitChainEventType = "RECOVERY_RESULT"
    LegitEvtRevocation     LegitChainEventType = "LEGITIMACY_REVOKED"
    LegitEvtTrustEvent     LegitChainEventType = "TRUST_EVENT_FINALIZED"
)

// LegitChainEvent is an accepted, finalized event consumed from the chain.
type LegitChainEvent struct {
    EventID         string
    Type            LegitChainEventType
    SubjectID       string
    TrustEventID    string
    Block           uint64
    TxHash          string
    Raw             *TrustEvent // optional decoded TrustEvent when type=TRUST_EVENT
    NewLegitimacyStatus LegitimacyStatus
}

// LegitimacyStore is the projection contract: state changes only via chain
// events, never a direct business-layer write.
type LegitimacyStore interface {
    Apply(e LegitChainEvent) error
    Legitimacy(subject string) (*LegitimacyProfile, bool)
    TrustProfile(subject string) (*UnifiedTrustProfile, bool)
}

// memoryStore is the in-memory projection (test double) satisfying the
// projection invariant: every change is derived from a consumed chain event.
type memoryStore struct {
    legitimacy map[string]*LegitimacyProfile
    trust      map[string]*UnifiedTrustProfile
}

// NewLegitimacyStore returns an empty in-memory projection.
func NewLegitimacyStore() LegitimacyStore {
    return &memoryStore{legitimacy: map[string]*LegitimacyProfile{}, trust: map[string]*UnifiedTrustProfile{}}
}

func (m *memoryStore) Apply(e LegitChainEvent) error {
    if e.EventID == "" {
        return fmt.Errorf("legitimacy: chain event id empty")
    }
    switch e.Type {
    case LegitEvtRevocation, LegitEvtSettlement:
        if p, ok := m.legitimacy[e.SubjectID]; ok {
            np := *p
            np.Status = e.NewLegitimacyStatus
            m.legitimacy[e.SubjectID] = &np
        }
    case LegitEvtTrustEvent:
        if e.Raw == nil {
            return fmt.Errorf("legitimacy: trust_event chain event requires decoded event")
        }
        if p, ok := m.trust[e.SubjectID]; ok {
            np, err := Evaluate(p, []*TrustEvent{e.Raw}, NewEvaluateSpec())
            if err != nil {
                return err
            }
            m.trust[e.SubjectID] = np
        }
    default:
        // other event types do not mutate the projection in the minimal model
    }
    return nil
}

func (m *memoryStore) Legitimacy(subject string) (*LegitimacyProfile, bool) {
    p, ok := m.legitimacy[subject]
    if !ok {
        return nil, false
    }
    c := *p
    return &c, true
}

func (m *memoryStore) TrustProfile(subject string) (*UnifiedTrustProfile, bool) {
    p, ok := m.trust[subject]
    if !ok {
        return nil, false
    }
    c := *p
    return &c, true
}

// seedLegitimacy / seedTrust place objects into the projection for tests (only
// used to build a starting snapshot; a real consumer would arrive via chain
// events).
func (m *memoryStore) seedLegitimacy(p *LegitimacyProfile) {
    m.legitimacy[p.TrustSubjectID] = p
}
func (m *memoryStore) seedTrust(p *UnifiedTrustProfile) {
    m.trust[p.TrustSubjectID] = p
}
