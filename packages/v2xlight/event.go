package v2xlight

import "fmt"

// event.go implements the multi-source event loop: EventClaim, ObservationReceipt
// with deduplication, and EventSettlement (§35-§38, §40.4).
//
// Acceptance mappings (06 V-V2X):
//   - "Crypto/Plausibility/Event分离" → an event becomes *confirmed* only via
//     independent observations and settlement, never by a single crypto-valid message.
//   - "support_count自报无效"        → sender self-reported support_count is NEVER
//     accepted as the final support number (it is ignored / V2X_SUPPORT_SELF_REPORTED_UNTRUSTED).
//   - "Observer去重"                → duplicate observer (same pseudonym, same
//     allocation, same RSU) is deduplicated and does not add support.
//   - "Allocation级去重"            → observers sharing one allocation within an
//     event window count once (pseudonym rotation cannot inflate support).
//   - "Sybil 和 fork"               → simultaneous-pseudonym excess / collusive
//     support / index-reuse / revoked-sender activity produce conflict records.
//   - "标准互操作BLOCKED状态"        → event correlation works on simulated
//     adapters only; real standard interop stays BLOCKED.

// V2XEventClaim (§35.2).
type V2XEventClaim struct {
	EventID                     string
	EventType                   string
	OriginMessageID             string
	OriginPseudonymEpochID      string
	EventTimeWindowStart        uint64
	EventTimeWindowEnd          uint64
	GeographicRegionHash        string
	EventPayloadHash            string
	RequiredObservationPolicyID string
	Status                      EventClaimStatus
	// SelfReportedSupport is the legacy field an attacker can inflate. The system
	// MUST treat it as untrusted (§35.1, V-V2X "support_count自报无效").
	SelfReportedSupport   uint32
	SelfReportedThreshold uint32
}

// V2XObservationReceipt (§35.3).
type V2XObservationReceipt struct {
	ObservationID                string
	EventID                      string
	ObserverType                 ObserverType
	ObserverPseudonymID          string
	ObserverPseudonymEpochID     string
	ObserverAllocationID         string // used for allocation-level dedup
	ObservationTime              uint64
	GeographicContextHash        string
	SensorContextHash            string
	ObservationResult            ObservationResult
	ConfidenceBucket             uint8
	SourceIndependenceCommitment string
	EvidencePayloadHash          string
	PreviousEvidenceHash         string
	Signature                    []byte
}

// ObservationPolicy configures how many distinct observers are needed for
// confirmation and which dedup invariants must hold.
type ObservationPolicy struct {
	MinDistinctSupport  uint32
	ContradictionWeight int
	// require distinct allocations -> observers from the same allocation count once.
	RequireAllocationDistinct bool
}

// DefaultObservationPolicy is conservative.
func DefaultObservationPolicy() ObservationPolicy {
	return ObservationPolicy{MinDistinctSupport: 3, ContradictionWeight: -1, RequireAllocationDistinct: true}
}

// EventCorrelator accumulates observations for an event and produces a settlement.
type EventCorrelator struct {
	claim        *V2XEventClaim
	policy       ObservationPolicy
	observations []*V2XObservationReceipt
	// dedup sets
	seenObserverPseudonym map[string]bool // observer_pseudonym_epoch_id
	seenAllocation        map[string]bool // allocation_id within window
	seenRSU               map[string]bool // observer_pseudonym_id for RSU
	seenObservationID     map[string]bool
}

func NewEventCorrelator(claim *V2XEventClaim, policy ObservationPolicy) (*EventCorrelator, error) {
	if claim == nil || claim.EventID == "" {
		return nil, fmt.Errorf("v2xlight: claim required")
	}
	return &EventCorrelator{
		claim: claim, policy: policy,
		seenObserverPseudonym: map[string]bool{},
		seenAllocation:        map[string]bool{},
		seenRSU:               map[string]bool{},
		seenObservationID:     map[string]bool{},
	}, nil
}

// AddObservation ingests a receipt. Returns (accepted, reason) where reason "OK"
// means it was counted; otherwise the dedup reason. A duplicate observer,
// duplicate RSU, or duplicate allocation (when required distinct) is rejected and
// does NOT add support (V-V2X "Observer去重" / "Allocation级去重").
func (ec *EventCorrelator) AddObservation(o *V2XObservationReceipt, now uint64) (bool, string) {
	if o == nil || o.EventID != ec.claim.EventID {
		return false, "EVENT_MISMATCH"
	}
	if o.ObservationTime < ec.claim.EventTimeWindowStart || o.ObservationTime > ec.claim.EventTimeWindowEnd {
		return false, "OUTSIDE_WINDOW"
	}
	if ec.seenObservationID[o.ObservationID] {
		return false, "OBSERVER_DUPLICATE"
	}
	// Allocation-level dedup: multiple pseudonym epochs from the same allocation
	// within one event window count as a single source (pseudonym rotation cannot
	// inflate support). Conditionally enforced per policy.
	if ec.policy.RequireAllocationDistinct && o.ObserverAllocationID != "" {
		if ec.seenAllocation[o.ObserverAllocationID] {
			return false, "ALLOCATION_DUPLICATE"
		}
	}
	// Observer-level dedup by pseudonym epoch.
	if ec.seenObserverPseudonym[o.ObserverPseudonymEpochID] {
		return false, "OBSERVER_DUPLICATE"
	}
	// RSU dedup: one RSU reports once.
	if o.ObserverType == ObserverRSU && ec.seenRSU[o.ObserverPseudonymID] {
		return false, "OBSERVER_DUPLICATE"
	}
	// commit
	ec.seenObservationID[o.ObservationID] = true
	ec.seenObserverPseudonym[o.ObserverPseudonymEpochID] = true
	if o.ObserverAllocationID != "" {
		ec.seenAllocation[o.ObserverAllocationID] = true
	}
	if o.ObserverType == ObserverRSU {
		ec.seenRSU[o.ObserverPseudonymID] = true
	}
	ec.observations = append(ec.observations, o)
	return true, "OK"
}

// DistinctSupport is the final support count computed from *deduplicated*
// independent observers. It never includes the sender's self-reported value.
func (ec *EventCorrelator) DistinctSupport() int {
	n := 0
	for _, o := range ec.observations {
		if o.ObservationResult == ObserveSupport {
			n++
		}
	}
	return n
}

// Contradictions counts CONTRADICT observations.
func (ec *EventCorrelator) Contradictions() int {
	n := 0
	for _, o := range ec.observations {
		if o.ObservationResult == ObserveContradict {
			n++
		}
	}
	return n
}

// ObservationSetRoot is a deterministic Merkle-style commitment over the
// accepted, deduplicated observation receipts.
func (ec *EventCorrelator) ObservationSetRoot() string {
	leaves := make([][]byte, 0, len(ec.observations))
	for _, o := range ec.observations {
		leaves = append(leaves, []byte(h256("AEGIS:V2X:OBSERVATION:v1",
			[]byte(o.ObservationID), []byte(o.EventID), []byte(o.ObserverPseudonymEpochID),
			[]byte(o.ObserverAllocationID), []byte(string(o.ObservationResult)),
			[]byte{byte(o.ConfidenceBucket)})))
	}
	return merkleRoot("AEGIS:V2X:OBSERVATION:NODE:v1", leaves)
}

func merkleRoot(prefix string, leaves [][]byte) string {
	if len(leaves) == 0 {
		return h256(prefix, []byte{0})
	}
	cur := leaves
	for len(cur) > 1 {
		var next [][]byte
		for i := 0; i < len(cur); i += 2 {
			if i+1 < len(cur) {
				next = append(next, []byte(h256(prefix, cur[i], cur[i+1])))
			} else {
				next = append(next, cur[i])
			}
		}
		cur = next
	}
	return h256(prefix, cur[0])
}

// Settle computes the final settlement result (Crypto≠Event separation; final
// support counts only from deduplicated observers). The sender's
// SelfReportedSupport is ignored entirely (§35.1, VX-04).
func (ec *EventCorrelator) Settle(now uint64) (*V2XEventSettlementBundle, error) {
	if now > ec.claim.EventTimeWindowEnd {
		// late settlement
		return nil, fmt.Errorf("v2xlight: event window closed")
	}
	distinct := ec.DistinctSupport()
	contra := ec.Contradictions()
	bundle := &V2XEventSettlementBundle{
		SettlementBundleID:       h256("AEGIS:V2X:SETTLEMENT:v1", []byte(ec.claim.EventID)),
		EventID:                  ec.claim.EventID,
		OriginMessageHash:        ec.claim.OriginMessageID,
		OriginPseudonymEpochID:   ec.claim.OriginPseudonymEpochID,
		ObservationReceiptRoot:   ec.ObservationSetRoot(),
		DeduplicatedObserverRoot: merkleRoot("AEGIS:V2X:OBSERVER:v1", observerKeys(ec.observations)),
		SupportCountFinal:        uint32(distinct),
		ContradictionCountFinal:  uint32(contra),
		PolicyVersion:            1,
		ProvisionalResult:        "PROVISIONAL",
		SubmittedAt:              now,
	}
	// provisional result (§38.2) — a single crypto-valid message is never enough;
	// confirmation requires the policy threshold of distinct observers.
	switch {
	case contra >= 1 && uint32(contra) >= ec.policy.MinDistinctSupport:
		bundle.ProvisionalResult = string(SettledConflicted)
	case distinct >= int(ec.policy.MinDistinctSupport) && contra > 0:
		bundle.ProvisionalResult = string(SettledConfirmedWarning)
	case distinct >= int(ec.policy.MinDistinctSupport):
		bundle.ProvisionalResult = string(SettledConfirmed)
	case distinct >= 1:
		bundle.ProvisionalResult = string(SettledUnconfirmed)
	default:
		bundle.ProvisionalResult = string(SettledEvidenceIncomplete)
	}
	return bundle, nil
}

func observerKeys(obs []*V2XObservationReceipt) [][]byte {
	out := make([][]byte, 0, len(obs))
	for _, o := range obs {
		out = append(out, []byte(o.ObserverPseudonymEpochID))
	}
	return out
}

// V2XEventSettlementBundle (§38.1).
type V2XEventSettlementBundle struct {
	SettlementBundleID         string
	EventID                    string
	OriginMessageHash          string
	OriginPseudonymEpochID     string
	ObservationReceiptRoot     string
	DeduplicatedObserverRoot   string
	SupportCountFinal          uint32
	ContradictionCountFinal    uint32
	SpatialConsistencyHash     string
	TemporalConsistencyHash    string
	InfrastructureEvidenceRoot string
	PseudonymConflictRoot      string
	RevocationTimelineRoot     string
	EvidenceMerkleRoot         string
	PolicyVersion              uint32
	ProvisionalResult          string
	SubmittedAt                uint64
}
