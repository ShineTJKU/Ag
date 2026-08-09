package evidence

import (
	"context"
	"errors"
	"testing"
)

type fakeSubmit struct {
	calls int
	ack   Ack
}

func (f *fakeSubmit) Submit(_ context.Context, _ OutboxItem) (Ack, error) {
	f.calls++
	return f.ack, nil
}

func TestCanonicalChainAndOutboxAckAreIdempotent(t *testing.T) {
	ctx := context.Background()
	cs := NewMemoryChainStore()
	chain := &Chain{Store: cs}
	e1, err := chain.Append(ctx, "op-1", "OTA", "RECEIVED", "0xpayload-1")
	if err != nil {
		t.Fatal(err)
	}
	e2, err := chain.Append(ctx, "op-1", "OTA", "AUTHORIZED", "0xpayload-2")
	if err != nil {
		t.Fatal(err)
	}
	s, _ := cs.Load(ctx)
	if err := VerifyChain(s); err != nil {
		t.Fatal(err)
	}
	if e2.PrevHash != e1.EventHash {
		t.Fatal("chain link missing")
	}
	os := NewMemoryOutboxStore()
	out := &Outbox{Store: os}
	if err := out.Enqueue(ctx, e1); err != nil {
		t.Fatal(err)
	}
	if err := out.Enqueue(ctx, e1); err != nil {
		t.Fatal(err)
	}
	sub := &fakeSubmit{ack: Ack{EventID: e1.EventID, ChainRoot: e1.EventHash, Status: "ANCHORED", ReceiptID: "receipt-1"}}
	if err := out.Flush(ctx, sub); err != nil {
		t.Fatal(err)
	}
	if err := out.Flush(ctx, sub); err != nil {
		t.Fatal(err)
	}
	if sub.calls != 1 {
		t.Fatalf("duplicate outbox submission calls=%d", sub.calls)
	}
}

func TestWrongRootAndFakeReceiptNeverBecomeAcked(t *testing.T) {
	ctx := context.Background()
	cs := NewMemoryChainStore()
	chain := &Chain{Store: cs}
	e, _ := chain.Append(ctx, "op-1", "OTA", "RECEIVED", "0xpayload")
	if err := VerifyAck(e, Ack{EventID: e.EventID, ChainRoot: "0xwrong", Status: "ANCHORED", ReceiptID: "r"}); !errors.Is(err, ErrReceiptInvalid) {
		t.Fatalf("wrong root=%v", err)
	}
	if err := VerifyAck(e, Ack{EventID: e.EventID, ChainRoot: e.EventHash, Status: "ANCHORED", ReceiptID: ""}); !errors.Is(err, ErrReceiptInvalid) {
		t.Fatalf("fake receipt=%v", err)
	}
	s, _ := cs.Load(ctx)
	s.Events[0].PrevHash = "0xforged"
	if err := VerifyChain(s); !errors.Is(err, ErrChainConflict) {
		t.Fatalf("forged chain=%v", err)
	}
}

func TestFileChainStoreSurvivesRestart(t *testing.T) {
	ctx := context.Background()
	store := FileChainStore{Path: t.TempDir() + "\\chain.json"}
	chain := &Chain{Store: store}
	if _, err := chain.Append(ctx, "op-1", "V2X", "OBSERVED", "0xp"); err != nil {
		t.Fatal(err)
	}
	s, err := store.Load(ctx)
	if err != nil || VerifyChain(s) != nil {
		t.Fatalf("restart chain err=%v verify=%v", err, VerifyChain(s))
	}
}
