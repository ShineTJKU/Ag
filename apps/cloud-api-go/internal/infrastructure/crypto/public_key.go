package crypto

import (
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"

	"aegisdrive/cloud-api-go/internal/protocol"
)

// This file provides canonical public-key normalization shared by the
// enrollment path (handlers), the outbox chain-registration worker and the
// governance manual-registration path. It guarantees that:
//
//   - only real, parseable ECDSA P-256 public keys are accepted (no
//     FINGERPRINT_ONLY / PayloadHash / arbitrary string substitutions);
//   - the fingerprint is always recomputed server-side and compared against
//     the declared value (never trusted blindly);
//   - the on-chain publicKeyPem is a canonical SPKI PEM of the real key;
//   - the on-chain publicKeyHash is the server-computed fingerprint.
//
// Fingerprint algorithm is format-dependent to stay byte-compatible with the
// C++ gateway (which currently emits SHA256("AEGIS-ECDH-P256:"+base64(SEC1)))
// and with the middleware's computeFingerprintFromPublicKeyString:
//
//   - AEGIS-ECDH-P256:<base64 SEC1>  -> SHA256 of the full AEGIS string (legacy)
//   - PEM (SPKI)                     -> SHA256 of the SPKI DER bytes (standard v1)
//   - raw hex SEC1                   -> SHA256 of the SPKI DER bytes (standard v1)

// NormalizePublicKey parses a gateway public key into an ECDSA P-256 key and
// returns:
//
//   - key:        the parsed *ecdsa.PublicKey (curve P-256 enforced);
//   - fingerprint: the server-computed fingerprint (64 lowercase hex chars);
//   - pemSPKI:    the canonical PEM encoding of the SPKI DER (for on-chain
//     publicKeyPem);
//   - err:        non-nil for empty / malformed / unsupported keys.
func NormalizePublicKey(pubKeyStr string) (*ecdsa.PublicKey, string, string, error) {
	key, err := ParseGatewayPublicKey(pubKeyStr)
	if err != nil {
		return nil, "", "", err
	}
	fingerprint, err := FingerprintForFormat(key, pubKeyStr)
	if err != nil {
		return nil, "", "", err
	}
	pemSPKI, err := MarshalSPKIPEM(key)
	if err != nil {
		return nil, "", "", err
	}
	return key, fingerprint, pemSPKI, nil
}

// FingerprintForFormat computes the fingerprint for a parsed key, choosing the
// algorithm from the original string format so it matches what the C++
// gateway and the request-signature middleware compute.
func FingerprintForFormat(key *ecdsa.PublicKey, original string) (string, error) {
	if strings.HasPrefix(original, protocol.GatewayPublicKeyPrefix) {
		return protocol.FingerprintAegisECDHP256SEC1(key)
	}
	// PEM and raw-hex SEC1 forms both canonicalize to SPKI DER.
	return protocol.FingerprintSPKIDER(key)
}

// MarshalSPKIPEM encodes a public key as a PEM "PUBLIC KEY" block (SPKI DER).
func MarshalSPKIPEM(key *ecdsa.PublicKey) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		return "", fmt.Errorf("marshal SPKI DER: %w", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})), nil
}

// FingerprintMatches reports whether the declared fingerprint equals the
// server-computed one (case-insensitive hex comparison).
func FingerprintMatches(declared, computed string) bool {
	return strings.EqualFold(strings.TrimSpace(declared), strings.TrimSpace(computed))
}

// IsFingerprintOnly reports whether a stored identity value is a
// FINGERPRINT_ONLY placeholder instead of a real public key.
func IsFingerprintOnly(publicKeyPem string) bool {
	return strings.HasPrefix(publicKeyPem, "FINGERPRINT_ONLY:")
}

// IsVerifiablePublicKey reports whether the stored value is a real public key
// that can be parsed (i.e. not a placeholder and not a bare fingerprint hash).
func IsVerifiablePublicKey(publicKeyPem string) bool {
	if publicKeyPem == "" || IsFingerprintOnly(publicKeyPem) {
		return false
	}
	// Bare 64-char hex values were legacy "fingerprint stored in key column"
	// rows; they are not keys.
	if len(publicKeyPem) == 64 {
		if _, err := hex.DecodeString(publicKeyPem); err == nil {
			return false
		}
	}
	_, err := ParseGatewayPublicKey(publicKeyPem)
	return err == nil
}

// AegisPublicKeyFromSEC1 encodes an uncompressed SEC1 point as the legacy
// AEGIS-ECDH-P256:<base64> string. Kept for tests and legacy interop.
func AegisPublicKeyFromSEC1(sec1 []byte) string {
	return protocol.GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1)
}

var errNoKey = errors.New("crypto: empty public key")
