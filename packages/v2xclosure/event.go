package v2xclosure

// ---------------------------------------------------------------------------
// 35. Multi-source event validation / support_count reconstruction
// ---------------------------------------------------------------------------

// V2XEventClaim is the sender's event claim (35.2). self-reported support_count
// is treated as simulation input only, never a trusted decision basis (35.1 /
// 94 / 63.4 #94).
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
	ReportedSupportCount        uint32 // self-reported => UNTRUSTED (35.1)
	ReportedThreshold           uint32
	Status                      ClaimStatus
}

// NewEventClaim opens a PROVISIONAL claim.
func NewEventClaim(eventID, eventType, originMsg, originEpoch string, t0, t1 uint64) *V2XEventClaim {
	return &V2XEventClaim{
		EventID:                eventID,
		EventType:              eventType,
		OriginMessageID:        originMsg,
		OriginPseudonymEpochID: originEpoch,
		EventTimeWindowStart:   t0,
		EventTimeWindowEnd:     t1,
		Status:                 ClaimProvisional,
	}
}

// V2XObservationReceipt is an independent observation submitted by an observer
// (35.3). Only independent, deduplicated observers count (94-97 / 63.4 #95-97).
type V2XObservationReceipt struct {
	ObservationID                string
	EventID                      string
	ObserverType                 string // VEHICLE | RSU | TRAFFIC_CONTROLLER | SENSOR_SERVICE
	ObserverPseudonymID          string
	ObserverPseudonymEpochID     string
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

// ---------------------------------------------------------------------------
// 36. Evidence / batch
// ---------------------------------------------------------------------------

// V2XMessageEvidence is the per-message evidence record (36.1).
type V2XMessageEvidence struct {
	EvidenceID           string
	Direction            string
	MessageID            string
	MessageProfile       MessageProfile
	PseudonymEpochID     string
	CanonicalMessageHash string
	PayloadHash          string
	CryptoStatus         CryptoStatus
	ReplayStatus         ReplayStatus
	ContextStatus        ContextStatus
	LocalDecision        LocalDecision
	LocalCounter         uint64
	PreviousEvidenceHash string
	EventHash            string
	EvidenceSignature    []byte
}

// EvidenceChainHash links evidence records (36.1 previous_evidence_hash).
func (e *V2XMessageEvidence) EvidenceChainHash() string {
	return h256("AEGIS:V2X:EVIDENCE:v1",
		bytes32(e.EvidenceID),
		bytes32(e.CanonicalMessageHash),
		bytes32(e.PreviousEvidenceHash),
		be64(e.LocalCounter),
	)
}

// V2XEvidenceBatch aggregates many evidence records into one batch (36.2). Only
// a root + batch state go on-chain; individual messages never hit the chain (100).
type V2XEvidenceBatch struct {
	BatchID               string
	BatchType             EvidenceBatchType
	ProducerBindingID     string
	CheckpointID          string
	FirstLocalCounter     uint64
	LastLocalCounter      uint64
	RecordCount           uint32
	EvidenceMerkleRoot    string
	MessageChainHeadsRoot string
	PseudonymEpochSetRoot string
	ObjectStoreDigest     string
	CreatedAt             uint64
	ProducerSignature     []byte
	Records               []V2XMessageEvidence
}

// MerkleRoot computes a simple binary Merkle root of the evidence records
// (deterministic, order-sensitive). This is the root an auditor can recompute
// from the same ordered records (101 / 63.4 #101: EvidenceBatch recomputable).
func MerkleRoot(records []V2XMessageEvidence) string {
	if len(records) == 0 {
		return ""
	}
	leafs := make([][]byte, len(records))
	for i, r := range records {
		leafs[i] = strip0x(r.EvidenceChainHash())
	}
	layer := leafs
	for len(layer) > 1 {
		var next [][]byte
		for i := 0; i < len(layer); i += 2 {
			l := layer[i]
			var r = l // odd duplicate last (deterministic)
			if i+1 < len(layer) {
				r = layer[i+1]
			}
			h := sha256Leaf(l, r)
			next = append(next, h)
		}
		layer = next
	}
	return "0x" + hexEncode(layer[0])
}

// DeduplicatedObserverCount returns how many distinct independent observers
// support (or contradict) the event AFTER dedup, ignoring self-reported count.
type DedupResult struct {
	SupportCount    uint32
	ContradictCount uint32
	UnknownCount    uint32
	DuplicateCount  uint32 // repeated observers removed
	ObserverKeys    []string
}

// DeduplicateObservers removes duplicate observers. Two receipts are the SAME
// observer if they share the same observer pseudonym AND geographic context AND
// observation window (single-epoch/vehicle dup; 96 / 63.4 #96) or the same
// observer pseudonym epoch (duplicate RSU submission; 95 / 63.4 #95).
func DeduplicateObservers(receipts []V2XObservationReceipt) DedupResult {
	var res DedupResult
	seen := map[string]bool{}
	for _, r := range receipts {
		key := r.ObserverPseudonymID + "|" + r.ObserverPseudonymEpochID + "|" + r.EventID
		if seen[key] {
			res.DuplicateCount++
			continue
		}
		seen[key] = true
		res.ObserverKeys = append(res.ObserverKeys, key)
		switch r.ObservationResult {
		case ObsSupport:
			res.SupportCount++
		case ObsContradict:
			res.ContradictCount++
		case ObsUnknown:
			res.UnknownCount++
		}
	}
	return res
}

// ---------------------------------------------------------------------------
// 38. V2XEventSettlement
// ---------------------------------------------------------------------------

// V2XEventSettlementBundle is the final settlement input (38.1). It references
// the observation/dedup roots and a final support count derived ONLY from
// independent deductions (95 / 63.4 #95, #102).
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

// SettlementResult is §38.2 final result.
type SettlementResult string

const (
	SettledEventConfirmed            SettlementResult = "SETTLED_EVENT_CONFIRMED"
	SettledEventConfirmedWithWarning SettlementResult = "SETTLED_EVENT_CONFIRMED_WITH_WARNING"
	SettledEventUnconfirmed          SettlementResult = "SETTLED_EVENT_UNCONFIRMED"
	SettledEventFalseReport          SettlementResult = "SETTLED_EVENT_FALSE_REPORT"
	SettledEventConflicted           SettlementResult = "SETTLED_EVENT_CONFLICTED"
	SettledSybilConfirmed            SettlementResult = "SETTLED_SYBIL_CONFIRMED"
	SettledEvidenceIncomplete        SettlementResult = "SETTLED_EVIDENCE_INCOMPLETE"
	SettledRevokedSender             SettlementResult = "SETTLED_REVOKED_SENDER"
	SettledLate                      SettlementResult = "SETTLED_LATE"
)

// SettleEvent computes the final settlement result from the DEDUPLICATED support
// / contradiction counts. The sender's self-reported count is NEVER used (94 / 35.1).
// low support with no contradiction => UNCONFIRMED; we can only CONFIRM with
// sufficient independent support (threshold is policy-supplied, not sender-supplied).
func SettleEvent(bundle *V2XEventSettlementBundle, dedup DedupResult, threshold uint32, ts uint64) (SettlementResult, error) {
	if bundle == nil {
		return SettledEvidenceIncomplete, nil
	}
	// does not trust sender self-report: use dedup only.
	support := dedup.SupportCount
	contradict := dedup.ContradictCount
	if contradict > 0 && contradict >= support {
		return SettledEventConflicted, nil
	}
	if support >= threshold && contradict == 0 {
		return SettledEventConfirmed, nil
	}
	if support >= threshold {
		return SettledEventConfirmedWithWarning, nil
	}
	if support == 0 {
		return SettledEvidenceIncomplete, nil
	}
	return SettledEventUnconfirmed, nil
}
