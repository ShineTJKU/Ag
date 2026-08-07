package evidencev29

// merkle.go — deterministic, domain-separated Merkle aggregation for the shared
// evidence layer (V2.9.1 §44). The leaf and node domains are fixed exactly as
// §44.4 lists them, so each business domain is a separate hash domain and the
// digital-key / OTA / V2X-message / V2X-event / state / permit / settlement
// roots cannot collide (§44.4 domain separation) and are independently
// reproducible (§63.5 #109 Merkle root re-computable).

import "sort"

// MerkleLeafDomain is the domain tag stamped into every leaf of a tree.
type MerkleLeafDomain string

const (
	DomainDKEvidence  MerkleLeafDomain = "AEGIS:DK:EVIDENCE:LEAF:v2"
	DomainDKNode      MerkleLeafDomain = "AEGIS:DK:EVIDENCE:NODE:v2"
	DomainOTAEvidence MerkleLeafDomain = "AEGIS:OTA:EVIDENCE:LEAF:v2"
	DomainOTANode     MerkleLeafDomain = "AEGIS:OTA:EVIDENCE:NODE:v2"
	DomainV2XMsgLeaf  MerkleLeafDomain = "AEGIS:V2X:MESSAGE:EVIDENCE:LEAF:v1"
	DomainV2XMsgNode  MerkleLeafDomain = "AEGIS:V2X:MESSAGE:EVIDENCE:NODE:v1"
	DomainV2XEvtLeaf  MerkleLeafDomain = "AEGIS:V2X:EVENT:EVIDENCE:LEAF:v1"
	DomainV2XEvtNode  MerkleLeafDomain = "AEGIS:V2X:EVENT:EVIDENCE:NODE:v1"
	DomainStateLeaf   MerkleLeafDomain = "AEGIS:STATE:LEAF:v2"
	DomainPermitLeaf  MerkleLeafDomain = "AEGIS:PERMIT:v2"
	DomainSettleLeaf  MerkleLeafDomain = "AEGIS:SETTLEMENT:v2"
)

// Leaf computes the domain-stamped leaf digest over one data record.
func Leaf(domain MerkleLeafDomain, data []byte) string {
	return h256Hex(string(domain), data)
}

// MerkleRoot builds a deterministic binary Merkle root over the supplied leaf
// hex digests. Leaves are sorted by byte order before the tree so the root is
// order-independent (§63.5 #109). Internal nodes are domain-prefixed with the
// supplied node domain; an odd orphan is promoted unchanged. An empty set
// collapses to the non-empty domain commitment (fail-closed).
func MerkleRoot(nodeDomain MerkleLeafDomain, leafHashes []string) string {
	if len(leafHashes) == 0 {
		return h256Hex(string(nodeDomain))
	}
	cur := leafHashes
	cur = append([]string(nil), cur...)
	sort.Strings(cur)
	for len(cur) > 1 {
		next := make([]string, 0, (len(cur)+1)/2)
		for i := 0; i < len(cur); i += 2 {
			if i+1 < len(cur) {
				next = append(next, h256Hex(string(nodeDomain),
					[]byte(cur[i]), []byte(cur[i+1])))
			} else {
				next = append(next, cur[i])
			}
		}
		cur = next
	}
	return cur[0]
}

// EvidenceSet describes one business evidence aggregation (the leaf set plus
// its computed root — the value persisted in evidence_set). domain is the leaf
// domain; nodeDomain is the internal-node domain for the same business.
type EvidenceSet struct {
	SetID      string
	Domain     string // business domain label, e.g. "DIGITAL_KEY" / "OTA" / "V2X_MESSAGE" / "V2X_EVENT"
	LeafDomain MerkleLeafDomain
	NodeDomain MerkleLeafDomain
	Leaves     []string
	leafHashes []string
}

// WithLeaves coerces raw leaf data into stamped leaf hashes and stores them.
func (s *EvidenceSet) WithLeaves(data ...[]byte) *EvidenceSet {
	hs := make([]string, 0, len(data))
	for _, d := range data {
		hs = append(hs, Leaf(s.LeafDomain, d))
	}
	s.leafHashes = hs
	s.Leaves = hs
	return s
}

// Root computes the domain-separated Merkle root for this evidence set.
func (s *EvidenceSet) Root() string {
	if len(s.leafHashes) == 0 {
		s.leafHashes = s.Leaves
	}
	return MerkleRoot(s.NodeDomain, s.leafHashes)
}
