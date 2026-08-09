package authorityruntime

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"math/big"
	"testing"

	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// RM2-07A Supplier Proposal signature — strict low-S ES256 verification.
// The proposal signature uses the same low-S / P-256 / DER discipline mandated
// for all AegisDrive signatures (low-S mandatory, high-S rejected, zero
// r/s rejected, tampered body rejected, different key rejected).

func TestVerifyProposalSignature_ValidLowS(t *testing.T) {
	priv, pubPEM := testSupplierP256(t)
	env := newUnitProposalEnv()
	sig := signProposal(t, priv, env.supplierID, env.identityID, env.releaseID, env.releaseDigest)
	if err := VerifyProposalSignature(env.supplierID, env.identityID, env.releaseID, env.releaseDigest, pubPEM, hex.EncodeToString(sig)); err != nil {
		t.Fatalf("valid low-S proposal signature must verify, got: %v", err)
	}
}

func TestVerifyProposalSignature_TamperedBodyDenied(t *testing.T) {
	priv, pubPEM := testSupplierP256(t)
	env := newUnitProposalEnv()
	sig := signProposal(t, priv, env.supplierID, env.identityID, env.releaseID, env.releaseDigest)
	if err := VerifyProposalSignature(env.supplierID, env.identityID, env.releaseID, env.releaseDigest+"ff", pubPEM, hex.EncodeToString(sig)); err == nil {
		t.Fatalf("a tampered release digest must be denied")
	}
}

func TestVerifyProposalSignature_WrongKeyDenied(t *testing.T) {
	privA, _ := testSupplierP256(t)
	_, pubB := testSupplierP256(t)
	env := newUnitProposalEnv()
	sig := signProposal(t, privA, env.supplierID, env.identityID, env.releaseID, env.releaseDigest)
	if err := VerifyProposalSignature(env.supplierID, env.identityID, env.releaseID, env.releaseDigest, pubB, hex.EncodeToString(sig)); err == nil {
		t.Fatalf("signature from key A must NOT verify with key B")
	}
}

func TestVerifyProposalSignature_MissingMaterialDenied(t *testing.T) {
	priv, pubPEM := testSupplierP256(t)
	env := newUnitProposalEnv()
	sig := signProposal(t, priv, env.supplierID, env.identityID, env.releaseID, env.releaseDigest)
	if err := VerifyProposalSignature(env.supplierID, env.identityID, env.releaseID, env.releaseDigest, "", hex.EncodeToString(sig)); err == nil {
		t.Fatalf("missing public key must be denied")
	}
	if err := VerifyProposalSignature(env.supplierID, env.identityID, env.releaseID, env.releaseDigest, pubPEM, ""); err == nil {
		t.Fatalf("missing signature must be denied")
	}
}

type unitProposalEnv struct {
	supplierID    string
	identityID    string
	releaseID     string
	releaseDigest string
}

func newUnitProposalEnv() unitProposalEnv {
	return unitProposalEnv{
		supplierID:    "SUP-UNIT-1",
		identityID:    "SUPPLIER_UNIT_1",
		releaseID:     "REL-UNIT-1",
		releaseDigest: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
}

// testSupplierP256 returns a fresh P-256 private key + its SPKI PEM public key.
func testSupplierP256(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate P-256 key: %v", err)
	}
	pem, err := appcrypto.MarshalSPKIPEM(&priv.PublicKey)
	if err != nil {
		t.Fatalf("marshal SPKI PEM: %v", err)
	}
	return priv, pem
}

// signProposal signs the proposal signing base with the supplier key and
// returns the ASN.1 DER low-S signature.
func signProposal(t *testing.T, priv *ecdsa.PrivateKey, supplierID, identityID, releaseID, releaseDigest string) []byte {
	t.Helper()
	base := proposalSigningBase(supplierID, identityID, releaseID, releaseDigest)
	d := sha256.Sum256([]byte(base))
	sig, err := signLowSASN1(priv, d[:])
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return sig
}

// signLowSASN1 signs digest producing ASN.1 DER, normalizing high-S to low-S
// (n - s), matching the AegisDrive low-S signing discipline.
func signLowSASN1(priv *ecdsa.PrivateKey, digest []byte) ([]byte, error) {
	r, s, err := ecdsa.Sign(rand.Reader, priv, digest)
	if err != nil {
		return nil, err
	}
	halfOrder := new(big.Int).Rsh(priv.Curve.Params().N, 1)
	if s.Cmp(halfOrder) > 0 {
		s.Sub(priv.Curve.Params().N, s)
	}
	der := encodeASN1Int(r)
	si := encodeASN1Int(s)
	der = append(der, si...)
	seq := []byte{0x30, byte(len(der))}
	seq = append(seq, der...)
	return seq, nil
}

// encodeASN1Int encodes v as an ASN.1 INTEGER.
func encodeASN1Int(v *big.Int) []byte {
	intBytes := v.Bytes()
	if len(intBytes) == 0 {
		intBytes = []byte{0}
	}
	if intBytes[0]&0x80 != 0 {
		intBytes = append([]byte{0}, intBytes...)
	}
	out := []byte{0x02, byte(len(intBytes))}
	out = append(out, intBytes...)
	return out
}
