package gateway

import "time"

// Gateway represents an enrolled vehicular gateway (matches actual DB schema).
type Gateway struct {
	ID                int64      `json:"id"`
	GatewayID         string     `json:"gateway_id"`
	VehicleID         *string    `json:"vehicle_id,omitempty"`
	IPAddress         *string    `json:"ip_address,omitempty"`
	OnlineStatus      string     `json:"online_status,omitempty"`
	TrustStatus       string     `json:"trust_status,omitempty"`
	SoftwareVersion   *string    `json:"software_version,omitempty"`
	RiskLevel         string     `json:"risk_level,omitempty"`
	LastSeenAt        *time.Time `json:"last_seen_at,omitempty"`
	EnrollmentToken   *string    `json:"enrollment_token,omitempty"`
	RuntimeStatus     *string    `json:"runtime_status,omitempty"`
	RuntimeInstanceID *string    `json:"runtime_instance_id,omitempty"`
	Status            string     `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         *time.Time `json:"updated_at,omitempty"`
}

// GatewayRuntimeState stores the current operational state of a gateway.
type GatewayRuntimeState struct {
	ID             int64     `json:"id"`
	GatewayID      string    `json:"gateway_id"`
	ActiveSlot     string    `json:"active_slot"`
	EncryptionMode string    `json:"encryption_mode"`
	OTAVersion     string    `json:"ota_version"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// VehicleGatewayBinding links a vehicle to a gateway.
type VehicleGatewayBinding struct {
	ID        int64     `json:"id"`
	VehicleID string    `json:"vehicle_id"`
	GatewayID string    `json:"gateway_id"`
	BoundAt   time.Time `json:"bound_at"`
}
