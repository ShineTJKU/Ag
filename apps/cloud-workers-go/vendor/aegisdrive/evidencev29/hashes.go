package evidencev29

// hashes.go — deterministic, domain-separated hashing primitives for the shared
// V2.9.1 evidence / Merkle / Anchoring / Settlement layer (WP6, §43/§44/§45).
//
// Every digest is length-prefixed and domain-prefixed exactly as V2.9.1 §44.4
// specifies, so:
//   - identical inputs always yield identical digests (reproducible), and
//   - leaf/node/domain labels cannot collide across business domains (a digital-key
//     leaf hash can never be re-interpreted as an OTA or V2X node hash).
//
// The empty leaf-set / nil-input cases return a deterministic, still-non-empty
// domain commitment, never the empty string (fail-closed).

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

// h256 computes SHA-256 over domain || len(part0) || part0 || len(part1) || ... .
// Every part is length-prefixed big-endian uint64 so the byte layout is
// language-neutral (Go / Python / Solidity / C++).
func h256(domain string, parts ...[]byte) []byte {
	h := sha256.New()
	h.Write([]byte(domain))
	var lb [8]byte
	for _, p := range parts {
		binary.BigEndian.PutUint64(lb[:], uint64(len(p)))
		h.Write(lb[:])
		h.Write(p)
	}
	return h.Sum(nil)
}

// h256Hex is h256 rendered as a 0x-prefixed hex string (the canonical string form
// stored in projection tables and used as chain/audit digests).
func h256Hex(domain string, parts ...[]byte) string {
	return "0x" + hex.EncodeToString(h256(domain, parts...))
}

// u64 renders v as a big-endian 8-byte slice.
func u64(v uint64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, v)
	return b
}

// zeroHex returns a fixed 64-char zero hex digest (0x followed by 64 zeros) for
// the "no previous hash" case in a local evidence chain. It is never treated as
// a real anchor.
const zeroHex = "0x0000000000000000000000000000000000000000000000000000000000000000"
