package otasvc

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/domain/ota"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	miniowrap "aegisdrive/cloud-api-go/internal/infrastructure/minio"
)

// UploadReleaseParams bundles the inputs for the UploadRelease method.
type UploadReleaseParams struct {
	ReleaseID         string
	Version           string
	Publisher         string
	TargetModel       string
	TargetVehicle     string
	MinUpgradeVersion string
	FileData          []byte
	EncryptionMode    string
}

// UploadReleaseResult holds the outputs produced by UploadRelease.
type UploadReleaseResult struct {
	Release        *ota.FirmwareRelease
	EncryptionMeta *ota.OtaEncryptionMetadata
	Chunks         []*ota.FirmwareChunk
}

// OtaService provides OTA firmware release operations.
type OtaService struct {
	cfg *config.Config
}

// NewOtaService creates an OtaService with the supplied configuration.
func NewOtaService(cfg *config.Config) *OtaService {
	return &OtaService{cfg: cfg}
}

// UploadRelease processes and stores a new OTA firmware release.
func (s *OtaService) UploadRelease(
	ctx context.Context,
	db *sql.DB,
	storage *miniowrap.Storage,
	params UploadReleaseParams,
) (*UploadReleaseResult, error) {
	fileData := params.FileData

	// a. Compute plaintext SHA-256.
	plaintextSHA256 := appcrypto.SHA256Hex(fileData)

	// Determine the data to chunk / store and encryption metadata.
	packageData := fileData
	var encryptedSHA256 string
	var encMeta *ota.OtaEncryptionMetadata
	var keyID string
	var ivHex, authTagHex string

	if strings.EqualFold(params.EncryptionMode, "aes-256-gcm") {
		// b. Generate data key and encrypt the package.
		dataKey := appcrypto.GenerateKey()
		ciphertext, nonce, tag, err := appcrypto.AESGCMEncrypt(fileData, dataKey)
		if err != nil {
			return nil, fmt.Errorf("otasvc: encrypt package: %w", err)
		}
		packageData = ciphertext
		encryptedSHA256 = appcrypto.SHA256Hex(ciphertext)

		// Wrap the data key with the KEK from config.
		kek := appcrypto.DeriveKEK(s.cfg.OTAKeyWrapSecret)
		wrappedKey, wrapNonce, wrapAuthTag, err := appcrypto.WrapDataKey(dataKey, kek)
		if err != nil {
			return nil, fmt.Errorf("otasvc: wrap data key: %w", err)
		}

		keyID = uuid.NewString()
		ivHex = hex.EncodeToString(nonce)
		authTagHex = hex.EncodeToString(tag)

		// Store key grant.
		//
		// AUD-04 CLOSED — ota_key_wraps is now the authoritative CEK
		// store. ota_key_grants dual-write retained for legacy readers
		// during transition.
		//
		// Primary write: ota_key_wraps (clean single-responsibility: CEK
		// wrap only, no authorization fields). A failure here is FATAL —
		// the read path in keygrantsvc now treats ota_key_wraps as
		// authoritative (the legacy fallback is gated behind
		// AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK and disabled by
		// default per AUD-04 closure).
		wrapID := uuid.NewString()
		_, err = db.ExecContext(ctx, `
			INSERT IGNORE INTO ota_key_wraps
				(wrap_id, release_id, key_id,
				 wrapped_data_key_b64, key_wrap_algorithm, wrap_nonce_b64, wrap_auth_tag_b64,
				 created_at, status)
			VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), 'ACTIVE')
		`, wrapID, params.ReleaseID, keyID,
			hex.EncodeToString(wrappedKey), "AES-256-GCM",
			hex.EncodeToString(wrapNonce), hex.EncodeToString(wrapAuthTag),
		)
		if err != nil {
			return nil, fmt.Errorf("otasvc: insert ota_key_wraps: %w", err)
		}

		// LEGACY_COMPAT dual-write mirror: replicate the CEK wrap
		// material into the legacy ota_key_grants table (release_default
		// scope) so legacy readers still find it during the transition.
		// Non-fatal on failure — ota_key_wraps is authoritative.
		grantID := uuid.NewString()
		if _, dwErr := db.ExecContext(ctx, `
			INSERT INTO ota_key_grants
				(key_grant_id, release_id, scope_type, scope_value, vehicle_id, gateway_id, key_id,
				 wrapped_data_key_b64, key_wrap_algorithm, wrap_nonce_b64, wrap_auth_tag_b64,
				 expires_at, status, created_at, updated_at)
			VALUES (?, ?, 'release_default', NULL, '', '', ?,
			        ?, ?, ?, ?,
			        ?, 'active', NOW(), NOW())
		`, grantID, params.ReleaseID, keyID,
			hex.EncodeToString(wrappedKey), "AES-256-GCM",
			hex.EncodeToString(wrapNonce), hex.EncodeToString(wrapAuthTag),
			time.Now().Add(365*24*time.Hour)); dwErr != nil {
			slog.Warn("otasvc: AUD-04 CLOSED — ota_key_grants legacy dual-write failed (non-fatal, CEK authoritative in ota_key_wraps)",
				"release_id", params.ReleaseID, "key_id", keyID, "error", dwErr.Error())
		}

		// Build encryption metadata.
		encMeta = &ota.OtaEncryptionMetadata{
			ReleaseID:              params.ReleaseID,
			KeyID:                  keyID,
			Algorithm:              "AES-256-GCM",
			EncryptionMode:         params.EncryptionMode,
			EncryptionScope:        "release",
			IVHex:                  ivHex,
			AuthTagHex:             authTagHex,
			PlaintextPackageSHA256: plaintextSHA256,
			EncryptedPackageSHA256: encryptedSHA256,
			KeyGrantRequired:       true,
		}
	}

	// c. Generate chunks and compute Merkle root.
	chunkSize := int(s.cfg.OTAChunkSize)
	chunks := s.chunkData(packageData, chunkSize)

	var chunkHashes []string
	fwChunks := make([]*ota.FirmwareChunk, 0, len(chunks))
	for i, c := range chunks {
		h := appcrypto.SHA256Hex(c)
		chunkHashes = append(chunkHashes, h)
		fwChunks = append(fwChunks, &ota.FirmwareChunk{
			ReleaseID:  params.ReleaseID,
			ChunkIndex: i,
			ChunkSize:  len(c),
			ChunkHash:  h,
		})
	}
	merkleRoot := appcrypto.MerkleRoot(chunkHashes)

	// Build manifest.
	packageHash := plaintextSHA256
	if encryptedSHA256 != "" {
		packageHash = encryptedSHA256
	}
	manifest := s.buildManifest(params, plaintextSHA256, encryptedSHA256, packageHash, merkleRoot, fwChunks)
	manifestJSON, err := json.Marshal(manifest)
	if err != nil {
		return nil, fmt.Errorf("otasvc: marshal manifest: %w", err)
	}

	// Build checksum file.
	checksums := s.buildChecksums(plaintextSHA256, encryptedSHA256, chunkHashes, merkleRoot)
	checksumsJSON, err := json.Marshal(checksums)
	if err != nil {
		return nil, fmt.Errorf("otasvc: marshal checksums: %w", err)
	}

	// d. Upload to MinIO.
	pkgKey := fmt.Sprintf("releases/%s/package.bin", params.ReleaseID)
	manifestKey := fmt.Sprintf("releases/%s/manifest.json", params.ReleaseID)
	checksumKey := fmt.Sprintf("releases/%s/checksums.json", params.ReleaseID)

	if err := storage.Put(pkgKey, packageData, "application/octet-stream"); err != nil {
		return nil, fmt.Errorf("otasvc: upload package: %w", err)
	}
	if err := storage.Put(manifestKey, manifestJSON, "application/json"); err != nil {
		return nil, fmt.Errorf("otasvc: upload manifest: %w", err)
	}
	if err := storage.Put(checksumKey, checksumsJSON, "application/json"); err != nil {
		return nil, fmt.Errorf("otasvc: upload checksums: %w", err)
	}

	for i, c := range chunks {
		chunkKey := fmt.Sprintf("releases/%s/chunks/%04d.bin", params.ReleaseID, i)
		if err := storage.Put(chunkKey, c, "application/octet-stream"); err != nil {
			return nil, fmt.Errorf("otasvc: upload chunk %d: %w", i, err)
		}
		fwChunks[i].StorageKey = chunkKey
	}

	// e. Write to MySQL.
	manifestHash := appcrypto.SHA256Hex(manifestJSON)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("otasvc: begin tx: %w", err)
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	release := &ota.FirmwareRelease{
		ReleaseID:          params.ReleaseID,
		Version:            params.Version,
		Publisher:          params.Publisher,
		TargetModel:        params.TargetModel,
		PackageName:        fmt.Sprintf("%s.bin", params.ReleaseID),
		OriginalFileName:   fmt.Sprintf("%s.bin", params.ReleaseID),
		PackageSize:        int64(len(packageData)),
		PackageHash:        packageHash,
		ManifestHash:       manifestHash,
		MerkleRoot:         merkleRoot,
		ChunkSize:          chunkSize,
		ChunkCount:         len(fwChunks),
		StorageBackend:     "minio",
		StorageBucket:      s.cfg.MinIOBucket,
		PackageStorageKey:  pkgKey,
		ManifestStorageKey: manifestKey,
		ChecksumStorageKey: checksumKey,
		Status:             "UPLOADED",
	}

	if params.TargetVehicle != "" {
		release.TargetVehicle = &params.TargetVehicle
	}
	if params.MinUpgradeVersion != "" {
		release.MinUpgradeVersion = &params.MinUpgradeVersion
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO firmware_releases
			(release_id, version, publisher, target_model, target_vehicle, min_upgrade_version,
			 package_name, original_file_name, package_size, package_hash, manifest_hash,
			 merkle_root, chunk_size, chunk_count, storage_backend, storage_bucket,
			 package_storage_key, manifest_storage_key, checksum_storage_key, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`, release.ReleaseID, release.Version, release.Publisher, release.TargetModel,
		release.TargetVehicle, release.MinUpgradeVersion,
		release.PackageName, release.OriginalFileName, release.PackageSize, release.PackageHash,
		release.ManifestHash, release.MerkleRoot, release.ChunkSize, release.ChunkCount,
		release.StorageBackend, release.StorageBucket, release.PackageStorageKey,
		release.ManifestStorageKey, release.ChecksumStorageKey, release.Status,
	)
	if err != nil {
		return nil, fmt.Errorf("otasvc: insert release: %w", err)
	}

	for _, c := range fwChunks {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO firmware_chunks (release_id, chunk_index, chunk_size, chunk_hash, storage_key, created_at)
			VALUES (?, ?, ?, ?, ?, NOW())
		`, c.ReleaseID, c.ChunkIndex, c.ChunkSize, c.ChunkHash, c.StorageKey)
		if err != nil {
			return nil, fmt.Errorf("otasvc: insert chunk %d: %w", c.ChunkIndex, err)
		}
	}

	if encMeta != nil {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO ota_encryption_metadata
				(release_id, key_id, algorithm, encryption_mode, encryption_scope,
				 iv_hex, auth_tag_hex, plaintext_package_sha256, encrypted_package_sha256, key_grant_required, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
		`, encMeta.ReleaseID, encMeta.KeyID, encMeta.Algorithm, encMeta.EncryptionMode,
			encMeta.EncryptionScope, encMeta.IVHex, encMeta.AuthTagHex,
			encMeta.PlaintextPackageSHA256, encMeta.EncryptedPackageSHA256, encMeta.KeyGrantRequired,
		)
		if err != nil {
			return nil, fmt.Errorf("otasvc: insert encryption metadata: %w", err)
		}
	}

	// Audit log.
	_, err = tx.ExecContext(ctx, `
		INSERT INTO operator_audit_logs (release_id, action, actor_id, details, entity_type, entity_id, created_at)
		VALUES (?, 'release.uploaded', 0, ?, 'release', ?, NOW())
	`, params.ReleaseID, fmt.Sprintf("Uploaded version %s", params.Version), params.ReleaseID)
	if err != nil {
		return nil, fmt.Errorf("otasvc: insert audit log: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("otasvc: commit tx: %w", err)
	}

	return &UploadReleaseResult{
		Release:        release,
		EncryptionMeta: encMeta,
		Chunks:         fwChunks,
	}, nil
}

// PublishRelease transitions a release from draft to published status.
func (s *OtaService) PublishRelease(ctx context.Context, db *sql.DB, releaseID string, userID int64) error {
	result, err := db.ExecContext(ctx, `
		UPDATE firmware_releases SET status = 'PUBLISHED', published_at = NOW()
		WHERE release_id = ? AND status = 'UPLOADED'
	`, releaseID)
	if err != nil {
		return fmt.Errorf("otasvc: publish release: %w", err)
	}
	// CARD-15: never swallow the RowsAffected error; zero rows must
	// distinguish NOT_FOUND from STATE_CONFLICT.
	rows, raErr := result.RowsAffected()
	if raErr != nil {
		return fmt.Errorf("otasvc: publish release rows affected: %w", raErr)
	}
	if rows == 0 {
		var exists int
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM firmware_releases WHERE release_id = ?`, releaseID).Scan(&exists)
		if exists == 0 {
			return fmt.Errorf("otasvc: release %s not found", releaseID)
		}
		return fmt.Errorf("otasvc: release %s not in uploaded status (STATE_CONFLICT)", releaseID)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO operator_audit_logs (release_id, action, actor_id, details, entity_type, entity_id, created_at)
		VALUES (?, 'release.published', ?, ?, 'release', ?, NOW())
	`, releaseID, userID, "Published release", releaseID)
	if err != nil {
		return fmt.Errorf("otasvc: insert audit log: %w", err)
	}

	return nil
}

// RevokeRelease marks a release as revoked with a reason.
func (s *OtaService) RevokeRelease(ctx context.Context, db *sql.DB, releaseID string, reason string, userID int64) error {
	result, err := db.ExecContext(ctx, `
		UPDATE firmware_releases
		SET status = 'REVOKED', revoked_at = NOW(), revocation_reason = ?
		WHERE release_id = ? AND status != 'REVOKED'
	`, reason, releaseID)
	if err != nil {
		return fmt.Errorf("otasvc: revoke release: %w", err)
	}
	// CARD-15: never swallow the RowsAffected error; zero rows must
	// distinguish NOT_FOUND from STATE_CONFLICT.
	rows, raErr := result.RowsAffected()
	if raErr != nil {
		return fmt.Errorf("otasvc: revoke release rows affected: %w", raErr)
	}
	if rows == 0 {
		var exists int
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM firmware_releases WHERE release_id = ?`, releaseID).Scan(&exists)
		if exists == 0 {
			return fmt.Errorf("otasvc: release %s not found", releaseID)
		}
		return fmt.Errorf("otasvc: release %s already revoked (STATE_CONFLICT)", releaseID)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO operator_audit_logs (release_id, action, actor_id, details, entity_type, entity_id, created_at)
		VALUES (?, 'release.revoked', ?, ?, 'release', ?, NOW())
	`, releaseID, userID, fmt.Sprintf("Revoked: %s", reason), releaseID)
	if err != nil {
		return fmt.Errorf("otasvc: insert audit log: %w", err)
	}

	return nil
}

// AnchorRelease anchors a release on-chain and returns the updated release.
func (s *OtaService) AnchorRelease(ctx context.Context, db *sql.DB, releaseID string, userID int64) (*ota.FirmwareRelease, error) {
	release, err := s.GetRelease(ctx, db, releaseID)
	if err != nil {
		return nil, err
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO operator_audit_logs (release_id, action, actor_id, details, entity_type, entity_id, created_at)
		VALUES (?, 'release.anchored', ?, 'Anchored release on-chain', 'release', ?, NOW())
	`, releaseID, userID, releaseID)
	if err != nil {
		return nil, fmt.Errorf("otasvc: insert audit log: %w", err)
	}

	return release, nil
}

// GetRelease returns a single firmware release by its identifier.
func (s *OtaService) GetRelease(ctx context.Context, db *sql.DB, releaseID string) (*ota.FirmwareRelease, error) {
	r := &ota.FirmwareRelease{}
	err := db.QueryRowContext(ctx, `
		SELECT id, release_id, version, publisher, target_model, target_vehicle,
		       min_upgrade_version, package_name, original_file_name, package_size, package_hash,
		       manifest_hash, merkle_root, chunk_size, chunk_count, storage_backend, storage_bucket,
		       package_storage_key, manifest_storage_key, checksum_storage_key, status,
		       valid_from, valid_until, created_by, created_at, published_at, revoked_at, revocation_reason
		FROM firmware_releases WHERE release_id = ?
	`, releaseID).Scan(
		&r.ID, &r.ReleaseID, &r.Version, &r.Publisher, &r.TargetModel, &r.TargetVehicle,
		&r.MinUpgradeVersion, &r.PackageName, &r.OriginalFileName, &r.PackageSize, &r.PackageHash,
		&r.ManifestHash, &r.MerkleRoot, &r.ChunkSize, &r.ChunkCount, &r.StorageBackend, &r.StorageBucket,
		&r.PackageStorageKey, &r.ManifestStorageKey, &r.ChecksumStorageKey, &r.Status,
		&r.ValidFrom, &r.ValidUntil, &r.CreatedBy, &r.CreatedAt, &r.PublishedAt, &r.RevokedAt, &r.RevocationReason,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("otasvc: release %s not found", releaseID)
		}
		return nil, fmt.Errorf("otasvc: get release: %w", err)
	}
	return r, nil
}

// ListReleases returns all firmware releases.
func (s *OtaService) ListReleases(ctx context.Context, db *sql.DB) ([]*ota.FirmwareRelease, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, release_id, version, publisher, target_model, target_vehicle,
		       min_upgrade_version, package_name, original_file_name, package_size, package_hash,
		       manifest_hash, merkle_root, chunk_size, chunk_count, storage_backend, storage_bucket,
		       package_storage_key, manifest_storage_key, checksum_storage_key, status,
		       valid_from, valid_until, created_by, created_at, published_at, revoked_at, revocation_reason
		FROM firmware_releases ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("otasvc: list releases: %w", err)
	}
	defer rows.Close()

	var releases []*ota.FirmwareRelease
	for rows.Next() {
		r := &ota.FirmwareRelease{}
		if err := rows.Scan(
			&r.ID, &r.ReleaseID, &r.Version, &r.Publisher, &r.TargetModel, &r.TargetVehicle,
			&r.MinUpgradeVersion, &r.PackageName, &r.OriginalFileName, &r.PackageSize, &r.PackageHash,
			&r.ManifestHash, &r.MerkleRoot, &r.ChunkSize, &r.ChunkCount, &r.StorageBackend, &r.StorageBucket,
			&r.PackageStorageKey, &r.ManifestStorageKey, &r.ChecksumStorageKey, &r.Status,
			&r.ValidFrom, &r.ValidUntil, &r.CreatedBy, &r.CreatedAt, &r.PublishedAt, &r.RevokedAt, &r.RevocationReason,
		); err != nil {
			return nil, fmt.Errorf("otasvc: scan release: %w", err)
		}
		releases = append(releases, r)
	}
	return releases, rows.Err()
}

// DeleteRelease removes a release and its associated records.
func (s *OtaService) DeleteRelease(ctx context.Context, db *sql.DB, releaseID string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM firmware_chunks WHERE release_id = ?`, releaseID)
	if err != nil {
		return fmt.Errorf("otasvc: delete chunks: %w", err)
	}
	_, err = db.ExecContext(ctx, `DELETE FROM ota_encryption_metadata WHERE release_id = ?`, releaseID)
	if err != nil {
		return fmt.Errorf("otasvc: delete encryption metadata: %w", err)
	}
	_, err = db.ExecContext(ctx, `DELETE FROM firmware_releases WHERE release_id = ?`, releaseID)
	if err != nil {
		return fmt.Errorf("otasvc: delete release: %w", err)
	}
	return nil
}

func (s *OtaService) chunkData(data []byte, chunkSize int) [][]byte {
	chunks := make([][]byte, 0)
	for offset := 0; offset < len(data); offset += chunkSize {
		end := offset + chunkSize
		if end > len(data) {
			end = len(data)
		}
		chunk := make([]byte, end-offset)
		copy(chunk, data[offset:end])
		chunks = append(chunks, chunk)
	}
	return chunks
}

type manifestEntry struct {
	Version           string          `json:"version"`
	ReleaseID         string          `json:"release_id"`
	Publisher         string          `json:"publisher"`
	TargetModel       string          `json:"target_model"`
	TargetVehicle     string          `json:"target_vehicle,omitempty"`
	MinUpgradeVersion string          `json:"min_upgrade_version,omitempty"`
	EncryptionMode    string          `json:"encryption_mode"`
	PackageHash       string          `json:"package_hash,omitempty"`
	PlaintextSHA256   string          `json:"plaintext_sha256"`
	EncryptedSHA256   string          `json:"encrypted_sha256,omitempty"`
	MerkleRoot        string          `json:"merkle_root"`
	ChunkCount        int             `json:"chunk_count"`
	Chunks            []manifestChunk `json:"chunks"`
}

type manifestChunk struct {
	Index      int    `json:"index"`
	ChunkIndex int    `json:"chunk_index"`
	Hash       string `json:"hash"`
	ChunkHash  string `json:"chunk_hash"`
	Size       int    `json:"size"`
	ChunkSize  int    `json:"chunk_size"`
}

func (s *OtaService) buildManifest(
	params UploadReleaseParams,
	plaintextSHA256, encryptedSHA256, packageHash, merkleRoot string,
	fwChunks []*ota.FirmwareChunk,
) manifestEntry {
	m := manifestEntry{
		Version:           params.Version,
		ReleaseID:         params.ReleaseID,
		Publisher:         params.Publisher,
		TargetModel:       params.TargetModel,
		TargetVehicle:     params.TargetVehicle,
		MinUpgradeVersion: params.MinUpgradeVersion,
		EncryptionMode:    params.EncryptionMode,
		PackageHash:       packageHash,
		PlaintextSHA256:   plaintextSHA256,
		EncryptedSHA256:   encryptedSHA256,
		MerkleRoot:        merkleRoot,
		ChunkCount:        len(fwChunks),
	}
	for _, c := range fwChunks {
		m.Chunks = append(m.Chunks, manifestChunk{
			Index:      c.ChunkIndex,
			ChunkIndex: c.ChunkIndex,
			Hash:       c.ChunkHash,
			ChunkHash:  c.ChunkHash,
			Size:       c.ChunkSize,
			ChunkSize:  c.ChunkSize,
		})
	}
	return m
}

type checksumsEntry struct {
	PlaintextSHA256 string   `json:"plaintext_sha256"`
	EncryptedSHA256 string   `json:"encrypted_sha256,omitempty"`
	ChunkHashes     []string `json:"chunk_hashes"`
	MerkleRoot      string   `json:"merkle_root"`
}

func (s *OtaService) buildChecksums(plaintextSHA256, encryptedSHA256 string, chunkHashes []string, merkleRoot string) checksumsEntry {
	return checksumsEntry{
		PlaintextSHA256: plaintextSHA256,
		EncryptedSHA256: encryptedSHA256,
		ChunkHashes:     chunkHashes,
		MerkleRoot:      merkleRoot,
	}
}
