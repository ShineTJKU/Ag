package keri

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

// G3 tests: KELStore + ApplyInception + ApplyRotation + replay/fork +
// next-commitment + ntholder + atomicity.
//
// The events here are constructed in Go and cross-checked against keripy in
// TestG3_KeripyStateDifferential (G3-G). Signatures use the same wire form
// as G2 ({"raw": hex, "index": int}).

// --- helpers ---------------------------------------------------------------

// g3Key wraps an ed25519 keypair with its KERI qb64 (code B) representation.
type g3Key struct {
	pub  ed25519.PublicKey
	priv ed25519.PrivateKey
	qb64 string
}

func g3NewKey() *g3Key {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	return &g3Key{pub: pub, priv: priv, qb64: "B" + cesrKeyEncode(pub)}
}

func (k *g3Key) sign(raw []byte, index int) Signature {
	return Signature{Raw: ed25519.Sign(k.priv, raw), Index: index}
}

// g3Event is a KERI event dict being built for tests.
func g3Icp(keys []*g3Key, kt string, nextKeys []*g3Key, nt string) map[string]interface{} {
	kArr := make([]interface{}, len(keys))
	for i, k := range keys {
		kArr[i] = k.qb64
	}
	ev := map[string]interface{}{
		"v": "KERI10JSON0000fd_", "t": "icp",
		"d": "E" + string(make([]byte, 43)), "i": keys[0].qb64, "s": "0", "kt": kt,
		"k": kArr, "nt": nt, "n": []interface{}{},
		"bt": "0", "b": []interface{}{}, "c": []interface{}{}, "a": []interface{}{},
	}
	// pre-commit next keys
	nArr := make([]interface{}, 0, len(nextKeys))
	for _, nk := range nextKeys {
		d, _ := DigestFromBytes([]byte(nk.qb64))
		nArr = append(nArr, d)
	}
	ev["n"] = nArr
	d, _ := SAIDCompute(ev)
	ev["d"] = d
	return ev
}

func g3Rot(prior *KELState, keys []*g3Key, kt string, nextKeys []*g3Key, nt string) map[string]interface{} {
	kArr := make([]interface{}, len(keys))
	for i, k := range keys {
		kArr[i] = k.qb64
	}
	ev := map[string]interface{}{
		"v": "KERI10JSON000132_", "t": "rot",
		"d": "E" + string(make([]byte, 43)), "i": prior.AID, "s": "1", "p": prior.LastDigest,
		"kt": kt, "k": kArr, "nt": nt, "n": []interface{}{},
		"bt": "0", "b": []interface{}{}, "c": []interface{}{}, "a": []interface{}{},
	}
	nArr := make([]interface{}, 0, len(nextKeys))
	for _, nk := range nextKeys {
		d, _ := DigestFromBytes([]byte(nk.qb64))
		nArr = append(nArr, d)
	}
	ev["n"] = nArr
	d, _ := SAIDCompute(ev)
	ev["d"] = d
	return ev
}

// g3Verify runs G2 VerifyEvent + ParseEvent to get an *Event and valid indices.
func g3Verify(t *testing.T, ev map[string]interface{}, sigs []Signature) (*Event, []int) {
	t.Helper()
	raw := canonicalJSON(ev)
	res, err := VerifyEvent(raw, sigs)
	if err != nil {
		t.Fatalf("G2 VerifyEvent failed: %v", err)
	}
	return res.Event, res.ValidIndices
}

// g3StoreNew builds a store with an applied inception.
func g3StoreNew(t *testing.T, icpKeys []*g3Key, kt string, nextKeys []*g3Key, nt string) (*KELStore, *KELState, []*g3Key) {
	t.Helper()
	evm := g3Icp(icpKeys, kt, nextKeys, nt)
	raw := canonicalJSON(evm)
	sigs := make([]Signature, len(icpKeys))
	for i, k := range icpKeys {
		sigs[i] = k.sign(raw, i)
	}
	ev, _ := g3Verify(t, evm, sigs)
	store := NewKELStore()
	st, err := store.ApplyInception(ev)
	if err != nil {
		t.Fatalf("ApplyInception failed: %v", err)
	}
	return store, st, icpKeys
}

// --- G3-B: ApplyInception ---------------------------------------------------

func TestG3_ApplyInception_CreatesState(t *testing.T) {
	k0 := g3NewKey()
	k1 := g3NewKey()
	store, st, _ := g3StoreNew(t, []*g3Key{k0}, "1", []*g3Key{k1}, "1")
	if st.AID != k0.qb64 || st.Seq != 0 || st.Status != StatusActive {
		t.Fatalf("bad inception state: %+v", st)
	}
	if len(st.Keys) != 1 || st.Keys[0] != k0.qb64 {
		t.Fatalf("bad keys: %v", st.Keys)
	}
	if len(st.Next) != 1 || st.Next[0].QB64 != mustDigest(k1.qb64) {
		t.Fatalf("bad next commitment: %+v", st.Next)
	}
	if store.Get(k0.qb64) != st {
		t.Fatalf("store lookup failed")
	}
}

func mustDigest(qb64 string) string {
	d, _ := DigestFromBytes([]byte(qb64))
	return d
}

// --- G3-C: exact replay / duplicate inception / fork -------------------------

func TestG3_ExactReplay_Idempotent(t *testing.T) {
	k0 := g3NewKey()
	k1 := g3NewKey()
	evm := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1}, "1")
	raw := canonicalJSON(evm)
	sigs := []Signature{k0.sign(raw, 0)}
	ev, _ := g3Verify(t, evm, sigs)
	store := NewKELStore()
	st1, err := store.ApplyInception(ev)
	if err != nil {
		t.Fatalf("first inception: %v", err)
	}
	st2, err := store.ApplyInception(ev) // exact replay
	if err != nil {
		t.Fatalf("exact replay should be idempotent: %v", err)
	}
	if st1 != st2 {
		t.Fatalf("replay returned different state")
	}
}

func TestG3_ConflictingInception_Fork(t *testing.T) {
	k0 := g3NewKey()
	k1 := g3NewKey()
	k1b := g3NewKey()
	evA := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1}, "1")
	rawA := canonicalJSON(evA)
	store := NewKELStore()
	ev, _ := g3Verify(t, evA, []Signature{k0.sign(rawA, 0)})
	if _, err := store.ApplyInception(ev); err != nil {
		t.Fatalf("first inception: %v", err)
	}
	// conflicting inception: same AID, different digest
	evB := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1b}, "1")
	rawB := canonicalJSON(evB)
	evBp, _ := g3Verify(t, evB, []Signature{k0.sign(rawB, 0)})
	_, err := store.ApplyInception(evBp)
	if !isErr[*ErrFork](err) {
		t.Fatalf("conflicting inception must fork, got %v", err)
	}
}

// --- G3-E: ApplyRotation (corrected semantics) -------------------------------

// TestG3_Rotation_NewKeySigned_Accepted: 1-key pre-rotation, rot signed by NEW key.
func TestG3_Rotation_NewKeySigned_Accepted(t *testing.T) {
	k0 := g3NewKey()
	k1 := g3NewKey()
	store, st, _ := g3StoreNew(t, []*g3Key{k0}, "1", []*g3Key{k1}, "1")

	rotm := g3Rot(st, []*g3Key{k1}, "1", nil, "1")
	raw := canonicalJSON(rotm)
	sigs := []Signature{k1.sign(raw, 0)} // NEW key signs
	ev, valid := g3Verify(t, rotm, sigs)
	st2, err := store.ApplyRotation(ev, valid)
	if err != nil {
		t.Fatalf("rotation signed by new key should be accepted: %v", err)
	}
	if st2.Seq != 1 || st2.Keys[0] != k1.qb64 {
		t.Fatalf("bad rotated state: %+v", st2)
	}
}

// TestG3_Rotation_OldKeySigned_Rejected: rot signed by OLD key must fail G2
// (old key no longer current — G2 verifies against rot.k).
func TestG3_Rotation_OldKeySigned_Rejected(t *testing.T) {
	k0 := g3NewKey()
	k1 := g3NewKey()
	_, st, _ := g3StoreNew(t, []*g3Key{k0}, "1", []*g3Key{k1}, "1")

	rotm := g3Rot(st, []*g3Key{k1}, "1", nil, "1")
	raw := canonicalJSON(rotm)
	sigs := []Signature{k0.sign(raw, 0)} // OLD key signs -> rot.k=[k1], invalid
	_, err := VerifyEvent(raw, sigs)
	if !isErr[*ErrInvalidSignature](err) && !isErr[*ErrThresholdUnsatisfied](err) {
		t.Fatalf("old-key signature must fail G2 verification, got %v", err)
	}
}

// TestG3_Rotation_UncommittedKey_Rejected: rot to a key NOT in prior n.
func TestG3_Rotation_UncommittedKey_Rejected(t *testing.T) {
	k0 := g3NewKey()
	k1 := g3NewKey()
	kx := g3NewKey()
	store, st, _ := g3StoreNew(t, []*g3Key{k0}, "1", []*g3Key{k1}, "1")

	rotm := g3Rot(st, []*g3Key{kx}, "1", nil, "1") // kx not pre-committed
	raw := canonicalJSON(rotm)
	sigs := []Signature{kx.sign(raw, 0)}
	ev, valid := g3Verify(t, rotm, sigs)
	_, err := store.ApplyRotation(ev, valid)
	if !isErr[*ErrNextCommitment](err) {
		t.Fatalf("uncommitted key rotation must fail next-commitment, got %v", err)
	}
}

// --- G3-F hard gates: 2-key nt=2 (protect against kel_engine concat bug) -----

func g3TwoKeySetup(t *testing.T) (*KELStore, *KELState, *g3Key, *g3Key, *g3Key, *g3Key) {
	t.Helper()
	kA := g3NewKey()
	kB := g3NewKey()
	kC := g3NewKey()
	kD := g3NewKey()
	store, st, _ := g3StoreNew(t, []*g3Key{kA, kB}, "2", []*g3Key{kC, kD}, "2")
	return store, st, kA, kB, kC, kD
}

func g3TwoKeyRot(t *testing.T, st *KELState, rotKeys []*g3Key, kt string) (map[string]interface{}, []byte) {
	t.Helper()
	rotm := g3Rot(st, rotKeys, kt, nil, "1")
	raw := canonicalJSON(rotm)
	return rotm, raw
}

// HG-A: prior n=[d(kC),d(kD)] nt=2; rotation k=[kC,kD] kt=2 signed idx0+idx1 → ACCEPT.
func TestG3_HG_2KeyNt2_FullExpose_Accept(t *testing.T) {
	store, st, _, _, kC, kD := g3TwoKeySetup(t)
	rotm, raw := g3TwoKeyRot(t, st, []*g3Key{kC, kD}, "2")
	sigs := []Signature{kC.sign(raw, 0), kD.sign(raw, 1)}
	ev, valid := g3Verify(t, rotm, sigs)
	st2, err := store.ApplyRotation(ev, valid)
	if err != nil {
		t.Fatalf("full expose nt=2 must ACCEPT: %v", err)
	}
	if st2.Seq != 1 || len(st2.Keys) != 2 {
		t.Fatalf("bad state: %+v", st2)
	}
}

// HG-B: only idx0 exposed → REJECT (prior nt=2 unmet).
func TestG3_HG_2KeyNt2_OnlyIdx0_Reject(t *testing.T) {
	store, st, _, _, kC, kD := g3TwoKeySetup(t)
	rotm, raw := g3TwoKeyRot(t, st, []*g3Key{kC, kD}, "2")
	_ = rotm
	sigs := []Signature{kC.sign(raw, 0)} // only idx0
	// G2 threshold kt=2 requires 2 sigs → VerifyEvent fails at G2 already
	_, err := VerifyEvent(raw, sigs)
	if !isErr[*ErrThresholdUnsatisfied](err) {
		t.Fatalf("only one signature must fail kt=2 at G2, got %v", err)
	}
	// also test at rotation layer with both sigs but wrong key on idx1
	kx := g3NewKey()
	rotm2, raw2 := g3TwoKeyRot(t, st, []*g3Key{kC, kx}, "2")
	_ = rotm2
	sigs2 := []Signature{kC.sign(raw2, 0), kx.sign(raw2, 1)}
	ev2, valid2 := g3Verify(t, rotm2, sigs2)
	_, err = store.ApplyRotation(ev2, valid2)
	if !isErr[*ErrNextCommitment](err) {
		t.Fatalf("uncommitted slot-1 key must fail next-commitment, got %v", err)
	}
}

// HG-C: idx0 duplicated twice → REJECT (duplicate index cannot satisfy nt=2).
func TestG3_HG_2KeyNt2_DuplicateIdx0_Reject(t *testing.T) {
	store, st, _, _, kC, kD := g3TwoKeySetup(t)
	_ = store
	rotm, raw := g3TwoKeyRot(t, st, []*g3Key{kC, kD}, "2")
	_ = rotm
	sigC := kC.sign(raw, 0)
	sigs := []Signature{sigC, sigC} // duplicate idx0
	_, err := VerifyEvent(raw, sigs)
	if !isErr[*ErrThresholdUnsatisfied](err) {
		t.Fatalf("duplicate index must not satisfy kt=2 at G2, got %v", err)
	}
}

// HG-D: k1 + uncommitted kX → REJECT.
func TestG3_HG_2KeyNt2_UncommittedSlot_Reject(t *testing.T) {
	store, st, _, _, kC, _ := g3TwoKeySetup(t)
	kx := g3NewKey()
	rotm, raw := g3TwoKeyRot(t, st, []*g3Key{kC, kx}, "2")
	sigs := []Signature{kC.sign(raw, 0), kx.sign(raw, 1)}
	ev, valid := g3Verify(t, rotm, sigs)
	_, err := store.ApplyRotation(ev, valid)
	if !isErr[*ErrNextCommitment](err) {
		t.Fatalf("k1 + uncommitted kX must REJECT, got %v", err)
	}
}

// --- G3-F atomicity: failed rotation must not modify state --------------------

func TestG3_Atomicity_FailedRotationLeavesState(t *testing.T) {
	store, st, _, _, kC, kD := g3TwoKeySetup(t)
	// attempt a bad rotation (wrong prior digest)
	rotm := g3Rot(st, []*g3Key{kC, kD}, "2", nil, "1")
	rotm["p"] = "E" + string(make([]byte, 43)) // wrong prior
	raw := canonicalJSON(rotm)
	// recompute SAID for the tampered event
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	raw = canonicalJSON(rotm)
	sigs := []Signature{kC.sign(raw, 0), kD.sign(raw, 1)}
	ev, valid := g3Verify(t, rotm, sigs)
	_, err := store.ApplyRotation(ev, valid)
	if !isErr[*ErrPriorDigestMismatch](err) {
		t.Fatalf("wrong prior must fail, got %v", err)
	}
	// state must be unchanged
	after := store.Get(st.AID)
	if after.Seq != 0 || after.LastDigest != st.LastDigest {
		t.Fatalf("state changed after failed transition: %+v", after)
	}
	// no seq-1 digest recorded
	if store.EventDigestAt(st.AID, 1) != "" {
		t.Fatalf("seq-1 recorded after failed transition")
	}
}

// --- G3-G differential lives in g3_differential_test.go --------------------
