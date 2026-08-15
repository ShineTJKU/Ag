package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"aegisdrive/cloud-api-go/internal/http/response"
	"aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	"aegisdrive/protocol"
)

// GatewaySignature header names used by both the C++ gateway and the cloud
// middleware.
const (
	HeaderVehicleID          = "X-Aegis-Vehicle-Id"
	HeaderGatewayID          = "X-Aegis-Gateway-Id"
	HeaderIdentityID         = "X-Aegis-Identity-Id"
	HeaderTimestamp          = "X-Aegis-Timestamp"
	HeaderNonce              = "X-Aegis-Nonce"
	HeaderSignature          = "X-Aegis-Signature"
	HeaderSignatureAlgorithm = "X-Aegis-Signature-Algorithm"

	// gatewaySignatureFreshness is the maximum allowed clock skew, in seconds,
	// between the gateway's signed timestamp and the cloud server's clock.
	gatewaySignatureFreshness = 5 * time.Minute
)

// GatewaySignatureContextKey is the context key under which the verified
// gateway identity is stored for downstream handlers.
type GatewaySignatureContextKey struct{}

// VerifiedGatewayIdentity carries the identity fields verified by the
// GatewaySignature middleware.
type VerifiedGatewayIdentity struct {
	VehicleID  string
	GatewayID  string
	IdentityID string
	Nonce      string
	Timestamp  string
}

// GatewaySignature returns a middleware that verifies ECDSA P-256 SHA-256
// request signatures issued by an enrolled gateway. Verification fails
// (HTTP 401) when:
//   - any required header is missing,
//   - the algorithm is not ECDSA-P256-SHA256,
//   - the timestamp is more than ±5 minutes from the server clock,
//   - the gateway is unknown or has no usable public key,
//   - the signature does not verify over the canonical signing base, or
//   - the nonce has already been recorded (replay protection).
//
// On success the request body is restored so downstream handlers can read it
// again, and the verified identity is stored in the request context.
func GatewaySignature(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			failure := func(code, message string) {
				recordSignatureFailure(r.Context(), db, r, code, message)
				response.Error(w, r, http.StatusUnauthorized, code, message)
			}

			vehicleID := r.Header.Get(HeaderVehicleID)
			gatewayID := r.Header.Get(HeaderGatewayID)
			identityID := r.Header.Get(HeaderIdentityID)
			timestamp := r.Header.Get(HeaderTimestamp)
			nonce := r.Header.Get(HeaderNonce)
			signature := r.Header.Get(HeaderSignature)
			algorithm := r.Header.Get(HeaderSignatureAlgorithm)

			if gatewayID == "" || vehicleID == "" || timestamp == "" || nonce == "" || signature == "" {
				failure("GATEWAY_SIGNATURE_MISSING", "required gateway signature headers are missing")
				return
			}
			if algorithm != "" && algorithm != crypto.SignatureAlgorithm {
				failure("GATEWAY_SIGNATURE_ALGORITHM_UNSUPPORTED", "unsupported signature algorithm: "+algorithm)
				return
			}

			// Timestamp freshness check (Unix seconds).
			tsInt, err := strconv.ParseInt(timestamp, 10, 64)
			if err != nil {
				failure("GATEWAY_SIGNATURE_TIMESTAMP_INVALID", "timestamp is not a valid unix integer")
				return
			}
			skew := time.Since(time.Unix(tsInt, 0))
			if skew < 0 {
				skew = -skew
			}
			if skew > gatewaySignatureFreshness {
				failure("GATEWAY_SIGNATURE_TIMESTAMP_STALE", "request timestamp is outside the allowed freshness window")
				return
			}

			// Replay protection: insert the nonce hash into nonce_records.
			// If the unique constraint fires, the nonce was already used.
			nonceHash := sha256Hex(nonce)
			if !claimNonce(r.Context(), db, gatewayID, nonceHash) {
				failure("GATEWAY_SIGNATURE_NONCE_REPLAY", "nonce has already been used")
				return
			}

			// Look up the gateway's enrolled public key and full lifecycle status.
			// All gates below must pass for the signature to be accepted:
			//   - public_key_pem present
			//   - key_status != REVOKED
			//   - identity status = ACTIVE
			//   - binding_status = ACTIVE
			//   - trust_status = VERIFIED
			//   - revoked_at IS NULL
			//   - expires_at IS NULL OR in the future
			//   - fingerprint matches recomputed value
			//
			// SCHEMA NOTE: this query references gateway_identities columns
			// (status, binding_status, trust_status, revoked_at, expires_at,
			// fingerprint) that are added by a separate migration. Until that
			// migration runs, the query will fail on databases lacking those
			// columns.
			var (
				publicKey     string
				keyStatus     string
				identityStat  string
				bindingStatus string
				trustStatus   string
				fingerprint   string
				revokedAt     sql.NullTime
				expiresAt     sql.NullTime
			)
			err = db.QueryRowContext(r.Context(), `
			SELECT COALESCE(gi.public_key_pem, ''), COALESCE(gi.key_status, ''),
			       COALESCE(gi.status, ''), COALESCE(gi.binding_status, ''),
			       COALESCE(gi.trust_status, ''), COALESCE(gi.fingerprint, ''),
			       gi.revoked_at, gi.expires_at
			FROM gateway_identities gi
			WHERE gi.gateway_id = ?
		`, gatewayID).Scan(&publicKey, &keyStatus, &identityStat, &bindingStatus, &trustStatus, &fingerprint, &revokedAt, &expiresAt)
			if err != nil {
				if err == sql.ErrNoRows {
					failure("GATEWAY_SIGNATURE_UNKNOWN_GATEWAY", "gateway is not enrolled")
				} else {
					failure("GATEWAY_SIGNATURE_LOOKUP_FAILED", "failed to query gateway identity")
				}
				return
			}
			if publicKey == "" {
				failure("GATEWAY_SIGNATURE_KEY_UNAVAILABLE", "gateway public key is missing")
				return
			}
			if keyStatus == "REVOKED" {
				failure("GATEWAY_SIGNATURE_KEY_REVOKED", "gateway public key is revoked")
				return
			}
			if identityStat != "ACTIVE" {
				failure("GATEWAY_SIGNATURE_IDENTITY_NOT_ACTIVE", fmt.Sprintf("gateway identity status is %s, requires ACTIVE", identityStat))
				return
			}
			if bindingStatus != "ACTIVE" && bindingStatus != "BOUND" {
				// OWNER DEC-07 compat window: the GatewayBindingState namespace
				// writes BOUND (never ACTIVE) since up113; readers accept both
				// until the legacy alias is fully retired.
				failure("GATEWAY_SIGNATURE_BINDING_NOT_ACTIVE", "gateway binding status is not ACTIVE/BOUND")
				return
			}
			if trustStatus != "VERIFIED" {
				failure("GATEWAY_SIGNATURE_TRUST_NOT_VERIFIED", "gateway trust status is not VERIFIED")
				return
			}
			if revokedAt.Valid {
				failure("GATEWAY_SIGNATURE_REVOKED", "gateway identity has been revoked")
				return
			}
			if expiresAt.Valid && expiresAt.Time.Before(time.Now()) {
				failure("GATEWAY_SIGNATURE_EXPIRED", "gateway identity key has expired")
				return
			}
			// Fingerprint gate: the stored fingerprint MUST match the fingerprint
			// recomputed from the stored public key. This blocks a substituted key
			// that parses cleanly but does not match the enrolled fingerprint.
			if fingerprint != "" {
				expected, ferr := computeFingerprintFromPublicKeyString(publicKey)
				if ferr != nil {
					failure("GATEWAY_SIGNATURE_KEY_INVALID", "failed to compute gateway public key fingerprint: "+ferr.Error())
					return
				}
				if expected != fingerprint {
					failure("GATEWAY_SIGNATURE_FINGERPRINT_MISMATCH", "gateway public key fingerprint does not match registered value")
					return
				}
			}

			pub, err := crypto.ParseGatewayPublicKey(publicKey)
			if err != nil {
				failure("GATEWAY_SIGNATURE_KEY_INVALID", "stored gateway public key is invalid")
				return
			}

			// Read the request body to compute its hash; restore it for the
			// downstream handler.
			bodyBytes, err := io.ReadAll(r.Body)
			if err != nil {
				failure("GATEWAY_SIGNATURE_BODY_READ_FAILED", "failed to read request body")
				return
			}
			_ = r.Body.Close()
			r.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			bodyHash := sha256Hex(string(bodyBytes))

			signingBase := crypto.RequestSigningBase(
				r.Method,
				r.URL.Path,
				bodyHash,
				vehicleID,
				gatewayID,
				identityID,
				timestamp,
				nonce,
			)
			if err := crypto.VerifyGatewaySignature(pub, signingBase, signature); err != nil {
				failure("GATEWAY_SIGNATURE_INVALID", "signature verification failed")
				return
			}

			ctx := context.WithValue(r.Context(), GatewaySignatureContextKey{}, VerifiedGatewayIdentity{
				VehicleID:  vehicleID,
				GatewayID:  gatewayID,
				IdentityID: identityID,
				Nonce:      nonce,
				Timestamp:  timestamp,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// VerifiedGatewayFromContext returns the identity verified by the
// GatewaySignature middleware, or the zero value if the middleware did not
// run on this request.
func VerifiedGatewayFromContext(ctx context.Context) (VerifiedGatewayIdentity, bool) {
	v, ok := ctx.Value(GatewaySignatureContextKey{}).(VerifiedGatewayIdentity)
	return v, ok
}

// computeFingerprintFromPublicKeyString computes the fingerprint from a public
// key string, choosing the algorithm based on the key format:
//   - AEGIS-ECDH-P256: prefix → SHA256 of the full AEGIS string (legacy)
//   - PEM (-----BEGIN) → SHA256 of the SPKI DER bytes (standard v1)
//
// This matches how gateway_identities.fingerprint is populated during
// enrollment and by migration up50 (backfilled from public_key_fingerprint).
func computeFingerprintFromPublicKeyString(publicKey string) (string, error) {
	if publicKey == "" {
		return "", fmt.Errorf("empty public key")
	}
	if strings.HasPrefix(publicKey, protocol.GatewayPublicKeyPrefix) {
		return protocol.FingerprintFromAegisString(publicKey), nil
	}
	if strings.HasPrefix(publicKey, "-----BEGIN") {
		fp, err := protocol.FingerprintFromPEM([]byte(publicKey))
		if err != nil {
			return "", fmt.Errorf("fingerprint from PEM: %w", err)
		}
		return fp, nil
	}
	// Unknown format — fall back to SHA256 of the raw string so the gate
	// still enforces consistency rather than silently skipping.
	return protocol.FingerprintFromAegisString(publicKey), nil
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// claimNonce inserts the nonce hash into nonce_records. Returns true when the
// nonce was previously unseen (insert succeeded), false when it was already
// recorded (unique constraint violation => replay attempt).
func claimNonce(ctx context.Context, db *sql.DB, gatewayID, nonceHash string) bool {
	if db == nil {
		return true
	}
	expiresAt := time.Now().UTC().Add(gatewaySignatureFreshness * 2)
	_, err := db.ExecContext(ctx, `
		INSERT INTO nonce_records (nonce_hash, gateway_id, action, status, expires_at, created_at)
		VALUES (?, ?, 'request_signature', 'USED', ?, NOW())
	`, nonceHash, gatewayID, expiresAt)
	if err == nil {
		return true
	}
	// Treat duplicate-key errors as replay. We do not depend on a specific
	// driver error type here so that the middleware works with both MySQL and
	// in-memory test stubs.
	slog.Warn("gateway signature: nonce replay detected",
		"gateway_id", gatewayID,
		"nonce_hash", nonceHash,
		"error", err.Error(),
	)
	return false
}

// recordSignatureFailure writes a security audit entry to operator_audit_logs
// describing the verification failure. Errors are logged but never bubble up
// to the caller — the middleware has already decided to reject the request.
//
// SCHEMA NOTE: this INSERT references operator_audit_logs columns
// (gateway_id, vehicle_id, identity_id, error_code) that are added by a
// separate migration. Until that migration runs, the INSERT will fail on
// databases lacking those columns; the failure is logged at WARN level and
// does not affect the rejection decision.
func recordSignatureFailure(ctx context.Context, db *sql.DB, r *http.Request, code, message string) {
	if db == nil {
		return
	}
	gatewayID := r.Header.Get(HeaderGatewayID)
	vehicleID := r.Header.Get(HeaderVehicleID)
	identityID := r.Header.Get(HeaderIdentityID)
	_, err := db.ExecContext(ctx, `
		INSERT INTO operator_audit_logs
			(action, status, gateway_id, vehicle_id, identity_id, error_code, reason, request_method, request_path, request_ip, created_at)
		VALUES (?, 'FAILURE', ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`, "gateway_signature_verify", gatewayID, vehicleID, identityID, code, message, r.Method, r.URL.Path, r.RemoteAddr)
	if err != nil {
		slog.Warn("gateway signature: failed to write audit log",
			"error", err.Error(),
			"code", code,
		)
	}
}

