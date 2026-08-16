// Package authority implements the unified Authority Engine (ADR-017,
// CR-16, TASK-051 M2). HTTP adapters and the MQTT inbox BOTH call
// Engine.Authorize — no per-transport authorization exists (ADR-014 R5).
package authority

import "fmt"

// DecisionCode is the structured authorization verdict (ADR-017 §3).
type DecisionCode string

const (
    CodeAuthorized             DecisionCode = "AUTHORIZED"
    CodeDenyKERIInvalid        DecisionCode = "DENY_KERI_INVALID"
    CodeDenyKERIForked         DecisionCode = "DENY_KERI_FORKED"
    CodeDenyKERIStaleKey       DecisionCode = "DENY_KERI_STALE_KEY"
    CodeDenyGovernanceRevoked  DecisionCode = "DENY_GOVERNANCE_REVOKED"
    CodeDenyStaleControlEpoch  DecisionCode = "DENY_STALE_CONTROL_EPOCH"
    CodeDenyBindingMismatch    DecisionCode = "DENY_BINDING_MISMATCH"
    CodeDenyCapabilityInvalid  DecisionCode = "DENY_CAPABILITY_INVALID"
    CodeDenyCapabilityScope    DecisionCode = "DENY_CAPABILITY_SCOPE"
    CodeDenyMessageExpired     DecisionCode = "DENY_MESSAGE_EXPIRED"
    CodeDenyReplay             DecisionCode = "DENY_REPLAY"
    CodeDenyTopicScope         DecisionCode = "DENY_TOPIC_SCOPE"
    CodeErrorAuthorityUnavail  DecisionCode = "ERROR_AUTHORITY_UNAVAILABLE"
)

// AuthorizationContext is the unified authorization input (ADR-017 §1).
type AuthorizationContext struct {
    SubjectID      string
    VehicleID      string
    AID            string

    Action         string
    Resource       string

    CapabilityID   string
    ControlEpoch   uint64

    KELSequence    uint64
    KELEventDigest string

    MessageID      string

    Transport      string // "mqtt" | "http"
    AuthorityMode  string // CURRENT | HISTORICAL (envelope.MessageTypePolicy)
    Topic          string // topic under evaluation (MQTT transport)
}

// AuthorizationDecision is the structured verdict (ADR-017 §1).
type AuthorizationDecision struct {
    Allowed bool
    Code    DecisionCode
    Reason  string
}

// Deny builds a denial decision.
func Deny(code DecisionCode, format string, args ...interface{}) AuthorizationDecision {
    return AuthorizationDecision{Allowed: false, Code: code, Reason: fmt.Sprintf(format, args...)}
}

// Allow builds an authorized decision.
func Allow() AuthorizationDecision {
    return AuthorizationDecision{Allowed: true, Code: CodeAuthorized}
}
