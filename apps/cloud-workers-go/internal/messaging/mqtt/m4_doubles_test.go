//go:build m4integration

// M4 in-memory provider doubles (test-only; Governance/Binding/Capability
// real wiring lands in M5/M6; KERI uses the real durable store provider).
package mqtt

import (
	"context"
)

type m4Gov struct {
	state string
	epoch uint64
}

func (g *m4Gov) ControlState(_ context.Context, _ string) (string, error) {
	return g.state, nil
}

func (g *m4Gov) CurrentControlEpoch(_ context.Context, _ string) (uint64, error) {
	return g.epoch, nil
}

type m4Bind struct {
	bound bool
}

func (b *m4Bind) ValidateBinding(_ context.Context, _, _, _ string) (bool, error) {
	return b.bound, nil
}

type m4Cap struct {
	valid  bool
	scoped bool
}

func (c *m4Cap) IsValid(_ context.Context, _ string) (bool, error) {
	return c.valid, nil
}

func (c *m4Cap) AllowsAction(_ context.Context, _, _, _ string) (bool, error) {
	return c.scoped, nil
}

type m4Proj struct {
	state string
}

func (p *m4Proj) ProjectedState(_ context.Context, _ string) (string, error) {
	return p.state, nil
}
