package ingress

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"aegisdrive/vehicle-ingress-go/internal/bus"
	"aegisdrive/vehicle-ingress-go/internal/config"
	"aegisdrive/vehicle-ingress-go/internal/protocol"
	"aegisdrive/vehicle-ingress-go/internal/registry"
)

// StateStore abstracts per-gateway anti-replay state so it can be backed by
// either in-memory maps (single-instance) or Redis (multi-instance, P4-3).
type StateStore interface {
	rememberNonce(ctx context.Context, gatewayID, nonce string) bool
	advanceSeq(ctx context.Context, gatewayID, bootID string, seq int64) bool
	rememberMessage(ctx context.Context, messageID, idempotencyKey string) bool
}

// RateLimiter abstracts per-gateway/per-vehicle rate limiting so it can be
// backed by either in-memory counters (single-instance) or Redis
// (multi-instance, P4-3).
type RateLimiter interface {
	allow(ctx context.Context, gatewayID, vehicleID string) bool
}

type Server struct {
	cfg     config.Config
	reg     registry.Store
	bus     bus.MessageBus
	logger  *slog.Logger
	state   StateStore
	rate    RateLimiter
	started time.Time
}

type batchRequest struct {
	Messages []protocol.Envelope `json:"messages"`
}

type acceptedMessage struct {
	MessageID      string `json:"message_id"`
	IdempotencyKey string `json:"idempotency_key"`
	EventType      string `json:"event_type"`
	Stream         string `json:"stream"`
	BusMessageID   string `json:"bus_message_id"`
}

type validationError struct {
	status  int
	code    string
	message string
	detail  map[string]interface{}
}

func (e validationError) Error() string {
	return e.code + ": " + e.message
}

func NewServer(cfg config.Config, reg registry.Store, messageBus bus.MessageBus, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	state, rate := buildStateBackends(cfg)
	s := &Server{
		cfg:     cfg,
		reg:     reg,
		bus:     messageBus,
		logger:  logger,
		state:   state,
		rate:    rate,
		started: time.Now().UTC(),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("POST /vehicle/session/hello", s.handleSingle)
	mux.HandleFunc("POST /vehicle/messages/batch", s.handleBatch)
	mux.HandleFunc("POST /vehicle/evidence/batch", s.handleBatch)
	mux.HandleFunc("GET /vehicle/commands/poll", s.commandsPoll)
	mux.HandleFunc("POST /vehicle/commands/ack", s.handleSingle)
	return mux
}

// buildStateBackends selects the state-store and rate-limiter implementations
// based on cfg.StateBackend. When "redis" is configured but the Redis client
// cannot be created (bad URL), it falls back to in-memory and logs a warning —
// a degraded single-instance state is safer than refusing to start.
func buildStateBackends(cfg config.Config) (StateStore, RateLimiter) {
	if cfg.StateBackend == "redis" && cfg.RedisURL != "" {
		client, err := bus.NewRedisClient(cfg.RedisURL, cfg.RedisDialTimeout)
		if err != nil {
			slog.Warn("state_backend: invalid redis URL, falling back to in-memory", "url", cfg.RedisURL, "error", err)
		} else {
			slog.Info("state_backend: using redis for distributed state", "url", cfg.RedisURL)
			return newRedisStateStore(client, cfg.TimestampSkew), newRedisRateLimiter(client, cfg.RateLimitPerMinute)
		}
	}
	return newStateStore(), newRateLimiter(cfg.RateLimitPerMinute)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 1500*time.Millisecond)
	defer cancel()
	busStatus := "ok"
	if err := s.bus.Ping(ctx); err != nil {
		busStatus = "error:" + err.Error()
	}
	protocol.WriteSuccess(w, nil, map[string]interface{}{
		"service":        "aegisdrive-vehicle-ingress",
		"status":         "ok",
		"bus_status":     busStatus,
		"uptime_seconds": int64(time.Since(s.started).Seconds()),
	})
}

func (s *Server) handleSingle(w http.ResponseWriter, r *http.Request) {
	var env protocol.Envelope
	if err := s.decodeJSON(r, &env); err != nil {
		protocol.WriteError(w, nil, http.StatusBadRequest, protocol.CodeSchemaError, err.Error(), nil)
		return
	}
	accepted, err := s.processEnvelope(r.Context(), &env)
	if err != nil {
		s.writeValidationError(w, &env, err)
		return
	}
	protocol.WriteSuccess(w, &env, accepted)
}

func (s *Server) handleBatch(w http.ResponseWriter, r *http.Request) {
	var batch batchRequest
	if err := s.decodeJSON(r, &batch); err != nil {
		protocol.WriteError(w, nil, http.StatusBadRequest, protocol.CodeSchemaError, err.Error(), nil)
		return
	}
	if len(batch.Messages) == 0 {
		protocol.WriteError(w, nil, http.StatusBadRequest, protocol.CodeSchemaError, "messages is required", nil)
		return
	}
	accepted := make([]acceptedMessage, 0, len(batch.Messages))
	rejected := make([]map[string]interface{}, 0)
	for i := range batch.Messages {
		env := &batch.Messages[i]
		msg, err := s.processEnvelope(r.Context(), env)
		if err != nil {
			ve := asValidationError(err)
			rejected = append(rejected, map[string]interface{}{
				"message_id": env.MessageID,
				"code":       ve.code,
				"message":    ve.message,
				"detail":     ve.detail,
			})
			s.publishRejected(r.Context(), env, ve)
			continue
		}
		accepted = append(accepted, msg)
	}
	status := http.StatusOK
	code := protocol.CodeOK
	if len(accepted) == 0 && len(rejected) > 0 {
		status = http.StatusBadRequest
		code = protocol.CodeSchemaError
	}
	protocol.WriteSuccess(w, firstEnvelope(batch.Messages), map[string]interface{}{
		"code":     code,
		"accepted": accepted,
		"rejected": rejected,
		"total":    len(batch.Messages),
		"status":   status,
	})
}

// commandsPoll returns pending cloud → vehicle commands for a gateway.
//
// PLANNED (P0-5 Option B): This endpoint is a STUB. It performs gateway
// authentication and vehicle-binding checks but always returns an empty
// commands array. The full command delivery chain is NOT yet implemented:
//
//   - No Cloud API handler enqueues commands (no INSERT INTO cloud_commands).
//   - This endpoint does not query the cloud_commands table.
//   - The /vehicle/commands/ack route is not wired to command-worker.processAck.
//
// The command-worker (apps/cloud-workers-go/internal/command/worker.go) has a
// complete consumer-side state machine (FOR UPDATE SKIP LOCKED, retries,
// timeouts, evidence), but without a dispatcher it can only process rows that
// are manually inserted into cloud_commands.
//
// Status: PLANNED — do NOT mark as PASS, do NOT display as a completed
// capability in the Web Console.
func (s *Server) commandsPoll(w http.ResponseWriter, r *http.Request) {
	gatewayID := r.URL.Query().Get("gateway_id")
	vehicleID := r.URL.Query().Get("vehicle_id")
	if gatewayID == "" || vehicleID == "" {
		protocol.WriteError(w, nil, http.StatusBadRequest, protocol.CodeSchemaError, "gateway_id and vehicle_id are required", nil)
		return
	}
	record, err := s.reg.LookupGateway(r.Context(), gatewayID)
	if err != nil {
		protocol.WriteError(w, nil, http.StatusUnauthorized, protocol.CodeUnauthorized, "gateway is not registered", nil)
		return
	}
	if record.VehicleID != vehicleID {
		protocol.WriteError(w, nil, http.StatusForbidden, protocol.CodeForbidden, "vehicle is not bound to gateway", nil)
		return
	}
	if !record.Active() || record.IsRevoked() {
		protocol.WriteError(w, nil, http.StatusForbidden, protocol.CodeRevoked, "gateway is not active", nil)
		return
	}
	// PLANNED: query cloud_commands for PENDING commands matching this
	// vehicle_id/gateway_id and return them. Until the Cloud API command
	// dispatcher is implemented, there are no rows to return.
	//
	// P0-5 requirement: the stub MUST NOT disguise itself as a normal
	// "no command available" completion (NO_COMMAND). It must surface
	// PLANNED semantics so callers / dashboards cannot mistake this for a
	// working command-delivery capability. Do NOT mark command-worker as
	// PASS while this stub is the production path.
	protocol.WriteSuccess(w, nil, map[string]interface{}{
		"commands":          []interface{}{},
		"poll_status":       "PLANNED",
		"capability":        "planned",
		"downlink_stream":   "vehicle.command.downlink",
		"planned_reason":    "command dispatcher not implemented; no INSERT INTO cloud_commands path exists",
	})
}

func (s *Server) processEnvelope(ctx context.Context, env *protocol.Envelope) (acceptedMessage, error) {
	if err := validateSchema(env); err != nil {
		return acceptedMessage{}, err
	}
	record, err := s.reg.LookupGateway(ctx, env.GatewayID)
	if errors.Is(err, registry.ErrGatewayNotFound) {
		return acceptedMessage{}, validationError{status: http.StatusUnauthorized, code: protocol.CodeUnauthorized, message: "gateway is not registered"}
	}
	if err != nil {
		return acceptedMessage{}, validationError{status: http.StatusInternalServerError, code: protocol.CodeInternalError, message: "registry lookup failed"}
	}
	if record.VehicleID != env.VehicleID {
		return acceptedMessage{}, validationError{status: http.StatusForbidden, code: protocol.CodeForbidden, message: "vehicle is not bound to gateway"}
	}
	if !record.Active() {
		return acceptedMessage{}, validationError{status: http.StatusForbidden, code: protocol.CodeForbidden, message: "gateway is not active"}
	}
	if record.IsRevoked() {
		return acceptedMessage{}, validationError{status: http.StatusForbidden, code: protocol.CodeRevoked, message: "gateway or key is revoked"}
	}
	if !record.Allows(env.EventType) {
		return acceptedMessage{}, validationError{status: http.StatusForbidden, code: protocol.CodeScopeMismatch, message: "event_type is outside gateway auth scopes"}
	}
	if !timestampAllowed(env.Timestamp, s.cfg.TimestampSkew) {
		return acceptedMessage{}, validationError{status: http.StatusUnauthorized, code: protocol.CodeReplayDetected, message: "timestamp is outside allowed window"}
	}
	if !s.state.rememberNonce(ctx, env.GatewayID, env.Nonce) {
		return acceptedMessage{}, validationError{status: http.StatusConflict, code: protocol.CodeReplayDetected, message: "nonce was already used"}
	}
	if !s.state.advanceSeq(ctx, env.GatewayID, env.BootID, env.Seq) {
		return acceptedMessage{}, validationError{status: http.StatusConflict, code: protocol.CodeSeqRollback, message: "seq did not advance"}
	}
	expectedHash, err := protocol.CanonicalPayloadHash(env.Payload)
	if err != nil || expectedHash != env.PayloadHash {
		return acceptedMessage{}, validationError{status: http.StatusBadRequest, code: protocol.CodeInvalidPayloadHash, message: "payload_hash does not match payload", detail: map[string]interface{}{"expected": expectedHash, "actual": env.PayloadHash}}
	}
	if !protocol.VerifyHMAC(*env, record.Secret(env.KeyVersion)) {
		return acceptedMessage{}, validationError{status: http.StatusUnauthorized, code: protocol.CodeInvalidSignature, message: "signature is invalid"}
	}
	// P0-1: Verify that payload-embedded identity fields (vehicle_id,
	// gateway_id, source_id) are consistent with the envelope's verified
	// identity. Without this, a gateway with a valid HMAC could inject a
	// foreign source_id/vehicle_id into the payload to pollute another
	// vehicle's reputation or evidence chain.
	if err := protocol.VerifyPayloadIdentity(env); err != nil {
		return acceptedMessage{}, validationError{status: http.StatusForbidden, code: protocol.CodeIdentityMismatch, message: err.Error()}
	}
	if !s.state.rememberMessage(ctx, env.MessageID, env.IdempotencyKey) {
		return acceptedMessage{}, validationError{status: http.StatusConflict, code: protocol.CodeDuplicate, message: "message_id or idempotency_key was already accepted"}
	}
	if !s.rate.allow(ctx, env.GatewayID, env.VehicleID) {
		return acceptedMessage{}, validationError{status: http.StatusTooManyRequests, code: protocol.CodeRateLimited, message: "gateway or vehicle exceeded ingress rate limit"}
	}

	stream := protocol.StreamForEvent(env.EventType)
	message := bus.Message{
		"envelope":        mustJSON(env),
		"message_id":      env.MessageID,
		"idempotency_key": env.IdempotencyKey,
		"event_type":      env.EventType,
		"gateway_id":      env.GatewayID,
		"vehicle_id":      env.VehicleID,
		"flow_id":         env.FlowID,
		"request_id":      env.RequestID,
		"correlation_id":  env.CorrelationID,
		"payload_hash":    env.PayloadHash,
	}
	busID, err := s.bus.Publish(ctx, stream, message)
	if err != nil {
		return acceptedMessage{}, validationError{status: http.StatusInternalServerError, code: protocol.CodeInternalError, message: "failed to publish message"}
	}
	return acceptedMessage{
		MessageID:      env.MessageID,
		IdempotencyKey: env.IdempotencyKey,
		EventType:      env.EventType,
		Stream:         stream,
		BusMessageID:   busID,
	}, nil
}

func (s *Server) decodeJSON(r *http.Request, dst interface{}) error {
	defer r.Body.Close()
	reader := io.LimitReader(r.Body, s.cfg.MaxBodyBytes+1)
	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	if int64(len(data)) > s.cfg.MaxBodyBytes {
		return fmt.Errorf("payload exceeds %d bytes", s.cfg.MaxBodyBytes)
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return err
	}
	return nil
}

func validateSchema(env *protocol.Envelope) error {
	if env == nil {
		return validationError{status: http.StatusBadRequest, code: protocol.CodeSchemaError, message: "envelope is required"}
	}
	if env.EnvelopeVersion != protocol.EnvelopeVersion {
		return validationError{status: http.StatusBadRequest, code: protocol.CodeSchemaError, message: "unsupported envelope_version"}
	}
	if env.MessageID == "" || env.IdempotencyKey == "" || env.FlowID == "" || env.RequestID == "" || env.CorrelationID == "" {
		return validationError{status: http.StatusBadRequest, code: protocol.CodeSchemaError, message: "message_id, idempotency_key, flow_id, request_id and correlation_id are required"}
	}
	if env.VehicleID == "" || env.GatewayID == "" || env.Seq <= 0 || env.Nonce == "" || env.Timestamp <= 0 {
		return validationError{status: http.StatusBadRequest, code: protocol.CodeSchemaError, message: "vehicle_id, gateway_id, seq, nonce and timestamp are required"}
	}
	if _, ok := protocol.AllowedEventTypes[env.EventType]; !ok {
		return validationError{status: http.StatusBadRequest, code: protocol.CodeSchemaError, message: "unsupported event_type"}
	}
	if env.PayloadHash == "" || env.Signature == "" || env.KeyVersion == "" || len(env.Payload) == 0 {
		return validationError{status: http.StatusBadRequest, code: protocol.CodeSchemaError, message: "payload_hash, signature, key_version and payload are required"}
	}
	if !strings.HasPrefix(env.PayloadHash, "sha256:") || !strings.HasPrefix(env.Signature, "hmac-sha256:") {
		return validationError{status: http.StatusBadRequest, code: protocol.CodeSchemaError, message: "payload_hash or signature has unsupported prefix"}
	}
	return nil
}

func (s *Server) writeValidationError(w http.ResponseWriter, env *protocol.Envelope, err error) {
	ve := asValidationError(err)
	s.publishRejected(context.Background(), env, ve)
	protocol.WriteError(w, env, ve.status, ve.code, ve.message, ve.detail)
}

func asValidationError(err error) validationError {
	var ve validationError
	if errors.As(err, &ve) {
		return ve
	}
	return validationError{status: http.StatusInternalServerError, code: protocol.CodeInternalError, message: err.Error()}
}

func (s *Server) publishRejected(ctx context.Context, env *protocol.Envelope, ve validationError) {
	if env == nil || s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, "vehicle.ingress.rejected", bus.Message{
		"message_id":     env.MessageID,
		"event_type":     env.EventType,
		"gateway_id":     env.GatewayID,
		"vehicle_id":     env.VehicleID,
		"flow_id":        env.FlowID,
		"correlation_id": env.CorrelationID,
		"code":           ve.code,
		"reason":         ve.message,
	})
}

func timestampAllowed(ts int64, skew time.Duration) bool {
	now := time.Now().UTC()
	t := time.Unix(ts, 0).UTC()
	return !t.Before(now.Add(-skew)) && !t.After(now.Add(skew))
}

func mustJSON(value interface{}) string {
	data, _ := json.Marshal(value)
	return string(data)
}

func firstEnvelope(messages []protocol.Envelope) *protocol.Envelope {
	if len(messages) == 0 {
		return nil
	}
	return &messages[0]
}

type stateStore struct {
	mu              sync.Mutex
	nonces          map[string]struct{}
	lastSeqByBoot   map[string]int64
	messageIDs      map[string]struct{}
	idempotencyKeys map[string]struct{}
}

func newStateStore() *stateStore {
	return &stateStore{
		nonces:          make(map[string]struct{}),
		lastSeqByBoot:   make(map[string]int64),
		messageIDs:      make(map[string]struct{}),
		idempotencyKeys: make(map[string]struct{}),
	}
}

func (s *stateStore) rememberNonce(_ context.Context, gatewayID, nonce string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := gatewayID + "|" + nonce
	if _, exists := s.nonces[key]; exists {
		return false
	}
	s.nonces[key] = struct{}{}
	return true
}

func (s *stateStore) advanceSeq(_ context.Context, gatewayID, bootID string, seq int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := gatewayID + "|" + bootID
	last := s.lastSeqByBoot[key]
	if seq <= last {
		return false
	}
	s.lastSeqByBoot[key] = seq
	return true
}

func (s *stateStore) rememberMessage(_ context.Context, messageID, idempotencyKey string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.messageIDs[messageID]; exists {
		return false
	}
	if _, exists := s.idempotencyKeys[idempotencyKey]; exists {
		return false
	}
	s.messageIDs[messageID] = struct{}{}
	s.idempotencyKeys[idempotencyKey] = struct{}{}
	return true
}

type rateLimiter struct {
	mu      sync.Mutex
	limit   int
	windows map[string]rateWindow
}

type rateWindow struct {
	start time.Time
	count int
}

func newRateLimiter(limit int) *rateLimiter {
	if limit <= 0 {
		limit = 600
	}
	return &rateLimiter{limit: limit, windows: make(map[string]rateWindow)}
}

func (r *rateLimiter) allow(_ context.Context, gatewayID, vehicleID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	for _, key := range []string{"gateway:" + gatewayID, "vehicle:" + vehicleID} {
		window := r.windows[key]
		if window.start.IsZero() || now.Sub(window.start) >= time.Minute {
			window = rateWindow{start: now}
		}
		window.count++
		r.windows[key] = window
		if window.count > r.limit {
			return false
		}
	}
	return true
}
