// chain_guard.go implements chain-quorum-loss / single-validator-loss detection
// (06 V-RESILIENCE "失去法定人数 / Besu单节点丢失", preview.md §73, T-16).
//
// Approach: the chain client observes block progression via eth_blockNumber.
// In QBFT, the observable symptom of quorum loss OR validator loss is finality
// stall (block number stops advancing for longer than the configured stall
// window). We keep a monotonic last-seen block; if the chain stops advancing
// past the stall window, we declare the chain unavailable and drop the health
// state (admission gates then refuse new authorization).
//
// We deliberately do NOT pretend to count validators from a light client; the
// authoritative quorum decision is chain-side. This guard is the fail-closed
// *observer* that turns "no finality" into an actionable READ_ONLY / DEGRADED
// state so no new on-chain authorization is admitted.
package resilience

import (
	"fmt"
	"time"
)

// BlockNumberProbe is the minimal read-only abstraction over the chain used by
// the quorum guard. Production wiring uses apps/cloud-workers-go/internal/chain.
type BlockNumberProbe interface {
	// LatestBlockNumber returns the latest finalized block number, or an error
	// if the chain endpoint is unreachable / not finalizing.
	LatestBlockNumber() (uint64, error)
}

// ChainQuorumGuard monitors finality progression and detects quorum loss.
type ChainQuorumGuard struct {
	probe        BlockNumberProbe
	stallWindow  time.Duration // no finality for this long => quorum loss
	lastBlock    uint64
	lastProgress time.Time
	// ErrStallReached is sticky until Reset is called.
	stalled bool
}

// NewChainQuorumGuard builds a guard. stallWindow must be > 0.
func NewChainQuorumGuard(probe BlockNumberProbe, stallWindow time.Duration) (*ChainQuorumGuard, error) {
	if probe == nil {
		return nil, fmt.Errorf("chain_guard: nil probe")
	}
	if stallWindow <= 0 {
		return nil, fmt.Errorf("chain_guard: stall_window must be > 0")
	}
	return &ChainQuorumGuard{
		probe:       probe,
		stallWindow: stallWindow,
	}, nil
}

// Observe samples the chain once. It returns:
//
//	(true, nil)   if finality is advancing normally
//	(false, nil)  if finality stalled past the window (quorum / validator loss)
//	(false, err)  if the probe errored (endpoint unreachable) — treat as timeout
//
// The guard is sticky: once a stall is declared it remains until Reset.
func (g *ChainQuorumGuard) Observe(now time.Time) (healthy bool, err error) {
	block, err := g.probe.LatestBlockNumber()
	if err != nil {
		g.stalled = true
		return false, fmt.Errorf("chain_guard: chain probe error: %w", err)
	}
	if g.lastBlock == 0 {
		g.lastBlock = block
		g.lastProgress = now
		return true, nil
	}
	if block > g.lastBlock {
		// finality advancing => healthy
		g.lastBlock = block
		g.lastProgress = now
		g.stalled = false
		return true, nil
	}
	// block did not advance
	if block == g.lastBlock && g.lastProgress.IsZero() {
		g.lastProgress = now
	}
	if now.Sub(g.lastProgress) >= g.stallWindow {
		g.stalled = true
		return false, nil
	}
	return !g.stalled, nil
}

// IsStalled reports whether a quorum/finality stall is currently latched.
func (g *ChainQuorumGuard) IsStalled() bool { return g.stalled }

// Reset clears the latched stall and the last-seen block. Call after a
// validator is restored / quorum recovered and the chain is advancing again.
func (g *ChainQuorumGuard) Reset() {
	g.stalled = false
	g.lastBlock = 0
	g.lastProgress = time.Time{}
}

// DeriveHealthState maps a healthy/stalled result to the frozen operational
// health state (07 §3) so admission gates can act:
//
//	healthy  -> StateReady
//	stalled  -> StateReadOnly  (no new authorization while chain has no finality)
func DeriveHealthState(healthy bool) HealthState {
	if healthy {
		return StateReady
	}
	return StateReadOnly
}

// fakeBlockProbe is a controllable BlockNumberProbe for tests.
type fakeBlockProbe struct {
	block uint64
	err   error
}

func (f *fakeBlockProbe) LatestBlockNumber() (uint64, error) {
	return f.block, f.err
}
