package crypto

import (
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
)

const GatewayWrapPublicKeyPrefix = "AEGIS-ECDH-P256:"

type GatewayWrappedKey struct {
	Algorithm               string
	EphemeralPublicKeyB64   string
	WrappedForGatewayKeyB64 string
	WrapNonceHex            string
	WrapAuthTagHex          string
}

func FingerprintGatewayPublicKey(publicKey string) string {
	sum := sha256.Sum256([]byte(publicKey))
	return fmt.Sprintf("%x", sum[:])
}

func IsGatewayWrappingPublicKey(publicKey string) bool {
	return strings.HasPrefix(publicKey, GatewayWrapPublicKeyPrefix)
}

func WrapDataKeyForGateway(dataKey []byte, gatewayPublicKey, gatewayID, releaseID string) (*GatewayWrappedKey, error) {
	raw := strings.TrimPrefix(gatewayPublicKey, GatewayWrapPublicKeyPrefix)
	publicSEC1, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("gateway wrap: decode gateway public key: %w", err)
	}
	if len(publicSEC1) != 65 || publicSEC1[0] != 0x04 {
		return nil, fmt.Errorf("gateway wrap: expected uncompressed P-256 public key")
	}

	curve := ecdh.P256()
	gatewayPublic, err := curve.NewPublicKey(publicSEC1)
	if err != nil {
		return nil, fmt.Errorf("gateway wrap: parse gateway public key: %w", err)
	}
	ephemeralPrivate, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("gateway wrap: generate ephemeral key: %w", err)
	}
	sharedSecret, err := ephemeralPrivate.ECDH(gatewayPublic)
	if err != nil {
		return nil, fmt.Errorf("gateway wrap: derive shared secret: %w", err)
	}

	wrapKey := deriveGatewayWrapKey(sharedSecret, gatewayID, releaseID)
	wrapped, nonce, tag, err := AESGCMEncrypt(dataKey, wrapKey)
	if err != nil {
		return nil, fmt.Errorf("gateway wrap: encrypt data key: %w", err)
	}

	return &GatewayWrappedKey{
		Algorithm:               "ECDH-P256+AES-256-GCM",
		EphemeralPublicKeyB64:   base64.StdEncoding.EncodeToString(ephemeralPrivate.PublicKey().Bytes()),
		WrappedForGatewayKeyB64: base64.StdEncoding.EncodeToString(wrapped),
		WrapNonceHex:            fmt.Sprintf("%x", nonce),
		WrapAuthTagHex:          fmt.Sprintf("%x", tag),
	}, nil
}

func deriveGatewayWrapKey(sharedSecret []byte, gatewayID, releaseID string) []byte {
	context := []byte("AegisDrive OTA Gateway Key Wrap v1|" + gatewayID + "|" + releaseID)
	material := make([]byte, 0, len(sharedSecret)+len(context))
	material = append(material, sharedSecret...)
	material = append(material, context...)
	sum := sha256.Sum256(material)
	return sum[:]
}
