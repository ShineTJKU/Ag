//go:build integration

package keri

import (
	"context"
	"database/sql"
	"testing"
)

// G6 test matrix part 2: P3-P6 + N1/N2/N4.
//
//   go test -tags=integration -run TestG6 ./internal/keri/

// g6IxnDurable applies an ixn through the durable store (verify with prior key).
func g6IxnDurable(t *testing.T, ds *DurableKELStore, prev *KELState, signer *g3Key, seq int64) *KELState {
	t.Helper()
	ctx := context.Background()
	evm := g3Ixn(prev, seq)
	raw := canonicalJSON(evm)
	ev, err := ParseEvent(raw)
	if err != nil {
		t.Fatalf("ixn parse %d: %v", seq, err)
	}
	sig := signer.sign(raw, 0)
	if err := verifySigWithKey(prev.Keys[0], raw, sig); err != nil {
		t.Fatalf("ixn sig %d: %v", seq, err)
	}
	cur, err := ds.ApplyIxn(ctx, ev, []int{0})
	if err != nil {
		t.Fatalf("ixn durable %d: %v", seq, err)
	}
	return cur
}

// g6RotDurable applies a rot (normal or recovery) through the durable store.
func g6RotDurable(t *testing.T, ds *DurableKELStore, cur *KELState, newKey *g3Key, sn int64, prior string) *KELState {
	t.Helper()
	ctx := context.Background()
	rotm := g3Rot(cur, []*g3Key{newKey}, "1", nil, "1")
	rotm["p"] = prior
	rotm["s"] = itoa(sn)
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	raw := canonicalJSON(rotm)
	res, err := VerifyEvent(raw, []Signature{newKey.sign(raw, 0)})
	if err != nil {
		t.Fatalf("rot verify sn=%d: %v", sn, err)
	}
	if cur != nil && res.Event.Seq <= cur.Seq {
		cur, err = ds.ApplyRecoveryRotation(ctx, res.Event, res.ValidIndices)
	} else {
		cur, err = ds.ApplyRotation(ctx, res.Event, res.ValidIndices)
	}
	if err != nil {
		t.Fatalf("rot durable sn=%d: %v", sn, err)
	}
	return cur
}

// --- P3: multi-key chain + reload --------------------------------------------

func TestG6_P3_MultiKeyChainReload(t *testing.T) {
	ds := g6DurableBuild(t)
	ctx := context.Background()
	kA := g3NewKey()
	kB := g3NewKey()
	kC := g3NewKey()
	kD := g3NewKey()
	// 2-key icp with nt=2
	evm := g3Icp([]*g3Key{kA, kB}, "2", []*g3Key{kC, kD}, "2")
	raw := canonicalJSON(evm)
	res, err := VerifyEvent(raw, []Signature{kA.sign(raw, 0), kB.sign(raw, 1)})
	if err != nil {
		t.Fatalf("icp verify: %v", err)
	}
	if _, err := ds.ApplyInception(ctx, res.Event, res.ValidIndices); err != nil {
		t.Fatalf("icp: %v", err)
	}
	// rot to kC,kD (both pre-committed, nt=2 satisfied)
	cur, _ := ds.LoadCurrentState(ctx, kA.qb64)
	rotm := g3Rot(cur, []*g3Key{kC, kD}, "2", nil, "1")
	rotm["p"] = cur.LastDigest
	rotm["s"] = "1"
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	rawR := canonicalJSON(rotm)
	resR, err := VerifyEvent(rawR, []Signature{kC.sign(rawR, 0), kD.sign(rawR, 1)})
	if err != nil {
		t.Fatalf("rot verify: %v", err)
	}
	if _, err := ds.ApplyRotation(ctx, resR.Event, resR.ValidIndices); err != nil {
		t.Fatalf("rot: %v", err)
	}
	// reload
	ds2 := g6Reopen(t)
	loaded, _ := ds2.LoadCurrentState(ctx, kA.qb64)
	if loaded.Seq != 1 || len(loaded.Keys) != 2 || loaded.Keys[0] != kC.qb64 || loaded.Keys[1] != kD.qb64 {
		t.Fatalf("P3 reload: %+v", loaded)
	}
	slot1, _ := ds2.SlotLast(ctx, kA.qb64, 1)
	if slot1 != loaded.LastDigest {
		t.Fatalf("P3 slot1: %s != %s", slot1, loaded.LastDigest)
	}
}

// --- P4: witness state + reload ----------------------------------------------

func TestG6_P4_WitnessStateReload(t *testing.T) {
	ds := g6DurableBuild(t)
	ctx := context.Background()
	w0 := g3NewKey()
	w1 := g3NewKey()
	ctrl := g3NewKey()
	// icp with witness config b=[w0,w1] bt=2
	evm := g3Icp([]*g3Key{ctrl}, "1", nil, "1")
	evm["b"] = []interface{}{w0.qb64, w1.qb64}
	evm["bt"] = "2"
	d, _ := SAIDCompute(evm)
	evm["d"] = d
	raw := canonicalJSON(evm)
	res, err := VerifyEvent(raw, []Signature{ctrl.sign(raw, 0)})
	if err != nil {
		t.Fatalf("icp verify: %v", err)
	}
	if _, err := ds.ApplyInception(ctx, res.Event, res.ValidIndices); err != nil {
		t.Fatalf("icp: %v", err)
	}
	// reload
	ds2 := g6Reopen(t)
	loaded, _ := ds2.LoadCurrentState(ctx, ctrl.qb64)
	if loaded == nil {
		t.Fatalf("P4: no state")
	}
	if len(loaded.Witnesses) != 2 || loaded.Witnesses[0] != w0.qb64 || loaded.Witnesses[1] != w1.qb64 {
		t.Fatalf("P4 witnesses: %v", loaded.Witnesses)
	}
	if loaded.Toad.Value != 2 {
		t.Fatalf("P4 toad: %+v", loaded.Toad)
	}
}

// --- P5: same-sn recovery + reload -------------------------------------------

func TestG6_P5_SameSnRecoveryReload(t *testing.T) {
	ds := g6DurableBuild(t)
	ctx := context.Background()
	k0 := g3NewKey()
	k1 := g3NewKey()
	evm := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1}, "1")
	raw := canonicalJSON(evm)
	res, _ := VerifyEvent(raw, []Signature{k0.sign(raw, 0)})
	if _, err := ds.ApplyInception(ctx, res.Event, res.ValidIndices); err != nil {
		t.Fatalf("icp: %v", err)
	}
	cur, _ := ds.LoadCurrentState(ctx, k0.qb64)
	cur = g6IxnDurable(t, ds, cur, k0, 1)
	cur = g6IxnDurable(t, ds, cur, k0, 2)
	slot1, _ := ds.SlotLast(ctx, k0.qb64, 1)
	// recovery rot sn=2 (same as current), p=slot1
	cur = g6RotDurable(t, ds, cur, k1, 2, slot1)
	if cur.Seq != 2 || cur.Ilk != "rot" {
		t.Fatalf("P5 post-recovery: %+v", cur)
	}
	// reload
	ds2 := g6Reopen(t)
	loaded, _ := ds2.LoadCurrentState(ctx, k0.qb64)
	if loaded.Seq != 2 || loaded.Ilk != "rot" || loaded.Keys[0] != k1.qb64 {
		t.Fatalf("P5 reload: %+v", loaded)
	}
	slot2, _ := ds2.SlotVersions(ctx, k0.qb64, 2)
	if len(slot2) != 2 {
		t.Fatalf("P5 slot2 versions=%v (want 2: IXN2+ROT2)", slot2)
	}
}

// --- P6: backward recovery + reload ------------------------------------------

func TestG6_P6_BackwardRecoveryReload(t *testing.T) {
	ds := g6DurableBuild(t)
	ctx := context.Background()
	k0 := g3NewKey()
	k1 := g3NewKey()
	evm := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1}, "1")
	raw := canonicalJSON(evm)
	res, _ := VerifyEvent(raw, []Signature{k0.sign(raw, 0)})
	if _, err := ds.ApplyInception(ctx, res.Event, res.ValidIndices); err != nil {
		t.Fatalf("icp: %v", err)
	}
	cur, _ := ds.LoadCurrentState(ctx, k0.qb64)
	cur = g6IxnDurable(t, ds, cur, k0, 1)
	cur = g6IxnDurable(t, ds, cur, k0, 2)
	cur = g6IxnDurable(t, ds, cur, k0, 3)
	ixn3d := cur.LastDigest
	slot1, _ := ds.SlotLast(ctx, k0.qb64, 1)
	// backward recovery: rot sn=2, p=slot1 (rewind from sn3)
	cur = g6RotDurable(t, ds, cur, k1, 2, slot1)
	if cur.Seq != 2 {
		t.Fatalf("P6 rewind: sn=%d", cur.Seq)
	}
	// reload
	ds2 := g6Reopen(t)
	loaded, _ := ds2.LoadCurrentState(ctx, k0.qb64)
	if loaded.Seq != 2 || loaded.Ilk != "rot" {
		t.Fatalf("P6 reload: %+v", loaded)
	}
	// IXN3 historical
	has3, _ := ds2.HistoryHas(ctx, k0.qb64, ixn3d)
	if !has3 {
		t.Fatalf("P6: IXN3 must remain in history")
	}
	slot3, _ := ds2.SlotLast(ctx, k0.qb64, 3)
	if slot3 != ixn3d {
		t.Fatalf("P6: slot3 last must be IXN3")
	}
}

// --- N1: duplicate/fork durable rollback --------------------------------------

func TestG6_N1_DuplicateForkRollback(t *testing.T) {
	ds := g6DurableBuild(t)
	ctx := context.Background()
	k0 := g3NewKey()
	k1 := g3NewKey()
	evm := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1}, "1")
	raw := canonicalJSON(evm)
	res, _ := VerifyEvent(raw, []Signature{k0.sign(raw, 0)})
	if _, err := ds.ApplyInception(ctx, res.Event, res.ValidIndices); err != nil {
		t.Fatalf("icp: %v", err)
	}
	// conflicting icp (same aid, different digest) -> fork -> must NOT mutate DB
	k1b := g3NewKey()
	evm2 := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1b}, "1")
	raw2 := canonicalJSON(evm2)
	res2, _ := VerifyEvent(raw2, []Signature{k0.sign(raw2, 0)})
	_, err := ds.ApplyInception(ctx, res2.Event, res2.ValidIndices)
	if err == nil {
		t.Fatalf("N1: conflicting icp must fail")
	}
	// DB unchanged: still only 1 event
	var cnt int
	_ = ds.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM kel_events WHERE aid=?`, k0.qb64).Scan(&cnt)
	if cnt != 1 {
		t.Fatalf("N1: kel_events count=%d (want 1)", cnt)
	}
}

// --- N2: invalid recovery leaves DB unchanged ---------------------------------

func TestG6_N2_InvalidRecoveryLeavesDBUnchanged(t *testing.T) {
	ds := g6DurableBuild(t)
	ctx := context.Background()
	k0 := g3NewKey()
	k1 := g3NewKey()
	evm := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1}, "1")
	raw := canonicalJSON(evm)
	res, _ := VerifyEvent(raw, []Signature{k0.sign(raw, 0)})
	if _, err := ds.ApplyInception(ctx, res.Event, res.ValidIndices); err != nil {
		t.Fatalf("icp: %v", err)
	}
	cur, _ := ds.LoadCurrentState(ctx, k0.qb64)
	cur = g6IxnDurable(t, ds, cur, k0, 1)
	cur = g6IxnDurable(t, ds, cur, k0, 2)
	// invalid recovery: wrong prior
	kx := g3NewKey()
	rotm := g3Rot(cur, []*g3Key{kx}, "1", nil, "1")
	rotm["p"] = "E" + string(make([]byte, 43))
	rotm["s"] = "2"
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	rawR := canonicalJSON(rotm)
	resR, _ := VerifyEvent(rawR, []Signature{kx.sign(rawR, 0)})
	_, err := ds.ApplyRecoveryRotation(ctx, resR.Event, resR.ValidIndices)
	if err == nil {
		t.Fatalf("N2: invalid recovery must fail")
	}
	// DB unchanged: still icp + 2 ixn
	var cnt int
	_ = ds.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM kel_events WHERE aid=?`, k0.qb64).Scan(&cnt)
	if cnt != 3 {
		t.Fatalf("N2: kel_events count=%d (want 3)", cnt)
	}
	// no slot2 second version
	slot2, _ := ds.SlotVersions(ctx, k0.qb64, 2)
	if len(slot2) != 1 {
		t.Fatalf("N2: slot2 versions=%v (want 1)", slot2)
	}
}

// --- N4: corrupted/missing referenced row -> fail-closed ----------------------

func TestG6_N4_CorruptedRowFailClosed(t *testing.T) {
	ds := g6DurableBuild(t)
	ctx := context.Background()
	k0 := g3NewKey()
	k1 := g3NewKey()
	evm := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1}, "1")
	raw := canonicalJSON(evm)
	res, _ := VerifyEvent(raw, []Signature{k0.sign(raw, 0)})
	if _, err := ds.ApplyInception(ctx, res.Event, res.ValidIndices); err != nil {
		t.Fatalf("icp: %v", err)
	}
	// simulate corruption: delete the current_state row (but events remain)
	mustExecKEL(t, ds.db, "DELETE FROM kel_current_state WHERE aid=?", k0.qb64)
	// attempting a rotation: hydrate finds no current state -> AID_UNKNOWN (fail closed)
	cur, err := ds.LoadCurrentState(ctx, k0.qb64)
	if err != nil || cur != nil {
		t.Fatalf("N4: deleted state must load as nil (err=%v)", err)
	}
	// the next apply must fail closed (no fabricated state from events)
	// NOTE: we cannot build a real rot without prior state; construct a raw
	// rot event that references the missing state and verify ApplyRotation
	// fails closed (no fabricated state from kel_events).
	bad := &Event{Ilk: IlkRotation, AID: k0.qb64, Seq: 1, Prior: "E" + string(make([]byte, 43)),
		Digest: "E" + string(make([]byte, 43)), Keys: []string{k1.qb64}, KT: "1", Raw: []byte("{}")}
	_, err = ds.ApplyRotation(ctx, bad, []int{0})
	if err == nil {
		t.Fatalf("N4: missing state must fail closed")
	}
	var cnt int
	_ = ds.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM kel_current_state WHERE aid=?`, k0.qb64).Scan(&cnt)
	if cnt != 0 {
		t.Fatalf("N4: failed apply must not create state rows")
	}
}

var _ = sql.ErrNoRows
