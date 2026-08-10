package digitalkeyoffline

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"fmt"
	"math/big"
)

// receipt_sig.go — low-S ECDSA-P256 signing + strict verification helpers used by
// the RM2-08E DeviceReceipt scheme. Project posture: algorithm allowlist P-256
// only, low-S MANDATORY (S > n/2 rejected), high-S DENY, r,s in (0,n), DER-encoded.

// signLowS signs `digest` with the device private key and DER-encodes a LOW-S
// ECDSA P-256 signature. Go's crypto/ecdsa.Sign may emit the high-S twin (S >
// n/2); the project rule is LOW-S mandatory, so the signer normalises S to n-S
// before encoding (both R/S values are valid ECDSA signatures; low-S is the
// canonical form the verifier requires).
func signLowS(priv *ecdsa.PrivateKey, digest []byte) ([]byte, error) {
	if priv == nil {
		return nil, fmt.Errorf("nil private key")
	}
	if priv.Curve != elliptic.P256() {
		return nil, fmt.Errorf("signature scheme allows P-256 only")
	}
	r, s, err := ecdsa.Sign(rand.Reader, priv, digest)
	if err != nil {
		return nil, err
	}
	halfN := new(big.Int).Rsh(elliptic.P256().Params().N, 1)
	if s.Cmp(halfN) > 0 { // high-S -> normalise to low-S
		s = new(big.Int).Sub(elliptic.P256().Params().N, s)
	}
	return encodeRS(r, s), nil
}

// VerifyDERLowS is the strict ECDSA P-256 verification used by the receipt
// scheme: P-256 allowlist, DER decode, r,s in (0,n), low-S mandatory (S > n/2
// DENY), then ECDSA verify over `digest`. It mirrors the existing
// VerifyOfflineRequestSignature posture but takes the raw digest directly so the
// DeviceReceipt canonical digest can be verified.
func VerifyDERLowS(pub *ecdsa.PublicKey, digest, der []byte) bool {
	if pub == nil || len(digest) == 0 || len(der) == 0 {
		return false
	}
	if pub.Curve != elliptic.P256() {
		return false
	}
	r, s, err := derToRS(der, elliptic.P256().Params().N)
	if err != nil {
		return false
	}
	if s.Cmp(nAmover2) > 0 { // high-S -> DENY (team rule)
		return false
	}
	return ecdsa.Verify(pub, digest, r, s)
}

// encodeRS DER-encodes an ECDSA signature as SEQUENCE { INTEGER r, INTEGER s }.
func encodeRS(r, s *big.Int) []byte {
	rb := integerBytes(r)
	sb := integerBytes(s)
	body := append([]byte{}, 0x30, byte(2+len(rb)+2+len(sb)))
	body = append(body, 0x02, byte(len(rb)))
	body = append(body, rb...)
	body = append(body, 0x02, byte(len(sb)))
	body = append(body, sb...)
	return body
}

// integerBytes returns the minimal big-endian bytes for a DER INTEGER (with a
// leading 0x00 if the high bit is set).
func integerBytes(v *big.Int) []byte {
	if v == nil || v.Sign() < 0 {
		return []byte{0x00}
	}
	b := v.Bytes()
	if len(b) == 0 {
		return []byte{0x00}
	}
	if b[0]&0x80 != 0 {
		b = append([]byte{0x00}, b...)
	}
	return b
}