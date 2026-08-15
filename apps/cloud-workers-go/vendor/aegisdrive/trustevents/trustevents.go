// Package trustevents implements the BINDING CARD-13 canonical Trust/V2X
// domain event log SINGLE semantic writer (CARD-19 single-source pattern).
//
//	trust_events    = domain truth log (Post is the ONLY semantic writer;
//	                  V2X/Governance decisions in cloud-api AND the OTA E2E
//	                  orchestrator in cloud-workers BOTH call Post)
//	evidence_events = evidence integrity log
//	operations      = business operation lifecycle
//	三者不能互相冒充。
//
// This package is the shared single implementation source: cloud-api's
// internal trusteventsvc delegates here, and cloud-workers-go's OTA E2E store
// calls here directly. A direct INSERT INTO trust_events outside this package
// is a CARD-13 violation (guarded by p305_guard_test / worker guard tests).
//
// trust_events is NOT the global audit timeline. The write is
// BEST_EFFORT_OBSERVABILITY (CARD-15): a failure must be logged but must not
// determine authoritative state.
package trustevents

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

// ValidationError is a typed STRICT-validation failure.
type ValidationError struct{ Reason string }

func (e *ValidationError) Error() string { return "trustevents: " + e.Reason }

// TrustEvent is the canonical trust_events row (up42).
type TrustEvent struct {
	TrustEventID        string
	SubjectID           string // required
	VehicleID           string
	GatewayID           string
	Domain              string // required, e.g. "V2X" / "OTA"
	EventType           string // required
	ReasonCode          string
	ScoreBefore         *int
	ScoreAfter          *int
	ServiceStatusBefore string
	ServiceStatusAfter  string
	EvidenceID          string
}

// Post is the SINGLE semantic writer of trust_events (CARD-13). All writers —
// cloud-api V2X/Governance decisions and cloud-workers OTA E2E feedback —
// MUST go through this function; direct INSERTs are forbidden.
//
// Idempotent by design: the INSERT uses ON DUPLICATE KEY UPDATE so a caller
// that supplies a deterministic TrustEventID (e.g. the OTA orchestrator's
// hexID("trust", operationID)) can safely replay the same event without a
// duplicate row, while a caller that leaves TrustEventID empty (cloud-api
// uuid path) gets a fresh event each call. Best-effort: the caller must log
// any returned error and never treat it as the authoritative result.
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
		ON DUPLICATE KEY UPDATE
			score_after = VALUES(score_after),
			service_status_after = VALUES(service_status_after),
			evidence_id = VALUES(evidence_id)
	`, eventID, e.SubjectID, e.VehicleID, e.GatewayID, e.Domain, e.EventType, e.ReasonCode,
		e.ScoreBefore, e.ScoreAfter, e.ServiceStatusBefore, e.ServiceStatusAfter,
		nullableString(e.EvidenceID))
	if err != nil {
		return fmt.Errorf("trustevents: insert trust event: %w", err)
	}
	return nil
}

func nullableString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
