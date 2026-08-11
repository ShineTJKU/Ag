package service

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"aegisdrive/aegistrust-gateway/internal/authority"
	"aegisdrive/aegistrust-gateway/internal/config"
	"aegisdrive/aegistrust-gateway/internal/execution"
	"aegisdrive/aegistrust-gateway/internal/journal"
	"aegisdrive/aegistrust-gateway/internal/presentation"
	protocol "aegisdrive/authorityprotocol"
)

type Gateway struct {
	cfg       config.Config
	journal   *journal.Journal
	authority *authority.Verifier
	verifyKey *ecdsa.PublicKey
	// executors is the production host executor set used by the 8081 operations
	// ingress (StandardExecutors with simulated OTA/DK/V2X providers). Wiring it
	// through the struct keeps the ingress deterministic and testable. Per the A+
	// boundary, Gateway-v2 never re-verifies authority here: the permit was
	// already verified and consumed by g.authority before any executor runs.
	executors map[string]execution.DomainExecutor
	// reporter posts the GatewayExecutionResult envelope to the AegisTrust cloud
	// evidence ingress when the gateway is configured for cloud reporting. It is
	// optional: local-only gateways (no cloud base URL / signer key) keep a nil
	// reporter and simply do not report.
	reporter *GatewayCloudReporter
}

type OperationRequest struct {
	Envelope     protocol.SignedOperationEnvelope `json:"envelope"`
	Permit       *protocol.AuthorityPermit        `json:"permit,omitempty"`
	PublicKeyPEM string                           `json:"public_key_pem,omitempty"`
}

func New(cfg config.Config, j *journal.Journal) (*Gateway, error) {
	if j == nil {
		return nil, errors.New("gateway: journal is required")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	control := authority.HTTPControlState{BaseURL: cfg.KeriVerifierURL}
	permitVerifier, err := authority.New(context.Background(), cfg.DatabasePath, cfg.AuthorityTrustAnchor, control, nil)
	if err != nil {
		return nil, err
	}
	reporter, err := NewCloudReporter(cfg.CloudBaseURL, cfg.ExecutionSignerKeyPath)
	if err != nil {
		return nil, err
	}
	return &Gateway{cfg: cfg, journal: j, authority: permitVerifier, executors: execution.StandardExecutors(), reporter: reporter}, nil
}

// NewWithAuthorityDependencies is used by deterministic tests and by an
// embedding runtime that already owns the KERI/control provider. Production
// callers should use New so the isolated keri-verifier URL is mandatory.
func NewWithAuthorityDependencies(cfg config.Config, j *journal.Journal, control authority.ControlStateProvider, rechecker authority.PermitRechecker) (*Gateway, error) {
	if j == nil {
		return nil, errors.New("gateway: journal is required")
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	permitVerifier, err := authority.New(context.Background(), cfg.DatabasePath, cfg.AuthorityTrustAnchor, control, rechecker)
	if err != nil {
		return nil, err
	}
	reporter, err := NewCloudReporter(cfg.CloudBaseURL, cfg.ExecutionSignerKeyPath)
	if err != nil {
		return nil, err
	}
	return &Gateway{cfg: cfg, journal: j, authority: permitVerifier, executors: execution.StandardExecutors(), reporter: reporter}, nil
}

// Close releases the authority consumption journal owned by the Gateway.
// The caller remains responsible for closing the shared operation journal.
func (g *Gateway) Close() error {
	if g == nil || g.authority == nil {
		return nil
	}
	return g.authority.Close()
}

func (g *Gateway) Readiness(ctx context.Context) config.Readiness {
	return g.cfg.Readiness(g.journal.Ready(ctx))
}

func (g *Gateway) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health/live", g.live)
	mux.HandleFunc("/health/ready", g.ready)
	mux.HandleFunc("/api/v2/gateway/operations", g.operations)
	mux.HandleFunc("/api/v2/gateway/operations/", g.operation)
	mux.HandleFunc("/api/v2/gateway/presentation/snapshot", g.snapshot)
	return http.MaxBytesHandler(mux, 1<<20)
}

func (g *Gateway) live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"live": true})
}

func (g *Gateway) ready(w http.ResponseWriter, r *http.Request) {
	status := g.Readiness(r.Context())
	code := http.StatusOK
	if !status.Ready {
		code = http.StatusServiceUnavailable
	}
	writeJSONStatus(w, code, status)
}

func (g *Gateway) operations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
		return
	}
	if status := g.Readiness(r.Context()); !status.Ready {
		writeError(w, http.StatusServiceUnavailable, "GATEWAY_NOT_READY")
		return
	}
	var request OperationRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON")
		return
	}
	if err := request.Envelope.Validate(); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "INVALID_ENVELOPE")
		return
	}
	pub, err := parsePublicKey(request.PublicKeyPEM)
	if err != nil {
		writeError(w, http.StatusForbidden, "SIGNATURE_KEY_REQUIRED")
		return
	}
	if ok, err := request.Envelope.VerifyAuthenticated(pub); err != nil || !ok {
		writeError(w, http.StatusForbidden, "SIGNATURE_DENIED")
		return
	}
	if request.Permit == nil {
		writeError(w, http.StatusForbidden, "AUTHORITY_PERMIT_REQUIRED")
		return
	}
	if err := g.authority.VerifyAndConsume(r.Context(), request.Envelope, *request.Permit); err != nil {
		switch {
		case errors.Is(err, authority.ErrPermitReplay):
			writeError(w, http.StatusConflict, "AUTHORITY_PERMIT_REPLAY")
		case errors.Is(err, authority.ErrControlUnavailable):
			writeError(w, http.StatusServiceUnavailable, "AUTHORITY_UNAVAILABLE")
		default:
			writeError(w, http.StatusForbidden, "AUTHORITY_DENIED")
		}
		return
	}
	if err := g.journal.RecordReceived(r.Context(), request.Envelope, time.Now().UTC()); err != nil {
		if errors.Is(err, journal.ErrNonceReplay) {
			writeError(w, http.StatusConflict, "NONCE_REPLAY_DETECTED")
			return
		}
		if errors.Is(err, journal.ErrOperationExists) {
			writeError(w, http.StatusConflict, "OPERATION_EXISTS")
			return
		}
		writeError(w, http.StatusInternalServerError, "JOURNAL_WRITE_FAILED")
		return
	}
	op, _ := g.journal.Get(r.Context(), request.Envelope.OperationID)
	// Gateway-v2 executes the authorized operation through the production
	// execution plane (execution.Run + StandardExecutors) and returns the
	// GatewayExecutionResult envelope. The permit was already verified and
	// consumed above; this layer never re-verifies authority (A+ boundary).
	result, execErr := g.execute(r.Context(), request.Envelope)
	if execErr != nil {
		writeError(w, http.StatusInternalServerError, "EXECUTION_FAILED")
		return
	}
	writeJSONStatus(w, http.StatusAccepted, map[string]any{
		"operation":        op,
		"execution_result": result,
	})
}

// execute carries an accepted operation through the Gateway-v2 execution plane
// and persists the canonical journal walk from the ingress RECEIVED record
// through ACCEPTED -> EXECUTING -> EXECUTED/FAILED. It returns the standard
// GatewayExecutionResult envelope with operation_id preserved verbatim.
//
// It does NOT implement Settlement/Transition/Capability/Eligibility/Trust —
// that authority remains exclusively with AegisTrust (RM2_INT_GWV2_APLUS_BOUNDARY).
func (g *Gateway) execute(ctx context.Context, env protocol.SignedOperationEnvelope) (execution.GatewayExecutionResult, error) {
	now := time.Now().UTC()
	// The permit was verified and consumed by g.authority before execution, so
	// the ingress RECEIVED record is advanced through the canonical
	// receive->accept path to ACCEPTED. Each step is validated by the shared
	// authorityprotocol state machine via journal.Transition (fail-closed).
	for _, to := range []protocol.OperationState{
		protocol.StateAuthorizing,
		protocol.StateAuthorized,
		protocol.StateAcceptRecheck,
		protocol.StateAccepted,
	} {
		if err := g.journal.Transition(ctx, env.OperationID, to, "permit-verified", now); err != nil {
			return execution.GatewayExecutionResult{}, fmt.Errorf("service: advance to accept: %w", err)
		}
	}
	result, err := execution.Run(ctx, g.executors, env, func() time.Time { return now })
	if err != nil {
		return execution.GatewayExecutionResult{}, fmt.Errorf("service: execution plane: %w", err)
	}
	if err := execution.EnforceOperationIDPassthrough(result, env.OperationID); err != nil {
		return execution.GatewayExecutionResult{}, fmt.Errorf("service: operation passthrough: %w", err)
	}
	// Persist EXECUTING then the Run-computed terminal state (EXECUTED/FAILED).
	if err := g.journal.Transition(ctx, env.OperationID, protocol.StateExecuting, "execution-plane", now); err != nil {
		return execution.GatewayExecutionResult{}, fmt.Errorf("service: transition executing: %w", err)
	}
	if err := g.journal.Transition(ctx, env.OperationID, result.State, "execution-plane", now); err != nil {
		return execution.GatewayExecutionResult{}, fmt.Errorf("service: transition terminal: %w", err)
	}
	// Report the execution result to the AegisTrust cloud evidence ingress.
	// Best-effort: the vehicle-side result is already durable in the journal;
	// a cloud outage or misconfiguration must not fail the operation. The
	// cloud side independently validates the envelope (provider=SIMULATED,
	// terminal state, identity binding) before persisting evidence.
	if g.reporter != nil {
		if err := g.reporter.Report(ctx, result, env.VehicleID, env.GatewayID); err != nil {
			slog.Warn("cloud reporter: execution result not reported", "op", env.OperationID, "err", err.Error())
		}
	}
	return result, nil
}
func (g *Gateway) operation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/v2/gateway/operations/")
	if id == "" {
		writeError(w, http.StatusBadRequest, "OPERATION_ID_REQUIRED")
		return
	}
	op, err := g.journal.Get(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "OPERATION_NOT_FOUND")
		return
	}
	writeJSON(w, http.StatusOK, op)
}

func (g *Gateway) snapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
		return
	}
	now := time.Now().UTC()
	readiness := g.Readiness(r.Context())
	connectivity := presentation.ConnectivityOffline
	if readiness.Ready {
		connectivity = presentation.ConnectivityOnline
	}
	// The current Gateway runtime has no vehicle signal provider attached to this
	// read-only presentation endpoint. Use explicit unknown values so the client
	// cannot infer parked/interactive or terminal success from zero values.
	snapshot := presentation.BuildSnapshot(presentation.GatewayInput{
		GatewayID:    g.cfg.GatewayID,
		Source:       presentation.GatewaySource,
		ObservedAt:   now,
		Connectivity: connectivity,
		Signals:      presentation.VehicleSignals{Gear: "UNKNOWN"},
		Events:       []presentation.OperationEvent{},
	}, now)
	if err := presentation.ValidateSnapshot(snapshot); err != nil {
		writeError(w, http.StatusServiceUnavailable, "SNAPSHOT_UNAVAILABLE")
		return
	}
	writeJSON(w, http.StatusOK, snapshot)
}

func parsePublicKey(pemText string) (*ecdsa.PublicKey, error) {
	if strings.TrimSpace(pemText) == "" {
		return nil, errors.New("public key is required")
	}
	blk, _ := pem.Decode([]byte(pemText))
	if blk == nil {
		return nil, errors.New("invalid public key PEM")
	}
	pub, err := x509.ParsePKIXPublicKey(blk.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse public key: %w", err)
	}
	ecdsaPub, ok := pub.(*ecdsa.PublicKey)
	if !ok || ecdsaPub.Curve.Params().Name != "P-256" {
		return nil, errors.New("P-256 public key required")
	}
	return ecdsaPub, nil
}

func writeError(w http.ResponseWriter, code int, errCode string) {
	writeJSONStatus(w, code, map[string]string{"error": errCode})
}

func writeJSON(w http.ResponseWriter, code int, value any) {
	writeJSONStatus(w, code, value)
}

func writeJSONStatus(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}
