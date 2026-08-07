// Package projectioningest wires the internal/projection G4 pipeline to
// production ingress + query entry points.
//
// It closes the audit FIND-1 (MAJOR) gap: internal/projection was a
// self-consistent, real-DB-verified package with NO production caller (only
// intra-package + test references to NewProjector/ReadDerivedState). This
// package is the production-shaped boundary that owns the wiring:
//
//   - Ingestor : the production Event Ingestor startup entry. It consumes the
//     authoritative finalized event stream (projection.EventSource) and folds
//     every accepted event through the idempotent inbox -> domain projector ->
//     MySQL read model. This is the "real consumption path" FIND-1 lacked.
//   - QueryServer : the production ReadDerivedState external entry (HTTP). A
//     business can query the projection read model.
//
// Trust boundary / notes (aligned with internal/projection):
//   - MySQL is ONLY a query projection derived from accepted chain events; it
//     is never an authority source and never accepts a direct business-layer
//     "set final state" write. Every row is folded from a finalized event.
//   - The idempotency key (chain_id, contract_address, tx_hash, log_index,
//     event_signature) is preserved end-to-end, so DELETE->replay->reconstruct
//     remains deterministic and no-op-safe (internal/projection.Rebuild).
//   - Finality is asserted OUTSIDE this package by the EventSource (live
//     internal/chain.ClassifyLogFinality, or the archived fixture's committed
//     finality). The projector refuses non-finalized events (fail-closed).
package projectioningest

import (
	"context"
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"aegisdrive/cloud-workers-go/internal/projection"
)

// Projector is the minimal projection surface the ingress boundary needs. The
// concrete *projection.Projector satisfies it; tests use a stub. Keeping the
// boundary on an interface lets the pure-loop tests run without a live MySQL
// while production uses the real projector over the shared DB.
type Projector interface {
	// Project folds one accepted finalized event into the read model
	// (idempotent; (false, nil) on already-accepted no-op).
	Project(ctx context.Context, e projection.ChainEvent) (bool, error)
	// ReadDerivedState returns the derived projection state for a subject.
	ReadDerivedState(ctx context.Context, d projection.Domain, subject string) (map[string]interface{}, error)
}

// Source is the authoritative finalized-event stream the ingestor consumes.
// projection.EventSource is the canonical contract.
type Source = projection.EventSource

// IngestResult summarises one ingest pass for logging and evidence.
type IngestResult struct {
	PassID       int       `json:"pass_id"`
	Projected    int       `json:"projected"`    // events folded into the read model
	Duplicates   int       `json:"duplicates"`   // already-accepted no-ops (in-memory or DB)
	EventsSeen   int       `json:"events_seen"`  // distinct finalized events in source
	CursorBlock  uint64    `json:"cursor_block"` // highest finalized block folded this pass
	StartedAt    time.Time `json:"started_at"`
	FinishedAt   time.Time `json:"finished_at"`
}

// Ingestor is the production Event Ingestor startup entry. It consumes the
// authoritative finalized-event source (projection.EventSource) and folds every
// accepted event through the projector. It is idempotent by construction:
// re-projection of an already-accepted event is a no-op (driven by the DB inbox
// unique idempotency key), so a crash + restart or overlapping polls never
// double-writes the read model. The projector also advances per-domain ingest
// cursors as it folds, so the loop can resume deterministically.
type Ingestor struct {
	proj         Projector
	source       Source
	logger       *log.Logger
	once         bool
	pollInterval time.Duration

	mu     sync.Mutex
	passNo int
}

// IngestorOption configures the ingestor loop.
type IngestorOption func(*Ingestor)

// WithPollInterval sets the loop sleep between passes (default 1s).
func WithPollInterval(d time.Duration) IngestorOption {
	return func(i *Ingestor) { i.pollInterval = d }
}

// WithOnce makes Run perform a single pass and return (used by one-shot daemons
// and the e2e reproduction path).
func WithOnce() IngestorOption { return func(i *Ingestor) { i.once = true } }

// NewIngestor builds the production ingestor over the projector + source.
func NewIngestor(proj Projector, source Source, logger *log.Logger, opts ...IngestorOption) *Ingestor {
	if logger == nil {
		logger = log.Default()
	}
	i := &Ingestor{proj: proj, source: source, logger: logger, pollInterval: time.Second}
	for _, o := range opts {
		o(i)
	}
	return i
}

// Source returns the authoritative event source the ingestor consumes.
func (i *Ingestor) Source() Source { return i.source }

// PassID returns the current 1-based pass counter.
func (i *Ingestor) PassID() int {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.passNo
}

// IngestOnce consumes the source's finalized event stream exactly once and
// projects every accepted event (idempotent). It returns a pass summary. This
// is the deterministic production ingress path used for both a live poll pass
// and a one-shot archived replay.
func (i *Ingestor) IngestOnce(ctx context.Context) (*IngestResult, error) {
	events, err := i.source.FinalizedEvents(ctx)
	if err != nil {
		return nil, fmt.Errorf("projection-ingest: source events: %w", err)
	}
	// Canonical fold order so the read model is deterministic regardless of
	// source order. A non-finalized event is refused (fail-closed) before the
	// projector is called.
	sorted := make([]projection.ChainEvent, len(events))
	copy(sorted, events)
	sort.SliceStable(sorted, func(a, b int) bool {
		if sorted[a].Block != sorted[b].Block {
			return sorted[a].Block < sorted[b].Block
		}
		if sorted[a].ContractAddress != sorted[b].ContractAddress {
			return sorted[a].ContractAddress < sorted[b].ContractAddress
		}
		if sorted[a].TransactionHash != sorted[b].TransactionHash {
			return sorted[a].TransactionHash < sorted[b].TransactionHash
		}
		return sorted[a].LogIndex < sorted[b].LogIndex
	})

	start := time.Now()
	res := &IngestResult{PassID: i.nextPass(), StartedAt: start}
	var lastBlock uint64
	seen := make(map[string]struct{}, len(sorted))
	for _, e := range sorted {
		if !e.Finalized {
			return nil, fmt.Errorf("projection-ingest: source offered non-finalized event %s", projection.IdempotencyKey(e))
		}
		key := projection.IdempotencyKey(e)
		// Deduplicate within one pass (a source may emit overlapping ranges);
		// the DB inbox remains the true authority and is itself idempotent.
		if _, dup := seen[key]; dup {
			res.Duplicates++
			continue
		}
		seen[key] = struct{}{}
		res.EventsSeen++

		projected, err := i.proj.Project(ctx, e)
		if err != nil {
			return res, fmt.Errorf("projection-ingest: project %s: %w", key, err)
		}
		if projected {
			res.Projected++
		} else {
			res.Duplicates++ // already accepted in a prior pass
		}
		if e.Block > lastBlock {
			lastBlock = e.Block
		}
	}
	res.CursorBlock = lastBlock
	res.FinishedAt = time.Now()
	return res, nil
}

// Run is the long-running production daemon loop. Each pass it ingests the
// source once (idempotent), logs the summary, then sleeps pollInterval (unless
// a single-pass Ingestor). It returns when ctx is cancelled or a pass fails
// hard. A projection/DB error is authoritative and fails the run closed rather
// than silently diverging the read model (the source may be transiently
// unreachable, but a folded row that fails must not be swallowed).
func (i *Ingestor) Run(ctx context.Context) error {
	for {
		res, err := i.IngestOnce(ctx)
		if err != nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			return fmt.Errorf("projection-ingest: pass failed: %w", err)
		}
		i.logger.Printf("projection-ingest pass=%d projected=%d duplicates=%d events=%d cursor_block=%d",
			res.PassID, res.Projected, res.Duplicates, res.EventsSeen, res.CursorBlock)
		if i.once {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(i.pollInterval):
		}
	}
}

func (i *Ingestor) nextPass() int {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.passNo++
	return i.passNo
}
