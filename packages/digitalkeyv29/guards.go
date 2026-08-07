package digitalkeyv29

// guards.go — the digital-key security guards that audit-WP3 flagged as missing
// (GAP-1 lease expiry, GAP-2 stale epoch, GAP-3 duplicate nonce). Fail-closed:
// an expired lease / stale slot / replayed nonce is always refused.

func (e *Engine) nowEpochSec() uint64 {
	return uint64(e.now().Unix())
}

// leaseExpired reports whether the current engine clock has passed the lease
// validity window or slot window (<= is the fail-closed boundary: a reached
// ValidUntil/SlotEnd can no longer start an offline reservation, s11.2).
func (e *Engine) leaseExpired(l *OfflineAccessLease) bool {
	now := e.nowEpochSec()
	if l.ValidUntil != 0 && l.ValidUntil <= now {
		return true
	}
	if l.SlotEnd != 0 && uint64(l.SlotEnd) <= now {
		return true
	}
	return false
}

// slotStaleEpoch reports whether a slot carries an epoch OLDER than the current
// epoch of its governing lease/grant. The global-uniqueness key is only a
// uniqueness backstop; a slot must not regress the epoch ladder (capability and
// slot epochs are monotonic). Old-epoch use is refused and settles as
// STALE_CHECKPOINT_USE, never SETTLED_VALID.
func slotStaleEpoch(s *UseSlot, l *OfflineAccessLease, g *DigitalKeyGrant) bool {
	if s.SlotEpoch < l.SlotEpoch {
		return true
	}
	if g != nil && s.CapabilityEpoch < g.GrantEpoch {
		return true
	}
	return false
}

// nonceAlreadySeen reports whether a phone/vehicle nonce was already consumed
// on a slot (nonce-replay guard, 13.1/13.2). A nonce must be single-use.
func nonceAlreadySeen(seen []string, nonce string) bool {
	for _, n := range seen {
		if n == nonce {
			return true
		}
	}
	return false
}

// appendSeen returns a copy of seen with nonce appended so the caller's
// Registry-copied struct never aliases the stored backing array across
// SaveSlot/GetSlot round-trips.
func appendSeen(seen []string, nonce string) []string {
	out := make([]string, len(seen), len(seen)+1)
	copy(out, seen)
	return append(out, nonce)
}

// grantEpoch returns the grant current capability epoch (0 for a nil/missing
// grant, which the stale guard then treats as non-stale on the capability axis).
func grantEpoch(g *DigitalKeyGrant) uint64 {
	if g == nil {
		return 0
	}
	return g.GrantEpoch
}
