package digitalkeyv29

import (
	"fmt"
	"sync"
)

// memRegistry is an in-memory Registry used by the package tests and as a
// reference for the production MySQL-backed registry (up70 tables).
type memRegistry struct {
	mu sync.Mutex

	grants    map[string]*DigitalKeyGrant
	leases    map[string]*OfflineAccessLease
	slots     map[string]*UseSlot
	slotkeys  map[string]string // key -> slotID (global uniqueness 13.3)
	mreceipts map[string]*MobileUseReceipt
	vreceipts map[string]*VehicleUseReceipt
	settle    map[string]*Settlement
	events    []string // trust events recorded (63.2 #47)
}

// NewMemRegistry returns a fresh in-memory Registry.
func NewMemRegistry() *memRegistry {
	return &memRegistry{
		grants:    make(map[string]*DigitalKeyGrant),
		leases:    make(map[string]*OfflineAccessLease),
		slots:     make(map[string]*UseSlot),
		slotkeys:  make(map[string]string),
		mreceipts: make(map[string]*MobileUseReceipt),
		vreceipts: make(map[string]*VehicleUseReceipt),
		settle:    make(map[string]*Settlement),
	}
}

var _ Registry = (*memRegistry)(nil)

func slotKey(grantID string, cap, epoch uint64, idx uint32) string {
	return fmt.Sprintf("%s/%d/%d/%d", grantID, cap, epoch, idx)
}

func (m *memRegistry) SaveGrant(g *DigitalKeyGrant) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *g
	m.grants[g.GrantID] = &cp
	return nil
}
func (m *memRegistry) GetGrant(id string) (*DigitalKeyGrant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if g, ok := m.grants[id]; ok {
		cp := *g
		return &cp, nil
	}
	return nil, nil
}
func (m *memRegistry) ListGrantsFor(dev, veh string) ([]*DigitalKeyGrant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*DigitalKeyGrant
	for _, g := range m.grants {
		if g.GranteeDeviceBindingID == dev && g.VehicleID == veh {
			out = append(out, g)
		}
	}
	return out, nil
}

func (m *memRegistry) SaveLease(l *OfflineAccessLease) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *l
	m.leases[l.LeaseID] = &cp
	return nil
}
func (m *memRegistry) GetLease(id string) (*OfflineAccessLease, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if l, ok := m.leases[id]; ok {
		cp := *l
		return &cp, nil
	}
	return nil, nil
}
func (m *memRegistry) ListLeasesFor(dev, veh string) ([]*OfflineAccessLease, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*OfflineAccessLease
	for _, l := range m.leases {
		if l.DeviceBindingID == dev && l.VehicleID == veh {
			out = append(out, l)
		}
	}
	return out, nil
}
func (m *memRegistry) ListAllActiveLeases() ([]*OfflineAccessLease, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*OfflineAccessLease
	for _, l := range m.leases {
		if l.Status == LeaseStatusActive || l.Status == LeaseStatusInstalled {
			out = append(out, l)
		}
	}
	return out, nil
}

func (m *memRegistry) SaveSlot(s *UseSlot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *s
	m.slots[s.SlotID] = &cp
	m.slotkeys[slotKey(s.GrantID, s.CapabilityEpoch, s.SlotEpoch, s.SlotIndex)] = s.SlotID
	return nil
}
func (m *memRegistry) GetSlot(id string) (*UseSlot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.slots[id]; ok {
		cp := *s
		return &cp, nil
	}
	return nil, nil
}
func (m *memRegistry) ListSlotsForLease(leaseID string) ([]*UseSlot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*UseSlot
	for _, s := range m.slots {
		if s.LeaseID == leaseID {
			out = append(out, s)
		}
	}
	return out, nil
}
func (m *memRegistry) GetSlotByKey(grantID string, cap, epoch uint64, idx uint32) (*UseSlot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id, ok := m.slotkeys[slotKey(grantID, cap, epoch, idx)]; ok {
		if s, ok := m.slots[id]; ok {
			cp := *s
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *memRegistry) SaveMobileReceipt(r *MobileUseReceipt) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *r
	m.mreceipts[r.ReceiptID] = &cp
	return nil
}
func (m *memRegistry) GetMobileReceipt(id string) (*MobileUseReceipt, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.mreceipts[id]; ok {
		cp := *r
		return &cp, nil
	}
	return nil, nil
}
func (m *memRegistry) SaveVehicleReceipt(r *VehicleUseReceipt) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *r
	m.vreceipts[r.ReceiptID] = &cp
	return nil
}
func (m *memRegistry) GetVehicleReceipt(id string) (*VehicleUseReceipt, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.vreceipts[id]; ok {
		cp := *r
		return &cp, nil
	}
	return nil, nil
}

func (m *memRegistry) SaveSettlement(s *Settlement) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *s
	m.settle[s.SettlementID] = &cp
	return nil
}
func (m *memRegistry) GetSettlement(id string) (*Settlement, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.settle[id]; ok {
		cp := *s
		return &cp, nil
	}
	return nil, nil
}

func (m *memRegistry) RecordTrustEvent(subjectID, eventType, detail string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, fmt.Sprintf("%s|%s|%s", subjectID, eventType, detail))
	return nil
}
