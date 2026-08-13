package keri

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// --- helpers -------------------------------------------------------------

func mustFixture(t *testing.T) *fixtureEvent {
	t.Helper()
	path := "../../../../services/keri-verifier/tests/control_event_fixture.json"
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var f fixtureEvent
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	return &f
}

func fixtureSigToWire(sigs []struct {
	Raw   string `json:"raw"`
	Index int    `json:"index"`
}) []Signature {
	out := make([]Signature, 0, len(sigs))
	for _, s := range sigs {
		raw, _ := hex.DecodeString(s.Raw)
		out = append(out, Signature{Raw: raw, Index: s.Index})
	}
	return out
}

func fixtureRaw(t *testing.T, ev map[string]interface{}) []byte {
	t.Helper()
	return canonicalJSON(ev)
}

// --- P1: valid ICP --------------------------------------------------------

func TestG2_P1_ValidICP(t *testing.T) {
	f := mustFixture(t)
	raw := fixtureRaw(t, f.Inception.Event)
	sigs := fixtureSigToWire(f.Inception.Signatures)
	res, err := VerifyEvent(raw, sigs)
	if err != nil {
		t.Fatalf("VerifyEvent(valid icp) failed: %v", err)
	}
	if res.Event.Ilk != IlkInception || res.Event.Seq != 0 {
		t.Fatalf("unexpected event ilk/seq: %s/%d", res.Event.Ilk, res.Event.Seq)
	}
	if len(res.ValidIndices) != 1 {
		t.Fatalf("expected 1 valid signature, got %d", len(res.ValidIndices))
	}
}

// --- P2: valid ROT --------------------------------------------------------

func TestG2_P2_ValidROT(t *testing.T) {
	f := mustFixture(t)
	raw := fixtureRaw(t, f.Rotation.Event)
	sigs := fixtureSigToWire(f.Rotation.Signatures)
	res, err := VerifyEvent(raw, sigs)
	if err != nil {
		t.Fatalf("VerifyEvent(valid rot) failed: %v", err)
	}
	if res.Event.Ilk != IlkRotation || res.Event.Seq != 1 {
		t.Fatalf("unexpected event ilk/seq: %s/%d", res.Event.Ilk, res.Event.Seq)
	}
	if res.Event.Prior != f.Rotation.Event["p"] {
		t.Fatalf("rot prior not parsed: %s", res.Event.Prior)
	}
}

// --- N1: malformed JSON ---------------------------------------------------

func TestG2_N1_MalformedJSON(t *testing.T) {
	_, err := VerifyEvent([]byte("{not json"), nil)
	if !isErr[*ErrMalformedEvent](err) {
		t.Fatalf("expected ErrMalformedEvent, got %v", err)
	}
}

// --- N2: missing d --------------------------------------------------------

func TestG2_N2_MissingD(t *testing.T) {
	f := mustFixture(t)
	ev := cloneEvent(f.Inception.Event)
	delete(ev, "d")
	_, err := VerifyEvent(canonicalJSON(ev), nil)
	if !isErr[*ErrMalformedEvent](err) {
		t.Fatalf("expected ErrMalformedEvent, got %v", err)
	}
}

// --- N3: invalid d code ---------------------------------------------------

func TestG2_N3_InvalidDCode(t *testing.T) {
	f := mustFixture(t)
	ev := cloneEvent(f.Inception.Event)
	d0, _ := ev["d"].(string)
	ev["d"] = "Z" + d0[1:]
	_, err := VerifyEvent(canonicalJSON(ev), nil)
	if !isErr[*ErrMalformedEvent](err) {
		t.Fatalf("expected ErrMalformedEvent, got %v", err)
	}
}

// --- N4: SAID mismatch ----------------------------------------------------

func TestG2_N4_SAIDMismatch(t *testing.T) {
	f := mustFixture(t)
	ev := cloneEvent(f.Inception.Event)
	d0, _ := ev["d"].(string)
	ev["d"] = "E" + string(make([]byte, 43)) // wrong digest value
	_ = d0
	_, err := VerifyEvent(canonicalJSON(ev), nil)
	if !isErr[*ErrInvalidSAID](err) {
		t.Fatalf("expected ErrInvalidSAID, got %v", err)
	}
}

// --- N5: payload tamper ---------------------------------------------------

func TestG2_N5_PayloadTamper(t *testing.T) {
	f := mustFixture(t)
	ev := cloneEvent(f.Inception.Event)
	keys := ev["k"].([]interface{})
	k0 := keys[0].(string)
	flipped := string([]byte{'A'}) + k0[1:]
	keys[0] = flipped
	raw := canonicalJSON(ev)
	sigs := fixtureSigToWire(f.Inception.Signatures)
	_, err := VerifyEvent(raw, sigs)
	if !isErr[*ErrInvalidSAID](err) {
		t.Fatalf("payload tamper should fail SAID, got %v", err)
	}
}

func TestG2_N6_MalformedV(t *testing.T) {
	f := mustFixture(t)
	ev := cloneEvent(f.Inception.Event)
	ev["v"] = "NOTKERI"
	_, err := VerifyEvent(canonicalJSON(ev), nil)
	if !isErr[*ErrMalformedEvent](err) {
		t.Fatalf("expected ErrMalformedEvent, got %v", err)
	}
}

// --- N7: unsupported ilk --------------------------------------------------

func TestG2_N7_UnsupportedIlk(t *testing.T) {
	f := mustFixture(t)
	ev := cloneEvent(f.Inception.Event)
	ev["t"] = "dip" // delegated inception — outside profile
	_, err := VerifyEvent(canonicalJSON(ev), nil)
	if !isErr[*ErrUnsupportedIlk](err) {
		t.Fatalf("expected ErrUnsupportedIlk, got %v", err)
	}
}

// --- N8: malformed s ------------------------------------------------------

func TestG2_N8_MalformedS(t *testing.T) {
	f := mustFixture(t)
	ev := cloneEvent(f.Inception.Event)
	ev["s"] = "abc"
	_, err := VerifyEvent(canonicalJSON(ev), nil)
	if !isErr[*ErrMalformedEvent](err) {
		t.Fatalf("expected ErrMalformedEvent, got %v", err)
	}
}

// --- N9: malformed signature (bad raw length) -----------------------------

func TestG2_N9_MalformedSig(t *testing.T) {
	f := mustFixture(t)
	raw := fixtureRaw(t, f.Inception.Event)
	// use the wire parser entry (which enforces 64-byte raw) on a short sig
	_, err := ParseSignatureWire("00ff", 0)
	if !isErr[*ErrMalformedSignature](err) {
		t.Fatalf("expected ErrMalformedSignature, got %v", err)
	}
	sigs := []Signature{{Raw: []byte("short"), Index: 0}}
	_, err = VerifyEvent(raw, sigs)
	if err == nil {
		t.Fatalf("short raw signature must not verify")
	}
}

// --- N10: unsupported signature derivation --------------------------------

// Wire form has no derivation code (raw+index only); N10 is covered by
// malformed raw length and by the G1 CESR dispatch tests for qb64 forms.

// --- N11: signature bit flip ----------------------------------------------

func TestG2_N11_SignatureBitFlip(t *testing.T) {
	f := mustFixture(t)
	raw := fixtureRaw(t, f.Inception.Event)
	sigs := fixtureSigToWire(f.Inception.Signatures)
	sigs[0].Raw[0] ^= 0x01 // flip one bit
	_, err := VerifyEvent(raw, sigs)
	if !isErr[*ErrInvalidSignature](err) {
		t.Fatalf("expected ErrInvalidSignature, got %v", err)
	}
}

// --- N12: signature index out of range ------------------------------------

func TestG2_N12_IndexOOB(t *testing.T) {
	f := mustFixture(t)
	raw := fixtureRaw(t, f.Inception.Event)
	sigs := fixtureSigToWire(f.Inception.Signatures)
	sigs[0].Index = 5
	_, err := VerifyEvent(raw, sigs)
	if !isErr[*ErrSignatureIndex](err) {
		t.Fatalf("expected ErrSignatureIndex, got %v", err)
	}
}

// --- N13: duplicate index does not satisfy kt=2 ----------------------------

func TestG2_N13_DuplicateIndex(t *testing.T) {
	// Build a 2-key icp with kt=2, sign with key0 twice, verify reject.
	pub1, priv1, _ := ed25519.GenerateKey(rand.Reader)
	pub2, priv2, _ := ed25519.GenerateKey(rand.Reader)
	k1 := "B" + cesrKeyEncode(pub1)
	k2 := "B" + cesrKeyEncode(pub2)
	ev := map[string]interface{}{
		"v": "KERI10JSON0000fd_", "t": "icp",
		"d": "E" + string(make([]byte, 43)), "i": k1, "s": "0", "kt": "2",
		"k": []interface{}{k1, k2}, "nt": "0", "n": []interface{}{},
		"bt": "0", "b": []interface{}{}, "c": []interface{}{}, "a": []interface{}{},
	}
	// compute SAID over dummied form (d must be 44-char placeholder)
	d, err := SAIDCompute(ev)
	if err != nil {
		t.Fatalf("SAIDCompute: %v", err)
	}
	ev["d"] = d
	raw := canonicalJSON(ev)
	// sign with key1 (index 0) twice
	sig := ed25519.Sign(priv1, raw)
	sigs := []Signature{{Raw: sig, Index: 0}, {Raw: sig, Index: 0}}
	_, err = VerifyEvent(raw, sigs)
	if !isErr[*ErrThresholdUnsatisfied](err) {
		t.Fatalf("duplicate index must not satisfy kt=2: got %v", err)
	}
	// two distinct keys satisfy
	pub2raw := ed25519.Sign(priv2, raw)
	sigs2 := []Signature{{Raw: sig, Index: 0}, {Raw: pub2raw, Index: 1}}
	if _, err = VerifyEvent(raw, sigs2); err != nil {
		t.Fatalf("two distinct keys should satisfy kt=2: %v", err)
	}
}

// --- N14: insufficient threshold ------------------------------------------

func TestG2_N14_InsufficientThreshold(t *testing.T) {
	f := mustFixture(t)
	raw := fixtureRaw(t, f.Inception.Event)
	// kt=1 with zero signatures
	_, err := VerifyEvent(raw, nil)
	if !isErr[*ErrThresholdUnsatisfied](err) {
		t.Fatalf("expected ErrThresholdUnsatisfied, got %v", err)
	}
}

// --- N15: wrong key -------------------------------------------------------

func TestG2_N15_WrongKey(t *testing.T) {
	f := mustFixture(t)
	raw := fixtureRaw(t, f.Inception.Event)
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	badSig := ed25519.Sign(priv, raw)
	sigs := []Signature{{Raw: badSig, Index: 0}}
	_, err := VerifyEvent(raw, sigs)
	if !isErr[*ErrInvalidSignature](err) {
		t.Fatalf("expected ErrInvalidSignature, got %v", err)
	}
}

// --- N16: valid signature over different event bytes ----------------------

func TestG2_N16_SignatureOverDifferentBytes(t *testing.T) {
	f := mustFixture(t)
	// same semantic event, different serialization bytes (pretty-printed with
	// spaces) — signature was over the compact bytes, so verification must fail.
	pretty, err := json.MarshalIndent(f.Inception.Event, "", "  ")
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	// pretty bytes differ from compact bytes
	compact := fixtureRaw(t, f.Inception.Event)
	if string(pretty) == string(compact) {
		t.Fatal("test precondition: pretty bytes must differ from compact")
	}
	sigs := fixtureSigToWire(f.Inception.Signatures)
	_, err = VerifyEvent(pretty, sigs)
	if err == nil {
		t.Fatal("signature over different event bytes must not verify (message bytes changed)")
	}
}

// --- threshold edge cases ---------------------------------------------------

func TestG2_ThresholdEdges(t *testing.T) {
	if err := ValidateThresholdString("0"); !isErr[*ErrUnsupportedThreshold](err) {
		t.Fatalf("threshold 0 must fail closed, got %v", err)
	}
	if err := ValidateThresholdString(""); !isErr[*ErrUnsupportedThreshold](err) {
		t.Fatalf("empty threshold must fail closed, got %v", err)
	}
	if err := ValidateThresholdString("1/2"); !isErr[*ErrUnsupportedThreshold](err) {
		t.Fatalf("weighted threshold must fail closed, got %v", err)
	}
	if err := ValidateThresholdString("2"); err != nil {
		t.Fatalf("threshold 2 should parse: %v", err)
	}
}

// --- helpers ---------------------------------------------------------------

// cesrKeyEncode encodes a 32-byte Ed25519 public key in CESR mid-padded form
// (the 43-char body after the code char): b64url(0x00||raw)[1:].
func cesrKeyEncode(raw []byte) string {
	pre := make([]byte, 0, 33)
	pre = append(pre, 0x00)
	pre = append(pre, raw...)
	return qb64Encode(pre)[1:]
}

func isErr[T error](err error) bool {
	_, ok := err.(T)
	return ok
}

func cloneEvent(ev map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(ev))
	for k, v := range ev {
		out[k] = v
	}
	return out
}
