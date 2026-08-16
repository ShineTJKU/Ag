// demo_engine.go — M8 demo Authority Engine assembly (TASK-057).
// In-memory all-allow providers so the mqtt-ingress E2E exercises the FULL
// chain (Inbox dedup → envelope verify → authorize → business) without
// external KERI/Besu services. DEMO ONLY — decisions carry no production
// authority; the engine is wired via AEGIS_DEMO_ENGINE=1.
package authority

import (
	"context"
	"crypto/ed25519"
	"errors"
)

// DemoKERIProvider returns the configured public key for any aid/seq and
// reports no fork/stale — DEMO ONLY.
type DemoKERIProvider struct {
	Key ed25519.PublicKey
}

func (d *DemoKERIProvider) ControlKeyFor(_ context.Context, _ string, _ uint64) (ed25519.PublicKey, error) {
	if len(d.Key) != ed25519.PublicKeySize {
		return nil, errors.New("demo keri: no key configured")
	}
	return d.Key, nil
}
func (d *DemoKERIProvider) IsForked(_ context.Context, _ string, _ uint64) (bool, error) { return false, nil }
func (d *DemoKERIProvider) IsStaleKey(_ context.Context, _ string, _ uint64) (bool, error) { return false, nil }

// demoProviders builds an all-allow provider set (DEMO ONLY).
func demoProviders(key ed25519.PublicKey) Providers {
	return Providers{
		KERI:       &DemoKERIProvider{Key: key},
		Governance: &demoGov{},
		Binding:    &demoBind{},
		Capability: &demoCap{},
		Projection: &demoProj{},
		ReplayCheck: func(_ context.Context, _ string) (bool, error) { return true, nil },
	}
}

// NewDemoEngine builds the demo engine (M8 ingress E2E). key is the operator
// Ed25519 public key used to sign command/OTA envelopes.
func NewDemoEngine(key ed25519.PublicKey) *Engine {
	return NewEngine(demoProviders(key), nil)
}

type demoGov struct{}

func (g *demoGov) ControlState(_ context.Context, _ string) (string, error) { return "ACTIVE", nil }
func (g *demoGov) CurrentControlEpoch(_ context.Context, _ string) (uint64, error) { return 0, nil }

type demoBind struct{}

func (b *demoBind) ValidateBinding(_ context.Context, _, _, _ string) (bool, error) { return true, nil }

type demoCap struct{}

func (c *demoCap) IsValid(_ context.Context, _ string) (bool, error) { return true, nil }
func (c *demoCap) AllowsAction(_ context.Context, _, _, _ string) (bool, error) { return true, nil }

type demoProj struct{}

func (p *demoProj) ProjectedState(_ context.Context, _ string) (string, error) { return "FINALIZED", nil }
