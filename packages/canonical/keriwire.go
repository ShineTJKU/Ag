// Package canonical holds shared wire contracts used across AegisDrive
// service boundaries. Package keriwire is defined here (not duplicated)
// because both cloud-api-go and cloud-workers-go already depend on
// aegisdrive/canonical via go.mod replace — sharing the DTO here guarantees
// the Cloud API relay and the KERI verifier speak ONE wire contract, so a
// production contract drift like KERI-R1 cannot silently reappear.
package canonical

import "encoding/json"

// KeriSigWire is the indexed signature material the KERI verifier requires
// for cryptographic verification. The Cloud API relay must preserve raw
// signature bytes AND their index — reducing signatures to a bare string
// breaks verification.
type KeriSigWire struct {
	Raw   string `json:"raw"`
	Index int    `json:"index"`
}

// KeriWireEnvelope is the canonical Cloud API → KERI verifier verification
// envelope for POST /api/v2/control/events → /v1/events/verify.
//
// PRE-CPDL-KERI-02-RM1 (KERI-R1 repair): the relay MUST forward the complete
// cryptographic verification material. It MUST NOT reconstruct a KERI event
// from trusted-looking scalar fields — SAID, serialization and signature
// verification depend on the exact event bytes.
//
//	aid        — the AID being controlled
//	event      — the exact serialized KERI event required by the verifier
//	             (json.RawMessage preserved verbatim, never map re-marshaled)
//	signatures — actual indexed signature material (KeriSigWire)
//	receipts   — witness receipt material if supported/required
//	subject_id — AegisDrive binding metadata; NOT part of the KERI event
//	             itself. Subject binding must use an existing trusted
//	             AID↔subject mapping; a caller-provided subject_id is not
//	             sufficient to rebind an AID.
type KeriWireEnvelope struct {
	AID        string            `json:"aid"`
	Event      json.RawMessage   `json:"event"`
	Signatures []KeriSigWire     `json:"signatures"`
	Receipts   []json.RawMessage `json:"receipts"`
	SubjectID  string            `json:"subject_id,omitempty"`
}
