package crypto

import (
	"crypto/elliptic"
	"encoding/asn1"
	"encoding/hex"
	"math/big"
	"testing"
)

// ============================================================================
// P0-6 (AegisTrust V2.9.2) low-S / DER / range verification suite.
// Audit MAJOR: VerifyGatewaySignature previously used ecdsa.VerifyASN1 which
// accepts a high-S twin (r, n-s) - a malleated signature an attacker can
// produce without the private key. These tests prove the hardened verifier.
//
// Acceptance mapping (P0-6 closure plan, 9 items):
//   1. VALID_LOW_S      -> ALLOW   (TestP06Verify_LowSAllowed)
//   2. VALID_HIGH_S     -> DENY    (TestP06Verify_HighSDenied)
//   3. MALFORMED_DER    -> DENY    (TestP06Verify_MalformedDERDenied)
//   4. R_ZERO           -> DENY    (TestP06Verify_RZeroDenied)
//   5. S_ZERO           -> DENY    (TestP06Verify_SZeroDenied)
//   6. WRONG_KEY        -> DENY    (TestP06Verify_WrongKeyDenied)
//   7. BODY_MUTATED     -> DENY    (TestP06Verify_BodyMutatedDenied)
//   8. NONCE_REPLAY     -> DENY    (middleware, auth_protocol_integration_test.go)
//   9. EXPIRED_TIMESTAMP-> DENY    (middleware, auth_protocol_integration_test.go)
// ============================================================================

// p06DerEncode encodes (r, s) as ASN.1 DER, matching the signer's encoding.
func p06DerEncode(r, s *big.Int) string {
	der, err := asn1.Marshal(struct{ R, S *big.Int }{r, s})
	if err != nil {
		panic("p06 test: asn1.Marshal: " + err.Error())
	}
	return hex.EncodeToString(der)
}

// p06CurveOrder returns the P-256 order n.
func p06CurveOrder() *big.Int {
	return elliptic.P256().Params().N
}

func TestP06Verify_LowSAllowed(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	pub, err := ParseGatewayPublicKey(pubStr)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	base := RequestSigningBase("POST", "/api/v1/gateways/heartbeat", "abc", "veh-1", "gw-1", "id-1", "1700000000", "nonce-1")
	sig, err := SignGatewaySignature(priv, base)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := VerifyGatewaySignature(pub, base, sig); err != nil {
		t.Fatalf("VALID_LOW_S must be ALLOWED, got: %v", err)
	}
}

func TestP06Verify_HighSDenied(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	pub, err := ParseGatewayPublicKey(pubStr)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	base := RequestSigningBase("POST", "/api/v1/gateways/heartbeat", "abc", "veh-1", "gw-1", "id-1", "1700000000", "nonce-1")

	sigHex, err := SignGatewaySignature(priv, base)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	sigBytes, _ := hex.DecodeString(sigHex)
	var sig struct{ R, S *big.Int }
	if _, err := asn1.Unmarshal(sigBytes, &sig); err != nil {
		t.Fatalf("decode signer sig: %v", err)
	}
	halfOrder := new(big.Int).Rsh(p06CurveOrder(), 1)
	if sig.S.Cmp(halfOrder) > 0 {
		t.Fatalf("test setup: signer produced high-S (s must be <= n/2)")
	}
	highS := new(big.Int).Sub(p06CurveOrder(), sig.S)
	highSSigHex := p06DerEncode(sig.R, highS)

	if err := VerifyGatewaySignature(pub, base, highSSigHex); err == nil {
		t.Fatal("VALID_HIGH_S must be DENIED (low-S mandatory), but verifier accepted it")
	}
}

func TestP06Verify_MalformedDERDenied(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	pub, _ := ParseGatewayPublicKey(pubStr)
	base := RequestSigningBase("POST", "/x", "h", "v", "g", "i", "t", "n")

	cases := []struct {
		name string
		sig  string
	}{
		{"not-hex", "zzzz"},
		{"empty", ""},
		{"truncated-garbage", "aabbccddeeff"},
		{"truncated-valid-der", "30"},
		{"short-garbage", "00"},
	}
	for _, c := range cases {
		if err := VerifyGatewaySignature(pub, base, c.sig); err == nil {
			t.Fatalf("MALFORMED_DER (%s) must be DENIED, got ALLOW", c.name)
		}
	}
}

func TestP06Verify_RZeroDenied(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	pub, _ := ParseGatewayPublicKey(pubStr)
	base := RequestSigningBase("POST", "/x", "h", "v", "g", "i", "t", "n")
	sigHex := p06DerEncode(big.NewInt(0), big.NewInt(1))
	if err := VerifyGatewaySignature(pub, base, sigHex); err == nil {
		t.Fatal("R_ZERO must be DENIED, got ALLOW")
	}
}

func TestP06Verify_SZeroDenied(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	pub, _ := ParseGatewayPublicKey(pubStr)
	base := RequestSigningBase("POST", "/x", "h", "v", "g", "i", "t", "n")
	sigHex := p06DerEncode(big.NewInt(1), big.NewInt(0))
	if err := VerifyGatewaySignature(pub, base, sigHex); err == nil {
		t.Fatal("S_ZERO must be DENIED, got ALLOW")
	}
}

func TestP06Verify_WrongKeyDenied(t *testing.T) {
	priv := generateTestP256Key(t)
	signerPubStr := serializePublicKeyAegis(priv)
	signerPub, _ := ParseGatewayPublicKey(signerPubStr)
	base := RequestSigningBase("POST", "/api/v1/gateways/heartbeat", "abc", "veh-1", "gw-1", "id-1", "1700000000", "nonce-1")
	sig, err := SignGatewaySignature(priv, base)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := VerifyGatewaySignature(signerPub, base, sig); err != nil {
		t.Fatalf("sanity: valid sig must verify: %v", err)
	}
	otherPriv := generateTestP256Key(t)
	otherPubStr := serializePublicKeyAegis(otherPriv)
	otherPub, _ := ParseGatewayPublicKey(otherPubStr)
	if err := VerifyGatewaySignature(otherPub, base, sig); err == nil {
		t.Fatal("WRONG_KEY must be DENIED, got ALLOW")
	}
}

func TestP06Verify_BodyMutatedDenied(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	pub, _ := ParseGatewayPublicKey(pubStr)
	base := RequestSigningBase("POST", "/api/v1/gateways/heartbeat", "abc", "veh-1", "gw-1", "id-1", "1700000000", "nonce-1")
	sig, err := SignGatewaySignature(priv, base)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := VerifyGatewaySignature(pub, base, sig); err != nil {
		t.Fatalf("sanity: valid sig must verify: %v", err)
	}
	mutBase := RequestSigningBase("POST", "/api/v1/gateways/heartbeat", "TAMPERED", "veh-1", "gw-1", "id-1", "1700000000", "nonce-1")
	if err := VerifyGatewaySignature(pub, mutBase, sig); err == nil {
		t.Fatal("BODY_MUTATED must be DENIED, got ALLOW")
	}
}
