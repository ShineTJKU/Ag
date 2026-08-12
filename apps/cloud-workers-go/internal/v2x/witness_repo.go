package v2x

// witness_repo.go — RM2-12C RM1-C3: PRODUCTION witness consumer (BLOCKER D3).
//
// The v2x_witness_evidence table previously had a migration + a test
// readback, but ZERO production readers. This file adds the production
// repository consumed by AuthenticityGateChain.Evaluate:
//
//	WitnessRepository.QueryBySubject
//	  -> validates rows against the frozen contract
//	  -> attaches failure-domain dims (trust_domain / sensor_root /
//	     collection_path / derivation_root) from provenance_json
//	  -> computes FreshUntil (freshness window) so expired witnesses
//	     can never contribute quorum weight
//	  -> AssessWitnessRelation: SUPPORTS / CONTRADICTS / INCONCLUSIVE
//
// Relation semantics (frozen, fail-closed):
//   - MISSING witness (no rows)         -> no source is added (never SUPPORTS)
//   - EXPIRED witness (FreshUntil < now) -> INCONCLUSIVE, no contribution
//   - unsigned / un-attested witness     -> INCONCLUSIVE, no contribution
//   - same-domain N witnesses            -> collapse via SourceDims; the
//     settlement union-find counts ONE effective failure-domain unit
//   - SUPPORTS   -> adds a SourceAssessment + dims + soft evidence
//   - CONTRADICTS -> raises dataConflict (event settles DISPUTED)
//   - INCONCLUSIVE -> skipped (no quorum inflation, no contradiction)

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// WitnessFreshnessWindow is the frozen freshness budget for witness
// observations (RFC: an RSU range/bearing observation older than this cannot
// corroborate a live event claim). FreshUntil = ObservedAt + window.
const WitnessFreshnessWindow = 5 * time.Minute

// WitnessRelation is the formal SUPPORTS/CONTRADICTS/INCONCLUSIVE verdict.
type WitnessRelation string

const (
	WitnessRelationSupports     WitnessRelation = "SUPPORTS"
	WitnessRelationContradicts  WitnessRelation = "CONTRADICTS"
	WitnessRelationInconclusive WitnessRelation = "INCONCLUSIVE"
)

// WitnessObservation is the production-consumer view of one witness evidence
// row (FR-11/D8). Every field required by the RM1 remediation scope is
// present; trust_domain / sensor_root / collection_path / derivation_root
// are carried in v2x_witness_evidence.provenance_json (JSON) and parsed here.
type WitnessObservation struct {
	WitnessID        string    `json:"witness_id"`
	WitnessClass     string    `json:"witness_class"`
	SubjectPseudonym string    `json:"subject_pseudonym"`
	RoadSegment      string    `json:"road_segment"`
	ObservedAt       time.Time `json:"observed_at"`
	ObservationMethod string   `json:"observation_method"`
	UncertaintyM     float64   `json:"uncertainty_m"`
	Confidence       float64   `json:"confidence"`
	// Failure-domain dimensions (from provenance_json).
	TrustDomain    string `json:"trust_domain"`
	SensorRoot     string `json:"sensor_root"`
	CollectionPath string `json:"collection_path"`
	DerivationRoot string `json:"derivation_root"`
	ProvenanceRef  string `json:"provenance_ref"`
	Simulated      bool   `json:"simulated"`
	Signature      string `json:"signature"`
	FreshUntil     time.Time `json:"fresh_until"`
}

// witnessProvenanceJSON is the JSON envelope stored in
// v2x_witness_evidence.provenance_json by the SIMULATED provider and by the
// production E2E seeder.
type witnessProvenanceJSON struct {
	TrustDomain    string `json:"trust_domain"`
	SensorRoot     string `json:"sensor_root"`
	CollectionPath string `json:"collection_path"`
	DerivationRoot string `json:"derivation_root"`
}

// WitnessRepository is the production boundary for LocationWitness evidence
// (BLOCKER D3 resolution). Implementations MUST return only rows that are
// structurally valid; the caller additionally applies relation/freshness
// policy.
type WitnessRepository interface {
	// QueryBySubject returns witness observations for a subject pseudonym
	// within the [windowStart, windowEnd] observation window.
	QueryBySubject(ctx context.Context, subjectPseudonym string, windowStart, windowEnd time.Time) ([]WitnessObservation, error)
}

// SQLWitnessRepository is the real-DB production implementation.
type SQLWitnessRepository struct {
	db *sql.DB
}

// NewWitnessRepository constructs the production witness repository bound to
// the authoritative store. A nil db yields a fail-closed repository (every
// query returns an error — never an empty SUPPORTS).
func NewWitnessRepository(db *sql.DB) *SQLWitnessRepository {
	return &SQLWitnessRepository{db: db}
}

var _ WitnessRepository = (*SQLWitnessRepository)(nil)

// QueryBySubject reads witness evidence rows for the subject observation
// window, parses provenance dims, and computes FreshUntil. Rows whose
// witness_class is unknown are rejected by Validate at the caller; here we
// only materialise the structurally complete rows (contract columns).
func (r *SQLWitnessRepository) QueryBySubject(ctx context.Context, subjectPseudonym string, windowStart, windowEnd time.Time) ([]WitnessObservation, error) {
	if r == nil || r.db == nil {
		return nil, fmt.Errorf("witness repository: nil db (fail-closed)")
	}
	if subjectPseudonym == "" {
		return nil, fmt.Errorf("witness repository: empty subject pseudonym")
	}
	rows, err := r.db.QueryContext(ctx, `
SELECT witness_id, witness_class, subject_pseudonym, road_segment,
       observed_at, observation_method, uncertainty_m, confidence,
       COALESCE(provenance_json, JSON_OBJECT()), signature, simulated,
       COALESCE(evidence_ref, '')
FROM v2x_witness_evidence
WHERE subject_pseudonym = ?
  AND observed_at >= ?
  AND observed_at <= ?
ORDER BY observed_at ASC
`, subjectPseudonym, windowStart, windowEnd)
	if err != nil {
		return nil, fmt.Errorf("witness repository: query: %w", err)
	}
	defer rows.Close()

	var out []WitnessObservation
	for rows.Next() {
		var w WitnessObservation
		var provRaw []byte
		var evRef string
		if err := rows.Scan(&w.WitnessID, &w.WitnessClass, &w.SubjectPseudonym,
			&w.RoadSegment, &w.ObservedAt, &w.ObservationMethod,
			&w.UncertaintyM, &w.Confidence, &provRaw, &w.Signature,
			&w.Simulated, &evRef); err != nil {
			return nil, fmt.Errorf("witness repository: scan: %w", err)
		}
		var prov witnessProvenanceJSON
		if len(provRaw) > 0 {
			_ = json.Unmarshal(provRaw, &prov)
		}
		w.TrustDomain = prov.TrustDomain
		w.SensorRoot = prov.SensorRoot
		w.CollectionPath = prov.CollectionPath
		w.DerivationRoot = prov.DerivationRoot
		w.ProvenanceRef = evRef
		w.FreshUntil = w.ObservedAt.Add(WitnessFreshnessWindow)
		// Validate (known class + honest SIMULATED labelling) — rows that
		// fail validation are SKIPPED (never become SUPPORTS).
		if err := w.validate(); err != nil {
			continue
		}
		out = append(out, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("witness repository: rows: %w", err)
	}
	return out, nil
}

// validate enforces the frozen witness contract for a production-consumed
// observation: known class + honest labelling + mandatory signature for
// non-simulated RSU witnesses.
func (w WitnessObservation) validate() error {
	switch w.WitnessClass {
	case WitnessClassRSUSigned, WitnessClassCoLocation, WitnessClassInfraTraffic:
	default:
		return errUnknownWitnessClass(w.WitnessClass)
	}
	if w.Simulated && w.Signature == "" {
		return errSimulatedWitnessNeedsSignature(w.WitnessID)
	}
	if w.WitnessClass == WitnessClassRSUSigned && !w.Simulated && w.Signature == "" {
		return errRSUSignatureRequired(w.WitnessID)
	}
	return nil
}

// Expired reports whether the witness observation is outside its freshness
// budget at time `now`. Expired witnesses can never contribute quorum.
func (w WitnessObservation) Expired(now time.Time) bool {
	return now.After(w.FreshUntil)
}

// AssessWitnessRelation produces the formal SUPPORTS/CONTRADICTS/INCONCLUSIVE
// verdict for a witness against the event's claimed location segment.
//
// Fail-closed rules (frozen):
//   - expired  -> INCONCLUSIVE (no quorum contribution)
//   - unsigned -> INCONCLUSIVE (no attestation, no corroboration)
//   - no claim segment -> INCONCLUSIVE (cannot contradict what we cannot see)
//   - segment match     -> SUPPORTS
//   - segment mismatch  -> CONTRADICTS (independent contradiction)
//   - anything else     -> INCONCLUSIVE (missing witness != SUPPORTS)
func AssessWitnessRelation(w WitnessObservation, claimRoadSegment string, now time.Time) WitnessRelation {
	if w.Expired(now) {
		return WitnessRelationInconclusive
	}
	if w.Signature == "" {
		return WitnessRelationInconclusive
	}
	if claimRoadSegment == "" {
		return WitnessRelationInconclusive
	}
	if w.RoadSegment == claimRoadSegment {
		return WitnessRelationSupports
	}
	if w.RoadSegment != "" {
		return WitnessRelationContradicts
	}
	return WitnessRelationInconclusive
}

// SourceDimsFromWitness builds the six-dimensional failure-domain dims for a
// witness source. The witness has NO vehicle physical root — its infra root
// is its own trust domain (witness:<trust_domain>), so witnesses sharing a
// trust_domain / sensor_root collapse to ONE domain in the settlement
// union-find (CASE-P7: 10 same-domain witnesses -> one effective unit).
// The credential root is the witness's INDIVIDUAL attestation identity
// (witness_id): two different RSUs are different credentials even when the
// operator domain is shared (INV-5: same admin domain alone still collapses
// via PhysicalRoot).
func SourceDimsFromWitness(w WitnessObservation) SourceDims {
	return SourceDims{
		PhysicalRoot:   "witness:" + w.TrustDomain,
		AdminDomain:    w.TrustDomain,
		CredentialRoot: "witness:" + w.WitnessID,
		SensorRoot:     w.SensorRoot,
		CollectionPath: w.CollectionPath,
		DerivationRoot: w.DerivationRoot,
	}
}

// SourceAssessmentFromWitness converts a SUPPORTS witness into a
// settlement source. The witness is an independent external observation:
// credential valid (attestation/signature), location integrity trusted
// (external anchor), physical root resolved (its own infra root).
func SourceAssessmentFromWitness(w WitnessObservation) SourceAssessment {
	return SourceAssessment{
		CredentialValid:        true,
		LocationIntegrityState: LocationTrusted,
		PhysicalRootResolved:   true,
		PhysicalRootSuspended:  false,
		SameRootCollapsed:      false,
		ReplayDetected:         false,
		Revoked:                false,
	}
}

// SoftEvidenceFromWitness derives the post-gate soft weight of a SUPPORTS
// witness from its confidence. Confidence is the witness's stated
// measurement confidence (0..1); the mapping is frozen: EventConsistency and
// ContextualConfidence carry confidence, BehavioralReputation is neutral
// (0.5) because the witness does not observe behavior.
func SoftEvidenceFromWitness(w WitnessObservation) SoftEvidence {
	c := w.Confidence
	if c < 0 {
		c = 0
	}
	if c > 1 {
		c = 1
	}
	return SoftEvidence{
		BehavioralReputation: 0.5,
		EventConsistency:     c,
		ContextualConfidence: c,
	}
}
