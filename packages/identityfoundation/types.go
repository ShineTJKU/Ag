// Package identityfoundation implements the AegisTrust V2.9.1 public identity
// foundation (WP1 / 62 Slice A): the control-state -> governance-projection ->
// capability-epoch layer shared by the digital-key / OTA / V2X closed loops.
//
// It models the V2.9.1 spec objects that were marked NOT_IMPLEMENTED in the WP0
// AS-IS audit (gap-matrix capability rows 1/6/7):
//   - KeriKeyStateRef             (5.8, per pre-approved A3 KERI adaptation
//                                  strategy: a state-REFERENCE object, not a
//                                  full KEL replay; Besu stores only the
//                                  validation reference and governance state)
//   - GovernanceProjection        (3.3 / 5.9 M5 / AD-05; consortium
//                                  qualification, relationship, policy and
//                                  revocation formed over a finalized
//                                  KeriKeyStateRef)
//   - RootControlEpoch /
//     DomainGovernanceEpoch /
//     DomainDependencyRef         (6.3)
//   - DomainCapabilityEpoch /
//     DomainUseKeyEpoch           (6.5, separating permission state from
//                                  purpose keys; replacing the historical
//                                  mixed CapabilityKeyEpoch alias)
//   - EffectiveAuthoritySnapshot  (6.8, derived on-demand for high-value ops)
//
// The package is a pure, deterministic state-machine library with no database
// or chain coupling. Auditable objects expose a deterministic digest and a
// Verify() method that re-derives the digest from the same inputs (independent
// re-derivation by an auditor), mirroring 6.8 "same input, same chain finality
// and same PolicyEpoch must recompute the same snapshot" and the existing
// trust/decision.go pattern. The MySQL/chain-event projection (53.3: MySQL is
// a projection after chain-event consumption) is represented by
// FoundationStore/ChainEvent so a later WP can wire a real projection consumer
// without changing these invariants.
package identityfoundation

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

// ---------------------------------------------------------------------------
// Status enumerations (5.8 / 6.3 / 6.5 / 6.8)
// ---------------------------------------------------------------------------

// KeriStateRefStatus is the KeriKeyStateRef lifecycle.
type KeriStateRefStatus string

const (
	KeriProposed    KeriStateRefStatus = "PROPOSED"
	KeriVerified    KeriStateRefStatus = "KERI_VERIFIED"
	KeriFinalized   KeriStateRefStatus = "FINALIZED"
	KeriConflicted  KeriStateRefStatus = "CONFLICTED"
	KeriSuperseded  KeriStateRefStatus = "SUPERSEDED"
)

// RootControlStatus is the RootControlEpoch state machine (6.3).
type RootControlStatus string

const (
	RootVerified     RootControlStatus = "VERIFIED"
	RootForked       RootControlStatus = "FORKED"
	RootRecoveryReq  RootControlStatus = "RECOVERY_REQUIRED"
	RootSuperseded   RootControlStatus = "SUPERSEDED"
)

// DomainGovernanceStatus is the DomainGovernanceEpoch state machine (6.3).
type DomainGovernanceStatus string

const (
	DomainProposed   DomainGovernanceStatus = "PROPOSED"
	DomainActive     DomainGovernanceStatus = "ACTIVE"
	DomainRestricted DomainGovernanceStatus = "RESTRICTED"
	DomainFrozen     DomainGovernanceStatus = "FROZEN"
	DomainSuperseded DomainGovernanceStatus = "SUPERSEDED"
)

// DomainType enumerates the supported business domains (6.3 domain_id).
type DomainType string

const (
	DomainDigitalKey DomainType = "DIGITAL_KEY"
	DomainOTA        DomainType = "OTA"
	DomainV2X        DomainType = "V2X"
	DomainDiagnostic DomainType = "DIAGNOSTIC"
)

// DomainDependencyType enumerates cross-domain propagation dependency types
// (6.3 DomainDependencyRef.dependency_type).
type DomainDependencyType string

const (
	DepRootControl      DomainDependencyType = "ROOT_CONTROL"
	DepSharedBinding    DomainDependencyType = "SHARED_BINDING"
	DepSharedHardware   DomainDependencyType = "SHARED_HARDWARE"
	DepOrgQualification DomainDependencyType = "ORGANIZATION_QUALIFICATION"
	DepDomainLocal      DomainDependencyType = "DOMAIN_LOCAL"
)

// CapabilityStatus is the DomainCapabilityEpoch state machine (6.5).
type CapabilityStatus string

const (
	CapProposed   CapabilityStatus = "PROPOSED"
	CapActive     CapabilityStatus = "ACTIVE"
	CapVerifyOnly CapabilityStatus = "VERIFY_ONLY"
	CapExhausted  CapabilityStatus = "EXHAUSTED"
	CapSuspended  CapabilityStatus = "SUSPENDED"
	CapRetired    CapabilityStatus = "RETIRED"
	CapRevoked    CapabilityStatus = "REVOKED"
	CapConflicted CapabilityStatus = "CONFLICTED"
)

// UseKeyStatus is the DomainUseKeyEpoch state machine (6.5).
type UseKeyStatus string

const (
	UseKeyActive     UseKeyStatus = "ACTIVE"
	UseKeyVerifyOnly UseKeyStatus = "VERIFY_ONLY"
	UseKeyRetired    UseKeyStatus = "RETIRED"
	UseKeyRevoked    UseKeyStatus = "REVOKED"
	UseKeyConflicted UseKeyStatus = "CONFLICTED"
)

// UseKeyPurpose is the purpose-separated key kind (6.5 key_purpose).
type UseKeyPurpose string

const (
	PurposeAuthSign     UseKeyPurpose = "AUTH_SIGN"
	PurposeKeyAgreement UseKeyPurpose = "KEY_AGREEMENT"
	PurposeV2XPseudo    UseKeyPurpose = "V2X_PSEUDONYM"
	PurposeEvidenceSign UseKeyPurpose = "EVIDENCE_SIGN"
)

// AuthorityDecision is the EffectiveAuthoritySnapshot decision (6.8).
type AuthorityDecision string

const (
	DecisionAllow         AuthorityDecision = "ALLOW"
	DecisionAllowLimits   AuthorityDecision = "ALLOW_WITH_LIMITS"
	DecisionRequireStepUp AuthorityDecision = "REQUIRE_STEP_UP"
	DecisionDeny          AuthorityDecision = "DENY"
	DecisionFreeze        AuthorityDecision = "FREEZE"
)

// GovernanceProjectionStatus is the GovernanceProjection lifecycle (3.3/5.9).
type GovernanceProjectionStatus string

const (
	GovProposed   GovernanceProjectionStatus = "PROPOSED"
	GovFinalized  GovernanceProjectionStatus = "FINALIZED"
	GovSuperseded GovernanceProjectionStatus = "SUPERSEDED"
	GovRevoked    GovernanceProjectionStatus = "REVOKED"
)

// ---------------------------------------------------------------------------
// Deterministic hasher (mirrors trust/decision.go's newHasher pattern so
// snapshot/state digests are stable, language-neutral encodings).
// ---------------------------------------------------------------------------

type hasher struct {
	h   [32]byte
	buf []byte
}

func newHasher() *hasher {
	return &hasher{buf: make([]byte, 0, 256)}
}

func (s *hasher) writeString(v string) { s.writeBytes([]byte(v)) }

func (s *hasher) writeBytes(v []byte) {
	s.buf = append(s.buf, v...)
	// record a length prefix so distinct tuples cannot collide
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

func (s *hasher) writeByteSet(v ...string) {
	for _, e := range v {
		s.writeString(e)
	}
	s.writeBytes([]byte("END:BYTESET"))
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

