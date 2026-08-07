package authorityruntime

// authorityruntime is the V2.9.2 AuthorityRuntime production host (G3-WIRING).
//
// Design rule (V2.9.2 规范 #11 + §96.1): production code must call the spec
// libraries through Port/Adapter boundaries; it MUST NOT re-implement decision
// semantics inline. DEG-1 (DEG-1 双轨复刻) is eliminated by making the cloud
// workers delegate their evaluation logic to the adapters here, which forward
// to the single-source spec libraries.
//
// These ports are intentionally role-scoped so an auditor can see, from the
// boundary signature alone, which authority each production call-site depends
// on. Fail-closed is enforced at the adapter layer: a nil / unavailable
// authority input yields a Deny / no-allow result, never a fabricated positive.

import "aegisdrive/otaupgrade"

// IdentityPort is the authority for identity / KERI state and governance
// projections (§96.1 真值所有权: KEL + 受信 Validator 输出; MySQL is a cache,
// never the write-authority).
type IdentityPort interface {
	// Snapshot returns a frozen identity snapshot for a subject. Implementations
	// must read from the authoritative identity/legitimacy layer.
	Snapshot(subjectID string) (interface{}, error)
}

// TrustPort is the authority for unified trust profile evaluation (§96.1:
// UnifiedTrustProfile is derived from FINALIZED TrustEvent deterministic
// recompute; the worker must not re-implement the band semantics).
type TrustPort interface {
	// Evaluate maps a numeric reputation score to a (level, service status)
	// pair using the canonical band semantics.
	Evaluate(score float64) (level, serviceStatus string)
}

// LeasePort is the authority for digital-key / capability lease lifecycle
// (SOFTWARE_BOUNDED, §100.2) — reserved for the digital-key wiring.
type LeasePort interface {
	// ValidateLease asserts a lease is currently valid for a subject.
	ValidateLease(subjectID string) (bool, error)
}

// UpgradePort is the authority for OTA upgrade governance gates (§100.1 first
// priority): the §20.2 gateway-accept recheck (O13) and the §20.3
// pre-first-irreversible-step recheck (O24). Adaptors forward to the
// packages/otaupgrade spec functions so the library has a production call-point.
type UpgradePort interface {
	// VerifyAcceptPreconditions runs the §20.2 O13 gate (permit final-state +
	// expiry + gateway-binding + identity snapshot). Pure decision; fed the
	// authoritative latest re-read state.
	VerifyAcceptPreconditions(in *otaupgrade.AcceptRecheckInput) (*otaupgrade.GateDecision, error)
	// VerifyPreFirstIrreversibleStep runs the §20.3 O24 seven-check gate just
	// before the first irreversible flash. Any unmet check => deny (fail-closed).
	VerifyPreFirstIrreversibleStep(in *otaupgrade.PreFlashRecheckInput) (*otaupgrade.GateDecision, error)
}

// V2XPort is the authority for V2X per-event reputation evaluation (§100.3):
// score->status->decision mapping. The v2x worker must not re-implement this
// (DEG-1).
type V2XPort interface {
	// ScoreDelta returns the (delta, newConsecutiveRejected, reason) for an
	// event type using canonical V2X reputation semantics.
	ScoreDelta(eventType string, consecutiveRejected int) (float64, int, string)
	// ServiceStatusForScore maps a reputation score to a service status.
	ServiceStatusForScore(score float64) string
	// DecisionForStatus maps a service status to a V2X participation decision.
	DecisionForStatus(status string) string
	// LevelForScore maps a reputation score to a trust level.
	LevelForScore(score float64) string
}

// EvidencePort is the authority for evidence anchoring / settlement
// (§96.1 AnchorReceipt/Settlement; evidencev29 state machine). The G4 GAP-1
// deposition adapter already wires evidencev29; this port declares the boundary
// so auditors see where production evidence semantics originate.
type EvidencePort interface {
	// AnchorEvidence signs/anchors an evidence payload to the trust anchor.
	AnchorEvidence(evidenceID string, payload []byte) (string, error)
}
