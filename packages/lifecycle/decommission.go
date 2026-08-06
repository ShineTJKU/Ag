package lifecycle

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

// DecommissionOptions are the inputs for decommissioning a device/vehicle.
type DecommissionOptions struct {
	ReceiptID   string
	SubjectID   string
	SubjectKind string // "DEVICE" | "VEHICLE" | "ORGANIZATION"
	OperatorID  string
	Scope       string
	DestroyedAt time.Time // zero -> now
}

// DecommissionResult captures the outcome of a decommission.
type DecommissionResult struct {
	Receipt *KeyDestructionReceipt
}

// DecommissionDevice retires a device and produces an auditable, immutable
// KeyDestructionReceipt. After decommission the device is marked so no further
// authorization can be issued (?????????). It returns an error if the
// device is already retired.
func DecommissionDevice(store DeviceStore, d *Device, opts DecommissionOptions, now time.Time) (*DecommissionResult, error) {
	if opts.ReceiptID == "" || opts.SubjectID == "" || opts.SubjectKind == "" || opts.OperatorID == "" {
		return nil, fmt.Errorf("lifecycle: receipt id, subject id/kind, operator id are required")
	}
	if d.Status == DeviceRetired {
		return nil, fmt.Errorf("lifecycle: device %q already decommissioned", d.DeviceID)
	}
	if d.ControlKeyFingerprint == "" {
		return nil, fmt.Errorf("lifecycle: device %q has no control key recorded", d.DeviceID)
	}
	d.Status = DeviceRetired
	d.RetiredAt = now
	if err := store.SaveDevice(d); err != nil {
		return nil, err
	}

	destroyedAt := opts.DestroyedAt
	if destroyedAt.IsZero() {
		destroyedAt = now
	}
	receipt := &KeyDestructionReceipt{
		ReceiptID:     opts.ReceiptID,
		SubjectID:     opts.SubjectID,
		SubjectKind:   opts.SubjectKind,
		OperatorID:    opts.OperatorID,
		DestroyedKeys: []string{d.ControlKeyFingerprint},
		Scope:         opts.Scope,
		DestroyedAt:   destroyedAt,
	}
	r, err := FinalizeReceipt(receipt)
	if err != nil {
		return nil, err
	}
	return &DecommissionResult{Receipt: r}, nil
}

// DecommissionVehicle retires a vehicle identity (and any bound device) and
// produces a KeyDestructionReceipt for the control keys being destroyed.
func DecommissionVehicle(deviceStore DeviceStore, vehicleStore VehicleStore, v *VehicleIdentity, d *Device, opts DecommissionOptions, now time.Time) (*DecommissionResult, error) {
	if v.Decommissioned {
		return nil, fmt.Errorf("lifecycle: vehicle %q already decommissioned", v.VehicleID)
	}
	if d != nil {
		if _, err := DecommissionDevice(deviceStore, d, DecommissionOptions{
			ReceiptID:   opts.ReceiptID,
			SubjectID:   opts.SubjectID,
			SubjectKind: opts.SubjectKind,
			OperatorID:  opts.OperatorID,
			Scope:       opts.Scope,
			DestroyedAt: opts.DestroyedAt,
		}, now); err != nil {
			return nil, err
		}
	}
	v.Decommissioned = true
	v.RetiredAt = now
	if err := vehicleStore.SaveVehicle(v); err != nil {
		return nil, err
	}
	destroyedAt := opts.DestroyedAt
	if destroyedAt.IsZero() {
		destroyedAt = now
	}
	receipt := &KeyDestructionReceipt{
		ReceiptID:     opts.ReceiptID,
		SubjectID:     opts.SubjectID,
		SubjectKind:   opts.SubjectKind,
		OperatorID:    opts.OperatorID,
		DestroyedKeys: sortStrings(dKeys(d)),
		Scope:         opts.Scope,
		DestroyedAt:   destroyedAt,
	}
	r, err := FinalizeReceipt(receipt)
	if err != nil {
		return nil, err
	}
	return &DecommissionResult{Receipt: r}, nil
}

// CanIssueAuthorization reports whether a subject is still able to receive an
// authorization. It is the enforcement of "?????????": a retired device
// or decommissioned vehicle is not issuable.
func CanIssueAuthorization(d *Device, v *VehicleIdentity) bool {
	if d != nil && d.Status == DeviceRetired {
		return false
	}
	if v != nil && v.Decommissioned {
		return false
	}
	if d != nil && d.Status == DeviceProvisioningExpired {
		return false
	}
	return true
}

// FinalizeReceipt computes the deterministic, auditable hash of a key
// destruction receipt, following the canonical envelope discipline
// (H(domain||schema_id||version||algo||len||payload)). The payload is the
// concatenation of the receipt fields in a stable order. FinalizeReceipt is
// idempotent: recomputing on the same receipt yields the same hash.
func FinalizeReceipt(r *KeyDestructionReceipt) (*KeyDestructionReceipt, error) {
	if r.ReceiptID == "" || r.SubjectID == "" || r.SubjectKind == "" || r.OperatorID == "" {
		return nil, fmt.Errorf("lifecycle: cannot finalize receipt with empty required fields")
	}
	keys := sortStrings(append([]string{}, r.DestroyedKeys...))
	payload := strings.Join([]string{
		r.ReceiptID,
		r.SubjectID,
		r.SubjectKind,
		r.OperatorID,
		strings.Join(keys, ","),
		r.Scope,
		r.DestroyedAt.UTC().Format(time.RFC3339),
	}, "\n")
	// Envelope-like domain prefix + deterministic hash (aligns with canonical
	// envelope H(domain||schema_id||version||algo||len||bytes); simplified here
	// with a lifecycle domain tag because the object is not a registered
	// canonical schema).
	preimage := []byte("AEGIS:LIFECYCLE:KEYDESTRUCTION:v1\x00" + payload)
	sum := sha256.Sum256(preimage)
	r.DestroyedKeys = keys
	r.Hash = "0x" + hex.EncodeToString(sum[:])
	return r, nil
}

// VerifyReceipt re-derives the hash and confirms the receipt has not been
// tampered with.
func VerifyReceipt(r *KeyDestructionReceipt) bool {
	if r == nil || r.Hash == "" {
		return false
	}
	copy2 := *r
	rec, err := FinalizeReceipt(&copy2)
	if err != nil {
		return false
	}
	return strings.EqualFold(rec.Hash, r.Hash)
}

func dKeys(d *Device) []string {
	if d == nil {
		return []string{}
	}
	if d.ControlKeyFingerprint == "" {
		return []string{}
	}
	return []string{d.ControlKeyFingerprint}
}

func sortStrings(in []string) []string {
	if len(in) == 0 {
		return in
	}
	out := append([]string{}, in...)
	sort.Strings(out)
	return out
}