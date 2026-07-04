package response

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"
)

// envelope is the top-level JSON wrapper shared by all API responses.
// It mirrors the Python API format exactly and is backward-compatible with
// existing frontend readers (code/message/success/ok/data/request_id/timestamp
// are unchanged). P2-1 adds reason / correlation_id / remediation so the
// unified error schema per aegisdrive_protocol_contract_v1.md §12 is complete.
type envelope struct {
	Success       bool        `json:"success"`
	OK            bool        `json:"ok"`
	Code          string      `json:"code,omitempty"`
	Message       string      `json:"message,omitempty"`
	Reason        string      `json:"reason,omitempty"`
	CorrelationID string      `json:"correlation_id"`
	Remediation   string      `json:"remediation,omitempty"`
	Data          interface{} `json:"data,omitempty"`
	RequestID     string      `json:"request_id"`
	Timestamp     string      `json:"timestamp"`
}

// ctxKey is used to store / retrieve the request ID inside the request context.
type ctxKey string

const requestIDKey ctxKey = "request_id"

const correlationIDKey ctxKey = "correlation_id"

// WithRequestID stores a request ID in the context so that downstream handlers
// can include it in their responses.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestIDFromContext extracts a request ID from the context, or returns
// an empty string when none was set.
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

// WithCorrelationID stores a correlation ID in the context so that downstream
// handlers can include it in their responses. A correlation ID traces a single
// end-to-end flow that may span multiple HTTP requests (e.g. enrollment ->
// evidence -> anchor).
func WithCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, correlationIDKey, id)
}

// CorrelationIDFromContext extracts a correlation ID from the context, or
// returns an empty string when none was set.
func CorrelationIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(correlationIDKey).(string)
	return id
}

// newRequestID generates a random 16-byte hex string suitable for use as a
// unique request identifier.
func newRequestID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// RespondJSON serialises v as JSON and writes it to the response with the
// given HTTP status code.
func RespondJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, `{"success":false,"code":"INTERNAL","message":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

// Success writes a successful API response containing data.
// The JSON shape is: {"success":true,"data":{...},"request_id":"...","timestamp":"..."}
func Success(w http.ResponseWriter, r *http.Request, data interface{}) {
	reqID := RequestIDFromContext(r.Context())
	if reqID == "" {
		reqID = newRequestID()
	}

	RespondJSON(w, http.StatusOK, envelope{
		Success:       true,
		OK:            true,
		Code:          "OK",
		Message:       "ok",
		Data:          data,
		CorrelationID: CorrelationIDFromContext(r.Context()),
		RequestID:     reqID,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	})
}

// Error writes a failed API response.
// The JSON shape is the backward-compatible envelope with the new fields
// reason / correlation_id / remediation omitted when empty:
//
//	{"success":false,"code":"ERROR_CODE","message":"...","request_id":"...","timestamp":"..."}
//
// Existing callers that pass only (status, code, message) continue to work
// unchanged. Callers that want to surface a machine-readable reason code or
// operator-facing remediation hint should use ErrorDetail.
func Error(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	reqID := RequestIDFromContext(r.Context())
	if reqID == "" {
		reqID = newRequestID()
	}

	RespondJSON(w, status, envelope{
		Success:       false,
		OK:            false,
		Code:          code,
		Message:       message,
		CorrelationID: CorrelationIDFromContext(r.Context()),
		RequestID:     reqID,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	})
}

// ErrorDetail writes a failed API response with the full unified error schema
// (code + message + reason + remediation + correlation_id). This is the
// preferred constructor for security-relevant rejections (IDENTITY_MISMATCH,
// BINDING_REVOKED, SIGNATURE_INVALID, NONCE_REPLAY, etc.) where the frontend
// / Qt / audit layer needs a machine-readable reason to branch on and an
// operator-facing remediation hint.
//
// reason is a short stable snake_case token (e.g. "body_vehicle_id_mismatch")
// and remediation is a human-readable next step (e.g. "verify the gateway is
// bound to the vehicle in the enrollment table"). Empty reason / remediation
// are omitted from the JSON so legacy callers see no schema change.
func ErrorDetail(w http.ResponseWriter, r *http.Request, status int, code, message, reason, remediation string) {
	reqID := RequestIDFromContext(r.Context())
	if reqID == "" {
		reqID = newRequestID()
	}

	RespondJSON(w, status, envelope{
		Success:       false,
		OK:            false,
		Code:          code,
		Message:       message,
		Reason:        reason,
		CorrelationID: CorrelationIDFromContext(r.Context()),
		Remediation:   remediation,
		RequestID:     reqID,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	})
}
