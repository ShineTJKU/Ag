package otaupgrade

import (
	"fmt"
	"sort"
	"strings"
)

// ===========================================================================
// Release and ReleaseCryptoCommitment (V2.4 §18.1/§18.4)
// ===========================================================================

// SoftwareRelease is a supplier-signed firmware release. It is the identity
// anchor of the OTA flow and does NOT carry any secret (V2.4 §18.4 RC-03:
// content_key_id_hash is only a commitment, never reversible to the CEK).
type SoftwareRelease struct {
	ReleaseID         string // 0x64
	SupplierBinding   string // 0x64 build-service binding that published
	Version           string
	FirmwareIDs       []string // ECU components in this release (sorted)
	ManifestHash      string   // 0x64 ; RC-01 immutable once signed
	PlainSHA256       string   // 0x64 plaintext package digest
	EncryptedSHA256   string   // 0x64 ciphertext digest
	ChunkMerkleRoot   string   // 0x64
	ContentKeyIDHash  string   // 0x64 commitment (NOT the key itself)
	ContentKeyVersion uint32
	ContentAlgorithm  string       // "AES_256_GCM"
	EncryptScope      EncryptScope // PACKAGE (CURRENT) | CHUNK (TARGET)
	Status            string       // ACTIVE|SUSPENDED|REVOKED|SUPERSEDED
}

// ReleaseIDOf derives the stable release identity for a release payload.
func ReleaseIDOf(supplierBinding, version string, firmwareIDs []string, manifestHash string) string {
	fw := append([]string(nil), firmwareIDs...)
	sort.Strings(fw)
	return stableHash("RELEASE", supplierBinding, version, strings.Join(fw, ","), manifestHash)
}

// VerifyManifestBinding enforces RC-01: the manifest hash embedded in the
// release must be non-empty, exactly 0x+64 hex, and equal to the caller's
// claimed manifest hash. Returns a clear error otherwise (fail-closed).
func (r *SoftwareRelease) VerifyManifestBinding(manifestHash string) error {
	if r == nil {
		return fmt.Errorf("otaupgrade: release is nil")
	}
	if !isIndex(r.ManifestHash) {
		return fmt.Errorf("otaupgrade: release manifest_hash missing or malformed")
	}
	if !isIndex(manifestHash) {
		return fmt.Errorf("otaupgrade: claimed manifest hash missing or malformed")
	}
	if !strings.EqualFold(r.ManifestHash, manifestHash) {
		return fmt.Errorf("otaupgrade: manifest hash mismatch between release and artifact")
	}
	return nil
}

// ReleaseCryptoCommitment is the chain-bound cryptographic commitment to a
// release. It holds only hashes/commitments, never secrets (V2.4 §18.4).
type ReleaseCryptoCommitment struct {
	ReleaseID         string // 0x64
	ManifestHash      string // 0x64 ; RC-01 immutable
	PlainSHA256       string
	EncryptedSHA256   string
	ChunkMerkleRoot   string
	ContentKeyIDHash  string // commitment only ; RC-03
	ContentKeyVersion uint32
	ContentAlgorithm  string // "AES_256_GCM"
	EncryptScope      EncryptScope
	KeyDerivation     string // PACKAGE_DIRECT | CHUNK_HKDF
	CreatedBlock      uint64
	Status            string // ACTIVE|SUSPENDED|REVOKED|SUPERSEDED
	CommitmentHash    string // 0x64 deterministic
}

// Commit finalizes a ReleaseCryptoCommitment with a deterministic hash.
func (c *ReleaseCryptoCommitment) Commit() error {
	if c == nil {
		return fmt.Errorf("otaupgrade: commitment nil")
	}
	if c.ReleaseID == "" || !strings.HasPrefix(c.ReleaseID, "0x") {
		return fmt.Errorf("otaupgrade: commitment release_id required")
	}
	if c.ContentAlgorithm == "" {
		return fmt.Errorf("otaupgrade: commitment content_algorithm required")
	}
	c.CommitmentHash = stableHash(
		"RELEASECRYPTO", c.ReleaseID, c.ManifestHash, c.PlainSHA256,
		c.EncryptedSHA256, c.ChunkMerkleRoot, c.ContentKeyIDHash,
		itoa(uint64(c.ContentKeyVersion)), string(c.EncryptScope), c.KeyDerivation,
		itoa(c.CreatedBlock), c.Status,
	)
	return nil
}

// Verify recomputes and cross-checks the commitment hash (independent
// re-derivation for an auditor).
func (c *ReleaseCryptoCommitment) Verify() (bool, error) {
	if c == nil || c.CommitmentHash == "" {
		return false, fmt.Errorf("otaupgrade: commitment hash empty")
	}
	got := *c
	got.CommitmentHash = ""
	if err := got.Commit(); err != nil {
		return false, err
	}
	return got.CommitmentHash == c.CommitmentHash, nil
}

// ===========================================================================
// UpgradeCampaignAuthorization (V2.4 §18.2)
// ===========================================================================

// UpgradeCampaign describes an OEM-authored, approved upgrade campaign over a
// vehicle+ECU scope, driving permit issuance under a governing trust decision.
type UpgradeCampaign struct {
	CampaignID         string // 0x64
	ReleaseID          string // 0x64
	OEMOrganization    string // 0x64
	CampaignService    string // 0x64 binding
	OtaAuthorizeEpoch  uint64
	VehicleScopeRoot   string // 0x64
	TargetEcuScope     string // 0x64
	CompatPolicyHash   string // 0x64
	RolloutPolicyHash  string // 0x64
	RollbackPolicyHash string // 0x64
	RiskLevel          uint8
	ValidUntil         uint64
	Status             CampaignStatus
}

// PauseCampaign transitions an active/approved campaign to PAUSED.
func (c *UpgradeCampaign) PauseCampaign() error {
	switch c.Status {
	case CampaignApproved, CampaignActive:
		c.Status = CampaignPaused
		return nil
	default:
		return fmt.Errorf("otaupgrade: cannot pause campaign in status %s", c.Status)
	}
}

// ResumeCampaign transitions a paused campaign back to ACTIVE.
func (c *UpgradeCampaign) ResumeCampaign() error {
	if c.Status != CampaignPaused {
		return fmt.Errorf("otaupgrade: cannot resume campaign in status %s", c.Status)
	}
	c.Status = CampaignActive
	return nil
}

// CampaignCoversVehicle reports whether the campaign's vehicle scope covers
// the given vehicle_id by structural O(1) comparison of scope roots. In the
// deterministic library the scope root equality is the authoritative check; a
// richer membership check belongs to the caller holding the scope set.
func (c *UpgradeCampaign) CampaignCoversVehicle(vehicleID string) bool {
	if c == nil {
		return false
	}
	if c.VehicleScopeRoot == "" {
		return false
	}
	// A single-vehicle campaign may embed the exact vehicle id as its root.
	return strings.EqualFold(c.VehicleScopeRoot, vehicleID)
}

// isIndex reports whether s looks like a 0x-prefixed 64-hex index (0x+64).
func isIndex(s string) bool {
	if len(s) != 66 || !strings.HasPrefix(s, "0x") {
		return false
	}
	for i := 2; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

func itoa(v uint64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
