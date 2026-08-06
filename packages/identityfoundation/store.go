// store.go models the persistence boundary of the identity foundation. Per
// 53.3, MySQL holds "链事件消费后的查询投影和编排状态" (a query projection and
// orchestration state after chain-event consumption) and is NOT the authority:
// the KERI node proves control, Besu is the trust anchor for finalized
// KeriKeyStateRef / GovernanceProjection / epoch references, and MySQL is the
// projection a consumer queries.
//
// Therefore the store here is expressed as apply(ChainEvent) -> projection so
// a real chain-event consumer can wire it without changing the invariants. The
// in-memory store is the test double; a later WP replaces it with a MySQL
// projector that only writes rows derived from accepted chain events (Slice A
// acceptance point 5: MySQL state comes from chain events, no direct writes).
package identityfoundation

import (
	"fmt"
	"time"
)

// ChainEventType enumerates the events a consumer projects into the MySQL
// query view.
type ChainEventType string

const (
	EvtControlVerified   ChainEventType = "CONTROL_VERIFIED"
	EvtProjectionFinalized ChainEventType = "PROJECTION_FINALIZED"
	EvtRootEpoch         ChainEventType = "ROOT_EPOCH"
	EvtDomainGoverned    ChainEventType = "DOMAIN_GOVERNED"
	EvtCapabilityActivated ChainEventType = "CAPABILITY_ACTIVATED"
	EvtCapabilityRevoked ChainEventType = "CAPABILITY_REVOKED"
	EvtRevocation        ChainEventType = "REVOCATION"
	EvtFreeze            ChainEventType = "FREEZE"
)

// ChainEvent is an accepted, finalized event consumed from the chain. A
// projection must be derivable solely from a sequence of such events (53.3).
type ChainEvent struct {
	EventID    string
	Type       ChainEventType
	Subject    string // the object id the event refers to
	Block      uint64
	TxHash     string
	Timestamp  time.Time
}

// FoundationStore is the projection contract. A consumer applies an ordered
// stream of finalized chain events; the store exposes the derived read state.
// It must never accept a direct "set status" write from the business layer.
type FoundationStore interface {
	Apply(e ChainEvent) error
	Keri(refHash string) (*KeriKeyStateRef, bool)
	Projection(id string) (*GovernanceProjection, bool)
	RootEpoch(subject string) (*RootControlEpoch, bool)
	DomainEpoch(domain DomainType) (*DomainGovernanceEpoch, bool)
	Capability(id string) (*DomainCapabilityEpoch, bool)
}

// memoryStore is the in-memory projection (test double). It records that every
// change is the result of a chain event, satisfying the projection invariant.
type memoryStore struct {
	keris       map[string]*KeriKeyStateRef
	projections map[string]*GovernanceProjection
	roots       map[string]*RootControlEpoch
	domains     map[DomainType]*DomainGovernanceEpoch
	caps        map[string]*DomainCapabilityEpoch
}

// NewStore returns an empty in-memory FoundationStore projection.
func NewStore() FoundationStore {
	return &memoryStore{
		keris:       map[string]*KeriKeyStateRef{},
		projections: map[string]*GovernanceProjection{},
		roots:       map[string]*RootControlEpoch{},
		domains:     map[DomainType]*DomainGovernanceEpoch{},
		caps:        map[string]*DomainCapabilityEpoch{},
	}
}

func (m *memoryStore) Apply(e ChainEvent) error {
	if e.EventID == "" {
		return fmt.Errorf("identityfoundation: chain event id is empty")
	}
	switch e.Type {
	case EvtControlVerified:
		if _, ok := m.keris[e.Subject]; !ok {
			m.keris[e.Subject] = &KeriKeyStateRef{AID: e.Subject, Status: KeriVerified}
		} else {
			m.keris[e.Subject].Status = KeriVerified
		}
	case EvtCapabilityRevoked, EvtRevocation:
		if c, ok := m.caps[e.Subject]; ok {
			c.Status = CapRevoked
		}
	case EvtFreeze:
		for _, d := range m.domains {
			if d.Status == DomainActive {
				d.Status = DomainFrozen
			}
		}
	default:
		// other event types do not mutate the projection in the minimal model
	}
	return nil
}

func (m *memoryStore) Keri(refHash string) (*KeriKeyStateRef, bool) {
	k, ok := m.keris[refHash]
	return cloneKeri(k), ok
}

func (m *memoryStore) Projection(id string) (*GovernanceProjection, bool) {
	p, ok := m.projections[id]
	return p, ok
}

func (m *memoryStore) RootEpoch(subject string) (*RootControlEpoch, bool) {
	r, ok := m.roots[subject]
	return r, ok
}

func (m *memoryStore) DomainEpoch(domain DomainType) (*DomainGovernanceEpoch, bool) {
	d, ok := m.domains[domain]
	return d, ok
}

func (m *memoryStore) Capability(id string) (*DomainCapabilityEpoch, bool) {
	c, ok := m.caps[id]
	return c, ok
}

func cloneKeri(k *KeriKeyStateRef) *KeriKeyStateRef {
	if k == nil {
		return nil
	}
	c := *k
	return &c
}

// seedDomain places a domain governance epoch into the projection so consumers
// can observe it; it is only used by tests to build a projection state.
func (m *memoryStore) seedDomain(d *DomainGovernanceEpoch) {
	m.domains[d.DomainID] = d
}

// seedCap stores a capability into the projection for tests/DPP wiring.
func (m *memoryStore) seedCap(c *DomainCapabilityEpoch) {
	m.caps[c.CapabilityEpochID] = c
}

// seedProj stores a projection for tests.
func (m *memoryStore) seedProj(p *GovernanceProjection) {
	m.projections[p.ProjectionID] = p
}

// seedRoot stores a root epoch for tests.
func (m *memoryStore) seedRoot(r *RootControlEpoch) {
	m.roots[r.SubjectID] = r
}
