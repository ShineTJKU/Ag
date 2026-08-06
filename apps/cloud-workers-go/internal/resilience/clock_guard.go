// clock_guard.go implements monotonic-time / clock-rollback protection
// (preview.md §81.3 T-14 时间回拨, 06 V-RESILIENCE "时钟回拨", §83 P1-04 Trusted Time).
//
// The guard tracks the last-observed wall-clock across restarts and rejects any
// observation that moves strictly backwards by more than the permitted skew.
// This protects replay-counters, UseSlot consumption, ExecutionIndex and V2X
// message counters from being replayed after a malicious/buggy clock rollback.
package resilience

import (
	"fmt"
	"time"
)

// ClockDecision is the outcome of a clock observation.
type ClockDecision int

const (
	ClockOK          ClockDecision = iota
	ClockRollback    ClockDecision = iota // clock moved backwards beyond skew
	ClockSkewForward ClockDecision = iota // clock jumped forward suspiciously
)

// ClockGuard is a monotonic wall-clock guard.
type ClockGuard struct {
	maxAllowedSkew time.Duration
	maxForwardJump time.Duration
	lastObserved   time.Time
	persistFn      func(t time.Time) (time.Time, error) // persists lastObserved (nullable)
}

// NewClockGuard builds a guard. maxSkew > 0 is the acceptance window for a
// small backwards correction (NTP re-alignment). A larger backwards move is a
// rollback event.
func NewClockGuard(maxSkew, maxForwardJump time.Duration, persist func(time.Time) (time.Time, error)) *ClockGuard {
	return &ClockGuard{
		maxAllowedSkew: maxSkew,
		maxForwardJump: maxForwardJump,
		persistFn:      persist,
	}
}

// Observe evaluates a wall-clock observation against the monotonic guard.
//
//	lastObserved == 0 (cold start) -> ClockOK (no baseline yet)
//	observed < last - skew          -> ClockRollback
//	observed > last + maxForward   -> ClockSkewForward (suspicious)
//	otherwise                       -> ClockOK
//
// On ClockOK it persists the new observed time and returns it.
func (g *ClockGuard) Observe(observed, now time.Time) (ClockDecision, error) {
	if g.lastObserved.IsZero() {
		g.lastObserved = observed
		g.persistIfSet(observed, now)
		return ClockOK, nil
	}
	prev := g.lastObserved
	if observed.Before(prev.Add(-g.maxAllowedSkew)) {
		return ClockRollback, fmt.Errorf("clock_guard: rollback detected: %s -> %s (max skew %s)",
			prev.UTC().Format(time.RFC3339), observed.UTC().Format(time.RFC3339), g.maxAllowedSkew)
	}
	if g.maxForwardJump > 0 && observed.After(prev.Add(g.maxForwardJump)) {
		return ClockSkewForward, fmt.Errorf("clock_guard: suspicious forward jump: %s -> %s (max forward %s)",
			prev.UTC().Format(time.RFC3339), observed.UTC().Format(time.RFC3339), g.maxForwardJump)
	}
	g.lastObserved = observed
	g.persistIfSet(observed, now)
	return ClockOK, nil
}

// LastObserved returns the most recently accepted observed time.
func (g *ClockGuard) LastObserved() time.Time { return g.lastObserved }

func (g *ClockGuard) persistIfSet(observed, now time.Time) {
	if g.persistFn != nil {
		if t, err := g.persistFn(observed); err == nil && !t.IsZero() {
			g.lastObserved = t
		}
	}
}
