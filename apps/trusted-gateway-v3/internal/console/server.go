// Package console serves the Trusted Gateway v3 web console: static UI,
// scenario list, runtime meta and the decide API. The decide API runs the
// real decision chain and returns per-gate evidence plus (on ALLOW) the
// vehicle execution result.
package console

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"aegisdrive/trusted-gateway-v3/internal/gate"
	"aegisdrive/trusted-gateway-v3/internal/scenario"
	"aegisdrive/trusted-gateway-v3/internal/truth"
	"aegisdrive/trusted-gateway-v3/internal/vehicle"
)

//go:embed static
var staticFS embed.FS

// DecideRequest is the console's decide API body.
type DecideRequest struct {
	ScenarioID string            `json:"scenario_id"`
	Request    DecideRequestData `json:"request"`
	// StateOverride (demo mode only) applies arbitrary demo-truth overrides
	// after the scenario: {"keri_status":"REVOKED","chain_status":"ACTIVE",
	// "trust_score":60,"expected_gateway_id":"gw-01",...}. Unknown keys are
	// ignored; demo mode only.
	StateOverride map[string]any `json:"state_override,omitempty"`
}

type DecideRequestData struct {
	GatewayID       string `json:"gateway_id"`
	VehicleID       string `json:"vehicle_id"`
	ActorIdentityID string `json:"actor_identity_id"`
	Domain          string `json:"domain"`
	Action          string `json:"action"`
	ResourceID      string `json:"resource_id"`
}

// DecideResponse is the console's decide API response.
type DecideResponse struct {
	gate.Verdict
	// Execution is present when decision == ALLOW.
	Execution *vehicle.ExecutionResult `json:"execution,omitempty"`
}

// Meta describes the runtime wiring for the console header.
type Meta struct {
	VehicleBackend string `json:"vehicle_backend"`
	TruthSource    string `json:"truth_source"`
	GatewayID      string `json:"gateway_id"`
	VehicleID      string `json:"vehicle_id"`
}

// Server is the console HTTP server.
type Server struct {
	// DemoState is the mutable demo truth (nil when demo mode is off).
	DemoState *truth.DemoState
	// TruthSource is "simulated" or "cloud".
	TruthSource string
	// GatewayID / VehicleID from config (used when the request omits them).
	GatewayID string
	VehicleID string
	// Executor is the vehicle execution backend.
	Executor vehicle.Executor
	// HTTPProviders are the real cloud truth providers (nil in demo mode).
	HTTPProviders *gate.Providers
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		b, _ := fs.ReadFile(sub, "index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("/api/scenarios", s.scenarios)
	mux.HandleFunc("/api/meta", s.meta)
	mux.HandleFunc("/api/decide", s.decide)
	return mux
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("console: encode response", "err", err.Error())
	}
}

func (s *Server) scenarios(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, scenario.Library())
}

func (s *Server) meta(w http.ResponseWriter, _ *http.Request) {
	backend := "none"
	if s.Executor != nil {
		backend = s.Executor.Backend()
	}
	writeJSON(w, http.StatusOK, Meta{
		VehicleBackend: backend,
		TruthSource:    s.TruthSource,
		GatewayID:      s.GatewayID,
		VehicleID:      s.VehicleID,
	})
}

func (s *Server) decide(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "METHOD_NOT_ALLOWED"})
		return
	}
	var req DecideRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "INVALID_JSON"})
		return
	}
	d := req.Request
	if d.GatewayID == "" {
		d.GatewayID = s.GatewayID
	}
	if d.VehicleID == "" {
		d.VehicleID = s.VehicleID
	}
	if d.Domain == "" || d.Action == "" || d.ActorIdentityID == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "REQUEST_INCOMPLETE"})
		return
	}

	// Resolve the truth providers: demo (simulated) or cloud (real).
	var providers gate.Providers
	source := s.TruthSource
	if s.DemoState != nil {
		// Apply the selected scenario to the demo truth.
		if req.ScenarioID != "" {
			if def, err := scenario.ByID(req.ScenarioID); err == nil {
				def.ApplyTo(s.DemoState)
			}
		}
		// Apply custom state overrides (demo mode only, fail-closed: only
		// known keys mutate the state).
		applyOverrides(s.DemoState, req.StateOverride)
		providers = gate.Providers{
			Keri:       truth.NewDemoProvider(s.DemoState),
			Governance: truth.NewDemoProvider(s.DemoState),
			Binding:    truth.NewDemoProvider(s.DemoState),
			Trust:      truth.NewDemoProvider(s.DemoState),
			Policy:     truth.NewDemoProvider(s.DemoState),
		}
		source = "simulated"
	} else if s.HTTPProviders != nil {
		providers = *s.HTTPProviders
		source = "cloud"
	} else {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "NO_TRUTH_PROVIDER"})
		return
	}

	// Demo truth encodes sequence/epoch into the state; the request must
	// reference the same control values. Read them from the demo state when
	// active so the happy path stays coherent.
	seq, epoch := int64(7), int64(3)
	if s.DemoState != nil {
		st := s.DemoState.Snapshot()
		seq, epoch = st.KeriSequence, st.ChainEpoch
	}
	actorReq := gate.ActorRequest{
		OperationID:      "op-" + time.Now().UTC().Format("20060102T150405.000000000"),
		ActorIdentityID:  d.ActorIdentityID,
		VehicleID:        d.VehicleID,
		GatewayID:        d.GatewayID,
		Domain:           d.Domain,
		Action:           d.Action,
		ResourceID:       d.ResourceID,
		KeyStateSequence: seq,
		CapabilityEpoch:  epoch,
		PayloadDigest:    "0x" + strings.Repeat("0", 64),
	}

	chain := gate.New(providers, source)
	verdict := chain.Evaluate(r.Context(), actorReq)

	resp := DecideResponse{Verdict: verdict}

	if verdict.Decision == gate.DecisionAllow && s.Executor != nil {
		exec, err := s.Executor.Execute(r.Context(), vehicle.Operation{
			OperationID: actorReq.OperationID,
			Domain:      actorReq.Domain,
			Action:      actorReq.Action,
			ResourceID:  actorReq.ResourceID,
			VehicleID:   actorReq.VehicleID,
			GatewayID:   actorReq.GatewayID,
			ActorID:     actorReq.ActorIdentityID,
		})
		if err != nil {
			slog.Warn("vehicle execution failed", "op", actorReq.OperationID, "err", err.Error())
			exec = vehicle.ExecutionResult{Status: "BLOCKED", Provider: s.Executor.Backend(),
				Detail: map[string]string{"reason": err.Error()}}
		}
		resp.Execution = &exec
	}

	writeJSON(w, http.StatusOK, resp)
}

// applyOverrides mutates the demo state from a JSON object of known keys.
// It is fail-closed: unknown keys are ignored, types are coerced strictly.
func applyOverrides(state *truth.DemoState, overrides map[string]any) {
	if state == nil || len(overrides) == 0 {
		return
	}
	str := func(v any) string {
		if s, ok := v.(string); ok {
			return s
		}
		return ""
	}
	num := func(v any) int64 {
		switch n := v.(type) {
		case float64:
			return int64(n)
		case int64:
			return n
		case json.Number:
			i, _ := n.Int64()
			return i
		}
		return 0
	}
	boolv := func(v any) bool {
		if b, ok := v.(bool); ok {
			return b
		}
		return false
	}
	state.Update(func(s *truth.DemoState) {
		for k, v := range overrides {
			switch k {
			case "keri_status":
				s.KeriStatus = str(v)
			case "keri_sequence":
				s.KeriSequence = num(v)
			case "keri_aid_known":
				s.KeriAIDKnown = boolv(v)
			case "keri_event_digest":
				s.KeriEventDigest = str(v)
			case "keri_key_digest":
				s.KeriKeyDigest = str(v)
			case "chain_status":
				s.ChainStatus = str(v)
			case "chain_epoch":
				s.ChainEpoch = num(v)
			case "chain_sequence":
				s.ChainSequence = num(v)
			case "chain_event_said_ref":
				s.ChainEventSaidRef = str(v)
			case "chain_receipt":
				s.ChainReceipt = str(v)
			case "chain_tx_hash":
				s.ChainTxHash = str(v)
			case "expected_gateway_id":
				s.ExpectedGatewayID = str(v)
			case "actor_bound":
				s.ActorBound = boolv(v)
			case "trust_score":
				s.TrustScore = int(num(v))
			case "trust_required":
				s.TrustRequired = int(num(v))
			case "policy_permitted":
				s.PolicyPermitted = boolv(v)
			}
		}
	})
}

// NewDemoServer wires the console in demo (simulated truth) mode.
func NewDemoServer(state *truth.DemoState, executor vehicle.Executor, gatewayID, vehicleID string) *Server {
	return &Server{
		DemoState:   state,
		TruthSource: "simulated",
		GatewayID:   gatewayID,
		VehicleID:   vehicleID,
		Executor:    executor,
	}
}

// NewCloudServer wires the console with real HTTP truth providers.
func NewCloudServer(httpProviders *gate.Providers, executor vehicle.Executor, gatewayID, vehicleID string) *Server {
	return &Server{
		TruthSource:   "cloud",
		GatewayID:     gatewayID,
		VehicleID:     vehicleID,
		Executor:      executor,
		HTTPProviders: httpProviders,
	}
}
