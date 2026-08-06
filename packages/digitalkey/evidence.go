package digitalkey

// evidence.go implements a deterministic *business evidence aggregation root*
// for the WP5 digital-key governance engine (G3 GAP-1 fix). This mirrors the
// WP7 ObservationSetRoot pattern (packages/v2xlight/event.go): instead of only
// per-object hashes (grant/lease/slot/receipt) the engine now bundle its business
// evidence records into a single Merkle-style commitment. 06 L212 requires each
// business (digital key / OTA / V2X) to carry an independent EvidenceRoot; the
// on-chain anchoring of this root is deferred to WP8 — this package only produces
// the deterministic off-chain commitment.
//
// The root is pure and deterministic: given the same set of evidence records it
// always derives the same digest, independent of slice order (leaves are sorted
// before the tree). Every leaf is domain-prefixed so cross-package roots cannot
// collide and a future auditor can re-derive each leaf independently.

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"sort"
)

// evidenceU64 renders v as a big-endian 8-byte slice (matches hasher.writeU64).
func evidenceU64(v uint64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, v)
	return b
}

// evidenceH256 computes a 0x-prefixed digest over a domain prefix and
// length-prefixed parts, in fixed program order (deterministic across maps).
func evidenceH256(prefix string, parts ...[]byte) string {
	h := sha256.New()
	h.Write([]byte(prefix))
	for _, p := range parts {
		var lb [8]byte
		binary.BigEndian.PutUint64(lb[:], uint64(len(p)))
		h.Write(lb[:])
		h.Write(p)
	}
	return "0x" + hex.EncodeToString(h.Sum(nil))
}

// grantEvidenceLeaf is the deterministic evidence leaf for a Grant.
func grantEvidenceLeaf(g *Grant) []byte {
	if g == nil {
		return []byte(evidenceH256("AEGIS:DK:GRANT:LEAF:v1"))
	}
	return []byte(evidenceH256("AEGIS:DK:GRANT:LEAF:v1",
		[]byte(g.GrantID), []byte(g.VehicleID), []byte(g.OwnerID),
		[]byte(g.GranteeDeviceID), []byte(string(g.Profile)),
		[]byte(g.AllowedActionBitmap), []byte(g.Status),
		evidenceU64(uint64(g.ValidFrom.Unix())), evidenceU64(uint64(g.ValidUntil.Unix())),
		evidenceU64(uint64(g.CreatedAt.Unix()))))
}

// leaseEvidenceLeaf is the deterministic evidence leaf for a Lease.
func leaseEvidenceLeaf(l *Lease) []byte {
	if l == nil {
		return []byte(evidenceH256("AEGIS:DK:LEASE:LEAF:v1"))
	}
	return []byte(evidenceH256("AEGIS:DK:LEASE:LEAF:v1",
		[]byte(l.LeaseID), []byte(l.GrantID), []byte(l.CheckpointID),
		[]byte(l.DeviceBindingID), []byte(l.VehicleID), []byte(l.GatewayBindingID),
		[]byte(string(l.Profile)), []byte(l.AllowedActionBitmap),
		evidenceU64(uint64(l.SlotStart)), evidenceU64(uint64(l.SlotEnd)),
		evidenceU64(l.ValidFrom), evidenceU64(l.ValidUntil),
		evidenceU64(l.SettlementDeadline), []byte(l.TrustDecisionSnapshotID),
		[]byte(l.DecisionDecision), []byte(l.Status),
		evidenceU64(uint64(l.CreatedAt.Unix()))))
}

// slotEvidenceLeaf is the deterministic evidence leaf for a Slot.
func slotEvidenceLeaf(s *Slot) []byte {
	if s == nil {
		return []byte(evidenceH256("AEGIS:DK:SLOT:LEAF:v1"))
	}
	return []byte(evidenceH256("AEGIS:DK:SLOT:LEAF:v1",
		[]byte(s.SlotID), []byte(s.LeaseID), []byte(s.VehicleID), []byte(s.DeviceID),
		evidenceU64(s.StartAt), evidenceU64(s.EndAt), []byte(s.Status),
		[]byte(s.StartReceipt), []byte(s.EndReceipt),
		evidenceU64(uint64(s.CreatedAt.Unix()))))
}

// receiptEvidenceLeaf is the deterministic evidence leaf for a Receipt.
// It uses the stored deterministic ReceiptHash when present, otherwise a direct
// deterministic derivation over the receipt's own idempotence fields.
func receiptEvidenceLeaf(r *Receipt) []byte {
	if r == nil {
		return []byte(evidenceH256("AEGIS:DK:RECEIPT:LEAF:v1"))
	}
	key := r.ReceiptHash
	if key == "" {
		key = evidenceH256("AEGIS:DK:RECEIPT:LEAF:v1",
			[]byte(r.ReceiptID), []byte(r.SlotID), []byte(string(r.Kind)),
			[]byte(r.DeviceID), evidenceU64(uint64(r.Submitted.Unix())))
	}
	return []byte(key)
}

// merkleRoot builds a deterministic binary Merkle root over the given leaf
// digests (domain-prefixed at every internal node, WP7-compatible). A nil/empty
// leaf set collapses to the domain-prefixed zero commitment, never an empty
// string, so the root is always non-empty and reproducible.
func merkleRoot(prefix string, leaves [][]byte) string {
	if len(leaves) == 0 {
		return evidenceH256(prefix)
	}
	cp := make([][]byte, len(leaves))
	copy(cp, leaves)
	cur := cp
	for len(cur) > 1 {
		next := make([][]byte, 0, (len(cur)+1)/2)
		for i := 0; i < len(cur); i += 2 {
			if i+1 < len(cur) {
				next = append(next, []byte(evidenceH256(prefix, cur[i], cur[i+1])))
			} else {
				next = append(next, cur[i])
			}
		}
		cur = next
	}
	return evidenceH256(prefix, cur[0])
}

// EvidenceRoot computes the deterministic business evidence aggregation root for
// the digital-key governance engine over the supplied grant / lease / slot /
// receipt evidence records. It is order-independent (leaves are sorted by their
// hex digest before the tree) and reproducible. The empty set yields the
// deterministic zero commitment, still non-empty.
func EvidenceRoot(grants []*Grant, leases []*Lease, slots []*Slot, receipts []*Receipt) string {
	leaves := make([][]byte, 0, len(grants)+len(leases)+len(slots)+len(receipts))
	for _, g := range grants {
		leaves = append(leaves, grantEvidenceLeaf(g))
	}
	for _, l := range leases {
		leaves = append(leaves, leaseEvidenceLeaf(l))
	}
	for _, s := range slots {
		leaves = append(leaves, slotEvidenceLeaf(s))
	}
	for _, r := range receipts {
		leaves = append(leaves, receiptEvidenceLeaf(r))
	}
	sort.Slice(leaves, func(i, j int) bool { return string(leaves[i]) < string(leaves[j]) })
	return merkleRoot("AEGIS:DK:EVIDENCE:NODE:v1", leaves)
}
