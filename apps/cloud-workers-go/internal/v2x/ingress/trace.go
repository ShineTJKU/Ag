package ingress

// Replay trace schema — the standardized input format for the ReplayVXAdapter.
//
// The normalized trace is the documented exchange format for V2X decision
// replay (dev, demo, and research use). A trace is a JSON array of entries
// with exactly these six canonical fields (plan step 7:
// "timestamp/sender_id/message_type/payload/signature/position"), plus the
// transport identity binding required to emit the canonical stream envelope.
//
// SECURITY CONTRACT
//   A trace entry is a *recorded* observation. The Replay adapter never
//   verifies a live signature and never sets SigVerified=true; it carries the
//   recorded signature verbatim so the v2x-worker's own signature/replay gate
//   remains authoritative (fail-closed). Replaying a captured signature is the
//   point of "replay" research and is deliberately routed through the same
//   downstream checks as production — it is NOT a bypass.
//
// IDENTITY BINDING (why sender_id must equal vehicle_id)
//   The v2x-worker's parseV2XEvent (P0-1) rejects any envelope whose payload
//   source_id differs from the envelope vehicle_id. Since the replay adapter
//   emits exactly the canonical envelope the production worker consumes, a
//   trace entry whose sender is not the reporting vehicle would be rejected
//   downstream. The trace schema therefore enforces sender_id == vehicle_id so
//   every replayed entry is consumable by the unchanged upper loop. (Reporting
//   observations ABOUT other entities is the candidate/support BFT model, not
//   a separate physical radio sender; it stays out of scope for this ingress.)

import (
	"encoding/json"
	"fmt"
)

// TraceEntry is one normalized V2X observation in a replay trace.
// The six canonical fields are: timestamp / sender_id / message_type /
// payload / signature / position. vehicle_id and gateway_id are required for
// the transport binding (the canonical envelope carries them); sender_id MUST
// equal vehicle_id (see IDENTITY BINDING above).
type TraceEntry struct {
	Timestamp   int64  `json:"timestamp"`
	SenderID    string `json:"sender_id"`
	MessageType string `json:"message_type"`
	Payload     string `json:"payload"`
	Signature   string `json:"signature"`
	Position    string `json:"position"`

	// Transport identity binding (required to emit the canonical envelope).
	VehicleID string `json:"vehicle_id"`
	GatewayID string `json:"gateway_id"`
}

// DecodeTrace parses a raw JSON trace (array of TraceEntry) and validates
// every entry with ValidateTraceEntry. Returns the entries in order.
func DecodeTrace(raw []byte) ([]TraceEntry, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("decode trace: empty input")
	}
	var entries []TraceEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, fmt.Errorf("decode trace: %w", err)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("decode trace: trace has no entries")
	}
	for i := range entries {
		if err := ValidateTraceEntry(&entries[i]); err != nil {
			return nil, fmt.Errorf("decode trace: entry %d: %w", i, err)
		}
	}
	return entries, nil
}

// ValidateTraceEntry asserts the normalized-trace admission rules. It is
// fail-closed: every admission-relevant field must be present and the
// identity must satisfy the worker P0-1 binding.
func ValidateTraceEntry(e *TraceEntry) error {
	if e == nil {
		return fmt.Errorf("nil entry")
	}
	if e.Timestamp <= 0 {
		return fmt.Errorf("timestamp must be a positive unix-seconds value")
	}
	if e.SenderID == "" {
		return fmt.Errorf("sender_id is required")
	}
	if e.MessageType == "" {
		return fmt.Errorf("message_type is required")
	}
	if e.Payload == "" {
		return fmt.Errorf("payload is required")
	}
	// Signature and position are part of the canonical six-field schema but a
	// trace may omit them (an unsigned / non-positioned synthetic scenario);
	// absence is allowed.
	if e.VehicleID == "" {
		return fmt.Errorf("vehicle_id is required (envelope transport binding)")
	}
	if e.GatewayID == "" {
		return fmt.Errorf("gateway_id is required (envelope transport binding)")
	}
	// P0-1 binding: a replayed entry must be consumable by the unchanged
	// worker, which rejects payload source_id != envelope vehicle_id.
	if e.SenderID != e.VehicleID {
		return fmt.Errorf("sender_id %q must equal vehicle_id %q (worker P0-1 identity binding)", e.SenderID, e.VehicleID)
	}
	return nil
}

// ToV2XMessage builds a normalized V2XMessage from a TraceEntry. Signature is
// carried verbatim and SigVerified is always false (the Replay adapter cannot
// authenticate a live signature).
func (e *TraceEntry) ToV2XMessage(msgID string, seq int64) *V2XMessage {
	return &V2XMessage{
		Timestamp:      e.Timestamp,
		SenderID:       e.SenderID,
		MessageType:    e.MessageType,
		Payload:        e.Payload,
		Signature:      e.Signature,
		Position:       e.Position,
		MessageID:      msgID,
		VehicleID:      e.VehicleID,
		GatewayID:      e.GatewayID,
		IdempotencyKey: msgID,
		Seq:            seq,
		Nonce:          msgID,
		// SigVerified MUST stay false: a replayed trace carries captured
		// signatures; the downstream worker signature/replay gate is the
		// authority. Setting it true here would be an authenticity bypass.
		SigVerified: false,
	}
}
