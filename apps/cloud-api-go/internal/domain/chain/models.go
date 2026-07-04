package chain

import "time"

// ChainAnchor represents a generic on-chain anchoring record.
type ChainAnchor struct {
	ID                 int64      `json:"id"`
	AnchorType         string     `json:"anchor_type"`
	SubjectID          string     `json:"subject_id"`
	ChainMode          string     `json:"chain_mode"`
	ChainID            string     `json:"chain_id"`
	ContractAddress    *string    `json:"contract_address,omitempty"`
	AnchorStatus       string     `json:"anchor_status"`
	RequestPayloadHash string     `json:"request_payload_hash"`
	TxHash             *string    `json:"tx_hash,omitempty"`
	BlockNumber        *int64     `json:"block_number,omitempty"`
	ErrorMessage       *string    `json:"error_message,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}
