package v2xclosure

import (
	"crypto/sha256"
)

// ---------------------------------------------------------------------------
// 30. V2XTrustCheckpoint / V2XCredentialBundle
// ---------------------------------------------------------------------------

// V2XTrustCheckpoint is an offline-verifiable state view derived from a
// finalized consortium block (30.1). Receivers do not need the whole chain.
type V2XTrustCheckpoint struct {
	ChainID                   uint64
	CheckpointID              string
	CheckpointEpoch           uint64
	FinalizedBlockNumber      uint64
	FinalizedBlockHash        string
	V2xBindingRoot            string
	InfrastructureBindingRoot string
	CommunicationGrantRoot    string
	PseudonymAllocationRoot   string
	PseudonymEpochRoot        string
	CapabilityRoot            string
	RevocationRoot            string
	LegitimacyProfileRoot     string
	TrustProfileRoot          string
	DomainTrustViewRoot       string
	PolicyRoot                string
	RevocationSequence        uint64
	IssuedAt                  uint64
	ValidUntil                uint64
	PreviousCheckpointHash    string
	ConsortiumApprovalRoot    string
	Signatures                [][]byte
}

// Valid reports checkpoint within validity window and not beyond policy cap.
func (c *V2XTrustCheckpoint) Valid(t uint64, policyMaxAge uint64) bool {
	if policyMaxAge > 0 && c.ValidUntil-c.IssuedAt > policyMaxAge {
		return false
	}
	return t >= c.IssuedAt && t <= c.ValidUntil
}

// Expired reports the checkpoint is past ValidUntil.
func (c *V2XTrustCheckpoint) Expired(t uint64) bool { return t > c.ValidUntil }

// V2XCredentialBundle bundles a checkpoint and the pseudonym membership /
// grant-scope / capability / revocation-non-membership / trust-tier / policy
// proofs a sender carries so a receiver can verify without consulting the chain.
type V2XCredentialBundle struct {
	Checkpoint                   V2XTrustCheckpoint
	PseudonymEpoch               V2XPseudonymEpoch
	PseudonymMembershipProof     string
	CommunicationGrantCommitment string
	GrantScopeProof              string
	CapabilityEpochProof         string
	RevocationNonMembershipProof string
	TrustTierProof               string
	PolicyProof                  string
}

// ---------------------------------------------------------------------------
// 31. V2XMessageEnvelope / CanonicalMessageHash / message chain
// ---------------------------------------------------------------------------

// V2XMessageEnvelope is the wire-level signed V2X message (31.3).
type V2XMessageEnvelope struct {
	ProtocolVersion                uint16
	MessageID                      string
	MessageProfile                 MessageProfile
	MessageSubtype                 uint32
	PseudonymID                    string
	PseudonymEpochID               string
	CapabilityEpoch                uint64
	SequenceNumber                 uint64
	MessageCounter                 uint64
	OptionalStatefulSignatureIndex uint32
	GeneratedAt                    uint64
	ExpiresAt                      uint64
	GeographicContextHash          string
	RoadContextHash                string
	VehicleStateCommitment         string
	PayloadHash                    string
	PreviousMessageCommitment      string
	CurrentMessageCommitment       string
	CheckpointID                   string
	CredentialBundleHash           string
	SignatureAlgorithm             string
	Signature                      []byte
}

// CanonicalMessageHash computes the spec §31.4 hash.
func (m *V2XMessageEnvelope) CanonicalMessageHash() string {
	return h256("AEGIS:V2X:MESSAGE:v1",
		be32(uint32(m.ProtocolVersion)),
		bytes32(m.MessageID),
		bytes32(string(m.MessageProfile)),
		be32(m.MessageSubtype),
		bytes32(m.PseudonymID),
		bytes32(m.PseudonymEpochID),
		be64(m.CapabilityEpoch),
		be64(m.SequenceNumber),
		be64(m.MessageCounter),
		be32(m.OptionalStatefulSignatureIndex),
		be64(m.GeneratedAt),
		be64(m.ExpiresAt),
		bytes32(m.GeographicContextHash),
		bytes32(m.RoadContextHash),
		bytes32(m.VehicleStateCommitment),
		bytes32(m.PayloadHash),
		bytes32(m.PreviousMessageCommitment),
		bytes32(m.CheckpointID),
		bytes32(m.CredentialBundleHash),
	)
}

// ChainMessageCommitment computes §31.5 current_message_commitment.
func (m *V2XMessageEnvelope) ChainMessageCommitment() string {
	return h256("AEGIS:V2X:MESSAGE:CHAIN:v1",
		bytes32(m.PreviousMessageCommitment),
		bytes32(m.CanonicalMessageHash()),
		be64(m.MessageCounter),
	)
}

// ---------------------------------------------------------------------------
// 31.2 RealtimeV2XMessageRecord
// ---------------------------------------------------------------------------

// RealtimeV2XMessageRecord is the lightweight local record for a single
// high-frequency message. It ONLY enters local Replay/Context/EvidenceBatch
// paths (never a full TrustOperation / never touches the chain).
type RealtimeV2XMessageRecord struct {
	LocalRecordID           string
	Direction               string // SENT | RECEIVED
	MessageID               string
	PseudonymEpochID        string
	MessageCounter          uint64
	CanonicalMessageHash    string
	CryptoStatus            CryptoStatus
	FreshnessStatus         FreshnessStatus
	ReplayStatus            ReplayStatus
	ContextStatus           ContextStatus
	LocalDecision           LocalDecision
	ReceivedOrSentAt        uint64
	EvidenceBatchID         string
	PreviousLocalRecordHash string
}

// ReplayKey is the spec §33.2 replay fingerprint.
//
//	ReplayKey = H(pseudonym_epoch_id || message_id || sequence_number || message_counter || payload_hash)
type ReplayKey = string

// ReplayKeyOf derives the §33.2 replay key from an envelope.
func ReplayKeyOf(m *V2XMessageEnvelope) ReplayKey {
	return h256("AEGIS:V2X:REPLAY:v1",
		bytes32(m.PseudonymEpochID),
		bytes32(m.MessageID),
		be64(m.SequenceNumber),
		be64(m.MessageCounter),
		bytes32(m.PayloadHash),
	)
}

// LocalV2XDecision is §34.1.
type LocalV2XDecision struct {
	DecisionID          string
	MessageID           string
	ReceiverVehicleID   string
	CryptoStatus        CryptoStatus
	FreshnessStatus     FreshnessStatus
	ReplayStatus        ReplayStatus
	CapabilityStatus    string
	ContextStatus       ContextStatus
	TrustTierSnapshot   uint8
	PolicyVersion       uint32
	Decision            LocalDecision
	ReasonCode          uint32
	DecisionContextHash string
	CreatedAt           uint64
}

// ---------------------------------------------------------------------------
// 41. V2X error codes (spec literals). Used as fail-closed reason codes.
// ---------------------------------------------------------------------------

// ErrCode reuses spec §41 literal strings directly.
type ErrCode string

const (
	ErrBindingUnknown               ErrCode = "V2X_BINDING_UNKNOWN"
	ErrBindingNotActive             ErrCode = "V2X_BINDING_NOT_ACTIVE"
	ErrInfrastructureBindingInvalid ErrCode = "V2X_INFRASTRUCTURE_BINDING_INVALID"
	ErrGrantNotActive               ErrCode = "V2X_GRANT_NOT_ACTIVE"
	ErrProfileNotAllowed            ErrCode = "V2X_PROFILE_NOT_ALLOWED"
	ErrAllocationInvalid            ErrCode = "PSEUDONYM_ALLOCATION_INVALID"
	ErrEpochUnknown                 ErrCode = "PSEUDONYM_EPOCH_UNKNOWN"
	ErrEpochExpired                 ErrCode = "PSEUDONYM_EPOCH_EXPIRED"
	ErrEpochRevoked                 ErrCode = "PSEUDONYM_EPOCH_REVOKED"
	ErrEpochScopeMismatch           ErrCode = "PSEUDONYM_SCOPE_MISMATCH"
	ErrQuotaExceeded                ErrCode = "PSEUDONYM_QUOTA_EXCEEDED"
	ErrSignatureInvalid             ErrCode = "V2X_SIGNATURE_INVALID"
	ErrCheckpointExpired            ErrCode = "V2X_CHECKPOINT_EXPIRED"
	ErrRevocationViewStale          ErrCode = "V2X_REVOCATION_VIEW_STALE"
	ErrMessageExpired               ErrCode = "V2X_MESSAGE_EXPIRED"
	ErrMessageReplay                ErrCode = "V2X_MESSAGE_REPLAY"
	ErrSequenceRollback             ErrCode = "V2X_SEQUENCE_ROLLBACK"
	ErrCounterReuse                 ErrCode = "V2X_MESSAGE_COUNTER_REUSE"
	ErrChainFork                    ErrCode = "V2X_MESSAGE_CHAIN_FORK"
	ErrPayloadHashMismatch          ErrCode = "V2X_PAYLOAD_HASH_MISMATCH"
	ErrGeographicScopeMismatch      ErrCode = "V2X_GEOGRAPHIC_SCOPE_MISMATCH"
	ErrTimestampInconsistent        ErrCode = "V2X_TIMESTAMP_INCONSISTENT"
	ErrPositionImplausible          ErrCode = "V2X_POSITION_IMPLAUSIBLE"
	ErrSensorConflict               ErrCode = "V2X_SENSOR_CONTEXT_CONFLICT"
	ErrEventInsufficientSupport     ErrCode = "V2X_EVENT_INSUFFICIENT_SUPPORT"
	ErrEventContradicted            ErrCode = "V2X_EVENT_CONTRADICTED"
	ErrSupportSelfReportedUntrusted ErrCode = "V2X_SUPPORT_SELF_REPORTED_UNTRUSTED"
	ErrObserverDuplicate            ErrCode = "V2X_OBSERVER_DUPLICATE"
	ErrSybilSuspected               ErrCode = "V2X_SYBIL_SUSPECTED"
	ErrCollusiveSupportSuspected    ErrCode = "V2X_COLLUSIVE_SUPPORT_SUSPECTED"
	ErrEvidenceIncomplete           ErrCode = "V2X_EVIDENCE_INCOMPLETE"
)

// failCode maps a failed stage to the §41 error code (string form, used in
// LocalV2XDecision.ReasonCode via a stable mapping on the ErrorResult).
func failCodeFor(stage string) string {
	switch {
	case stage == "STRUCTURE":
		return string(ErrBindingUnknown)
	case stage == "BINDING":
		return string(ErrBindingNotActive)
	case stage == "GRANT":
		return string(ErrGrantNotActive)
	case stage == "ALLOCATION":
		return string(ErrAllocationInvalid)
	case stage == "EPOCH_EXPIRED":
		return string(ErrEpochExpired)
	case stage == "EPOCH_REVOKED":
		return string(ErrEpochRevoked)
	case stage == "PROFILE":
		return string(ErrProfileNotAllowed)
	case stage == "SIGNATURE":
		return string(ErrSignatureInvalid)
	case stage == "CHECKPOINT":
		return string(ErrCheckpointExpired)
	case stage == "FRESHNESS":
		return string(ErrMessageExpired)
	case stage == "REPLAY":
		return string(ErrMessageReplay)
	case stage == "SEQUENCE_ROLLBACK":
		return string(ErrSequenceRollback)
	case stage == "COUNTER_REUSE":
		return string(ErrCounterReuse)
	case stage == "CHAIN_FORK":
		return string(ErrChainFork)
	case stage == "GEOGRAPHIC":
		return string(ErrGeographicScopeMismatch)
	case stage == "CONTEXT":
		return string(ErrSensorConflict)
	default:
		return string(ErrEvidenceIncomplete)
	}
}

// reasonCode maps a fail-closed reason string to a stable uint32 code.
func reasonCode(code string) uint32 {
	var acc uint32 = 2166136261
	for i := 0; i < len(code); i++ {
		acc ^= uint32(code[i])
		acc *= 16777619
	}
	return acc
}

// ---------------------------------------------------------------------------
// Shared Merkle helpers (deterministic, order-sensitive, odd-duplicate-last)
// ---------------------------------------------------------------------------

func sha256Leaf(l, r []byte) []byte {
	h := sha256.New()
	h.Write([]byte("AEGIS:V2X:MERKLE:v1"))
	h.Write(l)
	h.Write(r)
	return h.Sum(nil)
}

func hexEncode(b []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, len(b)*2)
	for i, c := range b {
		out[i*2] = digits[c>>4]
		out[i*2+1] = digits[c&0xf]
	}
	return string(out)
}
