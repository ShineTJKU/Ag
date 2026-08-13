package keri

import (
	"github.com/zeebo/blake3"
)

// blake3Sum256 computes the Blake3-256 hash of b (the primitive underlying
// KERI self-addressing digests with derivation code 'E'). The hash algorithm
// itself is provided by github.com/zeebo/blake3 (ADR-011 D-4: standard
// primitive, no re-invention); this wrapper only adapts it to the 32-byte
// digest form used by the CESR layer.
func blake3Sum256(b []byte) [32]byte {
	var out [32]byte
	h := blake3.New()
	_, _ = h.Write(b)
	copy(out[:], h.Sum(nil))
	return out
}
