package protocol

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// ParseGatewayPublicKey parses the "AEGIS-ECDH-P256:<base64(0x04||X||Y)>" form
// produced by the C++ gateway. It also accepts PEM-encoded EC P-256 PUBLIC KEY
// blocks and raw SEC1 uncompressed bytes as fallbacks.
//
// This mirrors cloud-api-go/internal/infrastructure/crypto.ParseGatewayPublicKey
// so cloud-workers-go can verify evidence signatures without importing
// cloud-api-go (which would create an import cycle).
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

// p256N is the P-256 curve order n. p256NOver2 is n/2 - the low-S bound.
// A valid ECDSA P-256 signature MUST satisfy 0 < r < n and 0 < s <= n/2.
var (
	p256N      = elliptic.P256().Params().N
	p256NOver2 = new(big.Int).Rsh(new(big.Int).Set(p256N), 1)
)

// VerifyGatewaySignature verifies an ECDSA P-256 SHA-256 signature over the
// supplied signing base. The signature must be hex-encoded ASN.1 DER
// (the format produced by Windows BCryptSignHash for ECDSA and by Go's
// ecdsa.SignASN1).
//
// This mirrors cloud-api-go/internal/infrastructure/crypto.VerifyGatewaySignature
// to keep cloud-workers-go self-contained.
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
	if len(sigBytes) == 0 {
		return errors.New("gateway signature: empty signature")
	}
	// P0-6 (AegisTrust V2.9.2) low-S hardening: ecdsa.VerifyASN1 accepts a
	// malleated high-S twin (r, n-s). Decode the DER and enforce
	// 0 < r < n and 0 < s <= n/2 BEFORE the underlying curve verify.
	var sig struct{ R, S *big.Int }
	rest, err := asn1.Unmarshal(sigBytes, &sig)
	if err != nil {
		return fmt.Errorf("gateway signature: malformed DER: %w", err)
	}
	if len(rest) != 0 {
		return errors.New("gateway signature: non-canonical DER (trailing data)")
	}
	if sig.R == nil || sig.S == nil {
		return errors.New("gateway signature: malformed DER (missing r or s)")
	}
	if sig.R.Sign() <= 0 || sig.R.Cmp(p256N) >= 0 {
		return errors.New("gateway signature: r out of range (0 < r < n)")
	}
	if sig.S.Sign() <= 0 || sig.S.Cmp(p256N) >= 0 {
		return errors.New("gateway signature: s out of range (0 < s < n)")
	}
	if sig.S.Cmp(p256NOver2) > 0 {
		return errors.New("gateway signature: high-S signature rejected (low-S mandatory)")
	}
	digest := sha256.Sum256([]byte(signingBase))
	if !ecdsa.Verify(pubKey, digest[:], sig.R, sig.S) {
		return errors.New("gateway signature: verification failed")
	}
	return nil
}

// SignGatewaySignature signs the supplied signing base with an ECDSA P-256
// private key using SHA-256 and returns the hex-encoded ASN.1 DER signature.
// This is the inverse of VerifyGatewaySignature and is primarily used in tests
// and by gateway-side tooling.
func SignGatewaySignature(priv *ecdsa.PrivateKey, signingBase string) (string, error) {
	if priv == nil {
		return "", errors.New("gateway signature: nil private key")
	}
	if priv.Curve != elliptic.P256() {
		return "", errors.New("gateway signature: private key is not P-256")
	}
	digest := sha256.Sum256([]byte(signingBase))
	r, s, err := ecdsa.Sign(rand.Reader, priv, digest[:])
	if err != nil {
		return "", fmt.Errorf("gateway signature: sign: %w", err)
	}
	// P0-6: always emit low-S (s <= n/2) so the signer and verifier agree.
	if s.Cmp(p256NOver2) > 0 {
		s = new(big.Int).Sub(p256N, s)
	}
	der, err := asn1.Marshal(struct{ R, S *big.Int }{r, s})
	if err != nil {
		return "", fmt.Errorf("gateway signature: marshal DER: %w", err)
	}
	return hex.EncodeToString(der), nil
}
