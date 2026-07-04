package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
)

func generateTestP256Key(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate P-256 key: %v", err)
	}
	return priv
}

func serializePublicKeyAegis(priv *ecdsa.PrivateKey) string {
	sec1 := elliptic.Marshal(elliptic.P256(), priv.X, priv.Y)
	return GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1)
}

func fingerprintOf(pubKeyStr string) string {
	sum := sha256.Sum256([]byte(pubKeyStr))
	return hex.EncodeToString(sum[:])
}

func TestParseGatewayPublicKey_AegisFormat(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	parsed, err := ParseGatewayPublicKey(pubStr)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if parsed.Curve != elliptic.P256() {
		t.Fatalf("expected P-256 curve, got %v", parsed.Curve)
	}
	if parsed.X.Cmp(priv.X) != 0 || parsed.Y.Cmp(priv.Y) != 0 {
		t.Fatalf("parsed key coordinates do not match original")
	}
}

func TestParseGatewayPublicKey_RejectsEmptyAndGarbage(t *testing.T) {
	if _, err := ParseGatewayPublicKey(""); err == nil {
		t.Fatal("expected error for empty input")
	}
	if _, err := ParseGatewayPublicKey("not-a-key"); err == nil {
		t.Fatal("expected error for garbage input")
	}
	if _, err := ParseGatewayPublicKey(GatewayPublicKeyPrefix + "!!!not-base64!!!"); err == nil {
		t.Fatal("expected error for invalid base64")
	}
}

func TestParseGatewayPublicKey_RejectsBadSEC1(t *testing.T) {
	// Wrong length.
	bad := GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString([]byte{0x04, 0x01, 0x02})
	if _, err := ParseGatewayPublicKey(bad); err == nil {
		t.Fatal("expected error for short SEC1 key")
	}
	// Wrong prefix byte.
	raw := make([]byte, 65)
	raw[0] = 0x03
	if _, err := ParseGatewayPublicKey(GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(raw)); err == nil {
		t.Fatal("expected error for non-uncompressed SEC1 key")
	}
}

func TestVerifyGatewaySignature_ValidAndTampered(t *testing.T) {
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
		t.Fatalf("verify: %v", err)
	}

	// Tampered base must fail.
	if err := VerifyGatewaySignature(pub, base+"tampered", sig); err == nil {
		t.Fatal("expected verification to fail for tampered signing base")
	}

	// Tampered signature must fail.
	tampered := sig[:len(sig)-4] + "0000"
	if len(tampered)%2 != 0 {
		tampered += "0"
	}
	if err := VerifyGatewaySignature(pub, base, tampered); err == nil {
		t.Fatal("expected verification to fail for tampered signature")
	}

	// Wrong key must fail.
	otherPriv := generateTestP256Key(t)
	otherPubStr := serializePublicKeyAegis(otherPriv)
	otherPub, _ := ParseGatewayPublicKey(otherPubStr)
	if err := VerifyGatewaySignature(otherPub, base, sig); err == nil {
		t.Fatal("expected verification to fail with wrong public key")
	}
}

func TestVerifyGatewaySignature_RejectsBadHex(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	pub, _ := ParseGatewayPublicKey(pubStr)
	if err := VerifyGatewaySignature(pub, "base", "zzz"); err == nil {
		t.Fatal("expected error for invalid hex signature")
	}
}

func TestVerifyProofOfPossession_Success(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	fingerprint := fingerprintOf(pubStr)
	vehicleID := "veh-123"
	gatewayID := "gw-456"
	pairingToken := "enrollment-token-plaintext"
	nonce := "nonce-abc"

	base := ProofOfPossessionSigningBase(vehicleID, gatewayID, fingerprint, pairingToken, nonce)
	sig, err := SignGatewaySignature(priv, base)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := VerifyProofOfPossession(pubStr, vehicleID, gatewayID, fingerprint, pairingToken, nonce, sig); err != nil {
		t.Fatalf("verify proof of possession: %v", err)
	}
}

func TestVerifyProofOfPossession_FailsOnTamperedToken(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	fingerprint := fingerprintOf(pubStr)
	vehicleID := "veh-123"
	gatewayID := "gw-456"
	pairingToken := "enrollment-token-plaintext"
	nonce := "nonce-abc"

	base := ProofOfPossessionSigningBase(vehicleID, gatewayID, fingerprint, pairingToken, nonce)
	sig, _ := SignGatewaySignature(priv, base)

	// Tampered pairing token must fail.
	if err := VerifyProofOfPossession(pubStr, vehicleID, gatewayID, fingerprint, "wrong-token", nonce, sig); err == nil {
		t.Fatal("expected proof of possession to fail with wrong pairing token")
	}
}

func TestVerifyProofOfPossession_FailsOnTamperedFingerprint(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	fingerprint := fingerprintOf(pubStr)
	base := ProofOfPossessionSigningBase("veh", "gw", fingerprint, "tok", "nonce")
	sig, _ := SignGatewaySignature(priv, base)

	if err := VerifyProofOfPossession(pubStr, "veh", "gw", "wrong-fingerprint", "tok", "nonce", sig); err == nil {
		t.Fatal("expected proof of possession to fail with wrong fingerprint")
	}
}

func TestVerifyProofOfPossession_RejectsEmptyInputs(t *testing.T) {
	priv := generateTestP256Key(t)
	pubStr := serializePublicKeyAegis(priv)
	fingerprint := fingerprintOf(pubStr)
	base := ProofOfPossessionSigningBase("veh", "gw", fingerprint, "tok", "nonce")
	sig, _ := SignGatewaySignature(priv, base)

	if err := VerifyProofOfPossession(pubStr, "veh", "gw", fingerprint, "tok", "", sig); err == nil {
		t.Fatal("expected error for empty nonce")
	}
	if err := VerifyProofOfPossession(pubStr, "veh", "gw", fingerprint, "tok", "nonce", ""); err == nil {
		t.Fatal("expected error for empty signature")
	}
	if err := VerifyProofOfPossession("", "veh", "gw", fingerprint, "tok", "nonce", sig); err == nil {
		t.Fatal("expected error for empty public key")
	}
}

func TestRequestSigningBase_CanonicalOrder(t *testing.T) {
	got := RequestSigningBase("POST", "/x", "h", "v", "g", "i", "t", "n")
	want := "POST|/x|h|v|g|i|t|n"
	if got != want {
		t.Fatalf("expected %q got %q", want, got)
	}
}

func TestProofOfPossessionSigningBase_CanonicalOrder(t *testing.T) {
	got := ProofOfPossessionSigningBase("v", "g", "f", "t", "n")
	want := "v|g|f|t|n"
	if got != want {
		t.Fatalf("expected %q got %q", want, got)
	}
}

func TestParseGatewayPublicKey_RawHexSEC1Fallback(t *testing.T) {
	priv := generateTestP256Key(t)
	sec1 := elliptic.Marshal(elliptic.P256(), priv.X, priv.Y)
	hexStr := hex.EncodeToString(sec1)
	parsed, err := ParseGatewayPublicKey(hexStr)
	if err != nil {
		t.Fatalf("parse hex SEC1: %v", err)
	}
	if parsed.X.Cmp(priv.X) != 0 || parsed.Y.Cmp(priv.Y) != 0 {
		t.Fatalf("parsed key coordinates do not match original")
	}
}

func TestSignGatewaySignature_DeterministicFormat(t *testing.T) {
	priv := generateTestP256Key(t)
	sig, err := SignGatewaySignature(priv, "base")
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	// Hex string, even length, decodes cleanly.
	if len(sig)%2 != 0 {
		t.Fatalf("signature hex length must be even, got %d", len(sig))
	}
	if _, err := hex.DecodeString(sig); err != nil {
		t.Fatalf("signature is not valid hex: %v", err)
	}
	// Lowercase hex.
	if sig != strings.ToLower(sig) {
		t.Fatalf("signature must be lowercase hex, got %q", sig)
	}
}
