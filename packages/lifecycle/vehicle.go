package lifecycle

import (
	"fmt"
	"time"
)

// VehicleIdentity is created by VehicleCommissioning: a provisioned device is
// bound to a vehicle identity (VIN) under a commissioning organization.
type VehicleIdentity struct {
	VehicleID      string
	VIN            string
	DeviceID       string
	OwnerOrgID     string // commissioning organization / owner
	CommittedAt    time.Time
	RetiredAt      time.Time
	Decommissioned bool
}

// VehicleStore is the persistence contract for vehicle identities.
type VehicleStore interface {
	LoadVehicle(vehicleID string) (*VehicleIdentity, error)
	SaveVehicle(v *VehicleIdentity) error
}

// memoryVehicleStore is an in-memory VehicleStore for tests / standalone use.
type memoryVehicleStore struct {
	items map[string]*VehicleIdentity
}

func (s *memoryVehicleStore) LoadVehicle(vehicleID string) (*VehicleIdentity, error) {
	if v, ok := s.items[vehicleID]; ok {
		c := *v
		return &c, nil
	}
	return nil, fmt.Errorf("lifecycle: vehicle %q not found", vehicleID)
}

func (s *memoryVehicleStore) SaveVehicle(v *VehicleIdentity) error {
	c := *v
	s.items[v.VehicleID] = &c
	return nil
}

// NewVehicleStore returns an in-memory VehicleStore.
func NewVehicleStore() *VehicleStore {
	s := &memoryVehicleStore{items: make(map[string]*VehicleIdentity)}
	var iface VehicleStore = s
	return &iface
}

// VehicleCommissionOptions are the inputs for commissioning.
type VehicleCommissionOptions struct {
	VehicleID          string
	VIN                string
	CommissioningOrgID string
}

// CommissionVehicle binds a provisioned device to a vehicle identity, moving the
// device to COMMITTED. It enforces that the provisioning is not expired and the
// device is not already committed / retired.
func CommissionVehicle(deviceStore DeviceStore, vehicleStore VehicleStore, d *Device, opts VehicleCommissionOptions, now time.Time) (*VehicleIdentity, error) {
	if opts.VehicleID == "" || opts.VIN == "" {
		return nil, fmt.Errorf("lifecycle: vehicle id and VIN are required")
	}
	if opts.CommissioningOrgID == "" {
		return nil, fmt.Errorf("lifecycle: commissioning org id is required")
	}
	if err := d.EnsureProvisioningNotExpired(now); err != nil {
		return nil, err
	}
	if d.Status == DeviceCommitted {
		return nil, fmt.Errorf("lifecycle: device %q already committed", d.DeviceID)
	}
	if d.Status == DeviceRetired {
		return nil, fmt.Errorf("lifecycle: device %q retired, cannot commission", d.DeviceID)
	}
	if existing, err := vehicleStore.LoadVehicle(opts.VehicleID); err == nil && existing.VehicleID == opts.VehicleID && !existing.Decommissioned {
		return nil, fmt.Errorf("lifecycle: vehicle %q already commissioned", opts.VehicleID)
	}

	d.Status = DeviceCommitted
	d.CommissionedAt = now
	if err := deviceStore.SaveDevice(d); err != nil {
		return nil, err
	}

	v := &VehicleIdentity{
		VehicleID:   opts.VehicleID,
		VIN:         opts.VIN,
		DeviceID:    d.DeviceID,
		OwnerOrgID:  opts.CommissioningOrgID,
		CommittedAt: now,
	}
	if err := vehicleStore.SaveVehicle(v); err != nil {
		return nil, err
	}
	return v, nil
}

// ReadyForIssuance reports whether a commissioned vehicle identity is able to
// have authorizations issued (i.e. it is not decommissioned/retired).
func (v *VehicleIdentity) ReadyForIssuance() bool {
	return !v.Decommissioned && v.RetiredAt.IsZero()
}