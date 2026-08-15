package evidencev29

// evidence_record.go — the public EvidenceRecord (V2.9.1 §43) and the local
// evidence hash chain (§43.1). This is the "公共 EvidenceRecord / 本地证据链"
// deliverable of WP6.
//
// Field layout mirrors §43 exactly. event_hash is defined (§43.1) as
//
//	event_hash = H("AEGIS:EVIDENCE:v2" || canonical_record_without_signature)
//
// where canonical_record_without_signature is the deterministic, length-prefixed
// encoding of every field EXCEPT the signature. Each record references the
// previous record's event_hash so a verifier can walk the chain back to genesis
// (§63.5 #107 local evidence chain crosses restart). This struct is a pure,
// deterministic library value: an evidence service persists its plain fields to
// the evidence_record table and can always re-derive event_hash on a fresh
// process, which is what makes the chain restart-continuous without storing
// derived state.

// EvidenceOperationType enumerates the operation this evidence belongs to.
type EvidenceOperationType string

const (
	OpDigitalKeyUnlock EvidenceOperationType = "DIGITAL_KEY_UNLOCK"
	OpOTAUpgrade       EvidenceOperationType = "OTA_UPGRADE"
	OpV2XMessage       EvidenceOperationType = "V2X_MESSAGE"
)

// EvidenceRecord mirrors V2.9.1 §43.1 EvidenceRecord.
type EvidenceRecord struct {
	EvidenceID           string // bytes32
	OperationID          string // bytes32
	OperationType        EvidenceOperationType
	EvidenceType         string
	ActorSubjectID       string // bytes32
	ActorBindingID       string // bytes32
	CapabilityType       string
	CapabilityEpoch      uint64
	OperationIndex       uint64
	VehicleID            string
	GatewayBindingID     string
	TargetScopeHash      string
	V2XPseudonymEpochID  string
	V2XMessageID         string
	V2XEventID           string
	PayloadHash          string
	PreviousEvidenceHash string
	LocalCounter         uint64
	SecureTime           uint64
	Signature            string
}

// eventHashParts returns the ordered byte parts of the canonical record WITHOUT
// the signature, so event_hash = H("AEGIS:EVIDENCE:v2" || those parts). The
// fixed field order makes the digest platform-independent.
func (e *EvidenceRecord) eventHashParts() [][]byte {
	return [][]byte{
		[]byte(e.EvidenceID), []byte(e.OperationID), []byte(string(e.OperationType)),
		[]byte(e.EvidenceType), []byte(e.ActorSubjectID), []byte(e.ActorBindingID),
		[]byte(e.CapabilityType), u64(e.CapabilityEpoch), u64(e.OperationIndex),
		[]byte(e.VehicleID), []byte(e.GatewayBindingID), []byte(e.TargetScopeHash),
		[]byte(e.V2XPseudonymEpochID), []byte(e.V2XMessageID), []byte(e.V2XEventID),
		[]byte(e.PayloadHash), []byte(e.PreviousEvidenceHash), u64(e.LocalCounter),
		u64(e.SecureTime),
	}
}

// EventHash computes the §43.1 event hash. Fail-closed: a record missing the
// mandatory identity fields yields an error rather than a partial digest.
// NAMESPACE (docs/protocols/EVENT_HASH_NAMESPACE.md): **EvidenceRecordHashV1** —
// distinct from EvidenceEventHashV1 (evidence_events 7-field formula).
func (e *EvidenceRecord) EventHash() (string, error) {
	if e == nil {
		return "", ErrNilEvidence
	}
	if e.EvidenceID == "" || e.OperationID == "" || e.EvidenceType == "" || e.PayloadHash == "" {
		return "", ErrIncompleteEvidence
	}
	return h256Hex("AEGIS:EVIDENCE:v2", e.eventHashParts()...), nil
}

// EvidenceRecordHashV1 is the namespaced canonical entry point for the §43.1
// AEGIS:EVIDENCE:v2 formula (docs/protocols/EVENT_HASH_NAMESPACE.md).
// Identical to EventHash — the algorithm is unchanged.
func (e *EvidenceRecord) EvidenceRecordHashV1() (string, error) {
	return e.EventHash()
}

// AppendToChain links this record to the supplied previous event hash and
// recomputes EventHash. It returns the new event hash. The previous chain hash
// is bound into the digest so tampering with history is detected by any
// downstream verifier (§63.5 #107 continuity).
func (e *EvidenceRecord) AppendToChain(previousEventHash string) (string, error) {
	if previousEventHash == "" {
		previousEventHash = zeroHex
	}
	e.PreviousEvidenceHash = previousEventHash
	return e.EventHash()
}

// Chain integrity errors (fail-closed on incomplete/nil evidence).
var (
	ErrNilEvidence        = errEvidence("evidencev29: nil evidence record")
	ErrIncompleteEvidence = errEvidence("evidencev29: evidence record missing mandatory identity fields")
)

type errEvidence string

func (e errEvidence) Error() string { return string(e) }
