package service

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"aegisdrive/aegistrust-gateway/internal/authority"
	"aegisdrive/aegistrust-gateway/internal/config"
	"aegisdrive/aegistrust-gateway/internal/journal"
	"aegisdrive/aegistrust-gateway/internal/presentation"
	protocol "aegisdrive/authorityprotocol"
)

type Gateway struct {
	cfg       config.Config
	journal   *journal.Journal
	authority *authority.Verifier
	verifyKey *ecdsa.PublicKey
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
	return &Gateway{cfg: cfg, journal: j, authority: permitVerifier}, nil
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
	return &Gateway{cfg: cfg, journal: j, authority: permitVerifier}, nil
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
	writeJSONStatus(w, http.StatusAccepted, op)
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
