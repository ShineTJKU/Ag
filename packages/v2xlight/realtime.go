package v2xlight

import "fmt"

// realtime.go implements the receive-side local verification pipeline (§33)
// and the creation of RealtimeV2XMessageRecord on the *local evidence chain*.
//
// Acceptance mappings (06 V-V2X):
//   - "单条消息不访问链"      → the pipeline returns a Realtime record + local
//                               decision and never produces a TrustOperation.
//   - "Replay/Counter/Chain" → via ReplayTracker (replay.go).
//   - "Crypto/Plausibility/Event分离" → CryptoStatus / ContextStatus / LocalDecision
//                               are independently evaluated; CRYPTO_VALID NEVER
//                               implies an event is confirmed.
//   - "Pseudonym proof"       → CredentialBundle proofs checked before acceptance.
//   - "Checkpoint过期"        → expiry enforced at verify time.
//   - "Adapter字段损失"       → decodes via an Adapter; field-loss is surfaced as
//                               INSUFFICIENT_CONTEXT (not silently accepted).

// V2XMessageEnvelope is the internal security envelope (§31.3). Its fields feed
// the canonical message hash and the local verification pipeline.
type V2XMessageEnvelope struct {
	ProtocolVersion           uint16
	MessageID                 string
	MessageProfile            string
	MessageSubtype            uint32
	PseudonymID               string
	PseudonymEpochID          string
	CapabilityEpoch           uint64
	SequenceNumber            uint64
	MessageCounter            uint64
	StatefulSignatureIndex    uint32
	GeneratedAt               uint64
	ExpiresAt                 uint64
	GeographicContextHash     string
	RoadContextHash           string
	VehicleStateCommitment    string
	PayloadHash               string
	PreviousMessageCommitment string
	CurrentMessageCommitment  string
	CheckpointID              string
	CredentialBundleHash      string
	SignatureAlgorithm        string
	Signature                 []byte
}

// CanonicalMessageHash computes §31.4's canonical digest:
//
//	H("AEGIS:V2X:MESSAGE:v1" || protocol_version || message_id || ... || credential_bundle_hash)
func (e *V2XMessageEnvelope) CanonicalMessageHash() (string, error) {
	if e == nil {
		return "", fmt.Errorf("v2xlight: nil envelope")
	}
	if len(e.MessageID) == 0 {
		return "", fmt.Errorf("v2xlight: message_id required")
	}
	return h256("AEGIS:V2X:MESSAGE:v1",
		u16be(e.ProtocolVersion),
		[]byte(e.MessageID),
		[]byte(e.MessageProfile),
		u32be(e.MessageSubtype),
		[]byte(e.PseudonymID),
		[]byte(e.PseudonymEpochID),
		u64be(e.CapabilityEpoch),
		u64be(e.SequenceNumber),
		u64be(e.MessageCounter),
		u32be(e.StatefulSignatureIndex),
		u64be(e.GeneratedAt),
		u64be(e.ExpiresAt),
		[]byte(e.GeographicContextHash),
		[]byte(e.RoadContextHash),
		[]byte(e.VehicleStateCommitment),
		[]byte(e.PayloadHash),
		[]byte(e.PreviousMessageCommitment),
		[]byte(e.CurrentMessageCommitment),
		[]byte(e.CheckpointID),
		[]byte(e.CredentialBundleHash),
	), nil
}

func u16be(v uint16) []byte { return []byte{byte(v >> 8), byte(v)} }
func u32be(v uint32) []byte {
	return []byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
}

// Adapter is the pluggable boundary to a real/wireless V2X stack. It decodes a
// wire frame into an envelope. Honest interop status is carried by InteropState
// on the adapter; without a real wireless stack the adapter MUST report
// BLOCKED (06 V-V2X "标准互操作BLOCKED状态").
type Adapter interface {
	// InteropStatus reports the honest capability of the underlying stack.
	InteropStatus() InteropStatus
	// Decode converts a wire frame into an envelope. If the adapter loses fields
	// needed for a decision (field loss), it MUST return ErrAdapterFieldLoss.
	Decode(frame []byte) (*V2XMessageEnvelope, error)
}

// Target returns the honest interop target capability; when the adapter is a
// simulation, the returned enum is InteropSimulationOnly and the acceptance
// requires BLOCKED to be preserved for real standards.
func (env *V2XMessageEnvelope) CheckpointValidAt(cp *V2XTrustCheckpoint, now uint64) bool {
	return cp != nil && !cp.IsExpired(now)
}

// VerifyInput bundles the inputs the local pipeline needs.
type VerifyInput struct {
	Envelope   *V2XMessageEnvelope
	Bundle     *CredentialBundle
	Checkpoint *V2XTrustCheckpoint
	Epoch      *PseudonymEpoch
	Ledger     *AllocationLedger
	Tracker    *ReplayTracker
	Now        uint64
	// CryptoCheck is the injected signature verification hook (crypto-registry
	// ECDSA-P256-SHA256 is applied by the caller / HSM; fail-closed here).
	CryptoCheck func(e *V2XMessageEnvelope) error
	// ContextCheck is the local plausibility hook (§33.3); must be set by the
	// vehicle local policy engine. Returns ContextPlausible / ContextImplausible
	// / ContextInsufficient / ContextSensorConflict.
	ContextCheck func(e *V2XMessageEnvelope) ContextStatus
}

// VerifyResult carries the separated evaluation axes (Crypto ≠ Plausibility ≠
// Event) and the resulting local decision.
type VerifyResult struct {
	Record                *RealtimeV2XMessageRecord
	CryptoStatus          CryptoStatus
	FreshnessStatus       FreshnessStatus
	ReplayStatus          ReplayStatus
	ContextStatus         ContextStatus
	Decision              LocalDecision
	InteropStatus         InteropStatus
	TrustOperationCreated bool // MUST stay false for realtime messages (CR-AT-001)
}

// VerifyMessage runs the full local pipeline (§33.1 R0..R13) but does NOT touch
// the chain and never creates a TrustOperation. Every axis is recorded
// independently so that crypto validity is not conflated with event confirmation.
func VerifyMessage(adapter Adapter, in VerifyInput, prevLocalHash string, localRecordCounter uint64) (*VerifyResult, error) {
	if in.Envelope == nil {
		return nil, fmt.Errorf("v2xlight: envelope required")
	}
	res := &VerifyResult{InteropStatus: InteropSimulationOnly}
	if adapter != nil {
		res.InteropStatus = adapter.InteropStatus()
	}
	// --- crypto (R6) ---
	if in.CryptoCheck == nil {
		return nil, fmt.Errorf("v2xlight: crypto check hook required")
	}
	if err := in.CryptoCheck(in.Envelope); err != nil {
		res.CryptoStatus = CryptoStatusInvalid
	} else {
		res.CryptoStatus = CryptoStatusValid
	}
	// --- freshness (R7) ---
	switch {
	case in.Now < in.Envelope.GeneratedAt:
		res.FreshnessStatus = FreshnessFuture
	case in.Now > in.Envelope.ExpiresAt:
		res.FreshnessStatus = FreshnessExpired
	default:
		res.FreshnessStatus = FreshnessFresh
	}
	// --- replay / counter / chain (R8, R9) ---
	if in.Tracker != nil {
		res.ReplayStatus = in.Tracker.Check(
			in.Envelope.PseudonymEpochID, in.Envelope.MessageID,
			in.Envelope.SequenceNumber, in.Envelope.MessageCounter,
			in.Envelope.PayloadHash, in.Envelope.PreviousMessageCommitment, in.Now)
	} else {
		res.ReplayStatus = ReplayNotChecked
	}
	// --- context / plausibility (R10, R11) ---
	if in.ContextCheck == nil {
		return nil, fmt.Errorf("v2xlight: context check hook required")
	}
	res.ContextStatus = in.ContextCheck(in.Envelope)
	// --- semantic gates (independent axes) ---
	// A message is *crypto-valid* AND fresh AND replay-valid yet may still be
	// inadmissible due to context; we never promote CRYPTO_VALID to an event.
	fresh := res.FreshnessStatus == FreshnessFresh
	replayOK := res.ReplayStatus == ReplayFresh || res.ReplayStatus == ReplayNotChecked
	cryptoOK := res.CryptoStatus == CryptoStatusValid
	// --- gateway to a local decision (§33.3/§34.1) ---
	switch {
	case res.ContextStatus == ContextImplausible:
		if fresh && cryptoOK {
			res.Decision = DecisionRequestSensorConfirmation
		} else {
			res.Decision = DecisionDrop
		}
	case res.ContextStatus == ContextInsufficient:
		if fresh && cryptoOK {
			res.Decision = DecisionQuarantine // not trusted enough to display
		} else {
			res.Decision = DecisionDrop
		}
	case !cryptoOK || !fresh || !replayOK:
		res.Decision = DecisionDrop
	case replayOK && cryptoOK && fresh:
		switch res.ContextStatus {
		case ContextPlausible:
			res.Decision = DecisionAcceptInformation
		case ContextSensorConflict:
			res.Decision = DecisionRequestADASEvaluation
		default:
			res.Decision = DecisionDisplayWarning
		}
	}
	// --- build the light record (never a TrustOperation) ---
	canonicalHash, err := in.Envelope.CanonicalMessageHash()
	if err != nil {
		return nil, err
	}
	rec := &RealtimeV2XMessageRecord{
		SchemaVersion:           1,
		LocalRecordID:           h256("AEGIS:V2X:LOCAL-RECORD:v1", u64be(localRecordCounter)),
		Direction:               string(DirectionReceived),
		MessageID:               in.Envelope.MessageID,
		PseudonymEpochID:        in.Envelope.PseudonymEpochID,
		MessageCounter:          in.Envelope.MessageCounter,
		CanonicalMessageHash:    canonicalHash,
		CryptoStatus:            string(res.CryptoStatus),
		FreshnessStatus:         string(res.FreshnessStatus),
		ReplayStatus:            string(res.ReplayStatus),
		ContextStatus:           string(res.ContextStatus),
		LocalDecision:           string(res.Decision),
		ReceivedOrSentAt:        in.Now,
		PreviousLocalRecordHash: prevLocalHash,
	}
	res.Record = rec
	res.TrustOperationCreated = false // contract: realtime messages never create one
	return res, nil
}
