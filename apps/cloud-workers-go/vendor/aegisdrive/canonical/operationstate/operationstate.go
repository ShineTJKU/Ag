// Package operationstate defines the SINGLE canonical Operation Lifecycle for
// AegisDrive (PRE-CPDL TASK-05).
//
// It is the one authority for operation state vocabulary, ordering, legal
// transitions and terminality — consumed by cloud-api-go (operationssvc,
// evidence handler, reconcile handlers) AND cloud-workers-go (settlement
// worker) so the DB CHECK vocabulary, the service transition logic and the
// worker transition logic can never drift again.
//
// Model (frozen 2026-08-15 after production-caller audit):
//
//	Vocabulary  = up83 chk_operations_status_16 (RM2-D2 §41) — the 16 states.
//	Order       = the up83 order (entry RECEIVED … success COMPLETED, then the
//	              two terminal exception sinks BLOCKED / FAILED).
//	Transition  = monotone FORWARD along Order (any later state reachable from
//	              any earlier state), matching the legacy P0-1 forward-only
//	              semantics that production relies on (evidence handler jumps
//	              RECEIVED→EVIDENCED; settlement worker jumps
//	              EVIDENCED→SETTLED→TRANSITIONED→COMPLETED) while extending the
//	              vocabulary from 9 to 16 states.
//	Terminal    = COMPLETED / BLOCKED / FAILED — no outgoing transitions.
//	Idempotency = same-state delivery is a NO-OP at the service layer (a
//	              duplicate feedback event must not error), not a transition.
//
// The DB CHECK constraint is the vocabulary gate (invalid state names are
// rejected at storage); legal EDGES are enforced by this package at the
// service layer (a MySQL CHECK cannot compare old vs new row values).
package operationstate

import "fmt"

// Canonical 16-state vocabulary (up83 chk_operations_status_16, RM2-D2 §41).
const (
	Received          = "RECEIVED"
	Authorizing       = "AUTHORIZING"
	Authorized        = "AUTHORIZED"
	Denied            = "DENIED"
	Executing         = "EXECUTING"
	Executed          = "EXECUTED"
	Evidenced         = "EVIDENCED"
	AnchorPending     = "ANCHOR_PENDING"
	Anchored          = "ANCHORED"
	SettlementPending = "SETTLEMENT_PENDING"
	Settled           = "SETTLED"
	TransitionPending = "TRANSITION_PENDING"
	Transitioned      = "TRANSITIONED"
	Completed         = "COMPLETED"
	Blocked           = "BLOCKED"
	Failed            = "FAILED"
)

// Order is the canonical forward order (matches up83 order exactly).
var Order = []string{
	Received, Authorizing, Authorized, Denied, Executing, Executed,
	Evidenced, AnchorPending, Anchored, SettlementPending, Settled,
	TransitionPending, Transitioned, Completed, Blocked, Failed,
}

var orderIndex = func() map[string]int {
	m := make(map[string]int, len(Order))
	for i, s := range Order {
		m[s] = i
	}
	return m
}()

// AllStates returns a copy of the canonical vocabulary.
func AllStates() []string {
	return append([]string(nil), Order...)
}

// IsValidState reports whether s is part of the canonical vocabulary.
func IsValidState(s string) bool {
	_, ok := orderIndex[s]
	return ok
}

// IsEntry reports whether s is the entry state (RECEIVED).
func IsEntry(s string) bool { return s == Received }

// IsTerminal reports whether s is a terminal state: COMPLETED (success) or
// BLOCKED / FAILED (exception sinks). Terminal states have NO outgoing edges.
func IsTerminal(s string) bool {
	return s == Completed || s == Blocked || s == Failed
}

// CanTransition reports whether from may move to to in the canonical
// lifecycle: both states valid, from is not terminal, and to is strictly
// forward in Order. Same-state is NOT a transition (handle idempotently at
// the caller: cur == new is a no-op success).
func CanTransition(from, to string) bool {
	fi, fok := orderIndex[from]
	ti, tok := orderIndex[to]
	if !fok || !tok {
		return false
	}
	if IsTerminal(from) {
		return false
	}
	return ti > fi
}

// IllegalTransitionError is returned by ValidateTransition for a forbidden
// edge (reverse, terminal escape, unknown state).
type IllegalTransitionError struct {
	From string
	To   string
}

func (e *IllegalTransitionError) Error() string {
	return fmt.Sprintf("illegal operation transition %s -> %s (fail-closed)", e.From, e.To)
}

// ValidateTransition returns an error when from->to is not a legal canonical
// edge. It returns nil for a legal forward move.
func ValidateTransition(from, to string) error {
	if !IsValidState(from) || !IsValidState(to) {
		return &IllegalTransitionError{From: from, To: to}
	}
	if !CanTransition(from, to) {
		return &IllegalTransitionError{From: from, To: to}
	}
	return nil
}
