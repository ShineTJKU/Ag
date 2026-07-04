package ota

import "time"

// FirmwareRelease represents an OTA firmware release package.
type FirmwareRelease struct {
	ID                 int64      `json:"id"`
	ReleaseID          string     `json:"release_id"`
	Version            string     `json:"version"`
	Publisher          string     `json:"publisher"`
	TargetModel        string     `json:"target_model"`
	TargetVehicle      *string    `json:"target_vehicle,omitempty"`
	MinUpgradeVersion  *string    `json:"min_upgrade_version,omitempty"`
	PackageName        string     `json:"package_name"`
	OriginalFileName   string     `json:"original_file_name"`
	PackageSize        int64      `json:"package_size"`
	PackageHash        string     `json:"package_hash"`
	ManifestHash       string     `json:"manifest_hash"`
	MerkleRoot         string     `json:"merkle_root"`
	ChunkSize          int        `json:"chunk_size"`
	ChunkCount         int        `json:"chunk_count"`
	StorageBackend     string     `json:"storage_backend"`
	StorageBucket      string     `json:"storage_bucket"`
	PackageStorageKey  string     `json:"package_storage_key"`
	ManifestStorageKey string     `json:"manifest_storage_key"`
	ChecksumStorageKey string     `json:"checksum_storage_key"`
	Status             string     `json:"status"`
	ValidFrom          *time.Time `json:"valid_from,omitempty"`
	ValidUntil         *time.Time `json:"valid_until,omitempty"`
	CreatedBy          *int64     `json:"created_by,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	PublishedAt        *time.Time `json:"published_at,omitempty"`
	RevokedAt          *time.Time `json:"revoked_at,omitempty"`
	RevocationReason   *string    `json:"revocation_reason,omitempty"`
}

// FirmwareChunk represents a single chunk of an OTA firmware release.
type FirmwareChunk struct {
	ID         int64     `json:"id"`
	ReleaseID  string    `json:"release_id"`
	ChunkIndex int       `json:"chunk_index"`
	ChunkSize  int       `json:"chunk_size"`
	ChunkHash  string    `json:"chunk_hash"`
	StorageKey string    `json:"storage_key"`
	CreatedAt  time.Time `json:"created_at"`
}

// OtaEncryptionMetadata stores encryption parameters for an OTA release.
type OtaEncryptionMetadata struct {
	ID                     int64     `json:"id"`
	ReleaseID              string    `json:"release_id"`
	KeyID                  string    `json:"key_id"`
	Algorithm              string    `json:"algorithm"`
	EncryptionMode         string    `json:"encryption_mode"`
	EncryptionScope        string    `json:"encryption_scope"`
	IVHex                  string    `json:"iv_hex"`
	AuthTagHex             string    `json:"auth_tag_hex"`
	PlaintextPackageSHA256 string    `json:"plaintext_package_sha256"`
	EncryptedPackageSHA256 string    `json:"encrypted_package_sha256"`
	KeyGrantRequired       bool      `json:"key_grant_required"`
	CreatedAt              time.Time `json:"created_at"`
}

// OtaKeyGrant records a key grant issued for a specific vehicle/gateway.
type OtaKeyGrant struct {
	ID                int64      `json:"id"`
	KeyGrantID        string     `json:"key_grant_id"`
	ReleaseID         string     `json:"release_id"`
	ScopeType         string     `json:"scope_type"`
	ScopeValue        *string    `json:"scope_value,omitempty"`
	CampaignID        *string    `json:"campaign_id,omitempty"`
	VehicleID         string     `json:"vehicle_id"`
	GatewayID         string     `json:"gateway_id"`
	RuntimeInstanceID *string    `json:"runtime_instance_id,omitempty"`
	KeyID             string     `json:"key_id"`
	WrappedDataKeyB64 string     `json:"wrapped_data_key_b64"`
	KeyWrapAlgorithm  string     `json:"key_wrap_algorithm"`
	WrapNonceB64      string     `json:"wrap_nonce_b64"`
	WrapAuthTagB64    string     `json:"wrap_auth_tag_b64"`
	ExpiresAt         time.Time  `json:"expires_at"`
	Revoked           bool       `json:"revoked"`
	IssuedAt          time.Time  `json:"issued_at"`
	UsedAt            *time.Time `json:"used_at,omitempty"`
	Status            string     `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
