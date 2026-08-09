package ingress

// FuturePC5Adapter declares the EXTERNAL boundary for PC5 / 802.11p V2X
// radio ingress (trustbase plan step 7).
//
// IMPORTANT — THIS IS NOT A SIMULATION:
//   PC5 (LTE-V2X) and 802.11p (DSRC) are real radio technologies that require
//   dedicated RF hardware, MAC/PHY adaptation, and the certificate / EAT
//   exchange defined by the V2X PKI (IEEE 1609.2). This cloud process does not
//   implement, and explicitly refuses to fake, that radio stack. The
//   FuturePC5Adapter is a *boundary declaration* shipped so that architectures
//   and tests can depend on a stable seam for a future real adapter that lands
//   on the SAME vehicle.v2x.decision pipeline after its own identity and
//   signature gate.
//
// BOUNDARY CONTRACT:
//   - A real PC5 adapter MUST perform PHY/MAC capture and 1609.2 certificate
//     verification OUTSIDE this process, then emit the same canonical
//     bus.Message to vehicle.v2x.decision (via V2XIngressPort) that HTTP and
//     Replay produce.
//   - Until that adapter exists and is wired with real radio metadata, every
//     call to Ingest returns ErrNotSupported. Nothing is emitted. No decision
//     is made on an unauthenticated radio claim — fail-closed.

import "context"

// FuturePC5Adapter is the external PC5/802.11p boundary declaration. It is an
// intentionally empty concrete type whose only behavior is to fail closed.
type FuturePC5Adapter struct{}

// NewFuturePC5Adapter constructs the external PC5/802.11p boundary. The
// returned adapter never admits observations; it exists to declare the seam.
func NewFuturePC5Adapter() *FuturePC5Adapter {
	return &FuturePC5Adapter{}
}

// Ingest always fails closed with ErrNotSupported: this boundary has no real
// radio adapter wired, and this package refuses to simulate PHY/MAC.
func (a *FuturePC5Adapter) Ingest(ctx context.Context, m *V2XMessage) error {
	return ErrNotSupported
}
