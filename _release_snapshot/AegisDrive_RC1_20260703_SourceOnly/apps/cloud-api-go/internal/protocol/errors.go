package protocol

// Canonical error codes — see aegisdrive_protocol_contract_v1.md §12.
//
// All error responses across Cloud API and Gateway MUST use these codes.
// Free-text error messages are allowed in the "message" field, but the
// "code" field MUST be one of these constants so the frontend / Qt / audit
// layer can branch on it without parsing prose.
const (
	ErrProfileNotActive            = "PROFILE_NOT_ACTIVE"
	ErrPublicKeyConflict            = "PUBLIC_KEY_CONFLICT"
	ErrGatewayIDConflict            = "GATEWAY_ID_CONFLICT"
	ErrGatewayPublicKeyMismatch     = "GATEWAY_PUBLIC_KEY_MISMATCH"
	ErrProofOfPossessionFailed      = "PROOF_OF_POSSESSION_FAILED"
	ErrSignatureInvalid             = "SIGNATURE_INVALID"
	ErrNonceReplay                  = "NONCE_REPLAY"
	ErrVehicleRevoked               = "VEHICLE_REVOKED"
	ErrTrustRestricted              = "TRUST_RESTRICTED"
	ErrV2XParticipationDenied       = "V2X_PARTICIPATION_DENIED"
	ErrDigitalKeyExpired            = "DIGITAL_KEY_EXPIRED"
	ErrDigitalKeyRevoked            = "DIGITAL_KEY_REVOKED"
	ErrOTAManifestInvalid           = "OTA_MANIFEST_INVALID"
	ErrOTAHashMismatch              = "OTA_HASH_MISMATCH"
	ErrEvidenceHashChainBroken      = "EVIDENCE_HASH_CHAIN_BROKEN"
	ErrAnchorReceiptPending         = "ANCHOR_RECEIPT_PENDING"
	ErrChainUnavailable             = "CHAIN_UNAVAILABLE"

	// P2-1: Authorization lifecycle + operational error codes added during the
	// engineering closure pass. These are referenced by handlers, workers, and
	// the Gateway so error branching does not depend on parsing prose.
	ErrIdentityMismatch                 = "IDENTITY_MISMATCH"
	ErrVehicleIDMismatch                = "VEHICLE_ID_MISMATCH"
	ErrGatewayIDMismatch                = "GATEWAY_ID_MISMATCH"
	ErrClientSelfReportedAuthorization  = "CLIENT_SELF_REPORTED_AUTHORIZATION"
	ErrOTAGrantNotFound                 = "OTA_GRANT_NOT_FOUND"
	ErrOTAGrantExpired                  = "OTA_GRANT_EXPIRED"
	ErrOTAGrantRevoked                  = "OTA_GRANT_REVOKED"
	ErrBindingRevoked                   = "BINDING_REVOKED"
	ErrRateLimited                      = "RATE_LIMITED"
	ErrCommandPlanned                   = "COMMAND_PLANNED"
)

// ErrorResponse is the unified error envelope per contract §12.
type ErrorResponse struct {
	Code           string `json:"code"`
	Message        string `json:"message"`
	Reason         string `json:"reason"`
	CorrelationID  string `json:"correlation_id"`
	Remediation    string `json:"remediation"`
}
