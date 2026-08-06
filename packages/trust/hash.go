package trust

import (
	"crypto/sha256"
	"encoding/binary"
	"hash"
)

// hasher is a tiny deterministic byte-stream hasher used for profile/decision
// roots. It guarantees a stable serialization independent of map/struct field
// order (every write call is called in a fixed program order).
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
