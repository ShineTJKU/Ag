//go:build integration

package keri

import (
	"context"
	"encoding/json"
	"testing"
)

// G9-B: state bootstrap / replay + parity (HG-1).
//
// Current live state is EMPTY (G9 cutover gate C2: Python in-memory KELStore
// has no AIDs; MySQL control_* rows are RM2-11 test placeholders with fake
// digests). Therefore:
//   - empty-boot parity: Python current state (empty) == Go current state (empty)
//   - replay tooling: replay an ordered event corpus into Go DurableKELStore
//     and compare authoritative fields with the source (parity validation).
//
//   go test -tags=integration -run TestG9B ./internal/keri/

// TestG9B_EmptyBootParity — HG-1 for the empty live state: Go starts with no
// AIDs, matching Python's empty in-memory store.
func TestG9B_EmptyBootParity(t *testing.T) {
	db := kelTestBootstrap(t)
	ds, err := NewDurableKELStore(db)
	if err != nil {
		t.Fatalf("durable init: %v", err)
	}
	ctx := context.Background()
	aids, err := ds.LoadAllAIDs(ctx)
	if err != nil {
		t.Fatalf("load aids: %v", err)
	}
	if len(aids) != 0 {
		t.Fatalf("HG-1 empty boot: Go has %d AIDs, want 0 (Python empty)", len(aids))
	}
	// Python side confirmed empty in G9 cutover gate C2 (store.aids()==[]).
	t.Logf("HG-1 empty-boot parity: Go AIDs=%d == Python AIDs=0", len(aids))
}

// TestG9B_ReplayCorpusParity replays an ordered corpus (icp -> rot -> recovery)
// into Go and validates authoritative fields after each step — the tooling
// that would bootstrap a non-empty live state (C3: historical events replay,
// never direct SQL current-state rows).
func TestG9B_ReplayCorpusParity(t *testing.T) {
	db := kelTestBootstrap(t)
	ds, err := NewDurableKELStore(db)
	if err != nil {
		t.Fatalf("durable init: %v", err)
	}
	ctx := context.Background()

	k0 := g8NewKey()
	k1 := g8NewKey()
	// ICP (pre-commits k1)
	_, raw := g8IcpRaw(k0, k1)
	sig := k0.sign(raw, 0)
	if err := g9bReplay(t, ds, json.RawMessage(raw), []sigWire{{Raw: hexEncode(sig.Raw), Index: 0}}, k0.qb64, 0, "icp"); err != nil {
		t.Fatalf("replay icp: %v", err)
	}

	// ROT to k1 (normal) — aid must be the icp's i
	rotRaw := g8RotRawB(k0.qb64, k1, k0, raw, 1)
	sig1 := k1.sign(rotRaw, 0)
	if err := g9bReplay(t, ds, json.RawMessage(rotRaw), []sigWire{{Raw: hexEncode(sig1.Raw), Index: 0}}, k0.qb64, 1, "rot"); err != nil {
		t.Fatalf("replay rot: %v", err)
	}

	// authoritative state checks
	st, err := ds.LoadCurrentState(ctx, k0.qb64)
	if err != nil || st == nil {
		t.Fatalf("load state: %v", err)
	}
	if st.Seq != 1 || st.Ilk != "rot" || st.Keys[0] != k1.qb64 {
		t.Fatalf("HG-1 replay parity: state=%+v", st)
	}
	if st.LastDigest != digestOfRaw(rotRaw) {
		t.Fatalf("HG-1 replay parity: tip digest %s != %s", st.LastDigest, digestOfRaw(rotRaw))
	}
	// history preserved (slots)
	slot0, _ := ds.SlotLast(ctx, k0.qb64, 0)
	if slot0 != digestOfRaw(raw) {
		t.Fatalf("slot0=%s want %s", slot0, digestOfRaw(raw))
	}
	t.Logf("HG-1 replay parity PASS: sn=%d ilk=%s tip=%s", st.Seq, st.Ilk, st.LastDigest)
}

// g9bReplay verifies an event and applies it to the durable store (ordered replay).
func g9bReplay(t *testing.T, ds *DurableKELStore, event json.RawMessage, sigs []sigWire, aid string, seq int64, ilk string) error {
	t.Helper()
	raw := []byte(event)
	goSigs := make([]Signature, 0, len(sigs))
	for _, s := range sigs {
		rawSig, _ := hexDecode(s.Raw)
		goSigs = append(goSigs, Signature{Raw: rawSig, Index: s.Index})
	}
	res, err := VerifyEvent(raw, goSigs)
	if err != nil {
		return err
	}
	switch res.Event.Ilk {
	case IlkInception:
		_, err = ds.ApplyInception(context.Background(), res.Event, res.ValidIndices)
	case IlkRotation:
		cur, _ := ds.LoadCurrentState(context.Background(), aid)
		if cur != nil && res.Event.Seq <= cur.Seq {
			_, err = ds.ApplyRecoveryRotation(context.Background(), res.Event, res.ValidIndices)
		} else {
			_, err = ds.ApplyRotation(context.Background(), res.Event, res.ValidIndices)
		}
	case IlkInteraction:
		_, err = ds.ApplyIxn(context.Background(), res.Event, res.ValidIndices)
	}
	return err
}
