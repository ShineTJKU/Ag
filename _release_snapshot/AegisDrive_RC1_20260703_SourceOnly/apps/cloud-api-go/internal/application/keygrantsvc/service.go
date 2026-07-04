package keygrantsvc

import (
	"context"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"

	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/domain/ota"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// KeyGrantService manages OTA key grants for secure firmware delivery.
type KeyGrantService struct {
	cfg *config.Config
}

// NewKeyGrantService creates a KeyGrantService with the supplied configuration.
func NewKeyGrantService(cfg *config.Config) *KeyGrantService {
	return &KeyGrantService{cfg: cfg}
}

// CreateKeyGrant creates a vehicle-scoped key grant for a specific release, vehicle, and gateway.
func (s *KeyGrantService) CreateKeyGrant(
	ctx context.Context,
	db *sql.DB,
	releaseID, vehicleID, gatewayID string,
	wrappedKey, nonce, tag []byte,
	wrapAlgo string,
) (*ota.OtaKeyGrant, error) {
	grantID := uuid.NewString()
	keyID := uuid.NewString()
	scopeValue := vehicleID

	grant := &ota.OtaKeyGrant{
		KeyGrantID:        grantID,
		ReleaseID:         releaseID,
		ScopeType:         "vehicle",
		ScopeValue:        &scopeValue,
		VehicleID:         vehicleID,
		GatewayID:         gatewayID,
		KeyID:             keyID,
		WrappedDataKeyB64: hex.EncodeToString(wrappedKey),
		KeyWrapAlgorithm:  wrapAlgo,
		WrapNonceB64:      hex.EncodeToString(nonce),
		WrapAuthTagB64:    hex.EncodeToString(tag),
		ExpiresAt:         time.Now().Add(365 * 24 * time.Hour),
		Status:            "active",
	}

	_, err := db.ExecContext(ctx, `
		INSERT INTO ota_key_grants
			(key_grant_id, release_id, scope_type, scope_value, vehicle_id, gateway_id, key_id,
			 wrapped_data_key_b64, key_wrap_algorithm, wrap_nonce_b64, wrap_auth_tag_b64,
			 expires_at, revoked, status, issued_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 'active', NOW(), NOW(), NOW())
	`, grant.KeyGrantID, grant.ReleaseID, grant.ScopeType, scopeValue, grant.VehicleID, grant.GatewayID, grant.KeyID,
		grant.WrappedDataKeyB64, grant.KeyWrapAlgorithm, grant.WrapNonceB64, grant.WrapAuthTagB64,
		grant.ExpiresAt,
	)
	if err != nil {
		return nil, fmt.Errorf("keygrantsvc: insert key grant: %w", err)
	}

	return grant, nil
}

// GetKeyGrant retrieves and unwraps a data key for an authenticated gateway.
func (s *KeyGrantService) GetKeyGrant(
	ctx context.Context,
	db *sql.DB,
	releaseID, vehicleID, gatewayID string,
	cfg *config.Config,
) (keyMaterial []byte, algorithm string, grantID string, err error) {
	var status string
	err = db.QueryRowContext(ctx, `SELECT status FROM firmware_releases WHERE release_id = ?`, releaseID).Scan(&status)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", "", fmt.Errorf("keygrantsvc: release %s not found", releaseID)
		}
		return nil, "", "", fmt.Errorf("keygrantsvc: query release: %w", err)
	}
	if !strings.EqualFold(status, "PUBLISHED") {
		return nil, "", "", fmt.Errorf("keygrantsvc: release %s is not published (status: %s)", releaseID, status)
	}

	var vehicleStatus, vehicleModel sql.NullString
	err = db.QueryRowContext(ctx, `SELECT status, model FROM vehicles WHERE vehicle_id = ?`, vehicleID).Scan(&vehicleStatus, &vehicleModel)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", "", fmt.Errorf("keygrantsvc: vehicle %s not found", vehicleID)
		}
		return nil, "", "", fmt.Errorf("keygrantsvc: query vehicle: %w", err)
	}
	if strings.EqualFold(vehicleStatus.String, "revoked") {
		return nil, "", "", fmt.Errorf("keygrantsvc: vehicle %s is revoked", vehicleID)
	}

	var gatewayStatus string
	err = db.QueryRowContext(ctx, `SELECT status FROM gateways WHERE gateway_id = ?`, gatewayID).Scan(&gatewayStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", "", fmt.Errorf("keygrantsvc: gateway %s not found", gatewayID)
		}
		return nil, "", "", fmt.Errorf("keygrantsvc: query gateway: %w", err)
	}
	if strings.EqualFold(gatewayStatus, "revoked") {
		return nil, "", "", fmt.Errorf("keygrantsvc: gateway %s is revoked", gatewayID)
	}

	var bindingID int64
	err = db.QueryRowContext(ctx, `
		SELECT id FROM vehicle_gateway_bindings
		WHERE vehicle_id = ? AND gateway_id = ?
	`, vehicleID, gatewayID).Scan(&bindingID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", "", fmt.Errorf("keygrantsvc: no binding between vehicle %s and gateway %s", vehicleID, gatewayID)
		}
		return nil, "", "", fmt.Errorf("keygrantsvc: query binding: %w", err)
	}

	// AUD-02/AUD-03/AUD-04: Consult the new ota_access_grants table first
	// (clean authorization semantics, separate from CEK wrap material). If
	// an ACTIVE, non-expired, non-revoked OTA_INSTALL grant exists for this
	// release/vehicle/gateway under an active campaign, it is the
	// authoritative authorization. If not found, fall back to the legacy
	// ota_key_grants query below (LEGACY_COMPAT) so existing rows keep
	// working during the compat stage.
	var authorizationID string
	authorizationID, err = s.findAccessGrantInNewTable(ctx, db, releaseID, vehicleID, gatewayID)
	if err == nil && authorizationID != "" {
		// Found an active grant in the new table — use it and skip the
		// legacy query.
	} else if err != nil {
		return nil, "", "", fmt.Errorf("keygrantsvc: query access grant: %w", err)
	} else {
		// LEGACY_COMPAT fallback: no row in ota_access_grants — fall back
		// to the legacy ota_key_grants authorization lookup so existing
		// rows created before migration 41 keep working. Emit a
		// slog.Warning so the operator can observe how often the legacy
		// path is still hit and track migration progress. This is NOT
		// the final design — the legacy table is scheduled for removal.
		slog.Warn("keygrantsvc: ota_access_grants miss — falling back to LEGACY_COMPAT ota_key_grants authorization",
			"release_id", releaseID, "vehicle_id", vehicleID, "gateway_id", gatewayID)
		err = db.QueryRowContext(ctx, `
		SELECT key_grant_id
		FROM ota_key_grants
		WHERE release_id = ?
		  AND status = 'active' AND revoked = 0
		  AND scope_type IN ('vehicle', 'campaign', 'model')
		  AND (
			(scope_type = 'vehicle' AND scope_value = ? AND (gateway_id = '' OR gateway_id = ?))
			OR
			(scope_type = 'campaign' AND EXISTS (
				SELECT 1
				FROM ota_campaigns c
				JOIN firmware_releases r2 ON r2.release_id = c.release_id
				WHERE c.campaign_id = ota_key_grants.campaign_id
				  AND c.release_id = ?
				  AND c.status IN ('CREATED', 'STARTED', 'PAUSED')
				  AND (COALESCE(r2.target_vehicle, '') = '' OR r2.target_vehicle = ?)
				  AND (COALESCE(r2.target_model, '') = '' OR r2.target_model = ?)
			))
			OR
			(scope_type = 'model' AND scope_value = ?)
		  )
		ORDER BY
		  CASE scope_type
			WHEN 'vehicle' THEN 1
			WHEN 'campaign' THEN 2
			WHEN 'model' THEN 3
			WHEN 'release_default' THEN 4
			ELSE 9
		  END,
		  created_at DESC
		LIMIT 1
	`, releaseID, vehicleID, gatewayID, releaseID, vehicleID, vehicleModel.String, vehicleModel.String).Scan(&authorizationID)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, "", "", fmt.Errorf("keygrantsvc: no scoped authorization found for release %s, vehicle %s, gateway %s",
					releaseID, vehicleID, gatewayID)
			}
			return nil, "", "", fmt.Errorf("keygrantsvc: query authorization: %w", err)
		}
	}

	// AUD-04 CLOSED (with AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK escape
	// hatch for unmigrated releases).
	//
	// The CEK (wrapped data key + nonce + auth tag) is the actual key
	// material used to decrypt the firmware package. It is separate from
	// the authorization decision above.
	//
	// Main path: ota_key_wraps is now the authoritative CEK store. A miss
	// here is an error by default — the operator must run
	// scripts/verification/migrate_cek_to_ota_key_wraps.py to backfill
	// releases created before the AUD-04 dual-write era.
	//
	// Escape hatch: if AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK=1 is set in
	// the environment, a miss in ota_key_wraps falls back to the legacy
	// ota_key_grants table where scope_type='release_default' historically
	// carried the CEK. This lets operators run the migration incrementally
	// without breaking releases not yet backfilled. The fallback emits a
	// slog.Warning so migration progress is observable. The default is now
	// ota_key_wraps-only; the escape hatch exists solely for releases not
	// yet migrated.
	var grant ota.OtaKeyGrant
	grant, err = s.findKeyWrapInNewTable(ctx, db, releaseID)
	if err != nil {
		return nil, "", "", err
	}
	if grant.KeyGrantID == "" {
		// Default: legacy fallback disabled. ota_key_wraps is authoritative.
		if os.Getenv("AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK") != "1" {
			return nil, "", "", fmt.Errorf("keygrantsvc: CEK wrap material not found in ota_key_wraps for release %s (run migrate_cek_to_ota_key_wraps.py; legacy fallback disabled by default per AUD-04 closure)", releaseID)
		}
		// Escape hatch: operator has explicitly enabled the legacy CEK
		// fallback so unmigrated releases keep working during the
		// incremental backfill.
		slog.Warn("keygrantsvc: AUD-04 — ota_key_wraps miss, falling back to LEGACY_COMPAT ota_key_grants release_default CEK (escape hatch enabled)",
			"release_id", releaseID)
		grant, err = s.findKeyWrapInLegacyTable(ctx, db, releaseID)
		if err != nil {
			return nil, "", "", err
		}
	}

	wrappedKey, err := hex.DecodeString(grant.WrappedDataKeyB64)
	if err != nil {
		return nil, "", "", fmt.Errorf("keygrantsvc: decode wrapped key: %w", err)
	}
	wrapNonce, err := hex.DecodeString(grant.WrapNonceB64)
	if err != nil {
		return nil, "", "", fmt.Errorf("keygrantsvc: decode wrap nonce: %w", err)
	}
	wrapAuthTag, err := hex.DecodeString(grant.WrapAuthTagB64)
	if err != nil {
		return nil, "", "", fmt.Errorf("keygrantsvc: decode wrap auth tag: %w", err)
	}

	kek := appcrypto.DeriveKEK(cfg.OTAKeyWrapSecret)
	dataKey, err := appcrypto.UnwrapDataKey(wrappedKey, kek, wrapNonce, wrapAuthTag)
	if err != nil {
		return nil, "", "", fmt.Errorf("keygrantsvc: unwrap data key: %w", err)
	}

	_, err = db.ExecContext(ctx, `
		UPDATE ota_key_grants SET used_at = NOW() WHERE key_grant_id IN (?, ?)
	`, grant.KeyGrantID, authorizationID)
	if err != nil {
		return nil, "", "", fmt.Errorf("keygrantsvc: update key grant used_at: %w", err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO operator_audit_logs
			(release_id, action, actor_id, details, entity_type, entity_id, created_at)
		VALUES (?, 'key_grant.issued', 0, ?, 'ota_key_grant', ?, NOW())
	`, releaseID, fmt.Sprintf("Key grant issued to gateway %s for vehicle %s via authorization %s", gatewayID, vehicleID, authorizationID), authorizationID)
	if err != nil {
		return nil, "", "", fmt.Errorf("keygrantsvc: insert audit log: %w", err)
	}

	return dataKey, grant.KeyWrapAlgorithm, authorizationID, nil
}

// FindKeyGrant looks up a key grant by release, vehicle, and gateway.
func (s *KeyGrantService) FindKeyGrant(
	ctx context.Context,
	db *sql.DB,
	releaseID, vehicleID, gatewayID string,
) (*ota.OtaKeyGrant, error) {
	grant := &ota.OtaKeyGrant{}
	err := db.QueryRowContext(ctx, `
		SELECT id, key_grant_id, release_id, scope_type, scope_value, campaign_id, vehicle_id, gateway_id,
		       runtime_instance_id, key_id, wrapped_data_key_b64, key_wrap_algorithm,
		       wrap_nonce_b64, wrap_auth_tag_b64, expires_at, revoked, issued_at, used_at,
		       status, created_at, updated_at
		FROM ota_key_grants
		WHERE release_id = ? AND vehicle_id = ? AND gateway_id = ?
		ORDER BY created_at DESC LIMIT 1
	`, releaseID, vehicleID, gatewayID).Scan(
		&grant.ID, &grant.KeyGrantID, &grant.ReleaseID, &grant.ScopeType, &grant.ScopeValue, &grant.CampaignID, &grant.VehicleID, &grant.GatewayID,
		&grant.RuntimeInstanceID, &grant.KeyID, &grant.WrappedDataKeyB64, &grant.KeyWrapAlgorithm,
		&grant.WrapNonceB64, &grant.WrapAuthTagB64, &grant.ExpiresAt, &grant.Revoked,
		&grant.IssuedAt, &grant.UsedAt, &grant.Status, &grant.CreatedAt, &grant.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("keygrantsvc: key grant not found for release %s, vehicle %s, gateway %s",
				releaseID, vehicleID, gatewayID)
		}
		return nil, fmt.Errorf("keygrantsvc: query key grant: %w", err)
	}
	return grant, nil
}

// RevokeKeyGrant revokes an active key grant.
func (s *KeyGrantService) RevokeKeyGrant(ctx context.Context, db *sql.DB, grantID string) error {
	result, err := db.ExecContext(ctx, `
		UPDATE ota_key_grants SET revoked = 1, status = 'revoked', updated_at = NOW()
		WHERE key_grant_id = ? AND status = 'active'
	`, grantID)
	if err != nil {
		return fmt.Errorf("keygrantsvc: revoke grant: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("keygrantsvc: grant %s not found or already revoked", grantID)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO operator_audit_logs
			(release_id, action, actor_id, details, entity_type, entity_id, created_at)
		VALUES ('', 'key_grant.revoked', 0, ?, 'ota_key_grant', ?, NOW())
	`, fmt.Sprintf("Key grant %s revoked", grantID), grantID)
	if err != nil {
		return fmt.Errorf("keygrantsvc: insert audit log: %w", err)
	}

	return nil
}

// findAccessGrantInNewTable queries the P1-1 ota_access_grants table for an
// ACTIVE, non-expired, non-revoked OTA_INSTALL grant matching the given
// release/vehicle/gateway under an active campaign. Returns the grant_id, or
// "" with a nil error when no matching grant exists (caller falls back to the
// legacy ota_key_grants table). This is the clean authorization path — it
// carries no CEK wrap material.
func (s *KeyGrantService) findAccessGrantInNewTable(
	ctx context.Context,
	db *sql.DB,
	releaseID, vehicleID, gatewayID string,
) (string, error) {
	var grantID string
	err := db.QueryRowContext(ctx, `
		SELECT g.grant_id
		FROM ota_access_grants g
		JOIN ota_campaigns c ON c.campaign_id = g.campaign_id
		WHERE g.release_id = ?
		  AND g.vehicle_id = ?
		  AND g.gateway_id = ?
		  AND g.scope = 'OTA_INSTALL'
		  AND g.status = 'ACTIVE'
		  AND g.revoked_at IS NULL
		  AND (g.expires_at IS NULL OR g.expires_at > NOW())
		  AND c.release_id = ?
		  AND c.status IN ('CREATED', 'STARTED', 'PAUSED')
		ORDER BY g.created_at DESC
		LIMIT 1
	`, releaseID, vehicleID, gatewayID, releaseID).Scan(&grantID)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil // not found — caller falls back to legacy
		}
		return "", err
	}
	return grantID, nil
}

// FindAccessGrantInNewTable is the exported test entry for the P1-1 access
// grant lookup. It mirrors the internal path so tests can assert the new-table
// authorization semantics without going through the full key-grant flow.
func (s *KeyGrantService) FindAccessGrantInNewTable(
	ctx context.Context,
	db *sql.DB,
	releaseID, vehicleID, gatewayID string,
) (string, error) {
	return s.findAccessGrantInNewTable(ctx, db, releaseID, vehicleID, gatewayID)
}

// findKeyWrapInNewTable queries the AUD-04 ota_key_wraps table for the CEK
// wrap material (wrapped_data_key_b64, key_wrap_algorithm, wrap_nonce_b64,
// wrap_auth_tag_b64) belonging to the given release. Returns an empty
// OtaKeyGrant (KeyGrantID == "") when no row exists — the caller then
// either returns an error (default) or, if
// AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK=1 is set, falls back to the
// legacy ota_key_grants release_default row. This is the clean CEK-only
// path: no authorization fields live here.
//
// AUD-04 CLOSED: ota_key_wraps is the authoritative CEK store. The legacy
// ota_key_grants table is retained only as an opt-in escape hatch for
// releases not yet backfilled by migrate_cek_to_ota_key_wraps.py.
func (s *KeyGrantService) findKeyWrapInNewTable(
	ctx context.Context,
	db *sql.DB,
	releaseID string,
) (ota.OtaKeyGrant, error) {
	var grant ota.OtaKeyGrant
	err := db.QueryRowContext(ctx, `
		SELECT wrap_id, wrapped_data_key_b64, key_wrap_algorithm,
		       wrap_nonce_b64, wrap_auth_tag_b64
		FROM ota_key_wraps
		WHERE release_id = ?
		  AND status = 'ACTIVE'
		  AND COALESCE(wrapped_data_key_b64, '') <> ''
		ORDER BY created_at DESC LIMIT 1
	`, releaseID).Scan(
		&grant.KeyGrantID, &grant.WrappedDataKeyB64, &grant.KeyWrapAlgorithm,
		&grant.WrapNonceB64, &grant.WrapAuthTagB64,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return ota.OtaKeyGrant{}, nil // not found — caller falls back to legacy
		}
		return ota.OtaKeyGrant{}, fmt.Errorf("keygrantsvc: query ota_key_wraps: %w", err)
	}
	return grant, nil
}

// findKeyWrapInLegacyTable queries the legacy ota_key_grants table for the
// CEK wrap material historically stored in the release_default scope row.
// This is the LEGACY_COMPAT escape-hatch fallback for releases created
// before the ota_key_wraps dual-write was added.
//
// AUD-04 CLOSED: this fallback is only reached when the caller has set
// AEGIS_ALLOW_OTA_KEY_GRANTS_CEK_FALLBACK=1. It exists solely so operators
// can run migrate_cek_to_ota_key_wraps.py incrementally without breaking
// releases not yet backfilled. It is NOT the default path.
func (s *KeyGrantService) findKeyWrapInLegacyTable(
	ctx context.Context,
	db *sql.DB,
	releaseID string,
) (ota.OtaKeyGrant, error) {
	var grant ota.OtaKeyGrant
	err := db.QueryRowContext(ctx, `
		SELECT key_grant_id, wrapped_data_key_b64, key_wrap_algorithm,
		       wrap_nonce_b64, wrap_auth_tag_b64
		FROM ota_key_grants
		WHERE release_id = ?
		  AND scope_type = 'release_default'
		  AND status = 'active' AND revoked = 0
		  AND COALESCE(wrapped_data_key_b64, '') <> ''
		  AND COALESCE(wrap_nonce_b64, '') <> ''
		  AND COALESCE(wrap_auth_tag_b64, '') <> ''
		  AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY created_at DESC LIMIT 1
	`, releaseID).Scan(
		&grant.KeyGrantID, &grant.WrappedDataKeyB64, &grant.KeyWrapAlgorithm,
		&grant.WrapNonceB64, &grant.WrapAuthTagB64,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return ota.OtaKeyGrant{}, fmt.Errorf("keygrantsvc: no release key material found for release %s", releaseID)
		}
		return ota.OtaKeyGrant{}, fmt.Errorf("keygrantsvc: query key grant: %w", err)
	}
	return grant, nil
}
