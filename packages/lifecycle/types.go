// Package lifecycle implements the AegisTrust V2.4 identity lifecycle
// foundation (WP2): OrganizationOnboarding, DeviceProvisioning (first-control
// key Proof-of-Possession), VehicleCommissioning, Binding replacement,
// OwnershipTransfer (atomic close of legacy grants/leases + key rotation) and
// Decommission producing an auditable KeyDestructionReceipt.
//
// The package is a pure, deterministic state-machine library with no database
// or chain coupling. It is the off-chain authority for lifecycle state, and it
// emits deterministic hashes (via the aegisdrive/canonical envelope) that can
// be anchored on-chain as cross-subject trust evidence.
package lifecycle

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// ===========================================================================
// Status enumerations (V2.4 lifecycle state machines)
// ===========================================================================

// OrgStatus is the OrganizationOnboarding state machine.
type OrgStatus string

const (
	OrgDraft          OrgStatus = "DRAFT"
	OrgPendingApproval OrgStatus = "PENDING_APPROVAL"
	OrgActive         OrgStatus = "ACTIVE"
	OrgSuspended      OrgStatus = "SUSPENDED"
	OrgRetired        OrgStatus = "RETIRED"
)

// DeviceStatus is the DeviceProvisioning lifecycle.
type DeviceStatus string

const (
	DeviceProvisioned          DeviceStatus = "PROVISIONED"    // provisioning done, awaiting commissioning
	DeviceCommitted            DeviceStatus = "COMMITTED"      // bound to a vehicle
	DeviceMaintenance          DeviceStatus = "MAINTENANCE"    // temporary service provisioning active
	DeviceRetired              DeviceStatus = "RETIRED"        // decommissioned, no further issuance
	DeviceProvisioningExpired  DeviceStatus = "PROVISIONING_EXPIRED"
)

// BindingStatus models a device<->vehicle (or org) binding lifecycle.
type BindingStatus string

const (
	BindingActive   BindingStatus = "ACTIVE"
	BindingReplaced BindingStatus = "REPLACED"
	BindingRevoked  BindingStatus = "REVOKED"
)

// ProvisioningRole discriminates a provisioning record (first-key vs
// maintenance/service key).
type ProvisioningRole string

const (
	ProvisioningRoleFirstKey ProvisioningRole = "FIRST_CONTROL_KEY"
	ProvisioningRoleService  ProvisioningRole = "SERVICE"
)

// IssuedAuthorizationStatus mirrors the legacy grant/lease statuses that
// OwnershipTransfer must close atomically.
type IssuedAuthorizationStatus string

const (
	IssuedStatusActive  IssuedAuthorizationStatus = "ACTIVE"
	IssuedStatusClosed  IssuedAuthorizationStatus = "REVOKED"
)

// ===========================================================================
// Received type aliases
// ===========================================================================

// ControlKey is the public part of a device/owner control key. The fingerprint
// is the SHA-256 of the canonical DER SPKI bytes.
type ControlKey struct {
	PublicKeyPEM string
	Fingerprint  string // hex sha256 of public key material
}

// FingerprintOf derives the deterministic control key fingerprint from a PEM.
func FingerprintOf(publicKeyPEM string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(publicKeyPEM)))
	return hex.EncodeToString(sum[:])
}

// PoPProof proves possession of a control key at provisioning time. It carries
// the signed challenge so the device provisioning can verify the first control
// key without a prior shared secret (Proof-of-Possession).
type PoPProof struct {
	Challenge        string // nonce signed by the control key
	SignatureHex     string // signature over challenge, hex
	Algorithm        string // e.g. "ES256", "EdDSA", "RS256"
	SignedKeyFingerprint string // fingerprint of the key that produced the signature
}

// Verify ensures the PoPProof is structurally valid and bound to the claimed
// control key via fingerprint. The actual cryptographic verification of the
// signature is the caller's responsibility (it requires the public key bytes);
// this method enforces the binding invariants (fail-closed): the signature,
// challenge and claimed key must all be present and consistent.
func (p PoPProof) Verify(claimed ControlKey) error {
	if p.Challenge == "" {
		return fmt.Errorf("lifecycle: PoP proof has empty challenge")
	}
	if p.SignatureHex == "" {
		return fmt.Errorf("lifecycle: PoP proof has empty signature")
	}
	if p.Algorithm == "" {
		return fmt.Errorf("lifecycle: PoP proof has empty algorithm")
	}
	if p.SignedKeyFingerprint == "" {
		return fmt.Errorf("lifecycle: PoP proof has empty signed key fingerprint")
	}
	if !strings.EqualFold(p.SignedKeyFingerprint, claimed.Fingerprint) {
		return fmt.Errorf("lifecycle: PoP signed key fingerprint does not match claimed control key")
	}
	return nil
}

// ===========================================================================
// Issued authorization (legacy grant/lease surface)
// ===========================================================================

// IssuedAuthorization represents any previously-issued grant/lease/authorization
// (e.g. digital_key_authorizations) that references the subject. Ownership
// transfer must close all active authorizations revocable by the old owner.
type IssuedAuthorization struct {
	AuthorizationID string
	SubjectID       string // owner/org that the authorization was granted to
	Kind            string // "GRANT" | "LEASE" | "AUTHORIZATION"
	Status          IssuedAuthorizationStatus
	ValidUntil      time.Time // lease boundary; may be zero for grants
}

// ===========================================================================
// Receipts
// ===========================================================================

// KeyDestructionReceipt is the auditable, immutable record produced when a
// device/vehicle is decommissioned and its keys are destroyed. Its Hash is a
// deterministic canonical envelope over the receipt payload so an on-chain
// anchor can vouch for its integrity (KeyDestructionReceipt must be auditable).
type KeyDestructionReceipt struct {
	ReceiptID       string
	SubjectID       string   // device/vehicle/org being decommissioned
	SubjectKind     string   // "DEVICE" | "VEHICLE" | "ORGANIZATION"
	OperatorID      string   // governance operator performing destruction
	DestroyedKeys   []string // sorted control-key fingerprints destroyed
	Scope           string   // reason/scoping note
	DestroyedAt     time.Time
	Hash            string   // canonical envelope hash hex (0x-prefixed)
}

// LegitimacyStatus mirrors the supported statuses in legitimacy-profile.schema.json.
type LegitimacyStatus string

const (
	LegitimacyUnverified LegitimacyStatus = "UNVERIFIED"
	LegitimacyEligible   LegitimacyStatus = "ELIGIBLE"
	LegitimacyConditional LegitimacyStatus = "CONDITIONAL"
	LegitimacySuspended  LegitimacyStatus = "SUSPENDED"
	LegitimacyRevoked    LegitimacyStatus = "REVOKED"
	LegitimacyExpired    LegitimacyStatus = "EXPIRED"
)