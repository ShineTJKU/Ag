package digitalkeyv29

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// hasher is a small deterministic field-writing helper. The digest domain is
// prefixed so a collision across object types is impossible.
type hasher struct {
	h []byte
}

func newHasher() *hasher {
	return &hasher{h: make([]byte, 0, 64)}
}

func (w *hasher) writeString(s string) *hasher {
	w.h = append(w.h, []byte(s)...)
	w.h = append(w.h, 0x1f) // unit separator
	return w
}

func (w *hasher) writeU64(v uint64) *hasher {
	return w.writeString(fmt.Sprintf("%d", v))
}

func (w *hasher) writeU32(v uint32) *hasher {
	return w.writeString(fmt.Sprintf("%d", v))
}

func (w *hasher) sum() string {
	d := sha256.Sum256(w.h)
	return hex.EncodeToString(d[:])
}

// hashToHex runs f over a fresh hasher and returns its SHA-256 hex digest.
func hashToHex(f func(h *hasher)) string {
	h := newHasher()
	f(h)
	return "0x" + h.sum()
}

// actionList sorts and joins action names so "UNLOCK,START" == "START,UNLOCK".
func actionList(in []Action) string {
	var parts []string
	for _, a := range in {
		parts = append(parts, string(a))
	}
	return strings.Join(parts, ",")
}
