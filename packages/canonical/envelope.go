package canonical

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
)

// EnvelopeParams carries the metadata that prefixes a canonical payload before
// hashing. The canonical-encoding.md rule 10 defines the envelope as:
//
//	H( domain || schema_id || schema_version || algorithm_id || length || bytes )
//
// All length-prefixed integer fields (schema_version, algorithm_id, length) are
// encoded as unsigned 64-bit big-endian so the byte layout is language-neutral.
type EnvelopeParams struct {
	Domain        string // e.g. "AEGIS:TRUST:EVENT:v1"
	SchemaID      []byte // 32 bytes
	SchemaVersion uint32
	AlgorithmID   uint32
}

// Begin assembles the full preimage bytes for an envelope over payload.
func (p EnvelopeParams) Begin(payload []byte) []byte {
	buf := make([]byte, 0, len(p.Domain)+32+8+8+8+len(payload))
	buf = append(buf, []byte(p.Domain)...)
	buf = append(buf, p.SchemaID...)
	var scratch [8]byte
	binary.BigEndian.PutUint64(scratch[:], uint64(p.SchemaVersion))
	buf = append(buf, scratch[:]...)
	binary.BigEndian.PutUint64(scratch[:], uint64(p.AlgorithmID))
	buf = append(buf, scratch[:]...)
	binary.BigEndian.PutUint64(scratch[:], uint64(len(payload)))
	buf = append(buf, scratch[:]...)
	buf = append(buf, payload...)
	return buf
}

// Digest returns the SHA-256 of the envelope preimage.
func (p EnvelopeParams) Digest(payload []byte) []byte {
	sum := sha256.Sum256(p.Begin(payload))
	return sum[:]
}

// DigestHex returns the digest as a 0x-prefixed hex string.
func (p EnvelopeParams) DigestHex(payload []byte) string {
	return "0x" + hex.EncodeToString(p.Digest(payload))
}

// TrustEventParams returns the envelope parameters for a TrustEvent at the
// given schema version, with the object's domain string. The schema_id is
// derived deterministically from the registry.
func TrustEventParams(schemaVersion uint32) (EnvelopeParams, error) {
	if schemaVersion != 1 {
		return EnvelopeParams{}, fmt.Errorf("canonical: TrustEvent schema_version %d not supported (registry has version 1)", schemaVersion)
	}
	sid, err := SchemaIDDerivation(TypeTrustEvent, schemaVersion)
	if err != nil {
		return EnvelopeParams{}, err
	}
	return EnvelopeParams{
		Domain:        "AEGIS:TRUST:EVENT:v1",
		SchemaID:      sid,
		SchemaVersion: schemaVersion,
		AlgorithmID:   AlgoSHA256,
	}, nil
}
