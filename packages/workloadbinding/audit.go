package workloadbinding

import (
	"regexp"
	"time"
)

// AuditEvent is the security/operations audit record produced by the service
// identity and API security layer (§70.5 / 06 V-API). Every verification
// failure AND success may emit an AuditEvent through the SaveAuditEvent hook.
type AuditEvent struct {
	EventID         string
	Action          string // e.g. "workload.request.verify", "workload.mtls.fail", "admin.action.approved"
	Status          string // "SUCCESS" | "FAILURE"
	ErrorKind       ErrorKind
	RequestID       string
	OperationID     string
	CallerBindingID string
	OrganizationID  string
	RequesterIP     string
	// RedactedBody is the request body AFTER deterministic redaction. Raw
	// secrets (passwords, tokens, keys) must never appear here (§70.5 日志字段
	// 白名单 / 响应脱敏; V-API 错误脱敏).
	RedactedBody  string
	CreatedAtUnix int64
}

// AuditHook is the persistence contract for audit events. Implementations may
// write to a log/table/outbox. Failures to write must NOT break the request
// path; the returned error is advisory.
type AuditHook func(event AuditEvent) error

// sensitivePatterns match credential-shaped fields so they can be redacted from
// audit payloads and error messages (error redaction V-API).
var sensitivePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(password|passwd|secret|api[_-]?key|token)\s*[:=]\s*[^\s,"}{]+`),
	regexp.MustCompile(`(?i)(authorization:\s*)(bearer\s+[\w.\-]+)`),
	regexp.MustCompile(`(?i)(x-aegis-signature|signature)[:\s]+[\w+/=]+`),
	regexp.MustCompile(`[0-9a-f]{64}`), // long hex blobs (keys/CEK) => redact
}

// RedactAll applies deterministic redaction to a free-form string, replacing
// every sensitive segment with "[REDACTED]".
func RedactAll(input string) string {
	if input == "" {
		return ""
	}
	out := input
	for _, re := range sensitivePatterns {
		out = re.ReplaceAllString(out, "$1[REDACTED]")
	}
	return out
}

// RedactForAdmin returns the detailed (still non-secret) view of an error. It
// includes the internal reason only when a caller is authenticated as an admin
// (detail allowed); for everyone else it returns the public redacted message.
func RedactForAdmin(err *Error, isAdmin bool) string {
	if err == nil {
		return ""
	}
	if isAdmin {
		// Still no raw secrets: strip any secret-shaped tokens from the detail.
		return RedactAll(err.InternalDetail)
	}
	return err.Redacted()
}

// NewAuditEvent builds a redacted AuditEvent. The caller passes the raw log
// line; secrets are stripped deterministically before the event is returned.
func NewAuditEvent(action, status string, kind ErrorKind, req *SignedServiceRequest, rawDetail, requesterIP string, now time.Time) AuditEvent {
	ev := AuditEvent{
		Action:          action,
		Status:          status,
		ErrorKind:       kind,
		RequestID:       "",
		OperationID:     "",
		CallerBindingID: "",
		RequesterIP:     requesterIP,
		RedactedBody:    RedactAll(rawDetail),
		CreatedAtUnix:   now.Unix(),
	}
	if req != nil {
		ev.RequestID = req.RequestID
		ev.OperationID = req.OperationID
		ev.CallerBindingID = req.CallerBindingID
	}
	return ev
}

// EmitAudit safely calls the audit hook, never propagating its error into the
// request path (audit is best-effort; the decision has already been made).
func EmitAudit(hook AuditHook, event AuditEvent) {
	if hook == nil {
		return
	}
	_ = hook(event)
}
