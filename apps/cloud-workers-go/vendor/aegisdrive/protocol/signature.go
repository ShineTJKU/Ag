package protocol

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// Request signature header names — see aegisdrive_protocol_contract_v1.md §5.2.
const (
	HeaderProtocolVersion = "X-Aegis-Protocol-Version"
	HeaderVehicleID       = "X-Aegis-Vehicle-Id"
	HeaderGatewayID       = "X-Aegis-Gateway-Id"
	HeaderIdentityID      = "X-Aegis-Identity-Id"
	HeaderKeyID           = "X-Aegis-Key-Id"
	HeaderTimestamp       = "X-Aegis-Timestamp"
	HeaderNonce           = "X-Aegis-Nonce"
	HeaderBodyHash        = "X-Aegis-Body-Hash"
	HeaderSignature       = "X-Aegis-Signature"
	HeaderSigAlgorithm    = "X-Aegis-Signature-Algorithm"
)

// RequestSigningBase builds the AEGIS-SIGN-V1 canonical signing base string:
//
//	method|path|body_hash|vehicle_id|gateway_id|identity_id|timestamp|nonce
//
// This is the authoritative Go implementation. It MUST stay byte-for-byte
// identical to the C++ GatewayIdentityManager::sign_request signing base
// (gateway_identity_manager.cpp:550-560) and to
// cloud-api-go/internal/infrastructure/crypto.RequestSigningBase.
//
// Per contract §5.1, key_id is carried in a header only and is NOT part of
// the v1 signing base.
func RequestSigningBase(method, path, bodyHash, vehicleID, gatewayID, identityID, timestamp, nonce string) string {
	return strings.Join([]string{
		method,
		path,
		bodyHash,
		vehicleID,
		gatewayID,
		identityID,
		timestamp,
		nonce,
	}, "|")
}

// ProofOfPossessionSigningBase builds the enrollment proof-of-possession
// canonical signing base string:
//
//	vehicle_id|gateway_id|public_key_fingerprint|pairing_token|nonce
//
// MUST match C++ GatewayIdentityManager::prove_possession
// (gateway_identity_manager.cpp:592-606).
func ProofOfPossessionSigningBase(vehicleID, gatewayID, fingerprint, pairingToken, nonce string) string {
	return strings.Join([]string{
		vehicleID,
		gatewayID,
		fingerprint,
		pairingToken,
		nonce,
	}, "|")
}

// BodyHash computes the request body hash for AEGIS-SIGN-V1:
//
//	sha256_hex(canonical_json(body))
//
// body is first canonicalized per contract §4, then SHA256'd. The result is
// lowercase hex. This is the value placed in X-Aegis-Body-Hash and fed into
// RequestSigningBase.
//
// v may be any JSON-marshalable value, raw json.RawMessage, or a string
// already in canonical form. For raw bytes / strings, wrap them yourself:
//
//	hash, err := BodyHash(map[string]any{"vehicle_id": "V1"})
func BodyHash(v interface{}) (string, error) {
	canonical, err := CanonicalJSON(v)
	if err != nil {
		return "", fmt.Errorf("body hash: %w", err)
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}

// SHA256Hex is the shared lowercase-hex SHA256 helper. All protocol hashes
// (body_hash, payload_hash, event_hash, merkle_root, fingerprint) MUST use
// lowercase hex encoding.
func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
