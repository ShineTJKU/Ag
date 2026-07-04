package ota

import "time"

// OperatorAuditLog records operator actions for compliance and traceability.
type OperatorAuditLog struct {
	ID         int64     `json:"id"`
	ReleaseID  string    `json:"release_id"`
	Action     string    `json:"action"`
	ActorID    int64     `json:"actor_id"`
	Details    string    `json:"details"`
	EntityType *string   `json:"entity_type,omitempty"`
	EntityID   *string   `json:"entity_id,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
