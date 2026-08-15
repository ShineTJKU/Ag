// Package trusteventsvc implements the BINDING CARD-13 canonical Trust/V2X
// domain event log.
//
//	trust_events    = domain truth log (TrustEventWriter.Post is the single
//	                  semantic writer; V2X/Governance decisions call it)
//	evidence_events = evidence integrity log
//	operations      = business operation lifecycle
//	三者不能互相冒充。
//
// trust_events is NOT the global audit timeline. The write is
// BEST_EFFORT_OBSERVABILITY (CARD-15): a failure must be logged but must not
// determine authoritative state.
package trusteventsvc

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

// ValidationError is a typed STRICT-validation failure.
type ValidationError struct{ Reason string }

func (e *ValidationError) Error() string { return "trusteventsvc: " + e.Reason }

// TrustEvent is the canonical trust_events row (up42).
type TrustEvent struct {
	TrustEventID        string
	SubjectID           string // required
	VehicleID           string
	GatewayID           string
	Domain              string // required, e.g. "V2X"
	EventType           string // required
	ReasonCode          string
	ScoreBefore         *int
	ScoreAfter          *int
	ServiceStatusBefore string
	ServiceStatusAfter  string
	EvidenceID          string
}

// Post is the SINGLE semantic writer of trust_events (CARD-13). V2X/Governance
// decisions call this; direct INSERTs are forbidden. Best-effort: the caller
// must log any returned error and never treat it as the authoritative result.
func Post(ctx context.Context, db *sql.DB, e TrustEvent) error {
	if db == nil {
		return &ValidationError{Reason: "db not configured"}
	}
	if e.SubjectID == "" || e.Domain == "" || e.EventType == "" {
		return &ValidationError{Reason: "subject_id/domain/event_type are required"}
	}
	eventID := e.TrustEventID
	if eventID == "" {
		eventID = uuid.NewString()
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO trust_events
			(trust_event_id, subject_id, vehicle_id, gateway_id, domain, event_type, reason_code,
			 score_before, score_after, service_status_before, service_status_after, evidence_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`, eventID, e.SubjectID, e.VehicleID, e.GatewayID, e.Domain, e.EventType, e.ReasonCode,
		e.ScoreBefore, e.ScoreAfter, e.ServiceStatusBefore, e.ServiceStatusAfter,
		nullableString(e.EvidenceID))
	if err != nil {
		return fmt.Errorf("trusteventsvc: insert trust event: %w", err)
	}
	return nil
}

func nullableString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
