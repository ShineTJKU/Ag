package trust

import (
	"aegisdrive/canonical"
	"fmt"
	"sort"
)

// TrustEventSettlement is the trust-relevant settlement state of an event. The
// on-chain / evidence layer decides finality; this engine ONLY scores FINALIZED
// events. PROVISIONAL events are tracked for flood control but never score
// (V-TRUST PROVISIONAL洪泛 / Crypto≠Event).
type TrustEventStatus string

const (
	StatusProvisional TrustEventStatus = "PROVISIONAL"
	StatusValidated   TrustEventStatus = "VALIDATED"
	StatusFinalized   TrustEventStatus = "FINALIZED"
	StatusRejected    TrustEventStatus = "REJECTED"
	StatusReversed    TrustEventStatus = "REVERSED"
)

// Domain is a trust/reputation domain (e.g. DIGITAL_KEY, OTA, V2X, CLOUD).
type Domain string

// Known domains are advisory; arbitrary split-domain strings are allowed but
// must be bounded (see Profile validation) to avoid unbounded domain flooding.
const (
	DomainDigitalKey Domain = "DIGITAL_KEY"
	DomainOTA        Domain = "OTA"
	DomainV2X        Domain = "V2X"
	DomainCloud      Domain = "CLOUD"
)

// TrustEvent is the off-chain scoring record for one trust-relevant occurrence.
// It mirrors schemas/trust-event.schema.json and, once FINALIZED, is idempotent:
// the same TrustEventID appearing twice in the log is counted exactly once.
type TrustEvent struct {
	// SchemaIdentity is the frozen schema object type + version (registry).
	SchemaVersion uint32

	TrustEventID   string // 0x64 unique id (dedup key)
	TrustSubjectID string // 0x64 subject the profile is about
	EventType      string // e.g. "MISBEHAVIOR", "FALSE_REPORT", "SETTLEMENT_RESULT"
	Severity       string
	Status         TrustEventStatus
	EvidenceRoot   string // 0x64 evidence root object hash

	// DomainScope narrows the affected trust domain; empty means the event is a
	// cross-domain signal that affects every DomainTrustView of the subject
	// (作用域传播). Non-empty affects only that domain's view.
	DomainScope Domain

	// Adverse indicates whether the event is negative/integrity-lowering.
	Adverse bool

	// Confidence (LOW/MEDIUM/HIGH) of the settlement; only confidence-aware
	// scaling, never a way to inflate score beyond caps.
	Confidence string

	// OccurredAt is the UTC unix seconds of the occurrence (for decay).
	// Seq is a strictly increasing per-subject sequence imposed by the ingest
	// log so that event order is deterministic (V-TRUST 事件排序).
	OccurredAt uint64
	Seq        uint64

	// SourceOperationID links to the originating operation (0x64) if applicable.
	SourceOperationID string

	// canonicalCachedCache of the canonical.TrustEvent hash, computed lazily.
	// Not part of logical value.
}

// validStatus reports membership in the frozen status enum.
func validStatus(s TrustEventStatus) bool {
	switch s {
	case StatusProvisional, StatusValidated, StatusFinalized,
		StatusRejected, StatusReversed:
		return true
	}
	return false
}

// Validate checks field invariants up-front (fail-closed).
func (e *TrustEvent) Validate() error {
	if e.SchemaVersion != 1 {
		return fmt.Errorf("trust: TrustEvent schema_version %d != 1", e.SchemaVersion)
	}
	for _, hex32 := range []string{e.TrustEventID, e.TrustSubjectID, e.EvidenceRoot} {
		b, err := canonical.HexToBytes(hex32)
		if err != nil {
			return fmt.Errorf("trust: %w", err)
		}
		if len(b) != 32 {
			return fmt.Errorf("trust: field must be 32 bytes, got %d", len(b))
		}
	}
	if e.TrustEventID == "" || e.TrustSubjectID == "" || e.EvidenceRoot == "" {
		return fmt.Errorf("trust: required event id/subject/evidence missing")
	}
	if !validStatus(e.Status) {
		return fmt.Errorf("trust: invalid event status %q", e.Status)
	}
	if !validSeverity(e.Severity) {
		return fmt.Errorf("trust: invalid severity %q", e.Severity)
	}
	if e.Status == StatusFinalized && e.Seq == 0 {
		return fmt.Errorf("trust: FINALIZED event must carry a non-zero ingest Seq (event order determinism)")
	}
	return nil
}

// IsFinalized reports whether the event is eligible for scoring.
func (e *TrustEvent) IsFinalized() bool { return e.Status == StatusFinalized }

// canonicalKey returns the canonical envelope digest for the event (non-empty
// identity). It is not used for ordering (Seq is authoritative) but gives a
// stable object identity usable for snapshot roots.
func (e *TrustEvent) canonicalKey() (string, error) {
	ce := &canonical.TrustEvent{
		SchemaVersion:     e.SchemaVersion,
		TrustEventID:      e.TrustEventID,
		TrustSubjectID:    e.TrustSubjectID,
		EventType:         e.EventType,
		Severity:          e.Severity,
		Status:            string(e.Status),
		EvidenceRoot:      e.EvidenceRoot,
		Confidence:        e.Confidence,
		OccurredAt:        &e.OccurredAt,
		SourceOperationID: e.SourceOperationID,
	}
	if e.EffectiveBlock() != 0 {
		blk := e.EffectiveBlock()
		ce.EffectiveBlock = &blk
	}
	h, _, err := ce.Hash()
	return h, err
}

// EffectiveBlock is 0 for off-chain events (frozen after settlement if the
// settlement layer provided a block). Here we default to 0.
func (e *TrustEvent) EffectiveBlock() uint64 { return 0 }

// Decay returns a deterministic weight in (0,1] that older events carry, derived
// purely from (occurred_at, now, halflife). A monotone-in-time deterministic
// decay preserves the recompute guarantee (same inputs => same output).
func decay(now, occurredAt, halflife uint64) uint64 {
	if occurredAt >= now {
		return 1_000_000 // full weight, unit = 1e6
	}
	age := now - occurredAt
	if halflife == 0 {
		return 0
	}
	// integer fixed-point: 2^(age/hl) with fixed-point 1e6 scale. To keep
	// integer-only determinism we only decay by full halflife multiples and
	// round down halves, so recompute is exact and language-portable.
	halves := age / halflife
	if halves > 63 {
		return 0
	}
	w := uint64(1_000_000)
	for i := uint64(0); i < halves; i++ {
		w = w >> 1
	}
	if w == 0 {
		return 0
	}
	return w
}

// Aggregate is the deterministic per-subject aggregation result from a sorted
// event log (see Profile). It holds fixed-point integer accumulators.
type Aggregate struct {
	// DistinctFinalizedEvents is the number of distinct FINALIZED events scored
	// (dedup by event id, not count of log rows) — repeated event ids never
	// double count (V-TRUST 重复事件不重复计分).
	DistinctFinalizedEvents uint64
	// DuplicatesSkipped is how many duplicate FINALIZED ids were ignored.
	DuplicatesSkipped uint64
	// ProvisionalFloodDeflated is how many PROVISIONAL non-scoring rows were
	// observed (flood signaling, never scored).
	ProvisionalFloodDeflated uint64
	// ActivityCredit is the decayed sum of benign activity (bounded ceiling).
	ActivityCredit uint64
	// AdverseExposure is the decayed sum of adverse exposure (bounded).
	AdverseExposure uint64
	// EndorsementCredit is the bounded endorsement credit (quorum-limited).
	EndorsementCredit uint64
	// LastOccurredAt is the max occurred_at among scored events (monotone).
	LastOccurredAt uint64
	// MaxSeq is the highest ingest sequence seen (for recovery ordering).
	MaxSeq uint64
	// AdverseDistinctEpochs is the number of distinct weekly adverse epochs that
	// contributed (capped at spec.MaxAdverseDistinctEpochs). A single domain
	// cannot saturate the negative dimension across unbounded time (V-TRUST
	// 作用域传播 / 防投毒).
	AdverseDistinctEpochs uint64
	// AdverseEpochCapped is true once the distinct adverse epoch count reached
	// the spec ceiling, signaling saturation for decision-time handling.
	AdverseEpochCapped bool
}

// Cap values keep the aggregate bounded and immune to unbounded flooding.
const (
	activityCap    uint64 = 1_000_000_000_000
	endorsementCap uint64 = 100_000_000
)

// sortEvents returns a deterministic copy of events ordered by (Seq asc,
// occurred_at asc, TrustEventID desc as tie-breaker to stay total).
func sortEvents(events []*TrustEvent) []*TrustEvent {
	out := make([]*TrustEvent, len(events))
	copy(out, events)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Seq != out[j].Seq {
			return out[i].Seq < out[j].Seq
		}
		if out[i].OccurredAt != out[j].OccurredAt {
			return out[i].OccurredAt < out[j].OccurredAt
		}
		return out[i].TrustEventID > out[j].TrustEventID // total order
	})
	return out
}

// AggregateEvents deterministically folds an (unordered) event slice into an
// Aggregate. Dedup by TrustEventID for FINALIZED events; PROVISIONAL events are
// counted as flood signals but never scored; REVERSED events are scored as
// negative reversal exposure (a FINALIZED event later reversed is integrity
// damage and must lower the subject, per V-TRUST Reversal).
func AggregateEvents(events []*TrustEvent, spec *TrustEvaluationSpecification, now uint64) (*Aggregate, error) {
	if spec == nil {
		spec = GlobalTrustEvaluationSpecV1()
	}
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	sorted := sortEvents(events)
	agg := &Aggregate{}
	seenFinalized := map[string]bool{}
	adverseEpochs := map[uint64]bool{}

	for _, ev := range sorted {
		if !validStatus(ev.Status) {
			return nil, fmt.Errorf("trust: invalid status %q (fail-closed)", ev.Status)
		}
		if ev.Seq > agg.MaxSeq {
			agg.MaxSeq = ev.Seq
		}
		switch ev.Status {
		case StatusProvisional:
			agg.ProvisionalFloodDeflated++
			continue // never scores
		case StatusFinalized:
			if seenFinalized[ev.TrustEventID] {
				agg.DuplicatesSkipped++
				continue // idempotent dedup: counted once
			}
			seenFinalized[ev.TrustEventID] = true
			agg.DistinctFinalizedEvents++
			w := decay(now, ev.OccurredAt, spec.EvidenceHalflifeSeconds)
			if w == 0 {
				continue // fully decayed, no effect
			}
			if ev.OccurredAt > agg.LastOccurredAt {
				agg.LastOccurredAt = ev.OccurredAt
			}
			if ev.Adverse {
				expo := uint64(spec.SeverityExposureWeights[ev.Severity])
				aggregateAdverse := expo * w
				agg.AdverseExposure += aggregateAdverse
				// adverse epoch bucketing (weekly epochs) bounds distinct-epoch
				// contribution so one domain cannot saturate the negative dim.
				epoch := ev.OccurredAt / (7 * 24 * 3600)
				adverseEpochs[epoch] = true
			} else {
				act := uint64(spec.SeverityActivityWeights[ev.Severity])
				aggregateActivity := act * w
				agg.ActivityCredit += aggregateActivity
			}
		case StatusReversed:
			// A reversed FINALIZED event is integrity damage.
			agg.DistinctFinalizedEvents++
			w := decay(now, ev.OccurredAt, spec.EvidenceHalflifeSeconds)
			if w == 0 {
				continue
			}
			expo := uint64(spec.SeverityExposureWeights[ev.Severity])
			agg.AdverseExposure += expo * w
		case StatusValidated, StatusRejected:
			// validated-but-not-finalized and rejected do not score.
		}
	}

	// Cap accumulators.
	if agg.ActivityCredit > activityCap {
		agg.ActivityCredit = activityCap
	}
	if agg.EndorsementCredit > endorsementCap {
		agg.EndorsementCredit = endorsementCap
	}
	if agg.AdverseExposure > activityCap {
		agg.AdverseExposure = activityCap
	}
	// Bound the distinct adverse-epoch count by spec.MaxAdverseDistinctEpochs
	// so one domain/application cannot saturate the negative dimension across
	// unbounded time (deterministic cap; recorded in the aggregate so the
	// saturated state is observable in the profile root).
	n := uint64(len(adverseEpochs))
	if maxE := uint64(spec.MaxAdverseDistinctEpochs); n > maxE {
		agg.AdverseDistinctEpochs = maxE
		agg.AdverseEpochCapped = true
	} else {
		agg.AdverseDistinctEpochs = n
	}
	return agg, nil
}
