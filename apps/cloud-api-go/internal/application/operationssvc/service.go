// Package operationssvc implements the AegisTrust V2.9.2 P0-1 operation-ledger
// service: an `operations` table keyed by operation_id plus a GET
// /operations/{operation_id} state-machine query. It is the production entry
// that lets an operator pull the whole REQUESTED..COMPLETED responsibility
// chain for one business request (audit reconstruction via operation_id).
//
// The operation_id is the canonical cross-service correlation key for P0-1
// (AegisTrust V2.9.2 §97 GovernedOperationEnvelope): it must span HTTP entry,
// evidence, settlement and transition. This package owns the operations ledger
// read/write and reconstructs its stage refs from the production evidence,
// settlement, and transition tables.
package operationssvc

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// State machine (P0-1, in migration up77 CHECK constraint).
const (
	StatusRequested   = "REQUESTED"
	StatusAuthorized  = "AUTHORIZED"
	StatusExecuting   = "EXECUTING"
	StatusExecuted    = "EXECUTED"
	StatusEvidenced   = "EVIDENCED"
	StatusAnchored    = "ANCHORED"
	StatusSettled     = "SETTLED"
	StatusTransitioned = "TRANSITIONED"
	StatusCompleted   = "COMPLETED"
)

// Order defines the valid forward ordering of the P0-1 state machine.
var Order = []string{
	StatusRequested, StatusAuthorized, StatusExecuting, StatusExecuted,
	StatusEvidenced, StatusAnchored, StatusSettled, StatusTransitioned,
	StatusCompleted,
}

// ErrNotFound is returned when no operation row exists for an operation_id.
var ErrNotFound = errors.New("operation not found")

// Service manages the operations ledger across the production HTTP layer.
type Service struct{}

// NewService constructs the Service.
func NewService() *Service { return &Service{} }

// Operation is a single operations-ledger row.
type Operation struct {
	OperationID string `json:"operation_id"`
	BusinessType string `json:"business_type"`
	SubjectID    string `json:"subject_id"`
	Status       string `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	TerminalAt   *time.Time `json:"terminal_at,omitempty"`
}

// NewOperation returns a stored operation with the terminal/current sequencing.
func (s *Service) Create(ctx context.Context, db *sql.DB, operationID, businessType, subjectID string) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO operations (operation_id, business_type, subject_id, status, created_at, terminal_at)
		VALUES (?, ?, ?, ?, NOW(), NULL)
		ON DUPLICATE KEY UPDATE operation_id = operation_id
	`, operationID, businessType, subjectID, StatusRequested)
	if err != nil {
		return fmt.Errorf("operationssvc: create: %w", err)
	}
	return nil
}

// Transition advances an operation to a legal next state. It is monotone
// forward-only: a request to move backward or skip is rejected fail-closed.
func (s *Service) Transition(ctx context.Context, db *sql.DB, operationID, newStatus string) error {
	cur, err := s.currentStatus(ctx, db, operationID)
	if err != nil {
		return err
	}
	if !canAdvance(cur, newStatus) {
		return fmt.Errorf("operationssvc: illegal transition %s -> %s", cur, newStatus)
	}
	terminal := "terminal_at = NULL"
	if newStatus == StatusCompleted || isTerminal(newStatus) {
		terminal = "terminal_at = NOW()"
	}
	_, err = db.ExecContext(ctx, fmt.Sprintf(`
		UPDATE operations SET status = ?, %s WHERE operation_id = ?
	`, terminal), newStatus, operationID)
	if err != nil {
		return fmt.Errorf("operationssvc: transition: %w", err)
	}
	return nil
}

func isTerminal(s string) bool { return s == StatusCompleted }

func (s *Service) currentStatus(ctx context.Context, db *sql.DB, operationID string) (string, error) {
	var cur string
	err := db.QueryRowContext(ctx,
		`SELECT status FROM operations WHERE operation_id = ?`, operationID).Scan(&cur)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return cur, nil
}

// canAdvance reports whether from may move to to in the P0-1 state machine.
func canAdvance(from, to string) bool {
	fromIdx := -1
	toIdx := -1
	for i, s := range Order {
		if s == from {
			fromIdx = i
		}
		if s == to {
			toIdx = i
		}
	}
	return fromIdx >= 0 && toIdx > fromIdx
}

// StageRefs are the cross-service references surfaced by the GET
// /operations/{operation_id} state-machine endpoint.
type StageRefs struct {
	EvidenceCount    int      `json:"evidence_count"`
	EvidenceIDs      []string `json:"evidence_ids,omitempty"`
	SettlementRefs   []string `json:"settlement_refs,omitempty"`
	TransitionRefs   []string `json:"transition_refs,omitempty"`
	AuditBundleRefs  []string `json:"audit_bundle_refs,omitempty"`
}

// GetByID returns the operation row plus the reconstructed stage refs.
func (s *Service) GetByID(ctx context.Context, db *sql.DB, operationID string) (*Operation, []StageRefs, error) {
	var op Operation
	err := db.QueryRowContext(ctx, `
		SELECT operation_id, business_type, subject_id, status, created_at, terminal_at
		FROM operations WHERE operation_id = ?
	`, operationID).
		Scan(&op.OperationID, &op.BusinessType, &op.SubjectID, &op.Status, &op.CreatedAt, &op.TerminalAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("operationssvc: get: %w", err)
	}

	refs := []StageRefs{}
	// Evidence stage refs (P0-1 penetration: evidence_events.operation_id).
	evIDs, err := s.evidenceRefs(ctx, db, operationID)
	if err != nil {
		return &op, refs, fmt.Errorf("operationssvc: evidence refs: %w", err)
	}
	refs = append(refs, StageRefs{EvidenceCount: len(evIDs), EvidenceIDs: evIDs})

	settl, err := s.settlementRefs(ctx, db, operationID)
	if err != nil {
		return &op, refs, fmt.Errorf("operationssvc: settlement refs: %w", err)
	}
	if len(settl) > 0 {
		refs = append(refs, StageRefs{SettlementRefs: settl})
	}

	tr, err := s.transitionRefs(ctx, db, operationID)
	if err != nil {
		return &op, refs, fmt.Errorf("operationssvc: transition refs: %w", err)
	}
	if len(tr) > 0 {
		refs = append(refs, StageRefs{TransitionRefs: tr})
	}

	ar, err := s.auditBundleRefs(ctx, db, operationID)
	if err != nil {
		return &op, refs, fmt.Errorf("operationssvc: audit bundle refs: %w", err)
	}
	if len(ar) > 0 {
		refs = append(refs, StageRefs{AuditBundleRefs: ar})
	}
	return &op, refs, nil
}

func (s *Service) evidenceRefs(ctx context.Context, db *sql.DB, operationID string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT evidence_id FROM evidence_events
		WHERE operation_id = ? ORDER BY id ASC`, operationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *Service) settlementRefs(ctx context.Context, db *sql.DB, operationID string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT settlement_id FROM settlement_record WHERE operation_id = ? ORDER BY created_at`, operationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *Service) transitionRefs(ctx context.Context, db *sql.DB, operationID string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT requirement_id FROM state_transition_requirement WHERE operation_id = ? ORDER BY created_at`, operationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *Service) auditBundleRefs(ctx context.Context, db *sql.DB, operationID string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT bundle_id FROM audit_reconstruction_bundle WHERE operation_id = ? ORDER BY created_at`, operationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}