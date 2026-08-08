package gatewaysigrig

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/asn1"
	"encoding/hex"
	"math/big"
	"testing"

	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	"aegisdrive/cloud-api-go/internal/protocol"
)

// fixedPrivHex is a fixed 32-byte P-256 private scalar used ONLY for
// reproducible golden vectors (RFC6979_USAGE = TEST_VECTOR_ONLY).
const fixedPrivHex = "9f8f6a9a2f0f3e1c7b4d5e6a7b8c9d0e1f2a3b4c5d6e7f8091a2b3c4d5e6f7a8"

func envSample() SignedOperationEnvelope {
	// Empty body => canonical "{}", body_hash = sha256_hex(canonical "{}").
	bodyHash, err := protocol.BodyHash(map[string]any{})
	if err != nil {
		panic("body hash: " + err.Error())
	}
	return SignedOperationEnvelope{
		ProtocolVersion: "AEGIS-SIGN-V1",
		Method:          "POST",
		Path:            "/api/v1/digital-keys/unlock",
		BodyHash:        bodyHash,
		VehicleID:       "VEH-P09-0001",
		GatewayID:       "GW-P09-0001",
		IdentityID:      "ID-P09-0001",
		Timestamp:       "1720000000",
		Nonce:           "nonce-rig-01",
		KeyID:           "key-cn-01",
	}
}

// makeRigPair generates a fresh P-256 key pair for stochastic-path tests.
// It mirrors how the P0-6 crypto tests derive a gateway key.
func makeRigPair(t *testing.T) (*ecdsa.PrivateKey, *ecdsa.PublicKey) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate P-256 key: %v", err)
	}
	return priv, &priv.PublicKey
}

// decodeDerSig splits a DER-hex signature into (r, s).
func decodeDerSig(t *testing.T, sigHex string) (*big.Int, *big.Int) {
	t.Helper()
	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil {
		t.Fatalf("decode sig hex: %v", err)
	}
	var der struct{ R, S *big.Int }
	if _, err := asn1.Unmarshal(sigBytes, &der); err != nil {
		t.Fatalf("unmarshal DER: %v", err)
	}
	return der.R, der.S
}

func TestRigStochasticLowS_InteropWithCloudVerifier(t *testing.T) {
	inkey, pub := makeRigPair(t)
	env := envSample()
	sig, err := SignEnvelopeLowS(inkey, env)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := appcrypto.VerifyGatewaySignature(pub, env.RequestSigningBase(), sig); err != nil {
		t.Fatalf("cloud verifier must ALLOW rig low-S signature, got: %v", err)
	}
}

func TestRigHighS_TwinDeniedByCloudVerifier(t *testing.T) {
	inkey, pub := makeRigPair(t)
	env := envSample()
	sig, err := SignEnvelopeLowS(inkey, env)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	_, s := decodeDerSig(t, sig)
	if !IsLowS(s) {
		t.Fatalf("test setup: signer must emit low-S")
	}
	highS := new(big.Int).Sub(CurveOrder, s)
	highDER := highSDerHex(t, sig, highS)
	if err := appcrypto.VerifyGatewaySignature(pub, env.RequestSigningBase(), highDER); err == nil {
		t.Fatalf("cloud verifier MUST deny high-S twin")
	}
}

func TestRigGoldenDeterministic_ByteIdentical(t *testing.T) {
	gv1, err := GenerateGoldenVector(fixedPrivHex, envSample())
	if err != nil {
		t.Fatalf("gen1: %v", err)
	}
	gv2, err := GenerateGoldenVector(fixedPrivHex, envSample())
	if err != nil {
		t.Fatalf("gen2: %v", err)
	}
	if gv1.SignatureHexDER != gv2.SignatureHexDER {
		t.Fatalf("golden must be deterministic across calls: %s != %s", gv1.SignatureHexDER, gv2.SignatureHexDER)
	}
	if gv1.SigningBase != gv2.SigningBase || gv1.DigestHex != gv2.DigestHex {
		t.Fatalf("golden inputs must be fixed")
	}
}

func TestRigGolden_InteropWithCloudVerifier(t *testing.T) {
	gv, err := GenerateGoldenVector(fixedPrivHex, envSample())
	if err != nil {
		t.Fatalf("gen: %v", err)
	}
	pub, err := appcrypto.ParseGatewayPublicKey(gv.PublicKeyAegis)
	if err != nil {
		t.Fatalf("parse public key: %v", err)
	}
	if err := appcrypto.VerifyGatewaySignature(pub, gv.SigningBase, gv.SignatureHexDER); err != nil {
		t.Fatalf("golden DER hex must ALLOW by cloud verifier, got: %v", err)
	}
	if _, s := decodeDerSig(t, gv.SignatureHexDER); !IsLowS(s) {
		t.Fatalf("golden sig must be low-S")
	}
}

// TestRigNineItemRegression re-runs the P0-6 acceptance items through the rig
// boundary to prove the rig + production verifier agree on all 9 rules.
func TestRigNineItemRegression(t *testing.T) {
	inkey, pub := makeRigPair(t)
	env := envSample()
	base := env.RequestSigningBase()

	// 1. VALID_LOW_S -> ALLOW
	sig, err := SignEnvelopeLowS(inkey, env)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if err := appcrypto.VerifyGatewaySignature(pub, base, sig); err != nil {
		t.Errorf("1 VALID_LOW_S must ALLOW: %v", err)
	}

	// 2. VALID_HIGH_S -> DENY (twin)
	_, s := decodeDerSig(t, sig)
	highS := new(big.Int).Sub(CurveOrder, s)
	highDER := highSDerHex(t, sig, highS)
	if err := appcrypto.VerifyGatewaySignature(pub, base, highDER); err == nil {
		t.Error("2 VALID_HIGH_S must DENY")
	}

	// 3. MALFORMED_DER -> DENY
	if err := appcrypto.VerifyGatewaySignature(pub, base, "deadbeef"); err == nil {
		t.Error("3 MALFORMED_DER must DENY")
	}

	// 4. R_ZERO -> DENY
	r0, _ := DEREncode(big.NewInt(0), big.NewInt(1))
	if err := appcrypto.VerifyGatewaySignature(pub, base, hex.EncodeToString(r0)); err == nil {
		t.Error("4 R_ZERO must DENY")
	}
	// 5. S_ZERO -> DENY
	s0, _ := DEREncode(big.NewInt(1), big.NewInt(0))
	if err := appcrypto.VerifyGatewaySignature(pub, base, hex.EncodeToString(s0)); err == nil {
		t.Error("5 S_ZERO must DENY")
	}

	// 6. WRONG_KEY -> DENY
	otherPriv, _ := makeRigPair(t)
	wrongSig, _ := SignEnvelopeLowS(otherPriv, env)
	if err := appcrypto.VerifyGatewaySignature(pub, base, wrongSig); err == nil {
		t.Error("6 WRONG_KEY must DENY")
	}

	// 7. BODY_MUTATED -> DENY
	mutEnv := env
	mutEnv.BodyHash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if err := appcrypto.VerifyGatewaySignature(pub, mutEnv.RequestSigningBase(), sig); err == nil {
		t.Error("7 BODY_MUTATED must DENY")
	}

	// 8. NONCE_REPLAY (changed nonce in base) -> DENY
	replayEnv := env
	replayEnv.Nonce = "nonce-rig-02"
	if err := appcrypto.VerifyGatewaySignature(pub, replayEnv.RequestSigningBase(), sig); err == nil {
		t.Error("8 NONCE_REPLAY (changed nonce) must DENY")
	}

	// 9. EXPIRED_TIMESTAMP -> DENY
	expEnv := env
	expEnv.Timestamp = "1600000000" // far past
	if err := appcrypto.VerifyGatewaySignature(pub, expEnv.RequestSigningBase(), sig); err == nil {
		t.Error("9 EXPIRED_TIMESTAMP must DENY")
	}
}

func highSDerHex(t *testing.T, sigHex string, highS *big.Int) string {
	t.Helper()
	r, _ := decodeDerSig(t, sigHex)
	der, err := DEREncode(r, highS)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return hex.EncodeToString(der)
}
