package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"aegisdrive/cloud-api-go/internal/protocol"
)

// GatewayPublicKeyPrefix is the prefix used by the C++ gateway when serialising
// its P-256 public key as "AEGIS-ECDH-P256:<base64(0x04||X||Y)>".
const GatewayPublicKeyPrefix = protocol.GatewayPublicKeyPrefix

// SignatureAlgorithm is the algorithm identifier expected in the
// X-Aegis-Signature-Algorithm request header.
const SignatureAlgorithm = protocol.SignatureAlgorithmECDSA

// ProofOfPossessionSigningBase delegates to the shared protocol library so
// there is a single source of truth for the AEGIS-SIGN-V1 signing base format.
// Deprecated: use protocol.ProofOfPossessionSigningBase directly in new code.
func ProofOfPossessionSigningBase(vehicleID, gatewayID, fingerprint, pairingToken, nonce string) string {
	return protocol.ProofOfPossessionSigningBase(vehicleID, gatewayID, fingerprint, pairingToken, nonce)
}

// RequestSigningBase delegates to the shared protocol library so there is a
// single source of truth for the AEGIS-SIGN-V1 signing base format.
// Deprecated: use protocol.RequestSigningBase directly in new code.
func RequestSigningBase(method, path, bodyHash, vehicleID, gatewayID, identityID, timestamp, nonce string) string {
	return protocol.RequestSigningBase(method, path, bodyHash, vehicleID, gatewayID, identityID, timestamp, nonce)
}

// ParseGatewayPublicKey parses the "AEGIS-ECDH-P256:<base64(0x04||X||Y)>" form
// produced by the C++ gateway. It also accepts PEM-encoded EC P-256 PUBLIC KEY
// blocks and raw SEC1 uncompressed bytes as fallbacks.
func ParseGatewayPublicKey(pubKeyStr string) (*ecdsa.PublicKey, error) {
	if pubKeyStr == "" {
		return nil, errors.New("gateway signature: empty public key")
	}

	// Preferred form: AEGIS-ECDH-P256:<base64 SEC1 uncompressed>.
	if strings.HasPrefix(pubKeyStr, GatewayPublicKeyPrefix) {
		raw := strings.TrimPrefix(pubKeyStr, GatewayPublicKeyPrefix)
		decoded, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, fmt.Errorf("gateway signature: decode base64 public key: %w", err)
		}
		return parseSEC1P256(decoded)
	}

	// PEM fallback.
	if strings.HasPrefix(pubKeyStr, "-----BEGIN") {
		block, _ := pem.Decode([]byte(pubKeyStr))
		if block == nil {
			return nil, errors.New("gateway signature: invalid PEM public key")
		}
		pubAny, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("gateway signature: parse PKIX public key: %w", err)
		}
		pub, ok := pubAny.(*ecdsa.PublicKey)
		if !ok {
			return nil, errors.New("gateway signature: PKIX key is not ECDSA")
		}
		if pub.Curve != elliptic.P256() {
			return nil, errors.New("gateway signature: PKIX key is not P-256")
		}
		return pub, nil
	}

	// Raw hex SEC1 fallback (rare, mostly tests).
	if hexBytes, err := hex.DecodeString(pubKeyStr); err == nil && len(hexBytes) == 65 && hexBytes[0] == 0x04 {
		return parseSEC1P256(hexBytes)
	}

	return nil, errors.New("gateway signature: unsupported public key format")
}

func parseSEC1P256(sec1 []byte) (*ecdsa.PublicKey, error) {
	if len(sec1) != 65 || sec1[0] != 0x04 {
		return nil, fmt.Errorf("gateway signature: expected 65-byte uncompressed P-256 public key, got %d bytes", len(sec1))
	}
	x := new(big.Int).SetBytes(sec1[1:33])
	y := new(big.Int).SetBytes(sec1[33:65])
	curve := elliptic.P256()
	if !curve.IsOnCurve(x, y) {
		return nil, errors.New("gateway signature: P-256 public key point is not on curve")
	}
	return &ecdsa.PublicKey{Curve: curve, X: x, Y: y}, nil
}

// VerifyGatewaySignature verifies an ECDSA P-256 SHA-256 signature over the
// supplied signing base. The signature must be hex-encoded ASN.1 DER
// (the format produced by Windows BCryptSignHash for ECDSA and by Go's
// ecdsa.SignASN1).
func VerifyGatewaySignature(pubKey *ecdsa.PublicKey, signingBase string, sigHex string) error {
	if pubKey == nil {
		return errors.New("gateway signature: nil public key")
	}
	if pubKey.Curve != elliptic.P256() {
		return errors.New("gateway signature: public key is not P-256")
	}
	sigBytes, err := hex.DecodeString(strings.TrimSpace(sigHex))
	if err != nil {
		return fmt.Errorf("gateway signature: decode signature hex: %w", err)
	}
	digest := sha256.Sum256([]byte(signingBase))
	if !ecdsa.VerifyASN1(pubKey, digest[:], sigBytes) {
		return errors.New("gateway signature: verification failed")
	}
	return nil
}

// SignGatewaySignature is a test/CLI helper that signs a signing base with a
// P-256 private key and returns the hex-encoded ASN.1 DER signature.
func SignGatewaySignature(privKey *ecdsa.PrivateKey, signingBase string) (string, error) {
	if privKey == nil {
		return "", errors.New("gateway signature: nil private key")
	}
	if privKey.Curve != elliptic.P256() {
		return "", errors.New("gateway signature: private key is not P-256")
	}
	digest := sha256.Sum256([]byte(signingBase))
	sig, err := ecdsa.SignASN1(rand.Reader, privKey, digest[:])
	if err != nil {
		return "", fmt.Errorf("gateway signature: sign: %w", err)
	}
	return hex.EncodeToString(sig), nil
}

// VerifyProofOfPossession verifies the proof-of-possession signature submitted
// during gateway enrollment. The signing base is:
//
//	vehicle_id|gateway_id|public_key_fingerprint|pairing_token|nonce
//
// where pairing_token is the plaintext enrollment token supplied by the
// gateway. The signature is verified against the gateway-provided public key.
func VerifyProofOfPossession(pubKeyStr, vehicleID, gatewayID, fingerprint, pairingToken, nonce, sigHex string) error {
	pub, err := ParseGatewayPublicKey(pubKeyStr)
	if err != nil {
		return fmt.Errorf("proof of possession: %w", err)
	}
	if strings.TrimSpace(nonce) == "" {
		return errors.New("proof of possession: empty nonce")
	}
	if strings.TrimSpace(sigHex) == "" {
		return errors.New("proof of possession: empty signature")
	}
	signingBase := ProofOfPossessionSigningBase(vehicleID, gatewayID, fingerprint, pairingToken, nonce)
	if err := VerifyGatewaySignature(pub, signingBase, sigHex); err != nil {
		return fmt.Errorf("proof of possession: %w", err)
	}
	return nil
}
