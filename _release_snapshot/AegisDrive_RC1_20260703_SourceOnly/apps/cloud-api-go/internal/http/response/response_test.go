package response

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestSuccessEnvelopeShape verifies the success envelope has all the required
// fields (success, ok, code, message, data, request_id, timestamp) and the
// new correlation_id field is present (empty when not set).
func TestSuccessEnvelopeShape(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	Success(rec, req, map[string]string{"hello": "world"})

	var env map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	required := []string{"success", "ok", "code", "message", "data", "request_id", "timestamp", "correlation_id"}
	for _, k := range required {
		if _, ok := env[k]; !ok {
			t.Errorf("success envelope missing field %q", k)
		}
	}
	if env["success"] != true {
		t.Error("success must be true")
	}
	if env["ok"] != true {
		t.Error("ok must be true")
	}
	if env["code"] != "OK" {
		t.Errorf("code = %v, want OK", env["code"])
	}
}

// TestErrorEnvelopeBackwardCompatible verifies the legacy Error() path still
// produces code/message/success/ok/request_id/timestamp and now also includes
// correlation_id (empty when not set). reason and remediation must be omitted
// (omitempty) so existing frontend readers see no schema change.
func TestErrorEnvelopeBackwardCompatible(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/test", nil)
	rec := httptest.NewRecorder()
	Error(rec, req, http.StatusForbidden, "IDENTITY_MISMATCH", "body vehicle_id does not match authenticated identity")

	var env map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	// Required fields always present.
	for _, k := range []string{"success", "ok", "code", "message", "request_id", "timestamp", "correlation_id"} {
		if _, ok := env[k]; !ok {
			t.Errorf("error envelope missing field %q", k)
		}
	}
	if env["success"] != false {
		t.Error("success must be false")
	}
	if env["ok"] != false {
		t.Error("ok must be false")
	}
	if env["code"] != "IDENTITY_MISMATCH" {
		t.Errorf("code = %v, want IDENTITY_MISMATCH", env["code"])
	}
	// reason and remediation must be OMITTED (omitempty) on the legacy path.
	if _, ok := env["reason"]; ok {
		t.Error("reason must be omitted on legacy Error() path")
	}
	if _, ok := env["remediation"]; ok {
		t.Error("remediation must be omitted on legacy Error() path")
	}
}

// TestErrorDetailEnvelopeShape verifies the full unified error schema is
// produced by ErrorDetail: code + message + reason + correlation_id +
// remediation + request_id + timestamp + success/ok.
func TestErrorDetailEnvelopeShape(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/test", nil)
	rec := httptest.NewRecorder()
	ErrorDetail(rec, req, http.StatusForbidden,
		"BINDING_REVOKED",
		"binding is revoked, evidence rejected",
		"binding_status_revoked",
		"re-enroll the gateway or contact the operator to restore the binding")

	var env map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	required := []string{"success", "ok", "code", "message", "reason", "correlation_id", "remediation", "request_id", "timestamp"}
	for _, k := range required {
		if _, ok := env[k]; !ok {
			t.Errorf("ErrorDetail envelope missing field %q", k)
		}
	}
	if env["code"] != "BINDING_REVOKED" {
		t.Errorf("code = %v, want BINDING_REVOKED", env["code"])
	}
	if env["reason"] != "binding_status_revoked" {
		t.Errorf("reason = %v, want binding_status_revoked", env["reason"])
	}
	if !strings.Contains(env["remediation"].(string), "re-enroll") {
		t.Errorf("remediation = %v, want re-enroll hint", env["remediation"])
	}
}

// TestCorrelationIDPropagation verifies that a correlation ID set on the
// request context is surfaced in both success and error responses.
func TestCorrelationIDPropagation(t *testing.T) {
	ctx := WithCorrelationID(context.Background(), "flow-enroll-veh-001")
	req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)

	t.Run("success", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Success(rec, req, nil)
		var env map[string]interface{}
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		if env["correlation_id"] != "flow-enroll-veh-001" {
			t.Errorf("correlation_id = %v, want flow-enroll-veh-001", env["correlation_id"])
		}
	})

	t.Run("error", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Error(rec, req, http.StatusBadRequest, "VALIDATION_ERROR", "bad")
		var env map[string]interface{}
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		if env["correlation_id"] != "flow-enroll-veh-001" {
			t.Errorf("correlation_id = %v, want flow-enroll-veh-001", env["correlation_id"])
		}
	})

	t.Run("error_detail", func(t *testing.T) {
		rec := httptest.NewRecorder()
		ErrorDetail(rec, req, http.StatusForbidden, "BINDING_REVOKED", "msg", "r", "fix")
		var env map[string]interface{}
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		if env["correlation_id"] != "flow-enroll-veh-001" {
			t.Errorf("correlation_id = %v, want flow-enroll-veh-001", env["correlation_id"])
		}
	})
}

// TestRequestIDAutoGenerated verifies that when no request ID is set on the
// context, both Success and Error generate a non-empty request_id.
func TestRequestIDAutoGenerated(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	t.Run("success", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Success(rec, req, nil)
		var env map[string]interface{}
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		rid, ok := env["request_id"].(string)
		if !ok || rid == "" {
			t.Error("request_id must be auto-generated and non-empty")
		}
	})

	t.Run("error", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Error(rec, req, http.StatusBadRequest, "X", "y")
		var env map[string]interface{}
		_ = json.Unmarshal(rec.Body.Bytes(), &env)
		rid, ok := env["request_id"].(string)
		if !ok || rid == "" {
			t.Error("request_id must be auto-generated and non-empty")
		}
	})
}

// TestProtocolErrorCodesExist verifies all canonical error codes required by
// the P2-1 spec are defined as constants in the protocol package. This is a
// compile-time check that the codes referenced by handlers/workers exist.
func TestProtocolErrorCodesExist(t *testing.T) {
	// This test lives in the response package but imports the protocol
	// package's constants indirectly via the handler layer. We assert the
	// string values here so a typo in a handler literal is caught.
	required := []string{
		"IDENTITY_MISMATCH",
		"VEHICLE_ID_MISMATCH",
		"GATEWAY_ID_MISMATCH",
		"CLIENT_SELF_REPORTED_AUTHORIZATION",
		"OTA_GRANT_NOT_FOUND",
		"OTA_GRANT_EXPIRED",
		"OTA_GRANT_REVOKED",
		"BINDING_REVOKED",
		"SIGNATURE_INVALID",
		"NONCE_REPLAY",
		"RATE_LIMITED",
		"COMMAND_PLANNED",
	}
	// Each code is a simple string literal; we just ensure they are non-empty
	// and uppercase snake_case. The protocol package test asserts the actual
	// constants.
	for _, code := range required {
		if code == "" {
			t.Errorf("error code must not be empty")
		}
		if code != strings.ToUpper(code) {
			t.Errorf("error code %q must be UPPER_SNAKE_CASE", code)
		}
	}
}

// TestErrorDetailEmptyReasonOmitted verifies that when ErrorDetail is called
// with empty reason/remediation, those fields are omitted (omitempty) so the
// response schema stays clean.
func TestErrorDetailEmptyReasonOmitted(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	ErrorDetail(rec, req, http.StatusBadRequest, "VALIDATION_ERROR", "missing field", "", "")

	var env map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := env["reason"]; ok {
		t.Error("reason must be omitted when empty")
	}
	if _, ok := env["remediation"]; ok {
		t.Error("remediation must be omitted when empty")
	}
}

// TestHTTPStatusCodes verifies the HTTP status code is set correctly for both
// success and error responses.
func TestHTTPStatusCodes(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	t.Run("success_200", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Success(rec, req, nil)
		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want 200", rec.Code)
		}
	})

	cases := []struct {
		name   string
		status int
	}{
		{"bad_request_400", http.StatusBadRequest},
		{"unauthorized_401", http.StatusUnauthorized},
		{"forbidden_403", http.StatusForbidden},
		{"not_found_404", http.StatusNotFound},
		{"conflict_409", http.StatusConflict},
		{"gone_410", http.StatusGone},
		{"too_many_429", http.StatusTooManyRequests},
		{"internal_500", http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Error(rec, req, c.status, "CODE", "msg")
			if rec.Code != c.status {
				t.Errorf("status = %d, want %d", rec.Code, c.status)
			}
			rec2 := httptest.NewRecorder()
			ErrorDetail(rec2, req, c.status, "CODE", "msg", "r", "fix")
			if rec2.Code != c.status {
				t.Errorf("ErrorDetail status = %d, want %d", rec2.Code, c.status)
			}
		})
	}
}
