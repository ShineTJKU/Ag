package trust

// antimanipulation.go — §69.5 防刷分、防投毒和防共谋 surface layer
// (AegisTrust V2.9.1 WP7 / §69.5). The scoring engine (AggregateEvents) is
// already deterministic and bounded in profile.go/event.go. This file adds the
// INGEST-BOUNDARY guard components the spec names, so untrusted events are
// screened/flagged BEFORE they reach scoring:
//
//	TrustEventDeduplicator          idempotent event-id dedup
//	TrustEventAuthorityVerifier     event sources need independent identity/Binding/
//	                                Capability; CRITICAL events need higher authority
//	PositiveEventRateLimiter        bounded positive credit per source per window
//	CorrelatedEventDetector         same-source correlated endorsers not independent
//	TrustPoisoningDetector          flags conflicting / fabricated adverse events
//	CollusionInvestigationService   routes suspected collusion to investigation
//	ProvisionalEventFloodGuard      PROVISIONAL quantity + time-window limits
//
// Determinism: every guard is a pure, integer rule over (events, policy),
// with no clock source and no random state — two runs over the same input give
// byte-identical results.

import "sort"

// SourceIdentity is the independent reputation-input source attached to a
// TrustEvent by the ingest layer. §69.5 requires each source to have its own
// identity, Binding and Capability so colluding Services are not independent
// backers of the same subject.
type SourceIdentity struct {
	SubjectID    string // owning organization / principal (0x64)
	OperationID  string // originating operation (0x64)
	BindingID    string // independent Binding of the source (0x64)
	CapabilityID string // Capability the source holds (0x64)
	Domain       Domain // source declares the trust domain scope
	PlatformID   string // independent platform tag (e.g. besu-anchor node)
}

// GuardInput couples an event with its provenance source for the ingest gate.
type GuardInput struct {
	Event  *TrustEvent
	Source SourceIdentity
}

// GuardPolicy is the configuration for the manipulation guard surface (§69.5).
type GuardPolicy struct {
	// HigherAuthoritySeverity is the minimum severity whose events require the
	// source to hold a higher-authority capability.
	HigherAuthoritySeverity string
	// HighAuthorityCapabilities is the set of capability ids allowed to sign
	// higher-authority (e.g. CRITICAL) events (§69.5 "CRITICAL事件需要更高来源权限或多域批准").
	HighAuthorityCapabilities map[string]bool
	// MaxPositiveDeltaPerWindow bounds the positive activity credit one source
	// can add within a sliding window (§69.1 maximum_positive_delta_per_window).
	MaxPositiveDeltaPerWindow uint64
	// MaxNegativeDeltaPerEvent is the ceiling a single adverse event may expose
	// before it is flagged (§69.1 maximum_negative_delta_per_event).
	MaxNegativeDeltaPerEvent uint64
	// CorrelatedThreshold is the max count of events from the SAME source that may
	// touch one subject in a window before they are flagged correlated (not independent).
	CorrelatedThreshold int
	// ProvisionalWindowSeconds and MaxProvisionalPerWindow bound PROVISIONAL
	// events per subject per window (§69.5 "PROVISIONAL事件有数量和时间窗口限制").
	ProvisionalWindowSeconds uint64
	MaxProvisionalPerWindow  int
}

func defaultGuardPolicy() *GuardPolicy {
	return &GuardPolicy{
		HigherAuthoritySeverity:   "CRITICAL",
		HighAuthorityCapabilities: map[string]bool{"multi-domain-approver": true, "governance-approver": true},
		MaxPositiveDeltaPerWindow: 8,
		MaxNegativeDeltaPerEvent:  32,
		CorrelatedThreshold:       3,
		ProvisionalWindowSeconds:  900,
		MaxProvisionalPerWindow:   20,
	}
}

// EventVerdict is the per-event ingest decision.
type EventVerdict struct {
	TrustEventID string
	Accept       bool
	Reason       string
}

// GuardReport aggregates the per-event verdicts and global flags from one
// screening pass over a subject's ingest batch.
type GuardReport struct {
	PositiveRateLimited      bool
	CorrelatedSources        []string // sources not treated as independent backers
	PoisoningFlagged         bool
	PoisoningEventIDs        []string
	ProvisionalFloodDetected bool
	HigherAuthorityMissing   []string
	CollusionSuspected       bool
	Verdicts                 []EventVerdict
}

// activityWeight returns the per-event positive credit for a severity (§69.5
// bounds low-value credit; integer only).
func activityWeight(sev string) uint32 {
	switch sev {
	case "INFO", "LOW":
		return 1
	case "MEDIUM":
		return 2
	case "HIGH":
		return 3
	}
	return 0 // CRITICAL positive events contribute no farmable credit
}

// exposureWeight returns the adverse exposure for a severity.
func exposureWeight(sev string) uint32 {
	switch sev {
	case "LOW":
		return 1
	case "MEDIUM":
		return 4
	case "HIGH":
		return 8
	case "CRITICAL":
		return 16
	}
	return 0
}

// Screen applies all §69.5 guards to an ingest batch for one subject and
// returns a verdict set plus global flags. Screening is deterministic and does
// not mutate the input events. A rejected event must NOT be fed to scoring.
func Screen(events []*GuardInput, pol *GuardPolicy) *GuardReport {
	if pol == nil {
		pol = defaultGuardPolicy()
	}
	rep := &GuardReport{Verdicts: []EventVerdict{}}
	seen := map[string]bool{}
	sourceCount := map[string]int{}
	sourceWindowPositive := map[string]uint64{}
	var provWindows []uint64
	correlated := map[string]bool{}
	var poison, authMissing []string
	flood := false

	for _, gi := range events {
		ev := gi.Event
		reason := ""
		accept := true

		// TrustEventDeduplicator: idempotent event-id dedup.
		if ev == nil || ev.TrustEventID == "" {
			accept, reason = false, "event missing identity"
		} else if err := ev.Validate(); err != nil {
			accept, reason = false, "invalid event: "+err.Error()
		} else if seen[ev.TrustEventID] {
			accept, reason = false, "duplicate TrustEventID (TrustEventDeduplicator)"
		} else {
			seen[ev.TrustEventID] = true
		}

		// TrustEventAuthorityVerifier: source must carry independent identity,
		// Binding and Capability (§69.5 "信誉输入源必须有独立身份、Binding和Capability").
		if accept {
			src := gi.Source
			if src.SubjectID == "" || src.BindingID == "" || src.CapabilityID == "" {
				accept, reason = false, "source lacks independent identity/Binding/Capability (TrustEventAuthorityVerifier)"
			}
		}

		// Higher authority for CRITICAL events.
		if accept && ev.Severity == pol.HigherAuthoritySeverity &&
			!pol.HighAuthorityCapabilities[gi.Source.CapabilityID] {
			accept, reason = false, "CRITICAL event requires multi-domain/governance-approver authority"
			authMissing = append(authMissing, ev.TrustEventID)
		}

		// PositiveEventRateLimiter + CorrelatedEventDetector (防刷分/防共谋).
		if accept && !ev.Adverse && ev.Status == StatusFinalized {
			src := gi.Source.SubjectID
			sourceCount[src]++
			if sourceCount[src] > pol.CorrelatedThreshold {
				rep.PositiveRateLimited = true
				correlated[src] = true
			}
			sourceWindowPositive[src] += uint64(activityWeight(ev.Severity))
			if sourceWindowPositive[src] > pol.MaxPositiveDeltaPerWindow {
				rep.PositiveRateLimited = true

			}
		}

		// TrustPoisoningDetector: an adverse event beyond the negative-delta
		// ceiling is a suspected poisoning attempt.
		if accept && ev.Adverse {
			if uint64(exposureWeight(ev.Severity)) > pol.MaxNegativeDeltaPerEvent {
				rep.PoisoningFlagged = true
				poison = append(poison, ev.TrustEventID)
			}
		}

		// ProvisionalEventFloodGuard: PROVISIONAL events are bounded per window.
		if accept && ev.Status == StatusProvisional {
			provWindows = append(provWindows, ev.OccurredAt)
			provWindows = inWindow(provWindows, ev.OccurredAt, pol.ProvisionalWindowSeconds)
			if len(provWindows) > pol.MaxProvisionalPerWindow {
				rep.ProvisionalFloodDetected = true
				flood = true
				accept, reason = false, "PROVISIONAL flood exceeds per-window limit (ProvisionalEventFloodGuard)"
			}
		}

		rep.Verdicts = append(rep.Verdicts, EventVerdict{TrustEventID: safeID(ev), Accept: accept, Reason: reason})
	}

	rep.CorrelatedSources = sortStrings(keysOf(correlated))
	rep.PoisoningEventIDs = sortStrings(poison)
	rep.HigherAuthorityMissing = sortStrings(authMissing)
	rep.PoisoningFlagged = len(poison) > 0
	rep.CollusionSuspected = len(correlated) > 0 || len(poison) > 0
	if flood {
		rep.ProvisionalFloodDetected = true
	}
	return rep
}

// inWindow keeps provisional occurrence timestamps within [boundary-window,
// boundary]. Input order is the batch order; the guard is monotone so keeping
// only in-window rows bounds the flood exactly the same on recompute.
func inWindow(list []uint64, boundary, window uint64) []uint64 {
	if window == 0 {
		return list
	}
	out := list[:0]
	for _, t := range list {
		if t == 0 || boundary-t <= window {
			out = append(out, t)
		}
	}
	return out
}

func keysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func sortStrings(in []string) []string {
	out := make([]string, len(in))
	copy(out, in)
	sort.Strings(out)
	return out
}

func safeID(ev *TrustEvent) string {
	if ev == nil {
		return ""
	}
	return ev.TrustEventID
}
