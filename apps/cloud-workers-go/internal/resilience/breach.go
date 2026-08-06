// breach.go implements the data-breach response pipeline (preview.md §82.6) and
// the security-incident escalation used during DR (07 §7). It models the frozen
// detect -> contain -> identify -> rotate -> preserve -> assess -> notify ->
// remediate sequence as a deterministic state machine.
//
// 06 V-PRIVACY-COMPLIANCE "数据泄露响应" is covered here; the pipeline is
// evidence-driven and each transition records an audit line so the response is
// itself auditable.
package resilience

import (
	"fmt"
	"time"
)

// BreachPhase is a step in the breach response pipeline (§82.6).
type BreachPhase string

const (
	BreachDetect    BreachPhase = "DETECT"
	BreachContain   BreachPhase = "CONTAIN"
	BreachIdentify  BreachPhase = "IDENTIFY_AFFECTED"
	BreachRotate    BreachPhase = "ROTATE_KEYS_REVOKE_BINDING"
	BreachPreserve  BreachPhase = "PRESERVE_EVIDENCE"
	BreachAssess    BreachPhase = "GOVERNANCE_LEGAL_ASSESS"
	BreachNotify    BreachPhase = "NOTIFICATION_DECISION"
	BreachRemediate BreachPhase = "REMEDIATION_TRUST_EVENT"
)

// breachPipeline is the FROZEN ordered phase sequence.
var breachPipeline = []BreachPhase{
	BreachDetect, BreachContain, BreachIdentify, BreachRotate,
	BreachPreserve, BreachAssess, BreachNotify, BreachRemediate,
}

// BreachStatus is the incident progress.
type BreachStatus string

const (
	BreachOpen   BreachStatus = "OPEN"
	BreachClosed BreachStatus = "CLOSED"
)

// BreachIncident is one data-breach response record.
type BreachIncident struct {
	IncidentID   string
	DetectedAt   time.Time
	CurrentPhase BreachPhase
	Status       BreachStatus
	PhaseLog     []PhaseEntry
}

// PhaseEntry is an auditable per-phase transition.
type PhaseEntry struct {
	Phase BreachPhase
	At    time.Time
	By    string
}

// BreachResponse drives a breach incident through the frozen pipeline.
type BreachResponse struct {
	incidents map[string]*BreachIncident
}

// NewBreachResponse returns a responder.
func NewBreachResponse() *BreachResponse {
	return &BreachResponse{incidents: map[string]*BreachIncident{}}
}

// Open starts a breach incident (DETECT is the first phase by definition).
func (b *BreachResponse) Open(incidentID, by string, at time.Time) (*BreachIncident, error) {
	if incidentID == "" {
		return nil, fmt.Errorf("breach: incident_id required")
	}
	if _, exists := b.incidents[incidentID]; exists {
		return nil, fmt.Errorf("breach: incident %s already open", incidentID)
	}
	inc := &BreachIncident{
		IncidentID: incidentID, DetectedAt: at.UTC(), CurrentPhase: BreachDetect,
		Status:   BreachOpen,
		PhaseLog: []PhaseEntry{{Phase: BreachDetect, At: at.UTC(), By: by}},
	}
	b.incidents[incidentID] = inc
	return inc, nil
}

// AdvancePhase moves the incident to the next frozen phase in locked order.
// A phase cannot be skipped. On the final phase completion the incident is
// CLOSED.
func (b *BreachResponse) AdvancePhase(incidentID, by string, at time.Time) (*BreachIncident, error) {
	inc, ok := b.incidents[incidentID]
	if !ok {
		return nil, fmt.Errorf("breach: unknown incident %s", incidentID)
	}
	if inc.Status == BreachClosed {
		return nil, fmt.Errorf("breach: incident %s already closed", incidentID)
	}
	idx := -1
	for i, p := range breachPipeline {
		if p == inc.CurrentPhase {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, fmt.Errorf("breach: unknown current phase %q", inc.CurrentPhase)
	}
	if idx+1 >= len(breachPipeline) {
		// Reaching the final phase transitions the incident to CLOSED. The final
		// phase was already logged when it was advanced into; we do not duplicate
		// it here.
		inc.Status = BreachClosed
		return inc, nil
	}
	next := breachPipeline[idx+1]
	inc.CurrentPhase = next
	inc.PhaseLog = append(inc.PhaseLog, PhaseEntry{Phase: next, At: at.UTC(), By: by})
	return inc, nil
}

// Incident returns a copy of an incident, or nil.
func (b *BreachResponse) Incident(id string) *BreachIncident {
	if inc, ok := b.incidents[id]; ok {
		c := *inc
		return &c
	}
	return nil
}

// History returns all incidents (ordered additively).
func (b *BreachResponse) History() []*BreachIncident {
	out := []*BreachIncident{}
	for _, inc := range b.incidents {
		c := *inc
		out = append(out, &c)
	}
	return out
}
