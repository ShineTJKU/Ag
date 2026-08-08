package canonical

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/asn1"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"
)

// newTestEnvelope builds a valid envelope for the OTA domain with a realistic
// operation_id (32 bytes), payload digest (sha256), and expiry in the future.
func newTestEnvelope() *SignedOperationEnvelope {
	op := make([]byte, 32)
	for i := range op {
		op[i] = byte(i + 1)
	}
	digest := make([]byte, 32)
	for i := range digest {
		digest[i] = byte(i)
	}
	return &SignedOperationEnvelope{
		ProtocolVersion: OperationProtocolVersion,
		OperationID:     hex.EncodeToString(op),
		ActorIdentityID: "gateway-gw1",
		VehicleID:       "vehicle-v1",
		GatewayID:       "gw1",
		KeyID:           "key-1",
		BusinessDomain:  OperationDomainOTA,
		Action:          "firmware_install",
		ResourceID:      "release-r1",
		IssuedAt:        1700000000,
		ExpiresAt:       1900000000,
		Nonce:           "n1",
		PayloadDigest:   hex.EncodeToString(digest),
		Algorithm:       OperationAlgoECDSAP256,
	}
}

func TestSignedEnvelopeSignVerify(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	env := newTestEnvelope()
	if err := env.Sign(priv); err != nil {
		t.Fatalf("sign: %v", err)
	}
	if len(env.Signature) == 0 {
		t.Fatal("signature empty")
	}
	ok, err := env.VerifyAuthenticated(&priv.PublicKey)
	if err != nil || !ok {
		t.Fatalf("verify: ok=%v err=%v", ok, err)
	}
}

func TestSignedEnvelopeTamperRejected(t *testing.T) {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	env := newTestEnvelope()
	_ = env.Sign(priv)

	// mutate action -> signature must not verify
	bad := *env
	bad.Action = "evil_action"
	if ok, _ := bad.VerifyAuthenticated(&priv.PublicKey); ok {
		t.Fatal("tampered action must not verify")
	}
}

func TestSignedEnvelopeAlgorithmAllowlist(t *testing.T) {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	env := newTestEnvelope()
	_ = env.Sign(priv)

	env.Algorithm = "ES512" // not in allowlist
	if _, err := env.VerifyAuthenticated(&priv.PublicKey); err == nil || !strings.Contains(err.Error(), "allowlist") {
		t.Fatalf("expected allowlist rejection, got %v", err)
	}
}

func TestSignedEnvelopeHighSRrejected(t *testing.T) {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	env := newTestEnvelope()
	_ = env.Sign(priv)

	// Deconstruct the low-S DER, flip s -> n-s, remarshal a high-S variant.
	var sig struct{ R, S *big.Int }
	if _, err := asn1.Unmarshal(env.Signature, &sig); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	n := priv.Curve.Params().N
	halfN := new(big.Int).Rsh(n, 1)
	if sig.S.Cmp(halfN) > 0 {
		t.Fatalf("test expects sign to have produced low-S, got s>n/2")
	}
	highS := new(big.Int).Sub(n, sig.S) // n - lowS is > n/2
	der, err := asn1.Marshal(struct{ R, S *big.Int }{sig.R, highS})
	if err != nil {
		t.Fatalf("marshal high-S: %v", err)
	}
	env.Signature = der
	if _, err := env.VerifyAuthenticated(&priv.PublicKey); err == nil {
		t.Fatal("high-S signature must be rejected")
	} else if !strings.Contains(err.Error(), "high-S") {
		t.Fatalf("expected high-S rejection error, got: %v", err)
	}
}

func TestSignedEnvelopeExpiredRejected(t *testing.T) {
	priv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	env := newTestEnvelope()
	env.IssuedAt = 1
	env.ExpiresAt = 2
	if err := env.Sign(priv); err != nil {
		t.Fatalf("sign: %v", err)
	}
	if _, err := env.VerifyAuthenticated(&priv.PublicKey); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expected expiry rejection, got %v", err)
	}
}

// TestSignedEnvelopeGoldenVector locks the canonical digest for a frozen
// envelope so cross-language (C++/Solidity/Go) implementations must agree.
func TestSignedEnvelopeGoldenVector(t *testing.T) {
	env := newTestEnvelope()
	digest, err := env.CanonicalHash()
	if err != nil {
		t.Fatalf("canonical hash: %v", err)
	}
	want := "c488f2854cee6ddbe2a53d6d911823576e3ea7fe9298255bb8c9144ad1e747a9"
	got := hex.EncodeToString(digest)
	if got != want {
		t.Fatalf("golden vector mismatch:\n got %s\nwant %s", got, want)
	}
}