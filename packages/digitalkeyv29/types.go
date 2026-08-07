// Package digitalkeyv29 implements the V2.9.1 digital-key minimal closed loop
// (development baseline s10-16, Slice C). It is the OFF-CHAIN authoritative
// engine for:
//
//   - DigitalKeyGrant  (s10.4): request/approval separation, UNLOCK capability,
//     binds principal/device/vehicle/gateway + allowed_action_bitmap.
//   - OfflineAccessLease (s11.2): references a frozen check point and a
//     governing TrustDecision snapshot; RESTRICTED forbids offline START (s11.2 /
//     63.2 #34). Short lease, finite slot, revocation increments (12.1).
//   - UseSlot dual-ended consumption (s13): phone FREE-RESERVED-PRESENTED-USED
//     (no rollback) and vehicle UNSEEN-ACCEPTED-EXECUTED. Global uniqueness key
//     grant_id+capability_epoch+slot_epoch+slot_index. DOUBLE_USE_CONFLICT
//     freezes Grant + TrustView (63.2 #40/#41/#44).
//   - DigitalKeyContextHash (s14.2) for offline mutual authentication (M1..M3).
//   - Dual receipts (s15): MobileUseReceipt + VehicleUseReceipt, consistency
//     conditions; single-ended receipts can never SETTLE (63.2 #42/#43).
//   - Networked settlement (s16): recompute EvidenceRoot, compare receipts,
//     produce a settlement final state; Evidence/Settlement role separation.
//
// The blockchain anchors deterministic hashes only (trust anchor, not an
// authentication substitute): signatures/verification happen inside this engine.
package digitalkeyv29

import (
	"time"

	"aegisdrive/trust"
)

// Action is the digital-key operation bitmap element (UNLOCK on Slice C).
type Action string

const (
	ActionUnlock Action = "UNLOCK"
	ActionStart  Action = "START"
	ActionTrunk  Action = "TRUNK"
)

// GrantStatus is the V2.9.1 s10.4 DigitalKeyGrant status lifecycle.
type GrantStatus string

const (
	GrantStatusProposed   GrantStatus = "PROPOSED"
	GrantStatusApproved   GrantStatus = "APPROVED"
	GrantStatusActive     GrantStatus = "ACTIVE"
	GrantStatusSuspended  GrantStatus = "SUSPENDED"
	GrantStatusMigrating  GrantStatus = "MIGRATING"
	GrantStatusRevoked    GrantStatus = "REVOKED"
	GrantStatusExpired    GrantStatus = "EXPIRED"
	GrantStatusConflicted GrantStatus = "CONFLICTED"
	GrantStatusClosed     GrantStatus = "CLOSED"
)

// LeaseStatus is the V2.9.1 s11.2 OfflineAccessLease status lifecycle.
type LeaseStatus string

const (
	LeaseStatusProposed          LeaseStatus = "PROPOSED"
	LeaseStatusIssued            LeaseStatus = "ISSUED"
	LeaseStatusInstalled         LeaseStatus = "INSTALLED"
	LeaseStatusActive            LeaseStatus = "ACTIVE"
	LeaseStatusExhausted         LeaseStatus = "EXHAUSTED"
	LeaseStatusSuspended         LeaseStatus = "SUSPENDED"
	LeaseStatusRevoked           LeaseStatus = "REVOKED"
	LeaseStatusExpired           LeaseStatus = "EXPIRED"
	LeaseStatusSettlementPending LeaseStatus = "SETTLEMENT_PENDING"
	LeaseStatusClosed            LeaseStatus = "CLOSED"
	LeaseStatusConflicted        LeaseStatus = "CONFLICTED"
)

// PhoneSlotState is the phone-side UseSlot state (13.1). NB:
// RESERVED/PRESENTED may only go to ABORTED_BURNED (or forward); FREE can never
// be recovered once a slot is reserved.
type PhoneSlotState string

const (
	PhoneFree          PhoneSlotState = "FREE"
	PhoneReserved      PhoneSlotState = "RESERVED"
	PhonePresented     PhoneSlotState = "PRESENTED"
	PhoneUsed          PhoneSlotState = "USED"
	PhoneAbortedBurned PhoneSlotState = "ABORTED_BURNED"
)

// VehicleSlotState is the vehicle-side UseSlot state (13.2).
type VehicleSlotState string

const (
	VehicleUnseen          VehicleSlotState = "UNSEEN"
	VehicleAccepted        VehicleSlotState = "ACCEPTED"
	VehicleExecuted        VehicleSlotState = "EXECUTED"
	VehicleRejected        VehicleSlotState = "REJECTED"
	VehicleExecutionFailed VehicleSlotState = "EXECUTION_FAILED"
)

// UseSlot is a single use-slot under a lease, consumed by BOTH ends before it
// can settle (13). Its global uniqueness key is
// grant_id + capability_epoch + slot_epoch + slot_index (13.3).
type UseSlot struct {
	SlotID  string
	LeaseID string
	// Global uniqueness key (13.3).
	GrantID         string
	CapabilityEpoch uint64
	SlotEpoch       uint64
	SlotIndex       uint32

	VehicleID        string
	GatewayBindingID string
	DeviceBindingID  string
	SessionID        string

	StartAt uint64 // slot window start (epoch seconds)
	EndAt   uint64 // slot window end

	PhoneState   PhoneSlotState
	VehicleState VehicleSlotState

	PhoneCounter                 uint64
	VehicleCounter               uint64
	PhoneNonce                   string
	VehicleNonce                 string
	PhoneEphemeral               string
	VehicleEphemeral             string
	PhoneNoncesSeen              []string // nonce-history guard (13.1): phone nonce replay must be rejected
	VehicleNoncesSeen            []string // nonce-history guard (13.2): vehicle nonce replay must be rejected
	ProximityResult              string   // PASS | FAIL digest (14.4)
	ProximityMode                string   // proximity policy mode bound into context (14.4)
	ProximitySessionHashOverride string   // raw NFC/UWB session hash (final action ctx)

	ContextHash string // DigitalKeyContextHash (14.2)

	StartReceiptID string
	EndReceiptID   string

	CreatedAt time.Time
}

// ReceiptKind differentiates the two ends of a use-slot settlement (15).
type ReceiptKind string

const (
	ReceiptKindMobile  ReceiptKind = "MOBILE"
	ReceiptKindVehicle ReceiptKind = "VEHICLE"
)

// MobileUseReceipt is s15.1 (phone end).
type MobileUseReceipt struct {
	ReceiptID string
	SessionID string
	GrantID   string
	LeaseID   string
	SlotID    string

	DeviceBindingID string
	VehicleID       string

	RequestedAction        Action
	FinalActionContextHash string
	ProximitySessionHash   string

	PhoneCounter uint64
	ResultSeen   ReceiptResult

	PreviousEventHash string
	EventHash         string
	Signature         string
}

// VehicleUseReceipt is s15.2 (vehicle end).
type VehicleUseReceipt struct {
	ReceiptID string
	SessionID string
	GrantID   string
	LeaseID   string
	SlotID    string

	DeviceBindingID  string
	VehicleID        string
	GatewayBindingID string

	ApprovedAction Action
	ActualAction   Action

	ProximityResult      string
	ProximitySessionHash string

	StateBeforeHash string
	StateAfterHash  string
	ExecutionResult ReceiptResult

	VehicleCounter uint64

	PreviousEventHash string
	EventHash         string
	Signature         string
}

// ReceiptResult mirrors schema enum result_seen / execution_result.
type ReceiptResult string

const (
	ResultSuccess ReceiptResult = "SUCCESS"
	ResultFailed  ReceiptResult = "FAILED"
	ResultUnknown ReceiptResult = "UNKNOWN"
)

// SettlementFinal is the s16.2 final settlement state.
type SettlementFinal string

const (
	SettlementValid              SettlementFinal = "SETTLED_VALID"
	SettlementValidWithWarning   SettlementFinal = "SETTLED_VALID_WITH_WARNING"
	SettlementStaleCheckpoint    SettlementFinal = "STALE_CHECKPOINT_USE"
	SettlementRevokedBeforeUse   SettlementFinal = "REVOKED_BEFORE_USE"
	SettlementDoubleUseConflict  SettlementFinal = "DOUBLE_USE_CONFLICT"
	SettlementDeviceClone        SettlementFinal = "DEVICE_CLONE_SUSPECTED"
	SettlementActionScopeVio     SettlementFinal = "ACTION_SCOPE_VIOLATION"
	SettlementActionMismatch     SettlementFinal = "ACTION_EVIDENCE_MISMATCH"
	SettlementProximityInvalid   SettlementFinal = "PROXIMITY_EVIDENCE_INVALID"
	SettlementEvidenceIncomplete SettlementFinal = "EVIDENCE_INCOMPLETE"
	SettlementLate               SettlementFinal = "LATE_SETTLEMENT"
	SettlementRejected           SettlementFinal = "REJECTED"
)

// DigitalKeyGrant is s10.4.
type DigitalKeyGrant struct {
	GrantID string

	IssuerPrincipalID      string
	GranteePrincipalID     string
	GranteeDeviceBindingID string
	VehicleID              string
	GatewayBindingID       string
	AllowedActionBitmap    string // comma-separated Action list

	ValidFrom  uint64
	ValidUntil uint64

	MaximumTotalUses   uint32
	MaximumOfflineUses uint32

	ParentGrantID   string
	DelegationDepth uint8

	GrantEpoch    uint64
	PolicyVersion uint32

	LegitimacySnapshotRoot  string
	DigitalKeyTrustViewHash string
	TrustDecisionSnapshotID string

	Status    GrantStatus
	UsedCount uint32
	CreatedAt time.Time
}

// OfflineAccessLease is s11.2.
type OfflineAccessLease struct {
	LeaseID string
	GrantID string

	CheckpointID    string
	CheckpointEpoch uint64

	DeviceBindingID  string
	VehicleID        string
	GatewayBindingID string

	AllowedActionBitmap string

	SlotEpoch uint64
	SlotStart uint32
	SlotEnd   uint32

	MaxUnlockUses uint16
	MaxStartUses  uint16
	MaxTrunkUses  uint16

	ValidFrom          uint64
	ValidUntil         uint64
	SettlementDeadline uint64

	TrustDecisionSnapshotID string
	TrustDecision           trust.Decision
	ContextualRiskLevel     uint8

	Status     LeaseStatus
	UsedUnlock uint16
	UsedStart  uint16
	UsedTrunk  uint16
	CreatedAt  time.Time
}

// Settlement is one networked settlement run over a use-slot's dual receipts
// (s16). Evidence and Settlement roles are separated: the engine emits an
// EvidenceRoot from the receipt pair and a downstream settlement consumes it.
type Settlement struct {
	SettlementID string
	SlotID       string
	LeaseID      string
	GrantID      string

	MobileReceiptID  string
	VehicleReceiptID string

	MobileEventHash  string
	VehicleEventHash string
	EvidenceRoot     string // recomputed DigitalKeyEvidenceRoot (16.1)

	FinalState SettlementFinal
	Detail     string
	SettledAt  time.Time
}

// TrustViewRef carries the governing trust decision a grant/lease references
// (63.2 #32). RESTRICTED / DENY forbid offline START.
type TrustViewRef struct {
	TrustViewHash       string
	TrustDecisionID     string
	Decision            trust.Decision
	RestrictionState    trust.RestrictionState // NONE | RESTRICTED (deny offline)
	SlotEpochAuthorized bool
}
