package handlers

// authorization_ingress.go — RM2-04P-WIRE production business-ingress wiring
// shared by the OTA / Digital Key / V2X HTTP mutation handlers.
//
// The single production authorization boundary a business handler calls before
// committing an irreversible side effect is AuthorizationHost.Authorize
// (handlers.AuthorizationHost, wired from NewProductionRuntime). This file
// only carries the request-shaping + denial-rendering shared by the three
// domains; it does NOT re-derive any Control / Eligibility / Capability /
// Trust / Risk judgement (that stays inside AuthorityRuntime — the "不复制判断"
// constraint of RM2-04P-WIRE).
//
// The authorization is driven by an RM2 SignedOperationEnvelope carried in the
// request body (the business caller — the C++ Gateway acting for the actor, or
// a signing rig on its behalf — presents the envelope; the cloud verifies it
// against gateway_identities.public_key_pem via CanonicalVerifier). A missing /
// malformed / unsigned envelope FAILS CLOSED (BLOCKED / SIGNATURE_INVALID),
// never a fabricated ALLOW.
import (
	"context"
	"encoding/hex"
	"net/http"
	"strings"

	"aegisdrive/canonical"
	"aegisdrive/cloud-api-go/internal/authorization"
	"aegisdrive/cloud-api-go/internal/authorityruntime"
	"aegisdrive/cloud-api-go/internal/http/response"
)

// OperationRM2Envelope is the HTTP wire shape of a canonical.SignedOperationEnvelope.
// Signature is carried as hex-encoded DER ECDSA P-256 (low-S). Fields map 1:1 to
// the canonical envelope; Algorithm is informational and not part of the digest.
type OperationRM2Envelope struct {
	ProtocolVersion string `json:"protocol_version,omitempty"`
	OperationID     string `json:"operation_id,omitempty"`
	ActorIdentityID string `json:"actor_identity_id,omitempty"`
	VehicleID       string `json:"vehicle_id,omitempty"`
	GatewayID       string `json:"gateway_id,omitempty"`
	KeyID           string `json:"key_id,omitempty"`
	BusinessDomain  string `json:"business_domain,omitempty"`
	Action          string `json:"action,omitempty"`
	ResourceID      string `json:"resource_id,omitempty"`
	IssuedAt        int64  `json:"issued_at,omitempty"`
	ExpiresAt       int64  `json:"expires_at,omitempty"`
	Nonce           string `json:"nonce,omitempty"`
	PayloadDigest   string `json:"payload_digest,omitempty"`
	OperationKeyID  string `json:"operation_key_id,omitempty"`
	KeyStateSeq     int64  `json:"key_state_sequence,omitempty"`
	CapabilityEpoch int64  `json:"capability_epoch,omitempty"`
	Algorithm       string `json:"algorithm,omitempty"`
	Signature       string `json:"signature,omitempty"` // hex DER low-S
}

// toCanonical converts the wire envelope to the canonical signed envelope.
func (e *OperationRM2Envelope) toCanonical() (*canonical.SignedOperationEnvelope, error) {
	sig, err := webHexDecode(e.Signature)
	if err != nil {
		return nil, err
	}
	return &canonical.SignedOperationEnvelope{
		ProtocolVersion:  e.ProtocolVersion,
		OperationID:      e.OperationID,
		ActorIdentityID:  e.ActorIdentityID,
		VehicleID:        e.VehicleID,
		GatewayID:        e.GatewayID,
		KeyID:            e.KeyID,
		BusinessDomain:   e.BusinessDomain,
		Action:           e.Action,
		ResourceID:       e.ResourceID,
		IssuedAt:         e.IssuedAt,
		ExpiresAt:        e.ExpiresAt,
		Nonce:            e.Nonce,
		PayloadDigest:    e.PayloadDigest,
		OperationKeyID:   e.OperationKeyID,
		KeyStateSequence: e.KeyStateSeq,
		CapabilityEpoch:  e.CapabilityEpoch,
		Algorithm:        e.Algorithm,
		Signature:        sig,
	}, nil
}

// authorizeOperation runs the typed authorization through the single production
// AuthorizationHost and returns the result. It is the ONLY place a business
// handler reaches the RM2 authority; handlers never re-implement a gate.
func (h *Handlers) authorizeOperation(
	ctx context.Context,
	opID [32]byte,
	action authorization.ActionType,
	gatewayID, resourceID, domain string,
	wire *OperationRM2Envelope,
) (*authorityruntime.AuthorizationResult, error) {
	if h == nil || h.AuthorizationHost == nil {
		return &authorityruntime.AuthorizationResult{ReasonCode: authorization.ReasonDependencyUnavailable}, nil
	}
	if wire == nil {
		return &authorityruntime.AuthorizationResult{ReasonCode: authorization.ReasonDependencyUnavailable}, nil
	}
	env, err := wire.toCanonical()
	if err != nil {
		return &authorityruntime.AuthorizationResult{ReasonCode: authorization.ReasonSignatureInvalid}, nil
	}
	req := authorization.TypedAuthorizationRequest{
		OperationID: opID,
		ActionType:  action,
		Actor:       authorization.SubjectRef{IdentityID: gatewayID, OperationKeyID: gatewayID},
		Resource:    authorization.ResourceRef{ResourceID: resourceID, Domain: domain},
		Envelope:    *env,
	}
	return h.AuthorizationHost.Authorize(ctx, req)
}

// writeAuthorizationFailure renders a non-ALLOW result to its HTTP status,
// fail-closed: DENY/FREEZE -> 403, BLOCKED/DEPENDENCY_UNAVAILABLE -> 503. An
// ALLOW / ALLOW_RESTRICTED result returns false (caller continues). A nil
// result is treated as BLOCKED.
func writeAuthorizationFailure(w http.ResponseWriter, r *http.Request, res *authorityruntime.AuthorizationResult) bool {
	if res == nil || res.Decision == nil {
		response.ErrorDetail(w, r, http.StatusServiceUnavailable, "BLOCKED",
			"typed authorization is unavailable (fail-closed)", "DEPENDENCY_UNAVAILABLE", "no authorization result")
		return true
	}
	if !res.Unauthorized() {
		return false
	}
	rc := string(res.ReasonCode)
	if rc == "" {
		rc = "POLICY_DENY"
	}
	status := http.StatusForbidden
	code := "DENY"
	if res.Decision.Decision == authorization.DecisionFreeze {
		code = "FREEZE"
	}
	if res.Decision.Decision == authorization.DecisionBlocked {
		status = http.StatusServiceUnavailable
		code = "BLOCKED"
	}
	response.ErrorDetail(w, r, status, code,
		"operation denied by typed authorization", rc, "authorization decision does not allow the operation")
	return true
}

// webHexDecode decodes a hex string (optionally 0x-prefixed) to bytes.
func webHexDecode(s string) ([]byte, error) {
	s = strings.TrimPrefix(s, "0x")
	return hex.DecodeString(s)
}


// operationIDFromWire derives the [32]byte operation id from the envelope's
// canonical 64-hex operation_id, so the persisted decision keys against the
// SAME operation id the caller carried (the "operation_id 由现有生产操作链带入"
// constraint — the handler never mints a fresh id). Returns the zero array on
// a malformed id; the caller treats that as a fail-closed BLOCKED path.
func operationIDFromWire(opIDHex string) [32]byte {
	var out [32]byte
	raw, err := webHexDecode(opIDHex)
	if err != nil || len(raw) != 32 {
		return out
	}
	copy(out[:], raw)
	return out
}


// keyGrantEnvelopeOpID returns the signed-envelope operation id hex for the
// operation-id derivation, or "" when no envelope is present (the caller then
// fails closed because authorizeOperation returns BLOCKED for a nil envelope).
func keyGrantEnvelopeOpID(e *OperationRM2Envelope) string {
	if e == nil {
		return ""
	}
	return e.OperationID
}
