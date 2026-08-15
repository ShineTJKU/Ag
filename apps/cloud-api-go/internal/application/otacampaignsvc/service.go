package otacampaignsvc

// otacampaignsvc implements the BINDING CARD-04 canonical OTA campaign state
// machine (owner adjudication 2026-08-15):
//
//	OtaCampaignState      = DRAFT / READY / RUNNING / PAUSED / COMPLETED / FAILED / CANCELLED
//	OtaAuthorizationState = UNKNOWN / PENDING / GRANTED / DENIED / BLOCKED   (orthogonal)
//
//	START: READY + Authorization=GRANTED → RUNNING
//
// There is NO canonical STARTED. /start, /actions START and workers MUST go
// through Transition — the single transition owner (BINDING matrix §3.4).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// OtaCampaignState is the canonical campaign lifecycle (CARD-04).
type OtaCampaignState string

const (
	CampaignDraft     OtaCampaignState = "DRAFT"
	CampaignReady     OtaCampaignState = "READY"
	CampaignRunning   OtaCampaignState = "RUNNING"
	CampaignPaused    OtaCampaignState = "PAUSED"
	CampaignCompleted OtaCampaignState = "COMPLETED"
	CampaignFailed    OtaCampaignState = "FAILED"
	CampaignCancelled OtaCampaignState = "CANCELLED"
)

// OtaAuthorizationState is the orthogonal campaign authorization dimension.
type OtaAuthorizationState string

const (
	AuthUnknown OtaAuthorizationState = "UNKNOWN"
	AuthPending OtaAuthorizationState = "PENDING"
	AuthGranted OtaAuthorizationState = "GRANTED"
	AuthDenied  OtaAuthorizationState = "DENIED"
	AuthBlocked OtaAuthorizationState = "BLOCKED"
)

// CampaignAction is a transition request on the canonical state machine.
type CampaignAction string

const (
	ActionPublish  CampaignAction = "PUBLISH"  // DRAFT → READY
	ActionStart    CampaignAction = "START"    // READY + GRANTED → RUNNING
	ActionPause    CampaignAction = "PAUSE"    // RUNNING → PAUSED
	ActionResume   CampaignAction = "RESUME"   // PAUSED → RUNNING
	ActionComplete CampaignAction = "COMPLETE" // RUNNING/PAUSED → COMPLETED
	ActionFail     CampaignAction = "FAIL"     // RUNNING/PAUSED → FAILED
	ActionCancel   CampaignAction = "CANCEL"   // READY/PAUSED/RUNNING → CANCELLED
)

// allowedTransitions is the frozen CARD-04 transition table.
// (from, action, authorization-required) → to.
var allowedTransitions = map[OtaCampaignState]map[CampaignAction]OtaCampaignState{
	CampaignDraft:     {ActionPublish: CampaignReady},
	CampaignReady:     {ActionStart: CampaignRunning, ActionCancel: CampaignCancelled},
	CampaignRunning:   {ActionPause: CampaignPaused, ActionComplete: CampaignCompleted, ActionFail: CampaignFailed, ActionCancel: CampaignCancelled},
	CampaignPaused:    {ActionResume: CampaignRunning, ActionComplete: CampaignCompleted, ActionFail: CampaignFailed, ActionCancel: CampaignCancelled},
	CampaignCompleted: {},
	CampaignFailed:    {},
	CampaignCancelled: {},
}

// ErrCampaignNotFound is returned by Transition when the campaign does not
// exist (HTTP 404 semantics). AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1
// F-006: previously the raw "sql: no rows" error escaped to handlers and
// surfaced as HTTP 500 on /actions for an unknown campaign.
var ErrCampaignNotFound = errors.New("otacampaignsvc: campaign not found")

// TransitionError is a typed validation failure (HTTP 409 semantics).
type TransitionError struct{ Reason string }

func (e *TransitionError) Error() string { return "otacampaignsvc: invalid transition: " + e.Reason }

// validateTransition is the pure CARD-04 state machine. It returns the target
// state or a TransitionError. START additionally requires Authorization=GRANTED;
// otherwise the campaign stays BLOCKED-eligible (caller reports BLOCKED).
func validateTransition(from OtaCampaignState, action CampaignAction, auth OtaAuthorizationState) (OtaCampaignState, error) {
	if action == ActionStart && auth != AuthGranted {
		return "", &TransitionError{Reason: "START requires Authorization=GRANTED (CARD-04)"}
	}
	target, ok := allowedTransitions[from][action]
	if !ok {
		return "", &TransitionError{Reason: fmt.Sprintf("no transition %s from %s (CARD-04)", action, from)}
	}
	return target, nil
}

// Transition applies a single canonical transition to ota_campaigns.status —
// the ONLY status write path for campaign lifecycle (BINDING §3.4 single
// transition owner). Idempotent: repeating an already-reached terminal state
// is a no-op success.
func Transition(ctx context.Context, db *sql.DB, campaignID string, action CampaignAction, auth OtaAuthorizationState) (OtaCampaignState, error) {
	var current string
	err := db.QueryRowContext(ctx,
		`SELECT status FROM ota_campaigns WHERE campaign_id = ?`, campaignID).Scan(&current)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrCampaignNotFound
		}
		return "", fmt.Errorf("otacampaignsvc: load campaign: %w", err)
	}
	from := OtaCampaignState(current)
	// Idempotent terminal: reaching an already-terminal state is a no-op.
	if isTerminal(from) {
		return from, nil
	}
	// Idempotent repeat transitions: re-publishing a READY campaign or
	// re-starting a RUNNING campaign is a no-op success (retry-safe).
	if (action == ActionPublish && from == CampaignReady) ||
		(action == ActionStart && from == CampaignRunning) {
		return from, nil
	}
	target, err := validateTransition(from, action, auth)
	if err != nil {
		return "", err
	}
	if _, err := db.ExecContext(ctx,
		`UPDATE ota_campaigns
		 SET status = ?,
		     started_at = CASE WHEN ? = 'RUNNING' AND started_at IS NULL THEN NOW() ELSE started_at END,
		     completed_at = CASE WHEN ? IN ('COMPLETED','FAILED','CANCELLED') THEN NOW() ELSE completed_at END,
		     updated_at = NOW()
		 WHERE campaign_id = ?`,
		string(target), string(target), string(target), campaignID); err != nil {
		return "", fmt.Errorf("otacampaignsvc: transition write: %w", err)
	}
	return target, nil
}

func isTerminal(s OtaCampaignState) bool {
	return s == CampaignCompleted || s == CampaignFailed || s == CampaignCancelled
}
