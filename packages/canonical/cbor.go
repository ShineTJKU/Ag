// Package canonical implements the AEGIS-DETERMINISTIC-CBOR-V1 canonical encoding
// profile (spec: 05 canonical-encoding.md).
//
// Profile guarantees:
//   - deterministic byte output for a given logical value
//   - map keys sorted by canonical bytewise ordering of their encoded keys
//   - no floating point
//   - integer times encoded as unsigned integers (UTC unix seconds)
//   - enum values encoded as fixed integers
//   - missing map keys differ from present-but-empty keys
//
// This package is dependency-free so the exact output bytes can be reproduced
// in Python / Solidity / C++ test vectors.
package canonical

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"sort"
)

// cborType is the top-3 bits of a CBOR initial byte.
type cborType byte

const (
	cborUTF8String cborType = 0x60 // major type 3
	cborByteString cborType = 0x40 // major type 2
	cborUnsigned   cborType = 0x00 // major type 0
	cborMap        cborType = 0xA0 // major type 5
	cborArray       cborType = 0x80 // major type 4
)

func appendHead(buf *bytes.Buffer, mt cborType, value uint64) error {
	switch {
	case value < 24:
		buf.WriteByte(byte(mt) | byte(value))
	case value <= 0xff:
		buf.WriteByte(byte(mt) | 24)
		buf.WriteByte(byte(value))
	case value <= 0xffff:
		buf.WriteByte(byte(mt) | 25)
		buf.Write([]byte{byte(value >> 8), byte(value)})
	case value <= 0xffffffff:
		buf.WriteByte(byte(mt) | 26)
		buf.Write([]byte{byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value)})
	default:
		buf.WriteByte(byte(mt) | 27)
		buf.Write([]byte{
			byte(value >> 56), byte(value >> 48), byte(value >> 40), byte(value >> 32),
			byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value),
		})
	}
	return nil
}

// EncodeUint writes a CBOR unsigned integer (major type 0).
func EncodeUint(v uint64) []byte {
	var buf bytes.Buffer
	appendHead(&buf, cborUnsigned, v)
	return buf.Bytes()
}

// EncodeText writes a CBOR text string (major type 3) with utf-8 bytes.
func EncodeText(s string) []byte {
	b := []byte(s)
	var buf bytes.Buffer
	appendHead(&buf, cborUTF8String, uint64(len(b)))
	buf.Write(b)
	return buf.Bytes()
}

// EncodeBytes writes a CBOR byte string (major type 2).
func EncodeBytes(b []byte) []byte {
	var buf bytes.Buffer
	appendHead(&buf, cborByteString, uint64(len(b)))
	buf.Write(b)
	return buf.Bytes()
}

// EncodeArray writes the header for an array of length n (major type 4).
func EncodeArray(n int) []byte {
	var buf bytes.Buffer
	appendHead(&buf, cborArray, uint64(n))
	return buf.Bytes()
}

// mapEntry is a key/value pair whose key bytes participate in canonical
// ordering (keys are pre-encoded text strings).
type mapEntry struct {
	rawKey []byte // encoded key (CBOR text string)
	val    []byte // encoded value
}

// canonicalKeyBytes returns the bytewise representation used to sort map keys.
// Per RFC 8949 4.2.1, keys are sorted by their encoded bytes (length-prefixed),
// so shorter keys sort before longer ones sharing the same prefix.
func canonicalKeyBytes(k []byte) []byte { return k }

// encodeMap canonically sorts entries by their encoded key bytes.
func encodeMap(entries []mapEntry) []byte {
	sort.SliceStable(entries, func(i, j int) bool {
		return bytes.Compare(canonicalKeyBytes(entries[i].rawKey), canonicalKeyBytes(entries[j].rawKey)) < 0
	})
	var buf bytes.Buffer
	appendHead(&buf, cborMap, uint64(len(entries)))
	for _, e := range entries {
		buf.Write(e.rawKey)
		buf.Write(e.val)
	}
	return buf.Bytes()
}

// Object encodes an ordered set of named fields into a canonical CBOR map.
// Key order is sorted before emission, so caller order never affects output.
func Object(fields map[string][]byte) []byte {
	entries := make([]mapEntry, 0, len(fields))
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		entries = append(entries, mapEntry{rawKey: EncodeText(k), val: fields[k]})
	}
	return encodeMap(entries)
}

// ObjectOrdered encodes fields preserving NO caller order (always canonical).
// Provided for tests of V-CANON-002 (field order independence).

// HexToBytes parses a 0x-prefixed hex string into raw bytes.
func HexToBytes(s string) ([]byte, error) {
	s = trim0x(s)
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("canonical: invalid hex %q: %w", s, err)
	}
	return b, nil
}

func trim0x(s string) string {
	if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		return s[2:]
	}
	return s
}

