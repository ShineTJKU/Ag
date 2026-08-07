package projection

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// domainTable maps each projection Domain to the MySQL read-model table that
// stores the derived per-event projection rows. These tables already exist from
// migrations up68 (foundation), up69 (legitimacy), up72/v2x (v2x_chain_events),
// up70 (dkv29_*) and up74 (evidence/settlement). The projector ONLY writes rows
// derived from accepted finalized chain events — the table is a query projection,
// never a business-layer authority (spec §53.3).
var domainTable = map[Domain]string{
	DomainFoundation: "foundation_chain_events",
	DomainLegitimacy: "legitimacy_chain_events",
	DomainDigitalKey: "dkv29_chain_events",
	DomainOTA:        "ota_chain_events",
	DomainV2X:        "v2x_chain_events",
	DomainEvidence:   "evidence_chain_events",
	DomainTransition: "transition_chain_events",
}

// DomainTable returns the projection table for a domain, or "" if unknown.
func DomainTable(d Domain) string { return domainTable[d] }

// Projector orchestrates the G4-PROJECTION chain: it folds each accepted
// finalized event into the MySQL read-model (idempotently via the inbox) and
// advances the ingest cursor. The read-model is fully derived from the accepted
// event stream, so DELETE + replay produces a byte/row-equivalent projection.
type Projector struct {
	db  sqlDB
	ctx context.Context
}

// NewProjector builds the projector over the given SQL handle.
func NewProjector(db sqlDB) *Projector { return &Projector{db: db} }

// WithContext binds a context for pipeline runs (default context.Background()).
func (p *Projector) WithContext(ctx context.Context) *Projector {
	c := *p
	c.ctx = ctx
	return &c
}

// Project applies an accepted, finalized chain event to the MySQL read-model.
// It returns (projected=true, nil) when the event was folded, or
// (projected=false, nil) when the event was already accepted (idempotent no-op).
// A non-finalized event is rejected (fail-closed).
//
// This is the single write path into the projection: every row written here is
// derived from the given finalized ChainEvent, so replay determinism holds.
func (p *Projector) Project(ctx context.Context, e ChainEvent) (bool, error) {
	if !e.Finalized {
		return false, fmt.Errorf("projection: cannot project non-finalized event (%s)", IdempotencyKey(e))
	}
	ix := NewInbox(p.db)
	inserted, err := ix.Insert(ctx, e)
	if err != nil && err != AcceptedDuplication {
		return false, err
	}
	if !inserted {
		// Already accepted — nothing more to fold (idempotent).
		return false, nil
	}
	if err := p.fold(ctx, e); err != nil {
		return true, err
	}
	// Advance this domain's ingest cursor to the event's finalized block so the
	// projector can resume from a deterministic position on the next poll.
	if err := NewInbox(p.db).SetCursor(ctx, string(e.Domain), e.Block, e.Block); err != nil {
		return true, fmt.Errorf("projection: advance cursor: %w", err)
	}
	return true, nil
}

// EventID returns a compact, deterministic, collision-resistant identifier for a
// finalized chain event, used as the PRIMARY KEY (event_id) of the domain event
// read-model rows.
//
// The full §96.2 idempotency key (chain_id|contract|tx_hash|log_index|signature)
// can exceed the canonical event_id column of the domain event tables (VARCHAR(64),
// declared by up68/up69/up72 and left unchanged by up76's IF NOT EXISTS no-op), so
// using it directly as event_id fails with "Data too long". Instead we store the
// event_id as the hex SHA-256 digest of that key: exactly 64 chars, fits all seven
// *_chain_events tables, and lets any auditor recompute event_id from the retained
// columns (the inbox still carries the full key for idempotency).
func EventID(e ChainEvent) string {
	h := sha256.Sum256([]byte(IdempotencyKey(e)))
	return hex.EncodeToString(h[:])
}

// fold writes the domain read-model row derived from the accepted event.
func (p *Projector) fold(ctx context.Context, e ChainEvent) error {
	tbl := domainTable[e.Domain]
	if tbl == "" {
		return fmt.Errorf("projection: unknown domain %q for fold", e.Domain)
	}
	// One row per accepted finalized event in the domain read-model, plus the
	// chain-event provenance (block / tx_hash) that lets an auditor trace the
	// row back to the authoritative finalized source. This mirrors the
	// *_chain_events tables the in-memory stores already model as the
	// chain-derived projection.
	_, err := p.db.ExecContext(ctx,
		"INSERT INTO "+tbl+
			" (event_id, event_type, subject_id, block_number, tx_hash, event_ts) "+
			" VALUES (?, ?, ?, ?, ?, ?) ON DUPLICATE KEY UPDATE event_id = event_id",
		EventID(e), e.EventType, e.SubjectID, e.Block, e.TransactionHash, timeNow(e.Timestamp))
	if err != nil {
		return fmt.Errorf("projection: fold %s row: %w", e.Domain, err)
	}
	// Domain-specific derived rows (where the domain shape is well defined).
	return p.foldDerived(ctx, e)
}

// chainEventsByDomain lists every domain event table so rebuild can empty the
// full projection (inbox + event tables) before replay.
var chainEventsByDomain = []string{
	"foundation_chain_events",
	"legitimacy_chain_events",
	"dkv29_chain_events",
	"ota_chain_events",
	"v2x_chain_events",
	"evidence_chain_events",
	"transition_chain_events",
}

// EmptyProjection deletes every derived read-model row AND resets the ingest
// cursor — the DELETE/EMPTY step of rebuild. It never deletes the authority
// (the chain / archived event stream).
func (p *Projector) EmptyProjection(ctx context.Context) (int64, error) {
	var deleted int64
	for _, tbl := range chainEventsByDomain {
		res, err := p.db.ExecContext(ctx, "DELETE FROM "+tbl)
		if err != nil {
			return deleted, fmt.Errorf("projection: empty %s: %w", tbl, err)
		}
		n, _ := res.RowsAffected()
		deleted += n
	}
	ix := NewInbox(p.db)
	// Reset the cursor so replay starts from genesis/first authoritative event,
	// AND empty the inbox so replay of the authoritative source re-accepts and
	// re-folds every event (rebuild is a full re-derivation, not an append-only
	// delta).
	if _, err := ix.Clear(ctx); err != nil {
		return deleted, fmt.Errorf("projection: empty inbox during rebuild: %w", err)
	}
	for _, d := range AllDomains {
		if err := ix.ResetCursor(ctx, string(d)); err != nil {
			return deleted, err
		}
	}
	return deleted, nil
}

// CursorFor returns the ingest cursor for a projector name (reserved for the
// orchestration layer).
func (p *Projector) CursorFor(ctx context.Context, name string) (uint64, bool, error) {
	return NewInbox(p.db).GetCursor(ctx, name)
}

// RebuildResult summarises a rebuild run for evidence and gate attestation.
type RebuildResult struct {
	EventsReplayed  int
	Fingerprint     string
	DomainRows      int
	CursorFinalized uint64
	StartedAt       time.Time
	FinishedAt      time.Time
}

// Rebuild implements §96.2 G4-PROJECTION: DELETE/EMPTY the projection, replay
// the authoritative finalized event stream, and produce a projection that is
// row/fingerprint-equivalent to the prior one. source is the authoritative
// event stream (live Best archived replay). It returns an error if the rebuilt
// fingerprint diverges from preDeleteFingerprint (byte/row inequality).
func (p *Projector) Rebuild(ctx context.Context, source EventSource, preDeleteFingerprint string) (*RebuildResult, error) {
	start := time.Now()

	// 1) Capture the prior fingerprint (before delete) to compare after replay.
	ix := NewInbox(p.db)
	beforeFP, err := ix.ProjectionFingerprint(ctx)
	if err != nil {
		return nil, fmt.Errorf("projection: fingerprint before delete: %w", err)
	}
	if beforeFP == "" {
		beforeFP = preDeleteFingerprint
	} else if preDeleteFingerprint != "" && beforeFP != preDeleteFingerprint {
		return nil, fmt.Errorf("projection: pre-delete fingerprint mismatch caller=%q db=%q", preDeleteFingerprint, beforeFP)
	}

	// 2) DELETE / EMPTY the projection.
	if _, err := p.EmptyProjection(ctx); err != nil {
		return nil, err
	}

	// 3) Replay the authoritative finalized event stream in canonical order.
	events, err := source.FinalizedEvents(ctx)
	if err != nil {
		return nil, fmt.Errorf("projection: rebuild replay source: %w", err)
	}
	sorted, serr := sortFinalizedEvents(events)
	if serr != nil {
		return nil, serr
	}
	events = sorted
	var replayed int
	var lastBlock uint64
	for _, e := range events {
		if !e.Finalized {
			// A replayed event must be final; skipping silently would hide an
			// authoritative inconsistency, so we fail closed.
			return nil, fmt.Errorf("projection: rebuild replay produced non-finalized event %s", IdempotencyKey(e))
		}
		projected, err := p.Project(ctx, e)
		if err != nil {
			return nil, fmt.Errorf("projection: rebuild project: %w", err)
		}
		if projected {
			replayed++
		}
		if e.Block > lastBlock {
			lastBlock = e.Block
		}
	}

	// 4) Assert row/fingerprint equivalence with the pre-delete projection.
	// G4-PROJECTION "byte/row equivalent projection": if the replay did not
	// reproduce the identical projection, the rebuild fails closed.
	afterFP, err := ix.ProjectionFingerprint(ctx)
	if err != nil {
		return nil, err
	}
	if afterFP != beforeFP {
		return nil, fmt.Errorf("projection: rebuild NOT byte/row-equivalent (before=%s after=%s)",
			beforeFP, afterFP)
	}
	domainRows, err := p.domainRowCount(ctx)
	if err != nil {
		return nil, err
	}
	for _, d := range AllDomains {
		_ = ix.SetCursor(ctx, string(d), lastBlock, lastBlock)
	}
	return &RebuildResult{
		EventsReplayed:  replayed,
		Fingerprint:     afterFP,
		DomainRows:      domainRows,
		CursorFinalized: lastBlock,
		StartedAt:       start,
		FinishedAt:      time.Now(),
	}, nil
}

func (p *Projector) domainRowCount(ctx context.Context) (int, error) {
	var total int
	for _, tbl := range chainEventsByDomain {
		var n int
		err := p.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+tbl).Scan(&n)
		if err != nil {
			return 0, err
		}
		total += n
	}
	return total, nil
}
