package audit

import "time"

// OperatorAuditLog records a management action performed by an operator.
type OperatorAuditLog struct {
	ID            int64      `json:"id"`
	Action        string     `json:"action"`
	Status        string     `json:"status"`
	ActorID       *int64     `json:"actor_id,omitempty"`
	ActorUsername string     `json:"actor_username"`
	TargetType    string     `json:"target_type"`
	TargetID      string     `json:"target_id"`
	Reason        *string    `json:"reason,omitempty"`
	RequestIP     *string    `json:"request_ip,omitempty"`
	RequestMethod *string    `json:"request_method,omitempty"`
	RequestPath   *string    `json:"request_path,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}
