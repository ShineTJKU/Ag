package authorityruntime

// trust.go — TrustPort adapter (V2.9.2 §100.2 digital-key + G3-WIRING).
//
// The digital-key reputation band mapping (score → level / service_status)
// used to live as `reputationLevel` inside
// apps/cloud-workers-go/internal/digitalkey/worker.go (DEG-1 duplication).
// This adapter is the AuthorityRuntime home for the canonical mapping so the
// digital-key worker delegates here instead of re-implementing the bands.
//
// Frozen reference bands (mirror the V2X reputation model shared for the
// digital-key audit path):
//
//	>= 70 → HIGH         (ACTIVE)
//	>= 40 → MEDIUM       (ACTIVE_WITH_MONITORING)
//	>= 20 → LOW          (RESTRICTED)
//	<  20 → CRITICAL     (SUSPENDED)

// TrustAdapter implements TrustPort for a digital-key / cross-domain subject.
type TrustAdapter struct{}

// NewTrustAdapter constructs the canonical reputation-band TrustPort.
func NewTrustAdapter() *TrustAdapter { return &TrustAdapter{} }

var _ TrustPort = (*TrustAdapter)(nil)

// Evaluate maps a numeric reputation score to (level, serviceStatus) using the
// canonical bands.
func (a *TrustAdapter) Evaluate(score float64) (level, serviceStatus string) {
	switch {
	case score >= 70:
		return "HIGH", "ACTIVE"
	case score >= 40:
		return "MEDIUM", "ACTIVE_WITH_MONITORING"
	case score >= 20:
		return "LOW", "RESTRICTED"
	default:
		return "CRITICAL", "SUSPENDED"
	}
}
