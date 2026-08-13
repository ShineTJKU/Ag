package keri

import (
	"encoding/json"
	"os"
	"testing"
)

// fixtureEvent is the shape of services/keri-verifier/tests/control_event_fixture.json
type fixtureEvent struct {
	AID       string `json:"aid"`
	Inception struct {
		Event      map[string]interface{} `json:"event"`
		Signatures []struct {
			Raw   string `json:"raw"`
			Index int    `json:"index"`
		} `json:"signatures"`
	} `json:"inception"`
	Rotation struct {
		Event      map[string]interface{} `json:"event"`
		Signatures []struct {
			Raw   string `json:"raw"`
			Index int    `json:"index"`
		} `json:"signatures"`
	} `json:"rotation"`
}

func loadFixture(t *testing.T) *fixtureEvent {
	t.Helper()
	path := "../../../../services/keri-verifier/tests/control_event_fixture.json"
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read fixture: %v (run tests from apps/cloud-workers-go)", err)
	}
	var f fixtureEvent
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	return &f
}

// canonicalJSON reproduces keri's canonical serialization: json.dumps(event,
// separators=(",",":"), ensure_ascii=False) — compact, no spaces, preserve
// insertion order. Go's encoding/json sorts map keys, so we re-serialize
// field-by-field in keri's required order (same approach as verifier_client.go).
func canonicalJSON(ev map[string]interface{}) []byte {
	order := []string{"v", "t", "d", "i", "s", "p", "kt", "k", "nt", "n",
		"bt", "b", "br", "ba", "c", "a", "f", "dt", "di"}
	out := []byte{'{'}
	first := true
	for _, k := range order {
		v, ok := ev[k]
		if !ok {
			continue
		}
		if !first {
			out = append(out, ',')
		}
		first = false
		kb, _ := json.Marshal(k)
		vb, _ := json.Marshal(v)
		out = append(out, kb...)
		out = append(out, ':')
		out = append(out, vb...)
	}
	out = append(out, '}')
	return out
}

// TestG1_DigestReproducesFixtureSAID verifies that the KERI SAID (code E,
// Blake3-256 over the dummied-d serialization) reproduces the fixture's event.d
// (keripy-generated SAID). This is the G1/G2 primitive correctness gate.
func TestG1_DigestReproducesFixtureSAID(t *testing.T) {
	f := loadFixture(t)
	d, err := SAIDCompute(f.Inception.Event)
	if err != nil {
		t.Fatalf("SAIDCompute: %v", err)
	}
	if d != f.Inception.Event["d"] {
		t.Fatalf("inception SAID mismatch:\n  got  %s\n  want %s", d, f.Inception.Event["d"])
	}
	d2, err := SAIDCompute(f.Rotation.Event)
	if err != nil {
		t.Fatalf("SAIDCompute rot: %v", err)
	}
	if d2 != f.Rotation.Event["d"] {
		t.Fatalf("rotation SAID mismatch:\n  got  %s\n  want %s", d2, f.Rotation.Event["d"])
	}
}

// TestG1_DigestVerifyTamperedRejected verifies a tampered payload fails the
// SAID check (digest no longer matches content).
func TestG1_DigestVerifyTamperedRejected(t *testing.T) {
	f := loadFixture(t)
	ok, err := SAIDVerify(f.Inception.Event)
	if err != nil || !ok {
		t.Fatalf("valid event rejected: ok=%v err=%v", ok, err)
	}
	tampered := make(map[string]interface{}, len(f.Inception.Event))
	for k, v := range f.Inception.Event {
		tampered[k] = v
	}
	keys := tampered["k"].([]interface{})
	k0 := keys[0].(string)
	flipped := string([]byte{'A'}) + k0[1:]
	keys[0] = flipped
	ok, err = SAIDVerify(tampered)
	if err != nil {
		t.Fatalf("tampered SAID: unexpected err %v", err)
	}
	if ok {
		t.Fatal("tampered payload still verifies — SAID check broken")
	}
}

// TestG1_ParseFixtureVerifierKeys verifies fixture controller keys parse as
// code-B Ed25519 verifiers. The AID itself is a code-D identifier (Blake3-256
// self-addressing identifier), NOT an Ed25519 verifier.
func TestG1_ParseFixtureVerifierKeys(t *testing.T) {
	f := loadFixture(t)
	for _, k := range []string{f.Inception.Event["k"].([]interface{})[0].(string), f.Rotation.Event["k"].([]interface{})[0].(string)} {
		vk, err := ParseVerifier(k)
		if err != nil {
			t.Fatalf("ParseVerifier(%s): %v", k, err)
		}
		if vk.QB64 != k {
			t.Fatalf("roundtrip mismatch: %s vs %s", vk.QB64, k)
		}
	}
	// AID may be a code-D self-addressing identifier; when used as controller
	// key it is a valid Ed25519 verifier (D = derived/self-addressing key).
	// Verify it parses and the raw key is a valid 32-byte Ed25519 public key.
	vk, err := ParseVerifier(f.AID)
	if err != nil {
		t.Fatalf("ParseVerifier(aid): %v", err)
	}
	if len(vk.Key) != 32 {
		t.Fatalf("aid verifier key length %d != 32", len(vk.Key))
	}
}

// TestG1_DerivationDispatch covers fail-closed dispatch for unknown codes.
func TestG1_DerivationDispatch(t *testing.T) {
	if c := DerivationCode("A" + string(make([]byte, 87))); c != "A" {
		t.Fatalf("code A dispatch = %q", c)
	}
	if c := DerivationCode("1A" + string(make([]byte, 87))); c != "1A" {
		t.Fatalf("code 1A dispatch = %q", c)
	}
	// unsupported code must fail closed
	_, err := ParseSignature("Z" + string(make([]byte, 87)))
	if !IsUnsupported(err) {
		t.Fatalf("unsupported signature code should fail closed, got %v", err)
	}
}
