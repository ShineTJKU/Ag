package digitalkey

// EvidenceRoot acceptance test (G3 GAP-1 fix). Asserts the digital-key business
// carries an independent, deterministic, non-empty business evidence aggregation
// root (06 L212 — each business has an EvidenceRoot, not just per-object hashes).

import (
	"testing"

	"aegisdrive/trust"
)

func TestDigitalKeyEvidenceRoot_NonEmptyAndDeterministic(t *testing.T) {
	e, reg := newTestEngine()
	allow := makeDecision(t, "ev", trust.RestrictionNone)
	seedGrant(t, e, hx(1), devP1, vehA, ProfileOwner)
	seedLease(t, e, allow, hx(2), hx(1), devP1, vehA)

	if _, err := e.StartUse(&Slot{
		SlotID: hx(3), LeaseID: hx(2), VehicleID: vehA, DeviceID: devP1,
		StartAt: 100, EndAt: 200,
	}, vehA); err != nil {
		t.Fatalf("StartUse: %v", err)
	}
	if _, err := e.SubmitStartReceipt(hx(4), hx(3), devP1); err != nil {
		t.Fatalf("start receipt: %v", err)
	}
	if _, err := e.SubmitEndReceipt(hx(5), hx(3), devP1); err != nil {
		t.Fatalf("end receipt: %v", err)
	}

	g, _ := reg.GetGrant(hx(1))
	l, _ := reg.GetLease(hx(2))
	s, _ := reg.GetSlot(hx(3))
	recs, _ := reg.ListReceiptsForSlot(hx(3))

	if len(recs) != 2 {
		t.Fatalf("expected 2 receipts, got %d", len(recs))
	}

	root1 := EvidenceRoot([]*Grant{g}, []*Lease{l}, []*Slot{s}, recs)
	if root1 == "" {
		t.Fatal("evidence root must not be empty")
	}
	if !is0x64(root1) {
		t.Fatalf("evidence root must be a 0x+64 hex digest, got %q", root1)
	}

	// Determinism (order): identical record set in a different slice order must
	// produce the same root (leaves are sorted before the tree).
	recsReversed := []*Receipt{recs[1], recs[0]}
	root2 := EvidenceRoot([]*Grant{g}, []*Lease{l}, []*Slot{s}, recsReversed)
	if root1 != root2 {
		t.Fatalf("evidence root must be order-independent: %q != %q", root1, root2)
	}

	// Determinism (recompute): fetching the same records again from the registry
	// and re-deriving must yield the identical root.
	recsB, _ := reg.ListReceiptsForSlot(hx(3))
	root3 := EvidenceRoot([]*Grant{g}, []*Lease{l}, []*Slot{s}, recsB)
	if root1 != root3 {
		t.Fatalf("evidence root must be reproducible: %q != %q", root1, root3)
	}
}

func TestDigitalKeyEvidenceRoot_EmptyIsDeterministicNonEmpty(t *testing.T) {
	a := EvidenceRoot(nil, nil, nil, nil)
	b := EvidenceRoot(nil, nil, nil, nil)
	if a == "" {
		t.Fatal("empty evidence root must not be empty")
	}
	if a != b {
		t.Fatalf("empty evidence root must be deterministic: %q != %q", a, b)
	}
	if !is0x64(a) {
		t.Fatalf("empty root must be 0x+64 hex, got %q", a)
	}
}

func TestDigitalKeyEvidenceRoot_NewEvidenceChangesRoot(t *testing.T) {
	e, reg := newTestEngine()
	allow := makeDecision(t, "ev2", trust.RestrictionNone)
	seedGrant(t, e, hx(1), devP1, vehA, ProfileOwner)
	g, _ := reg.GetGrant(hx(1))
	seedLease(t, e, allow, hx(11), hx(1), devP1, vehA)
	l, _ := reg.GetLease(hx(11))

	rootNoLease := EvidenceRoot([]*Grant{g}, nil, nil, nil)
	rootWithLease := EvidenceRoot([]*Grant{g}, []*Lease{l}, nil, nil)
	if rootNoLease == rootWithLease {
		t.Fatalf("adding a new lease must change the evidence root")
	}
}

func is0x64(s string) bool {
	if len(s) != 66 || s[:2] != "0x" {
		return false
	}
	for i := 2; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}
