package execution

import (
	"context"
	"errors"
	"time"

	protocol "aegisdrive/authorityprotocol"
)

// The three executors below are the production-caller entries of the Gateway-v2
// execution plane. They carry an authorized operation to a terminal vehicle-side
// result WITHOUT writing a real ECU: no hardware provider is wired into this
// image, so every executor is a SimulatedVehicleExecutionProvider and marks its
// evidence EXECUTION_PROVIDER=SIMULATED (GWV2-GATE-EXEC, RM2_INT_GWV2_APLUS_BOUNDARY §5).
//
// None of them re-verify authority: the service ingress has already verified and
// consumed the permit before any executor runs (permit -> execution is single-plane).

type simOTAExecutor struct{ now func() time.Time }

// NewSimulatedOTAExecutor returns the OTA domain executor. slot defaults to the
// inactive partition (B) and a synthetic release attestation is returned; no
// partition is written.
func NewSimulatedOTAExecutor() DomainExecutor {
	return simOTAExecutor{now: time.Now}
}

func (simOTAExecutor) Execute(ctx context.Context, env protocol.SignedOperationEnvelope, action string) (string, map[string]interface{}, error) {
	if env.OperationID == "" || action == "" {
		return "", nil, errors.New("execution/ota: operation/action required")
	}
	return "INSTALLED", map[string]interface{}{
		"provider":              ExecutionProviderSimulated,
		"release_id":            env.ResourceID,
		"target_slot":           "B",
		"attestor":              "simulated-ecu",
		"verified":              true,
		"payload_digest_marker": env.PayloadDigest,
	}, nil
}

type simDigitalKeyExecutor struct{ now func() time.Time }

// NewSimulatedDigitalKeyExecutor returns the Digital Key domain executor. It
// advances the lease counter as a simulated unlock and records the receipt
// WITHOUT touching a physical lock.
func NewSimulatedDigitalKeyExecutor() DomainExecutor {
	return simDigitalKeyExecutor{now: time.Now}
}

func (simDigitalKeyExecutor) Execute(ctx context.Context, env protocol.SignedOperationEnvelope, action string) (string, map[string]interface{}, error) {
	if env.OperationID == "" || action == "" {
		return "", nil, errors.New("execution/digitalkey: operation/action required")
	}
	return "UNLOCK", map[string]interface{}{
		"provider":   ExecutionProviderSimulated,
		"key_id":     env.KeyID,
		"counter":    1,
		"receipt_id": env.OperationID + ":1",
		"outcome":    "UNLOCK_OK",
	}, nil
}

type simV2XExecutor struct{ now func() time.Time }

// NewSimulatedV2XExecutor returns the V2X domain executor. It confirms a
// pseudonymed observation without sending a real BSMTMS message.
func NewSimulatedV2XExecutor() DomainExecutor {
	return simV2XExecutor{now: time.Now}
}

func (simV2XExecutor) Execute(ctx context.Context, env protocol.SignedOperationEnvelope, action string) (string, map[string]interface{}, error) {
	if env.OperationID == "" || action == "" {
		return "", nil, errors.New("execution/v2x: operation/action required")
	}
	return "V2X_CONFIRMED", map[string]interface{}{
		"provider":      ExecutionProviderSimulated,
		"pseudonym":     env.OperationID,
		"epoch":         1,
		"location_lat":  "UNKNOWN",
		"location_lon":  "UNKNOWN",
		"rate_hz":       "0.0",
		"broadcast_ref": "simulated-bsmtms-noop",
	}, nil
}

// StandardExecutors returns the canonical three-domain executor set for the
// Gateway-v2 execution plane. It is the production host caller used by the 8081
// ingress. Every executor is SIMULATED; a future REAL ECU provider would be
// selected by the same map key but MUST stamp a non-SIMULATED provider.
func StandardExecutors() map[string]DomainExecutor {
	return map[string]DomainExecutor{
		protocol.DomainOTA:        NewSimulatedOTAExecutor(),
		protocol.DomainDigitalKey: NewSimulatedDigitalKeyExecutor(),
		protocol.DomainV2X:        NewSimulatedV2XExecutor(),
	}
}
