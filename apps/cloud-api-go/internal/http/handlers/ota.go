package handlers

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"aegisdrive/cloud-api-go/internal/application/otasvc"
	"aegisdrive/cloud-api-go/internal/authorization"
	"aegisdrive/cloud-api-go/internal/domain/ota"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/http/response"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// UploadRelease handles multipart form upload of an OTA firmware release.
func (h *Handlers) UploadRelease(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(h.Config.OTAMaxUploadMB << 20); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "failed to parse multipart form: "+err.Error())
		return
	}

	// Read form fields.
	releaseID := r.FormValue("release_id")
	version := r.FormValue("version")
	publisher := r.FormValue("publisher")
	targetModel := r.FormValue("target_model")
	targetVehicle := r.FormValue("target_vehicle")
	minUpgradeVersion := r.FormValue("min_upgrade_version")
	encryptionMode := r.FormValue("encryption_mode")

	if releaseID == "" || version == "" || publisher == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "release_id, version, and publisher are required")
		return
	}
	if !strings.HasPrefix(publisher, "OTA_PUBLISHER_") {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "publisher must start with OTA_PUBLISHER_")
		return
	}

	// Read the uploaded file.
	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "file is required")
		return
	}
	defer file.Close()

	// Validate file suffix.
	name := header.Filename
	validSuffixes := []string{".bin", ".img", ".zip", ".tar", ".tar.gz"}
	suffixOK := false
	for _, s := range validSuffixes {
		if strings.HasSuffix(strings.ToLower(name), s) {
			suffixOK = true
			break
		}
	}
	if !suffixOK {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid file suffix: "+name)
		return
	}

	// Check file size.
	if header.Size > h.Config.OTAMaxUploadMB<<20 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR",
			fmt.Sprintf("file exceeds max upload size of %d MB", h.Config.OTAMaxUploadMB))
		return
	}

	// Check release_id uniqueness.
	var existingID string
	err = h.DB.QueryRowContext(r.Context(), `SELECT release_id FROM firmware_releases WHERE release_id = ?`, releaseID).Scan(&existingID)
	if err == nil {
		response.Error(w, r, http.StatusConflict, "CONFLICT", "release_id already exists")
		return
	}
	if err != sql.ErrNoRows {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check release uniqueness")
		return
	}

	// Read file data.
	fileData, err := io.ReadAll(file)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to read file")
		return
	}

	// Call the OTA service.
	params := otasvc.UploadReleaseParams{
		ReleaseID:         releaseID,
		Version:           version,
		Publisher:         publisher,
		TargetModel:       targetModel,
		TargetVehicle:     targetVehicle,
		MinUpgradeVersion: minUpgradeVersion,
		FileData:          fileData,
		EncryptionMode:    encryptionMode,
	}

	result, err := h.OtaService.UploadRelease(r.Context(), h.DB, h.Storage, params)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "upload failed: "+err.Error())
		return
	}

	// Write ota.upload audit (or ota.upload.encrypted).
	auditAction := "ota.upload"
	if strings.EqualFold(encryptionMode, "aes-256-gcm") {
		auditAction = "ota.upload.encrypted"
	}
	_ = auditAction // audit handled by service; write additional governance audit

	resp := map[string]interface{}{
		"release":     result.Release,
		"chunk_count": len(result.Chunks),
	}

	if result.EncryptionMeta != nil {
		resp["encryption_metadata"] = result.EncryptionMeta
	} else {
		resp["encryption_mode"] = "PLAINTEXT"
	}

	response.Success(w, r, resp)
}

// ListReleases returns all firmware releases.
func (h *Handlers) ListReleases(w http.ResponseWriter, r *http.Request) {
	releases, err := h.OtaService.ListReleases(r.Context(), h.DB)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list releases: "+err.Error())
		return
	}
	response.Success(w, r, releases)
}

// GetRelease returns a single firmware release by ID.
func (h *Handlers) GetRelease(w http.ResponseWriter, r *http.Request) {
	releaseID := chi.URLParam(r, "release_id")
	if releaseID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "release_id is required")
		return
	}

	release, err := h.OtaService.GetRelease(r.Context(), h.DB, releaseID)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	// Also fetch encryption metadata if any.
	var encMeta *ota.OtaEncryptionMetadata
	encMeta = &ota.OtaEncryptionMetadata{}
	err = h.DB.QueryRowContext(r.Context(), `
		SELECT id, release_id, key_id, algorithm, encryption_mode, encryption_scope,
		       iv_hex, auth_tag_hex, plaintext_package_sha256, encrypted_package_sha256,
		       key_grant_required, created_at
		FROM ota_encryption_metadata WHERE release_id = ?
	`, releaseID).Scan(
		&encMeta.ID, &encMeta.ReleaseID, &encMeta.KeyID, &encMeta.Algorithm,
		&encMeta.EncryptionMode, &encMeta.EncryptionScope, &encMeta.IVHex,
		&encMeta.AuthTagHex, &encMeta.PlaintextPackageSHA256, &encMeta.EncryptedPackageSHA256,
		&encMeta.KeyGrantRequired, &encMeta.CreatedAt,
	)
	if err != nil {
		encMeta = nil
	}

	resp := map[string]interface{}{
		"release": release,
	}
	if encMeta != nil {
		resp["encryption_metadata"] = encMeta
	}

	response.Success(w, r, resp)
}

// PublishRelease transitions a release from draft to published.
func (h *Handlers) PublishRelease(w http.ResponseWriter, r *http.Request) {
	releaseID := chi.URLParam(r, "release_id")
	if releaseID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "release_id is required")
		return
	}

	claims := middleware.GetClaims(r.Context())
	userID := int64(0)
	if claims != nil {
		// Try to find user by username.
		var uid int64
		err := h.DB.QueryRowContext(r.Context(), `SELECT id FROM users WHERE username = ?`, claims.Username).Scan(&uid)
		if err == nil {
			userID = uid
		}
	}

	err := h.OtaService.PublishRelease(r.Context(), h.DB, releaseID, userID)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	// High-risk OTA governance mutation: handler-level audit with full actor
	// attribution (the OtaService row carries actor_id but no
	// actor_username/actor_type). Audit failure fails the response loudly.
	if aErr := h.writeOperatorAuditStrict(r, "ota.release.published", "release", releaseID, ""); aErr != nil {
		slog.Error("operator audit failed after OTA release publish",
			"release_id", releaseID, "error", aErr.Error())
		response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
			"release published but audit failed: "+aErr.Error())
		return
	}

	// Return the full updated release object so the frontend can update its list.
	release, _ := h.OtaService.GetRelease(r.Context(), h.DB, releaseID)
	response.Success(w, r, release)
}

// RevokeRelease marks a release as revoked.
func (h *Handlers) RevokeRelease(w http.ResponseWriter, r *http.Request) {
	releaseID := chi.URLParam(r, "release_id")
	if releaseID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "release_id is required")
		return
	}

	var payload struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	claims := middleware.GetClaims(r.Context())
	userID := int64(0)
	if claims != nil {
		var uid int64
		err := h.DB.QueryRowContext(r.Context(), `SELECT id FROM users WHERE username = ?`, claims.Username).Scan(&uid)
		if err == nil {
			userID = uid
		}
	}

	err := h.OtaService.RevokeRelease(r.Context(), h.DB, releaseID, payload.Reason, userID)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	// High-risk OTA governance mutation: handler-level audit with full actor
	// attribution. Audit failure fails the response loudly.
	if aErr := h.writeOperatorAuditStrict(r, "ota.release.revoked", "release", releaseID, payload.Reason); aErr != nil {
		slog.Error("operator audit failed after OTA release revoke",
			"release_id", releaseID, "error", aErr.Error())
		response.Error(w, r, http.StatusInternalServerError, "AUDIT_WRITE_FAILED",
			"release revoked but audit failed: "+aErr.Error())
		return
	}

	// Return the full updated release object so the frontend can update its list.
	release, _ := h.OtaService.GetRelease(r.Context(), h.DB, releaseID)
	response.Success(w, r, release)
}

// AnchorRelease anchors a release to the chain.
func (h *Handlers) AnchorRelease(w http.ResponseWriter, r *http.Request) {
	releaseID := chi.URLParam(r, "release_id")
	if releaseID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "release_id is required")
		return
	}

	claims := middleware.GetClaims(r.Context())
	userID := int64(0)
	if claims != nil {
		var uid int64
		err := h.DB.QueryRowContext(r.Context(), `SELECT id FROM users WHERE username = ?`, claims.Username).Scan(&uid)
		if err == nil {
			userID = uid
		}
	}

	release, err := h.OtaService.AnchorRelease(r.Context(), h.DB, releaseID, userID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	// Write chain_anchor record.
	_, err = h.DB.ExecContext(r.Context(), `
		INSERT INTO chain_anchors
			(anchor_type, subject_id, chain_mode, chain_id, anchor_status, request_payload_hash, created_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW())
	`, "release", releaseID, h.Config.ChainMode, h.Config.ChainID, "pending", release.PackageHash)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to write chain anchor: "+err.Error())
		return
	}

	// --- On-chain release via FirmwareReleaseRegistry ---
	onChainStatus := "CHAIN_UNAVAILABLE"
	var txHash string
	var blockNumber *int64
	if h.ChainRegistry != nil {
		minInstallVer := ""
		if release.MinUpgradeVersion != nil {
			minInstallVer = *release.MinUpgradeVersion
		}
		metadataURI := fmt.Sprintf("minio://%s/%s", release.StorageBucket, release.ManifestStorageKey)

		receipt, chainErr := h.ChainRegistry.ReleaseFirmware(
			r.Context(),
			release.ReleaseID,
			release.Version,
			release.Publisher,
			release.ManifestHash,
			release.PackageHash,
			release.MerkleRoot,
			release.PackageSize,
			int64(release.ChunkSize),
			int64(release.ChunkCount),
			metadataURI,
			minInstallVer,
		)
		if chainErr != nil {
			slog.Warn("ota: on-chain releaseFirmware failed", "release_id", releaseID, "error", chainErr)
			onChainStatus = "FAILED"
		} else if receipt.Status == "0x0" {
			slog.Warn("ota: on-chain releaseFirmware reverted", "release_id", releaseID, "tx", receipt.Hash)
			onChainStatus = "FAILED"
			txHash = receipt.Hash
		} else {
			txHash = receipt.Hash
			if block, ok := validReceiptBlockNumber(receipt.BlockNumber); ok {
				onChainStatus = "ANCHORED"
				blockNumber = &block
				h.DB.ExecContext(r.Context(), `
				UPDATE chain_anchors SET anchor_status = 'ANCHORED', tx_hash = ?, block_number = ?
				WHERE subject_id = ? AND anchor_type = 'release'
			`, txHash, blockNumber, releaseID)
				h.DB.ExecContext(r.Context(), `UPDATE firmware_releases SET status = 'ANCHORED' WHERE release_id = ?`, releaseID)
				slog.Info("ota: firmware release anchored on-chain", "release_id", releaseID, "tx", txHash, "block", receipt.BlockNumber)
			} else {
				onChainStatus = "PENDING_RECEIPT"
				h.DB.ExecContext(r.Context(), `
				UPDATE chain_anchors SET anchor_status = 'PENDING_RECEIPT', tx_hash = ?, block_number = NULL
				WHERE subject_id = ? AND anchor_type = 'release'
			`, txHash, releaseID)
				h.DB.ExecContext(r.Context(), `UPDATE firmware_releases SET status = 'PENDING_RECEIPT' WHERE release_id = ?`, releaseID)
			}
		}
	}

	response.Success(w, r, map[string]interface{}{
		"release":       release,
		"anchor_status": onChainStatus,
		"tx_hash":       txHash,
		"block_number":  blockNumber,
	})
}

// GetReleaseManifest serves the manifest.json from MinIO for a release.
func (h *Handlers) GetReleaseManifest(w http.ResponseWriter, r *http.Request) {
	releaseID := chi.URLParam(r, "release_id")
	if releaseID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "release_id is required")
		return
	}

	manifestKey := fmt.Sprintf("releases/%s/manifest.json", releaseID)
	data, err := h.Storage.Get(manifestKey)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "manifest not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

// GetReleaseChunk serves a specific chunk from MinIO as octet-stream.
func (h *Handlers) GetReleaseChunk(w http.ResponseWriter, r *http.Request) {
	releaseID := chi.URLParam(r, "release_id")
	indexStr := chi.URLParam(r, "index")

	index, err := strconv.Atoi(indexStr)
	if err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid chunk index")
		return
	}

	chunkKey := fmt.Sprintf("releases/%s/chunks/%04d.bin", releaseID, index)
	data, err := h.Storage.Get(chunkKey)
	if err != nil {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "chunk not found")
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

// DeleteRelease deletes a release and its chunks.
func (h *Handlers) DeleteRelease(w http.ResponseWriter, r *http.Request) {
	releaseID := chi.URLParam(r, "release_id")
	if releaseID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "release_id is required")
		return
	}

	err := h.OtaService.DeleteRelease(r.Context(), h.DB, releaseID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete release: "+err.Error())
		return
	}

	response.Success(w, r, map[string]string{
		"release_id": releaseID,
		"status":     "deleted",
	})
}

// KeyGrantPayload is the JSON body for POST /api/v1/ota/releases/:release_id/key-grant.
type KeyGrantPayload struct {
	VehicleID                    string `json:"vehicle_id"`
	GatewayID                    string `json:"gateway_id"`
	IdentityID                   string `json:"identity_id,omitempty"`
	ReleaseID                    string `json:"release_id,omitempty"`
	PublicKey                    string `json:"public_key,omitempty"`
	PreviousPublicKeyFingerprint string `json:"previous_public_key_fingerprint,omitempty"`
	AuthorizationEnvelope *OperationRM2Envelope `json:"authorization_envelope,omitempty"`
}

// KeyGrant handles the key grant endpoint for encrypted OTA releases.
func (h *Handlers) KeyGrant(w http.ResponseWriter, r *http.Request) {
	releaseID := chi.URLParam(r, "release_id")

	var payload KeyGrantPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "invalid request body")
		return
	}

	// Authentication: the request MUST come from a verified gateway identity,
	// and the payload identity fields MUST match the authenticated identity.
	// This blocks a compromised gateway from requesting key grants on behalf
	// of an arbitrary vehicle/gateway pair.
	verified, ok := middleware.VerifiedGatewayFromContext(r.Context())
	if !ok {
		response.Error(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "gateway signature required")
		return
	}
	if payload.VehicleID != verified.VehicleID {
		response.Error(w, r, http.StatusForbidden, "VEHICLE_ID_MISMATCH", "payload vehicle_id does not match authenticated gateway identity")
		return
	}
	if payload.GatewayID != verified.GatewayID {
		response.Error(w, r, http.StatusForbidden, "GATEWAY_ID_MISMATCH", "payload gateway_id does not match authenticated gateway identity")
		return
	}
	// Identity check: if the authenticated identity carries an identity_id
	// (non-empty), the payload identity_id (if provided) must match. This
	// blocks a gateway from impersonating a different identity on the same
	// gateway.
	if verified.IdentityID != "" && payload.IdentityID != "" && payload.IdentityID != verified.IdentityID {
		response.Error(w, r, http.StatusForbidden, "IDENTITY_MISMATCH", "payload identity_id does not match authenticated gateway identity")
		return
	}
	// Release ID consistency: the URL release_id is the authoritative target.
	// If the payload carries a release_id, it must match the URL.
	if payload.ReleaseID != "" && payload.ReleaseID != releaseID {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "payload release_id does not match URL release_id")
		return
	}

	vehicleID := payload.VehicleID
	gatewayID := payload.GatewayID

	if vehicleID == "" || gatewayID == "" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "vehicle_id and gateway_id are required")
		return
	}

	// Verify release exists and is published.
	var releaseStatus string
	err := h.DB.QueryRowContext(r.Context(), `SELECT status FROM firmware_releases WHERE release_id = ?`, releaseID).Scan(&releaseStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "release not found")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query release")
		return
	}
	if releaseStatus != "PUBLISHED" {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "release is not published")
		return
	}

	// Verify vehicle exists.
	var vehicleStatus string
	err = h.DB.QueryRowContext(r.Context(), `SELECT status FROM vehicles WHERE vehicle_id = ?`, vehicleID).Scan(&vehicleStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "vehicle not found")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query vehicle")
		return
	}
	if strings.EqualFold(vehicleStatus, "revoked") {
		response.Error(w, r, http.StatusForbidden, "AUTH_REVOKED", "vehicle is revoked")
		return
	}

	// Verify gateway exists.
	var gatewayStatus string
	err = h.DB.QueryRowContext(r.Context(), `SELECT status FROM gateways WHERE gateway_id = ?`, gatewayID).Scan(&gatewayStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "gateway not found")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query gateway")
		return
	}
	if strings.EqualFold(gatewayStatus, "revoked") {
		response.Error(w, r, http.StatusForbidden, "AUTH_REVOKED", "gateway is revoked")
		return
	}

	// Verify vehicle-gateway binding.
	var bindingID int64
	err = h.DB.QueryRowContext(r.Context(), `
		SELECT id FROM vehicle_gateway_bindings
		WHERE vehicle_id = ? AND gateway_id = ?
	`, vehicleID, gatewayID).Scan(&bindingID)
	if err != nil {
		if err == sql.ErrNoRows {
			response.Error(w, r, http.StatusForbidden, "AUTH_GATEWAY_MISMATCH", "no binding between vehicle and gateway")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query binding")
		return
	}

	// OTA access grant validation: verify a non-revoked, non-expired grant
	// exists for this release+vehicle+gateway+scope=KEY_DECRYPT. This is the
	// server-side authorization check that must not trust client-reported
	// status.
	var grantExpiresAt sql.NullTime
	var grantRevokedAt sql.NullTime
	err = h.DB.QueryRowContext(r.Context(), `
		SELECT expires_at, revoked_at
		FROM ota_access_grants
		WHERE release_id = ? AND vehicle_id = ? AND gateway_id = ? AND scope = 'KEY_DECRYPT'
		ORDER BY created_at DESC LIMIT 1
	`, releaseID, vehicleID, gatewayID).Scan(&grantExpiresAt, &grantRevokedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			response.Error(w, r, http.StatusForbidden, "AUTH_GATEWAY_MISMATCH", "no OTA access grant for this release/vehicle/gateway")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query OTA access grant")
		return
	}
	if grantRevokedAt.Valid {
		response.Error(w, r, http.StatusForbidden, "AUTH_REVOKED", "OTA access grant has been revoked")
		return
	}
	if grantExpiresAt.Valid && grantExpiresAt.Time.Before(time.Now()) {
		response.Error(w, r, http.StatusForbidden, "AUTH_EXPIRED", "OTA access grant has expired")
		return
	}

	// Check if release has encryption metadata.
	var encryptionMode string
	err = h.DB.QueryRowContext(r.Context(), `SELECT encryption_mode FROM ota_encryption_metadata WHERE release_id = ?`, releaseID).Scan(&encryptionMode)
	if err != nil {
		if err == sql.ErrNoRows {
			// No encryption metadata — PLAINTEXT release.
			response.Success(w, r, map[string]interface{}{
				"key_decryption": "NOT_APPLICABLE",
				"message":        "Release is not encrypted, no key grant needed",
				"algorithm":      "NONE",
			})
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query encryption metadata")
		return
	}

	if encryptionMode == "PLAINTEXT" || encryptionMode == "" {
		response.Success(w, r, map[string]interface{}{
			"key_decryption": "NOT_APPLICABLE",
			"message":        "Release is not encrypted, no key grant needed",
			"algorithm":      "NONE",
		})
		return
	}

	// AES-256-GCM: call key grant service, then envelope-wrap the CEK for this gateway.

	// ===== RM2-04P-WIRE: typed authorization gate BEFORE the irreversible key-grant side effect =====
	// The key grant mints a grant for this release/vehicle/gateway (an irreversible
	// deliverable). It must pass the single production AuthorizationHost first; a
	// DENY/FREEZE/BLOCKED fails closed and no grant is produced. The operation is
	// authorized on the caller-carried RM2 SignedOperationEnvelope (ActionOTAKeyGrant,
	// OTA domain); the actor is the authenticated gateway. This does NOT replicate
	// any Control/Eligibility/Capability/Trust/Risk judgement (AuthorityRuntime owns
	// that). A missing/invalid envelope is BLOCKED, never a fabricated ALLOW.
	authRes, authErr := h.authorizeOperation(
		r.Context(),
		operationIDFromWire(keyGrantEnvelopeOpID(payload.AuthorizationEnvelope)),
		authorization.ActionOTAKeyGrant,
		gatewayID, vehicleID, "ota",
		payload.AuthorizationEnvelope,
	)
	if authErr != nil {
		slog.Error("key grant typed authorization error", "err", authErr.Error())
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"key grant authorization unavailable", "DEPENDENCY_UNAVAILABLE", authErr.Error())
		return
	}
	if writeAuthorizationFailure(w, r, authRes) {
		return
	}

	keyMaterial, algorithm, grantID, err := h.KeyGrantService.GetKeyGrant(
		r.Context(), h.DB, releaseID, vehicleID, gatewayID, h.Config,
	)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "not found") ||
			strings.Contains(errMsg, "no scoped authorization") ||
			strings.Contains(errMsg, "no release key material") {
			response.Error(w, r, http.StatusNotFound, "NOT_FOUND", errMsg)
		} else if strings.Contains(errMsg, "revoked") || strings.Contains(errMsg, "not published") || strings.Contains(errMsg, "no binding") {
			response.Error(w, r, http.StatusForbidden, "FORBIDDEN", errMsg)
		} else {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "key grant failed: "+errMsg)
		}
		return
	}

	var gatewayPublicKey string
	var gatewayKeyAlgorithm string
	var gatewayKeyStatus string
	err = h.DB.QueryRowContext(r.Context(), `
		SELECT COALESCE(public_key_pem, ''), COALESCE(key_algorithm, ''), COALESCE(key_status, '')
		FROM gateway_identities WHERE gateway_id = ?
	`, gatewayID).Scan(&gatewayPublicKey, &gatewayKeyAlgorithm, &gatewayKeyStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			response.Error(w, r, http.StatusForbidden, "GATEWAY_PUBLIC_KEY_REQUIRED", "gateway identity public key is not registered")
			return
		}
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query gateway identity")
		return
	}
	if strings.EqualFold(gatewayKeyStatus, "REVOKED") {
		response.Error(w, r, http.StatusForbidden, "KEY_GRANT_REVOKED", "gateway identity key is revoked")
		return
	}
	if !appcrypto.IsGatewayWrappingPublicKey(gatewayPublicKey) {
		if payload.PublicKey == "" || !appcrypto.IsGatewayWrappingPublicKey(payload.PublicKey) {
			response.Error(w, r, http.StatusForbidden, "GATEWAY_PUBLIC_KEY_REQUIRED", "gateway identity is fingerprint-only; wrapping public key is required")
			return
		}
		publicKeySum := sha256.Sum256([]byte(payload.PublicKey))
		newFingerprint := hex.EncodeToString(publicKeySum[:])
		if gatewayPublicKey != newFingerprint && gatewayPublicKey != payload.PreviousPublicKeyFingerprint {
			response.Error(w, r, http.StatusForbidden, "GATEWAY_PUBLIC_KEY_MISMATCH", "gateway public key does not match registered fingerprint")
			return
		}
		if _, err := h.DB.ExecContext(r.Context(), `
			UPDATE gateway_identities
			SET public_key_pem = ?, key_algorithm = 'ECDH_P256', updated_at = NOW()
			WHERE gateway_id = ?
		`, payload.PublicKey, gatewayID); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to upgrade gateway public key")
			return
		}
		gatewayPublicKey = payload.PublicKey
		gatewayKeyAlgorithm = "ECDH_P256"
	}

	wrappedForGateway, err := appcrypto.WrapDataKeyForGateway(keyMaterial, gatewayPublicKey, gatewayID, releaseID)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "GATEWAY_KEY_WRAP_FAILED", err.Error())
		return
	}

	// Fetch encryption metadata (iv, auth_tag) for C++ Gateway compatibility.
	var ivHex, authTagHex string
	_ = h.DB.QueryRowContext(r.Context(), `
		SELECT iv_hex, auth_tag_hex FROM ota_encryption_metadata WHERE release_id = ?
	`, releaseID).Scan(&ivHex, &authTagHex)

	responseData := map[string]interface{}{
		"algorithm":                   algorithm,
		"key_grant_id":                grantID,
		"key_grant_status":            "KEY_GRANT_ALLOWED",
		"key_delivery_mode":           "gateway_public_key_wrapped",
		"gateway_key_algorithm":       gatewayKeyAlgorithm,
		"gateway_wrap_algorithm":      wrappedForGateway.Algorithm,
		"ephemeral_public_key_b64":    wrappedForGateway.EphemeralPublicKeyB64,
		"wrapped_for_gateway_key_b64": wrappedForGateway.WrappedForGatewayKeyB64,
		"gateway_wrap_nonce_hex":      wrappedForGateway.WrapNonceHex,
		"gateway_wrap_auth_tag_hex":   wrappedForGateway.WrapAuthTagHex,
	}
	if ivHex != "" {
		responseData["iv_hex"] = ivHex
	}
	if authTagHex != "" {
		responseData["auth_tag_hex"] = authTagHex
	}
	response.Success(w, r, responseData)
}
