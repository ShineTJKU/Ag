package keri

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// g2Vector is one golden vector row.
type g2Vector struct {
	ID         string          `json:"id"`
	Event      json.RawMessage `json:"event"`
	Raw        string          `json:"raw"`
	Keys       []string        `json:"keys"`
	KT         string          `json:"kt"`
	Signatures []g2Sig         `json:"signatures"`
	KeriAccept []interface{}   `json:"keri_accept"` // [bool, reason]
}

type g2Sig struct {
	Raw   string `json:"raw"`
	Index int    `json:"index"`
}

func loadG2Golden(t *testing.T) []g2Vector {
	t.Helper()
	b, err := os.ReadFile("testdata/g2_golden_keripy.json")
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var doc struct {
		Vectors []g2Vector `json:"vectors"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("unmarshal golden: %v", err)
	}
	return doc.Vectors
}

func keriAccept(v g2Vector) bool {
	if len(v.KeriAccept) == 0 {
		return false
	}
	b, _ := v.KeriAccept[0].(bool)
	return b
}

// TestG2_DifferentialParity runs Go VerifyEvent against every golden vector and
// requires the accept/reject verdict to match keripy 1.3.6.
func TestG2_DifferentialParity(t *testing.T) {
	vecs := loadG2Golden(t)
	if len(vecs) == 0 {
		t.Fatal("no golden vectors")
	}
	for _, v := range vecs {
		v := v
		t.Run(v.ID, func(t *testing.T) {
			sigs := make([]Signature, 0, len(v.Signatures))
			for _, s := range v.Signatures {
				raw, err := hex.DecodeString(s.Raw)
				if err != nil {
					t.Fatalf("sig decode: %v", err)
				}
				sigs = append(sigs, Signature{Raw: raw, Index: s.Index})
			}
			_, err := VerifyEvent([]byte(v.Raw), sigs)
			gotAccept := err == nil
			wantAccept := keriAccept(v)
			if gotAccept != wantAccept {
				t.Fatalf("verdict mismatch: go accept=%v keripy accept=%v (err=%v)", gotAccept, wantAccept, err)
			}
		})
	}
}
