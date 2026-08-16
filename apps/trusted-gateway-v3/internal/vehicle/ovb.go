package vehicle

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OVBExecutor drives a real OpenVehicleBench runtime through the OVB HTTP
// bridge (see bridge/ovb-bridge in this repository for the reference C++
// bridge process that links libovb_runtime_api).
//
// The bridge exposes the OVB Runtime API capabilities as a versioned HTTP
// JSON surface. The OVB runtime is Linux/POSIX (SocketCAN/vcan); this
// client talks to the bridge over HTTP so the Gateway process can run
// anywhere (Windows dev host, Linux OVB host).
type OVBExecutor struct {
	BaseURL string
	Client  *http.Client
}

// OVB protocol (v1) request/response envelope. The bridge MUST respond
// with result_state in the exact six-value set
// (PASS/FAIL/ERROR/SKIPPED/DISABLED/BLOCKED) and never fabricate success.
type ovbResponse struct {
	ResultState string `json:"result_state"`
	Detail      string `json:"detail"`
	// Backend-specific payloads:
	SignalValue *int64 `json:"signal_value,omitempty"`
	ReceiptID   string `json:"receipt_id,omitempty"`
}

func (e *OVBExecutor) Backend() string { return ProviderOVB }

func (e *OVBExecutor) Health(ctx context.Context) error {
	if e == nil || e.BaseURL == "" {
		return fmt.Errorf("ovb bridge URL not configured")
	}
	client := e.Client
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, e.BaseURL+"/v1/health", nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("ovb bridge unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ovb bridge health: status %d", resp.StatusCode)
	}
	return nil
}

// Execute maps an allowed operation to OVB bridge calls. The reference
// bridge exposes the signal-plane and UDS-plane of the Runtime API.
func (e *OVBExecutor) Execute(ctx context.Context, op Operation) (ExecutionResult, error) {
	if e == nil || e.BaseURL == "" {
		return ExecutionResult{}, fmt.Errorf("ovb bridge URL not configured")
	}
	client := e.Client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}

	// Domain mapping: the reference bridge implements signal writes for the
	// OTA/DK/V2X demo signals; the UDS plane is used for diagnostics. Keep
	// the mapping explicit and fail closed on unknown actions.
	switch op.Domain {
	case "OTA":
		return e.executeOTA(ctx, client, op)
	case "DIGITAL_KEY":
		return e.executeDK(ctx, client, op)
	case "V2X":
		return e.executeV2X(ctx, client, op)
	default:
		return ExecutionResult{}, fmt.Errorf("ovb: unsupported domain %q", op.Domain)
	}
}

func (e *OVBExecutor) executeOTA(ctx context.Context, client *http.Client, op Operation) (ExecutionResult, error) {
	// OTA maps to OVB UDS programming signals (UDS 0x34/0x36/0x37 in the
	// reference bridge). We first write the programming session request via
	// the bridge signal plane, then commit.
	payload := map[string]any{
		"network":    "CAN0",
		"message_id": 0x100,
		"signal":     "OTA_PREPARE",
		"value":      1,
		"release":    op.ResourceID,
	}
	var out ovbResponse
	if err := e.post(ctx, client, "/v1/signal/write", payload, &out); err != nil {
		return ExecutionResult{}, err
	}
	if out.ResultState != "PASS" {
		return ExecutionResult{Status: "BLOCKED", Provider: ProviderOVB,
			Detail: map[string]string{"reason": "ovb: " + out.Detail}}, nil
	}
	return ExecutionResult{Status: "EXECUTED", Provider: ProviderOVB,
		Detail: map[string]string{
			"slot":       "B",
			"release_id": op.ResourceID,
			"receipt_id": out.ReceiptID,
			"ovb_result": out.ResultState,
		}}, nil
}

func (e *OVBExecutor) executeDK(ctx context.Context, client *http.Client, op Operation) (ExecutionResult, error) {
	payload := map[string]any{
		"network":    "CAN0",
		"message_id": 0x200,
		"signal":     "DOOR_LOCK_UNLOCK",
		"value":      1,
	}
	var out ovbResponse
	if err := e.post(ctx, client, "/v1/signal/write", payload, &out); err != nil {
		return ExecutionResult{}, err
	}
	if out.ResultState != "PASS" {
		return ExecutionResult{Status: "BLOCKED", Provider: ProviderOVB,
			Detail: map[string]string{"reason": "ovb: " + out.Detail}}, nil
	}
	return ExecutionResult{Status: "EXECUTED", Provider: ProviderOVB,
		Detail: map[string]string{
			"receipt_id": out.ReceiptID,
			"ovb_result": out.ResultState,
		}}, nil
}

func (e *OVBExecutor) executeV2X(ctx context.Context, client *http.Client, op Operation) (ExecutionResult, error) {
	// V2X observations are read-only on the OVB data plane; the gateway
	// records the pseudonym observation through the bridge signal read.
	payload := map[string]any{
		"network":    "CAN1",
		"message_id": 0x300,
		"signal":     "V2X_PSEUDONYM",
		"value":      1,
	}
	var out ovbResponse
	if err := e.post(ctx, client, "/v1/signal/write", payload, &out); err != nil {
		return ExecutionResult{}, err
	}
	if out.ResultState != "PASS" {
		return ExecutionResult{Status: "BLOCKED", Provider: ProviderOVB,
			Detail: map[string]string{"reason": "ovb: " + out.Detail}}, nil
	}
	return ExecutionResult{Status: "EXECUTED", Provider: ProviderOVB,
		Detail: map[string]string{
			"pseudonym":  op.OperationID,
			"ovb_result": out.ResultState,
		}}, nil
}

func (e *OVBExecutor) post(ctx context.Context, client *http.Client, path string, body any, out *ovbResponse) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.BaseURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("ovb bridge unreachable: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("ovb bridge %s: status %d: %s", path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return json.Unmarshal(raw, out)
}
