package handlers

// operator_audit_helpers.go — PRE-CPDL-AUDIT-04: shared audit-writer helpers
// for HTTP handlers.
//
// Every handler audit goes through the unified operatoraudit.Writer so
// actor_id / actor_username / actor_type are ALWAYS populated on new rows:
//   - the actor principal is reused from the Auth middleware context
//     (middleware.GetClaims — never a second JWT parse),
//   - USER actors get their real users.id resolved by the writer,
//   - high-risk governance mutations use writeOperatorAuditStrict and FAIL the
//     request when the audit write fails (never silently swallowed).

import (
	"net/http"

	"aegisdrive/cloud-api-go/internal/application/operatoraudit"
	"aegisdrive/cloud-api-go/internal/http/middleware"
)

// operatorAuditPrincipal resolves the actor principal from the request
// context populated by the Auth middleware. When no JWT claims are present
// (e.g. a gateway-signed or internal path), it returns a SYSTEM principal so
// the persisted actor is never NULL — workers/gateways must set an explicit
// WORKER/SERVICE principal themselves and never impersonate an admin.
func operatorAuditPrincipal(r *http.Request) operatoraudit.AuditPrincipal {
	claims := middleware.GetClaims(r.Context())
	if claims == nil {
		return operatoraudit.AuditPrincipal{
			ActorUsername: "system",
			ActorType:     operatoraudit.ActorTypeSystem,
		}
	}
	return operatoraudit.AuditPrincipal{
		ActorUsername: claims.Username,
		ActorType:     operatoraudit.ActorTypeUser,
	}
}

// writeOperatorAuditStrict writes a high-risk audit entry. The caller MUST
// fail the request when an error is returned (the audit record is part of the
// governed mutation contract; silently accepting a mutation without its audit
// row is the exact defect PRE-CPDL-AUDIT-04 closes).
func (h *Handlers) writeOperatorAuditStrict(r *http.Request, action, targetType, targetID, reason string) error {
	return operatoraudit.NewWriter(h.DB).RecordStrict(r.Context(), operatoraudit.AuditEntry{
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Reason:      reason,
		RequestPath: r.URL.Path,
	}, operatorAuditPrincipal(r))
}

// writeOperatorAuditStrictOp is the operation-ledger variant: it additionally
// threads the operations.operation_id into the audit row.
func (h *Handlers) writeOperatorAuditStrictOp(r *http.Request, action, targetType, targetID, reason, operationID string) error {
	return operatoraudit.NewWriter(h.DB).RecordStrict(r.Context(), operatoraudit.AuditEntry{
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Reason:      reason,
		RequestPath: r.URL.Path,
		OperationID: operationID,
	}, operatorAuditPrincipal(r))
}
