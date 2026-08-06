package v2xlight

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// package v2xlight implements the AegisTrust V2.4 WP7 "V2X 轻量消息和事件闭环".
//
// Governing documents (authoritative):
//   - 00_AegisTrust_V2.4_目标架构与系统改造总基线.md  §26-§42 (V2X), §51.3 (V2X contracts),
//     §63.4 (V2X invariants), §80 (V2X Adapter/Misbehavior/regional trust)
//   - 03 CR/ADR §3 CR-AT-001 (TrustOperation 与实时 V2X 分离), CR-AT-010 (V2X Adapter/Misbehavior)
//   - 04 §WP7 v: 删除 V2X_MESSAGE / RealtimeV2XMessageRecord / PseudonymAllocation / Checkpoint /
//     Replay/Counter/Chain / ObservationReceipt+EventSettlement / MisbehaviorReport
//   - 06 V-V2X acceptance: 单条不访问链; Pseudonym proof; Replay/Counter/Chain; Checkpoint过期;
//     Crypto/Plausibility/Event 分离; support_count 自报无效; Observer 去重; Allocation 级去重;
//     Sybil 和 fork; Misbehavior; Adapter 字段损失; 标准互操作 BLOCKED 状态.
//
// Design invariant (CR-AT-001): a single realtime V2X message NEVER creates a full
// TrustOperation and NEVER touches the chain. Only PseudonymAllocation, pseudonym
// conflict, EventValidation, Misbehavior investigation, Dispute and Settlement may
// create a full TrustOperation (deferred to the on-chain/control-plane layer).

// ---------------------------------------------------------------------------
// Object type + schema identity (canonical registry already registers
// RealtimeV2XMessageRecord schema_version 1 — WP1). We derive the schema_id
// deterministically so the off-chain object can be bound to a canonical schema.
// ---------------------------------------------------------------------------

// SchemaProfile mirrors canonical.CanonicalEncodingProfile.
const SchemaProfile = "AEGIS-DETERMINISTIC-CBOR-V1"

// ObjectTypeRealtimeV2XMessageRecord mirrors canonical.TypeRealtimeV2XMessageRecord.
const ObjectTypeRealtimeV2XMessageRecord = "RealtimeV2XMessageRecord"

// SchemaID derives the canonical 32-byte schema_id for objectType+version, in
// the same schema as canonical.SchemaIDDerivation:
//
//	schema_id = SHA256( profile || '\x00' || object_type || '\x00' || be32(version) )
func SchemaID(objectType string, version uint32) (string, error) {
	h := sha256.New()
	h.Write([]byte(SchemaProfile))
	h.Write([]byte{0x00})
	h.Write([]byte(objectType))
	h.Write([]byte{0x00})
	h.Write([]byte{byte(version >> 24), byte(version >> 16), byte(version >> 8), byte(version)})
	return "0x" + hex.EncodeToString(h.Sum(nil)), nil
}

// MustSchemaID panics on error (used only when (objectType,version) is a
// compile-time constant known to be registered).
func MustSchemaID(objectType string, version uint32) string {
	id, err := SchemaID(objectType, version)
	if err != nil {
		panic(err)
	}
	return id
}

// ---------------------------------------------------------------------------
// Shared hashing helpers (deterministic; domain prefix per §31.4/§33.2).
// ---------------------------------------------------------------------------

func h256(prefix string, parts ...[]byte) string {
	h := sha256.New()
	h.Write([]byte(prefix))
	for _, p := range parts {
		h.Write(p)
	}
	return "0x" + hex.EncodeToString(h.Sum(nil))
}

func mustBytes32(hexStr string) ([]byte, error) {
	s := strings.TrimPrefix(hexStr, "0x")
	if len(s) != 64 {
		return nil, fmt.Errorf("v2xlight: bytes32 must be 32 bytes hex, got %q", hexStr)
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("v2xlight: invalid hex %q: %v", hexStr, err)
	}
	return b, nil
}

// ---------------------------------------------------------------------------
// Enumerations (00 doc §33.1, §32.1, §34.1, §38.2, §40, §80.3, §37.2)
// ---------------------------------------------------------------------------

// Direction for a realtime message record.
type Direction string

const (
	DirectionSent     Direction = "SENT"
	DirectionReceived Direction = "RECEIVED"
)

// CryptoStatus reflects signature/grammar validity.
type CryptoStatus string

const (
	CryptoStatusNotEvaluated CryptoStatus = "NOT_EVALUATED"
	CryptoStatusValid        CryptoStatus = "CRYPTO_VALID"
	CryptoStatusInvalid      CryptoStatus = "CRYPTO_INVALID"
)

// FreshnessStatus reflects age/time-window validity.
type FreshnessStatus string

const (
	FreshnessNotEvaluated FreshnessStatus = "NOT_EVALUATED"
	FreshnessFresh        FreshnessStatus = "FRESH"
	FreshnessExpired      FreshnessStatus = "EXPIRED"
	FreshnessFuture       FreshnessStatus = "FROM_FUTURE"
)

// ReplayStatus reflects Replay/Counter/Chain state (§33).
type ReplayStatus string

const (
	ReplayNotChecked      ReplayStatus = "NOT_CHECKED"
	ReplayFresh           ReplayStatus = "REPLAY_CHECKED_FRESH"
	ReplayDuplicate       ReplayStatus = "V2X_MESSAGE_REPLAY"
	ReplayCounterRollback ReplayStatus = "V2X_SEQUENCE_ROLLBACK"
	ReplayCounterReuse    ReplayStatus = "V2X_MESSAGE_COUNTER_REUSE"
	ReplayChainFork       ReplayStatus = "V2X_MESSAGE_CHAIN_FORK"
)

// ContextStatus reflects local plausibility/context evaluation (§33.3).
type ContextStatus string

const (
	ContextNotEvaluated   ContextStatus = "NOT_EVALUATED"
	ContextPlausible      ContextStatus = "CONTEXT_PLAUSIBLE"
	ContextImplausible    ContextStatus = "CONTEXT_IMPLAUSIBLE"
	ContextInsufficient   ContextStatus = "INSUFFICIENT_CONTEXT"
	ContextSensorConflict ContextStatus = "SENSOR_CONTEXT_CONFLICT"
)

// CapabilityStatus reflects capability/profile gating.
type CapabilityStatus string

const (
	CapabilityValid   CapabilityStatus = "CAPABILITY_VALID"
	CapabilityInvalid CapabilityStatus = "CAPABILITY_INVALID"
)

// LocalDecision (§34.1).
type LocalDecision string

const (
	DecisionAcceptInformation         LocalDecision = "ACCEPT_INFORMATION"
	DecisionDisplayWarning            LocalDecision = "DISPLAY_WARNING"
	DecisionRequestSensorConfirmation LocalDecision = "REQUEST_SENSOR_CONFIRMATION"
	DecisionRequestADASEvaluation     LocalDecision = "REQUEST_ADAS_EVALUATION"
	DecisionDrop                      LocalDecision = "DROP"
	DecisionQuarantine                LocalDecision = "QUARANTINE"
)

// EventClaimStatus (§35.2).
type EventClaimStatus string

const (
	EventStatusProvisional EventClaimStatus = "PROVISIONAL"
	EventStatusCollecting  EventClaimStatus = "COLLECTING"
	EventStatusConfirmed   EventClaimStatus = "CONFIRMED"
	EventStatusRejected    EventClaimStatus = "REJECTED"
	EventStatusDisputed    EventClaimStatus = "DISPUTED"
	EventStatusExpired     EventClaimStatus = "EXPIRED"
)

// ObservationResult (§35.3).
type ObservationResult string

const (
	ObserveSupport    ObservationResult = "SUPPORT"
	ObserveContradict ObservationResult = "CONTRADICT"
	ObserveUnknown    ObservationResult = "UNKNOWN"
)

// ObserverType (§35.3).
type ObserverType string

const (
	ObserverVehicle           ObserverType = "VEHICLE"
	ObserverRSU               ObserverType = "RSU"
	ObserverTrafficController ObserverType = "TRAFFIC_CONTROLLER"
	ObserverSensorService     ObserverType = "SENSOR_SERVICE"
)

// SettlementResult (§38.2).
type SettlementResult string

const (
	SettledConfirmed          SettlementResult = "SETTLED_EVENT_CONFIRMED"
	SettledConfirmedWarning   SettlementResult = "SETTLED_EVENT_CONFIRMED_WITH_WARNING"
	SettledUnconfirmed        SettlementResult = "SETTLED_EVENT_UNCONFIRMED"
	SettledFalseReport        SettlementResult = "SETTLED_EVENT_FALSE_REPORT"
	SettledConflicted         SettlementResult = "SETTLED_EVENT_CONFLICTED"
	SettledSybilConfirmed     SettlementResult = "SETTLED_SYBIL_CONFIRMED"
	SettledEvidenceIncomplete SettlementResult = "SETTLED_EVIDENCE_INCOMPLETE"
	SettledRevokedSender      SettlementResult = "SETTLED_REVOKED_SENDER"
	SettledLate               SettlementResult = "SETTLED_LATE"
)

// ConflictType (§37.2).
type ConflictType string

const (
	ConflictSimultaneousPseudonymExcess ConflictType = "SIMULTANEOUS_PSEUDONYM_EXCESS"
	ConflictMessageChainFork            ConflictType = "MESSAGE_CHAIN_FORK"
	ConflictIndexReuse                  ConflictType = "INDEX_REUSE"
	ConflictImpossibleMobility          ConflictType = "IMPOSSIBLE_MOBILITY"
	ConflictCollusiveSupport            ConflictType = "COLLUSIVE_SUPPORT"
	ConflictRevokedSenderActivity       ConflictType = "REVOKED_SENDER_ACTIVITY"
)

// MisbehaviorType (§80.3 suspected_behavior).
type MisbehaviorType string

const (
	MisbehaviorReplay     MisbehaviorType = "REPLAY"
	MisbehaviorSybil      MisbehaviorType = "SYBIL"
	MisbehaviorFork       MisbehaviorType = "MESSAGE_CHAIN_FORK"
	MisbehaviorFalseEvent MisbehaviorType = "FALSE_EVENT"
	MisbehaviorCollusion  MisbehaviorType = "COLLUSIVE_SUPPORT"
	MisbehaviorRevokedUse MisbehaviorType = "REVOKED_SENDER_ACTIVITY"
)

// MisbehaviorStatus (§80.3).
type MisbehaviorStatus string

const (
	MisbehaviorSubmitted     MisbehaviorStatus = "SUBMITTED"
	MisbehaviorCorrelated    MisbehaviorStatus = "CORRELATED"
	MisbehaviorInvestigating MisbehaviorStatus = "INVESTIGATING"
	MisbehaviorConfirmed     MisbehaviorStatus = "CONFIRMED"
	MisbehaviorRejected      MisbehaviorStatus = "REJECTED"
)

// InteropStatus — honest status for real/wireless protocol interop (§80.5).
type InteropStatus string

const (
	InteropBlocked        InteropStatus = "BLOCKED"
	InteropNotImplemented InteropStatus = "NOT_IMPLEMENTED"
	InteropNotVerified    InteropStatus = "NOT_VERIFIED"
	InteropSimulationOnly InteropStatus = "SIMULATION_ONLY"
)

// ---------------------------------------------------------------------------
// RealtimeV2XMessageRecord (§31.2) — the light record for a single message.
// It NEVER becomes a full TrustOperation and NEVER touches the chain.
// Mirrors 05 schema realtime-v2x-message-record.schema.json.
// ---------------------------------------------------------------------------

type RealtimeV2XMessageRecord struct {
	SchemaVersion        uint32 `json:"schema_version"`
	LocalRecordID        string `json:"local_record_id"`
	Direction            string `json:"direction"`
	MessageID            string `json:"message_id"`
	PseudonymEpochID     string `json:"pseudonym_epoch_id"`
	MessageCounter       uint64 `json:"message_counter"`
	CanonicalMessageHash string `json:"canonical_message_hash"`

	CryptoStatus    string `json:"crypto_status"`
	FreshnessStatus string `json:"freshness_status"`
	ReplayStatus    string `json:"replay_status"`
	ContextStatus   string `json:"context_status"`
	LocalDecision   string `json:"local_decision"`

	ReceivedOrSentAt        uint64 `json:"received_or_sent_at"`
	EvidenceBatchID         string `json:"evidence_batch_id"`
	PreviousLocalRecordHash string `json:"previous_local_record_hash"`
}

// Validate checks schema shape (fail-closed): required fields present and hex
// bytes32 well-formed for the *ID fields. It does NOT evaluate semantics.
func (r *RealtimeV2XMessageRecord) Validate() error {
	if r.SchemaVersion != 1 {
		return fmt.Errorf("v2xlight: unsupported schema_version %d", r.SchemaVersion)
	}
	if r.Direction != string(DirectionSent) && r.Direction != string(DirectionReceived) {
		return fmt.Errorf("v2xlight: invalid direction %q", r.Direction)
	}
	for name, val := range map[string]string{
		"local_record_id": r.LocalRecordID, "message_id": r.MessageID,
		"pseudonym_epoch_id": r.PseudonymEpochID, "canonical_message_hash": r.CanonicalMessageHash,
	} {
		if _, err := mustBytes32(val); err != nil {
			return fmt.Errorf("v2xlight: %s: %v", name, err)
		}
	}
	if r.PreviousLocalRecordHash != "" {
		if _, err := mustBytes32(r.PreviousLocalRecordHash); err != nil {
			return fmt.Errorf("v2xlight: previous_local_record_hash: %v", err)
		}
	}
	return nil
}

// LocalRecordHash computes the per-record evidence-hash (the local Evidence
// chain node), deterministic across languages:
//
//	H("AEGIS:V2X:MESSAGE:EVIDENCE:LEAF:v1" || canonical(record))
func (r *RealtimeV2XMessageRecord) LocalRecordHash() (string, error) {
	if err := r.Validate(); err != nil {
		return "", err
	}
	enc := [][]byte{
		{byte(r.SchemaVersion >> 24), byte(r.SchemaVersion >> 16), byte(r.SchemaVersion >> 8), byte(r.SchemaVersion)},
		[]byte(r.LocalRecordID),
		[]byte(r.Direction),
		[]byte(r.MessageID),
		[]byte(r.PseudonymEpochID),
		u64be(r.MessageCounter),
		[]byte(r.CanonicalMessageHash),
		[]byte(r.CryptoStatus),
		[]byte(r.FreshnessStatus),
		[]byte(r.ReplayStatus),
		[]byte(r.ContextStatus),
		[]byte(r.LocalDecision),
		u64be(r.ReceivedOrSentAt),
		[]byte(r.EvidenceBatchID),
		[]byte(r.PreviousLocalRecordHash),
	}
	return h256("AEGIS:V2X:MESSAGE:EVIDENCE:LEAF:v1", enc...), nil
}

func u64be(v uint64) []byte {
	return []byte{byte(v >> 56), byte(v >> 48), byte(v >> 40), byte(v >> 32),
		byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
}
