package v2x

// diversity_settlement.go — RM2-12C Commit 1: event state machine (FR-9/10)
// + Hard Gates / Soft Evidence decision core (FR-7, INV-4).
//
// Hard gates (decision-input, ALL must pass, in strict order):
//   CredentialState → LocationIntegrityState → PhysicalIndependenceState →
//   Freshness-Replay-Revocation.
// Soft evidence (post-gate weighting, can NEVER override a hard gate, INV-4):
//   BehavioralReputation / EventConsistency / ContextualConfidence.
//
// Strict order (frozen):
//   Credential INVALID → DROP
//   Location UNTRUSTED → DO_NOT_COUNT
//   root duplicated → COLLAPSE TO ONE SOURCE
//   hard gates pass → soft weighting
//
// Event states (FR-9, compatible mapping from legacy CANDIDATE/CONFIRMED/
// EXPIRED/DENY):
//   UNVERIFIED → TENTATIVE → CORROBORATED → CONFIRMED | DISPUTED

// EventState is the extended event truth state (FR-9).
type EventState string

const (
	EventUnverified   EventState = "UNVERIFIED"
	EventTentative    EventState = "TENTATIVE"
	EventCorroborated EventState = "CORROBORATED"
	EventConfirmed    EventState = "CONFIRMED"
	EventDisputed     EventState = "DISPUTED"
)

// MapLegacyDecisionToEventState provides the compatible mapping (FR-9):
// legacy decisions never lose meaning — they map onto the extended lattice.
func MapLegacyDecisionToEventState(legacy string) EventState {
	switch legacy {
	case "CONFIRMED":
		return EventConfirmed
	case "CANDIDATE":
		return EventTentative
	case "EXPIRED", "DENY", "REJECTED":
		return EventDisputed
	default:
		return EventUnverified
	}
}

// HardGateVerdict is the outcome of one hard gate in the chain (INV-4).
type HardGateVerdict struct {
	Pass    bool
	Reason  string
}

// SourceAssessment bundles the per-source hard-gate inputs.
type SourceAssessment struct {
	CredentialValid        bool
	LocationIntegrityState LocationIntegrityState
	PhysicalRootResolved   bool
	PhysicalRootSuspended  bool
	SameRootCollapsed      bool // already collapsed to its root's single unit
	ReplayDetected         bool
	Revoked                bool
}

// HardGateChain runs the four hard gates in strict order (FR-7). Returns the
// first failing gate verdict; nil verdict = all hard gates passed.
func HardGateChain(a SourceAssessment) *HardGateVerdict {
	if !a.CredentialValid {
		return &HardGateVerdict{Pass: false, Reason: "CREDENTIAL_INVALID_DROP"}
	}
	if a.Revoked {
		return &HardGateVerdict{Pass: false, Reason: "REVOKED_DROP"}
	}
	if a.LocationIntegrityState == LocationUntrusted {
		return &HardGateVerdict{Pass: false, Reason: "INV3_LOCATION_UNTRUSTED_DO_NOT_COUNT"}
	}
	if !a.PhysicalRootResolved {
		return &HardGateVerdict{Pass: false, Reason: "UNRESOLVED_AUXILIARY_ONLY"}
	}
	if a.PhysicalRootSuspended {
		return &HardGateVerdict{Pass: false, Reason: "ROOT_SUSPENDED_DO_NOT_COUNT"}
	}
	if a.SameRootCollapsed {
		return &HardGateVerdict{Pass: false, Reason: "SAME_ROOT_COLLAPSED"}
	}
	if a.ReplayDetected {
		return &HardGateVerdict{Pass: false, Reason: "REPLAY_DENIED"}
	}
	return nil
}

// SoftEvidence is the post-gate weighting input (INV-4: never overrides).
type SoftEvidence struct {
	BehavioralReputation float64 // 0..1
	EventConsistency     float64 // 0..1 (data-centric check vs traffic truth)
	ContextualConfidence float64 // 0..1
}

// SoftWeight computes the soft evidence weight for a source that passed all
// hard gates. It can never exceed 1.0 nor make an uncountable source
// countable — it only scales participation.
func SoftWeight(s SoftEvidence) float64 {
	w := 0.4*s.BehavioralReputation + 0.35*s.EventConsistency + 0.25*s.ContextualConfidence
	if w < 0 {
		return 0
	}
	if w > 1 {
		return 1
	}
	return w
}

// DiversityQuorum is the ≥2 failure-domain separation requirement (FR-8/INV-5):
// the event is CORROBORATED only when at least two failure-domain-separated
// sources pass their hard gates.
const DiversityQuorumMinDomains = 2

// EventSettlement is the outcome of the diversity-aware settlement for one
// event (FR-8/9). It is the 12C consumer boundary: 12A supplies integrity
// state, 12B supplies physical-root resolution, this package combines them.
type EventSettlement struct {
	EventID              string
	State                EventState
	HardGateFailures     []string
	PassingSourceCount   int
	DistinctFailureDomains int
	SoftWeightSum        float64
	Reasons              []string
}

// SettleEventV2 — RM2-12C D2 HARD BLOCKER resolution: failure-domain-
// SEPARATED settlement. The quorum counts genuinely separated failure
// domains via pairwise SourcesSeparated (union-find over the SIX frozen
// dimensions), NOT unique key/root counts.
//
//	UNKNOWN        → NOT DISTINCT (cannot contribute separation)
//	SAME root      → not independent
//	SHARED dim     → not independent for that dimension
//	PROBABLY_RELATED → cannot satisfy the strong quorum
//	DISTINCT       → may contribute independently
//
// Counter-example enforced: ROOT-A/ADMIN-X + ROOT-B/ADMIN-X — different
// physical roots but SHARED admin domain ⇒ NOT two independent sources ⇒
// diversity quorum NOT met.
func SettleEventV2(eventID string, sources []SourceAssessment, soft []SoftEvidence, dims []SourceDims, dataConflict bool, confirmThreshold float64) EventSettlement {
	res := EventSettlement{EventID: eventID, State: EventUnverified}
	if confirmThreshold <= 0 {
		confirmThreshold = 0.5
	}
	// Filter to sources that pass every hard gate (INV-4).
	type passing struct {
		soft SoftEvidence
		dims SourceDims
	}
	var ps []passing
	for i := range sources {
		if v := HardGateChain(sources[i]); v != nil {
			res.HardGateFailures = append(res.HardGateFailures, v.Reason)
			continue
		}
		ps = append(ps, passing{soft: soft[i], dims: dims[i]})
	}
	res.PassingSourceCount = len(ps)
	softSum := 0.0
	for _, p := range ps {
		softSum += SoftWeight(p.soft)
	}
	res.SoftWeightSum = softSum

	// Union-find over the non-separation relation: any shared dimension
	// (or same root / unresolved root) merges two sources into ONE domain.
	parent := make([]int, len(ps))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[ra] = rb
		}
	}
	for i := 0; i < len(ps); i++ {
		for j := i + 1; j < len(ps); j++ {
			if !SourcesSeparated(ps[i].dims, ps[j].dims) {
				union(i, j)
			}
		}
	}
	domains := map[int]struct{}{}
	for i := range ps {
		domains[find(i)] = struct{}{}
	}
	res.DistinctFailureDomains = len(domains)

	switch {
	case dataConflict:
		res.State = EventDisputed
		res.Reasons = append(res.Reasons, "DATA_CENTRIC_CONFLICT")
	case len(ps) == 0:
		res.State = EventUnverified
		res.Reasons = append(res.Reasons, "NO_PASSING_SOURCE")
	case len(domains) < DiversityQuorumMinDomains:
		res.State = EventTentative
		res.Reasons = append(res.Reasons, "DIVERSITY_QUORUM_NOT_MET")
	case softSum >= confirmThreshold:
		res.State = EventConfirmed
		res.Reasons = append(res.Reasons, "DIVERSITY_QUORUM_MET_AND_CONFIRMED")
	default:
		res.State = EventCorroborated
		res.Reasons = append(res.Reasons, "DIVERSITY_QUORUM_MET")
	}
	return res
}

// SettleEvent is the legacy single-key quorum (kept for compatibility; new
// production code MUST use SettleEventV2 — the single-key version cannot
// detect same-admin-different-root pairs).
func SettleEvent(eventID string, sources []SourceAssessment, soft []SoftEvidence, domainKeys []string, dataConflict bool, confirmThreshold float64) EventSettlement {
	res := EventSettlement{EventID: eventID, State: EventUnverified}
	if confirmThreshold <= 0 {
		confirmThreshold = 0.5
	}
	domains := map[string]struct{}{}
	passing := 0
	softSum := 0.0
	for i := range sources {
		if v := HardGateChain(sources[i]); v != nil {
			res.HardGateFailures = append(res.HardGateFailures, v.Reason)
			continue
		}
		passing++
		softSum += SoftWeight(soft[i])
		if i < len(domainKeys) {
			domains[domainKeys[i]] = struct{}{}
		}
	}
	res.PassingSourceCount = passing
	res.DistinctFailureDomains = len(domains)
	res.SoftWeightSum = softSum

	switch {
	case dataConflict:
		res.State = EventDisputed
		res.Reasons = append(res.Reasons, "DATA_CENTRIC_CONFLICT")
	case passing == 0:
		res.State = EventUnverified
		res.Reasons = append(res.Reasons, "NO_PASSING_SOURCE")
	case len(domains) < DiversityQuorumMinDomains:
		res.State = EventTentative
		res.Reasons = append(res.Reasons, "DIVERSITY_QUORUM_NOT_MET")
	case softSum >= confirmThreshold:
		res.State = EventConfirmed
		res.Reasons = append(res.Reasons, "DIVERSITY_QUORUM_MET_AND_CONFIRMED")
	default:
		res.State = EventCorroborated
		res.Reasons = append(res.Reasons, "DIVERSITY_QUORUM_MET")
	}
	return res
}
