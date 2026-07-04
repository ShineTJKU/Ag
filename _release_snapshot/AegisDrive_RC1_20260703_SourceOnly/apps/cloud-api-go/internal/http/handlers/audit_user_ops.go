package handlers

import (
	"net/http"
	"time"

	"aegisdrive/cloud-api-go/internal/http/response"
)

var userOperationActions = []string{
	"login",
	"create_campaign",
	"pause_campaign",
	"retry_ota",
	"rollback_ota",
	"revoke_key",
	"bind_gateway",
	"unbind_gateway",
	"export_report",
	"test_call_api",
	"create_user",
	"disable_user",
	"enable_user",
	"delete_user",
}

type UserOperationAuditLogEntry struct {
	ID            int64     `json:"id"`
	Action        string    `json:"action"`
	Status        string    `json:"status"`
	ActorID       *int64    `json:"actor_id,omitempty"`
	ActorUsername string    `json:"actor_username"`
	TargetType    string    `json:"target_type"`
	TargetID      string    `json:"target_id"`
	Reason        *string   `json:"reason,omitempty"`
	RequestIP     *string   `json:"request_ip,omitempty"`
	RequestMethod *string   `json:"request_method,omitempty"`
	RequestPath   *string   `json:"request_path,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// ListUserOperationAuditLogs returns operator audit logs that correspond to user-facing operations.
func (h *Handlers) ListUserOperationAuditLogs(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `
		SELECT id, COALESCE(action,'') AS action, COALESCE(status,'') AS status,
		       actor_id, COALESCE(actor_username,'') AS actor_username,
		       COALESCE(target_type,'') AS target_type, COALESCE(target_id,'') AS target_id,
		       reason, request_ip, request_method, request_path, created_at
		FROM operator_audit_logs
		WHERE action IN (
			'login',
			'create_campaign',
			'pause_campaign',
			'retry_ota',
			'rollback_ota',
			'revoke_key',
			'bind_gateway',
			'unbind_gateway',
			'export_report',
			'test_call_api',
			'create_user',
			'disable_user',
			'enable_user',
			'delete_user'
		)
		ORDER BY created_at DESC
		LIMIT 500
	`)
	if err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to query user operation audit logs")
		return
	}
	defer rows.Close()

	var logs []UserOperationAuditLogEntry
	for rows.Next() {
		var entry UserOperationAuditLogEntry
		if err := rows.Scan(
			&entry.ID,
			&entry.Action,
			&entry.Status,
			&entry.ActorID,
			&entry.ActorUsername,
			&entry.TargetType,
			&entry.TargetID,
			&entry.Reason,
			&entry.RequestIP,
			&entry.RequestMethod,
			&entry.RequestPath,
			&entry.CreatedAt,
		); err != nil {
			response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to scan user operation audit log")
			return
		}
		logs = append(logs, entry)
	}

	if err := rows.Err(); err != nil {
		response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to iterate user operation audit logs")
		return
	}

	response.Success(w, r, logs)
}
