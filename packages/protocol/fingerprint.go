package protocol

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"

	"crypto/ecdsa"
)

// Fingerprint algorithm identifiers — see aegisdrive_protocol_contract_v1.md §3.
const (
	// Standard v1 algorithm: SHA256 of the public key's SPKI DER bytes.
	FingerprintAlgorithmSPKIDER = "SHA256_SPKI_DER"

	// Legacy algorithm used by the C++ Gateway before SPKI DER support was
	// added: SHA256 of "AEGIS-ECDH-P256:" + base64(SEC1 uncompressed).
	// Kept for parity during the transition; new enrollments SHOULD use
	// FingerprintAlgorithmSPKIDER once the C++ side emits SPKI DER.
	FingerprintAlgorithmAegisECDHP256SEC1 = "SHA256_AEGIS_ECDH_P256_SEC1"

	// Public key format identifiers.
	PublicKeyFormatSPKIPem            = "SPKI_PEM"
	PublicKeyFormatAegisECDHP256SEC1  = "AEGIS_ECDH_P256_SEC1_BASE64"

	// GatewayPublicKeyPrefix is the legacy C++ prefix for the SEC1 base64 form.
	GatewayPublicKeyPrefix = "AEGIS-ECDH-P256:"
)

// FingerprintSPKIDER computes the standard v1 fingerprint:
// sha256_hex(SPKI_DER(public_key)).
//
// public_key must be an *ecdsa.PublicKey (P-256 in production). The key is
// re-marshaled to SPKI DER via x509.MarshalPKIXPublicKey to guarantee a
// canonical encoding regardless of how the caller obtained the key.
func FingerprintSPKIDER(publicKey any) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return "", fmt.Errorf("fingerprint: marshal SPKI DER: %w", err)
	}
	sum := sha256.Sum256(der)
	return hex.EncodeToString(sum[:]), nil
}

// FingerprintAegisECDHP256SEC1 computes the legacy fingerprint that the C++
// Gateway currently emits:
// sha256_hex("AEGIS-ECDH-P256:" + base64(0x04 || X || Y)).
//
// This MUST match gateway_identity_manager.cpp::sha256_hex(public_key) where
// public_key = GatewayPublicKeyPrefix + base64_encode_profile(sec1).
//
// publicKey must be an *ecdsa.PublicKey on curve P-256.
func FingerprintAegisECDHP256SEC1(publicKey *ecdsa.PublicKey) (string, error) {
	sec1, err := marshalSEC1Uncompressed(publicKey)
	if err != nil {
		return "", err
	}
	aegis := GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1)
	sum := sha256.Sum256([]byte(aegis))
	return hex.EncodeToString(sum[:]), nil
}

// FingerprintFromAegisString computes the legacy fingerprint from a public
// key string already in the "AEGIS-ECDH-P256:" + base64(SEC1) form. This is
// the path used when the Gateway sends its public_key string directly.
//
// It is the Go parity of C++ sha256_hex(public_key).
func FingerprintFromAegisString(aegisPublicKey string) string {
	sum := sha256.Sum256([]byte(aegisPublicKey))
	return hex.EncodeToString(sum[:])
}

// FingerprintFromPEM parses a PEM-encoded SPKI public key and computes the
// standard v1 fingerprint (SHA256 of SPKI DER). Returns an error if the PEM
// block is not a PUBLIC KEY.
func FingerprintFromPEM(pemBytes []byte) (string, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return "", fmt.Errorf("fingerprint: PEM decode: no block found")
	}
	if block.Type != "PUBLIC KEY" {
		return "", fmt.Errorf("fingerprint: PEM block type %q is not PUBLIC KEY", block.Type)
	}
	sum := sha256.Sum256(block.Bytes)
	return hex.EncodeToString(sum[:]), nil
}

// FingerprintPair is the (algorithm, fingerprint) tuple that MUST be compared
// together. Comparing fingerprint alone across algorithms is forbidden by
// the contract §3.3.
type FingerprintPair struct {
	Algorithm string
	Fingerprint string
}

// Equal reports whether two fingerprint pairs identify the same key under the
// same algorithm. Different algorithms never compare equal even if the hex
// strings happen to match.
func (p FingerprintPair) Equal(other FingerprintPair) bool {
	return p.Algorithm == other.Algorithm && p.Fingerprint == other.Fingerprint
}

// marshalSEC1Uncompressed returns 0x04 || X(32) || Y(32) for a P-256 public key.
func marshalSEC1Uncompressed(pub *ecdsa.PublicKey) ([]byte, error) {
	if pub == nil || pub.Curve == nil {
		return nil, fmt.Errorf("fingerprint: nil public key")
	}
	// Use the standard library's elliptic.Marshal which produces the SEC1
	// uncompressed point format (0x04 || X || Y). For P-256 this is 65 bytes.
	x := pub.X.Bytes()
	y := pub.Y.Bytes()
	// P-256 field is 32 bytes; pad if needed.
	if len(x) != 32 || len(y) != 32 {
		// Fall back to elliptic.Marshal which handles padding.
		return marshalEllipticP256(pub), nil
	}
	out := make([]byte, 0, 65)
	out = append(out, 0x04)
	out = append(out, x...)
	out = append(out, y...)
	return out, nil
}

// marshalEllipticP256 is a thin wrapper for testability.
func marshalEllipticP256(pub *ecdsa.PublicKey) []byte {
	// crypto/ecdsa already imports elliptic via stdlib; we avoid importing
	// elliptic here to keep the dependency surface small. The fallback path
	// only triggers for non-standard key encodings.
	return append([]byte{0x04}, append(padTo(pub.X.Bytes(), 32), padTo(pub.Y.Bytes(), 32)...)...)
}

func padTo(b []byte, n int) []byte {
	if len(b) >= n {
		return b[:n]
	}
	out := make([]byte, n)
	copy(out[n-len(b):], b)
	return out
}
