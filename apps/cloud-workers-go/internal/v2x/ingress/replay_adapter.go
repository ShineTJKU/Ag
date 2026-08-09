package ingress

// ReplayVXAdapter is the supported simulation replay ingress adapter.
//
// It consumes the standardized normalized trace (see TraceEntry) and replays
// each entry through the V2XIngressPort as a canonical
// vehicle.v2x.decision bus.Message — the exact shape production
// vehicle-ingress emits and the v2x-worker consumes unchanged. This is a
// *simulation ingress*: it exists for dev/demo/research (trustbase plan
// step 7) and deliberately routes through the IDENTICAL downstream
// identity / reputation / candidate / evidence / settlement gates as the HTTP
// path. It is NOT a production security bypass and it does NOT fake PHY/MAC.
//
// SECURITY NOTES
//   - SigVerified is always false for replayed entries (captured signatures).
//     The worker's own signature/replay gate remains authoritative.
//   - A trace entry is only admitted if it passes ValidateTraceEntry
//     (fail-closed).
//   - Replay is intended for recorded, trusted traces. Callers must treat the
//     trace file as in-process authority the same way vehicle-ingress trusts a
//     signed envelope.

import (
	"context"
	"fmt"
)

// ReplayVXAdapter replays a normalized trace through the ingress port.
type ReplayVXAdapter struct {
	Port V2XIngressPort
}

// NewReplayVXAdapter constructs the replay simulation ingress adapter.
func NewReplayVXAdapter(port V2XIngressPort) *ReplayVXAdapter {
	return &ReplayVXAdapter{Port: port}
}

// Replay decodes a normalized trace (raw JSON) and forwards every entry
// through the port in order. A prefix used to derive unique per-entry IDs is
// applied so replay is idempotent-friendly at the worker (event_id unique).
// It returns the number of entries admitted; any admission failure aborts the
// whole replay (fail-closed, no partial replay is reported as success).
func (a *ReplayVXAdapter) Replay(ctx context.Context, traceJSON []byte, prefix string) (int, error) {
	if a.Port == nil {
		return 0, fmt.Errorf("replay: nil port")
	}
	entries, err := DecodeTrace(traceJSON)
	if err != nil {
		return 0, err
	}
	if prefix == "" {
		prefix = "replay"
	}
	for i, e := range entries {
		msgID := fmt.Sprintf("%s-%06d", prefix, i)
		msg := (&e).ToV2XMessage(msgID, int64(i+1))
		// First admit through Normalize with the replay (non-verifying) rule
		// then hand to the port.
		if _, err := Normalize(msg, false); err != nil {
			return i, fmt.Errorf("replay: entry %d: %w", i, err)
		}
		if err := a.Port.Ingest(ctx, msg); err != nil {
			return i, fmt.Errorf("replay: entry %d: %w", i, err)
		}
	}
	return len(entries), nil
}
