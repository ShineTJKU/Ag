package trust

import (
	"aegisdrive/canonical"
	"fmt"
	"sort"
)

// StateStore is the minimum persistence contract the production layer must
// implement to make the trust engine restart-safe and deterministic. The
// engine is pure; a Store only reads/writes the enumerated rows.
type StateStore interface {
	// LoadEvents returns all events for a subject in ANY order (the engine
	// sorts deterministically).
	LoadEvents(subjectID string) ([]*TrustEvent, error)
	SaveEvent(ev *TrustEvent) error
	// HasEvent reports whether a TrustEventID is already persisted (idempotent
	// ingest dedup at the store layer too).
	HasEvent(subjectID, eventID string) (bool, error)
}

// RecomputedResult is the deterministic outcome of a subject recompute: profile
// + per-domain views + status. Recomputing with the same store contents and the
// same `now` yields byte-identical ProfileRoot / view levels.
type RecomputedResult struct {
	Profile     *UnifiedTrustProfile
	Views       map[Domain]*DomainTrustView
	SpecVersion uint32
}

// Recompute is the deterministic recompute driver (V-TRUST 确定性重算 / 冷启动).
// It reads the event log, folds it into an Aggregate, derives the profile and
// domain views, and applies the current RestrictionPolicy to the profile so the
// decision layer sees a single consistent posture.
func Recompute(store StateStore, subjectID string, policy *RestrictionPolicy, spec *TrustEvaluationSpecification, now uint64) (*RecomputedResult, error) {
	if spec == nil {
		spec = GlobalTrustEvaluationSpecV1()
	}
	events, err := store.LoadEvents(subjectID)
	if err != nil {
		return nil, err
	}
	profile, err := BuildProfile(subjectID, events, spec, now)
	if err != nil {
		return nil, err
	}
	if policy != nil && profile.TrustSubjectID == policy.SubjectID {
		profile.Restriction = policy.State
	}

	views := map[Domain]*DomainTrustView{}
	// Always materialize the four known domains plus any scoped ones.
	domains := map[Domain]bool{DomainDigitalKey: true, DomainOTA: true, DomainV2X: true, DomainCloud: true}
	for _, ev := range events {
		if ev.DomainScope != "" {
			domains[ev.DomainScope] = true
		}
	}
	ordered := make([]Domain, 0, len(domains))
	for d := range domains {
		ordered = append(ordered, d)
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i] < ordered[j] })
	for _, d := range ordered {
		v, err := DomainView(subjectID, d, events, spec, now)
		if err != nil {
			return nil, err
		}
		views[d] = v
	}
	return &RecomputedResult{Profile: profile, Views: views, SpecVersion: spec.SpecVersion}, nil
}

// IngestEvent is the idempotent append entry point. It de-duplicates by
// TrustEventID at the store level (double-guarantee with the engine's aggregate
// dedup). A duplicate returns (false, nil) without re-appending.
func IngestEvent(store StateStore, ev *TrustEvent) (bool, error) {
	if err := ev.Validate(); err != nil {
		return false, err
	}
	exists, err := store.HasEvent(ev.TrustSubjectID, ev.TrustEventID)
	if err != nil {
		return false, err
	}
	if exists {
		return false, nil // idempotent: already ingested
	}
	if err := store.SaveEvent(ev); err != nil {
		return false, err
	}
	return true, nil
}

// AnchorPayload returns the deterministic bytes a caller would submit to the
// chain for a TrustDecisionSnapshot (see TrustAnchoringRegistry.vouchDecision).
// It is the binding evidence root: snapshot hash + decision id + subject + spec
// version. On-chain anchoring is NOT authentication — the chain only vouches
// that the payload existed at a block.
//
// The canonical CBOR map (via canonical.Object, V-CANON keys sorted) keeps the
// payload language-neutral for a Solidity/Go/C++ verifier.
func AnchorPayload(s *TrustDecisionSnapshot, spec *TrustEvaluationSpecification) ([]byte, error) {
	if spec == nil {
		spec = GlobalTrustEvaluationSpecV1()
	}
	if s.SnapshotHash == "" {
		return nil, fmt.Errorf("trust: snapshot hash empty; call MakeTrustDecision first")
	}
	if s.SubjectID == "" {
		return nil, fmt.Errorf("trust: snapshot subject id empty")
	}
	payload := canonical.Object(map[string][]byte{
		"subject_id":    canonical.EncodeBytes32(s.SubjectID),
		"decision":      canonical.EncodeText(string(s.Decision)),
		"snapshot_hash": canonical.EncodeBytes32(s.SnapshotHash),
		"spec_version":  canonical.EncodeUint(uint64(spec.SpecVersion)),
	})
	return payload, nil
}
