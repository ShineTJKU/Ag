package canonical

import "fmt"

// ErrorCode mirrors one row of registry/error-codes.csv (frozen).
type ErrorCode struct {
	Code         string
	HTTPStatus   int
	Domain       string
	Meaning      string
	DefaultAction string
}

// ErrorCodeRegistry holds the frozen error-code catalog.
type ErrorCodeRegistry struct {
	codes map[string]ErrorCode
}

// GlobalErrorCodes returns the registry loaded from error-codes.csv.
func GlobalErrorCodes() *ErrorCodeRegistry {
	return &ErrorCodeRegistry{codes: map[string]ErrorCode{
		"LEGITIMACY_REVOKED":              {Code: "LEGITIMACY_REVOKED", HTTPStatus: 403, Domain: "GOVERNANCE", Meaning: "Subject is not eligible", DefaultAction: "DENY"},
		"TRUST_DECISION_INCOMPLETE":       {Code: "TRUST_DECISION_INCOMPLETE", HTTPStatus: 409, Domain: "GOVERNANCE", Meaning: "Decision inputs are incomplete", DefaultAction: "RETRY_AFTER_REFRESH"},
		"TRUST_SNAPSHOT_MISMATCH":         {Code: "TRUST_SNAPSHOT_MISMATCH", HTTPStatus: 409, Domain: "GOVERNANCE", Meaning: "Profile or policy version changed", DefaultAction: "REEVALUATE"},
		"NONCE_REPLAY_DETECTED":           {Code: "NONCE_REPLAY_DETECTED", HTTPStatus: 409, Domain: "COMMON", Meaning: "Request nonce was already used", DefaultAction: "DENY_AND_AUDIT"},
		"SEQUENCE_ROLLBACK":               {Code: "SEQUENCE_ROLLBACK", HTTPStatus: 409, Domain: "COMMON", Meaning: "Monotonic sequence moved backwards", DefaultAction: "FREEZE_BINDING"},
		"DIGITAL_KEY_SLOT_REUSED":         {Code: "DIGITAL_KEY_SLOT_REUSED", HTTPStatus: 409, Domain: "DIGITAL_KEY", Meaning: "UseSlot already consumed", DefaultAction: "CONFLICT_SETTLEMENT"},
		"KEY_UNWRAP_AUTH_FAILED":          {Code: "KEY_UNWRAP_AUTH_FAILED", HTTPStatus: 422, Domain: "OTA", Meaning: "CEK unwrap authentication failed", DefaultAction: "STOP"},
		"PACKAGE_AUTH_TAG_FAILED":         {Code: "PACKAGE_AUTH_TAG_FAILED", HTTPStatus: 422, Domain: "OTA", Meaning: "AES-GCM authentication failed", DefaultAction: "STOP_NO_WRITE"},
		"V2X_MESSAGE_REPLAY":              {Code: "V2X_MESSAGE_REPLAY", HTTPStatus: 409, Domain: "V2X", Meaning: "Message already observed", DefaultAction: "DROP"},
		"V2X_EVENT_INSUFFICIENT_SUPPORT":  {Code: "V2X_EVENT_INSUFFICIENT_SUPPORT", HTTPStatus: 422, Domain: "V2X", Meaning: "Independent evidence insufficient", DefaultAction: "UNCONFIRMED"},
		"CHAIN_QUORUM_LOST":               {Code: "CHAIN_QUORUM_LOST", HTTPStatus: 503, Domain: "PLATFORM", Meaning: "Besu cannot finalize new state", DefaultAction: "DEGRADED"},
		"EVIDENCE_INCOMPLETE":             {Code: "EVIDENCE_INCOMPLETE", HTTPStatus: 409, Domain: "EVIDENCE", Meaning: "Required evidence object is missing", DefaultAction: "NO_TRUSTED_SETTLEMENT"},
	}}
}

// Lookup returns the error code or an error if unknown.
func (r *ErrorCodeRegistry) Lookup(code string) (ErrorCode, error) {
	c, ok := r.codes[code]
	if !ok {
		return ErrorCode{}, fmt.Errorf("canonical: error code %q not in registry", code)
	}
	return c, nil
}

// Count returns the number of registered error codes.
func (r *ErrorCodeRegistry) Count() int {
	return len(r.codes)
}
