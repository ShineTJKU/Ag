// Package gatewaysigrig implements a simulated vehicle-gateway signing rig.
//
// RIG-GATEWAY-SIG (AegisTrust V2.9.2). Scope: a Go "stand-in" for the C++
// vehicle gateway's request signing so the Digital-Key (P0-9) and V2X (P0-10)
// production-chain E2E can produce gateway-authenticated HTTP requests, and so
// we obtain reproducible cross-language golden signature vectors for the
// C++ <-> Go low-S consistency check required by decision D5.
//
// The rig produces signatures in EXACTLY the format the Cloud API's
// GatewaySignature verifier accepts (see
// internal/infrastructure/crypto/gateway_signature.go):
//   - signing base = protocol.RequestSigningBase(...)  (AEGIS-SIGN-V1)
//   - algorithm    = ECDSA-P256-SHA256
//   - signature    = lowercase-hex ASN.1 DER (r, s)
//   - low-S        = 0 < s <= n/2 is mandatory (high-S signed twin is denied)
//
// Frozen invariants (cross-language):
//   - A canonical *signed request* reduces to the RequestSigningBase string and
//     its SHA-256 digest; this is the cross-language reproducible unit.
//   - The stochastic signing path (SignLowS / SignEnvelopeLowS) mirrors the C++
//     gateway: random k, then low-S normalization before encoding.
//   - The RFC 6979 deterministic path (GenerateGoldenVector) is RESERVED FOR
//     GOLDEN VECTORS ONLY (RFC6979_USAGE = TEST_VECTOR_ONLY). Production
//     signing never uses it; it exists so a C++ verifier can reproduce the
//     exact same signature bytes for the same (key, payload).
//   - The rig never changes production signer/verifier behavior.
package gatewaysigrig

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"math/big"

	"aegisdrive/cloud-api-go/internal/protocol"
)

// CurveOrder is the P-256 order n. NOver2 is n/2, the low-S bound.
var (
	CurveOrder = elliptic.P256().Params().N
	NOver2     = new(big.Int).Rsh(new(big.Int).Set(CurveOrder), 1)
)

// SignedOperationEnvelope is the canonical gateway-signed operation descriptor
// (mirrors the P0-1 SignedOperationEnvelope shape). Every field that takes part
// in the signing base is explicit so the digest is reproducible across Go/C++.
type SignedOperationEnvelope struct {
	ProtocolVersion string // "AEGIS-SIGN-V1"
	Method          string // HTTP method
	Path            string // HTTP path
	BodyHash        string // sha256_hex(canonical_json(body)); "{}" hash if empty
	VehicleID       string
	GatewayID       string
	IdentityID      string
	Timestamp       string // monotonic timestamp string
	Nonce           string // one-time nonce
	KeyID           string // header-only, NOT part of signing base
}

// RequestSigningBase returns the AEGIS-SIGN-V1 canonical signing base for env,
// identical to protocol.RequestSigningBase.
func (env SignedOperationEnvelope) RequestSigningBase() string {
	return protocol.RequestSigningBase(
		env.Method, env.Path, env.BodyHash,
		env.VehicleID, env.GatewayID, env.IdentityID,
		env.Timestamp, env.Nonce,
	)
}

// Digest returns the SHA-256 digest of the canonical signing base.
func (env SignedOperationEnvelope) Digest() [32]byte {
	return sha256.Sum256([]byte(env.RequestSigningBase()))
}

// varint returns bit length of smallest unsigned integer x >= 2^bitlen, per
// RFC 6979 bits2int used with qlen bits (for our digest the output is 32 bytes).
func rfcBits2Int(in []byte, bitlen int) *big.Int {
	z := new(big.Int).SetBytes(in)
	if len(in)*8 > bitlen {
		z.Rsh(z, uint(len(in)*8-bitlen))
	}
	return z
}

// rfcBits2Octets returns the RFC 6979 bits2octets(h) value: z = bits2int(h),
// z2 = z mod n (with subtraction rule), left-padded to rolen bytes.
func rfcBits2Octets(in []byte, n *big.Int, rolen int) []byte {
	z := rfcBits2Int(in, n.BitLen())
	// bits2int truncation is already applied; apply mod n (RFC: z2 = z1 - q
	// while z1 >= q). Use mod which is equivalent for z1 in [0, 2^qlen).
	z.Mod(z, n)
	out := z.FillBytes(make([]byte, rolen))
	// For safety, clamp the top byte (mod above guarantees < n so no need).
	return out
}

// rfc6979Sign returns the deterministic low-S (r, s) for a P-256/SHA-256
// signature of digest with private scalar d, implementing RFC 6979 §3.2.
func rfc6979Sign(d, digest []byte) (*big.Int, *big.Int, error) {
	n := CurveOrder
	hlen := sha256.Size
	rolen := (n.BitLen() + 7) / 8

	h1 := digest // SHA-256 already applied by caller to signing base

	var hmacK = func(k, msg []byte) []byte {
		m := hmac.New(sha256.New, k)
		m.Write(msg)
		return m.Sum(nil)
	}

	// Step d: V = 0x01 * hlen; K = 0x00 * hlen
	V := bytes01(hlen)
	K := make([]byte, hlen)

	// Step e: K = HMAC_K(V || 0x00 || int2octets(x) || bits2octets(h1))
	intX := int2octets(d, rolen)
	bits2octetsH := bits2octets(h1, n, rolen)
	stepE := append(append(append(append([]byte{}, V...), 0x00), intX...), bits2octetsH...)
	K = hmacK(K, stepE)
	// Step f: V = HMAC_K(V)
	V = hmacK(K, V)
	// Step g: K = HMAC_K(V || 0x01 || int2octets(x) || bits2octets(h1))
	stepG := append(append(append(append([]byte{}, V...), 0x01), intX...), bits2octetsH...)
	K = hmacK(K, stepG)
	// Step h: V = HMAC_K(V)
	V = hmacK(K, V)

	priv := privateFromBytes(d)
	for {
		// T = empty; while tlen < qlen: V = HMAC_K(V); T = T || V
		var T []byte
		for len(T) < rolen {
			V = hmacK(K, V)
			T = append(T, V...)
		}
		k := bits2int(T[:rolen], n.BitLen())
		if k.Sign() == 0 || k.Cmp(n) >= 0 {
			// Step h2: K = HMAC_K(V || 0x00); V = HMAC_K(V); retry
			K = hmacK(K, append(append([]byte{}, V...), 0x00))
			V = hmacK(K, V)
			continue
		}
		r, s, err := nonceToSignature(priv, k, rfcBits2Int(h1, n.BitLen()))
		if err != nil {
			K = hmacK(K, append(append([]byte{}, V...), 0x00))
			V = hmacK(K, V)
			continue
		}
		return r, s, nil
	}
}

// nonceToSignature computes (r, s) from nonce k for P-256 with hash z.
func nonceToSignature(priv *ecdsa.PrivateKey, k, z *big.Int) (*big.Int, *big.Int, error) {
	n := CurveOrder
	Gx, Gy := elliptic.P256().Params().Gx, elliptic.P256().Params().Gy
	sx, _ := elliptic.P256().ScalarMult(Gx, Gy, k.FillBytes(make([]byte, 32)))
	r := new(big.Int).Mod(sx, n)
	if r.Sign() == 0 {
		return nil, nil, errBadNonce
	}
	kinv := new(big.Int).ModInverse(k, n)
	if kinv == nil {
		return nil, nil, errBadNonce
	}
	s := new(big.Int).Mul(r, priv.D)
	s.Add(s, z)
	s.Mul(s, kinv)
	s.Mod(s, n)
	if s.Sign() == 0 {
		return nil, nil, errBadNonce
	}
	return r, NormalizeLowS(s), nil
}

// ---- RFC 6979 helpers ----
func bytes01(n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = 0x01
	}
	return out
}

func int2octets(x []byte, rolen int) []byte {
	out := make([]byte, rolen)
	copy(out[rolen-len(x):], x)
	return out
}

func bits2int(in []byte, qlen int) *big.Int {
	return rfcBits2Int(in, qlen)
}

func bits2octets(in []byte, n *big.Int, rolen int) []byte {
	z := rfcBits2Int(in, n.BitLen())
	z.Mod(z, n)
	return z.FillBytes(make([]byte, rolen))
}

func privateFromBytes(d []byte) *ecdsa.PrivateKey {
	priv := &ecdsa.PrivateKey{
		PublicKey: ecdsa.PublicKey{Curve: elliptic.P256()},
		D:         new(big.Int).SetBytes(d),
	}
	priv.PublicKey.X, priv.PublicKey.Y = elliptic.P256().ScalarBaseMult(d)
	return priv
}

// NormalizeLowS returns the low-S twin of s (s' = n - s when s > n/2).
func NormalizeLowS(s *big.Int) *big.Int {
	if s.Cmp(NOver2) > 0 {
		return new(big.Int).Sub(CurveOrder, s)
	}
	return new(big.Int).Set(s)
}

// IsLowS reports whether s satisfies 0 < s <= n/2.
func IsLowS(s *big.Int) bool {
	return s.Sign() > 0 && s.Cmp(NOver2) <= 0
}

// DEREncode marshals (r, s) as ASN.1 DER (SEQUENCE { INTEGER r, INTEGER s }).
func DEREncode(r, s *big.Int) ([]byte, error) {
	return asn1.Marshal(struct {
		R *big.Int
		S *big.Int
	}{r, s})
}

// SignLowS signs digest with priv (stochastic path, mirrors the C++ gateway:
// random k + low-S normalization) and returns the DER-hex signature.
func SignLowS(priv *ecdsa.PrivateKey, digest []byte) (string, error) {
	if priv == nil || priv.Curve != elliptic.P256() {
		return "", errNotP256
	}
	r, s, err := ecdsa.Sign(rand.Reader, priv, digest)
	if err != nil {
		return "", err
	}
	s = NormalizeLowS(s)
	der, err := DEREncode(r, s)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(der), nil
}

// SignEnvelopeLowS signs env (stochastic low-S path) and returns the DER-hex
// signature the Cloud API's VerifyGatewaySignature accepts.
func SignEnvelopeLowS(priv *ecdsa.PrivateKey, env SignedOperationEnvelope) (string, error) {
	d := env.Digest()
	return SignLowS(priv, d[:])
}

// GoldenVector is a fully reproducible cross-language signature vector: fixed
// key + fixed canonical payload -> pinned DER-hex signature + public key, plus
// the signing base and digest. A C++ gateway can reproduce the signature using
// only the JSON fields below.
type GoldenVector struct {
	Comment         string `json:"comment"`
	Algorithm       string `json:"algorithm"`
	SigningBase     string `json:"signing_base"`
	DigestHex       string `json:"digest_hex"`
	PublicKeyAegis  string `json:"public_key_aegis"` // AEGIS-ECDH-P256:<base64 0x04||X||Y>
	PublicKeyXHex   string `json:"public_key_x_hex"`
	PublicKeyYHex   string `json:"public_key_y_hex"`
	SignatureHexDER string `json:"signature_hex_der"`
}

// GenerateGoldenVector builds a deterministic RFC 6979 golden vector from a
// fixed private scalar (64-hex) and a fixed signed operation. The signature is
// byte-identical across runs and reproducible in C++.
func GenerateGoldenVector(privHex string, env SignedOperationEnvelope) (*GoldenVector, error) {
	if len(privHex) != 64 {
		return nil, errBadPrivHex
	}
	d, err := hex.DecodeString(privHex)
	if err != nil {
		return nil, err
	}
	priv := privateFromBytes(d)
	if len(d) != 32 {
		return nil, errBadPrivHex
	}
	digest := env.Digest()
	r, s, err := rfc6979Sign(d, digest[:])
	if err != nil {
		return nil, err
	}
	der, err := DEREncode(r, s)
	if err != nil {
		return nil, err
	}
	sec1 := make([]byte, 65)
	sec1[0] = 0x04
	priv.X.FillBytes(sec1[1:33])
	priv.Y.FillBytes(sec1[33:65])
	// Cross-check the deterministic signature verifies against the derived key.
	if !ecdsa.Verify(&priv.PublicKey, digest[:], r, s) {
		return nil, errVerifyFailed
	}
	return &GoldenVector{
		Comment:         "AEGIS-SIGN-V1 ECDSA-P256-SHA256 low-S golden vector; reproducible via RFC 6979",
		Algorithm:       protocol.SignatureAlgorithmECDSA,
		SigningBase:     env.RequestSigningBase(),
		DigestHex:       hex.EncodeToString(digest[:]),
		PublicKeyAegis:  protocol.GatewayPublicKeyPrefix + base64.StdEncoding.EncodeToString(sec1),
		PublicKeyXHex:   hex.EncodeToString(priv.X.FillBytes(make([]byte, 32))),
		PublicKeyYHex:   hex.EncodeToString(priv.Y.FillBytes(make([]byte, 32))),
		SignatureHexDER: hex.EncodeToString(der),
	}, nil
}

var (
	errNotP256      = &rigError{"not a P-256 private key"}
	errBadPrivHex   = &rigError{"private key hex must be 64 chars"}
	errBadNonce     = &rigError{"nonce produced invalid r/s"}
	errVerifyFailed = &rigError{"deterministic signature failed internal verification"}
)

type rigError struct{ msg string }

func (e *rigError) Error() string { return e.msg }
