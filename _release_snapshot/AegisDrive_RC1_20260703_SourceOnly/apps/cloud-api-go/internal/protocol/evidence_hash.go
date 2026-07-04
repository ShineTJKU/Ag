package protocol

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// PayloadHash computes the evidence payload hash per contract §8.1:
//
//	sha256_hex(canonical_json(payload))
//
// payload is first canonicalized (sorted keys, no whitespace), then SHA256'd.
func PayloadHash(payload interface{}) (string, error) {
	canonical, err := CanonicalJSON(payload)
	if err != nil {
		return "", fmt.Errorf("payload hash: %w", err)
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}

// EventHash computes the evidence event hash per contract §8.1:
//
//	sha256_hex(
//	    protocol_version + "|" +
//	    vehicle_id + "|" +
//	    gateway_id + "|" +
//	    event_type + "|" +
//	    sequence_number + "|" +
//	    prev_event_hash + "|" +
//	    payload_hash
//	)
//
// prevEventHash MUST be "-" for the first event in a chain (no predecessor).
// This formula is the authoritative cross-language definition — the C++
// Gateway MUST compute event_hash the same way.
func EventHash(protocolVersion, vehicleID, gatewayID, eventType string, sequenceNumber int64, prevEventHash, payloadHash string) string {
	base := strings.Join([]string{
		protocolVersion,
		vehicleID,
		gatewayID,
		eventType,
		fmt.Sprintf("%d", sequenceNumber),
		prevEventHash,
		payloadHash,
	}, "|")
	sum := sha256.Sum256([]byte(base))
	return hex.EncodeToString(sum[:])
}

// BatchRoot computes the evidence batch root per contract §8.1:
//
//	sha256_hex(join(sorted_by(sequence_number, event_hash), "|"))
//
// entries is a slice of (sequence_number, event_hash) pairs. They are sorted
// by sequence_number ascending, then their event_hash values are joined with
// "|" and SHA256'd once.
//
// NOTE: This is a linear concat-hash, NOT a Merkle tree. A real Merkle tree
// is PLANNED for a future protocol version. The current implementation is
// kept for backward compatibility with the existing evidence-worker.
type EventHashEntry struct {
	SequenceNumber int64
	EventHash      string
}

func BatchRoot(entries []EventHashEntry) string {
	if len(entries) == 0 {
		return ""
	}
	sorted := make([]EventHashEntry, len(entries))
	copy(sorted, entries)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].SequenceNumber < sorted[j].SequenceNumber
	})
	parts := make([]string, len(sorted))
	for i, e := range sorted {
		parts[i] = e.EventHash
	}
	joined := strings.Join(parts, "|")
	sum := sha256.Sum256([]byte(joined))
	return hex.EncodeToString(sum[:])
}

// FirstEventPrevHash is the sentinel prev_event_hash for the first event in a
// chain. Per contract §8.1.
const FirstEventPrevHash = "-"
