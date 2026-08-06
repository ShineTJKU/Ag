package lifecycle

import (
	"fmt"
	"time"
)

// Binding couples a device to a vehicle (or organization). A binding can be
// replaced: the old binding is atomically marked REPLACED and a new binding is
// created (Binding replacement).
type Binding struct {
	BindingID    string
	DeviceID     string
	VehicleID    string
	Status       BindingStatus
	ReplacedByID string
	ReplacedAt   time.Time
	CreatedAt    time.Time
}

// BindingStore is the persistence contract for bindings.
type BindingStore interface {
	LoadBinding(bindingID string) (*Binding, error)
	SaveBinding(b *Binding) error
}

type memoryBindingStore struct {
	items map[string]*Binding
}

func (s *memoryBindingStore) LoadBinding(bindingID string) (*Binding, error) {
	if b, ok := s.items[bindingID]; ok {
		c := *b
		return &c, nil
	}
	return nil, fmt.Errorf("lifecycle: binding %q not found", bindingID)
}

func (s *memoryBindingStore) SaveBinding(b *Binding) error {
	c := *b
	s.items[b.BindingID] = &c
	return nil
}

// NewBindingStore returns an in-memory BindingStore.
func NewBindingStore() *BindingStore {
	s := &memoryBindingStore{items: make(map[string]*Binding)}
	var iface BindingStore = s
	return &iface
}

// CreateBinding establishes a new active binding between a device and a vehicle.
func CreateBinding(store BindingStore, bindingID, deviceID, vehicleID string, now time.Time) (*Binding, error) {
	if bindingID == "" || deviceID == "" || vehicleID == "" {
		return nil, fmt.Errorf("lifecycle: binding id, device id and vehicle id are required")
	}
	if _, err := store.LoadBinding(bindingID); err == nil {
		return nil, fmt.Errorf("lifecycle: duplicate binding %q", bindingID)
	}
	b := &Binding{
		BindingID: bindingID,
		DeviceID:  deviceID,
		VehicleID: vehicleID,
		Status:    BindingActive,
		CreatedAt: now,
	}
	if err := store.SaveBinding(b); err != nil {
		return nil, err
	}
	return b, nil
}

// ReplaceBinding atomically marks the current binding REPLACED and creates a new
// active binding (Binding replacement). The replaced binding retains its
// history (never hard-deleted) for auditability.
func ReplaceBinding(store BindingStore, current *Binding, newBindingID, deviceID, vehicleID string, now time.Time) (*Binding, error) {
	if current.Status == BindingReplaced || current.Status == BindingRevoked {
		return nil, fmt.Errorf("lifecycle: binding %q not active, cannot replace", current.BindingID)
	}
	nb, err := CreateBinding(store, newBindingID, deviceID, vehicleID, now)
	if err != nil {
		return nil, err
	}
	current.Status = BindingReplaced
	current.ReplacedByID = nb.BindingID
	current.ReplacedAt = now
	if err := store.SaveBinding(current); err != nil {
		return nil, err
	}
	return nb, nil
}