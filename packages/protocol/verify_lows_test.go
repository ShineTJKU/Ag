package protocol

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"math/big"
	"testing"
)

// ============================================================================
// P0-6 (AegisTrust V2.9.2) low-S hardening tests for the mirrored
// VerifyGatewaySignature used by the evidence ingestion path (evidence/raw.go).
// Same acceptance contract as cloud-api-go gateway_signature test suite.
// ============================================================================

func TestP06Protocol_VerifyGatewaySignature_LowSAllowed(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	sec1 := elliptic.Marshal(elliptic.P256(), priv.X, priv.Y)
	pubStr := GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1)
	pub, err := ParseGatewayPublicKey(pubStr)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	base := RequestSigningBase("OTA_INSTALL", "evidence.raw", "h", "veh", "gw", "id", "1700000000", "42")
	sig, err := SignGatewaySignature(priv, base)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := VerifyGatewaySignature(pub, base, sig); err != nil {
		t.Fatalf("VALID_LOW_S must be ALLOWED: %v", err)
	}
}

func TestP06Protocol_VerifyGatewaySignature_HighSDenied(t *testing.T) {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	sec1 := elliptic.Marshal(elliptic.P256(), priv.X, priv.Y)
	pubStr := GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1)
	pub, _ := ParseGatewayPublicKey(pubStr)
	base := RequestSigningBase("OTA_INSTALL", "evidence.raw", "h", "veh", "gw", "id", "1700000000", "42")

	sigHex, err := SignGatewaySignature(priv, base)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	sigBytes, _ := hex.DecodeString(sigHex)
	var sig struct{ R, S *big.Int }
	if _, err := asn1.Unmarshal(sigBytes, &sig); err != nil {
		t.Fatalf("decode: %v", err)
	}
	nOver2 := new(big.Int).Rsh(elliptic.P256().Params().N, 1)
	if sig.S.Cmp(nOver2) > 0 {
		t.Fatalf("setup: signer must emit low-S")
	}
	highS := new(big.Int).Sub(elliptic.P256().Params().N, sig.S)
	der, _ := asn1.Marshal(struct{ R, S *big.Int }{sig.R, highS})
	highSSig := hex.EncodeToString(der)
	if err := VerifyGatewaySignature(pub, base, highSSig); err == nil {
		t.Fatal("VALID_HIGH_S must be DENIED")
	}
}

func TestP06Protocol_VerifyGatewaySignature_ZeroAndMalformed(t *testing.T) {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	sec1 := elliptic.Marshal(elliptic.P256(), priv.X, priv.Y)
	pubStr := GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1)
	pub, _ := ParseGatewayPublicKey(pubStr)
	base := RequestSigningBase("OTA_INSTALL", "evidence.raw", "h", "veh", "gw", "id", "1700000000", "42")

	rZero, _ := asn1.Marshal(struct{ R, S *big.Int }{big.NewInt(0), big.NewInt(1)})
	if err := VerifyGatewaySignature(pub, base, hex.EncodeToString(rZero)); err == nil {
		t.Fatal("R_ZERO must be DENIED")
	}
	sZero, _ := asn1.Marshal(struct{ R, S *big.Int }{big.NewInt(1), big.NewInt(0)})
	if err := VerifyGatewaySignature(pub, base, hex.EncodeToString(sZero)); err == nil {
		t.Fatal("S_ZERO must be DENIED")
	}
	if err := VerifyGatewaySignature(pub, base, "zzzz"); err == nil {
		t.Fatal("MALFORMED_DER must be DENIED")
	}
}
