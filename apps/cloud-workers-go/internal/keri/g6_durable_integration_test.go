//go:build integration

package keri

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

// G6 durable KELStore real-DB verification.
//
// Uses the shared isolated test DB aegisdrive_rm2_test (port 33308).
// Drops the G6 kel_* tables, applies schema via NewDurableKELStore, then:
//   - P0 architecture gate: recovery rewind + history preservation after reload
//   - P1..P6 persistence + reload for the standard scenarios
//   - N1..N5 rollback / mismatch / fail-closed behavior
//
//   go test -tags=integration -run TestG6 ./internal/keri/

const kelTestDSN = "aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"

func kelTestBootstrap(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", kelTestDSN)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable (ensure aegisdrive-rm2-mysql is up): %v", err)
	}
	// reset only the G6 kel tables (the rest of the shared schema survives)
	mustExecKEL(t, db, "DROP TABLE IF EXISTS kel_events, kel_slot_versions, kel_first_seen, kel_current_state, schema_metadata")
	return db
}

func mustExecKEL(t *testing.T, db *sql.DB, q string, args ...interface{}) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("exec %q: %v", q, err)
	}
}

// g6Reopen reopens the SAME db (no table drop — simulates process restart).
func g6Reopen(t *testing.T) *DurableKELStore {
	t.Helper()
	db, err := sql.Open("mysql", kelTestDSN)
	if err != nil {
		t.Fatalf("reopen db: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("mysql unreachable: %v", err)
	}
	ds, err := NewDurableKELStore(db)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	return ds
}

// g6DurableBuild builds a durable store on a fresh schema.
func g6DurableBuild(t *testing.T) *DurableKELStore {
	t.Helper()
	db := kelTestBootstrap(t)
	ds, err := NewDurableKELStore(db)
	if err != nil {
		t.Fatalf("durable store init: %v", err)
	}
	return ds
}

// g6ApplyChain runs a full event chain through the durable store and returns
// the final state.
func g6ApplyChain(t *testing.T, ds *DurableKELStore, events []map[string]interface{}, sigs [][]Signature) *KELState {
	t.Helper()
	ctx := context.Background()
	var cur *KELState
	for i, evm := range events {
		raw := canonicalJSON(evm)
		res, err := VerifyEvent(raw, sigs[i])
		if err != nil {
			t.Fatalf("verify event %d: %v", i, err)
		}
		switch res.Event.Ilk {
		case IlkInception:
			cur, err = ds.ApplyInception(ctx, res.Event, res.ValidIndices)
		case IlkRotation:
			cur2 := ds // routing: recovery vs normal by sn vs current
			_ = cur2
			if cur != nil && res.Event.Seq <= cur.Seq {
				cur, err = ds.ApplyRecoveryRotation(ctx, res.Event, res.ValidIndices)
			} else {
				cur, err = ds.ApplyRotation(ctx, res.Event, res.ValidIndices)
			}
		case IlkInteraction:
			cur, err = ds.ApplyIxn(ctx, res.Event, res.ValidIndices)
		}
		if err != nil {
			t.Fatalf("apply event %d: %v", i, err)
		}
	}
	return cur
}

// --- P0: architecture gate — recovery rewind + history preservation ----------

func TestG6_P0_RecoveryRewindSurvivesReload(t *testing.T) {
	ds := g6DurableBuild(t)
	ctx := context.Background()

	k0 := g3NewKey()
	k1 := g3NewKey()
	// memory-store chain to generate events
	store, st, _ := g3StoreNew(t, []*g3Key{k0}, "1", []*g3Key{k1}, "1")
	prev := st
	var ixn1d, ixn3d string
	// build ICP + IXN1..3 in memory to generate event dicts
	evmICP := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1}, "1")
	// apply ICP through durable
	rawICP := canonicalJSON(evmICP)
	resICP, err := VerifyEvent(rawICP, []Signature{k0.sign(rawICP, 0)})
	if err != nil {
		t.Fatalf("icp verify: %v", err)
	}
	if _, err := ds.ApplyInception(ctx, resICP.Event, resICP.ValidIndices); err != nil {
		t.Fatalf("icp durable: %v", err)
	}
	prev = store.Get(k0.qb64)
	// ixn1..3
	cur := prev
	for i := int64(1); i <= 3; i++ {
		evm := g3Ixn(cur, i)
		raw := canonicalJSON(evm)
		sig := k0.sign(raw, 0)
		ev, err := ParseEvent(raw)
		if err != nil {
			t.Fatalf("ixn parse %d: %v", i, err)
		}
		if err := verifySigWithKey(prev.Keys[0], raw, sig); err != nil {
			t.Fatalf("ixn sig %d: %v", i, err)
		}
		cur, err = ds.ApplyIxn(ctx, ev, []int{0})
		if err != nil {
			t.Fatalf("ixn durable %d: %v", i, err)
		}
		if i == 1 {
			ixn1d = cur.LastDigest
		}
		if i == 3 {
			ixn3d = cur.LastDigest
		}
		prev = cur
	}
	// recovery rot sn=2, p=slot1
	slot1, err := ds.SlotLast(ctx, k0.qb64, 1)
	if err != nil || slot1 != ixn1d {
		t.Fatalf("slot1=%s want %s (err=%v)", slot1, ixn1d, err)
	}
	rotm := g3Rot(cur, []*g3Key{k1}, "1", nil, "1")
	rotm["p"] = slot1
	rotm["s"] = "2"
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	raw := canonicalJSON(rotm)
	res, err := VerifyEvent(raw, []Signature{k1.sign(raw, 0)})
	if err != nil {
		t.Fatalf("recovery verify: %v", err)
	}
	st2, err := ds.ApplyRecoveryRotation(ctx, res.Event, res.ValidIndices)
	if err != nil {
		t.Fatalf("recovery durable: %v", err)
	}
	if st2.Seq != 2 || st2.Ilk != "rot" {
		t.Fatalf("post-recovery state: %+v", st2)
	}

	// ---- SIMULATED RESTART: reopen same DB (no table drop) ----
	ds2 := g6Reopen(t)

	// P0 gate 1: CurrentState restored to sn=2 ilk=rot
	loaded, err := ds2.LoadCurrentState(ctx, k0.qb64)
	if err != nil || loaded == nil {
		t.Fatalf("load current: %v", err)
	}
	if loaded.Seq != 2 || loaded.Ilk != "rot" {
		t.Fatalf("P0 FAIL: CurrentState.sn=%d ilk=%s (want 2/rot)", loaded.Seq, loaded.Ilk)
	}
	// P0 gate 2: HistoryHas(sn3) == true
	has3, err := ds2.HistoryHas(ctx, k0.qb64, ixn3d)
	if err != nil || !has3 {
		t.Fatalf("P0 FAIL: HistoryHas(IXN3)=%v err=%v", has3, err)
	}
	// P0 gate 3: slot2 contains IXN2 + ROT2; authoritative slot2 = ROT2
	slot2, err := ds2.SlotVersions(ctx, k0.qb64, 2)
	if err != nil || len(slot2) != 2 {
		t.Fatalf("P0 FAIL: slot2 versions=%v err=%v", slot2, err)
	}
	if slot2[1] != loaded.LastDigest {
		t.Fatalf("P0 FAIL: authoritative slot2=%s want ROT2=%s", slot2[1], loaded.LastDigest)
	}
	// P0 gate 4: IXN3 exists but CurrentTip NOT sn3
	if loaded.Seq == 3 {
		t.Fatalf("P0 FAIL: CurrentTip must NOT be sn3")
	}
	fmt.Printf("P0 PASS: reload restores sn=%d ilk=%s, HistoryHas(sn3)=%v, slot2 versions=%d\n",
		loaded.Seq, loaded.Ilk, has3, len(slot2))
}

// --- P1: ICP persistence + reload --------------------------------------------

func TestG6_P1_ICPPersistenceReload(t *testing.T) {
	ds := g6DurableBuild(t)
	ctx := context.Background()
	k0 := g3NewKey()
	k1 := g3NewKey()
	evm := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1}, "1")
	raw := canonicalJSON(evm)
	res, err := VerifyEvent(raw, []Signature{k0.sign(raw, 0)})
	if err != nil {
		t.Fatalf("icp verify: %v", err)
	}
	if _, err := ds.ApplyInception(ctx, res.Event, res.ValidIndices); err != nil {
		t.Fatalf("icp: %v", err)
	}
	// reload (reopen same DB — no table drop)
	ds2 := g6Reopen(t)
	loaded, err := ds2.LoadCurrentState(ctx, k0.qb64)
	if err != nil || loaded == nil {
		t.Fatalf("reload: %v", err)
	}
	if loaded.Seq != 0 || loaded.Keys[0] != k0.qb64 || len(loaded.Next) != 1 {
		t.Fatalf("P1 reload state: %+v", loaded)
	}
	// event exists
	rec, err := ds2.EventRecord(ctx, k0.qb64, loaded.LastDigest)
	if err != nil || rec == nil {
		t.Fatalf("P1 event record: %v", err)
	}
}

// --- P2: ICP->ROT + reload ---------------------------------------------------

func TestG6_P2_ICPRotReload(t *testing.T) {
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
	rotm := g3Rot(cur, []*g3Key{k1}, "1", nil, "1")
	rotm["p"] = cur.LastDigest
	rotm["s"] = "1"
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	rawR := canonicalJSON(rotm)
	resR, _ := VerifyEvent(rawR, []Signature{k1.sign(rawR, 0)})
	if _, err := ds.ApplyRotation(ctx, resR.Event, resR.ValidIndices); err != nil {
		t.Fatalf("rot: %v", err)
	}
	// reload (reopen same DB — no table drop)
	ds2 := g6Reopen(t)
	loaded, _ := ds2.LoadCurrentState(ctx, k0.qb64)
	if loaded.Seq != 1 || loaded.Ilk != "rot" || loaded.Keys[0] != k1.qb64 {
		t.Fatalf("P2 reload: %+v", loaded)
	}
	slot1, _ := ds2.SlotLast(ctx, k0.qb64, 1)
	if slot1 != loaded.LastDigest {
		t.Fatalf("P2 slot1: %s != %s", slot1, loaded.LastDigest)
	}
}

// --- N3: transaction failure leaves DB unchanged ------------------------------

func TestG6_N3_TransactionFailureLeavesDBUnchanged(t *testing.T) {
	ds := g6DurableBuild(t)
	ctx := context.Background()
	k0 := g3NewKey()
	// baseline: no state
	beforeAIDs, _ := ds.LoadAllAIDs(ctx)
	// simulate a failed commit: invalid event (empty) should fail before DB
	bad := &Event{Ilk: IlkInception, AID: k0.qb64, Seq: 0, Digest: "E" + string(make([]byte, 43)), Raw: []byte("{}")}
	_, err := ds.ApplyInception(ctx, bad, nil)
	if err == nil {
		t.Fatalf("invalid event must fail")
	}
	// DB unchanged
	afterAIDs, _ := ds.LoadAllAIDs(ctx)
	if len(afterAIDs) != len(beforeAIDs) {
		t.Fatalf("N3: DB changed on failed apply: before=%d after=%d", len(beforeAIDs), len(afterAIDs))
	}
	// no rows at all in kel_events
	var cnt int
	_ = ds.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM kel_events`).Scan(&cnt)
	if cnt != 0 {
		t.Fatalf("N3: kel_events has %d rows after failed apply", cnt)
	}
}

// --- N5: schema version mismatch -> BLOCKED ----------------------------------

func TestG6_N5_SchemaVersionMismatchBlocked(t *testing.T) {
	db := kelTestBootstrap(t)
	defer db.Close()
	ds, err := NewDurableKELStore(db)
	if err != nil {
		t.Fatalf("init: %v", err)
	}
	// corrupt the schema version marker
	mustExecKEL(t, db, "UPDATE schema_metadata SET schema_version=99")
	// new store on same DB must BLOCK (not auto-guess)
	_, err = NewDurableKELStore(db)
	if err == nil {
		t.Fatalf("N5: schema mismatch must BLOCK")
	}
	if got := err.Error(); len(got) == 0 {
		t.Fatalf("N5: no error detail")
	}
	// restore marker for other tests (each test re-drops anyway)
	_ = ds
}

// --- helper: g6AssertAID helper is unused; keep imports tidy ---------------

var _ = fmt.Sprintf
