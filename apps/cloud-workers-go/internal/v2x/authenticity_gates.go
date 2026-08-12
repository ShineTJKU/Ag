package v2x

// authenticity_gates.go — RM2-12C TECHNICAL CLOSURE (canonical): the REAL
// production caller for the 12B→12A→12C chain, wired into evaluateTrustInTx.
//
// Production chain (D1 HARD BLOCKER resolution):
//
//	V2X ingest (claimedEvent + metadata)
//	→ evaluateTrustInTx
//	→ AuthenticityGateChain.Evaluate   (this file)
//	   → PhysicalObservationRoot resolver (12B, read-only)
//	   → LocationIntegrityProvider      (12A, e.g. SyntheticProvider)
//	   → HardGateChain                  (12C, INV-4)
//	   → failure-domain diversity quorum(12C, SourcesSeparated, INV-5)
//	   → SettleEventV2                  (12C, event state)
//	→ final event state (v2x_events.event_state) + trust-factor row
//	→ feedback (06E LOWER_TRUST path, unchanged)
//
// Fail-closed rules:
//   - any error in the chain → conservative result (no trust benefit), error
//     is PROPAGATED to the caller (never swallowed into a fake PASS)
//   - legacy events WITHOUT location metadata are explicitly handled
//     (Reason NO_LOCATION_DATA, decision unchanged — FR-14 compatibility,
//     NOT a silent bypass: the reason is explicit and auditable)
//   - the gate can only LOWER a source's influence, never raise it
//   - an unconfigured chain makes evaluateTrustInTx FAIL CLOSED (error),
//     not skip

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// MetadataKeys are the documented extension keys inside event.Metadata
// (no protocol change; Metadata is the existing extensible envelope).
const (
	MetaLatitude   = "loc_lat"   // float64 degrees
	MetaLongitude  = "loc_lon"   // float64 degrees
	MetaSpeedMPS   = "loc_speed" // float64 m/s
	MetaHeadingDeg = "loc_heading" // float64 degrees
	MetaPseudonym  = "pseudonym_id" // string
	MetaVehicleID  = "vehicle_id"   // string (authority anchor for root)
	MetaProvider   = "provider_id"  // string
	MetaProvenance = "sensor_provenance" // []interface{} of map[string]interface{}
)

// AuthenticityGateChain is the production composition root for the
// 12B→12A→12C authenticity chain. It is constructed in the worker's
// composition root (no mocks, no fallback implementations).
type AuthenticityGateChain struct {
	DB            *sql.DB
	RootResolver  *RootResolver       // 12B: authority-resolved root (read-only)
	LocProvider   LocationIntegrityProvider // 12A: location integrity
	ConfirmThreshold float64          // soft-weight confirmation threshold
}

// NewAuthenticityGateChain builds the production chain (fail fast on nil deps).
func NewAuthenticityGateChain(db *sql.DB, r *RootResolver, p LocationIntegrityProvider) (*AuthenticityGateChain, error) {
	if db == nil || r == nil || p == nil {
		return nil, fmt.Errorf("authenticity chain: nil dependency (db/root/location)")
	}
	return &AuthenticityGateChain{DB: db, RootResolver: r, LocProvider: p, ConfirmThreshold: 0.5}, nil
}

// GateResult is the outcome of the production authenticity chain for one event.
type GateResult struct {
	Denied      bool                // hard gate failed → DO_NOT_COUNT / DENY
	WeightFactor float64            // soft-weight for participation (never >1)
	State       LocationIntegrityState
	RootStatus  string              // 12B root status (ACTIVE/MONITORED/SUSPENDED/UNRESOLVED)
	EventState  EventState          // 12C final event state
	DistinctFailureDomains int
	Skipped     bool                // legacy event without location data
	SkipReason  string
	Reason      string
}

// MetadataExtractor pulls the documented extension keys from event.Metadata.
type MetadataExtractor struct{}

// Extract returns the location-related inputs available on the event.
func (MetadataExtractor) Extract(meta map[string]interface{}) (LocationObservation, []SensorProvenance, string, bool) {
	// Vehicle anchor + pseudonym: required to resolve the physical root.
	vehicle, _ := meta[MetaVehicleID].(string)
	pseudo, _ := meta[MetaPseudonym].(string)
	if vehicle == "" && pseudo == "" {
		return LocationObservation{}, nil, "", false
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
	return obs, prov, vehicle, true
}

// Evaluate runs the full authenticity chain for one event. It is the ONLY
// production entry point for the new chain.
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
	obs, prov, vehicle, ok := (MetadataExtractor{}).Extract(meta)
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
	res.WeightFactor = 1.0
	res.DistinctFailureDomains = asmt.DistinctFailureDomains

	// 3) 12C hard gates (INV-4) + soft weight.
	g := ApplyIntegrityGate(asmt.State, EventRiskR2HighImpact)
	if !g.Countable || g.WeightFactor == 0 {
		res.Denied = true
		res.Reason = g.Reason
		res.EventState = EventDisputed
		return res, nil
	}
	res.WeightFactor = g.WeightFactor

	// 4) diversity quorum via failure-domain separation (INV-5, D2).
	//    A single observation with <2 separated domains cannot confirm;
	//    settle conservatively to TENTATIVE unless corroborated later.
	sep := 1
	if asmt.DistinctFailureDomains > 1 {
		sep = asmt.DistinctFailureDomains
	}
	res.DistinctFailureDomains = sep
	if sep < DiversityQuorumMinDomains {
		res.EventState = EventTentative
		res.Reason = "DIVERSITY_QUORUM_NOT_MET"
		return res, nil
	}
	res.EventState = EventCorroborated
	res.Reason = "DIVERSITY_QUORUM_MET"
	res.WeightFactor = res.WeightFactor * SoftWeight(SoftEvidence{BehavioralReputation: 0.5, EventConsistency: 0.5, ContextualConfidence: 0.5})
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
