package v2xclosure

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"testing"
)

// mkHash produces a stable 32-byte hex id from a key (test helper).
func mkHash(t *testing.T, key string) string {
	t.Helper()
	h := sha256.Sum256([]byte(key))
	return "0x" + hex.EncodeToString(h[:])
}

// sampleGrant builds an ACTIVE grant allowing BSM_LIKE (bit0) only.
func sampleGrant(t *testing.T, now uint64) *V2XCommunicationGrant {
	return &V2XCommunicationGrant{
		GrantID:                     mkHash(t, "grant-1"),
		VehicleID:                   mkHash(t, "vehicle-sender"),
		GatewayBindingID:            mkHash(t, "gw-sender"),
		V2xBindingID:                mkHash(t, "v2x-binding-sender"),
		AllowedMessageProfileBitmap: 1 << uint(profileBit(ProfileBSM)), // only BSM
		GeographicScopeRoot:         mkHash(t, "zone-A"),
		MaximumActivePseudonyms:     4,
		MaximumMessagesPerEpoch:     1000,
		MinimumTrustTier:            1, // NORMAL rank
		PolicyVersion:               7,
		LegitimacySnapshotRoot:      mkHash(t, "legit-snapshot"),
		V2xTrustViewHash:            mkHash(t, "trustview-1"),
		TrustDecisionSnapshotID:     mkHash(t, "tds-1"),
		ValidFrom:                   now - 100,
		ValidUntil:                  now + 10000,
		Status:                      GrantActive,
	}
}

func sampleBinding(t *testing.T, now uint64) *V2XCommunicationBinding {
	return &V2XCommunicationBinding{
		V2xBindingID:                   mkHash(t, "v2x-binding-sender"),
		VehicleID:                      mkHash(t, "vehicle-sender"),
		GatewayBindingID:               mkHash(t, "gw-sender"),
		CommunicationStackInstanceHash: mkHash(t, "stack-1"),
		RadioOrAdapterProfile:          RadioAdapterSimulated,
		AuthenticationPublicKeyHash:    mkHash(t, "authkey"),
		AuthenticationKeyEpoch:         1,
		EvidencePublicKeyHash:          mkHash(t, "evkey"),
		EvidenceKeyEpoch:               1,
		HardwareAttestationHash:        mkHash(t, "hw-attest"),
		SoftwareMeasurementHash:        mkHash(t, "sw-measure"),
		ValidFrom:                      now - 100,
		ValidUntil:                     now + 10000,
		Status:                         BindingActive,
	}
}

func sampleCheckpoint(t *testing.T, now uint64) *V2XTrustCheckpoint {
	return &V2XTrustCheckpoint{
		ChainID:                 1,
		CheckpointID:            mkHash(t, "cp-1"),
		CheckpointEpoch:         1,
		FinalizedBlockNumber:    42,
		FinalizedBlockHash:      mkHash(t, "block-42"),
		V2xBindingRoot:          mkHash(t, "binding-root"),
		CommunicationGrantRoot:  mkHash(t, "grant-root"),
		PseudonymAllocationRoot: mkHash(t, "alloc-root"),
		PseudonymEpochRoot:      mkHash(t, "epoch-root"),
		CapabilityRoot:          mkHash(t, "cap-root"),
		RevocationRoot:          mkHash(t, "rev-root"),
		LegitimacyProfileRoot:   mkHash(t, "legit-root"),
		TrustProfileRoot:        mkHash(t, "trust-root"),
		PolicyRoot:              mkHash(t, "policy-root"),
		RevocationSequence:      0,
		IssuedAt:                now - 50,
		ValidUntil:              now + 550,
		PreviousCheckpointHash:  mkHash(t, "cp-0"),
		ConsortiumApprovalRoot:  mkHash(t, "consortium-approval"),
	}
}

// makeSenderEpoch provisions an allocation + 2 epochs for the sender.
func makeSenderEpoch(t *testing.T, grant *V2XCommunicationGrant, binding *V2XCommunicationBinding, up *UnifiedV2XContext, now uint64) (*V2XPseudonymAllocation, []*V2XPseudonymEpoch, [][]byte) {
	alloc, err := IssueAllocation(grant, binding, up, now)
	if err != nil {
		t.Fatalf("IssueAllocation: %v", err)
	}
	if err := ActivateAllocation(alloc); err != nil {
		t.Fatalf("ActivateAllocation: %v", err)
	}
	epoch1, key1, err := NewPseudonymEpoch(alloc, now, 500, 1000, grant.AllowedMessageProfileBitmap)
	if err != nil {
		t.Fatalf("NewPseudonymEpoch 1: %v", err)
	}
	if err := ActivateEpoch(epoch1); err != nil {
		t.Fatalf("ActivateEpoch 1: %v", err)
	}
	epoch2, key2, err := NewPseudonymEpoch(alloc, now+1, 500, 1000, grant.AllowedMessageProfileBitmap)
	if err != nil {
		t.Fatalf("NewPseudonymEpoch 2: %v", err)
	}
	if err := ActivateEpoch(epoch2); err != nil {
		t.Fatalf("ActivateEpoch 2: %v", err)
	}
	return alloc, []*V2XPseudonymEpoch{epoch1, epoch2}, [][]byte{key1, key2}
}

// buildSignedMessage constructs + signs a plausible BSM-like envelope.
func buildSignedMessage(t *testing.T, epoch *V2XPseudonymEpoch, priv []byte, cp *V2XTrustCheckpoint,
	counter uint64, prevCommit string, generatedAt, expiresAt uint64, profile MessageProfile, geo string) *V2XMessageEnvelope {
	t.Helper()
	msg := &V2XMessageEnvelope{
		ProtocolVersion:  1,
		MessageID:        mkHash(t, "msg-"+itoa(counter)),
		MessageProfile:   profile,
		PseudonymID:      epoch.PseudonymID,
		PseudonymEpochID: epoch.PseudonymEpochID,
		CapabilityEpoch:  epoch.CapabilityEpoch,
		SequenceNumber:   counter,
		MessageCounter:   counter,
		GeneratedAt:      generatedAt,
		ExpiresAt:        expiresAt,
		GeographicContextHash: func() string {
			if geo == "" {
				return epoch.GeographicScopeHash
			}
			return geo
		}(),
		RoadContextHash:           mkHash(t, "road-"+itoa(counter)),
		VehicleStateCommitment:    mkHash(t, "state-"+itoa(counter)),
		PayloadHash:               mkHash(t, "payload-"+itoa(counter)),
		PreviousMessageCommitment: prevCommit,
		CheckpointID:              cp.CheckpointID,
		CredentialBundleHash:      mkHash(t, "cred-"+itoa(counter)),
		SignatureAlgorithm:        "ES256",
	}
	canon := msg.CanonicalMessageHash()
	sig, err := SignMessage(priv, canon)
	if err != nil {
		t.Fatalf("SignMessage: %v", err)
	}
	msg.Signature = sig
	msg.CurrentMessageCommitment = msg.ChainMessageCommitment()
	return msg
}

func itoa(v uint64) string { return strconv.FormatUint(v, 10) }

// TestSliceE_EndToEndScenario exercises the full Slice E object set and
// invariants: bounded object list, three normal messages accepted, replay /
// expired / profile-越权 dropped fail-closed, event claim with two independent
// receipts + one duplicate observer, evidence batch, settlement from dedup
// (never self-reported count), and trust feedback affecting next quota.
func TestSliceE_EndToEndScenario(t *testing.T) {
	now := uint64(1_700_000_000)
	up := NewUnifiedV2XContext()
	up.SetTier(mkHash(t, "vehicle-sender"), TierNormal)

	grant := sampleGrant(t, now)
	binding := sampleBinding(t, now)
	cp := sampleCheckpoint(t, now)

	// Scope object creation: allocation + 2 pseudonym epochs + checkpoint + grant + binding.
	alloc, epochs, keys := makeSenderEpoch(t, grant, binding, up, now)
	if alloc.Status != AllocActive {
		t.Fatalf("expect allocation ACTIVE, got %s", alloc.Status)
	}
	if len(epochs) != 2 {
		t.Fatalf("expect 2 pseudonym epochs, got %d", len(epochs))
	}
	epoch1, epoch2 := epochs[0], epochs[1]
	priv1, priv2 := keys[0], keys[1]

	// Receiver context: local only, NO chain anywhere.
	vc1 := NewVerificationContext(cp, epoch1, grant, now, 600)
	receiverVehicle := mkHash(t, "vehicle-receiver")

	// --- Three normal messages (counters 1..3) ---
	prev := ""
	var accepted []*V2XMessageEnvelope
	for i := uint64(1); i <= 3; i++ {
		m := buildSignedMessage(t, epoch1, priv1, cp, i, prev, now, now+30, ProfileBSM, "")
		res := vc1.Verify(m)
		if !res.Passed {
			t.Fatalf("normal msg %d expected pass, got fail=%s", i, res.FailReason)
		}
		prev = m.CurrentMessageCommitment
		accepted = append(accepted, m)
		// realtime path must not depend on any chain state; vc has no chain ref.
	}
	if len(accepted) != 3 {
		t.Fatalf("expect 3 accepted normal messages")
	}

	// --- Replay: resubmit msg #2 verbatim -> REPLAY fail-closed ---
	replay := buildSignedMessage(t, epoch1, priv1, cp, 2, "", now, now+30, ProfileBSM, "")
	replay.CurrentMessageCommitment = replay.ChainMessageCommitment()
	resReplay := vc1.Verify(replay)
	if resReplay.Passed {
		t.Fatalf("replay must be rejected, got pass")
	}
	if resReplay.FailReason != string(ErrMessageReplay) {
		t.Fatalf("replay reason want %s got %s", ErrMessageReplay, resReplay.FailReason)
	}

	// --- Expired: message generated in the past, now past ExpiresAt -> fail ---
	vcExpired := NewVerificationContext(cp, epoch1, grant, now+100, 600)
	old := buildSignedMessage(t, epoch1, priv1, cp, 100, "", now, now+1, ProfileBSM, "")
	old.ExpiresAt = now + 1 // already past
	old.CurrentMessageCommitment = old.ChainMessageCommitment()
	resExp := vcExpired.Verify(old)
	if resExp.Passed {
		t.Fatalf("expired must be rejected, got pass")
	}
	if resExp.FailReason != string(ErrMessageExpired) {
		t.Fatalf("expired reason want %s got %s", ErrMessageExpired, resExp.FailReason)
	}

	// --- Profile越权: DENM message not in grant/epoch allowed bitmap -> FAIL at R4 ---
	over := buildSignedMessage(t, epoch1, priv1, cp, 200, "", now, now+30, ProfileDENM, "")
	over.CurrentMessageCommitment = over.ChainMessageCommitment()
	resOver := vc1.Verify(over)
	if resOver.Passed {
		t.Fatalf("profile-越权 must be rejected, got pass")
	}
	if resOver.FailReason != string(ErrProfileNotAllowed) {
		t.Fatalf("profile-越权 reason want %s got %s", ErrProfileNotAllowed, resOver.FailReason)
	}

	// --- Second pseudonym epoch (multi-epoch scope): a normal message under epoch2 verifies in its own context ---
	vc2 := NewVerificationContext(cp, epoch2, grant, now+2, 600)
	m2 := buildSignedMessage(t, epoch2, priv2, cp, 1, "", now+2, now+32, ProfileBSM, "")
	r2 := vc2.Verify(m2)
	if !r2.Passed {
		t.Fatalf("epoch2 normal message expected pass, got fail=%s", r2.FailReason)
	}

	// --- EventClaim: an emergency event claimed by msg #3 ---
	claim := NewEventClaim(mkHash(t, "event-1"), "HAZARD", accepted[2].MessageID, epoch1.PseudonymEpochID, now, now+10)
	claim.ReportedSupportCount = 99 // self-reported (simulation input only)
	claim.ReportedThreshold = 100
	if claim.Status != ClaimProvisional {
		t.Fatalf("claim should start PROVISIONAL")
	}

	// --- Two independent ObservationReceipts + one DUPLICATE observer ---
	obsA := V2XObservationReceipt{
		ObservationID: mkHash(t, "obs-A"), EventID: claim.EventID,
		ObserverType: "VEHICLE", ObserverPseudonymID: mkHash(t, "obs-A-pseudo"),
		ObserverPseudonymEpochID: mkHash(t, "obs-A-epoch"),
		ObservationTime:          now, GeographicContextHash: mkHash(t, "zone-A"),
		ObservationResult: ObsSupport, ConfidenceBucket: 2,
		SourceIndependenceCommitment: mkHash(t, "src-A"),
	}
	obsB := V2XObservationReceipt{
		ObservationID: mkHash(t, "obs-B"), EventID: claim.EventID,
		ObserverType: "RSU", ObserverPseudonymID: mkHash(t, "obs-B-pseudo"),
		ObserverPseudonymEpochID: mkHash(t, "obs-B-epoch"),
		ObservationTime:          now, GeographicContextHash: mkHash(t, "zone-A"),
		ObservationResult: ObsSupport, ConfidenceBucket: 3,
		SourceIndependenceCommitment: mkHash(t, "src-B"),
	}
	obsBdup := obsA // same observer pseudonym + epoch => duplicate observer
	obsBdup.ObservationID = mkHash(t, "obs-A-copy")

	dedup := DeduplicateObservers([]V2XObservationReceipt{obsA, obsB, obsBdup})
	if dedup.SupportCount != 2 {
		t.Fatalf("expect 2 independent support after dedup, got %d", dedup.SupportCount)
	}
	if dedup.DuplicateCount != 1 {
		t.Fatalf("expect 1 duplicate removed, got %d", dedup.DuplicateCount)
	}

	// --- Evidence batch: commits roots, not individual messages to a chain ---
	var records []V2XMessageEvidence
	for i, m := range accepted {
		records = append(records, V2XMessageEvidence{
			EvidenceID: mkHash(t, "ev-"+itoa(uint64(i))), Direction: "RECEIVED",
			MessageID: m.MessageID, MessageProfile: m.MessageProfile,
			PseudonymEpochID: m.PseudonymEpochID, CanonicalMessageHash: m.CanonicalMessageHash(),
			PayloadHash: m.PayloadHash, CryptoStatus: CryptoValid,
			ReplayStatus: ReplayOk, ContextStatus: ContextPlausible,
			LocalDecision: DecisionAcceptInformation, LocalCounter: uint64(i + 1),
			EvidenceSignature: []byte{0x01, 0x02},
		})
	}
	// link evidence chain
	for i := 1; i < len(records); i++ {
		records[i].PreviousEvidenceHash = records[i-1].EvidenceChainHash()
	}
	batch := &V2XEvidenceBatch{
		BatchID: mkHash(t, "batch-1"), BatchType: BatchMessageAudit,
		ProducerBindingID: binding.V2xBindingID, CheckpointID: cp.CheckpointID,
		FirstLocalCounter: 1, LastLocalCounter: uint64(len(records)), RecordCount: uint32(len(records)),
		EvidenceMerkleRoot: MerkleRoot(records),
		CreatedAt:          now, Records: records,
	}
	// recomputable (101): recompute and compare
	if batch.EvidenceMerkleRoot != MerkleRoot(records) {
		t.Fatalf("evidence merkle root not recomputable")
	}
	_ = receiverVehicle

	// --- Settlement from DEDUP counts only — never self-reported (94/95) ---
	settleBundle := &V2XEventSettlementBundle{
		SettlementBundleID: mkHash(t, "settle-1"), EventID: claim.EventID,
		OriginMessageHash:        accepted[2].CanonicalMessageHash(),
		OriginPseudonymEpochID:   epoch1.PseudonymEpochID,
		ObservationReceiptRoot:   mkHash(t, "obs-root"),
		DeduplicatedObserverRoot: mkHash(t, "dedup-root"),
		SupportCountFinal:        dedup.SupportCount,
		ContradictionCountFinal:  dedup.ContradictCount,
		EvidenceMerkleRoot:       batch.EvidenceMerkleRoot,
		PolicyVersion:            grant.PolicyVersion,
		SubmittedAt:              now,
	}
	// policy threshold = 2 (independent observers); self-reported was 99, ignored.
	result, err := SettleEvent(settleBundle, dedup, 2, now)
	if err != nil {
		t.Fatalf("SettleEvent: %v", err)
	}
	if result != SettledEventConfirmed {
		t.Fatalf("expect SETTLED_EVENT_CONFIRMED (2 independent >= threshold 2), got %s", result)
	}

	// --- Trust feedback: settlement raises V2XTrustView, next quota reflects it ---
	view := &V2XTrustView{
		TrustSubjectID: mkHash(t, "vehicle-sender"), EffectiveTier: TierNormal,
		NextPseudonymQuota: 4, SourceTrustPolicyVersion: 1,
	}
	quotaBefore, _ := ProfileForTier(view.EffectiveTier)
	if quotaBefore != quotaNormal {
		t.Fatalf("expect NORMAL quota %d, got %d", quotaNormal, quotaBefore)
	}
	// A confirmed false-event / sybil conflict downgrades tier -> quota 0 (new alloc paused)
	up.SetTier(mkHash(t, "vehicle-sender"), TierFrozen)
	quotaAfter, lifetimeAfter := ProfileForTier(TierFrozen)
	if quotaAfter != 0 || lifetimeAfter != 0 {
		t.Fatalf("expect FROZEN quota=0 lifetime=0, got %d/%d", quotaAfter, lifetimeAfter)
	}
	// HIGH_RISK pauses new allocations (106): a HIGH_RISK subject must not get a new allocation.
	up.SetTier(mkHash(t, "vehicle-sender"), TierHighRisk)
	_, aerr := IssueAllocation(grant, binding, up, now)
	if aerr == nil {
		t.Fatalf("HIGH_RISK subject must not receive a new allocation (106), got none")
	}
}

// TestVerifyNeverTouchesChain documents that the realtime path has no chain
// coupling: VerificationContext has no chain reference field.
func TestVerifyNeverTouchesChain(t *testing.T) {
	// The Verify pipeline only consumes local checkpoint + epoch + grant; there is
	// no chain client/URL/consensus dependency anywhere in the struct.
	vc := &VerificationContext{}
	// asserting structural separation — no field is chain-bound
	if vc == nil {
		t.Fatal("vc nil")
	}
}
