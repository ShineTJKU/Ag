package evidencesvc

import (
	"testing"

	"aegisdrive/cloud-api-go/internal/domain/evidence"
)

// TestRejectCallerSupplied verifies BINDING CARD-02 STRICT: callers must not
// supply canonical fields (seq / hashes / anchor_status / evidence_id).
func TestRejectCallerSupplied(t *testing.T) {
	base := func() *evidence.EvidenceEvent { return &evidence.EvidenceEvent{EventType: "X"} }
	cases := []struct {
		name  string
		mut   func(*evidence.EvidenceEvent)
		field string
	}{
		{"seq", func(e *evidence.EvidenceEvent) { e.Seq = 1 }, "seq"},
		{"current_hash", func(e *evidence.EvidenceEvent) { e.CurrentHash = "h" }, "current_hash"},
		{"previous_hash", func(e *evidence.EvidenceEvent) { e.PreviousHash = "p" }, "previous_hash"},
		{"anchor_status", func(e *evidence.EvidenceEvent) { e.AnchorStatus = "ANCHORED" }, "anchor_status"},
		{"evidence_id", func(e *evidence.EvidenceEvent) { e.EvidenceID = "id" }, "evidence_id"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := base()
			tc.mut(e)
			err := rejectCallerSupplied(e)
			if err == nil {
				t.Fatalf("expected reject for %s", tc.field)
			}
			csf, ok := err.(*CallerSuppliedFieldError)
			if !ok {
				t.Fatalf("expected *CallerSuppliedFieldError, got %T", err)
			}
			if csf.Field != tc.field {
				t.Fatalf("field=%q want %q", csf.Field, tc.field)
			}
		})
	}
	if err := rejectCallerSupplied(base()); err != nil {
		t.Fatalf("clean event must pass, got %v", err)
	}
}

// TestIdempotentEvidenceID verifies CARD-02 idempotency: deterministic
// evidence_id from producer identity + idempotency key.
func TestIdempotentEvidenceID(t *testing.T) {
	a1 := idempotentEvidenceID("producer-1", "key-1")
	a2 := idempotentEvidenceID("producer-1", "key-1")
	if a1 != a2 {
		t.Fatalf("same producer+key must map to same id: %s vs %s", a1, a2)
	}
	if idempotentEvidenceID("producer-1", "key-2") == a1 {
		t.Fatal("different key must map to different id")
	}
	if idempotentEvidenceID("producer-2", "key-1") == a1 {
		t.Fatal("different producer must map to different id")
	}
}
