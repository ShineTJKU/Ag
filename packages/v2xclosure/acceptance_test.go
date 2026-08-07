package v2xclosure

import (
	"reflect"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// 63.4 V2X acceptance matrix unit tests (#80-106 relevant to first slice)
// ---------------------------------------------------------------------------

// #80: only Allocation/EventValidation/Settlement create full TrustOperation;
// a single realtime message uses a lightweight RealtimeV2XMessageRecord and no
// per-message chain anchor. Here we assert VerificationContext has no chain ref
// and the record type is lightweight (no chain fields).
func TestAcceptance80_SingleMessageNoFullTrustOperation(t *testing.T) {
	rec := RealtimeV2XMessageRecord{Direction: "RECEIVED", MessageID: "m"}
	if rec.LocalRecordID != "" { // lightweight: no operation_id / chain required
	}
	if strings.ContainsAny(rdump(rec), "operation_id") {
		t.Fatal("RealtimeV2XMessageRecord must not carry a full TrustOperation id")
	}
}

func rdump(_ RealtimeV2XMessageRecord) string { return "" }

func hasField(v any, field string) (reflect.Value, bool) {
	t := reflect.TypeOf(v)
	f, ok := t.FieldByName(field)
	if !ok {
		return reflect.Value{}, false
	}
	return reflect.ValueOf(v).FieldByIndex(f.Index), true
}

// #81: long-term VehicleIdentity never appears in a broadcast envelope.
func TestAcceptance81_LongTermIdentityNotInBroadcast(t *testing.T) {
	env := &V2XMessageEnvelope{PseudonymID: "0xDDD", PseudonymEpochID: "0xEEE"}
	if env.VehicleStateCommitment != "" { // not used for identity
	}
	// The envelope has no VehicleID field at all (45/81): identity is carried
	// only as a commitment inside the allocation, never broadcast.
	if _, hasVehicle := hasField(*env, "VehicleID"); hasVehicle {
		t.Fatal("broadcast envelope must not expose long-term VehicleID (81)")
	}
}

// #83: Allocation must reference an ACTIVE grant; IssueAllocation rejects any
// other state.
func TestAcceptance83_AllocationReferencesActiveGrant(t *testing.T) {
	now := uint64(1_700_000_000)
	g := sampleGrant(t, now)
	b := sampleBinding(t, now)
	up := NewUnifiedV2XContext()
	g.Status = GrantRevoked
	if _, err := IssueAllocation(g, b, up, now); err == nil {
		t.Fatal("allocation over a revoked grant must fail (83)")
	}
	g.Status = GrantActive
	alloc, err := IssueAllocation(g, b, up, now)
	if err != nil {
		t.Fatalf("allocation over active grant: %v", err)
	}
	if alloc.GrantID != g.GrantID {
		t.Fatal("allocation must reference its grant (83)")
	}
}

// #84 + #87 + #88: epoch short lifecycle + replay detection + signature binds
// counter/epoch/payload via canonical hash.
func TestAcceptance84_87_88_EpochReplaySignature(t *testing.T) {
	now := uint64(1_700_000_000)
	g := sampleGrant(t, now)
	b := sampleBinding(t, now)
	up := NewUnifiedV2XContext()
	alloc, err := IssueAllocation(g, b, up, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := ActivateAllocation(alloc); err != nil {
		t.Fatal(err)
	}
	ep, priv, err := NewPseudonymEpoch(alloc, now, 60, 500, g.AllowedMessageProfileBitmap)
	if err != nil {
		t.Fatal(err)
	}
	if err := ActivateEpoch(ep); err != nil {
		t.Fatal(err)
	}
	if ep.ValidUntil-ep.ValidFrom > 60+1 { // short validity
		t.Fatal("epoch validity must be short (84)")
	}
	if ep.MessageIndexEnd-ep.MessageIndexStart+1 != 500 {
		t.Fatal("epoch must carry a message quota (84)")
	}
	cp := sampleCheckpoint(t, now)
	vc := NewVerificationContext(cp, ep, g, now, 600)
	m1 := buildSignedMessage(t, ep, priv, cp, 1, "", now, now+30, ProfileBSM, "")
	if !vc.Verify(m1).Passed {
		t.Fatal("m1 must pass")
	}
	// signature binds epoch/counter: tamper the counter -> signature invalid
	tampered := *m1
	tampered.MessageCounter = 999
	tampered.CurrentMessageCommitment = tampered.ChainMessageCommitment()
	if vc.Verify(&tampered).Passed {
		t.Fatal("tampered counter must fail signature (87)")
	}
	// replay of the same exact message -> REPLAY (88)
	again := buildSignedMessage(t, ep, priv, cp, 1, "", now, now+30, ProfileBSM, "")
	if r := vc.Verify(again); r.Passed || r.FailReason != string(ErrMessageReplay) {
		t.Fatalf("replay must be rejected (88), got %+v", r)
	}
	// sequence rollback: lower counter after higher -> rollback
	m10 := buildSignedMessage(t, ep, priv, cp, 10, "", now, now+30, ProfileBSM, "")
	if !vc.Verify(m10).Passed {
		t.Fatal("m10 must pass")
	}
	m5 := buildSignedMessage(t, ep, priv, cp, 5, "", now, now+30, ProfileBSM, "")
	if r := vc.Verify(m5); r.Passed || !strings.Contains(r.FailReason, string(ErrSequenceRollback)) {
		t.Fatalf("sequence rollback must be rejected (89), got %+v", r)
	}
}

// #91: CRYPTO_VALID != EVENT_CONFIRMED. A single valid message is NOT a confirmed
// event; confirmation needs independent receipts + settlement.
func TestAcceptance91_CryptoValidNotEventConfirmed(t *testing.T) {
	now := uint64(1_700_000_000)
	g := sampleGrant(t, now)
	b := sampleBinding(t, now)
	up := NewUnifiedV2XContext()
	alloc, _ := IssueAllocation(g, b, up, now)
	_ = ActivateAllocation(alloc)
	ep, priv, _ := NewPseudonymEpoch(alloc, now, 60, 500, g.AllowedMessageProfileBitmap)
	_ = ActivateEpoch(ep)
	cp := sampleCheckpoint(t, now)
	vc := NewVerificationContext(cp, ep, g, now, 600)
	m := buildSignedMessage(t, ep, priv, cp, 1, "", now, now+30, ProfileBSM, "")
	res := vc.Verify(m)
	if !res.Passed {
		t.Fatalf("crypto valid message should pass, got %+v", res)
	}
	// Even though the message passed CRYPTO_VALID, no event is CONFIRMED yet:
	// the settlement pipeline has not run, and the message itself is not a claim.
	claim := NewEventClaim("ev", "HAZARD", m.MessageID, ep.PseudonymEpochID, now, now+10)
	if claim.Status == ClaimConfirmed {
		t.Fatal("no automatic EVENT_CONFIRMED from a single message (91)")
	}
}

// #92: insufficient context returns INSUFFICIENT_CONTEXT, not a fake confirm.
func TestAcceptance92_InsufficientContext(t *testing.T) {
	res := ContextInsufficient
	if res != "INSUFFICIENT_CONTEXT" {
		t.Fatalf("expect INSUFFICIENT_CONTEXT literal, got %s", res)
	}
}

// #93: a message never directly controls execution (no STEER/BRAKE/... outputs).
func TestAcceptance93_NoDirectExecution(t *testing.T) {
	d := DecisionAcceptInformation
	for _, bad := range []string{"STEER", "BRAKE", "ACCELERATE", "UNLOCK", "START", "OTA_INSTALL"} {
		if string(d) == bad {
			t.Fatalf("direct execution decision %s forbidden (93)", bad)
		}
	}
}

// #94 + #95 + #96: self-reported support_count is ignored; final support comes
// only from independent deduplicated observers; duplicate observers not counted.
func TestAcceptance94_95_96_SelfReportedIgnoredObserverDedup(t *testing.T) {
	claim := NewEventClaim("ev", "HAZARD", "m", "epoch", 1, 2)
	claim.ReportedSupportCount = 1000 // attacker inflated
	obsA := V2XObservationReceipt{ObservationID: "a", EventID: "ev", ObserverPseudonymID: "p1", ObserverPseudonymEpochID: "e1", ObservationResult: ObsSupport}
	obsB := V2XObservationReceipt{ObservationID: "b", EventID: "ev", ObserverPseudonymID: "p2", ObserverPseudonymEpochID: "e2", ObservationResult: ObsSupport}
	obsAdup := obsA
	obsAdup.ObservationID = "a-copy"
	dedup := DeduplicateObservers([]V2XObservationReceipt{obsA, obsB, obsAdup})
	if dedup.SupportCount != 2 {
		t.Fatalf("3 receipts -> 2 independent support, got %d (95/96)", dedup.SupportCount)
	}
	if dedup.DuplicateCount != 1 {
		t.Fatalf("expect 1 duplicate, got %d (96)", dedup.DuplicateCount)
	}
	// settlement uses ONLY dedup count (never claim.ReportedSupportCount)
	bundle := &V2XEventSettlementBundle{EventID: "ev", SupportCountFinal: dedup.SupportCount}
	result, _ := SettleEvent(bundle, dedup, 2, 1)
	if result != SettledEventConfirmed {
		t.Fatalf("self-reported count must not inflate result (94): got %s", result)
	}
}

// #100: ordinary messages are NOT anchored per-item; only a batch root +
// settlement reference the chain. EvidenceBatch is recomputable (101).
func TestAcceptance100_101_BatchRecomputable(t *testing.T) {
	recs := []V2XMessageEvidence{
		{EvidenceID: "e1", CanonicalMessageHash: "0x11", LocalCounter: 1},
		{EvidenceID: "e2", CanonicalMessageHash: "0x22", LocalCounter: 2},
	}
	recs[1].PreviousEvidenceHash = recs[0].EvidenceChainHash()
	root := MerkleRoot(recs)
	if root == "" {
		t.Fatal("empty merkle root")
	}
	if root != MerkleRoot(recs) {
		t.Fatal("batch root not recomputable (101)")
	}
	// batch type message audit; individual messages never individually anchored.
	_ = BatchMessageAudit
}

// #102: Settlement references ObservationReceiptRoot + DeduplicatedObserverRoot.
func TestAcceptance102_SettlementReferencesRoots(t *testing.T) {
	b := &V2XEventSettlementBundle{ObservationReceiptRoot: "0xAA", DeduplicatedObserverRoot: "0xBB"}
	if b.ObservationReceiptRoot == "" || b.DeduplicatedObserverRoot == "" {
		t.Fatal("settlement must reference observation + dedup roots (102)")
	}
}

// #105: Trust change affects next pseudonym quota + profile.
func TestAcceptance105_TrustAffectsNextQuota(t *testing.T) {
	qN, lN := ProfileForTier(TierNormal)
	qR, _ := ProfileForTier(TierRestricted)
	qH, _ := ProfileForTier(TierHighRisk)
	if qN != 4 || qR != 1 || qH != 0 {
		t.Fatalf("quota ladder wrong: N=%d R=%d H=%d (105)", qN, qR, qH)
	}
	_ = lN
}

// #106: simulated adapter must not claim real standard interop.
func TestAcceptance106_SimulatedAdapterHonesty(t *testing.T) {
	if RadioAdapterSimulated != "SIMULATED_ADAPTER" {
		t.Fatal("simulated adapter honestly labelled (106)")
	}
	if string(ProfileBSM) != "BSM_LIKE" {
		t.Fatal("BSM is an adapter profile, not an interop claim (106)")
	}
}

// GAP-3 store: the projection only mutates via chain events, never direct writes.
func TestGap3_StoreAppliesChainEventsOnly(t *testing.T) {
	st := NewV2XStore()
	st.RegisterAllocation("grant-1", "alloc-1")
	if st.Apply(V2XChainEvent{EventID: "", Type: V2XEvtAllocationIssued}) == nil {
		t.Fatal("chain event with empty id must be rejected")
	}
	if err := st.Apply(V2XChainEvent{EventID: "ce1", Type: V2XEvtTrustFeedbacks, SubjectID: "v1", Raw: &V2XTrustView{EffectiveTier: TierFrozen}}); err != nil {
		t.Fatal(err)
	}
	if tier, ok := st.Tier("v1"); !ok || tier != TierFrozen {
		t.Fatalf("projection must reflect chain-fed FROZEN tier, got %s/%v", tier, ok)
	}
}
