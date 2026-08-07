package projection

// projection_unit_test.go — pure (no-DB) unit coverage for the projection
// machinery: idempotency-key derivation, finality gating, rebuild event
// ordering, and derived-state fold semantics. All assertions run under
// `go test` without the integration tag (no MySQL required).

import (
	"testing"
)

func TestIdempotencyKey_Canonical(t *testing.T) {
	e := ChainEvent{
		ChainID: 1337, ContractAddress: "0xabc", TransactionHash: "0xdead",
		LogIndex: 2, EventSignature: "0xf00d", Finalized: true,
	}
	want := "1337|0xabc|0xdead|2|0xf00d"
	if got := IdempotencyKey(e); got != want {
		t.Fatalf("IdempotencyKey=%q want %q", got, want)
	}
	// Changing any component changes the key (the §96.2 dedup boundary).
	e2 := e
	e2.LogIndex = 3
	if IdempotencyKey(e2) == IdempotencyKey(e) {
		t.Fatal("different log_index must yield a different idempotency key")
	}
}

func TestSortFinalizedEvents_RejectsNonFinalized(t *testing.T) {
	events := []ChainEvent{
		{Finalized: true, Block: 5},
		{Finalized: false, Block: 6},
	}
	if _, err := sortFinalizedEvents(events); err == nil {
		t.Fatal("expected rejection when replay source offers a non-finalized event")
	}
}

func TestSortFinalizedEvents_OrdersByBlock(t *testing.T) {
	events := []ChainEvent{
		{Finalized: true, Block: 10, ContractAddress: "0xb"},
		{Finalized: true, Block: 5, ContractAddress: "0xa"},
		{Finalized: true, Block: 10, ContractAddress: "0xa"},
	}
	got, err := sortFinalizedEvents(events)
	if err != nil {
		t.Fatalf("sort: %v", err)
	}
	if got[0].Block != 5 || got[1].Block != 10 || got[1].ContractAddress != "0xa" || got[2].ContractAddress != "0xb" {
		t.Fatalf("unexpected order: %+v", got)
	}
}

func TestArchivedEvent_ToChainEventFinalized(t *testing.T) {
	a := ArchivedEvent{TxHash: "0x1", LogIndex: 0, Signature: "Evt()", Domain: DomainV2X, EventType: "V2X_TRUST_FEEDBACK", SubjectID: "veh", Block: 3, Payload: map[string]interface{}{"tier": "HIGH"}}
	e := a.ToChainEvent(1337, "0xctr")
	if !e.Finalized {
		t.Fatal("archived event must be finalized")
	}
	if e.Domain != DomainV2X || e.SubjectID != "veh" || e.Block != 3 {
		t.Fatalf("archived conversion lost fields: %+v", e)
	}
}

func TestDeriveState_DomainFolds(t *testing.T) {
	cases := []struct {
		name  string
		ev    ChainEvent
		key   string
		value string
	}{
		{"foundation control verified", ChainEvent{Domain: DomainFoundation, EventType: "CONTROL_VERIFIED"}, "status", "KERI_VERIFIED"},
		{"foundation freeze", ChainEvent{Domain: DomainFoundation, EventType: "FREEZE"}, "domain_status", "FROZEN"},
		{"v2x trust feedback", ChainEvent{Domain: DomainV2X, EventType: "V2X_TRUST_FEEDBACK", Payload: []byte(`{"tier":"MEDIUM"}`)}, "tier", "MEDIUM"},
		{"v2x revoked", ChainEvent{Domain: DomainV2X, EventType: "V2X_EPOCH_REVOKED"}, "tier", "FROZEN"},
		{"legitimacy settlement", ChainEvent{Domain: DomainLegitimacy, EventType: "SETTLEMENT_RESULT_FINALIZED", Payload: []byte(`{"status":"GOOD_STANDING"}`)}, "legitimacy_status", "GOOD_STANDING"},
	}
	for _, c := range cases {
		st := deriveState(c.ev)
		if st == nil {
			t.Fatalf("%s: deriveState returned nil", c.name)
		}
		if v, ok := st[c.key]; !ok || v != c.value {
			t.Fatalf("%s: derived[%q]=%v want %q", c.name, c.key, v, c.value)
		}
	}
}

func TestDeriveState_EventLogOnlyDomainsReturnNil(t *testing.T) {
	// ota / evidence / transition have no per-subject derived row: the event
	// log itself is their projection.
	for _, d := range []Domain{DomainOTA, DomainEvidence, DomainTransition} {
		if st := deriveState(ChainEvent{Domain: d, EventType: "X"}); st != nil {
			t.Fatalf("domain %s should not derive a state row, got %v", d, st)
		}
	}
}
