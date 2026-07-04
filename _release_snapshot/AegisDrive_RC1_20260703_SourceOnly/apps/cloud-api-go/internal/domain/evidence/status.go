package evidence

// EvidenceAnchorStatus defines all valid anchor status values for evidence events and batches.
type EvidenceAnchorStatus string

const (
	AnchorStatusLocalOnly            EvidenceAnchorStatus = "LOCAL_ONLY"
	AnchorStatusPendingUpload        EvidenceAnchorStatus = "PENDING_UPLOAD"
	AnchorStatusUploaded             EvidenceAnchorStatus = "UPLOADED"
	AnchorStatusPending              EvidenceAnchorStatus = "PENDING"
	AnchorStatusBatched              EvidenceAnchorStatus = "BATCHED"
	AnchorStatusTXSubmitted          EvidenceAnchorStatus = "TX_SUBMITTED"
	AnchorStatusPendingReceipt       EvidenceAnchorStatus = "PENDING_RECEIPT"
	AnchorStatusAnchored             EvidenceAnchorStatus = "ANCHORED"
	AnchorStatusFailed               EvidenceAnchorStatus = "FAILED"
	AnchorStatusChainUnavailable     EvidenceAnchorStatus = "CHAIN_UNAVAILABLE"
	AnchorStatusPendingReceiptTimeout EvidenceAnchorStatus = "PENDING_RECEIPT_TIMEOUT"
	AnchorStatusHashChainBroken      EvidenceAnchorStatus = "HASH_CHAIN_BROKEN"
	AnchorStatusMockOnly             EvidenceAnchorStatus = "MOCK_ONLY"
)

// IsTerminal returns true for statuses that represent a final state.
func (s EvidenceAnchorStatus) IsTerminal() bool {
	switch s {
	case AnchorStatusAnchored, AnchorStatusFailed, AnchorStatusHashChainBroken,
		AnchorStatusChainUnavailable, AnchorStatusPendingReceiptTimeout:
		return true
	default:
		return false
	}
}

// IsPending returns true for statuses that represent an in-progress state.
func (s EvidenceAnchorStatus) IsPending() bool {
	switch s {
	case AnchorStatusPending, AnchorStatusPendingUpload, AnchorStatusBatched,
		AnchorStatusTXSubmitted, AnchorStatusPendingReceipt:
		return true
	default:
		return false
	}
}

// BindingStatus defines all valid binding status values.
type BindingStatus string

const (
	BindingStatusWaitingGateway       BindingStatus = "WAITING_GATEWAY"
	BindingStatusPendingChain         BindingStatus = "PENDING_CHAIN"
	BindingStatusPendingReceipt       BindingStatus = "PENDING_RECEIPT"
	BindingStatusActive               BindingStatus = "ACTIVE"
	BindingStatusSuspended            BindingStatus = "SUSPENDED"
	BindingStatusFailed               BindingStatus = "FAILED"
	BindingStatusRevoked              BindingStatus = "REVOKED"
	BindingStatusChainUnavailable     BindingStatus = "CHAIN_UNAVAILABLE"
	BindingStatusProfileStale         BindingStatus = "PROFILE_STALE"
	BindingStatusCloudProfileUnavailable BindingStatus = "CLOUD_PROFILE_UNAVAILABLE"
)

// IsTerminal returns true for binding statuses that represent a final state.
// REVOKED is terminal (no recovery); FAILED is terminal (re-enrollment required).
func (s BindingStatus) IsTerminal() bool {
	switch s {
	case BindingStatusRevoked, BindingStatusFailed:
		return true
	default:
		return false
	}
}

// IsActive returns true only for the ACTIVE status — the only status under
// which a binding may send evidence / telemetry / v2x / digital-key traffic.
func (s BindingStatus) IsActive() bool {
	return s == BindingStatusActive
}

// IsValidBindingTransition reports whether transitioning from `from` to `to`
// is permitted by the binding lifecycle state machine:
//
//	WAITING_GATEWAY -> PENDING_CHAIN -> ACTIVE -> SUSPENDED -> REVOKED
//	                                  \-> FAILED      \-> REVOKED
//	                                  \-> CHAIN_UNAVAILABLE -> PENDING_CHAIN
//	SUSPENDED -> ACTIVE (recovery)
//
// Terminal states (REVOKED, FAILED) have no outgoing transitions.
func IsValidBindingTransition(from, to BindingStatus) bool {
	if from.IsTerminal() {
		return false
	}
	allowed := map[BindingStatus][]BindingStatus{
		BindingStatusWaitingGateway: {
			BindingStatusPendingChain, BindingStatusFailed,
		},
		BindingStatusPendingChain: {
			BindingStatusActive, BindingStatusPendingReceipt,
			BindingStatusChainUnavailable, BindingStatusFailed,
		},
		BindingStatusPendingReceipt: {
			BindingStatusActive, BindingStatusFailed,
		},
		BindingStatusChainUnavailable: {
			BindingStatusPendingChain, BindingStatusFailed,
		},
		BindingStatusActive: {
			BindingStatusSuspended, BindingStatusRevoked,
			BindingStatusProfileStale, BindingStatusCloudProfileUnavailable,
		},
		BindingStatusSuspended: {
			BindingStatusActive, BindingStatusRevoked,
		},
		BindingStatusProfileStale: {
			BindingStatusActive, BindingStatusSuspended, BindingStatusRevoked,
		},
		BindingStatusCloudProfileUnavailable: {
			BindingStatusActive, BindingStatusSuspended, BindingStatusRevoked,
		},
	}
	for _, valid := range allowed[from] {
		if to == valid {
			return true
		}
	}
	return false
}

// OTAStatus defines all valid OTA status values.
type OTAStatus string

const (
	OTAStatusPending              OTAStatus = "PENDING"
	OTAStatusPulledByGateway      OTAStatus = "PULLED_BY_GATEWAY"
	OTAStatusVerifying            OTAStatus = "VERIFYING"
	OTAStatusDenied               OTAStatus = "DENIED"
	OTAStatusInstalling           OTAStatus = "INSTALLING"
	OTAStatusInstalled            OTAStatus = "INSTALLED"
	OTAStatusFailed               OTAStatus = "FAILED"
	OTAStatusSimulatorUnavailable OTAStatus = "SIMULATOR_UNAVAILABLE"
	OTAStatusPendingPolicy        OTAStatus = "PENDING_POLICY"
)

// DigitalKeyDecision defines digital key policy outcomes.
type DigitalKeyDecision string

const (
	DKDecisionAllow               DigitalKeyDecision = "ALLOW"
	DKDecisionDeny                DigitalKeyDecision = "DENY"
	DKDecisionActionFailed        DigitalKeyDecision = "ACTION_FAILED"
	DKDecisionSimulatorUnavailable DigitalKeyDecision = "SIMULATOR_UNAVAILABLE"
)

// V2XStatus defines V2X candidate pool status values.
type V2XStatus string

const (
	V2XStatusCandidate V2XStatus = "CANDIDATE"
	V2XStatusConfirmed V2XStatus = "CONFIRMED"
	V2XStatusRejected  V2XStatus = "REJECTED"
	V2XStatusExpired   V2XStatus = "EXPIRED"
)
