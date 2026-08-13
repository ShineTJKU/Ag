package keri

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// G4-G: keripy witness receipt differential — replay golden vectors through
// Go (VerifyEvent + KELStore + witness verification) and require identical
// accept/reject verdicts vs keripy 1.3.6.

type g4Vec struct {
	ID         string        `json:"id"`
	Raw        string        `json:"raw"`
	Signatures []g2Sig       `json:"signatures"`
	Wigers     []g2Sig       `json:"wigers"`
	KeriAccept []interface{} `json:"keri_accept"`
}

func loadG4Golden(t *testing.T) []g4Vec {
	t.Helper()
	b, err := os.ReadFile("testdata/g4_witness_golden.json")
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var doc struct {
		Vectors []g4Vec `json:"vectors"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return doc.Vectors
}

func g4VecAccept(v g4Vec) bool {
	if len(v.KeriAccept) == 0 {
		return false
	}
	b, _ := v.KeriAccept[0].(bool)
	return b
}

// TestG4_KeripyWitnessDifferential replays each scenario's events (icp/rot)
// through a per-scenario store, then validates witness receipts + toad.
func TestG4_KeripyWitnessDifferential(t *testing.T) {
	vecs := loadG4Golden(t)
	if len(vecs) == 0 {
		t.Fatal("no golden vectors")
	}
	// group by scenario prefix (W1..W5)
	type scenario struct{ vecs []g4Vec }
	groups := map[string]*scenario{}
	for _, v := range vecs {
		prefix := v.ID[:2]
		if groups[prefix] == nil {
			groups[prefix] = &scenario{}
		}
		groups[prefix].vecs = append(groups[prefix].vecs, v)
	}
	for prefix, sc := range groups {
		prefix, sc := prefix, sc
		t.Run(prefix, func(t *testing.T) {
			store := NewKELStore()
			var lastState *KELState
			for _, v := range sc.vecs {
				v := v
				t.Run(v.ID, func(t *testing.T) {
					ctrlSigs := make([]Signature, 0, len(v.Signatures))
					for _, s := range v.Signatures {
						raw, err := hex.DecodeString(s.Raw)
						if err != nil {
							t.Fatalf("sig decode: %v", err)
						}
						ctrlSigs = append(ctrlSigs, Signature{Raw: raw, Index: s.Index})
					}
					// G2 verify controller sigs
					res, err := VerifyEvent([]byte(v.Raw), ctrlSigs)
					if err != nil {
						if g4VecAccept(v) {
							t.Fatalf("Go rejected controller sigs but keripy accepted: %v", err)
						}
						return // both reject (e.g. W2/W3 missing witness sig)
					}
					var st *KELState
					switch res.Event.Ilk {
					case IlkInception:
						st, err = store.ApplyInception(res.Event)
					case IlkRotation:
						st, err = store.ApplyRotation(res.Event, res.ValidIndices)
					default:
						t.Fatalf("unexpected ilk %s", res.Event.Ilk)
					}
					if err != nil {
						t.Fatalf("KEL apply failed: %v", err)
					}
					lastState = st
					// witness receipts (W1: signature over event raw bytes)
					for _, w := range v.Wigers {
						wRaw, err := hex.DecodeString(w.Raw)
						if err != nil {
							t.Fatalf("wiger decode: %v", err)
						}
						rec := WitnessReceipt{
							WitnessIndex: w.Index,
							WitnessQB64:  st.Witnesses[w.Index],
							EventDigest:  st.LastDigest,
						}
						if err := store.AddWitnessReceipt(st.AID, rec, Signature{Raw: wRaw, Index: w.Index}, []byte(v.Raw)); err != nil {
							t.Fatalf("witness receipt rejected: %v", err)
						}
					}
					sat, err := store.WitnessThresholdSatisfied(st.AID)
					if err != nil {
						t.Fatalf("threshold: %v", err)
					}
					wantAccept := g4VecAccept(v)
					if sat != wantAccept {
						t.Fatalf("toad verdict mismatch: go=%v keripy=%v", sat, wantAccept)
					}
				})
			}
			_ = lastState
		})
	}
}
