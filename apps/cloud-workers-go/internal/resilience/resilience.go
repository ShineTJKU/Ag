// Package resilience implements the DR / RPO-RTO / health-state core for
// AegisTrust V2.4 WP10 (preview.md §73, 07 runbook, 06 V-RESILIENCE).
//
// It provides the OFF-CHAIN deterministic resilience model:
//
//   - RPOTargets:  the codified per-component availability / RPO / RTO table
//     (preview.md §73.1, TARGET-PROPOSED / NOT-VALIDATED -> must
//     report as proposed, never as validated SLA).
//   - HealthState: the frozen operational health state machine READY /
//     DEGRADED / READ_ONLY / FROZEN / RECOVERY (07 §3). Callers
//     gate business admission on this state.
//   - ChainQuorumGuard: detects quorum loss via finality-stall and single
//     validator loss (06 V-RESILIENCE "失去法定人数 / 单节点丢失").
//   - KMSGuard:     fail-closed KMS outage policy (no new KeyGrant, no plaintext
//     CEK cache; 73.3 / V-RESILIENCE "KMS中断").
//   - ClockGuard:   monotonic time guard that rejects clock rollback (T-14 /
//     V-RESILIENCE "时钟回拨").
//   - RecoveryStaging: staged MySQL/MinIO recovery pipeline (73.4) that never
//     overwrites chain authority (07 MySQL损坏 / V-RESILIENCE
//     "MySQL恢复 / MinIO对象丢失").
//   - BreachResponse: detect->contain->identify->rotate->preserve->assess->
//     notify->remediate pipeline (82.6).
//   - DRDrill:      the frozen disaster-recovery drill scenario registry (73.5).
//
// The blockchain is the final trust anchor for quorum/finality decisions; this
// package only *observes* the chain (block progression) and records DR
// evidence — it never bypasses chain finality.
package resilience

import "time"

// ComponentID identifies a resilience-tracked component (preview.md §73.1).
type ComponentID string

const (
	ComponentIdentityAPI  ComponentID = "identity-control-api"
	ComponentChain        ComponentID = "besu-chain"
	ComponentMysql        ComponentID = "mysql-projection"
	ComponentMinIO        ComponentID = "minio-evidence"
	ComponentCheckpoint   ComponentID = "checkpoint-service"
	ComponentKeyDelivery  ComponentID = "key-delivery-service"
	ComponentGatewayLocal ComponentID = "gateway-local-state"
)

// RPOTarget is the codified availability / RPO / RTO target for one component
// (preview.md §73.1). RPO/RTO are TARGET-PROPOSED and MUST be reported as such
// until validated by a live DR drill.
type RPOTarget struct {
	Component    ComponentID
	Availability string // e.g. "99.9%"
	RPO          time.Duration
	RTO          time.Duration
	// RPODescription is the human form (e.g. "≤5分钟"); kept for audit clarity.
	RPODescription string
	RTODescription string
}

// RPOTargets returns the FROZEN per-component RPO/RTO target table. The
// Validated flag is always false at cold start; a DR drill must validate it.
func RPOTargets() []RPOTarget {
	min5 := 5 * time.Minute
	min30 := 30 * time.Minute
	h4 := 4 * time.Hour
	min15 := 15 * time.Minute
	previewRot30 := 30 * time.Minute
	return []RPOTarget{
		{Component: ComponentIdentityAPI, Availability: "99.9%", RPO: min5, RTO: min30, RPODescription: "≤5分钟", RTODescription: "≤30分钟"},
		{Component: ComponentChain, Availability: "keep-BFT-quorum", RPO: 0, RTO: 60 * time.Minute, RPODescription: "0个终局区块", RTODescription: "≤60分钟恢复写入"},
		{Component: ComponentMysql, Availability: "99.9%", RPO: min5, RTO: min30, RPODescription: "≤5分钟", RTODescription: "≤30分钟"},
		{Component: ComponentMinIO, Availability: "99.9%", RPO: min15, RTO: h4, RPODescription: "≤15分钟", RTODescription: "≤4小时"},
		{Component: ComponentCheckpoint, Availability: "99.9%", RPO: 0, RTO: previewRot30, RPODescription: "≤1个checkpoint周期", RTODescription: "≤30分钟"},
		{Component: ComponentKeyDelivery, Availability: "99.95%", RPO: 0, RTO: 15 * time.Minute, RPODescription: "0个已确认KeyGrant", RTODescription: "≤15分钟"},
		{Component: ComponentGatewayLocal, Availability: "device-persistent", RPO: 0, RTO: 0, RPODescription: "0个已提交索引", RTODescription: "重启后自动恢复"},
	}
}

// TargetFor returns the RPO/RTO target for a component (or false).
func TargetFor(c ComponentID) (RPOTarget, bool) {
	for _, t := range RPOTargets() {
		if t.Component == c {
			return t, true
		}
	}
	return RPOTarget{}, false
}

// HealthState is the frozen operational health state machine (07 §3).
type HealthState string

const (
	StateReady    HealthState = "READY"     // accept new business
	StateDegraded HealthState = "DEGRADED"  // offline creds / local checkpoint only
	StateReadOnly HealthState = "READ_ONLY" // query/settle, no new auth
	StateFrozen   HealthState = "FROZEN"    // security freeze
	StateRecovery HealthState = "RECOVERY"  // recovering; must not show normal
)

// validHealthState reports membership.
func validHealthState(s HealthState) bool {
	switch s {
	case StateReady, StateDegraded, StateReadOnly, StateFrozen, StateRecovery:
		return true
	}
	return false
}

// AllowedByState reports whether an operation kind is permitted in a health
// state. This is the fail-closed entry gate (07 §3 admission semantics + §73.2
// chain-unavailable policy).
//
// Kinds:
//
//	type NewAuthorization      (high-risk online action / new Grant-Lease / new Permit)
//	type OfflineCredentialUse  (use an already-issued lease / checkpoint)
//	type QuerySettle           (read + settlement)
//	type AdminMaintenance      (operator maintenance)
type OperationKind string

const (
	OpNewAuthorization OperationKind = "NEW_AUTHORIZATION"
	OpOfflineUse       OperationKind = "OFFLINE_CREDENTIAL_USE"
	OpQuerySettle      OperationKind = "QUERY_SETTLE"
	OpAdminMaintenance OperationKind = "ADMIN_MAINTENANCE"
	OpOnchainWrite     OperationKind = "ONCHAIN_WRITE"
)

// AdmissionPolicy is a pure function mapping (state, op) -> allowed.
// It is deterministic and unit-testable; callers gate on its result.
func AdmissionPolicy(s HealthState, op OperationKind) bool {
	switch s {
	case StateFrozen:
		return op == OpAdminMaintenance
	case StateRecovery:
		return op == OpQuerySettle || op == OpAdminMaintenance
	case StateReadOnly:
		switch op {
		case OpQuerySettle, OpAdminMaintenance:
			return true
		}
		return false
	case StateDegraded:
		switch op {
		case OpOfflineUse, OpQuerySettle, OpAdminMaintenance:
			return true
		}
		return false
	case StateReady:
		return true
	}
	return false // unknown state: deny
}

// DrillKind is a frozen disaster-recovery drill scenario (preview.md §73.5).
type DrillKind string

const (
	DrillSingleValidatorLoss    DrillKind = "SINGLE_VALIDATOR_LOSS"
	DrillQuorumLoss             DrillKind = "QUORUM_LOSS"
	DrillMysqlPrimaryCorruption DrillKind = "MYSQL_PRIMARY_CORRUPTION"
	DrillMinioObjectLoss        DrillKind = "MINIO_OBJECT_LOSS"
	DrillIndexerRebuild         DrillKind = "INDEXER_REBUILD"
	DrillKMSUnavailable         DrillKind = "KMS_UNAVAILABLE"
	DrillGatewayPowerLoss       DrillKind = "GATEWAY_POWER_LOSS"
	DrillWorkerDuplicateConsume DrillKind = "WORKER_DUPLICATE_CONSUME"
	DrillCheckpointInterruption DrillKind = "CHECKPOINT_SERVICE_INTERRUPTION"
)

// DrillScenario describes one frozen DR drill (73.5). Each maps to one or more
// V-RESILIENCE acceptance items.
type DrillScenario struct {
	Kind         DrillKind
	Title        string
	AcceptanceID string // the 06 V-RESILIENCE item it covers
}

// DrillScenarios returns the FROZEN 9-scenario DR drill registry (§73.5),
// mapping each to its V-RESILIENCE acceptance item.
func DrillScenarios() []DrillScenario {
	return []DrillScenario{
		{Kind: DrillSingleValidatorLoss, Title: "单个Besu Validator丢失", AcceptanceID: "Besu单节点丢失"},
		{Kind: DrillQuorumLoss, Title: "失去法定人数", AcceptanceID: "链失法定人数"},
		{Kind: DrillMysqlPrimaryCorruption, Title: "MySQL主库损坏恢复", AcceptanceID: "MySQL恢复"},
		{Kind: DrillMinioObjectLoss, Title: "MinIO对象丢失恢复", AcceptanceID: "MinIO对象丢失"},
		{Kind: DrillIndexerRebuild, Title: "Chain Indexer从创世/快照重建", AcceptanceID: "Indexer重建"},
		{Kind: DrillKMSUnavailable, Title: "KMS/HSM暂时不可用", AcceptanceID: "KMS不可用"},
		{Kind: DrillGatewayPowerLoss, Title: "Gateway断电恢复", AcceptanceID: "Gateway断电"},
		{Kind: DrillWorkerDuplicateConsume, Title: "Worker重复消费", AcceptanceID: "outbox重复消费"},
		{Kind: DrillCheckpointInterruption, Title: "checkpoint签发服务中断", AcceptanceID: "Checkpoint服务停止"},
	}
}
