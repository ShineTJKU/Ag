package operation

import (
	"context"
	"errors"
	"testing"

	"aegisdrive/aegistrust-gateway/internal/evidence"
)

func TestOperationOnlyAdvancesFromAuthoritativeReceipts(t *testing.T) {
	ctx := context.Background()
	cs := evidence.NewMemoryChainStore()
	chain := &evidence.Chain{Store: cs}
	store := NewMemoryStore()
	m := &Manager{Store: store}
	if _, err := m.Ensure(ctx, "op-1", "OTA"); err != nil {
		t.Fatal(err)
	}
	e1, _ := chain.Append(ctx, "op-1", "OTA", "ANCHORED", "0xa")
	r, err := m.ApplyReceipt(ctx, e1, evidence.Ack{EventID: e1.EventID, ChainRoot: e1.EventHash, Status: "ANCHORED", ReceiptID: "r-a"})
	if err != nil || r.State != StateAnchored {
		t.Fatalf("anchor=%+v err=%v", r, err)
	}
	e2, _ := chain.Append(ctx, "op-1", "OTA", "SETTLED", "0xb")
	r, err = m.ApplyReceipt(ctx, e2, evidence.Ack{EventID: e2.EventID, ChainRoot: e2.EventHash, Status: "SETTLED", ReceiptID: "settle-1"})
	if err != nil || r.State != StateSettled || r.SettlementID != "settle-1" {
		t.Fatalf("settled=%+v err=%v", r, err)
	}
	e3, _ := chain.Append(ctx, "op-1", "OTA", "TRANSITIONED", "0xc")
	r, err = m.ApplyReceipt(ctx, e3, evidence.Ack{EventID: e3.EventID, ChainRoot: e3.EventHash, Status: "TRANSITIONED", ReceiptID: "transition-1"})
	if err != nil || r.State != StateTransitioned || r.NextAuthorization != 1 {
		t.Fatalf("transition=%+v err=%v", r, err)
	}
	r, err = m.ApplyReceipt(ctx, e3, evidence.Ack{EventID: e3.EventID, ChainRoot: e3.EventHash, Status: "TRANSITIONED", ReceiptID: "transition-1"})
	if err != nil || r.NextAuthorization != 1 {
		t.Fatalf("duplicate transition=%+v err=%v", r, err)
	}
}

func TestSettlementCannotSkipAnchorOrAcceptFakeRoot(t *testing.T) {
	ctx := context.Background()
	cs := evidence.NewMemoryChainStore()
	chain := &evidence.Chain{Store: cs}
	store := NewMemoryStore()
	m := &Manager{Store: store}
	m.Ensure(ctx, "op-1", "DK")
	e, _ := chain.Append(ctx, "op-1", "DK", "SETTLED", "0xs")
	if _, err := m.ApplyReceipt(ctx, e, evidence.Ack{EventID: e.EventID, ChainRoot: e.EventHash, Status: "SETTLED", ReceiptID: "s"}); !errors.Is(err, ErrReceiptState) {
		t.Fatalf("skip anchor=%v", err)
	}
	if _, err := m.ApplyReceipt(ctx, e, evidence.Ack{EventID: e.EventID, ChainRoot: "0xwrong", Status: "ANCHORED", ReceiptID: "x"}); !errors.Is(err, evidence.ErrReceiptInvalid) {
		t.Fatalf("fake root=%v", err)
	}
}
