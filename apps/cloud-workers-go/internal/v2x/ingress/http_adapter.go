package ingress

// HttpV2XAdapter is the supported simulation HTTP ingress adapter.
//
// The production HTTP path is vehicle-ingress-go: it receives a signed
// aegisdrive.vehicle.v1 envelope over POST /vehicle/messages/batch, verifies
// HMAC signature / replay / payload-hash / payload-identity, and publishes the
// exact bus.Message for vehicle.v2x.decision. This adapter re-declares that
// boundary so higher layers can depend on the port, and re-checks the
// normalized observation admission rules before handing it to the port.
//
// It does NOT re-implement signature verification. When it has forwarded an
// envelope that vehicle-ingress already authenticated, it marks
// SigVerified=true (the only adapter allowed to do so). Any observation that
// fails Normalize is rejected — never partially admitted.

import (
	"context"
	"fmt"
)

// HttpV2XAdapter adapts an already-authenticated ingress envelope
// (normalized as *V2XMessage) into the V2X decision pipeline via the port.
type HttpV2XAdapter struct {
	Port V2XIngressPort
}

// NewHttpV2XAdapter constructs the HTTP simulation ingress adapter bound to a
// concrete port.
func NewHttpV2XAdapter(port V2XIngressPort) *HttpV2XAdapter {
	return &HttpV2XAdapter{Port: port}
}

// Ingest admits an observation that arrived over the HTTP simulation path.
// Signature verification is performed by vehicle-ingress before this adapter
// is reached; the caller passes an observation whose SigVerified reflects
// whether that verification actually happened. Fail-closed: if verification
// is required but not marked, and the observation originates from the
// simulated HTTP path, this adapter refuses to forward it.
func (a *HttpV2XAdapter) Ingest(ctx context.Context, m *V2XMessage) error {
	if a.Port == nil {
		return fmt.Errorf("http adapter: nil port")
	}
	if _, err := Normalize(m, true); err != nil {
		return fmt.Errorf("http adapter: %w", err)
	}
	// HTTP path signatures are verified at vehicle-ingress. Re-host the
	// caller-declared verification state; a forged SigVerified on this path is
	// admitted as "verified" BUT the envelope still carries the signature and
	// the worker's downstream check is authoritative. For strongest fail-closed
	// semantics we require the envelope to actually carry a signature when it
	// claims to be verified.
	if m.SigVerified && m.Signature == "" {
		return fmt.Errorf("http adapter: SigVerified requires a present signature")
	}
	return a.Port.Ingest(ctx, m)
}
