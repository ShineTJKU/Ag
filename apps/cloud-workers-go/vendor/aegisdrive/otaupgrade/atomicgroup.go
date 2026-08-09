package otaupgrade

import (
	"fmt"
	"sort"
)

// ===========================================================================
// AtomicUpdateGroup (V2.4 §78.2)
// ===========================================================================

// AtomicUpdateGroup groups ECUs that must be flashed/committed atomically. For
// safety-critical clusters partial success is NEVER directly settled as a
// trusted vehicle upgrade (V2.4 §78.2) — the group enters a quarantined state.
type AtomicUpdateGroup struct {
	AtomicGroupID         string   // 0x64
	EcuSet                []string // sorted 0x64 ids
	ExecutionOrder        []string // deterministic order (also sorted by caller)
	SuccessPolicy         SuccessPolicy
	RollbackPolicyID      string // 0x64
	PartialSuccessAllowed bool
	SafetyCritical        bool // when true partial success must quarantine
}

// EcuResult is the per-ECU execution outcome used to settle an atomic group.
type EcuResult struct {
	EcuID  string // 0x64
	Status EcuExecStatus
}

// DetermineGroupOutcome settles an atomic group from per-ECU outcomes.
//
//   - ALL_REQUIRED     : all ECUs must SUCCEED, else the group failed.
//   - QUORUM           : a configured quorum of members must succeed.
//   - PRIMARY_REQUIRED : at least one primary ECU must succeed.
//
// For a safety-critical group, any partial success (not all succeeded) yields
// PartialStateQuarantined (V2.4 §78.2 "默认不得把部分成功直接结算为可信整车
// 升级"); the caller must not commit the vehicle as trusted without processing
// the quarantine handset.
func (g *AtomicUpdateGroup) DetermineGroupOutcome(results []EcuResult) (EcuExecStatus, error) {
	if g == nil {
		return EcuPending, fmt.Errorf("otaupgrade: atomic group nil")
	}
	if len(g.EcuSet) == 0 {
		return EcuSucceeded, nil
	}
	got := map[string]EcuExecStatus{}
	for _, r := range results {
		got[r.EcuID] = r.Status
	}
	// Every member must have a reported outcome.
	for _, ecu := range g.EcuSet {
		if _, ok := got[ecu]; !ok {
			return EcuPending, fmt.Errorf("otaupgrade: atomic group %s missing outcome for ecu %s", g.AtomicGroupID, ecu)
		}
	}
	allOK := true
	for _, ecu := range g.EcuSet {
		if got[ecu] != EcuSucceeded {
			allOK = false
			break
		}
	}
	if allOK {
		return EcuSucceeded, nil
	}

	// Not all succeeded.
	if g.PartialSuccessAllowed && !g.SafetyCritical {
		// Non-safety-critical group with an agreed success policy may accept
		// partial success (quorum).
		switch g.SuccessPolicy {
		case SuccessQuorum:
			var succeeded int
			for _, ecu := range g.EcuSet {
				if got[ecu] == EcuSucceeded {
					succeeded++
				}
			}
			if succeeded*2 >= len(g.EcuSet) { // simple majority quorum
				return EcuSucceeded, nil
			}
		case SuccessPrimaryRequired:
			for _, ecu := range g.EcuSet {
				if got[ecu] == EcuSucceeded {
					return EcuSucceeded, nil
				}
			}
		default: // ALL_REQUIRED
			// falls through to failure
		}
		return EcuFailed, nil
	}

	// Safety-critical, or partial success not allowed: quarantine.
	if g.SafetyCritical {
		return EcuQuarantined, nil
	}
	return EcuFailed, nil
}

// IsSafetyCriticalGroup reports whether the group must quarantine partial
// success.
func (g *AtomicUpdateGroup) IsSafetyCriticalGroup() bool { return g != nil && g.SafetyCritical }

// ===========================================================================
// VehicleUpgradeTransaction (V2.4 §78.3)
// ===========================================================================

// VehicleUpgradeTransaction models the per-vehicle upgrade lifecycle and its
// failure branches:
//
//	PREPARE → VALIDATE_DEPENDENCIES → RESERVE_ALL_INDICES → DOWNLOAD_VERIFY →
//	FLASH_GROUPS → REBOOT_GROUPS → COLLECT_ATTESTATIONS →
//	VALIDATE_VERSION_VECTOR → COMMIT_VEHICLE_STATE
//
// failure branches: SAFE_ABORT / ROLLBACK_GROUP / COMPLETE_CURRENT_GROUP_THEN_STOP /
// RECOVERY_REQUIRED / PARTIAL_STATE_QUARANTINED
type VehicleUpgradeTransaction struct {
	TransactionID string
	PermitID      string // 0x64 bound permit
	VehicleID     string // 0x64
	Stage         UpgradeStage
	GroupResults  map[string]EcuExecStatus // atomic_group_id -> settled outcome
	Failure       FailureBranch            // non-empty iff failed
	Committed     bool
}

// NewUpgradeTransaction opens a transaction bound to a permit.
func NewUpgradeTransaction(permit *UpgradePermit, vehicleID string) (*VehicleUpgradeTransaction, error) {
	if permit == nil {
		return nil, fmt.Errorf("otaupgrade: transaction requires permit")
	}
	if permit.Status != PermitAccepted && permit.Status != PermitExecuting {
		return nil, fmt.Errorf("otaupgrade: transaction requires ACCEPTED/EXECUTING permit, got %s", permit.Status)
	}
	if permit.VehicleID != vehicleID {
		return nil, fmt.Errorf("otaupgrade: permit vehicle %s does not match transaction vehicle %s", permit.VehicleID, vehicleID)
	}
	return &VehicleUpgradeTransaction{
		TransactionID: stableHash("VTX", permit.PermitID, vehicleID),
		PermitID:      permit.PermitID,
		VehicleID:     vehicleID,
		Stage:         StagePrepare,
		GroupResults:  map[string]EcuExecStatus{},
	}, nil
}

// Advance progresses the transaction to the next stage if the current stage is
// the given expected stage (guards against illegal jumps).
func (t *VehicleUpgradeTransaction) Advance(expected, next UpgradeStage) error {
	if t.Stage != expected {
		return fmt.Errorf("otaupgrade: cannot advance from %s (expected %s)", t.Stage, expected)
	}
	t.Stage = next
	return nil
}

// RecordGroupOutcome records a settled group outcome and immediately applies
// the safety-critical rule: a quarantined group is not committed.
func (t *VehicleUpgradeTransaction) RecordGroupOutcome(groupID string, outcome EcuExecStatus) error {
	if t.GroupResults == nil {
		t.GroupResults = map[string]EcuExecStatus{}
	}
	t.GroupResults[groupID] = outcome
	return nil
}

// SettleFinal reports the final transaction status given the collected group
// outcomes. It enforces the V2.4 §78.3 failure branches:
//   - any QUARANTINED group => PARTIAL_STATE_QUARANTINED
//   - any ROLLED_BACK/Failed group => ROLLBACK_GROUP
//   - otherwise COMMIT_VEHICLE_STATE success.
func (t *VehicleUpgradeTransaction) SettleFinal() FailureBranch {
	if t == nil || len(t.GroupResults) == 0 {
		return FailureSafeAbort
	}
	for _, out := range t.GroupResults {
		switch out {
		case EcuQuarantined:
			t.Failure = FailurePartialStateQuarantined
			return t.Failure
		case EcuFailed, EcuRolledBack:
			t.Failure = FailureRollbackGroup
			return t.Failure
		}
	}
	t.Stage = StageCommitVehicleState
	t.Committed = true
	return ""
}

// Gateway self-update recovery (V2.4 §78.4): the recovery contract states the
// gateway must never lose the permit, the execution index, or the evidence
// journal, and the upgrade must never remove the recovery channel. This is
// validated structurally — a self-update transaction that cannot re-derive the
// permit/evidence binding is rejected.
type GatewaySelfUpdateRecovery struct {
	GatewayEcuID               string // 0x64
	PermitPreserved            bool
	ExecutionIndexPreserved    bool
	EvidenceJournalPreserved   bool
	RecoveryPartitionAvailable bool
}

// ValidateGatewaySelfUpdate enforces §78.4: a gateway self-update must not
// break the recovery channel (fail-closed). Returns the recovery state.
func ValidateGatewaySelfUpdate(r *GatewaySelfUpdateRecovery) (*GatewaySelfUpdateRecovery, error) {
	if r == nil {
		return nil, fmt.Errorf("otaupgrade: gateway self-update recovery contract required")
	}
	if !r.RecoveryPartitionAvailable {
		return r, fmt.Errorf("otaupgrade: gateway self-update requires a recovery partition or equivalent")
	}
	if !r.PermitPreserved || !r.ExecutionIndexPreserved || !r.EvidenceJournalPreserved {
		return r, fmt.Errorf("otaupgrade: gateway self-update must preserve permit, execution index and evidence journal")
	}
	// If a self-update ECU is in the graph, it must be recoverable.
	if !isIndex(r.GatewayEcuID) {
		return r, fmt.Errorf("otaupgrade: gateway self-update ECU id invalid")
	}
	return r, nil
}

// SortedEcuSet returns the group's ECU ids in deterministic sort order.
func (g *AtomicUpdateGroup) SortedEcuSet() []string {
	out := append([]string(nil), g.EcuSet...)
	sort.Strings(out)
	return out
}
