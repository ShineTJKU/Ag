// Package legitimacy implements the AegisTrust V2.9.1 public-legitimacy and
// trust-governance plane (WP2 / 62 Slice B + 9). It models the spec objects
// that drive "public reputation and legitimacy minimal closed loop":
//   - Organization / Principal / DeviceBinding / Vehicle / Gateway  (9.3-9.4
//     scenario subjects forming a trust_subject)
//   - LegitimacyProfile      (9.4)
//   - UnifiedTrustProfile    (9.5, non-single-score 8-dimension integrity)
//   - DomainTrustView        (9.6)
//   - TrustEvent             (9.7, PROVISIONAL/FINALIZED/REVERSED semantics)
//   - TrustDecisionSnapshot  (9.8)
//   - TrustRestrictionSet    (9.10)
//   - TrustRecoveryCase      (9.15, Probation -> RESTORED terminal)
//
// The package is a pure, deterministic state-machine library with no database
// or chain coupling (mirroring WP1 packages/identityfoundation). Chain is a
// cross-party trust anchor, NOT an authentication replacement: decisions are
// computed here, and the chain anchors verifiable state + evidence hashes. A
// deterministic recompute driver (69.2) folds FINALIZED TrustEvents sorted by
// (effective_block, transaction_index, log_index, trust_event_id) into the
// next profile version. Only FINALIZED events form a new profile version;
// PROVISIONAL events only tighten temporarily; REVOKED / SUSPENDED legitimacy
// is absorbing and cannot be overridden by high reputation (TG-01 / 63.1 #2);
// recovery requires remediation evidence + probation (TG-11 / 63.1 #18) and
// ends at RESTORED. All decisions are deterministic so an auditor can re-derive
// the same snapshot hash from the same inputs (TG-07 / 63.1 #12).
package legitimacy

import (
    "encoding/binary"
    "encoding/hex"
    "crypto/sha256"
)

// ---------------------------------------------------------------------------
// Enumerations (9.4 / 9.5 / 9.7 / 9.8 / 9.9 / 9.10 / 9.15, spec literals)
// ---------------------------------------------------------------------------

// LegitimacyStatus is LegitimacyProfile.status (9.4).
type LegitimacyStatus string

const (
    LegitUnverified  LegitimacyStatus = "UNVERIFIED"
    LegitEligible    LegitimacyStatus = "ELIGIBLE"
    LegitConditional LegitimacyStatus = "CONDITIONAL"
    LegitSuspended   LegitimacyStatus = "SUSPENDED"
    LegitRevoked     LegitimacyStatus = "REVOKED"
    LegitExpired     LegitimacyStatus = "EXPIRED"
    LegitDisputed    LegitimacyStatus = "DISPUTED"
    LegitClosed      LegitimacyStatus = "CLOSED"
)

// ConfidenceLevel is UnifiedTrustProfile.confidence_level (9.5).
type ConfidenceLevel string

const (
    ConfUnassessed ConfidenceLevel = "UNASSESSED"
    ConfLow        ConfidenceLevel = "LOW"
    ConfMedium     ConfidenceLevel = "MEDIUM"
    ConfHigh       ConfidenceLevel = "HIGH"
)

// TrustTier is UnifiedTrustProfile.trust_tier (9.5).
type TrustTier string

const (
    TierUnassessed TrustTier = "UNASSESSED"
    TierNormal     TrustTier = "NORMAL"
    TierObserved   TrustTier = "OBSERVED"
    TierRestricted TrustTier = "RESTRICTED"
    TierHighRisk   TrustTier = "HIGH_RISK"
    TierFrozen     TrustTier = "FROZEN"
)

// DomainType enumerates business domains (9.6).
type DomainType string

const (
    DomainDigitalKey  DomainType = "DIGITAL_KEY"
    DomainOTA         DomainType = "OTA"
    DomainV2X         DomainType = "V2X"
    DomainDiagnostic  DomainType = "DIAGNOSTIC"
    DomainRecovery    DomainType = "RECOVERY"
)

// TrustEventType is TrustEvent.event_type (9.7).
type TrustEventType string

const (
    EvtSettlementResult     TrustEventType = "SETTLEMENT_RESULT"
    EvtIdentityConflict     TrustEventType = "IDENTITY_CONFLICT"
    EvtBindingIncident      TrustEventType = "BINDING_INCIDENT"
    EvtKeyIncident          TrustEventType = "KEY_INCIDENT"
    EvtRevocationViolation  TrustEventType = "REVOCATION_VIOLATION"
    EvtEvidenceFailure      TrustEventType = "EVIDENCE_FAILURE"
    EvtRecoveryResult       TrustEventType = "RECOVERY_RESULT"
    EvtDisputeResult        TrustEventType = "DISPUTE_RESULT"
    EvtGovernanceAction     TrustEventType = "GOVERNANCE_ACTION"
    EvtRegulatoryAssertion  TrustEventType = "REGULATORY_ASSERTION"
)

// EventSeverity is TrustEvent.severity (9.7).
type EventSeverity string

const (
    SevInfo     EventSeverity = "INFO"
    SevLow      EventSeverity = "LOW"
    SevMedium   EventSeverity = "MEDIUM"
    SevHigh     EventSeverity = "HIGH"
    SevCritical EventSeverity = "CRITICAL"
)

// EventStatus is TrustEvent.status (9.7).
type EventStatus string

const (
    EvtProvisional EventStatus = "PROVISIONAL"
    EvtValidated   EventStatus = "VALIDATED"
    EvtFinalized   EventStatus = "FINALIZED"
    EvtRejected    EventStatus = "REJECTED"
    EvtReversed    EventStatus = "REVERSED"
)

// TrustDecision is TrustDecisionSnapshot.decision (9.8).
type TrustDecision string

const (
    DecAllow               TrustDecision = "ALLOW"
    DecAllowWithLimits     TrustDecision = "ALLOW_WITH_LIMITS"
    DecRequireStepUp       TrustDecision = "REQUIRE_STEP_UP"
    DecRequireMultiDomain  TrustDecision = "REQUIRE_MULTI_DOMAIN_APPROVAL"
    DecDeny                TrustDecision = "DENY"
    DecFreeze              TrustDecision = "FREEZE"
)

// RecoveryStatus is TrustRecoveryCase.status (9.15).
type RecoveryStatus string

const (
    RecOpen                RecoveryStatus = "OPEN"
    RecRemediationPending  RecoveryStatus = "REMEDIATION_PENDING"
    RecEvidenceReview      RecoveryStatus = "EVIDENCE_REVIEW"
    RecProbation           RecoveryStatus = "PROBATION"
    RecRestored            RecoveryStatus = "RESTORED"
    RecRejected            RecoveryStatus = "REJECTED"
    RecClosed              RecoveryStatus = "CLOSED"
)

// SubjectKind discriminates the Slice B scenario subjects (9.3-9.4).
type SubjectKind string

const (
    SubjectOrganization  SubjectKind = "ORGANIZATION"
    SubjectPrincipal     SubjectKind = "PRINCIPAL"
    SubjectDeviceBinding SubjectKind = "DEVICE_BINDING"
    SubjectVehicle       SubjectKind = "VEHICLE"
    SubjectGateway       SubjectKind = "GATEWAY"
)

// ---------------------------------------------------------------------------
// Deterministic hasher (mirrors packages/identityfoundation and trust/... so
// snapshot / profile digests are stable, language-neutral encodings).
// ---------------------------------------------------------------------------

type hasher struct {
    h   [32]byte
    buf []byte
}

func newHasher() *hasher { return &hasher{buf: make([]byte, 0, 256)} }

func (s *hasher) writeString(v string) { s.writeBytes([]byte(v)) }

func (s *hasher) writeBytes(v []byte) {
    s.buf = append(s.buf, v...)
    var scratch [4]byte
    binary.BigEndian.PutUint32(scratch[:], uint32(len(v)))
    s.buf = append(s.buf, scratch[:]...)
    s.evict()
}

func (s *hasher) writeU64(v uint64) {
    var scratch [8]byte
    binary.BigEndian.PutUint64(scratch[:], v)
    s.writeBytes(scratch[:])
}

func (s *hasher) writeU32(v uint32) {
    var scratch [4]byte
    binary.BigEndian.PutUint32(scratch[:], v)
    s.writeBytes(scratch[:])
}
func (s *hasher) writeU16(v uint16) {
    var scratch [2]byte
    binary.BigEndian.PutUint16(scratch[:], v)
    s.writeBytes(scratch[:])
}

func (s *hasher) writeU8(v uint8) {
    scratch := []byte{v}
    s.writeBytes(scratch)
}

func (s *hasher) writeBool(v bool) {
    if v {
        s.writeU8(1)
    } else {
        s.writeU8(0)
    }
}

func (s *hasher) evict() {
    if len(s.buf) < 64 {
        return
    }
    sum := sha256.Sum256(s.buf)
    s.h = sum
    s.buf = s.buf[:0]
}

func (s *hasher) sum() []byte {
    if len(s.buf) > 0 {
        sum := sha256.Sum256(s.buf)
        s.h = sum
        s.buf = s.buf[:0]
    }
    return s.h[:]
}

func digestHex(input []byte) string {
    sum := sha256.Sum256(input)
    return "0x" + hex.EncodeToString(sum[:])
}

// ---------------------------------------------------------------------------
// Slice B scenario subjects (9.3-9.4 trust_subject). These are plain data
// identities the legitimacy layer reasons over; they do NOT carry chain keys.
// ---------------------------------------------------------------------------

// LegitimacySubject is a Slice B scenario subject (Organization, Principal,
// DeviceBinding, Vehicle, Gateway). It references a trust_subject_id shared
// with LegitimacyProfile / UnifiedTrustProfile.
type LegitimacySubject struct {
    SubjectID      string // trust_subject_id
    Kind           SubjectKind
    ParentSubject  string // optional parent trust_subject_id (e.g. Binding -> Vehicle)
    NameHash       string // content-addressed display name (sensitive material off-chain, 63.1 #20)
    MemberOrgHash  string // membership / organization root for assertions
}

