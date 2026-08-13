package keri

import (
	"testing"
)

// G5 tests: non-delegated recovery + superseding KEL model.
// Oracle: keripy 1.3.6 (G5-ORACLE-CORRECTION C1-C6).

// --- helpers -----------------------------------------------------------------

// g5StoreWithIxn builds ICP0 -> IXN1 -> IXN2 (current: sn=2 ilk=ixn lastEst=0)
// with next key k1 pre-committed. Returns store + key material.
func g5StoreWithIxn(t *testing.T) (*KELStore, *g3Key, *g3Key) {
	t.Helper()
	k0 := g3NewKey()
	k1 := g3NewKey()
	store, st, _ := g3StoreNew(t, []*g3Key{k0}, "1", []*g3Key{k1}, "1")
	prev := st
	for i := int64(1); i <= 2; i++ {
		prev = g5ApplyIxn(t, store, prev, k0, i)
	}
	cur := store.Get(k0.qb64)
	if cur.Ilk != "ixn" || cur.Seq != 2 || cur.LastEstSN != 0 {
		t.Fatalf("g5StoreWithIxn precondition: %+v", cur)
	}
	return store, k0, k1
}

// g5ApplyIxn applies ixn at seq with prior=prev.LastDigest, signed by signer.
// ixn events carry no k field; signatures verify against the PRIOR keys
// (interactions do not change key material).
func g5ApplyIxn(t *testing.T, store *KELStore, prev *KELState, signer *g3Key, seq int64) *KELState {
	t.Helper()
	evm := g3Ixn(prev, seq)
	raw := canonicalJSON(evm)
	ev, err := ParseEvent(raw)
	if err != nil {
		t.Fatalf("ixn parse %d: %v", seq, err)
	}
	// ixn signature verifies against prior keys (index 0)
	if len(prev.Keys) == 0 {
		t.Fatalf("ixn: prior has no keys")
	}
	sig := signer.sign(raw, 0)
	if err := verifySigWithKey(prev.Keys[0], raw, sig); err != nil {
		t.Fatalf("ixn sig %d: %v", seq, err)
	}
	stNew, err := store.ApplyIxn(ev, []int{0})
	if err != nil {
		t.Fatalf("ixn %d: %v", seq, err)
	}
	return stNew
}

// verifySigWithKey verifies one Ed25519 signature against a qb64 key.
func verifySigWithKey(keyQB64 string, raw []byte, sig Signature) error {
	pub, err := ParseVerifier(keyQB64)
	if err != nil {
		return err
	}
	pubKey := make([]byte, 32)
	copy(pubKey, pub.Key[:])
	if !ed25519Verify(pubKey, raw, sig.Raw) {
		return &ErrInvalidSignature{Index: sig.Index}
	}
	return nil
}

// g3Ixn builds an interaction event (no key change) with correct seq/prior.
func g3Ixn(prior *KELState, seq int64) map[string]interface{} {
	ev := map[string]interface{}{
		"v": "KERI10JSON0000b4_", "t": "ixn",
		"d": "E" + string(make([]byte, 43)), "i": prior.AID, "s": itoa(seq), "p": prior.LastDigest,
		"a": []interface{}{},
	}
	d, _ := SAIDCompute(ev)
	ev["d"] = d
	return ev
}

// g5RecoveryRot builds a recovery rot at sn with prior from slot (sn-1).
func g5RecoveryRot(t *testing.T, store *KELStore, cur *KELState, newKey *g3Key, sn int64) (map[string]interface{}, []byte) {
	t.Helper()
	rotm := g3Rot(cur, []*g3Key{newKey}, "1", nil, "1")
	rotm["p"] = store.SlotLast(cur.AID, sn-1)
	rotm["s"] = itoa(sn)
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	return rotm, canonicalJSON(rotm)
}

// --- P1: ICP0 -> IXN1 -> IXN2 -> recovery ROT2 = ACCEPT ---------------------

func TestG5_P1_SameSnRecovery_Accept(t *testing.T) {
	store, k0, k1 := g5StoreWithIxn(t)
	st := store.Get(k0.qb64)
	rotm, raw := g5RecoveryRot(t, store, st, k1, 2)
	ev, valid := g3Verify(t, rotm, []Signature{k1.sign(raw, 0)})
	st2, err := store.ApplyRecoveryRotation(ev, valid)
	if err != nil {
		t.Fatalf("P1 recovery must ACCEPT: %v", err)
	}
	if st2.Seq != 2 || st2.Ilk != "rot" || st2.Keys[0] != k1.qb64 {
		t.Fatalf("P1 state: %+v", st2)
	}
	// history preserved: slot2 has IXN2 + ROT2
	if len(store.SlotVersions(st.AID, 2)) != 2 {
		t.Fatalf("P1 slot2 versions = %v (want 2)", store.SlotVersions(st.AID, 2))
	}
}

// --- P2: ICP0 -> IXN1 -> IXN2 -> IXN3 -> recovery ROT2 = ACCEPT, tip rewind ---

func TestG5_P2_BackwardRecovery_Rewind(t *testing.T) {
	k0 := g3NewKey()
	k1 := g3NewKey()
	store, st, _ := g3StoreNew(t, []*g3Key{k0}, "1", []*g3Key{k1}, "1")
	prev := st
	for i := int64(1); i <= 3; i++ {
		prev = g5ApplyIxn(t, store, prev, k0, i)
	}
	cur := store.Get(st.AID)
	if cur.Seq != 3 || cur.Ilk != "ixn" {
		t.Fatalf("precondition: %+v", cur)
	}
	ixn3d := cur.LastDigest

	// backward recovery: rot sn=2, p = slot1 last
	rotm, raw := g5RecoveryRot(t, store, cur, k1, 2)
	ev, valid := g3Verify(t, rotm, []Signature{k1.sign(raw, 0)})
	st2, err := store.ApplyRecoveryRotation(ev, valid)
	if err != nil {
		t.Fatalf("P2 backward recovery must ACCEPT: %v", err)
	}
	if st2.Seq != 2 || st2.Ilk != "rot" {
		t.Fatalf("P2 rewind state: %+v", st2)
	}
	// P2: IXN3 still exists (historical)
	if !store.HistoryHas(cur.AID, ixn3d) {
		t.Fatalf("P2: IXN3 must remain in history")
	}
	// slot3 still has IXN3
	if store.SlotLast(cur.AID, 3) != ixn3d {
		t.Fatalf("P2: slot3 last must be IXN3")
	}
	// architecture gate: HistoryHas(sn3) must NOT imply authoritative
	if store.Get(cur.AID).Seq != 2 {
		t.Fatalf("P2 architecture gate: current tip must be sn=2, got %d", store.Get(cur.AID).Seq)
	}
}

// --- P3: after P2, slot2 contains IXN2 + ROT2 --------------------------------

func TestG5_P3_Slot2MultiVersion(t *testing.T) {
	k0 := g3NewKey()
	k1 := g3NewKey()
	store, st, _ := g3StoreNew(t, []*g3Key{k0}, "1", []*g3Key{k1}, "1")
	prev := st
	ixn2d := ""
	for i := int64(1); i <= 2; i++ {
		prev = g5ApplyIxn(t, store, prev, k0, i)
		ixn2d = prev.LastDigest
	}
	cur := store.Get(st.AID)
	rotm, raw := g5RecoveryRot(t, store, cur, k1, 2)
	ev, valid := g3Verify(t, rotm, []Signature{k1.sign(raw, 0)})
	st2, err := store.ApplyRecoveryRotation(ev, valid)
	if err != nil {
		t.Fatalf("recovery: %v", err)
	}
	vers := store.SlotVersions(cur.AID, 2)
	foundIxn2, foundRot := false, false
	for _, v := range vers {
		if v == ixn2d {
			foundIxn2 = true
		}
		if v == st2.LastDigest {
			foundRot = true
		}
	}
	if !foundIxn2 || !foundRot || len(vers) != 2 {
		t.Fatalf("P3 slot2 versions = %v (want IXN2+ROT2)", vers)
	}
}

// --- P4: ROT2 receives a new firstSeen ordinal ------------------------------

func TestG5_P4_FirstSeenOrdinal(t *testing.T) {
	k0 := g3NewKey()
	k1 := g3NewKey()
	store, st, _ := g3StoreNew(t, []*g3Key{k0}, "1", []*g3Key{k1}, "1")
	prev := st
	ixn2d := ""
	for i := int64(1); i <= 2; i++ {
		prev = g5ApplyIxn(t, store, prev, k0, i)
		ixn2d = prev.LastDigest
	}
	cur := store.Get(st.AID)
	rotm, raw := g5RecoveryRot(t, store, cur, k1, 2)
	ev, valid := g3Verify(t, rotm, []Signature{k1.sign(raw, 0)})
	st2, err := store.ApplyRecoveryRotation(ev, valid)
	if err != nil {
		t.Fatalf("recovery: %v", err)
	}
	fnRot := store.FirstSeen(st2.LastDigest)
	fnIxn2 := store.FirstSeen(ixn2d)
	if fnRot == 0 {
		t.Fatalf("P4: ROT2 must have a firstSeen ordinal")
	}
	if fnRot <= fnIxn2 {
		t.Fatalf("P4: ROT2 fn (%d) must be after IXN2 fn (%d)", fnRot, fnIxn2)
	}
}

// --- N1: current ilk==rot + same/lower sn rot = REJECT -----------------------

func TestG5_N1_CurrentRot_RecoveryReject(t *testing.T) {
	k0 := g3NewKey()
	k1 := g3NewKey()
	store, st, _ := g3StoreNew(t, []*g3Key{k0}, "1", []*g3Key{k1}, "1")
	// rot1 (normal) -> current ilk=rot
	rot1 := g3Rot(st, []*g3Key{k1}, "1", nil, "1")
	rot1["p"] = st.LastDigest
	rot1["s"] = "1"
	d, _ := SAIDCompute(rot1)
	rot1["d"] = d
	raw := canonicalJSON(rot1)
	ev, valid := g3Verify(t, rot1, []Signature{k1.sign(raw, 0)})
	st2, err := store.ApplyRotation(ev, valid)
	if err != nil {
		t.Fatalf("rot1: %v", err)
	}
	// recovery attempt: same-sn rot (current ilk=rot) -> REJECT
	kx := g3NewKey()
	rotX := g3Rot(st2, []*g3Key{kx}, "1", nil, "1")
	rotX["p"] = st.LastDigest
	rotX["s"] = "1"
	d2, _ := SAIDCompute(rotX)
	rotX["d"] = d2
	raw2 := canonicalJSON(rotX)
	ev2, valid2 := g3Verify(t, rotX, []Signature{kx.sign(raw2, 0)})
	_, err = store.ApplyRecoveryRotation(ev2, valid2)
	if !isErr[*ErrIllegalRecovery](err) {
		t.Fatalf("N1: current ilk=rot must reject recovery, got %v", err)
	}
}

// --- N2: recovery.sn <= lastEst.sn = REJECT ---------------------------------

func TestG5_N2_StaleRecoveryReject(t *testing.T) {
	k0 := g3NewKey()
	k1 := g3NewKey()
	store, st, _ := g3StoreNew(t, []*g3Key{k0}, "1", []*g3Key{k1}, "1")
	// rot1 (est) -> current ilk=rot
	rot1 := g3Rot(st, []*g3Key{k1}, "1", nil, "1")
	rot1["p"] = st.LastDigest
	rot1["s"] = "1"
	d, _ := SAIDCompute(rot1)
	rot1["d"] = d
	raw := canonicalJSON(rot1)
	ev, valid := g3Verify(t, rot1, []Signature{k1.sign(raw, 0)})
	st2, err := store.ApplyRotation(ev, valid)
	if err != nil {
		t.Fatalf("rot1: %v", err)
	}
	// ixn2 -> current ilk=ixn, lastEst.sn=1
	st3 := g5ApplyIxn(t, store, st2, k1, 2)
	// recovery rot at sn=1 (<= lastEst.sn=1) -> REJECT
	kx := g3NewKey()
	rotX := g3Rot(st3, []*g3Key{kx}, "1", nil, "1")
	rotX["p"] = st.LastDigest
	rotX["s"] = "1"
	d3, _ := SAIDCompute(rotX)
	rotX["d"] = d3
	raw3 := canonicalJSON(rotX)
	ev3, valid3 := g3Verify(t, rotX, []Signature{kx.sign(raw3, 0)})
	_, err = store.ApplyRecoveryRotation(ev3, valid3)
	if !isErr[*ErrIllegalRecovery](err) {
		t.Fatalf("N2: stale recovery (sn<=lastEst) must reject, got %v", err)
	}
}

// --- N3: recovery.p != digest(sn-1) = REJECT --------------------------------

func TestG5_N3_WrongPriorReject(t *testing.T) {
	store, k0, k1 := g5StoreWithIxn(t)
	st := store.Get(k0.qb64)
	rotm := g3Rot(st, []*g3Key{k1}, "1", nil, "1")
	rotm["p"] = "E" + string(make([]byte, 43)) // wrong prior
	rotm["s"] = "2"
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	raw := canonicalJSON(rotm)
	ev, valid := g3Verify(t, rotm, []Signature{k1.sign(raw, 0)})
	_, err := store.ApplyRecoveryRotation(ev, valid)
	if !isErr[*ErrRecoveryPriorMismatch](err) {
		t.Fatalf("N3: wrong prior must reject, got %v", err)
	}
}

// --- N4: recovery key violates current next commitment = REJECT -------------

func TestG5_N4_UncommittedKeyReject(t *testing.T) {
	store, k0, _ := g5StoreWithIxn(t)
	st := store.Get(k0.qb64)
	kx := g3NewKey() // NOT pre-committed
	rotm, raw := g5RecoveryRot(t, store, st, kx, 2)
	ev, valid := g3Verify(t, rotm, []Signature{kx.sign(raw, 0)})
	_, err := store.ApplyRecoveryRotation(ev, valid)
	if !isErr[*ErrNextCommitment](err) {
		t.Fatalf("N4: uncommitted recovery key must reject, got %v", err)
	}
}

// --- N5: invalid recovery leaves history+slot+fn+state unchanged ------------

func TestG5_N5_Atomicity(t *testing.T) {
	store, k0, _ := g5StoreWithIxn(t)
	st := store.Get(k0.qb64)
	// snapshot
	chainBefore := len(store.Chain(st.AID))
	slot2Before := len(store.SlotVersions(st.AID, 2))
	fnBefore := store.FirstSeen(st.LastDigest)
	stateBefore := CloneState(store.Get(st.AID))

	// invalid recovery (wrong prior)
	kx := g3NewKey()
	rotm := g3Rot(st, []*g3Key{kx}, "1", nil, "1")
	rotm["p"] = "E" + string(make([]byte, 43))
	rotm["s"] = "2"
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	raw := canonicalJSON(rotm)
	ev, valid := g3Verify(t, rotm, []Signature{kx.sign(raw, 0)})
	if _, err := store.ApplyRecoveryRotation(ev, valid); err == nil {
		t.Fatalf("invalid recovery must fail")
	}

	// all unchanged
	if len(store.Chain(st.AID)) != chainBefore {
		t.Fatalf("N5: chain changed")
	}
	if len(store.SlotVersions(st.AID, 2)) != slot2Before {
		t.Fatalf("N5: slot2 changed")
	}
	if store.FirstSeen(st.LastDigest) != fnBefore {
		t.Fatalf("N5: fn changed")
	}
	after := store.Get(st.AID)
	if after.Seq != stateBefore.Seq || after.LastDigest != stateBefore.LastDigest {
		t.Fatalf("N5: state changed")
	}
}

// --- N6: exact replay of accepted recovery = idempotent ---------------------

func TestG5_N6_ExactReplayIdempotent(t *testing.T) {
	store, k0, k1 := g5StoreWithIxn(t)
	st := store.Get(k0.qb64)
	rotm, raw := g5RecoveryRot(t, store, st, k1, 2)
	ev, valid := g3Verify(t, rotm, []Signature{k1.sign(raw, 0)})
	st2, err := store.ApplyRecoveryRotation(ev, valid)
	if err != nil {
		t.Fatalf("first recovery: %v", err)
	}
	// replay
	st3, err := store.ApplyRecoveryRotation(ev, valid)
	if err != nil {
		t.Fatalf("N6: replay must be idempotent: %v", err)
	}
	if st2 != st3 {
		t.Fatalf("N6: replay returned different state")
	}
	if len(store.SlotVersions(st.AID, 2)) != 2 {
		t.Fatalf("N6: replay must not duplicate slot version")
	}
}

// --- N7: same recovery slot, different illegal rot after current became rot ---

func TestG5_N7_IllegalRotAfterRecoveryReject(t *testing.T) {
	store, k0, k1 := g5StoreWithIxn(t)
	st := store.Get(k0.qb64)
	// recovery to k1
	rotm, raw := g5RecoveryRot(t, store, st, k1, 2)
	ev, valid := g3Verify(t, rotm, []Signature{k1.sign(raw, 0)})
	st2, err := store.ApplyRecoveryRotation(ev, valid)
	if err != nil {
		t.Fatalf("recovery: %v", err)
	}
	// now current ilk=rot at sn=2; illegal same-sn rot -> REJECT
	kx := g3NewKey()
	rotX := g3Rot(st2, []*g3Key{kx}, "1", nil, "1")
	rotX["p"] = store.SlotLast(st.AID, 1)
	rotX["s"] = "2"
	d2, _ := SAIDCompute(rotX)
	rotX["d"] = d2
	raw2 := canonicalJSON(rotX)
	ev2, valid2 := g3Verify(t, rotX, []Signature{kx.sign(raw2, 0)})
	_, err = store.ApplyRecoveryRotation(ev2, valid2)
	if !isErr[*ErrIllegalRecovery](err) {
		t.Fatalf("N7: illegal rot after recovery must reject, got %v", err)
	}
}

// --- helpers -----------------------------------------------------------------

func itoa(i int64) string {
	switch i {
	case 0:
		return "0"
	case 1:
		return "1"
	case 2:
		return "2"
	case 3:
		return "3"
	default:
		return "?"
	}
}
