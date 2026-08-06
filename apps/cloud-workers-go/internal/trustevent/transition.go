// Package trustevent bridges the V2.4 public-trust decision state machines into
// the cloud-workers-go production path. It is the FIRST production consumer of
// the centralized statemachine package for the V2.4 trust domains (GAP-R2:
// statemachine had zero production references — this package closes that gap by
// wiring statemachine.IsValidTransition for TrustEvent status transitions and
// TrustRestriction lifecycle transitions).
//
// The authoritative engine for computing profiles/decisions lives in
// packages/trust. This package validates transition legality at the persistence
// boundary so a worker cannot flip a TrustEvent row from FINALIZED back to
// PROVISIONAL or put a REVOKED subject back to NONE without going through the
// governed transition (Recovery 需 Remediation). It does NOT compute trust; it
// only guards status transitions (fail-closed).
package trustevent

import (
	"aegisdrive/cloud-workers-go/internal/statemachine"
)

// TrustEvent status constants mirror packages/trust event.go Status values.
const (
	StatusProvisional = "PROVISIONAL"
	StatusValidated   = "VALIDATED"
	StatusFinalized   = "FINALIZED"
	StatusRejected    = "REJECTED"
	StatusReversed    = "REVERSED"
)

// Restriction state constants mirror packages/trust recovery.go.
const (
	RestrictionNone       = "NONE"
	RestrictionRestricted = "RESTRICTED"
	RestrictionProbation  = "PROBATION"
	RestrictionRevoked    = "REVOKED"
)

// IsValidEventStatusTransition reports whether moving a TrustEvent from `from`
// to `to` is a legal transition per the centralized state machine. Unknown
// domains/states are rejected (fail-closed) — the same guarantees the workers'
// own SQL guards assume but here enforced at one place.
func IsValidEventStatusTransition(from, to string) bool {
	return statemachine.IsValidTransition(statemachine.DomainTrustEvent, from, to)
}

// IsTerminalEventStatus reports whether a TrustEvent status is terminal.
func IsTerminalEventStatus(status string) bool {
	return statemachine.IsTerminal(statemachine.DomainTrustEvent, status)
}

// IsValidRestrictionTransition reports whether a subject Restriction may move
// from `from` to `to` (e.g. REVOKED→PROBATION allowed only via governance
// remediation; NONE↔RESTRICTED governed).
func IsValidRestrictionTransition(from, to string) bool {
	return statemachine.IsValidTransition(statemachine.DomainTrustRestriction, from, to)
}

// AllowedTrustEventTargets returns the accepted target statuses from `from`.
func AllowedTrustEventTargets(from string) []string {
	return statemachine.AllowedTargets(statemachine.DomainTrustEvent, from)
}

// RedactForAudit is a no-op placeholder to keep the transition guard's audit
// intent explicit for future evidence wiring (WP9). It always returns true so
// callers can place it without blocking.
func RedactForAudit(_ string) bool { return true }
