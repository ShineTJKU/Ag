// Package statemachine provides centralized state-machine definitions for all
// AegisDrive workers and handlers. Each state machine is expressed as an
// allowed-transitions map so workers and handlers can call IsValidTransition
// instead of inlining ad-hoc switch statements (P2-3).
//
// The binding state machine lives in cloud-api-go/internal/domain/evidence
// (status.go) because it is consumed by the Cloud API handlers; the workers
// import it from there. This package covers the worker-side state machines
// that were previously only encoded inside test files.
package statemachine

// Domain identifies which worker / entity the state machine belongs to.
type Domain string

const (
	DomainV2XEvent        Domain = "V2X_EVENT"
	DomainEvidenceEvent   Domain = "EVIDENCE_EVENT"
	DomainEvidenceBatch   Domain = "EVIDENCE_BATCH"
	DomainOTACampaign     Domain = "OTA_CAMPAIGN"
	DomainOTAAccessGrant  Domain = "OTA_ACCESS_GRANT"
	DomainDigitalKeyAuth  Domain = "DIGITAL_KEY_AUTH"
	DomainCommandTask     Domain = "COMMAND_TASK"
	DomainTelemetryRetion Domain = "TELEMETRY_RETENTION"
	// V2.4 trust domains (WP3 public trust deterministic governance). These
	// encode the TrustEvent status lifecycle and the subject Restriction
	// lifecycle so the centralized transition-authority (GAP-R2) has a real
	// production consumer in the trust engine's persistence bridge rather than
	// remaining dead code.
	DomainTrustEvent       Domain = "TRUST_EVENT"
	DomainTrustRestriction Domain = "TRUST_RESTRICTION"
)

// allowedTransitions is the canonical map of (domain, from-state) -> set of
// valid target states. A transition is legal iff the target appears in the
// set. Terminal states have an empty (or absent) target set.
//
// Workers and handlers MUST call IsValidTransition before flipping a row's
// status so an illegal transition is rejected at the application layer rather
// than silently corrupting state.
var allowedTransitions = map[Domain]map[string]map[string]struct{}{
	DomainV2XEvent: {
		"CLAIMING":         {"PROCESSING": {}},
		"PROCESSING":       {"PROCESSED": {}, "RETRYABLE_FAILED": {}, "FAILED": {}},
		"RETRYABLE_FAILED": {"PROCESSING": {}, "FAILED": {}},
		"PROCESSED":        {}, // terminal
		"FAILED":           {}, // terminal
	},
	DomainEvidenceEvent: {
		"UPLOADED":         {"BATCHING": {}},
		"PENDING":          {"BATCHING": {}},
		"LOCAL_ONLY":       {"BATCHING": {}},
		"BATCHING":         {"BATCHED": {}, "UPLOADED": {}}, // UPLOADED on stuck recovery
		"BATCHED":          {"TX_SUBMITTED": {}, "PENDING_RECEIPT": {}, "ANCHORING": {}},
		"ANCHORING":        {"PENDING_RECEIPT": {}, "ANCHORED": {}, "FAILED": {}, "RETRYABLE_FAILED": {}},
		"TX_SUBMITTED":     {"PENDING_RECEIPT": {}, "ANCHORED": {}, "FAILED": {}},
		"PENDING_RECEIPT":  {"ANCHORED": {}, "FAILED": {}},
		"RETRYABLE_FAILED": {"BATCHED": {}, "ANCHORING": {}},
		"ANCHORED":         {}, // terminal
		"FAILED":           {}, // terminal
	},
	DomainEvidenceBatch: {
		"BATCHED":          {"ANCHORING": {}},
		"ANCHORING":        {"PENDING_RECEIPT": {}, "ANCHORED": {}, "FAILED": {}, "RETRYABLE_FAILED": {}},
		"PENDING_RECEIPT":  {"ANCHORED": {}, "FAILED": {}},
		"RETRYABLE_FAILED": {"ANCHORING": {}},
		"ANCHORED":         {}, // terminal
		"FAILED":           {}, // terminal
	},
	DomainOTACampaign: {
		"DRAFT":               {"PUBLISHED": {}, "ARCHIVED": {}},
		"PUBLISHED":           {"STARTED": {}, "ARCHIVED": {}},
		"STARTED":             {"COMPLETED": {}, "STARTED_WITH_ERRORS": {}, "ABORTED": {}},
		"STARTED_WITH_ERRORS": {"COMPLETED": {}, "ABORTED": {}},
		"COMPLETED":           {}, // terminal
		"ABORTED":             {}, // terminal
		"ARCHIVED":            {}, // terminal
	},
	DomainOTAAccessGrant: {
		"ACTIVE":  {"USED": {}, "EXPIRED": {}, "REVOKED": {}, "FAILED": {}},
		"USED":    {"EXPIRED": {}, "REVOKED": {}},
		"EXPIRED": {}, // terminal
		"REVOKED": {}, // terminal
		"FAILED":  {}, // terminal
	},
	DomainDigitalKeyAuth: {
		"PENDING":   {"ACTIVE": {}, "REVOKED": {}},
		"ACTIVE":    {"SUSPENDED": {}, "EXPIRED": {}, "REVOKED": {}},
		"SUSPENDED": {"ACTIVE": {}, "REVOKED": {}},
		"EXPIRED":   {}, // terminal
		"REVOKED":   {}, // terminal
	},
	DomainCommandTask: {
		"PENDING":          {"DELIVERING": {}, "FAILED": {}},
		"DELIVERING":       {"DELIVERED": {}, "FAILED": {}, "TIMEOUT": {}},
		"DELIVERED":        {"ACKED": {}, "TIMEOUT": {}},
		"ACKED":            {}, // terminal success
		"TIMEOUT":          {"RETRYABLE_FAILED": {}},
		"RETRYABLE_FAILED": {"DELIVERING": {}, "FAILED": {}},
		"FAILED":           {}, // terminal
	},
	DomainTelemetryRetion: {
		"PENDING":    {"PROCESSING": {}},
		"PROCESSING": {"COMPLETED": {}, "FAILED": {}},
		"COMPLETED":  {}, // terminal
		"FAILED":     {}, // terminal
	},
	// V2.4 TrustEvent status lifecycle (mirrors packages/trust event.go).
	// Only FINALIZED events score; PROVISIONAL/VALIDATED accumulate but do not
	// score; REJECTED is a dead drop; FINALIZED may be REVERSED for integrity
	// damage but never re-finalized (V-TRUST Reversal / Crypto≠Event).
	DomainTrustEvent: {
		"PROVISIONAL": {"VALIDATED": {}, "REJECTED": {}},
		"VALIDATED":   {"FINALIZED": {}, "REJECTED": {}},
		"FINALIZED":   {"REVERSED": {}},
		"REVERSED":    {}, // terminal
		"REJECTED":    {}, // terminal
	},
	// V2.4 subject Restriction lifecycle (mirrors packages/trust recovery.go).
	// REVOKED is terminal except a governance-approved remediation lowers it to
	// PROBATION; PROBATION may exit to NONE only after the interval + a fresh
	// remediation (Recovery 需 Remediation).
	DomainTrustRestriction: {
		"NONE":       {"RESTRICTED": {}, "PROBATION": {}, "REVOKED": {}},
		"RESTRICTED": {"PROBATION": {}, "REVOKED": {}},
		"PROBATION":  {"NONE": {}, "RESTRICTED": {}, "REVOKED": {}},
		"REVOKED":    {"PROBATION": {}}, // governance remediation only
	},
}

// IsValidTransition reports whether transitioning from `from` to `to` is
// permitted for the given domain. An unknown domain or unknown from-state
// returns false (fail-closed: reject transitions we cannot validate).
func IsValidTransition(domain Domain, from, to string) bool {
	domainMap, ok := allowedTransitions[domain]
	if !ok {
		return false
	}
	targets, ok := domainMap[from]
	if !ok {
		return false
	}
	_, ok = targets[to]
	return ok
}

// IsTerminal reports whether `state` is a terminal state for the given domain
// (no outgoing transitions). Unknown domains / states return false.
func IsTerminal(domain Domain, state string) bool {
	domainMap, ok := allowedTransitions[domain]
	if !ok {
		return false
	}
	targets, ok := domainMap[state]
	if !ok {
		return false
	}
	return len(targets) == 0
}

// AllowedTargets returns the set of valid target states from `from` for the
// given domain. Returns nil if the domain or from-state is unknown. The
// returned slice is unsorted; callers that need deterministic ordering should
// sort it.
func AllowedTargets(domain Domain, from string) []string {
	domainMap, ok := allowedTransitions[domain]
	if !ok {
		return nil
	}
	targets, ok := domainMap[from]
	if !ok {
		return nil
	}
	out := make([]string, 0, len(targets))
	for t := range targets {
		out = append(out, t)
	}
	return out
}
