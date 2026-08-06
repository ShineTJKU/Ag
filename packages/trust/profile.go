package trust

import (
	"encoding/hex"
	"fmt"
	"sort"
)

// UnifiedTrustProfile is the per-subject multi-dimensional trust state. It does
// NOT collapse to a single "universal score": each dimension (activity /
// adverse-exposure / endorsement / distinct-event-volume) is kept bounded and
// contributes to a categorical TrustLevel plus a per-domain DomainTrustView.
// A single gamed dimension cannot turn an adverse subject HIGH, and no
// dimension saturates the profile (防投毒 / 正向刷分 / 共谋背书 bounded).
type UnifiedTrustProfile struct {
	TrustSubjectID string
	SpecVersion    uint32
	Aggregate      *Aggregate

	// Categorical overall trust after classification.
	Level TrustLevel

	// Restriction carries the enforcement policy (restricted/revoked…).
	Restriction RestrictionState

	// ViewHash is the deterministic profile-root (see ProfileRoot) usable as
	// trust_profile_version_root in a TrustDecisionSnapshot.
	ProfileRoot string

	// KnownDomains are the subject domains that have produced at least one
	// scored event. Empty means only the cross-domain view exists.
	KnownDomains []Domain
}

// Classification thresholds (fixed integers, unit = 1e6-decayed weight units).
// A subject that has never been evaluated is ALWAYS Unassessed and therefore
// restricted at decision time (冷启动 → UNASSESSED 受限). The positive floor is
// intentionally higher than zero-credit: benign activity alone cannot reach
// HIGH without substantial distinct positive evidence.
const (
	thresholdHighAdverseExposure   uint64 = 20_000_000
	thresholdLowExposureFloor      uint64 = 2_000_000 // below => LOW/UNASSESSED
	thresholdMediumAdverseExposure uint64 = 6_000_000
	thresholdHighPositiveCredit    uint64 = 30_000_000
	thresholdMediumPositiveCredit  uint64 = 4_000_000
	minDistinctForHigh             uint64 = 20
	minDistinctForMedium           uint64 = 5
)

// classifyProfile derives the categorical TrustLevel deterministically from an
// Aggregate and a spec. It is a pure function (same agg + spec => same level).
func classifyProfile(agg *Aggregate, spec *TrustEvaluationSpecification) TrustLevel {
	if agg.DistinctFinalizedEvents == 0 {
		return TrustLevelUnassessed // cold start; never "trusted by default"
	}
	pos := agg.ActivityCredit + agg.EndorsementCredit
	if pos > activityCap {
		pos = activityCap
	}
	// Adverse exposure dominates: once it crosses the medium threshold the
	// level cannot be HIGH regardless of positive credit (high reputation does
	// not override REVOKED / adverse saturation).
	adv := agg.AdverseExposure
	switch {
	case adv >= thresholdHighAdverseExposure:
		if specSeverityFreezes(spec, agg) {
			return TrustLevelLow
		}
		return TrustLevelLow
	case adv >= thresholdMediumAdverseExposure:
		return TrustLevelLow
	}

	// Positive side requires BOTH substantial distinct positive evidence AND a
	// high activity/endorsement credit to reach HIGH — colluding endorsements
	// that only inflate EndorsementCredit without distinct activity cannot hit
	// the distinct-event floor (共谋背书 bounded).
	switch {
	case pos >= thresholdHighPositiveCredit && agg.DistinctFinalizedEvents >= minDistinctForHigh:
		return TrustLevelHigh
	case pos >= thresholdMediumPositiveCredit && agg.DistinctFinalizedEvents >= minDistinctForMedium:
		return TrustLevelMedium
	default:
		if pos >= thresholdLowExposureFloor/2 {
			return TrustLevelLow
		}
		return TrustLevelLow
	}
}

// specSeverityFreezes reports whether any distinct CRITICAL finality would force
// the profile into the freeze band (V-TRUST 关键事件临时冻结) — handled at
// decision-time via HighRiskFreezeSeverity; here we keep the level Low on
// saturation.
func specSeverityFreezes(spec *TrustEvaluationSpecification, agg *Aggregate) bool {
	// Reserved: the decision layer freezes via HighRiskFreezeSeverity.
	return spec != nil && agg.AdverseExposure > 0
}

// BuildProfile deterministically computes a UnifiedTrustProfile for a subject
// from its event log.
func BuildProfile(subjectID string, events []*TrustEvent, spec *TrustEvaluationSpecification, now uint64) (*UnifiedTrustProfile, error) {
	if spec == nil {
		spec = GlobalTrustEvaluationSpecV1()
	}
	agg, err := AggregateEvents(events, spec, now)
	if err != nil {
		return nil, err
	}
	if subjectID == "" {
		return nil, fmt.Errorf("trust: subject id must be non-empty")
	}
	domains := map[Domain]bool{}
	for _, ev := range events {
		if ev.DomainScope != "" {
			domains[ev.DomainScope] = true
		}
	}
	known := make([]Domain, 0, len(domains))
	for d := range domains {
		known = append(known, d)
	}
	sort.Slice(known, func(i, j int) bool { return known[i] < known[j] })

	root, err := ProfileRoot(subjectID, agg, known, spec.SpecVersion)
	if err != nil {
		return nil, err
	}
	return &UnifiedTrustProfile{
		TrustSubjectID: subjectID,
		SpecVersion:    spec.SpecVersion,
		Aggregate:      agg,
		Level:          classifyProfile(agg, spec),
		Restriction:    RestrictionNone,
		ProfileRoot:    root,
		KnownDomains:   known,
	}, nil
}

// DomainTrustView is a read-only derived per-domain view. It cannot be written
// directly; it is recomputed from the profile + domain. Events with DomainScope
// empty propagate to every view (作用域传播): the view inherits cross-domain
// signals plus its own domain-specific ones.
type DomainTrustView struct {
	Domain    Domain
	SubjectID string
	Level     TrustLevel
	Active    bool
	// RuleEstablished reports whether the domain view has enough distinct
	// evidence to be trusted at all; otherwise the view is UNASSESSED and the
	// domain is restricted (UNASSESSED 受限).
	RuleEstablished bool
	DistinctEvents  uint64
	AdverseExposure uint64
}

// DomainView computes the read-only derived view for one domain. The domain
// count comes from events scoped to that domain plus cross-domain events.
func DomainView(subjectID string, d Domain, events []*TrustEvent, spec *TrustEvaluationSpecification, now uint64) (*DomainTrustView, error) {
	if spec == nil {
		spec = GlobalTrustEvaluationSpecV1()
	}
	agg, err := AggregateEvents(events, spec, now)
	if err != nil {
		return nil, err
	}
	// count distinct scoped + cross-domain finalized events
	seen := map[string]bool{}
	var distinct uint64
	for _, ev := range events {
		if ev.Status != StatusFinalized {
			continue
		}
		if seen[ev.TrustEventID] {
			continue
		}
		seen[ev.TrustEventID] = true
		if ev.DomainScope == "" || ev.DomainScope == d {
			distinct++
		}
	}
	established := distinct >= minDistinctForMedium
	// A scoped adverse event (even one) keeps the domain from being HIGH.
	scopedAdverse := false
	for _, ev := range events {
		if ev.DomainScope == d && ev.Adverse && ev.Status == StatusFinalized {
			scopedAdverse = true
			break
		}
	}
	lvl := classifyProfile(agg, spec)
	if !established {
		lvl = TrustLevelUnassessed
	}
	// A scoped adverse event (even one) keeps the domain from being treated as
	// HIGH regardless of positive cross-domain credit: adverse integrity damage
	// in THIS domain must gate its own view even if other domains are healthy
	// (作用域传播 — domain-restricted adverse is not washed out by other domains).
	if scopedAdverse && lvl == TrustLevelHigh {
		lvl = TrustLevelMedium
	}
	return &DomainTrustView{
		Domain:          d,
		SubjectID:       subjectID,
		Level:           lvl,
		Active:          lvl != TrustLevelUnassessed,
		RuleEstablished: established,
		DistinctEvents:  distinct,
		AdverseExposure: agg.AdverseExposure,
	}, nil
}

// ProfileRoot is the deterministic per-subject profile root hash (used as
// trust_profile_version_root in snapshots). It is a pure function of
// (subject, aggregate accumulators, sorted domains, spec version). Recomputing
// identical inputs yields an identical root.
func ProfileRoot(subjectID string, agg *Aggregate, domains []Domain, specVersion uint32) (string, error) {
	h := newHasher()
	h.writeString(subjectID)
	h.writeU64(uint64(specVersion))
	h.writeU64(agg.DistinctFinalizedEvents)
	h.writeU64(agg.DuplicatesSkipped)
	h.writeU64(agg.ProvisionalFloodDeflated)
	h.writeU64(agg.ActivityCredit)
	h.writeU64(agg.AdverseExposure)
	h.writeU64(agg.EndorsementCredit)
	h.writeU64(agg.LastOccurredAt)
	h.writeU64(agg.MaxSeq)
	h.writeU64(agg.AdverseDistinctEpochs)
	if agg.AdverseEpochCapped {
		h.writeU64(1)
	}
	sorted := make([]string, 0, len(domains))
	for _, d := range domains {
		sorted = append(sorted, string(d))
	}
	sort.Strings(sorted)
	h.writeU64(uint64(len(sorted)))
	for _, d := range sorted {
		h.writeString(d)
	}
	return "0x" + hex.EncodeToString(h.sum()), nil
}
