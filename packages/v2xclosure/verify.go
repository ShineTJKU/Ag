package v2xclosure

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"math/big"
)

// ---------------------------------------------------------------------------
// 33.1 Receive-side local verification pipeline (R0-R13). Fail-closed: any of
// pseudonym proof / capability / signature / freshness / replay / message
// scope / local counter chain failing drops the message (41.4).
// ---------------------------------------------------------------------------

// VerifyResult captures the per-stage result of the receive pipeline.
type VerifyResult struct {
	Envelope   *V2XMessageEnvelope
	Stage      string // highest R-stage reached
	Evt        string // R0..R13 label
	Crypto     CryptoStatus
	Freshness  FreshnessStatus
	Replay     ReplayStatus
	Sequence   SequenceStatus
	Context    ContextStatus
	Decision   LocalDecision
	FailReason string // §41 error code literal when fail-closed (or "" if pass)
	Passed     bool
}

// VerificationContext bundles everything a receiver needs to verify offline.
type VerificationContext struct {
	Checkpoint             *V2XTrustCheckpoint
	Epoch                  *V2XPseudonymEpoch
	Grant                  *V2XCommunicationGrant
	PolicyMaxCheckpointAge uint64
	PolicyVersion          uint32
	Now                    uint64
	// receiver-side replay state
	SeenReplay map[ReplayKey]bool
	MaxCounter map[string]uint64 // epoch_id -> max message_counter seen
	ChainHeads map[string]string // epoch_id -> current chain commitment
}

// NewVerificationContext returns a fresh receiver context (empty replay state).
func NewVerificationContext(cp *V2XTrustCheckpoint, epoch *V2XPseudonymEpoch, grant *V2XCommunicationGrant, now, policyMaxAge uint64) *VerificationContext {
	return &VerificationContext{
		Checkpoint:             cp,
		Epoch:                  epoch,
		Grant:                  grant,
		PolicyMaxCheckpointAge: policyMaxAge,
		PolicyVersion:          1,
		Now:                    now,
		SeenReplay:             map[ReplayKey]bool{},
		MaxCounter:             map[string]uint64{},
		ChainHeads:             map[string]string{},
	}
}

// Verify runs R0-R12 and returns a fail-closed result. It NEVER touches the
// chain (26.2): all inputs come from the local checkpoint + credential bundle.
func (vc *VerificationContext) Verify(msg *V2XMessageEnvelope) VerifyResult {
	if msg == nil {
		return VerifyResult{Decision: DecisionDrop, Passed: false, FailReason: string(ErrBindingUnknown), Evt: "R0_MESSAGE_RECEIVED"}
	}
	// R1 STRUCTURE_VALID
	if msg.MessageID == "" || msg.PseudonymEpochID == "" || msg.MessageProfile == "" {
		return vc.done(msg, "R1", "", DecisionDrop, string(ErrBindingUnknown))
	}
	if msg.PayloadHash == "" {
		return vc.done(msg, "R1", "", DecisionDrop, string(ErrPayloadHashMismatch))
	}

	// R2 CHECKPOINT_ACCEPTED
	if vc.Checkpoint == nil || !vc.Checkpoint.Valid(vc.Now, vc.PolicyMaxCheckpointAge) {
		return vc.done(msg, "R2", "", DecisionDrop, string(ErrCheckpointExpired))
	}

	// R3 PSEUDONYM_PROOF_VALID (epoch exists, active, membership binds)
	if vc.Epoch == nil || vc.Epoch.PseudonymEpochID != msg.PseudonymEpochID {
		return vc.done(msg, "R3", "", DecisionDrop, string(ErrEpochUnknown))
	}
	if vc.Epoch.Status != EpochActive {
		return vc.done(msg, "R3", "", DecisionDrop, string(ErrEpochRevoked))
	}
	if vc.Epoch.ValidFrom > msg.GeneratedAt || msg.GeneratedAt > vc.Epoch.ValidUntil {
		return vc.done(msg, "R3", "", DecisionDrop, string(ErrEpochScopeMismatch))
	}

	// R4 CAPABILITY_VALID (message profile allowed by epoch + grant)
	if !vc.profileAllowed(msg.MessageProfile) {
		return vc.done(msg, "R4", "", DecisionDrop, string(ErrProfileNotAllowed))
	}
	if vc.Grant == nil || vc.Grant.Status != GrantActive {
		return vc.done(msg, "R4", "", DecisionDrop, string(ErrGrantNotActive))
	}

	// R6 SIGNATURE_VALID: verify ECDSA(P256) over canonical hash with epoch pubkey.
	if !verifyECDSASig(vc.Epoch.PseudonymPublicKey, msg.CanonicalMessageHash(), msg.Signature) {
		return vc.done(msg, "R6", "", DecisionDrop, string(ErrSignatureInvalid))
	}

	// R7 FRESHNESS_VALID
	if msg.GeneratedAt > msg.ExpiresAt || vc.Now > msg.ExpiresAt {
		return vc.done(msg, "R7", "", DecisionDrop, string(ErrMessageExpired))
	}

	// R8 REPLAY_CHECKED
	rk := ReplayKeyOf(msg)
	if vc.SeenReplay[rk] {
		return vc.done(msg, "R8", "", DecisionDrop, string(ErrMessageReplay))
	}

	// R9 SEQUENCE_AND_CHAIN_VALID
	seq, chain := vc.checkSequence(msg)
	if seq != SeqOk {
		return vc.done(msg, "R9", "", DecisionDrop, string(ErrSequenceRollback))
	}
	if chain != "" {
		return vc.done(msg, "R9", "", DecisionDrop, chain)
	}

	// R10 GEOGRAPHIC_SCOPE_VALID — first slice uses a scope-root equality check.
	if msg.GeographicContextHash != "" && vc.Epoch.GeographicScopeHash != "" &&
		msg.GeographicContextHash != vc.Epoch.GeographicScopeHash {
		return vc.done(msg, "R10", "", DecisionDrop, string(ErrGeographicScopeMismatch))
	}

	// register replay + counter now that the message is cryptographically and
	// freshness valid (only once).
	vc.SeenReplay[rk] = true
	if msg.MessageCounter > vc.MaxCounter[msg.PseudonymEpochID] {
		vc.MaxCounter[msg.PseudonymEpochID] = msg.MessageCounter
	}
	if vc.ChainHeads[msg.PseudonymEpochID] == "" {
		vc.ChainHeads[msg.PseudonymEpochID] = msg.CurrentMessageCommitment
	} else {
		vc.ChainHeads[msg.PseudonymEpochID] = msg.CurrentMessageCommitment
	}

	// R11 CONTENT_PLAUSIBILITY_EVALUATED
	ctx := ContextPlausible
	// R12 LOCAL_POLICY_DECIDED
	decision := DecisionAcceptInformation
	r := vc.done(msg, "R12", "", decision, "")
	r.Crypto = CryptoValid
	r.Freshness = FreshnessValid
	r.Replay = ReplayOk
	r.Sequence = SeqOk
	r.Context = ctx
	r.Stage = "R12"
	r.Evt = "R12_LOCAL_POLICY_DECIDED"
	return r
}

func (vc *VerificationContext) done(msg *V2XMessageEnvelope, stage, evt string, decision LocalDecision, failReason string) VerifyResult {
	r := VerifyResult{
		Envelope:   msg,
		Stage:      stage,
		Decision:   decision,
		FailReason: failReason,
		Passed:     failReason == "",
	}
	return r
}

// profileAllowed checks whether message_profile is within the epoch/grant allowed
// bitmap. We reserve a stable ordinal per profile (31.1 ordering not normative).
func (vc *VerificationContext) profileAllowed(p MessageProfile) bool {
	k := profileBit(p)
	if vc.Epoch != nil && !bitSet(vc.Epoch.AllowedMessageProfileBitmap, k) {
		return false
	}
	if vc.Grant != nil && !bitSet(vc.Grant.AllowedMessageProfileBitmap, k) {
		return false
	}
	return true
}

func profileBit(p MessageProfile) uint {
	switch p {
	case ProfileBSM:
		return 0
	case ProfileCAM:
		return 1
	case ProfileDENM:
		return 2
	case ProfileMAP:
		return 3
	case ProfileSPAT:
		return 4
	case ProfileEmergencyVehicle:
		return 5
	case ProfileCoopManeuver:
		return 6
	case ProfileCustom:
		return 7
	default:
		return 7
	}
}

// checkSequence validates the counter is >= previous max and the chain commitment
// is consistent (no rollback / counter reuse / fork). Returns (status, failReason).
func (vc *VerificationContext) checkSequence(msg *V2XMessageEnvelope) (SequenceStatus, string) {
	prev, ok := vc.MaxCounter[msg.PseudonymEpochID]
	if ok {
		if msg.MessageCounter < prev {
			return SeqRollback, string(ErrSequenceRollback)
		}
		if msg.MessageCounter == prev {
			// same counter index, different content would be counter reuse.
			return SeqCounterReuse, string(ErrCounterReuse)
		}
	}
	// message chain commitment must recompute over previous commitment.
	computed := msg.ChainMessageCommitment()
	if msg.CurrentMessageCommitment != computed {
		return SeqChainFork, string(ErrChainFork)
	}
	return SeqOk, ""
}

// verifyECDSASig verifies a raw 64-byte (r||s) compact ECDSA signature over a
// hashed message using the compressed P-256 public key.
func verifyECDSASig(pubCompressed []byte, canon string, sig []byte) bool {
	if len(pubCompressed) != 33 || len(sig) != 64 {
		return false
	}
	X, Y := elliptic.UnmarshalCompressed(elliptic.P256(), pubCompressed)
	if X == nil || Y == nil {
		return false
	}
	pub := &ecdsa.PublicKey{Curve: elliptic.P256(), X: X, Y: Y}
	h := sha256.Sum256(strip0x(canon))
	r := new(big.Int).SetBytes(sig[:32])
	s := new(big.Int).SetBytes(sig[32:])
	return ecdsa.Verify(pub, h[:], r, s)
}
