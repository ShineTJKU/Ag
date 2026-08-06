package workloadbinding

import (
	"sync"
	"time"
)

// Layer identifies the rate-limit dimension (§70.5: user, Binding, Organization
// and IP multi-layer rate limiting).
type Layer string

const (
	LayerUser    Layer = "user"
	LayerIP      Layer = "ip"
	LayerBinding Layer = "binding"
	LayerOrg     Layer = "organization"
)

// RateLimitResult is the outcome of a rate-limit evaluation.
type RateLimitResult struct {
	Allowed    bool
	Err        *Error
	Remaining  int
	ResetAfter time.Duration
	Layer      Layer
	Key        string
	// WindowCount is the number of requests in the current window (informational).
	WindowCount int
}

// RateLimiter is a conservative fixed-window limiter. For production use the
// values must be distributed (e.g. Redis token bucket); this in-memory
// implementation is deterministic and safe for local verification of the
// multi-layer policy contract (§70.5).
type RateLimiter struct {
	mu       sync.Mutex
	max      map[Layer]int
	window   map[Layer]time.Duration
	counters map[Layer]map[string]*windowState
	clock    func() time.Time
}

type windowState struct {
	windowStart time.Time
	count       int
}

// NewRateLimiter builds a limiter for the four layers. A zero/negative max for
// a layer disables that layer (unlimited).
func NewRateLimiter(maxPerWindow map[Layer]int, windowDuration time.Duration, clock func() time.Time) *RateLimiter {
	if clock == nil {
		clock = time.Now
	}
	if windowDuration <= 0 {
		windowDuration = time.Minute
	}
	rl := &RateLimiter{
		max:      map[Layer]int{},
		window:   map[Layer]time.Duration{},
		counters: map[Layer]map[string]*windowState{},
		clock:    clock,
	}
	for _, l := range []Layer{LayerUser, LayerIP, LayerBinding, LayerOrg} {
		rl.max[l] = maxPerWindow[l]
		rl.window[l] = windowDuration
		rl.counters[l] = map[string]*windowState{}
	}
	return rl
}

// Allow checks and consumes a token for a layer+key. All four layers must be
// evaluated by the caller; Allow is per-layer. Evaluate() is the combined check.
func (rl *RateLimiter) Allow(layer Layer, key string) *RateLimitResult {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	maxN := rl.max[layer]
	if maxN <= 0 {
		return &RateLimitResult{Allowed: true, Layer: layer, Key: key, Remaining: -1}
	}
	now := rl.clock()
	state := rl.counters[layer][key]
	if state == nil || now.Sub(state.windowStart) >= rl.window[layer] {
		state = &windowState{windowStart: now, count: 0}
		rl.counters[layer][key] = state
	}
	if state.count >= maxN {
		resetIn := rl.window[layer] - now.Sub(state.windowStart)
		if resetIn < 0 {
			resetIn = 0
		}
		return &RateLimitResult{
			Allowed: false, Err: ferr(ErrKindRateLimited, "request rate limit exceeded", "rate limited layer="+string(layer)),
			Remaining: 0, ResetAfter: resetIn, Layer: layer, Key: key, WindowCount: state.count,
		}
	}
	state.count++
	return &RateLimitResult{
		Allowed: true, Layer: layer, Key: key,
		Remaining: maxN - state.count, WindowCount: state.count,
	}
}

// Evaluate runs the multi-layer policy atomically (user, IP, binding, org). It
// returns the first failing layer, or a single allowed result.
func (rl *RateLimiter) Evaluate(keys map[Layer]string) *RateLimitResult {
	for _, layer := range []Layer{LayerUser, LayerIP, LayerBinding, LayerOrg} {
		key := keys[layer]
		if key == "" {
			continue
		}
		res := rl.Allow(layer, key)
		if !res.Allowed {
			return res
		}
	}
	return &RateLimitResult{Allowed: true}
}
