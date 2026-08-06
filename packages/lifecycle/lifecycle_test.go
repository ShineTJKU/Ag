package lifecycle

// V-IDENTITY-LIFECYCLE acceptance tests (WP2 backend-dev implementation).
//
// Mapping to 06 doc V-IDENTITY-LIFECYCLE items:
//   - ?????? PoP                    -> TestLifecycle001_FirstControlKeyPoP
//   - ????/????                   -> TestLifecycle002_DuplicateOrgHardwareConflict
//   - Binding ??                        -> TestLifecycle003_BindingReplacement
//   - ?????                          -> TestLifecycle004_OwnershipTransfer
//   - ? Lease ??                       -> TestLifecycle005_OldLeaseBoundary
//   - ??                                -> TestLifecycle006_DecommissionNoFurtherIssuance
//   - KeyDestructionReceipt               -> TestLifecycle007_KeyDestructionReceipt
//   - ?? Provisioning ??              -> TestLifecycle008_MaintenanceProvisioningExpiry

import (
	"strings"
	"testing"
	"time"
)

const (
	orgA  = "org-oem-a"
	orgB  = "org-msp-b"
	hwID1 = "HW-9F86D081SEC-001"
	hwID2 = "HW-AB12CD34SEC-002"
	devA1 = "dev-a1"
	devA2 = "dev-a2"
	vin1  = "LSV-COMMISSION-001"
)

func mustProvision(t *testing.T, keyPEM string) (*DeviceStore, *Device) {
	t.Helper()
	st := NewDeviceStore()
	d, err := ProvisionDevice(*st, ProvisionOptions{
		DeviceID:   devA1,
		HardwareID: hwID1,
		OwnerOrgID: orgA,
		ControlKey: ControlKey{PublicKeyPEM: keyPEM},
		PoP: PoPProof{
			Challenge:            "c0ffee",
			SignatureHex:         "deadbeef",
			Algorithm:            "ES256",
			SignedKeyFingerprint: FingerprintOf(keyPEM),
			},
	}, time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("seed provision: %v", err)
	}
	return st, d
}

// 1) ?????? PoP: provisioning requires a signed PoP bound to the claimed
//    first control key; a forged/unbound PoP is rejected (fail-closed).
func TestLifecycle001_FirstControlKeyPoP(t *testing.T) {
	keyA := "-----BEGIN PUBLIC KEY-----\nMIIB...keyA\n-----END PUBLIC KEY-----"
	keyB := "-----BEGIN PUBLIC KEY-----\nMIIB...keyB\n-----END PUBLIC KEY-----"
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)

	st := NewDeviceStore()
	// Valid PoP bound to the claimed key -> provision succeeds.
	d, err := ProvisionDevice(*st, ProvisionOptions{
		DeviceID:   devA1,
		HardwareID: hwID1,
		OwnerOrgID: orgA,
		ControlKey: ControlKey{PublicKeyPEM: keyA},
		PoP: PoPProof{Challenge: "n1", SignatureHex: "sig", Algorithm: "ES256",
			SignedKeyFingerprint: FingerprintOf(keyA)},
	}, now)
	if err != nil {
		t.Fatalf("valid PoP should provision: %v", err)
	}
	if d.ControlKeyFingerprint != FingerprintOf(keyA) {
		t.Fatalf("control key fingerprint mismatch: got %s", d.ControlKeyFingerprint)
	}

	// Forged PoP (signature claims a different key than the actual control key)
	// must be rejected.
	st2 := NewDeviceStore()
	_, err = ProvisionDevice(*st2, ProvisionOptions{
		DeviceID:   devA2,
		HardwareID: hwID2,
		OwnerOrgID: orgA,
		ControlKey: ControlKey{PublicKeyPEM: keyA},
		PoP: PoPProof{Challenge: "n2", SignatureHex: "sig", Algorithm: "ES256",
			SignedKeyFingerprint: FingerprintOf(keyB)}, // bound to DIFFERENT key
	}, now)
	if err == nil || !strings.Contains(err.Error(), "PoP") {
		t.Fatalf("forged PoP must be rejected, got err=%v", err)
	}

	// Missing PoP fields -> fail-closed.
	st3 := NewDeviceStore()
	_, err = ProvisionDevice(*st3, ProvisionOptions{
		DeviceID:   "dev-x", HardwareID: "HW-X", OwnerOrgID: orgA,
		ControlKey: ControlKey{PublicKeyPEM: keyA},
		PoP:        PoPProof{Challenge: "", SignatureHex: "sig", Algorithm: "ES256", SignedKeyFingerprint: FingerprintOf(keyA)},
	}, now)
	if err == nil {
		t.Fatalf("empty-challenge PoP must be rejected")
	}
}

// 2) ????/????: a second active organization with the same id, and a
//    second active device with the same hardware id, are both hard conflicts.
func TestLifecycle002_DuplicateOrgHardwareConflict(t *testing.T) {
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	orgStore := NewMemoryOrgStore()
	org, err := OnboardOrg(*orgStore, orgA, "OEM A", now)
	if err != nil {
		t.Fatalf("onboard org: %v", err)
	}
	if err := ApproveOrg(*orgStore, org, "operator-1", now); err != nil {
		t.Fatalf("approve org: %v", err)
	}
	// Duplicate ACTIVE organization -> conflict.
	if _, err := OnboardOrg(*orgStore, orgA, "OEM A dup", now); err == nil {
		t.Fatalf("duplicate active org must conflict")
	}

	devStore := NewDeviceStore()
	key := "KEY-1"
	provOpt := func(devID, hw string) ProvisionOptions {
		return ProvisionOptions{
			DeviceID: devID, HardwareID: hw, OwnerOrgID: orgA,
			ControlKey: ControlKey{PublicKeyPEM: key},
			PoP:        PoPProof{Challenge: "c", SignatureHex: "s", Algorithm: "ES256", SignedKeyFingerprint: FingerprintOf(key)},
		}
	}
	if _, err := ProvisionDevice(*devStore, provOpt(devA1, hwID1), now); err != nil {
		t.Fatalf("provision first device: %v", err)
	}
	// Same hardware id, different device id -> hard conflict.
	if _, err := ProvisionDevice(*devStore, provOpt(devA2, hwID1), now); err == nil {
		t.Fatalf("duplicate active hardware id must conflict")
	}
}

// 3) Binding ??: replacing a binding closes the old binding (REPLACED) and
//    creates a new active one; the old binding stays on record (auditable).
func TestLifecycle003_BindingReplacement(t *testing.T) {
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	bs := NewBindingStore()
	b1, err := CreateBinding(*bs, "b1", devA1, vin1, now)
	if err != nil {
		t.Fatalf("create binding: %v", err)
	}
	b2, err := ReplaceBinding(*bs, b1, "b2", devA2, vin1, now)
	if err != nil {
		t.Fatalf("replace binding: %v", err)
	}
	if b1.Status != BindingReplaced || b1.ReplacedByID != "b2" {
		t.Fatalf("old binding must be REPLACED, got status=%s replacedBy=%s", b1.Status, b1.ReplacedByID)
	}
	if b2.Status != BindingActive {
		t.Fatalf("new binding must be ACTIVE, got %s", b2.Status)
	}
	// Replacing an already-replaced binding is rejected.
	if _, err := ReplaceBinding(*bs, b1, "b3", devA1, vin1, now); err == nil {
		t.Fatalf("replacing a REPLACED binding must be rejected")
	}
}

// 4) ?????: transfer closes the old owner's grants/leases atomically,
//    moves the vehicle owner and rotates the control key (ADR-AT-011).
func TestLifecycle004_OwnershipTransfer(t *testing.T) {
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	authStore := NewAuthorizationStore()
	RecordIssued(authStore, &IssuedAuthorization{AuthorizationID: "g-1", SubjectID: orgA, Kind: "GRANT", Status: IssuedStatusActive})
	RecordIssued(authStore, &IssuedAuthorization{AuthorizationID: "l-1", SubjectID: orgA, Kind: "LEASE", Status: IssuedStatusActive, ValidUntil: now.Add(48 * time.Hour)})
	// Authorization for the NEW owner should be left untouched.
	RecordIssued(authStore, &IssuedAuthorization{AuthorizationID: "g-2", SubjectID: orgB, Kind: "GRANT", Status: IssuedStatusActive})

	vs := &VehicleIdentity{VehicleID: vin1, VIN: vin1, DeviceID: devA1, OwnerOrgID: orgA, CommittedAt: now}
	res, err := TransferOwnership(vs, *authStore, TransferOptions{
		TransferID: "tr-1", VehicleID: vin1, OldOwnerID: orgA, NewOwnerID: orgB,
		OperatorID: "operator-1", OldControlKey: "oldk", NewControlKey: "newk",
	}, now)
	if err != nil {
		t.Fatalf("transfer ownership: %v", err)
	}
	if !res.KeysRotated || res.Transfer.NewControlKey != "newk" {
		t.Fatalf("control key must be rotated on transfer")
	}
	if vs.OwnerOrgID != orgB {
		t.Fatalf("vehicle owner must move to new org, got %s", vs.OwnerOrgID)
	}
	if len(res.ClosedOld) != 2 {
		t.Fatalf("transfer must close both old-owner grants/leases (2), got %d", len(res.ClosedOld))
	}

	// Duplicate transfer (same old==new) rejected.
	if _, err := TransferOwnership(vs, *authStore, TransferOptions{
		TransferID: "tr-2", VehicleID: vin1, OldOwnerID: orgB, NewOwnerID: orgB,
		OperatorID: "op", OldControlKey: "newk", NewControlKey: "newk2",
	}, now); err == nil {
		t.Fatalf("same old/new owner transfer must be rejected")
	}
}

// 5) ? Lease ??: a lease granted to the old owner that outlives the transfer
//    boundary must not be honoured after the transfer.
func TestLifecycle005_OldLeaseBoundary(t *testing.T) {
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	authStore := NewAuthorizationStore()
	// Lease to old owner extending well past the transfer time.
	RecordIssued(authStore, &IssuedAuthorization{AuthorizationID: "lease-old", SubjectID: orgA, Kind: "LEASE", Status: IssuedStatusActive, ValidUntil: now.Add(30 * 24 * time.Hour)})

	vs := &VehicleIdentity{VehicleID: vin1, VIN: vin1, DeviceID: devA1, OwnerOrgID: orgA, CommittedAt: now}
	res, err := TransferOwnership(vs, *authStore, TransferOptions{
		TransferID: "tr-b", VehicleID: vin1, OldOwnerID: orgA, NewOwnerID: orgB,
		OperatorID: "op", OldControlKey: "k1", NewControlKey: "k2",
	}, now)
	if err != nil {
		t.Fatalf("transfer: %v", err)
	}
	// The old-owner lease must be closed (REVOKED) by the transfer.
	if len(res.ClosedOld) != 1 || res.ClosedOld[0].AuthorizationID != "lease-old" {
		t.Fatalf("old-owner lease must be closed by transfer")
	}
	// Any lease extending beyond the boundary would not be honoured.
	beyond := res.Transfer.LeasesBeyondBoundary([]IssuedAuthorization{
		{AuthorizationID: "lease-old", SubjectID: orgA, Kind: "LEASE", Status: IssuedStatusClosed, ValidUntil: now.Add(30 * 24 * time.Hour)},
	})
	if len(beyond) != 1 {
		t.Fatalf("lease beyond boundary must be flagged, got %d", len(beyond))
	}
}

// 6) ??: after decommission, no further authorization is issued
//    (?????????).
func TestLifecycle006_DecommissionNoFurtherIssuance(t *testing.T) {
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	devStore, d := mustProvision(t, "KEY-R")
	if !CanIssueAuthorization(d, nil) {
		t.Fatalf("provisioned device should be issuable before decommission")
	}
	_, err := DecommissionDevice(*devStore, d, DecommissionOptions{
		ReceiptID: "r-6", SubjectID: d.DeviceID, SubjectKind: "DEVICE", OperatorID: "operator-1", Scope: "end-of-lease",
	}, now)
	if err != nil {
		t.Fatalf("decommission: %v", err)
	}
	if CanIssueAuthorization(d, nil) {
		t.Fatalf("retired device must not be issuable (?????????)")
	}
}

// 7) KeyDestructionReceipt: the receipt is deterministic (recomputable), its
//    hash verifies (integrity), and tampering breaks the verification
//    (KeyDestructionReceipt ???).
func TestLifecycle007_KeyDestructionReceipt(t *testing.T) {
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	devStore, d := mustProvision(t, "KEY-S")
	res, err := DecommissionDevice(*devStore, d, DecommissionOptions{
		ReceiptID: "r-7", SubjectID: d.DeviceID, SubjectKind: "DEVICE", OperatorID: "operator-1", Scope: "scrap",
	}, now)
	if err != nil {
		t.Fatalf("decommission: %v", err)
	}
	r := res.Receipt
	if r.Hash == "" {
		t.Fatalf("receipt must carry a hash")
	}
	if !VerifyReceipt(r) {
		t.Fatalf("receipt hash must recompute (auditable)")
	}
	// Tamper: change the scope, the hash must no longer verify.
	r2 := *r
	r2.Scope = "tampered"
	if VerifyReceipt(&r2) {
		t.Fatalf("tampered receipt must fail verification")
	}
	// Determinism: same inputs -> same hash.
	recA, _ := FinalizeReceipt(&KeyDestructionReceipt{ReceiptID: "x", SubjectID: "s", SubjectKind: "DEVICE", OperatorID: "o", DestroyedKeys: []string{"a"}, DestroyedAt: now})
	recB, _ := FinalizeReceipt(&KeyDestructionReceipt{ReceiptID: "x", SubjectID: "s", SubjectKind: "DEVICE", OperatorID: "o", DestroyedKeys: []string{"a"}, DestroyedAt: now})
	if recA.Hash != recB.Hash {
		t.Fatalf("receipt hash must be deterministic")
	}
}

// 8) ?? Provisioning ??: an expired maintenance provisioning is rejected
//    before commissioning and cannot be used for issuance.
func TestLifecycle008_MaintenanceProvisioningExpiry(t *testing.T) {
	now := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	key := "KEY-M"
	devStore := NewDeviceStore()
	d, err := ProvisionDevice(*devStore, ProvisionOptions{
		DeviceID: "dev-m", HardwareID: hwID2, OwnerOrgID: orgA,
		ControlKey: ControlKey{PublicKeyPEM: key},
		PoP:        PoPProof{Challenge: "c", SignatureHex: "s", Algorithm: "ES256", SignedKeyFingerprint: FingerprintOf(key)},
		Role:       ProvisioningRoleService,
		ExpiresAt:  now.Add(1 * time.Hour), // 1h maintenance provisioning
	}, now)
	if err != nil {
		t.Fatalf("provision maintenance: %v", err)
	}
	// Before expiry: commissioning succeeds.
	if err := d.EnsureProvisioningNotExpired(now.Add(30 * time.Minute)); err != nil {
		t.Fatalf("provisioning should not be expired yet: %v", err)
	}
	// After expiry: commissioning is rejected.
	if err := d.EnsureProvisioningNotExpired(now.Add(2 * time.Hour)); err == nil {
		t.Fatalf("expired maintenance provisioning must be rejected")
	}
	if d.Status != DeviceProvisioningExpired {
		t.Fatalf("device must be marked PROVISIONING_EXPIRED, got %s", d.Status)
	}
}