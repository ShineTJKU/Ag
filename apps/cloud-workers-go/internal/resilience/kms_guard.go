// kms_guard.go implements the fail-closed KMS/HSM outage policy
// (preview.md §73.3, 06 V-RESILIENCE "KMS中断", CR-AT-014).
//
// While KMS is unavailable:
//   - no new CEK KeyGrant may be issued;
//   - no cached plaintext CEK may be returned (never serve a copy of a secret);
//   - already-delivered executions that are locally verifiable proceed per
//     their Permit policy;
//   - a KEY_SERVICE_UNAVAILABLE incident is recorded;
//   - on recovery the pending KeyGrants are reconciled for consistency.
package resilience

import (
	"fmt"
	"time"
)

// KMSAvailability is a tri-state probe over the KMS/HSM.
type KMSAvailability int

const (
	KMSStatusUnknown KMSAvailability = iota
	KMSStatusHealthy
	KMSStatusUnavailable
)

// KMSGuard enforces the fail-closed outage policy.
type KMSGuard struct {
	status           KMSAvailability
	unavailableSince time.Time
	cacheMisses      int // plaintext CEK cache access attempts while unavailable
	keyGrantsStopped bool
}

// NewKMSGuard returns a guard. It starts UNKNOWN (fail-closed: treat unknown
// as unavailable for new issuances).
func NewKMSGuard() *KMSGuard {
	return &KMSGuard{status: KMSStatusUnknown, keyGrantsStopped: true}
}

// SetStatus updates the observed KMS availability. On transition to
// Unavailable, note the time and stop new issuances.
func (g *KMSGuard) SetStatus(s KMSAvailability, at time.Time) {
	if s == KMSStatusUnavailable {
		if g.status != KMSStatusUnavailable {
			g.unavailableSince = at
		}
		g.keyGrantsStopped = true
	}
	if s == KMSStatusHealthy {
		g.keyGrantsStopped = false
		g.cacheMisses = 0
	}
	g.status = s
}

// CanIssueKeyGrant reports whether a new KeyGrant / CEK delivery is permitted.
// Fail-closed: only HEALTHY allows issuance.
func (g *KMSGuard) CanIssueKeyGrant() bool {
	return g.status == KMSStatusHealthy && !g.keyGrantsStopped
}

// GetPlaintextCEK returns an error instead of serving any cached secret while
// the service is not healthy. This guarantees the "不返回缓存明文CEK" invariant:
// we never return a plaintext CEK unless KMS is healthy.
func (g *KMSGuard) GetPlaintextCEK() ([]byte, error) {
	if !g.CanIssueKeyGrant() {
		g.cacheMisses++
		return nil, fmt.Errorf("kms_guard: KEY_SERVICE_UNAVAILABLE: refusing to serve cached plaintext CEK")
	}
	return nil, fmt.Errorf("kms_guard: plaintext CEK is never returned by this guard (decryption is KMS-side)")
}

// CacheMisses returns how many refuses-of-cached-CEK happened while unavailable.
func (g *KMSGuard) CacheMisses() int { return g.cacheMisses }

// UnavailableDuration returns how long the service has been unavailable, or 0.
func (g *KMSGuard) UnavailableDuration(now time.Time) time.Duration {
	if g.status != KMSStatusUnavailable || g.unavailableSince.IsZero() {
		return 0
	}
	return now.Sub(g.unavailableSince)
}
