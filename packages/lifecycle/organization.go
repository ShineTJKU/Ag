package lifecycle

import (
	"fmt"
	"time"
)

// Organization is the result of OrganizationOnboarding. It tracks a legal /
// business entity (e.g. OEM, MSP, taxi fleet) through its lifecycle, and gates
// whether that entity may participate in device/vehicle provisioning.
type Organization struct {
	OrgID       string
	Name        string
	Status      OrgStatus
	CreatedAt   time.Time
	ActivatedAt time.Time
	ApproverID  string // governance operator that approved onboarding
	RetiredAt   time.Time
}

// OrgStore is the persistence contract an integrator supplies so the state
// machine is driven by a repository rather than global state. It is minimal
// (fail-closed: missing store returns error).
type OrgStore interface {
	LoadOrg(orgID string) (*Organization, error)
	SaveOrg(o *Organization) error
}

// memoryOrgStore is the in-memory repository used by the pure state machine
// helpers and tests. It is exported via NewMemoryOrgStore for standalone use.
type memoryOrgStore struct {
	items map[string]*Organization
}

// NewMemoryOrgStore returns an in-memory OrgStore for tests / standalone use.
func NewMemoryOrgStore() *OrgStore {
	s := &memoryOrgStore{items: make(map[string]*Organization)}
	var iface OrgStore = s
	return &iface
}

func (s *memoryOrgStore) LoadOrg(orgID string) (*Organization, error) {
	if o, ok := s.items[orgID]; ok {
		c := *o
		return &c, nil
	}
	return nil, fmt.Errorf("lifecycle: organization %q not found", orgID)
}

func (s *memoryOrgStore) SaveOrg(o *Organization) error {
	c := *o
	s.items[o.OrgID] = &c
	return nil
}

// OnboardOrg drafts a new organization. It rejects a duplicate active
// organization with the same OrgID (duplicate org conflict). The returned org
// is in DRAFT pending governance approval and has been persisted.
func OnboardOrg(store OrgStore, orgID, name string, now time.Time) (*Organization, error) {
	if orgID == "" {
		return nil, fmt.Errorf("lifecycle: org id is required")
	}
	if name == "" {
		return nil, fmt.Errorf("lifecycle: org name is required")
	}
	if existing, err := store.LoadOrg(orgID); err == nil {
		if existing.Status == OrgActive || existing.Status == OrgSuspended {
			return nil, fmt.Errorf("lifecycle: duplicate organization %q conflict (status=%s)", orgID, existing.Status)
		}
	}
	org := &Organization{
		OrgID:     orgID,
		Name:      name,
		Status:    OrgDraft,
		CreatedAt: now,
	}
	if err := store.SaveOrg(org); err != nil {
		return nil, err
	}
	return org, nil
}

// ApproveOrg transitions an organization DRAFT/ PENDING_APPROVAL -> ACTIVE under
// the given governance operator (authority boundary) and persists the result.
// It rejects an org that is already retired.
func ApproveOrg(store OrgStore, org *Organization, approverID string, now time.Time) error {
	if approverID == "" {
		return fmt.Errorf("lifecycle: approver id is required")
	}
	if org.Status == OrgRetired {
		return fmt.Errorf("lifecycle: organization %q retired, cannot approve", org.OrgID)
	}
	org.Status = OrgActive
	org.ActivatedAt = now
	org.ApproverID = approverID
	return store.SaveOrg(org)
}

// SuspendOrg transitions ACTIVE -> SUSPENDED (operator action) and persists.
func SuspendOrg(store OrgStore, org *Organization, now time.Time) error {
	if org.Status != OrgActive {
		return fmt.Errorf("lifecycle: organization %q not active, cannot suspend (status=%s)", org.OrgID, org.Status)
	}
	org.Status = OrgSuspended
	return store.SaveOrg(org)
}

// RetireOrg transitions an organization to RETIRED (decommission) and persists.
// After retirement the org must not participate in new provisioning.
func RetireOrg(store OrgStore, org *Organization, now time.Time) error {
	if org.Status == OrgRetired {
		return fmt.Errorf("lifecycle: organization %q already retired", org.OrgID)
	}
	org.Status = OrgRetired
	org.RetiredAt = now
	return store.SaveOrg(org)
}