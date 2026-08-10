package authorityruntime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ecu_provider.go — RM2-07C SIMULATED_ECU_PROVIDER (Boundary B2,
// RM2_07_OTA_GOVERNANCE_SPLIT.md 07C: "ECU 可模拟执行（SIMULATED_ECU_PROVIDER），
// 但治理对象必须真多 ECU 模型"). The OTA install EXECUTION is performed against
// a TargetECU through an ECUExecutionProvider abstraction. In this milestone the
// provider is SIMULATED: it does not talk to real vehicle hardware (车端暂不改);
// it validates that the target binding is still lawful and records a simulated
// execution outcome on the binding (BOUND -> EXECUTED). A real hardware
// provider is a future slot (07G+ if/when the vehicle side returns); the
// governance chain does NOT depend on it.
//
// The provider consumes a release->target-ECU binding recorded by the
// ECUTargetBindingGate. Fail-closed: an unknown / unbound / non-live target or
// a missing release is denied; execution never fabricates an outcome.

// ECUExecutionProvider abstracts OTA install execution against a target ECU.
type ECUExecutionProvider interface {
	// ExecuteInstall runs the (simulated) install of releaseID onto
	// targetVehicle/targetECU and records the outcome on the binding. Returns
	// an *ECUExecutionResult, or a *ErrECUTargetDenied on fail-closed deny.
	ExecuteInstall(ctx context.Context, p ECUExecutionParams) (*ECUExecutionResult, error)
}

// ECUExecutionParams carries the inputs for install execution.
type ECUExecutionParams struct {
	TargetID      string
	TempResultID  string
	ReleaseID     string
	ReleaseDigest string
	TargetVehicle string
	TargetECU     string
}

// ECUExecutionResult is the provider outcome.
type ECUExecutionResult struct {
	Executed bool
	ResultID string
	Status   string // e.g. "SIMULATED_EXECUTED"
	Reason   string
}

// SimulatedECUProvider is the SIMULATED_ECU_PROVIDER: it validates the target
// binding is live (BOUND, matching release_digest/vehicle/ECU) and marks it
// EXECUTED. It is the fail-closed simulated execution for B2.
type SimulatedECUProvider struct {
	DB *sql.DB
}

func (p *SimulatedECUProvider) ExecuteInstall(ctx context.Context, pms ECUExecutionParams) (*ECUExecutionResult, error) {
	if p == nil || p.DB == nil {
		return nil, &ErrECUTargetDenied{Reason: ECUReasonUnavailable}
	}
	if pms.TargetID == "" || pms.ReleaseID == "" || pms.ReleaseDigest == "" ||
		pms.TargetVehicle == "" || pms.TargetECU == "" {
		return nil, &ErrECUTargetDenied{Reason: ECUReasonBindingInvalid}
	}

	// The bound target must exist, be BOUND/live, and reference the same
	// release digest + vehicle + ECU as the request (no cross-release/vehicle
	// execution).
	var boundReleaseDigest, boundVehicle, boundECU, status string
	err := p.DB.QueryRowContext(ctx, `
SELECT release_digest, target_vehicle, target_ecu, status
FROM ota_target_ecus
WHERE target_id = ? AND release_id = ?
LIMIT 1`, pms.TargetID, pms.ReleaseID).Scan(&boundReleaseDigest, &boundVehicle, &boundECU, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &ErrECUTargetDenied{Reason: ECUReasonTargetUnknown}
	}
	if err != nil {
		return nil, fmt.Errorf("simulated ecu provider: read target binding: %w", err)
	}
	if boundReleaseDigest != pms.ReleaseDigest || boundVehicle != pms.TargetVehicle || boundECU != pms.TargetECU {
		return nil, &ErrECUTargetDenied{Reason: ECUReasonBindingInvalid}
	}
	if status != "BOUND" {
		return nil, &ErrECUTargetDenied{Reason: ECUReasonTargetUnknown}
	}

	// Simulated execution: mark the binding EXECUTED atomically.
	if _, err := p.DB.ExecContext(ctx, `
UPDATE ota_target_ecus SET status = 'EXECUTED' WHERE target_id = ? AND status = 'BOUND'`,
		pms.TargetID); err != nil {
		return nil, fmt.Errorf("simulated ecu provider: mark executed: %w", err)
	}

	return &ECUExecutionResult{
		Executed: true,
		ResultID: pms.TempResultID,
		Status:   "SIMULATED_EXECUTED",
		Reason:   "simulated execution of release " + pms.ReleaseID + " on " + pms.TargetVehicle + "/" + pms.TargetECU,
	}, nil
}
