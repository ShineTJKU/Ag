package evidence

import "time"

// EvidenceEvent represents a single entry in the evidence hash chain.
type EvidenceEvent struct {
	ID           int64     `json:"id"`
	EvidenceID   string    `json:"evidence_id"`
	EventType    string    `json:"event_type"`
	EntityType   string    `json:"entity_type"`
	EntityID     string    `json:"entity_id"`
	Actor        string    `json:"actor"`
	Data         string    `json:"data"`
	PreviousHash string    `json:"previous_hash"`
	CurrentHash  string    `json:"current_hash"`
	AnchorStatus string    `json:"anchor_status,omitempty"`
	TxHash       *string   `json:"tx_hash,omitempty"`
	BlockNumber  *int64    `json:"block_number,omitempty"`
	BlockHash    *string   `json:"block_hash,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
	CreatedAt    time.Time `json:"created_at"`

	// VehicleID / GatewayID carry the protocol §8.1 identity fields used
	// by the 7-field event_hash formula. They are populated from the
	// request body (Gateway-submitted events) or from worker context.
	// Legacy events (pre-protocol) have these as empty strings and use
	// the 6-field legacy hash formula.
	VehicleID   string `json:"vehicle_id,omitempty"`
	GatewayID   string `json:"gateway_id,omitempty"`
	OperationID string `json:"operation_id,omitempty"`
	Seq         int64  `json:"seq,omitempty"`

	// BINDING CARD-02 idempotency: producer identity + idempotency key.
	// When both are present, PostEvent derives a deterministic evidence_id
	// (uuid5(producer_id, sha256(producer|key))) so a retried logical request
	// is a safe no-op against the unique evidence_id index.
	ProducerID     string `json:"producer_id,omitempty"`
	IdempotencyKey string `json:"idempotency_key,omitempty"`
}
