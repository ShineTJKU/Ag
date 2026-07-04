package vehicle

import "time"

// Vehicle represents a registered vehicle (matches actual DB schema).
type Vehicle struct {
	ID             int64      `json:"id"`
	VehicleID      string     `json:"vehicle_id"`
	VIN            *string    `json:"vin,omitempty"`
	Model          *string    `json:"model,omitempty"`
	Owner          *string    `json:"owner,omitempty"`
	GatewayID      *string    `json:"gateway_id,omitempty"`
	CurrentVersion *string    `json:"current_version,omitempty"`
	Status         string     `json:"status"`
	RiskLevel      string     `json:"risk_level,omitempty"`
	OTAStatus      string     `json:"ota_status,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty"`
}
