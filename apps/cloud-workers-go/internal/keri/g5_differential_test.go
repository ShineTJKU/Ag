package keri

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// G5-G: keripy recovery differential — replay golden recovery scenarios
// through Go and require identical accept/reject verdicts + final state
// (sn/ilk/keys) vs keripy 1.3.6.

type g5Golden struct {
	ID         string          `json:"id"`
	Events     []g5GoldenEvent `json:"events"`
	KeriAccept []interface{}   `json:"keri_accept"`
	State      *g5GoldenState  `json:"state"`
}

type g5GoldenEvent struct {
	Raw        string  `json:"raw"`
	Signatures []g2Sig `json:"signatures"`
	Kind       string  `json:"kind"`
}

type g5GoldenState struct {
	SN   int64    `json:"sn"`
	Ilk  string   `json:"ilk"`
	Keys []string `json:"keys"`
}

func loadG5Golden(t *testing.T) []g5Golden {
	t.Helper()
	b, err := os.ReadFile("testdata/g5_recovery_golden.json")
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var doc struct {
		Vectors []g5Golden `json:"vectors"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return doc.Vectors
}

func g5VecAccept(v g5Golden) bool {
	if len(v.KeriAccept) == 0 {
		return false
	}
	b, _ := v.KeriAccept[0].(bool)
	return b
}

// TestG5_KeripyRecoveryDifferential replays each scenario's event sequence.
// For the LAST event we compare verdict; if accepted we also compare state.
func TestG5_KeripyRecoveryDifferential(t *testing.T) {
	vecs := loadG5Golden(t)
	if len(vecs) == 0 {
		t.Fatal("no golden vectors")
	}
	for _, v := range vecs {
		v := v
		t.Run(v.ID, func(t *testing.T) {
			store := NewKELStore()
			for i, e := range v.Events {
				sigs := make([]Signature, 0, len(e.Signatures))
				for _, s := range e.Signatures {
					raw, err := hex.DecodeString(s.Raw)
					if err != nil {
						t.Fatalf("sig decode: %v", err)
					}
					sigs = append(sigs, Signature{Raw: raw, Index: s.Index})
				}
				rawBytes := []byte(e.Raw)
				isLast := i == len(v.Events)-1
				wantAccept := g5VecAccept(v)

				// ixn: no k field — verify against prior keys (profile helper)
				if e.Kind == "ixn" {
					ev, err := ParseEvent(rawBytes)
					if err != nil {
						t.Fatalf("ixn parse: %v", err)
					}
					prior := store.Get(ev.AID)
					if prior == nil {
						t.Fatalf("ixn: no prior state")
					}
					// verify sig against prior key 0
					if len(sigs) > 0 && len(prior.Keys) > 0 {
						if err := verifySigWithKey(prior.Keys[0], rawBytes, sigs[0]); err != nil {
							t.Fatalf("ixn sig: %v", err)
						}
					}
					valid := make([]int, len(sigs))
					for j := range sigs {
						valid[j] = sigs[j].Index
					}
					_, err = store.ApplyIxn(ev, valid)
					if isLast {
						if (err == nil) != wantAccept {
							t.Fatalf("ixn verdict mismatch: go accept=%v keripy accept=%v err=%v", err == nil, wantAccept, err)
						}
					}
					continue
				}

				// icp/rot: full G2 verify
				res, err := VerifyEvent(rawBytes, sigs)
				if err != nil {
					if isLast {
						if wantAccept {
							t.Fatalf("Go rejected last event but keripy accepted: %v", err)
						}
						// both reject (R-N1..N4)
						return
					}
					t.Fatalf("mid-chain event rejected: %v", err)
				}
				switch res.Event.Ilk {
				case IlkInception:
					_, err = store.ApplyInception(res.Event)
				case IlkRotation:
					// route by sn: recovery (sn <= current) vs normal (sn == cur+1)
					cur := store.Get(res.Event.AID)
					if cur != nil && res.Event.Seq <= cur.Seq {
						_, err = store.ApplyRecoveryRotation(res.Event, res.ValidIndices)
					} else {
						_, err = store.ApplyRotation(res.Event, res.ValidIndices)
					}
				}
				if err != nil {
					if isLast && !wantAccept {
						return // both reject (R-N1..N4)
					}
					t.Fatalf("KEL apply: %v", err)
				}
				if isLast {
					if !wantAccept {
						t.Fatalf("Go accepted last event but keripy rejected")
					}
					// compare state
					cur := store.Get(res.Event.AID)
					if v.State != nil {
						if cur.Seq != v.State.SN {
							t.Fatalf("sn mismatch: go=%d keripy=%d", cur.Seq, v.State.SN)
						}
						if cur.Ilk != v.State.Ilk {
							t.Fatalf("ilk mismatch: go=%s keripy=%s", cur.Ilk, v.State.Ilk)
						}
						if len(cur.Keys) != len(v.State.Keys) {
							t.Fatalf("keys len mismatch: go=%d keripy=%d", len(cur.Keys), len(v.State.Keys))
						}
						for j := range cur.Keys {
							if cur.Keys[j] != v.State.Keys[j] {
								t.Fatalf("keys[%d] mismatch: go=%s keripy=%s", j, cur.Keys[j], v.State.Keys[j])
							}
						}
					}
				}
			}
		})
	}
}
