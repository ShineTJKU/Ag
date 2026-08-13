package keri

import (
	"testing"
)

// G4 tests: witness receipt verification + witness threshold (toad).
// Oracle: keripy 1.3.6 (G4-ORACLE-FACTS W1-W5).

// g4WitnessedIcp builds a 1-key icp with a witness set (b/bt) and applies it.
func g4WitnessedIcp(t *testing.T, wits []*g3Key, toad string) (*KELStore, *KELState, *g3Key) {
	t.Helper()
	ctrl := g3NewKey()
	bArr := make([]interface{}, len(wits))
	for i, w := range wits {
		bArr[i] = w.qb64
	}
	evm := g3Icp([]*g3Key{ctrl}, "1", nil, "1")
	evm["b"] = bArr
	evm["bt"] = toad
	// recompute SAID after adding witness config
	d, err := SAIDCompute(evm)
	if err != nil {
		t.Fatalf("SAID: %v", err)
	}
	evm["d"] = d
	raw := canonicalJSON(evm)
	sigs := []Signature{ctrl.sign(raw, 0)}
	ev, _ := g3Verify(t, evm, sigs)
	store := NewKELStore()
	st, err := store.ApplyInception(ev)
	if err != nil {
		t.Fatalf("ApplyInception: %v", err)
	}
	return store, st, ctrl
}

// TestG4_WitnessConfig_Stored: icp with witness set stores b/bt.
func TestG4_WitnessConfig_Stored(t *testing.T) {
	w0 := g3NewKey()
	w1 := g3NewKey()
	w2 := g3NewKey()
	_, st, _ := g4WitnessedIcp(t, []*g3Key{w0, w1, w2}, "2")
	if len(st.Witnesses) != 3 {
		t.Fatalf("witnesses: %v", st.Witnesses)
	}
	if st.Witnesses[0] != w0.qb64 || st.Witnesses[2] != w2.qb64 {
		t.Fatalf("witness order: %v", st.Witnesses)
	}
	if st.Toad.Value != 2 {
		t.Fatalf("toad: %+v", st.Toad)
	}
}

// TestG4_ValidReceipt_Accumulates: valid witness receipts accumulate; toad met.
func TestG4_ValidReceipt_Accumulates(t *testing.T) {
	w0 := g3NewKey()
	w1 := g3NewKey()
	store, st, ctrl := g4WitnessedIcp(t, []*g3Key{w0, w1}, "2")

	// rebuild the exact icp event to obtain raw bytes for witness signing (W1)
	evm := g3Icp([]*g3Key{ctrl}, "1", nil, "1")
	evm["b"] = []interface{}{w0.qb64, w1.qb64}
	evm["bt"] = "2"
	d, _ := SAIDCompute(evm)
	evm["d"] = d
	raw := canonicalJSON(evm)

	// witness w0 signs the EVENT raw bytes (index 0 = wits offset)
	wsig := w0.sign(raw, 0)
	rec := WitnessReceipt{WitnessIndex: 0, WitnessQB64: w0.qb64, EventDigest: d}
	if err := store.AddWitnessReceipt(st.AID, rec, wsig, raw); err != nil {
		t.Fatalf("add receipt w0: %v", err)
	}
	// witness w1 (index 1)
	wsig1 := w1.sign(raw, 1)
	rec1 := WitnessReceipt{WitnessIndex: 1, WitnessQB64: w1.qb64, EventDigest: d}
	if err := store.AddWitnessReceipt(st.AID, rec1, wsig1, raw); err != nil {
		t.Fatalf("add receipt w1: %v", err)
	}
	sat, err := store.WitnessThresholdSatisfied(st.AID)
	if err != nil || !sat {
		t.Fatalf("toad=2 with 2 distinct receipts should be satisfied (err=%v)", err)
	}
}

// TestG4_DuplicateReceipt_NotDoubleCounted: same witness twice → toad unmet.
func TestG4_DuplicateReceipt_NotDoubleCounted(t *testing.T) {
	w0 := g3NewKey()
	w1 := g3NewKey()
	store, st, ctrl := g4WitnessedIcp(t, []*g3Key{w0, w1}, "2")
	evm := g3Icp([]*g3Key{ctrl}, "1", nil, "1")
	evm["b"] = []interface{}{w0.qb64, w1.qb64}
	evm["bt"] = "2"
	d, _ := SAIDCompute(evm)
	evm["d"] = d
	raw := canonicalJSON(evm)
	wsig := w0.sign(raw, 0)
	rec := WitnessReceipt{WitnessIndex: 0, WitnessQB64: w0.qb64, EventDigest: d}
	if err := store.AddWitnessReceipt(st.AID, rec, wsig, raw); err != nil {
		t.Fatalf("add receipt: %v", err)
	}
	// duplicate w0 (W4: idempotent, count once)
	wsig2 := w0.sign(raw, 0)
	if err := store.AddWitnessReceipt(st.AID, rec, wsig2, raw); err != nil {
		t.Fatalf("duplicate add: %v", err)
	}
	sat, _ := store.WitnessThresholdSatisfied(st.AID)
	if sat {
		t.Fatalf("duplicate witness must not satisfy toad=2")
	}
}

// TestG4_WrongEventReceipt_Rejected: receipt for non-current event fails closed (W5).
func TestG4_WrongEventReceipt_Rejected(t *testing.T) {
	w0 := g3NewKey()
	w1 := g3NewKey()
	store, st, _ := g4WitnessedIcp(t, []*g3Key{w0, w1}, "2")
	// receipt references a different digest
	rec := WitnessReceipt{WitnessIndex: 0, WitnessQB64: w0.qb64, EventDigest: "E" + string(make([]byte, 43))}
	raw := []byte("{}")
	if err := store.AddWitnessReceipt(st.AID, rec, Signature{}, raw); err == nil {
		t.Fatalf("wrong-event receipt must fail closed")
	}
}

// TestG4_NonWitnessSigner_Rejected: receipt signed by non-witness fails.
func TestG4_NonWitnessSigner_Rejected(t *testing.T) {
	w0 := g3NewKey()
	w1 := g3NewKey()
	store, st, ctrl := g4WitnessedIcp(t, []*g3Key{w0, w1}, "2")
	evm := g3Icp([]*g3Key{ctrl}, "1", nil, "1")
	evm["b"] = []interface{}{w0.qb64, w1.qb64}
	evm["bt"] = "2"
	d, _ := SAIDCompute(evm)
	evm["d"] = d
	raw := canonicalJSON(evm)
	// non-witness key signs
	evil := g3NewKey()
	wsig := evil.sign(raw, 0)
	rec := WitnessReceipt{WitnessIndex: 0, WitnessQB64: evil.qb64, EventDigest: d}
	if err := store.AddWitnessReceipt(st.AID, rec, wsig, raw); err == nil {
		t.Fatalf("non-witness signer must be rejected")
	}
}

// TestG4_IndexOutOfRange_Rejected: witness index beyond wits fails.
func TestG4_IndexOutOfRange_Rejected(t *testing.T) {
	w0 := g3NewKey()
	store, st, _ := g4WitnessedIcp(t, []*g3Key{w0}, "1")
	rec := WitnessReceipt{WitnessIndex: 5, WitnessQB64: w0.qb64, EventDigest: st.LastDigest}
	if err := store.AddWitnessReceipt(st.AID, rec, Signature{}, []byte("{}")); err == nil {
		t.Fatalf("index OOB must fail closed")
	}
}

// TestG4_TamperedReceiptSig_Rejected: signature over different bytes fails.
func TestG4_TamperedReceiptSig_Rejected(t *testing.T) {
	w0 := g3NewKey()
	w1 := g3NewKey()
	store, st, ctrl := g4WitnessedIcp(t, []*g3Key{w0, w1}, "2")
	evm := g3Icp([]*g3Key{ctrl}, "1", nil, "1")
	evm["b"] = []interface{}{w0.qb64, w1.qb64}
	evm["bt"] = "2"
	d, _ := SAIDCompute(evm)
	evm["d"] = d
	raw := canonicalJSON(evm)
	// signature over DIFFERENT event bytes
	evBad := g3Icp([]*g3Key{g3NewKey()}, "1", nil, "1")
	rawBad := canonicalJSON(evBad)
	wsig := w0.sign(rawBad, 0) // signed wrong bytes
	rec := WitnessReceipt{WitnessIndex: 0, WitnessQB64: w0.qb64, EventDigest: d}
	if err := store.AddWitnessReceipt(st.AID, rec, wsig, raw); err == nil {
		t.Fatalf("tampered receipt signature must fail")
	}
}

// TestG4_UnknownEvent_Rejected: receipt for never-seen AID fails closed (W5).
func TestG4_UnknownEvent_Rejected(t *testing.T) {
	store := NewKELStore()
	w0 := g3NewKey()
	rec := WitnessReceipt{WitnessIndex: 0, WitnessQB64: w0.qb64, EventDigest: "E" + string(make([]byte, 43))}
	if err := store.AddWitnessReceipt("DAKOalYLfyymd6V0fpGBYLLlMriZYbNcDfoZ5pC2ux0K", rec, Signature{}, []byte("{}")); err == nil {
		t.Fatalf("unknown AID receipt must fail closed")
	}
}

// TestG4_ToadZero_NoWitnessRequired: bt=0 → toad trivially satisfied.
func TestG4_ToadZero_NoWitnessRequired(t *testing.T) {
	store, st, _ := g4WitnessedIcp(t, nil, "0")
	sat, err := store.WitnessThresholdSatisfied(st.AID)
	if err != nil || !sat {
		t.Fatalf("toad=0 must be satisfied (err=%v)", err)
	}
}
