// Package vehicle implements the execution backends of the Trusted
// Gateway v3: the OVB bridge client (real OVB Runtime API over the OVB
// HTTP bridge) and the simulator backend (local lab execution).
//
// Both backends implement the same Execute interface so the console can
// switch without changing the decision chain. The backend is reported in
// the execution result so the UI never presents a simulator execution as
// an OVB-real one.
package vehicle

import (
	"context"
	"fmt"
)

// ExecutionResult is the vehicle-side execution outcome after an ALLOW.
type ExecutionResult struct {
	// Status is the terminal execution state (EXECUTED / FAILED / BLOCKED).
	Status string `json:"status"`
	// Provider marks the backend: "ovb" or "simulator".
	Provider string `json:"provider"`
	// Detail carries backend-specific evidence (receipt id, slot, etc.).
	Detail map[string]string `json:"detail"`
}

const (
	ProviderOVB       = "ovb"
	ProviderSimulator = "simulator"
)

// Executor executes an allowed operation on the vehicle side.
type Executor interface {
	// Execute runs one allowed operation. It must never re-verify
	// authority: the decision chain already consumed the permit.
	Execute(ctx context.Context, op Operation) (ExecutionResult, error)
	// Backend returns the provider tag for honest UI labeling.
	Backend() string
	// Health returns nil when the backend is reachable.
	Health(ctx context.Context) error
}

// Operation is the normalized execution request passed to a backend.
type Operation struct {
	OperationID string
	Domain      string
	Action      string
	ResourceID  string
	VehicleID   string
	GatewayID   string
	ActorID     string
	Payload     map[string]string // domain-specific parameters
}

// New returns the configured executor. backend is "ovb" or "simulator";
// ovbURL is required for "ovb".
func New(backend, ovbURL string) (Executor, error) {
	switch backend {
	case ProviderOVB:
		if ovbURL == "" {
			return nil, fmt.Errorf("vehicle: ovb backend requires bridge URL")
		}
		return &OVBExecutor{BaseURL: ovbURL}, nil
	case ProviderSimulator:
		return &SimulatorExecutor{}, nil
	default:
		return nil, fmt.Errorf("vehicle: unknown backend %q", backend)
	}
}
