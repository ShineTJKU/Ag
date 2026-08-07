package evidencev29

import (
	"testing"
)

// §44.4/§63.5 #109: the Merkle root is deterministic and re-computable —
// identical leaf sets (in any order) always yield the identical root.
func TestMerkleRoot_DeterministicAndOrderIndependent(t *testing.T) {
	a := []byte("release-a")
	b := []byte("release-b")
	c := []byte("release-c")
	set1 := (&EvidenceSet{SetID: "s1", Domain: "OTA", LeafDomain: DomainOTAEvidence, NodeDomain: DomainOTANode}).WithLeaves(a, b, c)
	set2 := (&EvidenceSet{SetID: "s2", Domain: "OTA", LeafDomain: DomainOTAEvidence, NodeDomain: DomainOTANode}).WithLeaves(c, a, b)
	r1 := set1.Root()
	r2 := set2.Root()
	if r1 == "" || r2 == "" {
		t.Fatal("roots must never be empty (fail-closed)")
	}
	if r1 != r2 {
		t.Fatal("permuted leaf order must not change the root (§63.5 #109 re-computable)")
	}
}

// §44.4 domain separation: the SAME raw bytes under different business domains
// produce different roots, so a digital-key root can never be confused for an
// OTA / V2X-message / V2X-event root.
func TestMerkleRoot_CrossDomainSeparation(t *testing.T) {
	raw := []byte("same-bytes")
	leaves := [][]byte{raw}
	doms := []struct {
		name       string
		leaf, node MerkleLeafDomain
	}{
		{"DK", DomainDKEvidence, DomainDKNode},
		{"OTA", DomainOTAEvidence, DomainOTANode},
		{"V2X_MSG", DomainV2XMsgLeaf, DomainV2XMsgNode},
		{"V2X_EVT", DomainV2XEvtLeaf, DomainV2XEvtNode},
	}
	seen := map[string]string{}
	for _, d := range doms {
		es := (&EvidenceSet{SetID: "s", Domain: d.name, LeafDomain: d.leaf, NodeDomain: d.node}).WithLeaves(leaves...)
		r := es.Root()
		if prev, ok := seen[r]; ok {
			t.Fatalf("domain %s root collides with domain %s root (%s)", d.name, prev, r)
		}
		seen[r] = d.name
	}
}

// §44.4: the domain-stamped leaf digest over a record must be non-empty and
// domain-tagged — two records differing only in content must differ at leaf too.
func TestLeaf_StampedAndDistinct(t *testing.T) {
	l1 := Leaf(DomainDKEvidence, []byte("x"))
	l2 := Leaf(DomainDKEvidence, []byte("y"))
	if l1 == l2 || l1 == "" {
		t.Fatal("distinct data must produce distinct stamped leaves, both non-empty")
	}
	// Same data under a different business domain must differ (stamp applied).
	l3 := Leaf(DomainOTAEvidence, []byte("x"))
	if l1 == l3 {
		t.Fatal("domain-stamped leaves must differ across domains for same data")
	}
}

// §63.5 #120 / fail-closed: an empty leaf set collapses to a deterministic,
// still-non-empty domain commitment, never the zero/empty string.
func TestMerkleRoot_EmptySetNonEmpty(t *testing.T) {
	r := MerkleRoot(DomainOTANode, nil)
	if r == "" || r == zeroHex {
		t.Fatalf("empty leaf set must collapse to non-empty domain commitment, got %q", r)
	}
}

// §43.2/§44: business EvidenceRoots (digital key / upgrade / V2X event) are
// separate roots. This test proves a multi-leaf set can be re-aggregated into a
// stable business root and that distinct business sets differ.
func TestEvidenceSet_BusinessRoot(t *testing.T) {
	dk := (&EvidenceSet{SetID: "dk", Domain: "DIGITAL_KEY", LeafDomain: DomainDKEvidence, NodeDomain: DomainDKNode}).
		WithLeaves([]byte("grant"), []byte("lease"), []byte("use-receipt"))
	up := (&EvidenceSet{SetID: "up", Domain: "OTA", LeafDomain: DomainOTAEvidence, NodeDomain: DomainOTANode}).
		WithLeaves([]byte("permit"), []byte("dual-receipt"))
	r1 := dk.Root()
	r2 := up.Root()
	if r1 == r2 {
		t.Fatal("digital-key and upgrade evidence roots must differ")
	}
	again := (&EvidenceSet{SetID: "dk2", Domain: "DIGITAL_KEY", LeafDomain: DomainDKEvidence, NodeDomain: DomainDKNode}).
		WithLeaves([]byte("grant"), []byte("lease"), []byte("use-receipt"))
	if again.Root() != r1 {
		t.Fatal("identical business evidence set must re-produce identical evidence root")
	}
}
