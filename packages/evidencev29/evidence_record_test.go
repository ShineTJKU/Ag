package evidencev29

import (
	"strings"
	"testing"
)

// mkER builds a minimal valid evidence record for a digital-key operation.
func mkER(id, op, prev string) *EvidenceRecord {
	return &EvidenceRecord{
		EvidenceID: id, OperationID: "0xop", OperationType: OpDigitalKeyUnlock,
		EvidenceType: "USE_SLOT_RESULT", ActorSubjectID: "0xperson",
		ActorBindingID: "0xphone", CapabilityType: "DIGITAL_KEY",
		CapabilityEpoch: 3, OperationIndex: 1, VehicleID: "0xcar",
		GatewayBindingID: "0xgw", TargetScopeHash: "0xscope",
		PayloadHash: "0xpayload", PreviousEvidenceHash: prev,
		LocalCounter: 1, SecureTime: 1700000000, Signature: "0xsig",
	}
}

// §43.1: event_hash = H("AEGIS:EVIDENCE:v2" || canonical_record_without_signature)
// is deterministic — identical input always yields the identical digest.
func TestEventHash_Deterministic(t *testing.T) {
	a := mkER("0xev1", "0xop", "")
	b := mkER("0xev1", "0xop", "")
	ha, err := a.EventHash()
	if err != nil {
		t.Fatalf("event hash: %v", err)
	}
	hb, _ := b.EventHash()
	if ha != hb {
		t.Fatal("identical evidence must hash identically (determinism)")
	}
	if ha == zeroHex || !strings.HasPrefix(ha, "0x") {
		t.Fatalf("event hash must be a non-zero 0x-prefixed digest, got %q", ha)
	}
}

// §43.1/§63.5 #107: each record references previous_evidence_hash so a verifier
// can rebuild the local evidence chain from genesis. Changing a payload must
// break the chain digest (tamper detection).
func TestLocalEvidenceChain_Continuity(t *testing.T) {
	var prev string
	events := []string{"0xev1", "0xev2", "0xev3"}
	hashes := make([]string, 0, 3)
	for _, id := range events {
		rec := mkER(id, "0xop", prev)
		h, err := rec.AppendToChain(prev)
		if err != nil {
			t.Fatalf("append %s: %v", id, err)
		}
		hashes = append(hashes, h)
		prev = h
	}
	if len(hashes) != 3 {
		t.Fatal("expected 3 chain digests")
	}
	// Hashes must differ (distinct ids) and chain must be linked.
	if hashes[0] == hashes[1] || hashes[1] == hashes[2] {
		t.Fatal("distinct records must produce distinct chain digests")
	}
	// Tamper detection: rebuilding ev3 with a different payload/hash breaks it.
	tampered := mkER("0xev3", "0xop", hashes[1])
	tampered.PayloadHash = "0xtampered"
	th, _ := tampered.EventHash()
	if th == hashes[2] {
		t.Fatal("tampered payload must change the chain digest")
	}
}

// §43.1/§63.5 #108: pending evidence (records awaiting anchoring) keep their
// plain fields + digest; re-deriving after a "restart" (fresh struct from the
// same fields) reproduces the same digest so it is never lost/cross-restart.
func TestPendingEvidence_ReDerivableAcrossRestart(t *testing.T) {
	pending := mkER("0xevx", "0xop", zeroHex)
	want, err := pending.EventHash()
	if err != nil {
		t.Fatalf("pending event hash: %v", err)
	}
	// Simulate a fresh process reading the evidence_record table back into a
	// new struct (persisted fields only) and re-deriving event_hash.
	rebuilt := &EvidenceRecord{
		EvidenceID: pending.EvidenceID, OperationID: pending.OperationID,
		OperationType: pending.OperationType, EvidenceType: pending.EvidenceType,
		ActorSubjectID: pending.ActorSubjectID, ActorBindingID: pending.ActorBindingID,
		CapabilityType: pending.CapabilityType, CapabilityEpoch: pending.CapabilityEpoch,
		OperationIndex: pending.OperationIndex, VehicleID: pending.VehicleID,
		GatewayBindingID: pending.GatewayBindingID, TargetScopeHash: pending.TargetScopeHash,
		V2XPseudonymEpochID: pending.V2XPseudonymEpochID, V2XMessageID: pending.V2XMessageID,
		V2XEventID: pending.V2XEventID, PayloadHash: pending.PayloadHash,
		PreviousEvidenceHash: pending.PreviousEvidenceHash, LocalCounter: pending.LocalCounter,
		SecureTime: pending.SecureTime, Signature: pending.Signature,
	}
	got, err := rebuilt.EventHash()
	if err != nil {
		t.Fatalf("rebuild event hash: %v", err)
	}
	if got != want {
		t.Fatalf("pending evidence must re-derive identical hash across restart (%s != %s)", got, want)
	}
}

// §63.5 #120: negative cases fail-closed — a nil record or a record missing
// mandatory identity fields yields an error, never a partial/empty digest.
func TestEvidenceRecord_FailClosed(t *testing.T) {
	if _, err := (*EvidenceRecord)(nil).EventHash(); err == nil {
		t.Fatal("nil evidence must error")
	}
	bad := &EvidenceRecord{EvidenceID: "0x"} // missing operation/type/payload
	if _, err := bad.EventHash(); err == nil {
		t.Fatal("incomplete evidence must error")
	}
}
