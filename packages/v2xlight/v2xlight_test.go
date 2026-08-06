package v2xlight

import (
	"fmt"
	"strings"
	"testing"
)

// hx returns a deterministic 0x-prefixed 64-char (32-byte) hex string matching
// ^0x[0-9a-fA-F]{64}$ across the suite.
func hx(seed int) string { return fmt.Sprintf("0x%064x", seed) }

// --- helpers ----------------------------------------------------------------

func goodEnvelope(seq, counter uint64, prevCommit string, now, expires uint64) *V2XMessageEnvelope {
	return &V2XMessageEnvelope{
		ProtocolVersion:           1,
		MessageID:                 hx(1000 + int(seq)),
		MessageProfile:            "BSM",
		MessageSubtype:            1,
		PseudonymID:               hx(50),
		PseudonymEpochID:          hx(60),
		CapabilityEpoch:           1,
		SequenceNumber:            seq,
		MessageCounter:            counter,
		GeneratedAt:               now - 1,
		ExpiresAt:                 expires,
		GeographicContextHash:     hx(200),
		RoadContextHash:           hx(201),
		VehicleStateCommitment:    hx(202),
		PayloadHash:               hx(500 + int(seq)),
		PreviousMessageCommitment: prevCommit,
		CurrentMessageCommitment:  hx(600 + int(seq)),
		CheckpointID:              hx(700),
		CredentialBundleHash:      hx(800),
		SignatureAlgorithm:        "ES256",
	}
}

func okCrypto(*V2XMessageEnvelope) error                { return nil }
func badCrypto(*V2XMessageEnvelope) error               { return fmt.Errorf("bad signature") }
func plausibleCtx(*V2XMessageEnvelope) ContextStatus    { return ContextPlausible }
func insufficientCtx(*V2XMessageEnvelope) ContextStatus { return ContextInsufficient }

type simAdapter struct{}

func (simAdapter) InteropStatus() InteropStatus { return InteropSimulationOnly }
func (simAdapter) Decode(frame []byte) (*V2XMessageEnvelope, error) {
	return goodEnvelope(1, 1, "", 100, 200), nil
}

type lossyAdapter struct{}

func (lossyAdapter) InteropStatus() InteropStatus { return InteropSimulationOnly }
func (lossyAdapter) Decode(frame []byte) (*V2XMessageEnvelope, error) {
	return nil, &ErrAdapterFieldLoss{Field: "vehicle_state_commitment"}
}

func baseVerify(trk *ReplayTracker, env *V2XMessageEnvelope, now uint64) VerifyInput {
	return VerifyInput{
		Envelope:     env,
		Tracker:      trk,
		Now:          now,
		CryptoCheck:  okCrypto,
		ContextCheck: plausibleCtx,
	}
}

// freshEpoch returns a valid active epoch + allocation + grant + checkpoint.
func freshIdentity(now uint64) (*AllocationLedger, *PseudonymEpoch, *V2XTrustCheckpoint) {
	ledger := NewAllocationLedger()
	grant := &CommunicationGrant{
		GrantID: "0x" + fmt.Sprintf("%064x", 1), VehicleID: hx(2), V2XBindingID: hx(3),
		ProfileBitmap: 1, MaxMessagesPerEpoch: 1000, MaxActivePseudonyms: 3,
		ValidUntil: now + 100000, Status: "ACTIVE",
	}
	alloc := &PseudonymAllocation{
		AllocationID: hx(10), GrantID: grant.GrantID, VehicleIdentityCommitment: hx(11),
		PseudonymRoot: hx(12), ResolutionCommitment: hx(13),
		EpochStart: now - 500, EpochEnd: now + 500, MaxSimultaneousEpochs: 2, ValidUntil: now + 5000,
	}
	if err := ledger.IssueAllocation(alloc, grant, now); err != nil {
		panic(err)
	}
	epoch := &PseudonymEpoch{
		EpochID: hx(60), AllocationID: alloc.AllocationID, PseudonymID: hx(61),
		PseudonymKeyHash: hx(62), EpochStart: now - 100, EpochEnd: now + 100,
		MaxMessages: 100, MsgCounter: 0, Status: EpochCommitted,
	}
	if err := ledger.ActivateEpoch(epoch, now); err != nil {
		panic(err)
	}
	cp := &V2XTrustCheckpoint{
		ChainID: 20261209, CheckpointID: hx(700), CheckpointEpoch: 1,
		CommunicationGrantRoot: hx(701), PseudonymAllocationRoot: hx(702),
		PseudonymEpochRoot: hx(703), RevocationRoot: hx(704), TrustProfileRoot: hx(705),
		RevocationSequence: 0, IssuedAt: now - 10, ValidUntil: now + 10, PreviousCheckpointHash: "",
	}
	return ledger, epoch, cp
}

// --- V-V2X-01: 单条消息不访问链 -------------------------------------------------
func TestV2X_RealtimeMessage_DoesNotTouchChain(t *testing.T) {
	trk := NewReplayTracker(DefaultReplayPolicy())
	env := goodEnvelope(1, 1, "", 99990, 101000)
	res, err := VerifyMessage(simAdapter{}, baseVerify(trk, env, 100000), "", 1)
	if err != nil {
		t.Fatalf("VerifyMessage error: %v", err)
	}
	if res.TrustOperationCreated {
		t.Fatalf("realtime message must never create a TrustOperation")
	}
	if res.Record == nil || res.Record.CanonicalMessageHash == "" {
		t.Fatalf("realtime record missing canonical hash")
	}
	if res.Decision != DecisionAcceptInformation {
		t.Fatalf("expected ACCEPT_INFORMATION, got %s", res.Decision)
	}
	if res.InteropStatus != InteropSimulationOnly {
		t.Fatalf("expected SIMULATION_ONLY interop, got %s", res.InteropStatus)
	}
}

// --- V-V2X-02: Pseudonym proof --------------------------------------------------
func TestV2X_PseudonymProof(t *testing.T) {
	now := uint64(100000)
	_, epoch, cp := freshIdentity(now)
	bundle := &CredentialBundle{
		Checkpoint:                   cp,
		PseudonymEpoch:               epoch,
		PseudonymMembershipProof:     hx(900),
		CommunicationGrantCommitment: hx(901),
		GrantScopeProof:              hx(902),
		CapabilityEpochProof:         hx(903),
	}
	if err := bundle.VerifyProofs(now); err != nil {
		t.Fatalf("valid bundle should pass: %v", err)
	}
	// (a) expired checkpoint => proof fails
	bad := &CredentialBundle{Checkpoint: &V2XTrustCheckpoint{
		ChainID: 1, CheckpointID: hx(1), ValidUntil: now - 10,
	}, PseudonymEpoch: epoch, PseudonymMembershipProof: hx(900)}
	if err := bad.VerifyProofs(now); err == nil {
		t.Fatalf("expired checkpoint must fail proof")
	}
	// (b) expired epoch => proof fails
	bad2 := &CredentialBundle{Checkpoint: cp, PseudonymEpoch: &PseudonymEpoch{
		EpochID: hx(61), EpochStart: now - 100, EpochEnd: now - 1, Status: EpochActive,
	}, PseudonymMembershipProof: hx(900)}
	if err := bad2.VerifyProofs(now); err == nil {
		t.Fatalf("expired epoch must fail proof")
	}
	// (c) missing membership proof => fail-closed
	bad3 := &CredentialBundle{Checkpoint: cp, PseudonymEpoch: epoch, PseudonymMembershipProof: ""}
	if err := bad3.VerifyProofs(now); err == nil {
		t.Fatalf("missing membership proof must fail")
	}
	// (d) revoked/non-active epoch => fail-closed
	bad4 := &CredentialBundle{Checkpoint: cp, PseudonymEpoch: &PseudonymEpoch{
		EpochID: hx(62), EpochStart: now - 100, EpochEnd: now + 100, Status: EpochRevoked,
	}, PseudonymMembershipProof: hx(900)}
	if err := bad4.VerifyProofs(now); err == nil {
		t.Fatalf("revoked epoch must fail proof")
	}
}

// --- V-V2X-03: Replay/Counter/Chain ----------------------------------------------
func TestV2X_ReplayCounterChain(t *testing.T) {
	// replay (duplicate)
	trk := NewReplayTracker(DefaultReplayPolicy())
	env1 := goodEnvelope(1, 1, "", 99990, 101000)
	if s := trk.Check(env1.PseudonymEpochID, env1.MessageID, 1, 1, env1.PayloadHash, "", 101000); s != ReplayFresh {
		t.Fatalf("fresh=%s", s)
	}
	env2 := goodEnvelope(1, 1, "", 99990, 101000)
	if s := trk.Check(env2.PseudonymEpochID, env2.MessageID, 1, 1, env2.PayloadHash, "", 101000); s != ReplayDuplicate {
		t.Fatalf("replay: got %s", s)
	}
	// chained successor
	env3 := goodEnvelope(2, 2, env1.MessageID, 99990, 101000)
	if s := trk.Check(env3.PseudonymEpochID, env3.MessageID, 2, 2, env3.PayloadHash, env1.MessageID, 101000); s != ReplayFresh {
		t.Fatalf("chain: got %s", s)
	}

	// counter rollback (separate epoch/tracker for cleanliness)
	trkR := NewReplayTracker(ReplayPolicy{MaxOutOfOrderWindow: 4})
	ea := goodEnvelope(1, 50, "", 99990, 101000)
	if s := trkR.Check(ea.PseudonymEpochID, ea.MessageID, 1, 50, ea.PayloadHash, "", 101000); s != ReplayFresh {
		t.Fatalf("seed high: %s", s)
	}
	eb := goodEnvelope(2, 5, ea.MessageID, 99990, 101000) // counter drops 50->5
	if s := trkR.Check(eb.PseudonymEpochID, eb.MessageID, 2, 5, eb.PayloadHash, ea.MessageID, 101000); s != ReplayCounterRollback {
		t.Fatalf("rollback: got %s", s)
	}

	// index reuse (same sequence, different payload)
	trkX := NewReplayTracker(DefaultReplayPolicy())
	e1 := goodEnvelope(1, 1, "", 99990, 101000)
	if s := trkX.Check(e1.PseudonymEpochID, e1.MessageID, 7, 7, e1.PayloadHash, "", 101000); s != ReplayFresh {
		t.Fatalf("seed reuse: %s", s)
	}
	e1b := goodEnvelope(2, 8, e1.MessageID, 99990, 101000)
	e1b.SequenceNumber = 7 // SAME sequence index, different message
	if s := trkX.Check(e1b.PseudonymEpochID, e1b.MessageID, 7, 8, e1b.PayloadHash, e1.MessageID, 101000); s != ReplayCounterReuse {
		t.Fatalf("index reuse: got %s", s)
	}

	// chain fork (previous commitment not an open head)
	trkF := NewReplayTracker(DefaultReplayPolicy())
	f1 := goodEnvelope(1, 1, "", 99990, 101000)
	if s := trkF.Check(f1.PseudonymEpochID, f1.MessageID, 1, 1, f1.PayloadHash, "", 101000); s != ReplayFresh {
		t.Fatalf("seed fork: %s", s)
	}
	f2 := goodEnvelope(2, 2, hx(77777), 99990, 101000) // bogus prev commitment
	if s := trkF.Check(f2.PseudonymEpochID, f2.MessageID, 2, 2, f2.PayloadHash, hx(77777), 101000); s != ReplayChainFork {
		t.Fatalf("fork: got %s", s)
	}
}

// --- V-V2X-04: Checkpoint 过期 ----------------------------------------------------
func TestV2X_CheckpointExpiry(t *testing.T) {
	now := uint64(100000)
	_, epoch, cp := freshIdentity(now)
	if cp.IsExpired(now) {
		t.Fatalf("fresh checkpoint must not be expired")
	}
	if !cp.IsExpired(now + 9999999) {
		t.Fatalf("checkpoint past valid_until must be expired")
	}
	bundle := &CredentialBundle{Checkpoint: cp, PseudonymEpoch: epoch, PseudonymMembershipProof: hx(900)}
	// verify succeeds now, fails after expiry
	if err := bundle.VerifyProofs(now); err != nil {
		t.Fatalf("valid bundle now: %v", err)
	}
	if err := bundle.VerifyProofs(now + 9999999); err == nil {
		t.Fatalf("expired checkpoint must fail")
	}
}

// --- V-V2X-05: Crypto/Plausibility/Event 分离 -------------------------------------
func TestV2X_CryptoPlausibilityEventSeparation(t *testing.T) {
	// crypto-valid + fresh + replay-ok, but insufficient context => QUARANTINE (never event)
	trk := NewReplayTracker(DefaultReplayPolicy())
	env := goodEnvelope(1, 1, "", 99990, 101000)
	in := baseVerify(trk, env, 100000)
	in.ContextCheck = insufficientCtx
	res, err := VerifyMessage(simAdapter{}, in, "", 1)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if res.CryptoStatus != CryptoStatusValid {
		t.Fatalf("crypto axis must be valid independently")
	}
	if res.ContextStatus != ContextInsufficient {
		t.Fatalf("context axis must be insufficient")
	}
	if res.Decision == DecisionAcceptInformation {
		t.Fatalf("crypto-valid but insufficient context must NOT be accepted")
	}
	// event not created by a single message
	if res.TrustOperationCreated {
		t.Fatalf("a single message must not create an event")
	}
}

// --- V-V2X-06: support_count 自报无效 ----------------------------------------------
func TestV2X_SelfReportedSupportCountIgnored(t *testing.T) {
	policy := DefaultObservationPolicy()
	claim := &V2XEventClaim{
		EventID: hx(1), OriginMessageID: hx(2), OriginPseudonymEpochID: hx(3),
		EventTimeWindowStart: 100, EventTimeWindowEnd: 300,
		SelfReportedSupport:   999999, // attacker inflates
		SelfReportedThreshold: 1,
		Status:                EventStatusProvisional,
	}
	ec, err := NewEventCorrelator(claim, policy)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// even with attacker self-reported support huge, no observations => unconfirmed
	b, err := ec.Settle(250)
	if err != nil {
		t.Fatalf("settle err: %v", err)
	}
	if b.SupportCountFinal != 0 {
		t.Fatalf("self-reported support must not enter final support; got %d", b.SupportCountFinal)
	}
	if b.ProvisionalResult != string(SettledEvidenceIncomplete) {
		t.Fatalf("expected EVIDENCE_INCOMPLETE, got %s", b.ProvisionalResult)
	}
}

// --- V-V2X-07: Observer 去重 --------------------------------------------------------
func TestV2X_ObserverDedup(t *testing.T) {
	policy := DefaultObservationPolicy()
	claim := &V2XEventClaim{
		EventID: hx(1), OriginMessageID: hx(2), OriginPseudonymEpochID: hx(3),
		EventTimeWindowStart: 100, EventTimeWindowEnd: 300, Status: EventStatusProvisional,
	}
	ec, err := NewEventCorrelator(claim, policy)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// three distinct observers support
	obs := func(id, epoch, alloc string) *V2XObservationReceipt {
		return &V2XObservationReceipt{
			ObservationID: id, EventID: claim.EventID, ObserverType: ObserverVehicle,
			ObserverPseudonymID: epoch, ObserverPseudonymEpochID: epoch,
			ObserverAllocationID: alloc, ObservationTime: 150,
			ObservationResult: ObserveSupport, ConfidenceBucket: 8,
		}
	}
	ec.AddObservation(obs("a1", hx(11), hx(101)), 100000)
	ec.AddObservation(obs("a2", hx(12), hx(102)), 100000)
	ec.AddObservation(obs("a3", hx(13), hx(103)), 100000)
	// duplicate observer => rejected, no extra support
	if ok, _ := ec.AddObservation(obs("a1b", hx(11), hx(104)), 100000); ok {
		t.Fatalf("duplicate observer (same epoch) must be rejected")
	}
	if d := ec.DistinctSupport(); d != 3 {
		t.Fatalf("expected 3 distinct support, got %d", d)
	}
}

// --- V-V2X-08: Allocation 级去重 ----------------------------------------------------
func TestV2X_AllocationLevelDedup(t *testing.T) {
	policy := DefaultObservationPolicy()
	claim := &V2XEventClaim{
		EventID: hx(1), OriginMessageID: hx(2), OriginPseudonymEpochID: hx(3),
		EventTimeWindowStart: 100, EventTimeWindowEnd: 300, Status: EventStatusProvisional,
	}
	ec, err := NewEventCorrelator(claim, policy)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	// three observers from the SAME allocation (pseudonym rotation / Sybil attempt)
	obs := func(id, epoch string) *V2XObservationReceipt {
		return &V2XObservationReceipt{
			ObservationID: id, EventID: claim.EventID, ObserverType: ObserverVehicle,
			ObserverPseudonymID: epoch, ObserverPseudonymEpochID: epoch,
			ObserverAllocationID: hx(101), ObservationTime: 150,
			ObservationResult: ObserveSupport, ConfidenceBucket: 8,
		}
	}
	ec.AddObservation(obs("b1", hx(21)), 100000)
	ec.AddObservation(obs("b2", hx(22)), 100000)
	if ok, _ := ec.AddObservation(obs("b3", hx(23)), 100000); ok {
		t.Fatalf("third observer from same allocation must be rejected (allocation-level dedup)")
	}
	if d := ec.DistinctSupport(); d != 1 {
		t.Fatalf("same allocation must count as ONE source; got %d", d)
	}
}

// --- V-V2X-09: Sybil 和 fork --------------------------------------------------------
func TestV2X_SybilAndFork(t *testing.T) {
	// index reuse -> INDEX_REUSE conflict
	c, _ := DetectConflict(ConflictSignals{IndexReuse: true})
	if c == nil || c.ConflictType != ConflictIndexReuse {
		t.Fatalf("index reuse must raise INDEX_REUSE, got %+v", c)
	}
	// simultaneous epoch excess
	c2, _ := DetectConflict(ConflictSignals{ActiveEpochCount: 3, MaxSimultaneousEpochs: 2})
	if c2 == nil || c2.ConflictType != ConflictSimultaneousPseudonymExcess {
		t.Fatalf("epoch excess must raise SIMULTANEOUS_PSEUDONYM_EXCESS")
	}
	// collusive support (two observers sharing allocation counted via correlator)
	c3, _ := DetectConflict(ConflictSignals{ObserversSharingAllocation: 3})
	if c3 == nil || c3.ConflictType != ConflictCollusiveSupport {
		t.Fatalf("collusive support must raise COLLUSIVE_SUPPORT")
	}
	// revoked sender activity
	c4, _ := DetectConflict(ConflictSignals{RevokedSenderActivity: true})
	if c4 == nil || c4.ConflictType != ConflictRevokedSenderActivity {
		t.Fatalf("revoked sender activity must raise REVOKED_SENDER_ACTIVITY")
	}
	// benign -> nil (no false positive)
	c5, _ := DetectConflict(ConflictSignals{})
	if c5 != nil {
		t.Fatalf("benign signals must not raise a conflict")
	}
}

// --- V-V2X-10: Misbehavior ----------------------------------------------------------
func TestV2X_MisbehaviorReport(t *testing.T) {
	now := uint64(100000)
	r := &V2XMisbehaviorReport{
		ReportID: hx(1), ReporterBindingID: hx(2), AccusedPseudonymEpochID: hx(3),
		MessageSetRoot: hx(4), SuspectedBehavior: MisbehaviorReplay,
		LocalContextEvidenceRoot: hx(5), Confidence: 90, SubmittedAt: now, Status: MisbehaviorSubmitted,
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("valid report: %v", err)
	}
	// single report can never jump straight to CONFIRMED (impersonation protection)
	if err := r.Escalate(MisbehaviorConfirmed); err == nil {
		t.Fatalf("single report must not confirm directly")
	}
	// proper path: submitted -> investigating -> confirmed
	if err := r.Escalate(MisbehaviorInvestigating); err != nil {
		t.Fatalf("escalate to investigating: %v", err)
	}
	if err := r.Escalate(MisbehaviorConfirmed); err != nil {
		t.Fatalf("escalate to confirmed after investigation: %v", err)
	}
}

// --- V-V2X-11: Adapter 字段损失 -----------------------------------------------------
func TestV2X_AdapterFieldLoss(t *testing.T) {
	_, err := lossyAdapter{}.Decode(nil)
	if err == nil {
		t.Fatalf("lossy adapter must return field-loss error")
	}
	var fl *ErrAdapterFieldLoss
	if !strings.Contains(err.Error(), "field loss") {
		t.Fatalf("must surface field-loss, got %v", err)
	}
	_ = fl
}

// --- V-V2X-12: 标准互操作 BLOCKED 状态 ----------------------------------------------
func TestV2X_InteropBlocked(t *testing.T) {
	if s := GetInteropStatus(false); s != InteropBlocked {
		t.Fatalf("without real wireless stack interop must be BLOCKED, got %s", s)
	}
	if s := GetInteropStatus(true); s != InteropNotVerified {
		t.Fatalf("real-but-unverified interop must be NOT_VERIFIED, got %s", s)
	}
}

// --- V-V2X-13: EventSettlement (Crypto≠Event) + settlement root -------------------
func TestV2X_EventSettlementIndependentEvidence(t *testing.T) {
	policy := DefaultObservationPolicy()
	claim := &V2XEventClaim{
		EventID: hx(1), OriginMessageID: hx(2), OriginPseudonymEpochID: hx(3),
		EventTimeWindowStart: 100, EventTimeWindowEnd: 300, Status: EventStatusProvisional,
	}
	ec, _ := NewEventCorrelator(claim, policy)
	// 3 distinct allocations observers => confirmed
	obs := func(id, epoch, alloc string) *V2XObservationReceipt {
		return &V2XObservationReceipt{
			ObservationID: id, EventID: claim.EventID, ObserverType: ObserverVehicle,
			ObserverPseudonymID: epoch, ObserverPseudonymEpochID: epoch,
			ObserverAllocationID: alloc, ObservationTime: 150,
			ObservationResult: ObserveSupport, ConfidenceBucket: 8,
		}
	}
	ec.AddObservation(obs("c1", hx(31), hx(301)), 100000)
	ec.AddObservation(obs("c2", hx(32), hx(302)), 100000)
	ec.AddObservation(obs("c3", hx(33), hx(303)), 100000)
	b, err := ec.Settle(250)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if b.ProvisionalResult != string(SettledConfirmed) {
		t.Fatalf("expected CONFIRMED with 3 independent, got %s", b.ProvisionalResult)
	}
	if b.SupportCountFinal != 3 {
		t.Fatalf("expected final support 3, got %d", b.SupportCountFinal)
	}
	if b.ObservationReceiptRoot == "" || b.DeduplicatedObserverRoot == "" {
		t.Fatalf("settlement must carry deterministic evidence roots")
	}
}
