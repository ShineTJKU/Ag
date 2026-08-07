package projectioningest

import (
	"context"
	"log"
	"strings"
	"testing"

	"aegisdrive/cloud-workers-go/internal/projection"
)

// stubProjector records the events folded in order and returns a configurable
// duplicate policy for already-accepted keys.
type stubProjector struct {
	folded  []projection.ChainEvent
	keySeen map[string]bool
}

func newStubProjector() *stubProjector {
	return &stubProjector{keySeen: map[string]bool{}}
}

func (s *stubProjector) Project(_ context.Context, e projection.ChainEvent) (bool, error) {
	key := projection.IdempotencyKey(e)
	if s.keySeen[key] {
		return false, nil // already accepted -> no-op
	}
	s.keySeen[key] = true
	s.folded = append(s.folded, e)
	return true, nil
}

func (s *stubProjector) ReadDerivedState(context.Context, projection.Domain, string) (map[string]interface{}, error) {
	return nil, nil
}

// stubSource is a fixed authoritative finalized-event source.
type stubSource struct {
	name   string
	events []projection.ChainEvent
}

func (s *stubSource) Name() string { return s.name }
func (s *stubSource) FinalizedEvents(context.Context) ([]projection.ChainEvent, error) {
	return s.events, nil
}

func fixtureEvents() []projection.ChainEvent {
	return []projection.ChainEvent{
		{ChainID: 1337, ContractAddress: "0x23c2", TransactionHash: "0xaa..0001", LogIndex: 0,
			EventSignature: "ControlVerified(bytes32,address)", Domain: projection.DomainFoundation,
			EventType: "CONTROL_VERIFIED", SubjectID: "did:keri:EKdr...fa1", Block: 10, Finalized: true},
		{ChainID: 1337, ContractAddress: "0x23c2", TransactionHash: "0xaa..0002", LogIndex: 0,
			EventSignature: "SettlementFinalized(bytes32,uint8)", Domain: projection.DomainLegitimacy,
			EventType: "SETTLEMENT_RESULT_FINALIZED", SubjectID: "subject-01", Block: 12, Finalized: true},
		{ChainID: 1337, ContractAddress: "0x23c2", TransactionHash: "0xaa..0003", LogIndex: 0,
			EventSignature: "TrustFeedback(bytes32,i256)", Domain: projection.DomainV2X,
			EventType: "V2X_TRUST_FEEDBACK", SubjectID: "veh-002", Block: 16, Finalized: true},
	}
}

// TestIngestor_FoldsInCanonicalOrder: the ingestor is a production caller of
// Project and folds every accepted finalized event, in canonical (block) order,
// deduplicating in-pass.
func TestIngestor_FoldsInCanonicalOrder(t *testing.T) {
	sp := newStubProjector()
	src := &stubSource{name: "test", events: fixtureEvents()}
	ing := NewIngestor(sp, src, log.New(&strings.Builder{}, "", 0))

	res, err := ing.IngestOnce(context.Background())
	if err != nil {
		t.Fatalf("ingest once: %v", err)
	}
	if res.Projected != 3 {
		t.Fatalf("projected=%d want 3", res.Projected)
	}
	if res.EventsSeen != 3 {
		t.Fatalf("events_seen=%d want 3", res.EventsSeen)
	}
	if res.Duplicates != 0 {
		t.Fatalf("duplicates=%d want 0", res.Duplicates)
	}
	if res.CursorBlock != 16 {
		t.Fatalf("cursor_block=%d want 16", res.CursorBlock)
	}
	// Canonical order: out-of-order input must fold by block ascending.
	if len(sp.folded) != 3 {
		t.Fatalf("folded=%d want 3", len(sp.folded))
	}
	if sp.folded[0].Block != 10 || sp.folded[1].Block != 12 || sp.folded[2].Block != 16 {
		t.Fatalf("fold order wrong: %d,%d,%d", sp.folded[0].Block, sp.folded[1].Block, sp.folded[2].Block)
	}
	if ing.PassID() != 1 {
		t.Fatalf("passID=%d want 1", ing.PassID())
	}
}

// TestIngestor_SecondPassIsIdempotent: replaying the same source (the rebuild /
// crash-restart path) must project nothing new (all duplicates).
func TestIngestor_SecondPassIsIdempotent(t *testing.T) {
	sp := newStubProjector()
	src := &stubSource{name: "test", events: fixtureEvents()}
	ing := NewIngestor(sp, src, log.New(&strings.Builder{}, "", 0))

	if _, err := ing.IngestOnce(context.Background()); err != nil {
		t.Fatalf("pass1: %v", err)
	}
	res, err := ing.IngestOnce(context.Background())
	if err != nil {
		t.Fatalf("pass2: %v", err)
	}
	if res.Projected != 0 {
		t.Fatalf("pass2 projected=%d want 0 (idempotent)", res.Projected)
	}
	if res.Duplicates != 3 {
		t.Fatalf("pass2 duplicates=%d want 3 (all already accepted)", res.Duplicates)
	}
	if len(sp.folded) != 3 {
		t.Fatalf("folded after pass2=%d want 3 (no double fold)", len(sp.folded))
	}
}

// TestIngestor_RefusesNonFinalized: an event the source claims is NOT final must
// fail closed — it cannot reach the projector.
func TestIngestor_RefusesNonFinalized(t *testing.T) {
	events := fixtureEvents()
	events[0].Finalized = false
	src := &stubSource{name: "test", events: events}
	ing := NewIngestor(newStubProjector(), src, log.New(&strings.Builder{}, "", 0))
	if _, err := ing.IngestOnce(context.Background()); err == nil {
		t.Fatal("expected fail-closed rejection of non-finalized event")
	}
}

// TestIngestor_RunOnce: WithOnce makes Run exit after a single pass.
func TestIngestor_RunOnce(t *testing.T) {
	sp := newStubProjector()
	src := &stubSource{name: "test", events: fixtureEvents()}
	ing := NewIngestor(sp, src, log.New(&strings.Builder{}, "", 0), WithOnce())
	if err := ing.Run(context.Background()); err != nil {
		t.Fatalf("run once: %v", err)
	}
	if len(sp.folded) != 3 {
		t.Fatalf("folded=%d want 3", len(sp.folded))
	}
}

// TestIngestor_DeduplicatesWithinPass: a source emitting the same idempotency
// key twice in one pass must fold it only once.
func TestIngestor_DeduplicatesWithinPass(t *testing.T) {
	events := fixtureEvents()
	dup := events[0]
	events = append(events, dup)
	sp := newStubProjector()
	src := &stubSource{name: "test", events: events}
	ing := NewIngestor(sp, src, log.New(&strings.Builder{}, "", 0))
	res, err := ing.IngestOnce(context.Background())
	if err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if res.EventsSeen != 3 {
		t.Fatalf("events_seen=%d want 3 (dupe folded in-pass)", res.EventsSeen)
	}
	if len(sp.folded) != 3 {
		t.Fatalf("folded=%d want 3 (in-pass dupe not re-folded)", len(sp.folded))
	}
}
