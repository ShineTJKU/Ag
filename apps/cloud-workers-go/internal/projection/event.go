// Package projection implements the G4-PROJECTION chain-event projection chain:
//
//	Besu Finalized Event
//	      -> ChainEventSource (real Besu eth_getLogs OR archived finalized replay)
//	      -> IdempotentEventInbox (MySQL, unique 5-field idempotency key)
//	      -> DomainProjector (foundation / legitimacy / digitalkey / ota / v2x /
//	                         evidence / transition)
//	      -> MySQL Read Model (domain *_chain_events + derived rows)
//
// Design rule §53.3 / spec §96.2: MySQL is ONLY a query projection derived from
// accepted chain events. It is never an authority source and never accepts a
// direct business-layer "set final state" write. Every row written is folded
// from a finalized chain event that passed the idempotent inbox.
//
// Rebuild (§96.2 G4-PROJECTION): DELETE/EMPTY the projection, reset the cursor,
// replay the authoritative finalized event stream, and assert the new projection
// is row/hash-equivalent to the prior one. If it cannot be rebuilt from the
// authoritative source the gate does not pass. "Authoritative source" is the
// ordered finalized event stream (live Besu, or a cryptographically committed
// archived fixture when the chain is quiescent for a deterministic rebuild).
//
// Trust boundary:
//   - Finality is asserted OUTSIDE this package (internal/chain.ClassifyLogFinality
//     for live Besu, or the archived fixture's committed finality). This package
//     refuses events whose Finalized flag is false (fail-closed): an event that
//     is not proven final never enters the inbox or any projection table.
//   - The inbox's unique composite key (chain_id, contract_address, tx_hash,
//     log_index, event_signature) makes ingestion idempotent: replaying the same
//     finalized event is a no-op, so rebuild can safely re-run.
package projection

import (
	"context"
	"database/sql"
	"time"
)

// Domain enumerates the projection planes.
type Domain string

const (
	DomainFoundation Domain = "foundation"
	DomainLegitimacy Domain = "legitimacy"
	DomainDigitalKey Domain = "digitalkey"
	DomainOTA        Domain = "ota"
	DomainV2X        Domain = "v2x"
	DomainEvidence   Domain = "evidence"
	DomainTransition Domain = "transition"
)

// AllDomains is the canonical ordered list the pipeline projects. The order is
// significant: it is the event fold order used by Rebuild so the read-model is
// deterministic regardless of projection-plane scheduling.
var AllDomains = []Domain{
	DomainFoundation,
	DomainLegitimacy,
	DomainDigitalKey,
	DomainOTA,
	DomainV2X,
	DomainEvidence,
	DomainTransition,
}

// ChainEvent is the canonical, domain-typed event projected into MySQL. It
// carries the §96.2 idempotency key fields plus the domain payload. An event is
// only projected when Finalized is true.
type ChainEvent struct {
	// --- §96.2 idempotency key (component of the unique inbox key) ---
	ChainID         uint64 `json:"chain_id"`
	ContractAddress string `json:"contract_address"`
	TransactionHash string `json:"tx_hash"`
	LogIndex        uint64 `json:"log_index"`
	EventSignature  string `json:"event_signature"` // topics[0]

	// --- projection routing ---
	Domain    Domain    `json:"domain"`
	EventType string    `json:"event_type"`
	SubjectID string    `json:"subject_id"`
	Block     uint64    `json:"block"`
	Timestamp time.Time `json:"ts"`

	// Payload is the canonical JSON bytes the domain projector folds into the
	// read-model. It is opaque to the inbox (only idempotency key fields are
	// compared); the domain projector decodes it.
	Payload []byte `json:"payload,omitempty"`

	// Finalized gates projection. Must be true.
	Finalized bool `json:"finalized"`
}

// sqlDB is the minimal SQL surface the projection machinery needs. It is
// satisfied by *sql.DB (production and integration tests share the same code).
type sqlDB interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

var _ sqlDB = (*sql.DB)(nil)
