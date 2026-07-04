package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"

	"golang.org/x/crypto/sha3"
)

// ---------------------------------------------------------------------------
// secp256k1 curve parameters
// ---------------------------------------------------------------------------

var secp256k1Curve = &secp256k1{}

type secp256k1 struct{}

func (c *secp256k1) Params() *elliptic.CurveParams {
	return &elliptic.CurveParams{
		P:       secp256k1P,
		N:       secp256k1N,
		B:       secp256k1B,
		Gx:      secp256k1Gx,
		Gy:      secp256k1Gy,
		BitSize: 256,
		Name:    "secp256k1",
	}
}

var (
	// secp256k1P is the field prime.
	secp256k1P, _ = new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEFFFFFC2F", 16)
	// secp256k1N is the group order.
	secp256k1N, _ = new(big.Int).SetString("FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141", 16)
	// secp256k1B is the B constant of the curve.
	secp256k1B, _ = new(big.Int).SetString("0000000000000000000000000000000000000000000000000000000000000007", 16)
	// secp256k1Gx, secp256k1Gy are the generator point coordinates.
	secp256k1Gx, _ = new(big.Int).SetString("79BE667EF9DCBBAC55A06295CE870B07029BFCDB2DCE28D959F2815B16F81798", 16)
	secp256k1Gy, _ = new(big.Int).SetString("483ADA7726A3C4655DA4FBFC0E1108A8FD17B448A68554199C47D08FFB10D4B8", 16)
)

// S256 returns a Curve which implements secp256k1.
func S256() elliptic.Curve { return secp256k1Curve }

func (c *secp256k1) IsOnCurve(x, y *big.Int) bool {
	// y² = x³ + b  (a=0 for secp256k1)
	y2 := new(big.Int).Mul(y, y)
	y2.Mod(y2, secp256k1P)

	x3 := new(big.Int).Mul(x, x)
	x3.Mul(x3, x)
	x3.Add(x3, secp256k1B)
	x3.Mod(x3, secp256k1P)

	return y2.Cmp(x3) == 0
}

func (c *secp256k1) Add(x1, y1, x2, y2 *big.Int) (x, y *big.Int) {
	if x1.Sign() == 0 && y1.Sign() == 0 {
		return x2, y2
	}
	if x2.Sign() == 0 && y2.Sign() == 0 {
		return x1, y1
	}

	var lambda *big.Int
	if x1.Cmp(x2) == 0 {
		if y1.Cmp(y2) != 0 {
			// P + (-P) = O
			return new(big.Int), new(big.Int)
		}
		if y1.Sign() == 0 {
			return new(big.Int), new(big.Int)
		}
		// Point doubling: λ = 3x₁² / 2y₁
		x1Sq := new(big.Int).Mul(x1, x1)
		x1Sq.Mul(x1Sq, big.NewInt(3))
		twoY1 := new(big.Int).Lsh(y1, 1)
		lambda = new(big.Int).ModInverse(twoY1, secp256k1P)
		if lambda == nil {
			return new(big.Int), new(big.Int)
		}
		lambda.Mul(lambda, x1Sq)
	} else {
		// Point addition: λ = (y₂ - y₁) / (x₂ - x₁)
		dx := new(big.Int).Sub(x2, x1)
		dy := new(big.Int).Sub(y2, y1)
		inv := new(big.Int).ModInverse(dx, secp256k1P)
		if inv == nil {
			return new(big.Int), new(big.Int)
		}
		lambda = new(big.Int).Mul(dy, inv)
	}
	lambda.Mod(lambda, secp256k1P)

	// x₃ = λ² - x₁ - x₂
	x3 := new(big.Int).Mul(lambda, lambda)
	x3.Sub(x3, x1)
	x3.Sub(x3, x2)
	x3.Mod(x3, secp256k1P)

	// y₃ = λ(x₁ - x₃) - y₁
	y3 := new(big.Int).Sub(x1, x3)
	y3.Mul(lambda, y3)
	y3.Sub(y3, y1)
	y3.Mod(y3, secp256k1P)

	return x3, y3
}

func (c *secp256k1) Double(x1, y1 *big.Int) (x, y *big.Int) {
	return c.Add(x1, y1, x1, y1)
}

func (c *secp256k1) ScalarMult(x1, y1 *big.Int, k []byte) (x, y *big.Int) {
	// Double-and-add scalar multiplication.
	xRes := new(big.Int)
	yRes := new(big.Int)
	zero := new(big.Int)

	kx, ky := new(big.Int).Set(x1), new(big.Int).Set(y1)

	bi := new(big.Int).SetBytes(k)
	for i := bi.BitLen() - 1; i >= 0; i-- {
		xRes, yRes = c.Double(xRes, yRes)
		if bi.Bit(i) == 1 {
			xRes, yRes = c.Add(xRes, yRes, kx, ky)
		}
	}

	_ = zero
	return xRes, yRes
}

func (c *secp256k1) ScalarBaseMult(k []byte) (x, y *big.Int) {
	return c.ScalarMult(secp256k1Gx, secp256k1Gy, k)
}

// HexToECDSA parses a secp256k1 private key from a hex string (no 0x prefix).
func HexToECDSA(hexKey string) (*ecdsa.PrivateKey, error) {
	b, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, fmt.Errorf("invalid hex private key: %w", err)
	}
	return ToECDSA(b)
}

// ToECDSA creates a private key from raw bytes.
func ToECDSA(d []byte) (*ecdsa.PrivateKey, error) {
	priv := new(ecdsa.PrivateKey)
	priv.Curve = S256()
	priv.D = new(big.Int).SetBytes(d)

	// Compute public key.
	priv.PublicKey.Curve = S256()
	priv.PublicKey.X, priv.PublicKey.Y = S256().ScalarBaseMult(d)
	return priv, nil
}

// ---------------------------------------------------------------------------
// ECDSA signing for Ethereum (with recovery ID)
// ---------------------------------------------------------------------------

// SignEthereum signs a 32-byte hash with the given private key and returns
// the signature components (r, s) and the recovery ID.
func SignEthereum(hash []byte, privKey *ecdsa.PrivateKey) (r, s *big.Int, recID int, err error) {
	curve := S256()
	halfN := new(big.Int).Rsh(secp256k1N, 1)

	for {
		k, err := rand.Int(rand.Reader, secp256k1N)
		if err != nil {
			return nil, nil, 0, fmt.Errorf("generate k: %w", err)
		}
		if k.Sign() == 0 {
			continue
		}

		rx, ry := curve.ScalarBaseMult(k.Bytes())

		r = new(big.Int).Mod(rx, secp256k1N)
		if r.Sign() == 0 {
			continue
		}

		kInv := new(big.Int).ModInverse(k, secp256k1N)
		e := new(big.Int).SetBytes(hash)
		if e.Cmp(secp256k1N) >= 0 {
			e.Mod(e, secp256k1N)
		}

		s = new(big.Int).Mul(r, privKey.D)
		s.Add(s, e)
		s.Mul(s, kInv)
		s.Mod(s, secp256k1N)

		if s.Sign() == 0 {
			continue
		}

		// Ethereum uses low-s. If s > n/2, use n - s and flip recovery ID.
		if s.Cmp(halfN) > 0 {
			s.Sub(secp256k1N, s)
			recID = int(ry.Bit(0)) ^ 1
		} else {
			recID = int(ry.Bit(0))
		}

		return r, s, recID, nil
	}
}

// Keccak256 computes the Keccak-256 (legacy Ethereum) hash of data.
func Keccak256(data []byte) []byte {
	h := sha3.NewLegacyKeccak256()
	h.Write(data)
	return h.Sum(nil)
}

// ---------------------------------------------------------------------------
// RLP encoding (minimal subset for Ethereum transactions)
// ---------------------------------------------------------------------------

// rlpEncodeBytes encodes a byte slice in RLP format.
func rlpEncodeBytes(b []byte) []byte {
	if len(b) == 0 {
		return []byte{0x80}
	}
	if len(b) == 1 && b[0] < 0x80 {
		return []byte{b[0]}
	}
	if len(b) <= 55 {
		return append([]byte{0x80 + byte(len(b))}, b...)
	}
	lenBytes := encodeBigEndian(uint64(len(b)))
	return append(append([]byte{0xb7 + byte(len(lenBytes))}, lenBytes...), b...)
}

// rlpEncodeList encodes a list of RLP-encoded items.
func rlpEncodeList(items [][]byte) []byte {
	var payload []byte
	for _, item := range items {
		payload = append(payload, item...)
	}
	if len(payload) <= 55 {
		return append([]byte{0xc0 + byte(len(payload))}, payload...)
	}
	lenBytes := encodeBigEndian(uint64(len(payload)))
	return append(append([]byte{0xf7 + byte(len(lenBytes))}, lenBytes...), payload...)
}

// rlpEncodeBigInt encodes a *big.Int as RLP (no leading zeros).
func rlpEncodeBigInt(n *big.Int) []byte {
	if n == nil || n.Sign() == 0 {
		return []byte{0x80}
	}
	b := n.Bytes()
	return rlpEncodeBytes(b)
}

func encodeBigEndian(v uint64) []byte {
	if v == 0 {
		return []byte{}
	}
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, v)
	i := 0
	for i < 8 && b[i] == 0 {
		i++
	}
	return b[i:]
}

// EncodeSignedTxRLP builds the RLP-encoded signed Ethereum transaction
// (envelope for eth_sendRawTransaction).
//
// Fields: nonce, gasPrice, gasLimit, to, value, data, v, r, s
func EncodeSignedTxRLP(nonce, gasPrice, gasLimit uint64, to [20]byte, value *big.Int, data []byte, v *big.Int, r, s *big.Int) []byte {
	items := [][]byte{
		rlpEncodeBytes(encodeBigEndian(nonce)),          // nonce
		rlpEncodeBytes(encodeBigEndian(gasPrice)),       // gasPrice
		rlpEncodeBytes(encodeBigEndian(gasLimit)),       // gasLimit
		rlpEncodeBytes(to[:]),                           // to address
		rlpEncodeBigInt(value),                          // value
		rlpEncodeBytes(data),                            // data
		rlpEncodeBigInt(v),                              // v (chainID*2 + 35 + recID)
		rlpEncodeBigInt(r),                              // r
		rlpEncodeBigInt(s),                              // s
	}
	return rlpEncodeList(items)
}

// EncodeUnsignedTxRLP builds the RLP-encoded unsigned transaction for EIP-155
// signing. It encodes 9 fields: nonce, gasPrice, gasLimit, to, value, data,
// chainID, 0, 0.
func EncodeUnsignedTxRLP(nonce, gasPrice, gasLimit uint64, to [20]byte, value *big.Int, data []byte, chainID *big.Int) []byte {
	zero := big.NewInt(0)
	items := [][]byte{
		rlpEncodeBytes(encodeBigEndian(nonce)),
		rlpEncodeBytes(encodeBigEndian(gasPrice)),
		rlpEncodeBytes(encodeBigEndian(gasLimit)),
		rlpEncodeBytes(to[:]),
		rlpEncodeBigInt(value),
		rlpEncodeBytes(data),
		rlpEncodeBigInt(chainID),
		rlpEncodeBigInt(zero),
		rlpEncodeBigInt(zero),
	}
	return rlpEncodeList(items)
}
