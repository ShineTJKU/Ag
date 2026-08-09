package canonical

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"
)

// SignedOperationEnvelope is the AegisTrust V2.9.2 P0-1 unify-signing
// contract shared by OTA / Digital Key / V2X. It ties one business request
// (operation_id) to a canonical, signable payload so the closed-loop
// auditors can rebuild the responsibility chain from an operation_id alone.
//
// This object is an audit-association + signing contract, NOT a new
// authority: it references canonical identities / actions / payloads but
// does not itself mint any authorization fact (see AegisTrust V2.9.2 §97).
//
// Signed fields are those present in Encode()/CanonicalHash(): every field
// except Algorithm and Signature participates in the canonical digest.
const (
	OperationProtocolVersion = "v1"    // signed envelope schema version
	OperationAlgoECDSAP256    = "ECDSA_P256" // sole allowed signing algorithm
	OperationDomainOTA        = "OTA"
	OperationDomainDigitalKey = "DIGITAL_KEY"
	OperationDomainV2X        = "V2X"
)

type SignedOperationEnvelope struct {
	ProtocolVersion string // "v1"
	OperationID     string // canonical operation_id (64 hex = 32 bytes)
	ActorIdentityID string // executing actor
	VehicleID       string
	GatewayID       string
	KeyID           string
	BusinessDomain  string // OTA | DIGITAL_KEY | V2X
	Action          string // e.g. firmware_install, unlock, v2x_report
	ResourceID      string // operation target / scope
	IssuedAt        int64  // monotonic seconds
	ExpiresAt       int64  // expiry seconds
	Nonce           string // replay protection
	PayloadDigest   string // sha256_hex(canonical_json(payload))
	// RM2 (RM2-D2 §37) extension fields. Optional on protocol v1 so existing
	// v2.9.2 envelopes stay valid; when set they participate in the canonical
	// digest (protocol compatibility, RM2-00B §2.2).
	OperationKeyID   string // RM2 §37 operation key id (actor signing key)
	KeyStateSequence int64  // RM2 §37 key state sequence ref into control state; 0 = unset
	CapabilityEpoch  int64  // RM2 §37 capability epoch the envelope is bound to; 0 = unset
	Algorithm        string // ECDSA_P256 (informational; not part of digest)
	Signature        []byte // DER-encoded ECDSA P-256, low-S normalized
}

// SignedOperationParams returns the envelope parameters used to hash the
// canonical operation envelope (domain + deterministic schema id).
func SignedOperationParams() (EnvelopeParams, error) {
	sid := sha256.Sum256([]byte("AEGIS:SIGNED-OPERATION:v1\000v1"))
	return EnvelopeParams{
		Domain:        "AEGIS:OPERATION:v1",
		SchemaID:      sid[:],
		SchemaVersion: 1,
		AlgorithmID:   AlgoSHA256,
	}, nil
}

// Validate performs structural validation of the non-signature fields
// (canonical form + required presence + domain enum). It rejects
// non-canonical operation_id / nonce / payload forms fail-closed.
func (e *SignedOperationEnvelope) Validate() error {
	if e.ProtocolVersion != OperationProtocolVersion {
		return fmt.Errorf("signed-op: unsupported protocol_version %q (allowlist: %q)", e.ProtocolVersion, OperationProtocolVersion)
	}
	op, err := HexToBytes(e.OperationID)
	if err != nil {
		return fmt.Errorf("signed-op: operation_id: %w", err)
	}
	if len(op) != 32 {
		return fmt.Errorf("signed-op: operation_id must be 32 bytes, got %d", len(op))
	}
	switch e.BusinessDomain {
	case OperationDomainOTA, OperationDomainDigitalKey, OperationDomainV2X:
	default:
		return fmt.Errorf("signed-op: unsupported business_domain %q (OTA|DIGITAL_KEY|V2X)", e.BusinessDomain)
	}
	if e.ActorIdentityID == "" || e.VehicleID == "" || e.GatewayID == "" {
		return fmt.Errorf("signed-op: actor_identity_id/vehicle_id/gateway_id are required")
	}
	if e.Action == "" {
		return fmt.Errorf("signed-op: action is required")
	}
	if e.Nonce == "" {
		return fmt.Errorf("signed-op: nonce is required")
	}
	if e.IssuedAt <= 0 {
		return fmt.Errorf("signed-op: issued_at must be > 0")
	}
	if e.ExpiresAt > 0 && e.ExpiresAt < e.IssuedAt {
		return fmt.Errorf("signed-op: expires_at < issued_at")
	}
	if _, err := hex.DecodeString(strings.TrimPrefix(e.PayloadDigest, "0x")); err != nil {
		return fmt.Errorf("signed-op: payload_digest not hex: %w", err)
	}
	return nil
}

// Encode renders the signed envelope to canonical CBOR bytes. Fields are
// emitted in map form so canonical sort applies (V-CANON-002); Algorithm and
// Signature are intentionally excluded from the digest (they authenticate it).
func (e *SignedOperationEnvelope) Encode() ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	fields := map[string][]byte{
		"protocol_version": EncodeText(e.ProtocolVersion),
		"operation_id":     EncodeBytes32(e.OperationID),
		"actor_identity_id": EncodeText(e.ActorIdentityID),
		"vehicle_id":       EncodeText(e.VehicleID),
		"gateway_id":       EncodeText(e.GatewayID),
		"key_id":           EncodeText(e.KeyID),
		"business_domain":  EncodeText(e.BusinessDomain),
		"action":           EncodeText(e.Action),
		"resource_id":      EncodeText(e.ResourceID),
		"issued_at":        EncodeUint(uint64(e.IssuedAt)),
		"nonce":            EncodeText(e.Nonce),
		"payload_digest":   EncodeBytes32(e.PayloadDigest),
	}
	if e.ExpiresAt > 0 {
		fields["expires_at"] = EncodeUint(uint64(e.ExpiresAt))
	}
	// RM2 extension fields (RM2-D2 §37) participate in the digest only when set,
	// preserving protocol v1 backward compatibility.
	if e.OperationKeyID != "" {
		fields["operation_key_id"] = EncodeText(e.OperationKeyID)
	}
	if e.KeyStateSequence > 0 {
		fields["key_state_sequence"] = EncodeUint(uint64(e.KeyStateSequence))
	}
	if e.CapabilityEpoch > 0 {
		fields["capability_epoch"] = EncodeUint(uint64(e.CapabilityEpoch))
	}
	return Object(fields), nil
}

// CanonicalHash returns the HashEnvelope digest over Encode() plus the
// canonical envelope parameters. This is the value signed / verified.
func (e *SignedOperationEnvelope) CanonicalHash() ([]byte, error) {
	payload, err := e.Encode()
	if err != nil {
		return nil, err
	}
	params, err := SignedOperationParams()
	if err != nil {
		return nil, err
	}
	return params.Digest(payload), nil
}

// Sign produces a DER-encoded ECDSA P-256 signature over the CanonicalHash,
// low-S normalized (s <= n/2), and stores it on the envelope.
func (e *SignedOperationEnvelope) Sign(priv *ecdsa.PrivateKey) error {
	hash, err := e.CanonicalHash()
	if err != nil {
		return err
	}
	r, s, err := ecdsa.Sign(rand.Reader, priv, hash)
	if err != nil {
		return fmt.Errorf("signed-op: ecdsa sign: %w", err)
	}
	if s.Cmp(nAmover2) > 0 {
		s = new(big.Int).Sub(priv.Curve.Params().N, s)
	}
	der, err := asn1.Marshal(struct{ R, S *big.Int }{r, s})
	if err != nil {
		return fmt.Errorf("signed-op: marshal DER: %w", err)
	}
	e.Signature = der
	return nil
}

var nAmover2 = new(big.Int).Rsh(elliptic.P256().Params().N, 1)

// SignDER returns the DER signature produced by Sign (convenience).
func (e *SignedOperationEnvelope) SignDER(priv *ecdsa.PrivateKey) ([]byte, error) {
	if err := e.Sign(priv); err != nil {
		return nil, err
	}
	return e.Signature, nil
}

// VerifyAuthenticated checks the DER signature:
//   - algorithm allowlist must contain the envelope's Algorithm
//   - low-S enforced: high-S signatures are always rejected
//   - ECDSA Verify on the canonical hash
func (e *SignedOperationEnvelope) VerifyAuthenticated(pub *ecdsa.PublicKey) (bool, error) {
	if e.Algorithm != OperationAlgoECDSAP256 {
		return false, fmt.Errorf("signed-op: algorithm %q not in allowlist", e.Algorithm)
	}
	if len(e.Signature) == 0 {
		return false, fmt.Errorf("signed-op: missing signature")
	}
	hash, err := e.CanonicalHash()
	if err != nil {
		return false, err
	}
	var sig struct{ R, S *big.Int }
	if _, err := asn1.Unmarshal(e.Signature, &sig); err != nil {
		return false, fmt.Errorf("signed-op: malformed DER: %w", err)
	}
	if sig.R == nil || sig.S == nil || sig.R.Sign() <= 0 || sig.S.Sign() <= 0 {
		return false, fmt.Errorf("signed-op: r/s must be in (0, n)")
	}
	// low-S mandatory (team rule: high-S DENY)
	if sig.S.Cmp(nAmover2) > 0 {
		return false, fmt.Errorf("signed-op: high-S signature rejected")
	}
	if e.ExpiresAt > 0 && time.Now().Unix() > e.ExpiresAt {
		return false, fmt.Errorf("signed-op: envelope expired")
	}
	return ecdsa.Verify(pub, hash, sig.R, sig.S), nil
}
