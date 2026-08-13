package keri

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// G3-G: keripy state differential — replay golden vectors through the Go
// KELStore/ApplyInception/ApplyRotation and require identical accept/reject
// verdicts + final state (sn/keys) vs keripy 1.3.6 Kever.update().

type g3GoldenVec struct {
	ID         string         `json:"id"`
	Raw        string         `json:"raw"`
	Signatures []g2Sig        `json:"signatures"`
	KeriAccept []interface{}  `json:"keri_accept"`
	State      *g3GoldenState `json:"state"`
}

type g3GoldenState struct {
	SN       int64    `json:"sn"`
	Keys     []string `json:"keys"`
	Ntholder string   `json:"ntholder"`
}

func loadG3Golden(t *testing.T) []g3GoldenVec {
	t.Helper()
	b, err := os.ReadFile("testdata/g3_keripy_states.json")
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var doc struct {
		Vectors []g3GoldenVec `json:"vectors"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("unmarshal golden: %v", err)
	}
	return doc.Vectors
}

// g3Replay applies one golden vector event to the store.
// Returns the resulting *KELState (nil on reject) and error.
func g3Replay(store *KELStore, v g3GoldenVec) (*KELState, error) {
	sigs := make([]Signature, 0, len(v.Signatures))
	for _, s := range v.Signatures {
		raw, err := hex.DecodeString(s.Raw)
		if err != nil {
			return nil, err
		}
		sigs = append(sigs, Signature{Raw: raw, Index: s.Index})
	}
	res, err := VerifyEvent([]byte(v.Raw), sigs)
	if err != nil {
		return nil, err
	}
	switch res.Event.Ilk {
	case IlkInception:
		return store.ApplyInception(res.Event)
	case IlkRotation:
		return store.ApplyRotation(res.Event, res.ValidIndices)
	default:
		return nil, &ErrUnsupportedIlk{Ilk: res.Event.Ilk}
	}
}

// TestG3_KeripyStateDifferential replays the golden chain per scenario.
// Each scenario's events share one AID and are applied in order; verdict and
// final state must match keripy.
func TestG3_KeripyStateDifferential(t *testing.T) {
	vecs := loadG3Golden(t)
	if len(vecs) == 0 {
		t.Fatal("no golden vectors")
	}

	// group by scenario prefix (e.g. "S1", "S2")
	type scenario struct {
		vecs []g3GoldenVec
	}
	groups := map[string]*scenario{}
	for _, v := range vecs {
		prefix := v.ID[:2] // "S1", "S2", ...
		if groups[prefix] == nil {
			groups[prefix] = &scenario{}
		}
		groups[prefix].vecs = append(groups[prefix].vecs, v)
	}

	for prefix, sc := range groups {
		prefix, sc := prefix, sc
		t.Run(prefix, func(t *testing.T) {
			store := NewKELStore()
			for _, v := range sc.vecs {
				v := v
				t.Run(v.ID, func(t *testing.T) {
					st, err := g3Replay(store, v)
					gotAccept := err == nil
					wantAccept := len(v.KeriAccept) > 0 && v.KeriAccept[0].(bool)
					if gotAccept != wantAccept {
						t.Fatalf("verdict mismatch: go accept=%v keripy accept=%v (err=%v)", gotAccept, wantAccept, err)
					}
					if wantAccept && v.State != nil {
						if st == nil {
							t.Fatalf("expected state but got nil")
						}
						if st.Seq != v.State.SN {
							t.Fatalf("sn mismatch: go=%d keripy=%d", st.Seq, v.State.SN)
						}
						if len(st.Keys) != len(v.State.Keys) {
							t.Fatalf("key count mismatch: go=%d keripy=%d", len(st.Keys), len(v.State.Keys))
						}
						for i := range st.Keys {
							if st.Keys[i] != v.State.Keys[i] {
								t.Fatalf("key[%d] mismatch: go=%s keripy=%s", i, st.Keys[i], v.State.Keys[i])
							}
						}
					}
				})
			}
		})
	}
}
