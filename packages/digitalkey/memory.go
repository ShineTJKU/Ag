package digitalkey

import (
	"fmt"
	"sort"
)

// memRegistry is an in-memory Registry used by the package tests and as a
// reference for the production MySQL-backed registry (up59). It also implements
// the optional ListAllLeases / ListAllSlots interfaces the engine uses for
// lost-policy and transfer-boundary scans.
type memRegistry struct {
	grants   map[string]*Grant
	leases   map[string]*Lease
	slots    map[string]*Slot
	receipts map[string]*Receipt
}

// NewMemRegistry returns a fresh in-memory Registry.
func NewMemRegistry() *memRegistry {
	return &memRegistry{
		grants:   make(map[string]*Grant),
		leases:   make(map[string]*Lease),
		slots:    make(map[string]*Slot),
		receipts: make(map[string]*Receipt),
	}
}

// compile-time check: *memRegistry implements Registry and the optional scans.
var _ Registry = (*memRegistry)(nil)

func (m *memRegistry) SaveGrant(g *Grant) error {
	if g == nil {
		return fmt.Errorf("mem: nil grant")
	}
	cp := *g
	m.grants[g.GrantID] = &cp
	return nil
}
func (m *memRegistry) GetGrant(id string) (*Grant, error) {
	return m.grants[id], nil
}
func (m *memRegistry) ListGrantsFor(deviceID, vehicleID string) ([]*Grant, error) {
	var out []*Grant
	for _, g := range m.grants {
		if g.GranteeDeviceID == deviceID && g.VehicleID == vehicleID {
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GrantID < out[j].GrantID })
	return out, nil
}

func (m *memRegistry) SaveLease(l *Lease) error {
	if l == nil {
		return fmt.Errorf("mem: nil lease")
	}
	cp := *l
	m.leases[l.LeaseID] = &cp
	return nil
}
func (m *memRegistry) GetLease(id string) (*Lease, error) {
	return m.leases[id], nil
}
func (m *memRegistry) ListActiveLeasesFor(deviceID, vehicleID string) ([]*Lease, error) {
	var out []*Lease
	for _, l := range m.leases {
		if l.DeviceBindingID == deviceID && l.VehicleID == vehicleID && l.Status == LeaseStatusActive {
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LeaseID < out[j].LeaseID })
	return out, nil
}
func (m *memRegistry) ListAllLeases() ([]*Lease, error) {
	out := make([]*Lease, 0, len(m.leases))
	for _, l := range m.leases {
		out = append(out, l)
	}
	return out, nil
}

func (m *memRegistry) SaveSlot(s *Slot) error {
	if s == nil {
		return fmt.Errorf("mem: nil slot")
	}
	cp := *s
	m.slots[s.SlotID] = &cp
	return nil
}
func (m *memRegistry) GetSlot(id string) (*Slot, error) {
	return m.slots[id], nil
}
func (m *memRegistry) ListSlotsForLease(leaseID string) ([]*Slot, error) {
	var out []*Slot
	for _, s := range m.slots {
		if s.LeaseID == leaseID {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SlotID < out[j].SlotID })
	return out, nil
}
func (m *memRegistry) ListAllSlots() ([]*Slot, error) {
	out := make([]*Slot, 0, len(m.slots))
	for _, s := range m.slots {
		out = append(out, s)
	}
	return out, nil
}

func (m *memRegistry) SaveReceipt(r *Receipt) error {
	if r == nil {
		return fmt.Errorf("mem: nil receipt")
	}
	cp := *r
	m.receipts[r.ReceiptID] = &cp
	return nil
}
func (m *memRegistry) GetReceipt(id string) (*Receipt, error) {
	return m.receipts[id], nil
}
func (m *memRegistry) ListReceiptsForSlot(slotID string) ([]*Receipt, error) {
	var out []*Receipt
	for _, r := range m.receipts {
		if r.SlotID == slotID {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		return out[i].ReceiptID < out[j].ReceiptID
	})
	return out, nil
}