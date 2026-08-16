package vehicle

import (
	"context"
	"fmt"
)

// SimulatorExecutor is the local lab execution backend. It is honest about
// being a simulator: every result carries Provider=simulator and the UI
// labels it as such. It exists so the full chain (decision -> execution ->
// evidence) can be demonstrated without the Linux OVB host.
type SimulatorExecutor struct{}

func (SimulatorExecutor) Backend() string { return ProviderSimulator }

func (SimulatorExecutor) Health(context.Context) error { return nil }

func (SimulatorExecutor) Execute(_ context.Context, op Operation) (ExecutionResult, error) {
	switch op.Domain {
	case "OTA":
		return ExecutionResult{Status: "EXECUTED", Provider: ProviderSimulator,
			Detail: map[string]string{
				"slot":       "B",
				"release_id": op.ResourceID,
				"receipt_id": "sim-receipt-" + op.OperationID,
				"attestor":   "simulated-ecu",
			}}, nil
	case "DIGITAL_KEY":
		return ExecutionResult{Status: "EXECUTED", Provider: ProviderSimulator,
			Detail: map[string]string{
				"receipt_id": "sim-receipt-" + op.OperationID,
				"outcome":    "UNLOCK_OK",
			}}, nil
	case "V2X":
		return ExecutionResult{Status: "EXECUTED", Provider: ProviderSimulator,
			Detail: map[string]string{
				"pseudonym": op.OperationID,
				"epoch":     "1",
				"source":    "simulated-observation",
			}}, nil
	default:
		return ExecutionResult{}, fmt.Errorf("simulator: unsupported domain %q", op.Domain)
	}
}
