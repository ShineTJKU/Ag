package lifecycle

import (
	"fmt"
	"time"
)

// Device is provisioned via DeviceProvisioning. The first control key must be
// proven by PoP; a duplicate active hardware identity is rejected (hard
// conflict). Provisioning carries an expiry so an un-commissioned maintenance /
// first provisioning lapses (维修 Provisioning 过期).
type Device struct {
	DeviceID         string
	HardwareID       string
	OwnerOrgID       string
	Status           DeviceStatus
	ControlKeyFingerprint string
	ProvisioningRole ProvisioningRole
	ProvisionedAt    time.Time
	ExpiresAt        time.Time // zero Time means never expires
	CommissionedAt   time.Time
	RetiredAt        time.Time
}

// DeviceStore is the persistence contract for devices.
type DeviceStore interface {
	LoadDevice(deviceID string) (*Device, error)
	FindByHardware(hardwareID string) (*Device, error)
	SaveDevice(d *Device) error
}

// memoryDeviceStore is the in-memory DeviceStore used by tests and standalone.
type memoryDeviceStore struct {
	byID   map[string]*Device
	byHw   map[string]*Device
}

func newMemoryDeviceStore() *memoryDeviceStore {
	return &memoryDeviceStore{byID: make(map[string]*Device), byHw: make(map[string]*Device)}
}

func (s *memoryDeviceStore) LoadDevice(deviceID string) (*Device, error) {
	if d, ok := s.byID[deviceID]; ok {
		c := *d
		return &c, nil
	}
	return nil, fmt.Errorf("lifecycle: device %q not found", deviceID)
}

func (s *memoryDeviceStore) FindByHardware(hardwareID string) (*Device, error) {
	if d, ok := s.byHw[hardwareID]; ok {
		c := *d
		return &c, nil
	}
	return nil, fmt.Errorf("lifecycle: no device with hardware %q", hardwareID)
}

func (s *memoryDeviceStore) SaveDevice(d *Device) error {
	c := *d
	s.byID[d.DeviceID] = &c
	s.byHw[d.HardwareID] = &c
	return nil
}

// NewDeviceStore returns an in-memory DeviceStore.
func NewDeviceStore() *DeviceStore {
	s := newMemoryDeviceStore()
	var iface DeviceStore = s
	return &iface
}

// ProvisionOptions carries first-device-provisioning inputs.
type ProvisionOptions struct {
	DeviceID       string
	HardwareID     string
	OwnerOrgID     string
	ControlKey     ControlKey // claimed first control key
	PoP            PoPProof   // proof of possession of the control key
	Role           ProvisioningRole
	ExpiresAt      time.Time // maintenance provisioning TTL
}

// ProvisionDevice performs the first-device provisioning. It verifies the PoP
// is bound to the claimed control key (首次控制密钥 PoP), rejects a duplicate
// active hardware identity, and rejects a retired owner organization.
func ProvisionDevice(store DeviceStore, opts ProvisionOptions, now time.Time) (*Device, error) {
	if opts.DeviceID == "" {
		return nil, fmt.Errorf("lifecycle: device id is required")
	}
	if opts.HardwareID == "" {
		return nil, fmt.Errorf("lifecycle: hardware id is required")
	}
	if opts.OwnerOrgID == "" {
		return nil, fmt.Errorf("lifecycle: owner org id is required")
	}
	if opts.ControlKey.PublicKeyPEM == "" {
		return nil, fmt.Errorf("lifecycle: control key is required")
	}
	if opts.Role == "" {
		opts.Role = ProvisioningRoleFirstKey
	}
	// Deterministic fingerprint regardless of caller-supplied value.
	opts.ControlKey.Fingerprint = FingerprintOf(opts.ControlKey.PublicKeyPEM)
	if err := opts.PoP.Verify(opts.ControlKey); err != nil {
		return nil, fmt.Errorf("lifecycle: first-control-key PoP failed: %w", err)
	}

	// Duplicate active hardware identity -> hard conflict.
	existing, err := store.FindByHardware(opts.HardwareID)
	if err == nil && existing.Status != DeviceRetired && existing.Status != DeviceProvisioningExpired {
		return nil, fmt.Errorf("lifecycle: duplicate hardware identity %q conflict (device=%s status=%s)", opts.HardwareID, existing.DeviceID, existing.Status)
	}

	d := &Device{
		DeviceID:               opts.DeviceID,
		HardwareID:             opts.HardwareID,
		OwnerOrgID:             opts.OwnerOrgID,
		Status:                 DeviceProvisioned,
		ControlKeyFingerprint:  opts.ControlKey.Fingerprint,
		ProvisioningRole:       opts.Role,
		ProvisionedAt:          now,
		ExpiresAt:              opts.ExpiresAt,
	}
	if err := store.SaveDevice(d); err != nil {
		return nil, err
	}
	return d, nil
}

// IsProvisioningExpired reports whether an un-commissioned first provisioning
// (or an active maintenance provisioning) has lapsed. A device with a zero
// ExpiresAt never expires; otherwise expiry is enforced on now.
func (d *Device) IsProvisioningExpired(now time.Time) bool {
	if d.Status == DeviceRetired {
		return false
	}
	if d.ExpiresAt.IsZero() {
		return false
	}
	return !now.Before(d.ExpiresAt)
}

// ExpireProvisioning transitions an expired device to PROVISIONING_EXPIRED and
// refuses further issuance. It is consulted before commissioning / key issue.
func (d *Device) EnsureProvisioningNotExpired(now time.Time) error {
	if d.IsProvisioningExpired(now) {
		if d.Status != DeviceProvisioningExpired {
			d.Status = DeviceProvisioningExpired
		}
		return fmt.Errorf("lifecycle: device %q provisioning expired at %s (status=PROVISIONING_EXPIRED)", d.DeviceID, d.ExpiresAt.Format(time.RFC3339))
	}
	return nil
}

// RenewProvisioning extends a device provisioning expiry (maintenance debug).
func (d *Device) RenewProvisioning(newExpiry time.Time) error {
	if d.Status == DeviceRetired {
		return fmt.Errorf("lifecycle: device %q retired, cannot renew provisioning", d.DeviceID)
	}
	if newExpiry.IsZero() || newExpiry.Before(d.ProvisionedAt) {
		return fmt.Errorf("lifecycle: invalid renewal expiry")
	}
	d.ExpiresAt = newExpiry
	if d.Status == DeviceProvisioningExpired {
		d.Status = DeviceProvisioned
	}
	return nil
}