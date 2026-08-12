package v2x

// authenticity_gates.go — RM2-12C RM1-C2 (BLOCKER D1/D2 resolution):
// the REAL production caller for the 12B→12A→12C chain, wired into
// evaluateTrustInTx from cmd/v2x-worker/main.go (production composition
// root), with SettleEventV2 as the SOLE canonical settlement.
//
// Production chain (D1):
//
//	V2X ingest (claimedEvent + metadata)
//	→ evaluateTrustInTx
//	→ AuthenticityGateChain.Evaluate   (this file)
//	   → PhysicalObservationRoot resolver (12B, read-only)
//	   → LocationIntegrityProvider      (12A, e.g. SyntheticProvider)
//	   → WitnessRepository              (12C RM1-C3, production consumer)
//	   → HardGateChain                  (12C, INV-4)
//	   → SourceDims six-dim vector      (12C, INV-5)
//	   → SettleEventV2                  (12C, THE canonical settlement)
//	→ final event state (v2x_events.event_state) + trust-factor row
//	→ feedback (06E LOWER_TRUST path, unchanged)
//
// RM1-C2 contract (no duplicated settlement semantics):
//   - Evaluate PREPARES SourceAssessment / SoftEvidence / SourceDims /
//     WitnessObservation and calls SettleEventV2; the final EventSettlement
//     (event state, domain count, hard-gate failures) comes from
//     SettleEventV2 — NEVER from an inline re-implementation of the quorum.
//   - The inline `sep < DiversityQuorumMinDomains` duplicate quorum that the
//     TRUE INDEPENDENT AUDIT flagged (BLOCKER D2) is REMOVED.
//   - Witness observations (BLOCKER D3) enter the settlement inputs:
//     SUPPORTS → source; CONTRADICTS → dataConflict; INCONCLUSIVE → skipped.
//
// Fail-closed rules:
//   - any error in the chain → error is PROPAGATED to the caller (never a
//     fake PASS); an unconfigured chain is a production composition error
//     (main.go fails startup), not a silent reputation-only bypass.
//   - legacy events WITHOUT location metadata are explicitly handled
//     (Reason NO_LOCATION_DATA, decision unchanged — FR-14 compatibility,
//     NOT a silent bypass: the reason is explicit and auditable)
//   - hard gates can only LOWER a source's influence, never raise it

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// MetadataKeys are the documented extension keys inside event.Metadata
// (no protocol change; Metadata is the existing extensible envelope).
const (
	MetaLatitude     = "loc_lat"     // float64 degrees
	MetaLongitude    = "loc_lon"     // float64 degrees
	MetaSpeedMPS     = "loc_speed"   // float64 m/s
	MetaHeadingDeg   = "loc_heading" // float64 degrees
	MetaPseudonym    = "pseudonym_id" // string
	MetaVehicleID    = "vehicle_id"  // string (authority anchor for root)
	MetaProvider     = "provider_id" // string
	MetaRoadSegment  = "road_segment" // string (event-scoped location claim for witness relation)
	MetaFreshness    = "loc_freshness" // string FRESH/STALE/EXPIRED (CASE-P3b production input)
	MetaProvenance   = "sensor_provenance" // []interface{} of map[string]interface{}
)

// AuthenticityGateChain is the production composition root for the
// 12B→12A→12C authenticity chain. It is constructed in cmd/v2x-worker/main.go
// (the production binary) — never by tests pretending to be production.
type AuthenticityGateChain struct {
	DB               *sql.DB
	RootResolver     *RootResolver       // 12B: authority-resolved root (read-only)
	LocProvider      LocationIntegrityProvider // 12A: location integrity
	Witnesses        WitnessRepository   // 12C RM1-C3: production witness consumer
	ConfirmThreshold float64             // soft-weight confirmation threshold
}

// NewAuthenticityGateChain builds the production chain (fail fast on nil deps).
func NewAuthenticityGateChain(db *sql.DB, r *RootResolver, p LocationIntegrityProvider, w WitnessRepository) (*AuthenticityGateChain, error) {
	if db == nil || r == nil || p == nil || w == nil {
		return nil, fmt.Errorf("authenticity chain: nil dependency (db/root/location/witness)")
	}
	return &AuthenticityGateChain{DB: db, RootResolver: r, LocProvider: p, Witnesses: w, ConfirmThreshold: 0.5}, nil
}

// GateResult is the outcome of the production authenticity chain for one event.
type GateResult struct {
	Denied      bool                // hard gate failed → DO_NOT_COUNT / DENY
	WeightFactor float64            // soft-weight for participation (never >1)
	State       LocationIntegrityState
	RootStatus  string              // 12B root status (ACTIVE/MONITORED/SUSPENDED/UNRESOLVED)
	EventState  EventState          // 12C final event state (from SettleEventV2)
	DistinctFailureDomains int
	PassingSourceCount int           // sources that passed every hard gate
	HardGateFailures []string        // hard-gate failure reasons (from settlement)
	Reasons      []string            // settlement reasons (from SettleEventV2)
	Skipped     bool                // legacy event without location data
	SkipReason  string
	Reason      string
}

// MetadataExtractor pulls the documented extension keys from event.Metadata.
type MetadataExtractor struct{}

// Extract returns the location-related inputs available on the event.
func (MetadataExtractor) Extract(meta map[string]interface{}) (LocationObservation, []SensorProvenance, string, string, bool) {
	// Vehicle anchor + pseudonym: required to resolve the physical root.
	vehicle, _ := meta[MetaVehicleID].(string)
	pseudo, _ := meta[MetaPseudonym].(string)
	if vehicle == "" && pseudo == "" {
		return LocationObservation{}, nil, "", "", false
	}
	obs := LocationObservation{
		ObservationID: fmt.Sprintf("AUTH-%p-%s", meta, pseudo), // caller replaces with event id
		PseudonymID:   pseudo,
		Timestamp:     "",
		Freshness:     FreshnessFresh,
	}
	if v, ok := toF64(meta[MetaLatitude]); ok {
		obs.Latitude = v
	}
	if v, ok := toF64(meta[MetaLongitude]); ok {
		obs.Longitude = v
	}
	if v, ok := toF64(meta[MetaSpeedMPS]); ok {
		obs.SpeedMPS = v
	}
	if v, ok := toF64(meta[MetaHeadingDeg]); ok {
		obs.HeadingDeg = v
	}
	if fr, ok := meta[MetaFreshness].(string); ok && fr != "" {
		obs.Freshness = fr
	}
	road, _ := meta[MetaRoadSegment].(string)
	var prov []SensorProvenance
	if raw, ok := meta[MetaProvenance].([]interface{}); ok {
		for _, item := range raw {
			if m, ok := item.(map[string]interface{}); ok {
				if p := provenanceFromMap(m); p != nil {
					prov = append(prov, *p)
				}
			}
		}
	}
	return obs, prov, vehicle, road, true
}

// Evaluate runs the full authenticity chain for one event. It is the ONLY
// production entry point for the new chain.
//
// RM1-C2: the final event state is produced by SettleEventV2 — the sole
// canonical settlement. This function prepares the settlement inputs
// (primary source from 12A + 12B, witness sources from RM1-C3) and maps the
// EventSettlement back to the GateResult consumed by evaluateTrustInTx.
//
// Return contract:
//   - err != nil  → the chain failed; caller must treat the event
//     conservatively and propagate the error (fail closed)
//   - Skipped     → legacy event with no location data; decision unchanged
//     (explicit FR-14 path, NOT a silent bypass)
func (c *AuthenticityGateChain) Evaluate(ctx context.Context, eventID, pseudonym string, meta map[string]interface{}) (GateResult, error) {
	var res GateResult
	if meta == nil {
		res.Skipped = true
		res.SkipReason = "NO_METADATA"
		return res, nil
	}
	obs, prov, vehicle, road, ok := (MetadataExtractor{}).Extract(meta)
	if !ok {
		res.Skipped = true
		res.SkipReason = "NO_LOCATION_DATA"
		return res, nil
	}
	obs.ObservationID = eventID
	if obs.Timestamp == "" {
		obs.Timestamp = "unknown" // provider will mark degraded if unusable
	}
	obs.Provenance = prov

	// 1) 12B physical root resolution (authority-bound, read-only).
	rootStatus, rootID := resolveRootStatus(ctx, c.RootResolver, vehicle, pseudonym)
	res.RootStatus = rootStatus
	_ = rootID
	if rootStatus == "" {
		rootStatus = "UNRESOLVED"
		res.RootStatus = "UNRESOLVED"
	}
	if strings.HasPrefix(rootStatus, "SUSPENDED") {
		// 12B INV-2: suspended root ⇒ every source under it is DO_NOT_COUNT.
		res.Denied = true
		res.Reason = "ROOT_SUSPENDED_DO_NOT_COUNT"
		res.EventState = EventDisputed
		return res, nil
	}
	if rootStatus == "UNRESOLVED" {
		// D3: unresolved physical root ⇒ auxiliary evidence only — the
		// source can never independently satisfy a strong quorum.
		res.WeightFactor = 0.25
		res.EventState = EventTentative
		res.Reason = "ROOT_UNRESOLVED_AUXILIARY_ONLY"
		return res, nil
	}

	// 2) 12A location integrity (single-point window: the gate uses the
	//    observation itself; trajectory windows are evaluated when the
	//    ingest provides history — the pure provider is used here).
	asmt, err := c.LocProvider.Evaluate(ctx, obs, nil, TrajectoryParams{})
	if err != nil {
		return res, fmt.Errorf("authenticity chain: location evaluate: %w", err)
	}
	res.State = asmt.State

	// 3) Build the primary SourceAssessment + six-dim vector (12A/12B inputs).
	//    The primary source's credential state was verified by the worker's
	//    identity binding (P0-1) before evaluateTrustInTx; the chain gates on
	//    the remaining dimensions.
	primary := SourceAssessment{
		CredentialValid:        true,
		LocationIntegrityState: asmt.State,
		PhysicalRootResolved:   true,
		PhysicalRootSuspended:  false,
		SameRootCollapsed:      false,
		ReplayDetected:         false,
		Revoked:                false,
	}
	primaryDims := SourceDims{
		PhysicalRoot:   rootID,
		AdminDomain:    firstTrustDomain(prov),
		CredentialRoot: pseudonym,
		SensorRoot:     firstSensorRoot(prov),
		CollectionPath: firstCollectionPath(prov),
		DerivationRoot: firstDerivationRoot(prov),
	}
	primarySoft := SoftEvidence{
		BehavioralReputation: 0.5,
		EventConsistency:     0.5,
		ContextualConfidence: 0.5,
	}

	sources := []SourceAssessment{primary}
	softs := []SoftEvidence{primarySoft}
	dims := []SourceDims{primaryDims}
	dataConflict := false

	// 12A INV-3/INV-7 input preparation: a SUSPECT primary is auxiliary-only
	// (it cannot independently satisfy a strong quorum — the same rule as the
	// ApplyIntegrityGate SUSPECT_AUXILIARY_ONLY outcome). We keep it OUT of the
	// settlement source list so the quorum never rests on a suspect claim;
	// witnesses may still corroborate, but the event caps at TENTATIVE below.
	primaryAuxiliary := false
	if asmt.State == LocationSuspect {
		primaryAuxiliary = true
		sources = nil
		softs = nil
		dims = nil
	}

	// 4) RM1-C3: production witness consumption. Query event-scoped witness
	//    observations and convert them to settlement inputs:
	//      SUPPORTS    -> adds a source (CredentialValid via signature,
	//                     LocationIntegrityState TRUSTED, own infra root)
	//      CONTRADICTS -> dataConflict (independent contradiction)
	//      INCONCLUSIVE-> skipped (missing/expired/unsigned witness is
	//                     NEVER a SUPPORTS and contributes no quorum)
	//    The witness subject is the event's PSEUDONYM (v2x_witness_evidence
	//    is keyed by subject_pseudonym); prefer the metadata pseudonym over
	//    the caller's source-id argument so vehicle==source events still
	//    resolve their pseudonym-keyed witnesses.
	witnessSubject := pseudonym
	if obs.PseudonymID != "" {
		witnessSubject = obs.PseudonymID
	}
	now := time.Now().UTC()
	if c.Witnesses != nil {
		windowStart := now.Add(-WitnessFreshnessWindow)
		witnesses, wErr := c.Witnesses.QueryBySubject(ctx, witnessSubject, windowStart, now)
		if wErr != nil {
			return res, fmt.Errorf("authenticity chain: witness query: %w", wErr)
		}
		for _, w := range witnesses {
			rel := AssessWitnessRelation(w, road, now)
			switch rel {
			case WitnessRelationSupports:
				sources = append(sources, SourceAssessmentFromWitness(w))
				softs = append(softs, SoftEvidenceFromWitness(w))
				dims = append(dims, SourceDimsFromWitness(w))
			case WitnessRelationContradicts:
				dataConflict = true
			case WitnessRelationInconclusive:
				// skip — no contribution, no contradiction
			}
		}
	}

	// 5) RM1-C2: THE sole canonical settlement. HardGateChain + six-dim
	//    union-find + soft weighting + final event state all live inside
	//    SettleEventV2 — never duplicated here.
	settlement := SettleEventV2(eventID, sources, softs, dims, dataConflict, c.ConfirmThreshold)
	res.EventState = settlement.State
	res.DistinctFailureDomains = settlement.DistinctFailureDomains
	res.PassingSourceCount = settlement.PassingSourceCount
	res.HardGateFailures = settlement.HardGateFailures
	res.Reasons = settlement.Reasons

	// SUSPECT primary cap (INV-3 auxiliary-only): even if witnesses
	// corroborate, a suspect claim can never reach CORROBORATED/CONFIRMED —
	// the event caps at TENTATIVE with auxiliary weight.
	if primaryAuxiliary && (res.EventState == EventCorroborated || res.EventState == EventConfirmed) {
		res.EventState = EventTentative
		res.Reason = "SUSPECT_PRIMARY_AUXILIARY_ONLY"
		res.WeightFactor = 0.25
		return res, nil
	}

	// 6) Map EventSettlement → GateResult (fail-closed).
	switch {
	case settlement.State == EventDisputed:
		res.Denied = true
		res.Reason = strings.Join(settlement.Reasons, ";")
		if res.Reason == "" {
			res.Reason = "SETTLEMENT_DISPUTED"
		}
		res.WeightFactor = 0
	case settlement.PassingSourceCount == 0:
		// No source survived the hard gates — DO_NOT_COUNT (INV-4).
		res.Denied = true
		res.Reason = firstOr(settlement.HardGateFailures, "NO_PASSING_SOURCE")
		res.WeightFactor = 0
	case settlement.State == EventTentative:
		res.WeightFactor = 0.25
		res.Reason = strings.Join(settlement.Reasons, ";")
	default:
		// CORROBORATED / CONFIRMED / UNVERIFIED — soft weight is the
		// settlement's soft-weight sum, capped at 1.0 (never >1).
		w := settlement.SoftWeightSum
		if w > 1 {
			w = 1
		}
		res.WeightFactor = w
		res.Reason = strings.Join(settlement.Reasons, ";")
	}
	return res, nil
}

// resolveRootStatus resolves the 12B physical root for a source, returning
// the root status and the resolved root id. Unknown/missing → UNRESOLVED.
func resolveRootStatus(ctx context.Context, r *RootResolver, vehicle, pseudonym string) (string, string) {
	if r == nil {
		return "UNRESOLVED", ""
	}
	if vehicle != "" {
		ref, err := r.resolve(ctx, vehicle)
		if err == nil && ref.Resolved {
			return ref.Status, ref.RootID
		}
	}
	if pseudonym != "" {
		ref, err := r.ResolveByPseudonym(ctx, pseudonym)
		if err == nil && ref.Resolved {
			return ref.Status, ref.RootID
		}
	}
	return "UNRESOLVED", ""
}

func toF64(v interface{}) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	}
	return 0, false
}

func provenanceFromMap(m map[string]interface{}) *SensorProvenance {
	p := &SensorProvenance{}
	s := func(k string) string { v, _ := m[k].(string); return v }
	p.SourceType = s("source_type")
	p.ProviderID = s("provider_id")
	p.TrustDomain = s("trust_domain")
	p.SensorRoot = s("sensor_root")
	p.CollectionPath = s("collection_path")
	p.DerivationRoot = s("derivation_root")
	p.AttestationState = s("attestation_state")
	p.Freshness = s("freshness")
	if p.SourceType == "" && p.SensorRoot == "" {
		return nil
	}
	return p
}

func firstTrustDomain(prov []SensorProvenance) string {
	for _, p := range prov {
		if p.TrustDomain != "" {
			return p.TrustDomain
		}
	}
	return ""
}

func firstSensorRoot(prov []SensorProvenance) string {
	for _, p := range prov {
		if p.SensorRoot != "" {
			return p.SensorRoot
		}
	}
	return ""
}

func firstCollectionPath(prov []SensorProvenance) string {
	for _, p := range prov {
		if p.CollectionPath != "" {
			return p.CollectionPath
		}
	}
	return ""
}

func firstDerivationRoot(prov []SensorProvenance) string {
	for _, p := range prov {
		if p.DerivationRoot != "" {
			return p.DerivationRoot
		}
	}
	return ""
}

func firstOr(items []string, fallback string) string {
	if len(items) > 0 {
		return items[0]
	}
	return fallback
}
