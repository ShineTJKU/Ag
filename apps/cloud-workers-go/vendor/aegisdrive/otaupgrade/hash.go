package otaupgrade

import (
	"crypto/sha256"
	"encoding/binary"
	"hash"
)

// hasher is a tiny deterministic byte-stream hasher (same discipline as
// packages/trust and packages/canonical). Every write is called in a fixed
// program order so the output is independent of map/struct field order.
type hasher struct {
	h hash.Hash
}

func newHasher() *hasher { return &hasher{h: sha256.New()} }

func (x *hasher) writeU64(v uint64) {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], v)
	x.h.Write(b[:])
}

func (x *hasher) writeString(s string) {
	x.writeU64(uint64(len(s)))
	x.h.Write([]byte(s))
}

func (x *hasher) writeBytes(b []byte) {
	x.writeU64(uint64(len(b)))
	x.h.Write(b)
}

func (x *hasher) sum() []byte { return x.h.Sum(nil) }

// hex0x returns a 0x-prefixed lowercase hex string for a 32-byte digest.
func hex0x(s []byte) string {
	const hexdigits = "0123456789abcdef"
	out := make([]byte, 0, 66)
	out = append(out, '0', 'x')
	for _, b := range s {
		out = append(out, hexdigits[b>>4], hexdigits[b&0x0f])
	}
	return string(out)
}

// stableHash computes a deterministic 0x-prefixed digest over the supplied
// strings, each length-prefixed, in program order.
func stableHash(parts ...string) string {
	h := newHasher()
	for _, p := range parts {
		h.writeString(p)
	}
	return hex0x(h.sum())
}
