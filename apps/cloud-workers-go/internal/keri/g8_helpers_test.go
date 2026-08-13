//go:build integration

package keri

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
)

// G8 scenario event builders. All events are built as canonical JSON bytes
// (the exact bytes the signature covers) so the wire format is stable across
// the Python and Go HTTP sides.

// g3IcpRaw builds a 1-key ICP event (k0 current, k1 pre-committed) as canonical
// JSON bytes. Returns the event map too.
func g3IcpRaw(k0, k1 *g3Key) (map[string]interface{}, []byte) {
	evm := g3Icp([]*g3Key{k0}, "1", []*g3Key{k1}, "1")
	return evm, g8FixVersion(canonicalJSON(evm))
}

// g8FixVersion rewrites the KERI version length code (v field) to match the
// ACTUAL serialized byte length, then recomputes the SAID (d) over the fixed
// event. keripy's SerderKERI strictly validates the length code against the
// raw bytes AND the SAID; test builders that hard-code 0xfd/0x12b break for
// other key counts. KERI format: "KERI10JSON" + 6-hex + "_".
func g8FixVersion(raw []byte) []byte {
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return raw
	}
	m["v"] = "KERI10JSON000000_"
	// measure with canonical serialization (same field order as final output)
	withPlaceholder := canonicalJSON(m)
	code := fmt.Sprintf("KERI10JSON%06x_", len(withPlaceholder))
	m["v"] = code
	// recompute SAID over the fixed event (d is a saidive field)
	d, err := SAIDCompute(m)
	if err != nil {
		return raw
	}
	m["d"] = d
	// self-addressing invariant: when `i` is a saidive E-digest (multi-key
	// icp) it must equal the SAID (official keripy: i == d).
	if ilk, _ := m["t"].(string); ilk == "icp" {
		if iv, ok := m["i"].(string); ok && len(iv) == 44 && iv[0] == 'E' {
			m["i"] = d
		}
	}
	return canonicalJSON(m)
}

// g8FixVersionOnMap applies the version fix to an event map and returns raw.
func g8FixVersionOnMap(evm map[string]interface{}) []byte {
	return g8FixVersion(canonicalJSON(evm))
}

// g3IcpRawB builds a 1-key ICP event and returns only the raw bytes.
func g3IcpRawB(k0, k1 *g3Key) []byte {
	_, raw := g3IcpRaw(k0, k1)
	return raw
}

// g3Icp2Raw builds a 2-key ICP event (kA,kB current; kC,kD pre-committed; kt=2 nt=2).
func g3Icp2Raw(kA, kB, kC, kD *g3Key) []byte {
	evm := g3Icp([]*g3Key{kA, kB}, "2", []*g3Key{kC, kD}, "2")
	return g8FixVersion(canonicalJSON(evm))
}

// g3RotRaw builds a rot event for 1-key chain: prior=icpRaw digest, new key k1,
// at seq. Returns event map + raw bytes.
func g3RotRaw(aid string, k0, k1 *g3Key, icpRaw []byte, seq int64) (map[string]interface{}, []byte) {
	prior := &KELState{AID: aid, Seq: seq - 1, LastDigest: digestOfRaw(icpRaw), Keys: []string{k0.qb64}}
	rotm := g3Rot(prior, []*g3Key{k1}, "1", nil, "1")
	rotm["p"] = digestOfRaw(icpRaw)
	rotm["s"] = itoa(seq)
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	return rotm, g8FixVersion(canonicalJSON(rotm))
}

// g3RotRawB is the raw-bytes-only form.
func g3RotRawB(aid string, k1, k2 *g3Key, priorRaw []byte, seq int64) []byte {
	prior := &KELState{AID: aid, Seq: seq - 1, LastDigest: digestOfRaw(priorRaw), Keys: []string{}} // keys not needed for build
	rotm := g3Rot(prior, []*g3Key{k1}, "1", []*g3Key{k2}, "1")
	rotm["p"] = digestOfRaw(priorRaw)
	rotm["s"] = itoa(seq)
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	return g8FixVersion(canonicalJSON(rotm))
}

// g3Rot2Raw builds a 2-key rot (kC,kD new; kt=2).
func g3Rot2Raw(aid string, kC, kD *g3Key, icpRaw []byte, seq int64) []byte {
	prior := &KELState{AID: aid, Seq: seq - 1, LastDigest: digestOfRaw(icpRaw)}
	rotm := g3Rot(prior, []*g3Key{kC, kD}, "2", nil, "1")
	rotm["p"] = digestOfRaw(icpRaw)
	rotm["s"] = itoa(seq)
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	return g8FixVersion(canonicalJSON(rotm))
}

// g3IxnRawB builds an ixn event (no key change) at seq.
func g3IxnRawB(aid string, signer *g3Key, priorRaw []byte, seq int64) []byte {
	evm := map[string]interface{}{
		"v": "KERI10JSON0000b4_", "t": "ixn",
		"d": "E" + string(make([]byte, 43)), "i": aid, "s": itoa(seq), "p": digestOfRaw(priorRaw),
		"a": []interface{}{},
	}
	d, _ := SAIDCompute(evm)
	evm["d"] = d
	return g8FixVersion(canonicalJSON(evm))
}

// g3StateOf returns a minimal prior state for building chained events.
func g3StateOf(k0, k1 *g3Key) *KELState {
	return &KELState{AID: k0.qb64, Seq: 0, LastDigest: "", Keys: []string{k0.qb64}}
}

// g3Receipt builds a witness receipt message (Python _validate_receipts format).
func g3Receipt(w0 *g3Key, aid string, eventRaw []byte) map[string]interface{} {
	sig := w0.sign(eventRaw, 0)
	return map[string]interface{}{
		"witness": w0.qb64,
		"raw":     hexEncode(sig.Raw),
		"index":   0,
		"digest":  digestOfRaw(eventRaw),
	}
}

// digestOfRaw extracts the d (SAID) from raw event JSON.
func digestOfRaw(raw []byte) string {
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return ""
	}
	if d, ok := m["d"].(string); ok {
		return d
	}
	return ""
}

// kDummyX returns kX (used in uncommitted-key scenarios).
func kDummyX(kx *g3Key) *g3Key { return kx }

// ---------------------------------------------------------------------------
// G8 transferable (code-D) key material.
//
// keripy rejects code-B (non-transferable) identifiers with non-empty next
// commitments ("Non-transferable code = B with non-empty nxt"). All G8 HTTP
// scenario events therefore use code-D Ed25519 keys.
// ---------------------------------------------------------------------------

type g8Key struct {
	pub  []byte
	priv []byte
	qb64 string
}

func g8NewKey() *g8Key {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	return &g8Key{pub: pub, priv: priv, qb64: "D" + cesrKeyEncode(pub)}
}

func (k *g8Key) sign(raw []byte, index int) Signature {
	return Signature{Raw: ed25519.Sign(k.priv, raw), Index: index}
}

// g8DigestOfKey computes the pre-committed digest (code-E over qb64 bytes).
func g8DigestOfKey(k *g8Key) string {
	d, _ := DigestFromBytes([]byte(k.qb64))
	return d
}

// g8IcpRaw builds a 1-key ICP (transferable keys) as canonical fixed bytes.
func g8IcpRaw(k0, k1 *g8Key) (map[string]interface{}, []byte) {
	ev := map[string]interface{}{
		"v": "KERI10JSON0000fd_", "t": "icp",
		"d": "E" + string(make([]byte, 43)), "i": k0.qb64, "s": "0", "kt": "1",
		"k": []interface{}{k0.qb64}, "nt": "1", "n": []interface{}{g8DigestOfKey(k1)},
		"bt": "0", "b": []interface{}{}, "c": []interface{}{}, "a": []interface{}{},
	}
	d, _ := SAIDCompute(ev)
	ev["d"] = d
	return ev, g8FixVersion(canonicalJSON(ev))
}

func g8IcpRawB(k0, k1 *g8Key) []byte {
	_, raw := g8IcpRaw(k0, k1)
	return raw
}

// g8KeyDigest returns the digestive (E-prefixed) form of a key for multi-key
// `k` arrays — keripy SerderKERI requires digestive keys when kt > 1
// ("Invalid keys for non-digestive prefix code='D'"). The digestive form is
// the Blake3-256 digest over the key's qb64 bytes (Diger(ser=verfer.qb64b)),
// NOT a CESR encoding of the raw key.
func g8KeyDigest(k *g8Key) string {
	d, _ := DigestFromBytes([]byte(k.qb64))
	return d
}

// g8Icp2Raw builds a 2-key ICP (kt=2 nt=2, transferable).
// Official keripy form (probe): k = [D-verifiers], i == d (self-addressing
// identifier = SAID of the event), nt = "1" default.
func g8Icp2Raw(kA, kB, kC, kD *g8Key) []byte {
	ev := map[string]interface{}{
		"v": "KERI10JSON0000fd_", "t": "icp",
		"d": "E" + string(make([]byte, 43)), "i": "E" + string(make([]byte, 43)), "s": "0", "kt": "2",
		"k": []interface{}{kA.qb64, kB.qb64}, "nt": "1",
		"n":  []interface{}{g8DigestOfKey(kC), g8DigestOfKey(kD)},
		"bt": "0", "b": []interface{}{}, "c": []interface{}{}, "a": []interface{}{},
	}
	d, _ := SAIDCompute(ev)
	ev["d"] = d
	ev["i"] = d // self-addressing identifier == SAID
	d2, _ := SAIDCompute(ev)
	if d2 != d {
		ev["d"] = d2
		ev["i"] = d2
	}
	return g8FixVersion(canonicalJSON(ev))
}

// g8RotRawWithNext builds a 1-key rot that pre-commits k2 (n=[digest(k2)]).
// Used by G9 tests where a later recovery must satisfy prior ndigers.
func g8RotRawWithNext(aid string, k1, k2 *g8Key, priorRaw []byte, seq int64) []byte {
	rotm := map[string]interface{}{
		"v": "KERI10JSON0000fd_", "t": "rot",
		"d": "E" + string(make([]byte, 43)), "i": aid, "s": itoa(seq), "p": digestOfRaw(priorRaw),
		"kt": "1", "k": []interface{}{k1.qb64},
		"nt": "1", "n": []interface{}{g8DigestOfKey(k2)},
		"bt": "0", "br": []interface{}{}, "ba": []interface{}{}, "a": []interface{}{},
	}
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	return g8FixVersion(canonicalJSON(rotm))
}

// g8IxnRawB builds a 1-key ixn event (transferable).
// NOTE: rot events carry NO b/bt/c fields (witness config is an inception-only
// field in KERI; keripy rejects 'b'/'c' on rot as "Unallowed extra field").
// keri eventing.rotate() defaults n=[]/nt=0 (no auto next-commitment).
func g8RotRawB(aid string, k1, k2 *g8Key, priorRaw []byte, seq int64) []byte {
	rotm := map[string]interface{}{
		"v": "KERI10JSON0000fd_", "t": "rot",
		"d": "E" + string(make([]byte, 43)), "i": aid, "s": itoa(seq), "p": digestOfRaw(priorRaw),
		"kt": "1", "k": []interface{}{k1.qb64},
		"nt": "0", "n": []interface{}{},
		"bt": "0", "br": []interface{}{}, "ba": []interface{}{}, "a": []interface{}{},
	}
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	return g8FixVersion(canonicalJSON(rotm))
}

// g8Rot2Raw builds a 2-key rot (kt=2, transferable, D-verifier k). No b/c fields.
func g8Rot2Raw(aid string, kC, kD *g8Key, icpRaw []byte, seq int64) []byte {
	rotm := map[string]interface{}{
		"v": "KERI10JSON0000fd_", "t": "rot",
		"d": "E" + string(make([]byte, 43)), "i": aid, "s": itoa(seq), "p": digestOfRaw(icpRaw),
		"kt": "2", "k": []interface{}{kC.qb64, kD.qb64},
		"nt": "0", "n": []interface{}{},
		"bt": "0", "br": []interface{}{}, "ba": []interface{}{}, "a": []interface{}{},
	}
	d, _ := SAIDCompute(rotm)
	rotm["d"] = d
	return g8FixVersion(canonicalJSON(rotm))
}

// g8IxnRawB builds an ixn event at seq (transferable; no key change).
func g8IxnRawB(aid string, signer *g8Key, priorRaw []byte, seq int64) []byte {
	evm := map[string]interface{}{
		"v": "KERI10JSON0000b4_", "t": "ixn",
		"d": "E" + string(make([]byte, 43)), "i": aid, "s": itoa(seq), "p": digestOfRaw(priorRaw),
		"a": []interface{}{},
	}
	d, _ := SAIDCompute(evm)
	evm["d"] = d
	return g8FixVersion(canonicalJSON(evm))
}

// g8Receipt builds a witness receipt (wire form).
// G4 semantic: the witness signs the EVENT raw bytes (W1, keripy 1.3.6:
// valSigsWigsDel raw=serder.raw). NOTE: legacy Python kel_engine signs the
// rct message instead — that divergence is recorded as a legacy defect, the
// G8-R1 wiring follows G4/keripy.
func g8Receipt(w0 *g8Key, aid string, eventRaw []byte) map[string]interface{} {
	sig := w0.sign(eventRaw, 0)
	return map[string]interface{}{
		"witness": w0.qb64,
		"raw":     hexEncode(sig.Raw),
		"index":   0,
		"digest":  digestOfRaw(eventRaw),
	}
}

// kDummyX8 returns kx (uncommitted-key scenarios).
func kDummyX8(kx *g8Key) *g8Key { return kx }
