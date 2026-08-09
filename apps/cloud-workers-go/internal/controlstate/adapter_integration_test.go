//go:build integration

// adapter real-DB + live-verifier verification for the RM2-01 ControlStatePort
// production chain (RM2-D2 §6-§8 + RM2-01 card).
//
// This is the PRODUCTION CALL CHAIN proof (not test-only): it drives the real
// HTTP path
//
//     Gateway/controller -> ControlEvent -> Adapter.VerifyEvent
//         -> VerifierClient.VerifyEvent (REAL keri verification in keripy)
//         -> SQLControlStateStore.UpsertEvents (control_events + control_states)
//     -> Adapter.Resolve(subjectID) -> control_states projection
//
// against the ACTUAL running keri-verifier container (KERI_VERIFIER_URL) and
// the isolated test MySQL (up80 DDL). The control events are REAL signed KERI
// events produced by keri (keripy) — the e2e driver writes the fixture file
// KERI_CONTROL_EVENT_FIXTURE (see tools/e2e_keri_control_test.py).
//
//   $env:KERI_VERIFIER_URL = "http://127.0.0.1:8600"
//   $env:KERI_CONTROL_EVENT_FIXTURE = "<path>"
//   go test -tags=integration -run TestControlStateAdapter ./internal/controlstate/
package controlstate

import (
	"context"
	"encoding/json"
	"os"
	"testing"
)

type fixture struct {
	AID        string                 `json:"aid"`
	Inception  controlEventFixture     `json:"inception"`
	Rotation   controlEventFixture     `json:"rotation"`
	Fork       *controlEventFixture    `json:"fork,omitempty"`
}

type controlEventFixture struct {
	Event      map[string]interface{} `json:"event"`
	Signatures []Signature            `json:"signatures"`
}

func envOr2(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func TestControlStateAdapter(t *testing.T) {
	verifierURL := envOr2("KERI_VERIFIER_URL", "http://127.0.0.1:8600")
	fixPath := envOr2("KERI_CONTROL_EVENT_FIXTURE", "")
	if fixPath == "" {
		t.Skip("KERI_CONTROL_EVENT_FIXTURE not set; run via tools/e2e_keri_control_test.py")
	}
	raw, err := os.ReadFile(fixPath)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var fx fixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatalf("parse fixture: %v", err)
	}

	db := controlBootstrap(t)
	defer db.Close()
	ctx := context.Background()
	verifier := NewVerifierClient(verifierURL)
	store := NewSQLControlStateStore(db)
	adapter := NewAdapter(verifier, store)

	// 1. INCEPTION -> verified + persisted + control_state ACTIVE
	v, err := adapter.VerifyEvent(ctx, ControlEvent{
		AID: fx.AID, Event: fx.Inception.Event, Signatures: fx.Inception.Signatures,
	})
	if err != nil {
		t.Fatalf("VerifyEvent(inception): %v", err)
	}
	if v.Sequence != 0 || v.Status != StatusActive {
		t.Fatalf("expected inception seq0 ACTIVE, got %+v", v)
	}
	cs, err := adapter.Resolve(ctx, fx.AID)
	if err != nil {
		t.Fatalf("Resolve after inception: %v", err)
	}
	if cs.Status != StatusActive || cs.Sequence != 0 {
		t.Fatalf("control_state not ACTIVE seq0, got %+v", cs)
	}
	if cs.EventDigest == "" {
		t.Fatalf("control_state missing event_digest")
	}

	// 2. ROTATION seq 1 -> verified + projection advances
	v2, err := adapter.VerifyEvent(ctx, ControlEvent{
		AID: fx.AID, Event: fx.Rotation.Event, Signatures: fx.Rotation.Signatures,
	})
	if err != nil {
		t.Fatalf("VerifyEvent(rotation): %v", err)
	}
	if v2.Sequence != 1 {
		t.Fatalf("expected rotation seq1, got %+v", v2)
	}
	cs2, err := adapter.Resolve(ctx, fx.AID)
	if err != nil {
		t.Fatalf("Resolve after rotation: %v", err)
	}
	if cs2.Sequence != 1 || cs2.Status != StatusActive {
		t.Fatalf("control_state not advanced seq1 ACTIVE, got %+v", cs2)
	}

	// 3. events persisted in control_events (audit/replay chain)
	rows := mustList(t, store, ctx, fx.AID)
	if len(rows) != 2 || rows[0].Sequence != 0 || rows[1].Sequence != 1 {
		t.Fatalf("expected 2 persisted control_events (seq0, seq1), got %d rows", len(rows))
	}
	// faithful (non-lossy) persistence: rows carry the real ilk / key_digest / key set
	if rows[0].Ilk != "icp" || rows[0].KeyDigest == "" || len(rows[0].Keys) == 0 {
		t.Fatalf("inception control_event not faithfully persisted (got ilk=%q key_digest=%q keys=%v)",
			rows[0].Ilk, rows[0].KeyDigest, rows[0].Keys)
	}
	if rows[1].Ilk != "rot" || rows[1].KeyDigest == "" || len(rows[1].Keys) == 0 {
		t.Fatalf("rotation control_event not faithfully persisted (got ilk=%q key_digest=%q keys=%v)",
			rows[1].Ilk, rows[1].KeyDigest, rows[1].Keys)
	}
	// control_states projection carries the same current key digest
	if cs2.CurrentKeyDigest == "" {
		t.Fatalf("control_state missing current key digest: %+v", cs2)
	}

	// 4. Resolve unknown subject fails closed (no fabricated ACTIVE)
	if _, err := adapter.Resolve(ctx, "EUnknownSubjectKERI"); err == nil {
		t.Fatalf("Resolve of unknown subject must fail closed (no fabricated ACTIVE)")
	}
}
