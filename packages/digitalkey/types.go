package digitalkey

// Package digitalkey implements the WP5 digital-key governance engine for
// AegisTrust V2.4 (04 §WP5 / 06 V-DIGITAL-KEY, CR-AT-009 APPROVED). It is the
// OFF-CHAIN authoritative engine for:
//
//   - Grant / Lease 分离：Grant 是所有权授予的持久访问，Lease 是引用一个
//     TrustDecisionSnapshot 的临时访问。租赁是否可离线使用由所引用的
//     快照决策决定（RESTRICTED / DENY / FREEZE 禁止离线 START）。
//   - UseSlot 双端消费：同一时间槽由“手机先验车”（openSlot）与“车辆验手机”
//     （claimSlot）双端各自消费，违约/未按序消费视为不完整（单端回执不结算）。
//   - 双回执：startReceipt + endReceipt 都提交后槽位才算 settled；只提交一端
//     的槽位保持 pending（单端回执不结算）。
//   - Profile：OWNER / RENTAL / VALET / MAINTENANCE 四类关系。
//   - 所有权转移 + 丢失策略：转移关闭旧车主的 Grant/Lease；丢失报告撤销离线
//     lease，旧 Lease 的离线边界（transferBoundary）被诚实处理——不“偷”过边界。
//
// 区块链只锚定 grant/lease/useslot/receipt 的确定性哈希（见合约
// DigitalKeyGovernanceRegistry），是信任锚而非认证替代：验签/验证发生在
// 本引擎内。
import "time"

// Profile is the relationship class a digital-key grant/lease belongs to.
// It mirrors 04 §WP5 (Profile：OWNER/RENTAL/VALET/MAINTENANCE).
type Profile string

const (
	ProfileOwner       Profile = "OWNER"
	ProfileRental      Profile = "RENTAL"
	ProfileValet       Profile = "VALET"
	ProfileMaintenance Profile = "MAINTENANCE"
)

// LeaseStatus reflects offline-access-lease.schema.json `status`.
type LeaseStatus string

const (
	LeaseStatusActive    LeaseStatus = "ACTIVE"
	LeaseStatusPending   LeaseStatus = "PENDING"
	LeaseStatusRevoked   LeaseStatus = "REVOKED"
	LeaseStatusSettled   LeaseStatus = "SETTLED"
	LeaseStatusTerminated LeaseStatus = "TERMINATED" // lost / transfer closed
)

// GrantStatus reflects a grant lifecycle.
type GrantStatus string

const (
	GrantStatusActive GrantStatus = "ACTIVE"
	GrantStatusRevoked GrantStatus = "REVOKED"
	GrantStatusTerminated GrantStatus = "TERMINATED"
)

// SlotStatus reflects a UseSlot dual-ended consumption state.
type SlotStatus string

const (
	SlotStatusOpen      SlotStatus = "OPEN"      // phone-side opened, awaiting vehicle claim
	SlotStatusClaimed   SlotStatus = "CLAIMED"   // vehicle-side claimed (phone-start consumed)
	SlotStatusStarted   SlotStatus = "STARTED"   // both ends consumed, in use
	SlotStatusPending   SlotStatus = "PENDING"   // started but only one receipt submitted
	SlotStatusSettled   SlotStatus = "SETTLED"   // dual receipts both submitted => settled
	SlotStatusAborted   SlotStatus = "ABORTED"   // double-spend / out-of-sequence => aborted
	SlotStatusExpired   SlotStatus = "EXPIRED"   // slot window lapsed without settlement
)

// allProfiles / allLeaseStatuses are the frozen enums (round-trip validation).
var allProfiles = []Profile{ProfileOwner, ProfileRental, ProfileValet, ProfileMaintenance}

var allLeaseStatuses = []LeaseStatus{LeaseStatusActive, LeaseStatusPending, LeaseStatusRevoked,
	LeaseStatusSettled, LeaseStatusTerminated}

// Grant is a persistent, ownership-derived access grant. It does NOT carry a
// TrustDecision reference: ownership-derived access is the base. Leases carry
// the TrustDecision snapshot.
type Grant struct {
	GrantID           string    // 0x64
	VehicleID         string    // 0x64
	OwnerID           string    // 0x64 owner (grantor)
	GranteeDeviceID   string    // 0x64 bound device
	Profile           Profile
	AllowedActionBitmap string  // e.g. "START,UNLOCK"
	ValidFrom         time.Time
	ValidUntil        time.Time
	Status            GrantStatus
	CreatedAt         time.Time
}

// Lease is a temporary access right that REFERENCES a frozen TrustDecisionSnapshot
// (offline-access-lease.schema.json: trust_decision_snapshot_id + grant_id). A lease
// may only be exercised offline when the referenced decision is ALLOW /
// ALLOW_WITH_LIMITS; DENY / FREEZE / RESTRICTED forbid offline START.
type Lease struct {
	LeaseID                string    // 0x64 (schema: lease_id)
	GrantID                string    // 0x64 (schema: grant_id) parent grant
	CheckpointID           string    // 0x64 key-slot checkpoint binding
	DeviceBindingID        string    // 0x64 (schema: device_binding_id)
	VehicleID              string    // 0x64 (schema: vehicle_id)
	GatewayBindingID       string    // 0x64 (schema: gateway_binding_id)
	Profile                Profile
	AllowedActionBitmap    string
	SlotStart              uint32    // schema: slot_start (use window)
	SlotEnd                uint32    // schema: slot_end
	ValidFrom              uint64
	ValidUntil             uint64
	SettlementDeadline     uint64    // schema: settlement_deadline
	TrustDecisionSnapshotID string  // 0x64 referenced decision
	DecisionDecision       string    // decoded decision (ALLOW/DENY/FREEZE/...)
	Status                 LeaseStatus
	CreatedAt              time.Time
}

// Slot is a single use-slot under a lease, consumed by BOTH ends (phone-first
// openSlot then vehicle-first claimSlot) before it can be settled by dual
// receipts. Double-spend of the same slot is rejected.
type Slot struct {
	SlotID       string // 0x64
	LeaseID      string
	VehicleID    string
	DeviceID     string
	StartAt      uint64 // epoch seconds (slot_start)
	EndAt        uint64 // slot_end
	Status       SlotStatus
	PhoneIssued  bool // phone-side consumed (openSlot issued a signed nonce)
	VehicleSeen  bool // vehicle-side consumed (claimSlot verified presence)
	StartReceipt string // 0x64 start receipt (if any)
	EndReceipt   string // 0x64 end receipt (if any)
	CreatedAt    time.Time
}

// ReceiptKind differentiates the two ends of a use-slot settlement.
type ReceiptKind string

const (
	ReceiptKindStart ReceiptKind = "START_RECEIPT"
	ReceiptKindEnd   ReceiptKind = "END_RECEIPT"
)

// Receipt is a single-end consumption receipt. A use-slot only SETTLES when both
// a START_RECEIPT and an END_RECEIPT have been submitted (双回执 / 单端回执不结算).
type Receipt struct {
	ReceiptID string
	SlotID    string
	Kind      ReceiptKind
	DeviceID  string // device that submitted it
	Submitted time.Time
	ReceiptHash string // 0x64 deterministic receipt digest
}
