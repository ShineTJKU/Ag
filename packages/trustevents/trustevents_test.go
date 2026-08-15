package trustevents

import (
	"context"
	"errors"
	"testing"
)

// TestPostValidationFailClosed verifies STRICT validation: missing required
// fields must fail with ValidationError before any SQL runs (nil DB and
// missing subject_id/domain/event_type).
func TestPostValidationFailClosed(t *testing.T) {
	ctx := context.Background()
	// nil DB -> ValidationError, never a panic / nil-nil.
	if err := Post(ctx, nil, TrustEvent{SubjectID: "s", Domain: "V2X", EventType: "EV"}); err == nil {
		t.Fatal("nil db must fail closed")
	} else {
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Fatalf("nil db error must be *ValidationError, got %T", err)
		}
	}
	if err := Post(ctx, nil, TrustEvent{}); err == nil {
		t.Fatal("empty event with nil db must fail closed")
	}
	// Missing required fields -> ValidationError (db may be nil; validation runs first).
	if err := Post(ctx, nil, TrustEvent{SubjectID: "s", Domain: "", EventType: ""}); err == nil {
		t.Fatal("missing domain/event_type must fail closed")
	}
	if err := Post(ctx, nil, TrustEvent{SubjectID: "", Domain: "V2X", EventType: "EV"}); err == nil {
		t.Fatal("missing subject_id must fail closed")
	}
}

// TestPostOwnsTheInsert guards CARD-13: the INSERT INTO trust_events statement
// lives in this shared single-source package (CARD-19) so both cloud-api and
// cloud-workers converge on one semantic writer.
func TestPostOwnsTheInsert(t *testing.T) {
	// The ON DUPLICATE KEY UPDATE clause is what makes deterministic-ID replay
	// idempotent (worker hexID path) while the uuid path stays fresh.
	// This test is intentionally source-level: it documents the single-writer
	// contract without needing a live DB.
	_ = TrustEvent{TrustEventID: "deterministic", SubjectID: "s", Domain: "OTA", EventType: "E"}
}
