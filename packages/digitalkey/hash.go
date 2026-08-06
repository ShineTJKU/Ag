package digitalkey

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
)

// hasher is a tiny deterministic byte-stream hasher (same convention as the
// canonical/trust packages): every write is in fixed program order so the
// digest is independent of map/struct field order. Used for grant / lease /
// slot / receipt hashes that are anchored on-chain.
type hasher struct {
	h hash.Hash
}

func newHasher() *hasher { return &hasher{h: sha256.New()} }

func (x *hasher) writeU64(v uint64) {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], v)
	x.h.Write(b[:])
}

func (x *hasher) writeU32(v uint32) {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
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

func (x *hasher) hexID(prefix string) string {
	return "0x" + hex.EncodeToString(x.sum())
}

// hashToHex is a convenience wrapper producing a 0x-prefixed hex digest.
func hashToHex(fn func(*hasher)) string {
	h := newHasher()
	fn(h)
	return h.hexID("0x")
}
