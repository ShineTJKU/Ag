package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"strings"
	"testing"

	"aegisdrive/cloud-api-go/internal/protocol"
)

func newTestKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return key
}

func sec1Of(t *testing.T, pub *ecdsa.PublicKey) []byte {
	t.Helper()
	out := make([]byte, 65)
	out[0] = 0x04
	pubX := pub.X.FillBytes(make([]byte, 32))
	pubY := pub.Y.FillBytes(make([]byte, 32))
	copy(out[1:33], pubX)
	copy(out[33:65], pubY)
	return out
}

func pemOf(t *testing.T, pub *ecdsa.PublicKey) string {
	t.Helper()
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func TestNormalizePublicKey_AegisLegacyFingerprint(t *testing.T) {
	priv := newTestKey(t)
	aegis := AegisPublicKeyFromSEC1(sec1Of(t, &priv.PublicKey))

	key, fp, pemSPKI, err := NormalizePublicKey(aegis)
	if err != nil {
		t.Fatalf("normalize aegis key: %v", err)
	}
	// Legacy algorithm must match the C++ gateway: sha256 of the AEGIS string.
	expectedFP := sha256.Sum256([]byte(aegis))
	if fp != hex.EncodeToString(expectedFP[:]) {
		t.Fatalf("aegis fingerprint mismatch: got %s", fp)
	}
	if key.Curve != elliptic.P256() {
		t.Fatal("curve must be P-256")
	}
	if !strings.HasPrefix(pemSPKI, "-----BEGIN PUBLIC KEY-----") {
		t.Fatalf("pemSPKI must be SPKI PEM, got %q", pemSPKI[:20])
	}
}

func TestNormalizePublicKey_PEMStandardFingerprint(t *testing.T) {
	priv := newTestKey(t)
	pemKey := pemOf(t, &priv.PublicKey)

	key, fp, _, err := NormalizePublicKey(pemKey)
	if err != nil {
		t.Fatalf("normalize pem key: %v", err)
	}
	expectedFP, err := protocol.FingerprintSPKIDER(key)
	if err != nil {
		t.Fatalf("compute spki fingerprint: %v", err)
	}
	if fp != expectedFP {
		t.Fatalf("pem fingerprint mismatch: got %s want %s", fp, expectedFP)
	}
}

func TestNormalizePublicKey_PEMLineWrappingIsCanonical(t *testing.T) {
	priv := newTestKey(t)
	canonical := pemOf(t, &priv.PublicKey)

	// Re-wrap the same PEM with different line lengths: fingerprint must not change.
	block, _ := pem.Decode([]byte(canonical))
	if block == nil {
		t.Fatal("decode pem failed")
	}
	raw := base64.StdEncoding.EncodeToString(block.Bytes)
	var wrapped strings.Builder
	wrapped.WriteString("-----BEGIN PUBLIC KEY-----\n")
	for i := 0; i < len(raw); i += 48 {
		end := i + 48
		if end > len(raw) {
			end = len(raw)
		}
		wrapped.WriteString(raw[i:end])
		wrapped.WriteString("\n")
	}
	wrapped.WriteString("-----END PUBLIC KEY-----\n")

	_, fp1, _, err1 := NormalizePublicKey(canonical)
	_, fp2, _, err2 := NormalizePublicKey(wrapped.String())
	if err1 != nil || err2 != nil {
		t.Fatalf("normalize failed: %v / %v", err1, err2)
	}
	if fp1 != fp2 {
		t.Fatalf("PEM wrapping changed fingerprint: %s vs %s", fp1, fp2)
	}
}

func TestNormalizePublicKey_PEMAndDEREquivalent(t *testing.T) {
	priv := newTestKey(t)
	pemKey := pemOf(t, &priv.PublicKey)

	block, _ := pem.Decode([]byte(pemKey))
	if block == nil {
		t.Fatal("decode pem failed")
	}
	// DER as raw hex SEC1 would not match PEM; instead compare that the PEM
	// fingerprint equals the SPKI fingerprint of the parsed key.
	key, fpPEM, _, err := NormalizePublicKey(pemKey)
	if err != nil {
		t.Fatalf("normalize pem: %v", err)
	}
	fpSPKI, err := protocol.FingerprintSPKIDER(key)
	if err != nil {
		t.Fatalf("spki fp: %v", err)
	}
	if fpPEM != fpSPKI {
		t.Fatalf("PEM fp %s != SPKI fp %s", fpPEM, fpSPKI)
	}
}

func TestNormalizePublicKey_RawHexSEC1(t *testing.T) {
	priv := newTestKey(t)
	raw := hex.EncodeToString(sec1Of(t, &priv.PublicKey))

	key, fp, _, err := NormalizePublicKey(raw)
	if err != nil {
		t.Fatalf("normalize raw hex sec1: %v", err)
	}
	expectedFP, err := protocol.FingerprintSPKIDER(key)
	if err != nil {
		t.Fatalf("spki fp: %v", err)
	}
	if fp != expectedFP {
		t.Fatalf("raw sec1 fp mismatch")
	}
}

func TestNormalizePublicKey_RejectsInvalid(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"empty", ""},
		{"garbage", "not-a-key"},
		{"truncated-base64", "AEGIS-ECDH-P256:AAAA"},
		{"wrong-curve-sec1", ""}, // filled below
		{"fingerprint-only", "FINGERPRINT_ONLY:deadbeef"},
		{"bare-64-hex", strings.Repeat("ab", 32)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "wrong-curve-sec1" {
				// A 65-byte SEC1 point that is NOT on P-256: take the low 32
				// bytes of a P-384 coordinate, which is overwhelmingly not a
				// valid P-256 point.
				other, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
				if err != nil {
					t.Fatal(err)
				}
				raw := make([]byte, 65)
				raw[0] = 0x04
				xBytes := other.X.Bytes()
				yBytes := other.Y.Bytes()
				copy(raw[1:33], xBytes[len(xBytes)-32:])
				copy(raw[33:65], yBytes[len(yBytes)-32:])
				tc.in = hex.EncodeToString(raw)
			}
			if _, _, _, err := NormalizePublicKey(tc.in); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func TestNormalizePublicKey_RejectsRSA(t *testing.T) {
	rsaKey, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&rsaKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	if _, _, _, err := NormalizePublicKey(pemKey); err == nil {
		t.Fatal("RSA key must be rejected")
	}
}

func TestFingerprintMatches(t *testing.T) {
	priv := newTestKey(t)
	aegis := AegisPublicKeyFromSEC1(sec1Of(t, &priv.PublicKey))
	_, fp, _, err := NormalizePublicKey(aegis)
	if err != nil {
		t.Fatal(err)
	}
	if !FingerprintMatches(fp, fp) {
		t.Fatal("identical fingerprint must match")
	}
	if !FingerprintMatches(strings.ToUpper(fp), fp) {
		t.Fatal("case-insensitive match required")
	}
	if FingerprintMatches(strings.Repeat("0", 64), fp) {
		t.Fatal("different fingerprint must not match")
	}
	if FingerprintMatches("", fp) {
		t.Fatal("empty declared fingerprint must not match")
	}
}

func TestFingerprintDetectsKeySubstitution(t *testing.T) {
	privA := newTestKey(t)
	privB := newTestKey(t)
	aegisA := AegisPublicKeyFromSEC1(sec1Of(t, &privA.PublicKey))
	aegisB := AegisPublicKeyFromSEC1(sec1Of(t, &privB.PublicKey))

	_, fpA, _, err := NormalizePublicKey(aegisA)
	if err != nil {
		t.Fatal(err)
	}
	// Attacker declares fpA but supplies key B.
	_, fpB, _, err := NormalizePublicKey(aegisB)
	if err != nil {
		t.Fatal(err)
	}
	if FingerprintMatches(fpA, fpB) {
		t.Fatal("key substitution must be detected by fingerprint mismatch")
	}
}

func TestIsVerifiablePublicKey(t *testing.T) {
	priv := newTestKey(t)
	aegis := AegisPublicKeyFromSEC1(sec1Of(t, &priv.PublicKey))
	if !IsVerifiablePublicKey(aegis) {
		t.Fatal("real AEGIS key must be verifiable")
	}
	if IsVerifiablePublicKey("") {
		t.Fatal("empty must not be verifiable")
	}
	if IsVerifiablePublicKey("FINGERPRINT_ONLY:abc") {
		t.Fatal("FINGERPRINT_ONLY must not be verifiable")
	}
	if IsVerifiablePublicKey(strings.Repeat("ab", 32)) {
		t.Fatal("bare 64-hex fingerprint must not be verifiable")
	}
	if IsVerifiablePublicKey("garbage") {
		t.Fatal("garbage must not be verifiable")
	}
}
