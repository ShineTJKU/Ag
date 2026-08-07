// Package v2xclosure implements the AegisTrust V2.9.1 V2X minimal trusted-message
// and event closed loop (WP5 / 62 Slice E + 26-42). It models the spec objects
// that form the "trusted V2X closed loop":
//   - V2XCommunicationBinding / V2XInfrastructureBinding   (27.3-27.4)
//   - V2XCommunicationGrant / V2XPseudonymAllocation       (29.1-29.2)
//   - V2XPseudonymEpoch                                     (29.3)
//   - V2XTrustCheckpoint / V2XCredentialBundle             (30)
//   - V2XMessageEnvelope / RealtimeV2XMessageRecord        (31)
//   - LocalV2XDecision                                      (34.1)
//   - V2XEventClaim / V2XObservationReceipt                (35)
//   - V2XMessageEvidence / V2XEvidenceBatch                (36)
//   - V2XIdentityConflict                                   (37.2)
//   - V2XEventSettlementBundle                              (38.1)
//   - V2XTrustView                                          (38.3)
//
// The package is a pure, deterministic state-machine library with no database
// or chain coupling (mirroring WP1 packages/identityfoundation and WP2
// packages/legitimacy). Chain is a cross-party trust anchor, NOT an
// authentication replacement. Per 26.2 the consortium chain is NEVER in the
// realtime message path: a single message is validated locally (structure,
// checkpoint, pseudonym proof, capability, signature, freshness, replay,
// sequence, geographic scope, local policy) and only batched evidence /
// event settlement / trust feedback happen asynchronously. CRYPTO_VALID !=
// CONTENT_TRUE != SAFE_TO_ACT (26.3). A single realtime message NEVER creates
// a full TrustOperation (31.2); only PseudonymAllocation, pseudonym conflict,
// EventValidation, misbehavior, dispute and settlement do. First slice (62
// Slice E) intentionally does NOT implement real radio interop, zero-knowledge
// dedup, or autonomous-driving execution.
package v2xclosure

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

// ---------------------------------------------------------------------------
// Identifiers / hashing helpers (deterministic, domain-prefixed per 31.4/33.2)
// ---------------------------------------------------------------------------

func h256(prefix string, parts ...[]byte) string {
	h := sha256.New()
	h.Write([]byte(prefix))
	for _, p := range parts {
		h.Write(p)
	}
	return "0x" + hex.EncodeToString(h.Sum(nil))
}

func bytes32(s string) []byte { return []byte(s) }

func be64(v uint64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, v)
	return b
}

func be32(v uint32) []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, v)
	return b
}

// ---------------------------------------------------------------------------
// Enumerations (26.3 / 27.3 / 28.1 / 31 / 34 / 35 / 36 / 38 / 40, spec literals)
// ---------------------------------------------------------------------------

// BindingStatus is V2XCommunicationBinding.status (27.3).
type BindingStatus string

const (
	BindingProposed           BindingStatus = "PROPOSED"
	BindingActive             BindingStatus = "ACTIVE"
	BindingReplacementPending BindingStatus = "REPLACEMENT_PENDING"
	BindingSuspended          BindingStatus = "SUSPENDED"
	BindingReplaced           BindingStatus = "REPLACED"
	BindingRevoked            BindingStatus = "REVOKED"
)

// BindingType is V2XCommunicationBinding.communication_stack radio_or_adapter_profile.
type BindingType string

const (
	RadioAdapterSimulated BindingType = "SIMULATED_ADAPTER"
	RadioAdapterDSRC      BindingType = "DSRC"
	RadioAdapterCellular  BindingType = "CELLULAR_V2X"
)

// InfrastructureType is V2XInfrastructureBinding.infrastructure_type (27.4).
type InfrastructureType string

const (
	InfraRSU               InfrastructureType = "RSU"
	InfraTrafficController InfrastructureType = "TRAFFIC_CONTROLLER"
	InfraEmergencyService  InfrastructureType = "EMERGENCY_SERVICE"
	InfraRoadOperator      InfrastructureType = "ROAD_OPERATOR"
)

// GrantStatus is V2XCommunicationGrant.status (29.1).
type GrantStatus string

const (
	GrantProposed   GrantStatus = "PROPOSED"
	GrantActive     GrantStatus = "ACTIVE"
	GrantSuspended  GrantStatus = "SUSPENDED"
	GrantRevoked    GrantStatus = "REVOKED"
	GrantExpired    GrantStatus = "EXPIRED"
	GrantConflicted GrantStatus = "CONFLICTED"
)

// AllocationStatus is V2XPseudonymAllocation.status (29.2).
type AllocationStatus string

const (
	AllocIssued     AllocationStatus = "ISSUED"
	AllocInstalled  AllocationStatus = "INSTALLED"
	AllocActive     AllocationStatus = "ACTIVE"
	AllocExhausted  AllocationStatus = "EXHAUSTED"
	AllocSuspended  AllocationStatus = "SUSPENDED"
	AllocRevoked    AllocationStatus = "REVOKED"
	AllocConflicted AllocationStatus = "CONFLICTED"
	AllocExpired    AllocationStatus = "EXPIRED"
)

// EpochStatus is V2XPseudonymEpoch.status (29.3 / 40.2).
type EpochStatus string

const (
	EpochCommitted  EpochStatus = "COMMITTED"
	EpochActive     EpochStatus = "ACTIVE"
	EpochVerifyOnly EpochStatus = "VERIFY_ONLY"
	EpochExhausted  EpochStatus = "EXHAUSTED"
	EpochSuspended  EpochStatus = "SUSPENDED"
	EpochRevoked    EpochStatus = "REVOKED"
	EpochRetired    EpochStatus = "RETIRED"
	EpochConflicted EpochStatus = "CONFLICTED"
)

// MessageProfile is the V2X message profile (31.1). Names are adapter profiles,
// not claims of external-standard compliance.
type MessageProfile string

const (
	ProfileBSM              MessageProfile = "BSM_LIKE"
	ProfileCAM              MessageProfile = "CAM_LIKE"
	ProfileDENM             MessageProfile = "DENM_LIKE"
	ProfileMAP              MessageProfile = "MAP_LIKE"
	ProfileSPAT             MessageProfile = "SPAT_LIKE"
	ProfileEmergencyVehicle MessageProfile = "EMERGENCY_VEHICLE"
	ProfileCoopManeuver     MessageProfile = "COOPERATIVE_MANEUVER"
	ProfileCustom           MessageProfile = "CUSTOM"
)

// CryptoStatus is V2XMessageEnvelope/message crypto_status (26.3 / 40.3).
type CryptoStatus string

const (
	CryptoNotChecked   CryptoStatus = "NOT_CHECKED"
	CryptoValid        CryptoStatus = "CRYPTO_VALID"
	CryptoInvalid      CryptoStatus = "CRYPTO_INVALID"
	CryptoIdentityFail CryptoStatus = "CRYPTO_IDENTITY_FAIL"
)

// FreshnessStatus (33.1 R7).
type FreshnessStatus string

const (
	FreshnessValid    FreshnessStatus = "FRESHNESS_VALID"
	FreshnessExpired  FreshnessStatus = "MESSAGE_EXPIRED"
	FreshnessTooEarly FreshnessStatus = "TOO_EARLY"
)

// ReplayStatus (33.1 R8 / 33.2).
type ReplayStatus string

const (
	ReplayOk        ReplayStatus = "REPLAY_OK"
	ReplayDetected  ReplayStatus = "REPLAY_DETECTED"
	ReplayUnchecked ReplayStatus = "REPLAY_UNCHECKED"
)

// SequenceStatus (33.1 R9).
type SequenceStatus string

const (
	SeqOk           SequenceStatus = "SEQUENCE_VALID"
	SeqRollback     SequenceStatus = "SEQUENCE_ROLLBACK"
	SeqCounterReuse SequenceStatus = "COUNTER_REUSE"
	SeqChainFork    SequenceStatus = "MESSAGE_CHAIN_FORK"
)

// ContextStatus is the local content-plausibility status (33.3).
type ContextStatus string

const (
	ContextPlausible      ContextStatus = "PLAUSIBLE"
	ContextImplausible    ContextStatus = "IMPLAUSIBLE"
	ContextInsufficient   ContextStatus = "INSUFFICIENT_CONTEXT"
	ContextSensorConflict ContextStatus = "SENSOR_CONFLICT"
	ContextPolicyRejected ContextStatus = "POLICY_REJECTED"
)

// LocalDecision is LocalV2XDecision.decision (34.1).
type LocalDecision string

const (
	DecisionAcceptInformation         LocalDecision = "ACCEPT_INFORMATION"
	DecisionDisplayWarning            LocalDecision = "DISPLAY_WARNING"
	DecisionRequestSensorConfirmation LocalDecision = "REQUEST_SENSOR_CONFIRMATION"
	DecisionRequestAdasEvaluation     LocalDecision = "REQUEST_ADAS_EVALUATION"
	DecisionDrop                      LocalDecision = "DROP"
	DecisionQuarantine                LocalDecision = "QUARANTINE"
)

// ClaimStatus is V2XEventClaim.status (35.2).
type ClaimStatus string

const (
	ClaimProvisional ClaimStatus = "PROVISIONAL"
	ClaimCollecting  ClaimStatus = "COLLECTING"
	ClaimConfirmed   ClaimStatus = "CONFIRMED"
	ClaimRejected    ClaimStatus = "REJECTED"
	ClaimDisputed    ClaimStatus = "DISPUTED"
	ClaimExpired     ClaimStatus = "EXPIRED"
)

// ObservationResult is V2XObservationReceipt.observation_result (35.3).
type ObservationResult string

const (
	ObsSupport    ObservationResult = "SUPPORT"
	ObsContradict ObservationResult = "CONTRADICT"
	ObsUnknown    ObservationResult = "UNKNOWN"
)

// EvidenceBatchType is V2XEvidenceBatch.batch_type (36.2).
type EvidenceBatchType string

const (
	BatchMessageAudit     EvidenceBatchType = "MESSAGE_AUDIT"
	BatchEventObservation EvidenceBatchType = "EVENT_OBSERVATION"
	BatchSybilAlert       EvidenceBatchType = "SYBIL_ALERT"
	BatchDispute          EvidenceBatchType = "DISPUTE"
)

// TrustTier is the effective tier in V2XTrustView (38.3).
type TrustTier string

const (
	TierUnassessed TrustTier = "UNASSESSED"
	TierNormal     TrustTier = "NORMAL"
	TierObserved   TrustTier = "OBSERVED"
	TierRestricted TrustTier = "RESTRICTED"
	TierHighRisk   TrustTier = "HIGH_RISK"
	TierFrozen     TrustTier = "FROZEN"
)

// ---------------------------------------------------------------------------
// 27.3 V2XCommunicationBinding
// ---------------------------------------------------------------------------

// V2XCommunicationBinding is the on-board communication instance representing
// a vehicle when applying for pseudonyms, sending messages and generating
// evidence (27.3).
type V2XCommunicationBinding struct {
	V2xBindingID                   string // bytes32
	VehicleID                      string // bytes32 (long-term identity, NEVER in broadcast)
	GatewayBindingID               string // bytes32
	CommunicationStackInstanceHash string
	RadioOrAdapterProfile          BindingType
	AuthenticationPublicKeyHash    string
	AuthenticationKeyEpoch         uint64
	EvidencePublicKeyHash          string
	EvidenceKeyEpoch               uint64
	HardwareAttestationHash        string
	SoftwareMeasurementHash        string
	ValidFrom                      uint64
	ValidUntil                     uint64
	Status                         BindingStatus
}

// Active reports whether the binding is ACTIVE at time t.
func (b *V2XCommunicationBinding) Active(t uint64) bool {
	return b.Status == BindingActive && t >= b.ValidFrom && t <= b.ValidUntil
}

// ---------------------------------------------------------------------------
// 29.1 V2XCommunicationGrant
// ---------------------------------------------------------------------------

// V2XCommunicationGrant is the long-term communication eligibility. It is NOT
// a broadcast identity (29.1).
type V2XCommunicationGrant struct {
	GrantID                     string
	VehicleID                   string
	GatewayBindingID            string
	V2xBindingID                string
	AllowedMessageProfileBitmap uint64
	GeographicScopeRoot         string
	MaximumActivePseudonyms     uint16
	MaximumMessagesPerEpoch     uint32
	MinimumTrustTier            uint8
	PolicyVersion               uint32
	LegitimacySnapshotRoot      string
	V2xTrustViewHash            string
	TrustDecisionSnapshotID     string
	ValidFrom                   uint64
	ValidUntil                  uint64
	Status                      GrantStatus
}

// Active reports grant ACTIVE and within validity window.
func (g *V2XCommunicationGrant) Active(t uint64) bool {
	return g.Status == GrantActive && t >= g.ValidFrom && t <= g.ValidUntil
}

// DoesProfile is a bit-check within a profile flag (per element k, 1<<k set).
func bitSet(v uint64, k uint) bool { return v&(1<<k) != 0 }

// ---------------------------------------------------------------------------
// 29.2 V2XPseudonymAllocation
// ---------------------------------------------------------------------------

// V2XPseudonymAllocation is a short-term pseudonym allocation bound to a grant.
type V2XPseudonymAllocation struct {
	AllocationID                   string
	GrantID                        string
	VehicleIdentityCommitment      string // commitment, not a plain identity (71 privacy)
	V2xBindingID                   string
	PseudonymEpochStart            uint64
	PseudonymEpochEnd              uint64
	MaximumEpochs                  uint16
	MaximumSimultaneousEpochs      uint16
	PseudonymRoot                  string
	AllocationResolutionCommitment string
	GeographicScopeRoot            string
	MessageProfileBitmap           uint64
	IssuedAt                       uint64
	ValidUntil                     uint64
	SourceTrustProfileVersion      uint64
	V2xTrustViewHash               string
	LegitimacySnapshotRoot         string
	Status                         AllocationStatus
}

// ---------------------------------------------------------------------------
// 29.3 V2XPseudonymEpoch
// ---------------------------------------------------------------------------

// V2XPseudonymEpoch is one short-lived pseudonym identity with a message quota.
type V2XPseudonymEpoch struct {
	PseudonymEpochID            string
	AllocationID                string
	PseudonymID                 string
	PseudonymPublicKey          []byte
	PseudonymKeyHash            string
	CapabilityEpoch             uint64
	MessageIndexStart           uint32
	MessageIndexEnd             uint32
	AllowedMessageProfileBitmap uint64
	GeographicScopeHash         string
	ValidFrom                   uint64
	ValidUntil                  uint64
	NextEpochCommitment         string
	StatefulVerificationRoot    string
	Status                      EpochStatus
}

// Active reports epoch ACTIVE and within validity window.
func (e *V2XPseudonymEpoch) Active(t uint64) bool {
	return e.Status == EpochActive && t >= e.ValidFrom && t <= e.ValidUntil
}
