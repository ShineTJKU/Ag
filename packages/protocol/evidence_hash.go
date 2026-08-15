package protocol

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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
//
// NAMESPACE (docs/protocols/EVENT_HASH_NAMESPACE.md): this is
// **EvidenceEventHashV1** (AEGIS-EVIDENCE-V1). `EventHash` is kept as the
// legacy alias; new code should call EvidenceEventHashV1.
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

// EvidenceEventHashV1 is the namespaced canonical entry point for the
// AEGIS-EVIDENCE-V1 7-field formula (docs/protocols/EVENT_HASH_NAMESPACE.md).
// Identical to EventHash — the algorithm is unchanged.
func EvidenceEventHashV1(protocolVersion, vehicleID, gatewayID, eventType string, sequenceNumber int64, prevEventHash, payloadHash string) string {
	return EventHash(protocolVersion, vehicleID, gatewayID, eventType, sequenceNumber, prevEventHash, payloadHash)
}

// EventHashEntry is a (sequence_number, event_hash) pair used as Merkle leaf
// input. BuildMerkleTree (merkle.go) is the ONLY batch integrity root entry
// point — there is no longer a legacy concat-hash BatchRoot function.
type EventHashEntry struct {
	SequenceNumber int64
	EventHash      string
}

// FirstEventPrevHash is the sentinel prev_event_hash for the first event in a
// chain. Per contract §8.1.
const FirstEventPrevHash = "-"
