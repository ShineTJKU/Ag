// compliance.go implements ComplianceTraceRecord (preview.md §81.5) and the
// CR-AT-011 hard rule: compliance MUST stay UNASSESSED until a formal,
// evidence-backed per-clause trace and verification exist.
//
// 06 V-PRIVACY-COMPLIANCE "ComplianceTrace状态不得虚报" is enforced here: no
// caller can fabricate a higher assessment_status than the provided evidence /
// verification roots justify. The chain anchors ComplianceTraceRecord digests
// (immutability) but is never an authentication/assessment substitute.
package taplus

import "fmt"

// ComplianceTraceRecord is a per-clause traceability record for an external
// standard / regulation (preview.md §81.5).
type ComplianceTraceRecord struct {
	TraceID          string           `json:"trace_id"`
	SourceStandard   string           `json:"source_standard"`
	EditionVersion   string           `json:"edition_or_version"`
	ClauseID         string           `json:"clause_id"`
	Applicability    Applicability    `json:"applicability"`
	RequirementID    string           `json:"requirement_id"`
	DesignObjectRoot string           `json:"design_object_root"`
	TestCaseRoot     string           `json:"test_case_root"`
	EvidenceRoot     string           `json:"evidence_root"`
	AssessmentStatus AssessmentStatus `json:"assessment_status"`
}

// ComplianceFormatError is returned when a compliance claim cannot be
// substantiated by the supplied design/test/evidence roots. This enforces the
// "ComplianceTrace状态不得虚报" invariant.
type ComplianceFormatError struct {
	Reason string
}

func (e *ComplianceFormatError) Error() string {
	return "compliance: " + e.Reason
}

// NewComplianceTraceRecord constructs a verified trace record. Rules:
//
//   - new records ALWAYS start at UNASSESSED (cold start).
//   - AssessmentStatus may only be advanced by an explicit AdvanceAssessment
//     call that requires the {design_root, test_root, evidence_root} the caller
//     claims to be present for that stage. Evidence must be present before any
//     stage beyond UNASSESSED can be claimed.
func NewComplianceTraceRecord(source, edition, clause string, applicability Applicability) (*ComplianceTraceRecord, error) {
	if source == "" {
		return nil, fmt.Errorf("compliance: source_standard must be non-empty")
	}
	if clause == "" {
		return nil, fmt.Errorf("compliance: clause_id must be non-empty")
	}
	if !ValidApplicability(applicability) {
		return nil, fmt.Errorf("compliance: invalid applicability %q", applicability)
	}
	tid := HashOfCanonical("trace", source, edition, clause, string(applicability))
	return &ComplianceTraceRecord{
		TraceID:          tid,
		SourceStandard:   source,
		EditionVersion:   edition,
		ClauseID:         clause,
		Applicability:    applicability,
		RequirementID:    HashOfCanonical("req", source, edition, clause),
		DesignObjectRoot: "",
		TestCaseRoot:     "",
		EvidenceRoot:     "",
		AssessmentStatus: StatusUnassessed,
	}, nil
}

// AdvanceAssessment moves a trace record to a strict-stronger assessment state.
//
// Semantics (strict monotonic, fail-closed):
//
//	UNASSESSED -> DESIGNED     requires a design_object_root
//	DESIGNED   -> IMPLEMENTED  requires design + implementation reference
//	                           (state equality to IMPLEMENTED needs test_root +
//	                           evidence_root)
//	IMPLEMENTED-> VERIFIED     requires design + test + evidence roots
//	VERIFIED   -> EXTERNALLY_ASSESSED  only via external attestation object
//	                                   (evidence_root mandatory)
//
// Downgrades are NOT permitted here; correction of an erroneous trace is a
// governance action and must go through the correction/Reversal path (dispute).
func (r *ComplianceTraceRecord) AdvanceAssessment(next AssessmentStatus) error {
	if !validAssessmentStatus(next) {
		return &ComplianceFormatError{"invalid assessment status " + string(next)}
	}
	if r.Applicability == ApplicabilityNotApplicable {
		return &ComplianceFormatError{"a NOT_APPLICABLE clause must remain UNASSESSED (no claim made)"}
	}
	order := map[AssessmentStatus]int{
		StatusUnassessed: 0, StatusDesigned: 1, StatusImplemented: 2,
		StatusVerified: 3, StatusExternalAssessed: 4,
	}
	cur, nextI := order[r.AssessmentStatus], order[next]
	if nextI <= cur {
		return &ComplianceFormatError{"assessment may only advance monotonically; downgrade rejected"}
	}
	// Stage requirements: advancing requires the corresponding object references.
	designPresent := r.DesignObjectRoot != ""
	testPresent := r.TestCaseRoot != ""
	evidencePresent := r.EvidenceRoot != ""
	switch next {
	case StatusDesigned:
		if !designPresent {
			return &ComplianceFormatError{"cannot claim DESIGNED without a design_object_root"}
		}
	case StatusImplemented:
		if !designPresent {
			return &ComplianceFormatError{"cannot claim IMPLEMENTED without a design_object_root"}
		}
		// Implementation claim additionally requires a test artifact and evidence
		// so the claim is never an unverified assertion.
		if !testPresent || !evidencePresent {
			return &ComplianceFormatError{"cannot claim IMPLEMENTED without test_case_root and evidence_root"}
		}
	case StatusVerified:
		if !designPresent || !testPresent || !evidencePresent {
			return &ComplianceFormatError{"cannot claim VERIFIED without design/test/evidence roots"}
		}
	case StatusExternalAssessed:
		if !designPresent || !testPresent || !evidencePresent {
			return &ComplianceFormatError{"cannot claim EXTERNALLY_ASSESSED without design/test/evidence roots"}
		}
	}
	r.AssessmentStatus = next
	return nil
}

// SetDesignRoot records the architectural design object root (prerequisite for
// DESIGNED).
func (r *ComplianceTraceRecord) SetDesignRoot(root string) error {
	if root == "" {
		return &ComplianceFormatError{"empty design_object_root"}
	}
	r.DesignObjectRoot = root
	return nil
}

// SetTestCaseRoot records the verification test-case root.
func (r *ComplianceTraceRecord) SetTestCaseRoot(root string) error {
	if root == "" {
		return &ComplianceFormatError{"empty test_case_root"}
	}
	r.TestCaseRoot = root
	return nil
}

// SetEvidenceRoot records the evidence root that substantiates a claim. Linking
// evidence is what makes any assessment beyond UNASSESSED auditable.
func (r *ComplianceTraceRecord) SetEvidenceRoot(root string) error {
	if root == "" {
		return &ComplianceFormatError{"empty evidence_root"}
	}
	r.EvidenceRoot = root
	return nil
}

// TraceID returns the stable content-addressed trace identifier.
func (r *ComplianceTraceRecord) TraceIDValue() string { return r.TraceID }

// ComplianceRepository is an in-memory deterministic store of trace records,
// keyed by stable trace_id.
type ComplianceRepository struct {
	records map[string]*ComplianceTraceRecord
}

// NewComplianceRepository returns an empty repository.
func NewComplianceRepository() *ComplianceRepository {
	return &ComplianceRepository{records: map[string]*ComplianceTraceRecord{}}
}

// Put stores a record (replace-on-same-trace_id guarded by caller). Returns
// error if a different record already exists for the id.
func (r *ComplianceRepository) Put(rec *ComplianceTraceRecord) error {
	if existing, ok := r.records[rec.TraceID]; ok {
		if existing.SourceStandard != rec.SourceStandard || existing.ClauseID != rec.ClauseID {
			return &ComplianceFormatError{"trace_id collision: different source/clause"}
		}
	}
	r.records[rec.TraceID] = rec
	return nil
}

// Get returns a copy of a record by trace_id, or nil.
func (r *ComplianceRepository) Get(traceID string) *ComplianceTraceRecord {
	if v, ok := r.records[traceID]; ok {
		c := *v
		return &c
	}
	return nil
}

// ListUnassessed returns all records still at UNASSESSED. It is the honest view
// a compliance dashboard must present (fail-closed: whatever is not formally
// traced is reported as UNASSESSED).
func (r *ComplianceRepository) ListUnassessed() []*ComplianceTraceRecord {
	out := []*ComplianceTraceRecord{}
	for _, v := range r.records {
		if v.AssessmentStatus == StatusUnassessed {
			c := *v
			out = append(out, &c)
		}
	}
	return out
}

// All returns all records (copies).
func (r *ComplianceRepository) All() []*ComplianceTraceRecord {
	out := []*ComplianceTraceRecord{}
	for _, v := range r.records {
		c := *v
		out = append(out, &c)
	}
	return out
}
