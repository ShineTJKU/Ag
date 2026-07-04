package protocol

// Canonical state constants — see aegisdrive_protocol_contract_v1.md.
//
// These are the authoritative state names for every lifecycle across the
// protocol. Modules MUST use these constants instead of ad-hoc string
// literals so refactors and audits are grep-able.

// EvidenceEvent states — contract §8.2.
const (
	EvidenceStateUploaded   = "UPLOADED"
	EvidenceStatePending    = "PENDING"
	EvidenceStateLocalOnly  = "LOCAL_ONLY"
	EvidenceStateBatching   = "BATCHING"
	EvidenceStateBatched    = "BATCHED"
	EvidenceStateFailed     = "FAILED"
)

// EvidenceBatch states — contract §8.3.
const (
	BatchStateBatched         = "BATCHED"
	BatchStateAnchoring       = "ANCHORING"
	BatchStatePendingReceipt  = "PENDING_RECEIPT"
	BatchStateAnchored        = "ANCHORED"
	BatchStateRetryableFailed = "RETRYABLE_FAILED"
	BatchStateFailed          = "FAILED"
)

// OTA phases — contract §7.2.
const (
	OTAPhaseInit               = "INIT"
	OTAPhaseProfileFetched     = "PROFILE_FETCHED"
	OTAPhaseManifestFetched    = "MANIFEST_FETCHED"
	OTAPhaseManifestVerified   = "MANIFEST_VERIFIED"
	OTAPhaseChunkDownloading   = "CHUNK_DOWNLOADING"
	OTAPhaseChunkVerified      = "CHUNK_VERIFIED"
	OTAPhasePackageReassembled = "PACKAGE_REASSEMBLED"
	OTAPhaseKeyGranted         = "KEY_GRANTED"
	OTAPhaseDecrypted          = "DECRYPTED"
	OTAPhaseInstalled          = "INSTALLED"
	OTAPhaseEvidenceCreated    = "EVIDENCE_CREATED"
	OTAPhaseAnchored           = "ANCHORED"
	OTAPhaseFailed             = "FAILED"
)

// Legacy OTA phase aliases — these are the pre-v1 phase names used by
// gateway_ota_runtime.cpp and OtaProcessPanel.qml. They are kept here so the
// protocol library can normalize them to canonical v1 phases when reading
// ota_progress.json or Qt UI state. The C++/Qt code has NOT been switched to
// canonical names yet — that switch requires a coordinated C++/Qt change and
// is PLANNED for the next round.
//
// LEGACY_COMPAT: do not use these in new code. New code MUST use OTAPhase*
// canonical constants. MapOTAPhaseLegacyAlias translates old → new.
const (
	OTAPhaseLegacyManifestFetch     = "MANIFEST_FETCH"
	OTAPhaseLegacyChunkDownload     = "CHUNK_DOWNLOAD"
	OTAPhaseLegacyPackageReassembly = "PACKAGE_REASSEMBLY"
	OTAPhaseLegacyKeyGrant          = "KEY_GRANT"
	OTAPhaseLegacyDecrypt           = "DECRYPT"
)

// MapOTAPhaseLegacyAlias maps a legacy pre-v1 OTA phase name to the canonical
// v1 phase. Canonical names are returned unchanged. Unknown names are returned
// as-is so unknown future phases surface during review.
//
// This function is the single source of truth for legacy→canonical phase
// translation. The C++ Gateway and Qt UI currently emit legacy names; this
// function allows the Cloud API and workers to accept both until the
// coordinated C++/Qt switch is done.
func MapOTAPhaseLegacyAlias(phase string) string {
	switch phase {
	case OTAPhaseLegacyManifestFetch:
		return OTAPhaseManifestFetched
	case OTAPhaseLegacyChunkDownload:
		return OTAPhaseChunkDownloading
	case OTAPhaseLegacyPackageReassembly:
		return OTAPhasePackageReassembled
	case OTAPhaseLegacyKeyGrant:
		return OTAPhaseKeyGranted
	case OTAPhaseLegacyDecrypt:
		return OTAPhaseDecrypted
	// Already canonical — return unchanged.
	case OTAPhaseInit, OTAPhaseProfileFetched, OTAPhaseManifestFetched,
		OTAPhaseManifestVerified, OTAPhaseChunkDownloading, OTAPhaseChunkVerified,
		OTAPhasePackageReassembled, OTAPhaseKeyGranted, OTAPhaseDecrypted,
		OTAPhaseInstalled, OTAPhaseEvidenceCreated, OTAPhaseAnchored,
		OTAPhaseFailed:
		return phase
	default:
		return phase
	}
}

// V2X service_status — contract §9.3.
const (
	V2XStatusActive               = "ACTIVE"
	V2XStatusActiveWithMonitoring = "ACTIVE_WITH_MONITORING"
	V2XStatusLimited              = "LIMITED"
	V2XStatusIsolated             = "ISOLATED"
	V2XStatusBanned               = "BANNED"
)

// V2X canonical reason_code — contract §9.4. 13 codes.
const (
	V2XReasonConsensusRejected     = "V2X_CONSENSUS_REJECTED"
	V2XReasonDeceptionDetected     = "V2X_DECEPTION_DETECTED"
	V2XReasonReplayAttackDetected  = "REPLAY_ATTACK_DETECTED"
	V2XReasonSpoofingDetected      = "SPOOFING_DETECTED"
	V2XReasonFalseReport           = "FALSE_REPORT"
	V2XReasonTrustScoreTooLow      = "TRUST_SCORE_TOO_LOW"
	V2XReasonSubjectRevoked        = "SUBJECT_REVOKED"
	V2XReasonSubjectBanned         = "SUBJECT_BANNED"
	V2XReasonSubjectIsolated       = "SUBJECT_ISOLATED"
	V2XReasonCandidateTTLExpired   = "CANDIDATE_TTL_EXPIRED"
	V2XReasonThresholdNotMet       = "THRESHOLD_NOT_MET"
	V2XReasonWeightThresholdNotMet = "WEIGHT_THRESHOLD_NOT_MET"
	V2XReasonThresholdConfirmed    = "V2X_THRESHOLD_CONFIRMED"
)

// MapV2XGatewayReasonCode maps a C++ Gateway vehicle-side reason_code to the
// canonical protocol code per contract §9.5. Unknown codes are returned as-is
// so unknown future codes surface during review rather than being silently
// swallowed.
//
// Vehicle-side-only codes (e.g. FRESHNESS_CHECK_FAILED) are returned
// unchanged — they are registered in the protocol but not part of the 13
// cloud reputation codes.
func MapV2XGatewayReasonCode(gatewayCode string) string {
	switch gatewayCode {
	case "REPLAY_DETECTED":
		return V2XReasonReplayAttackDetected
	case "SENDER_REVOKED":
		return V2XReasonSubjectRevoked
	case "SENDER_UNTRUSTED":
		return V2XReasonTrustScoreTooLow
	// Codes already canonical — return unchanged.
	case V2XReasonCandidateTTLExpired,
		V2XReasonThresholdNotMet,
		V2XReasonThresholdConfirmed,
		"FRESHNESS_CHECK_FAILED":
		return gatewayCode
	default:
		return gatewayCode
	}
}

// Digital Key events — contract §10.3.
const (
	DigitalKeyEventGranted          = "DIGITAL_KEY_GRANTED"
	DigitalKeyEventBound            = "DIGITAL_KEY_BOUND"
	DigitalKeyEventAccessAllowed    = "DIGITAL_KEY_ACCESS_ALLOWED"
	DigitalKeyEventAccessDenied     = "DIGITAL_KEY_ACCESS_DENIED"
	DigitalKeyEventExpired          = "DIGITAL_KEY_EXPIRED"
	DigitalKeyEventRevoked          = "DIGITAL_KEY_REVOKED"
	DigitalKeyEventReplayDetected   = "DIGITAL_KEY_REPLAY_DETECTED"
	DigitalKeyEventEvidenceCreated  = "DIGITAL_KEY_EVIDENCE_CREATED"
)

// Command states — contract §11.2.
const (
	CommandStatePending         = "PENDING"
	CommandStateDelivering      = "DELIVERING"
	CommandStateDelivered       = "DELIVERED"
	CommandStateAcked           = "ACKED"
	CommandStateRetryableFailed = "RETRYABLE_FAILED"
	CommandStateFailed          = "FAILED"
	CommandStateTimeout         = "TIMEOUT"
)
