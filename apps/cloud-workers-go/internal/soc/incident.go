package soc

import (
	"context"
	"database/sql"
	"time"
)

// IncidentCase is an SOC incident record linked to an evidence object, an alert
// delivery, or an audit export, so investigation is traceable.
type IncidentCase struct {
	CaseID     string
	Title      string
	Severity   string
	Status     string
	SourceType string
	SourceID   string
	Details    string
	AssignedTo string
	ClosedAt   *time.Time
}

// IncidentManager provides CRUD for incident_cases.
type IncidentManager struct {
	db *sql.DB
}

// NewIncidentManager returns an IncidentManager backed by db.
func NewIncidentManager(db *sql.DB) *IncidentManager { return &IncidentManager{db: db} }

// OpenCase creates a new incident in OPEN status.
func (m *IncidentManager) OpenCase(ctx context.Context, caseID, title, severity, sourceType, sourceID, details, assignedTo string) error {
	_, err := m.db.ExecContext(ctx, `
INSERT INTO incident_cases (case_id, title, severity, status, source_type, source_id, details, assigned_to, created_at, updated_at)
VALUES (?, ?, ?, 'OPEN', ?, ?, ?, ?, NOW(), NOW())
ON DUPLICATE KEY UPDATE title = VALUES(title), severity = VALUES(severity), source_type = VALUES(source_type), source_id = VALUES(source_id), updated_at = NOW()
`, caseID, title, severity, sourceType, sourceID, details, assignedTo)
	return err
}

// SetStatus transitions an incident's status and sets closed_at when CLOSED.
func (m *IncidentManager) SetStatus(ctx context.Context, caseID, status string) error {
	if status == "CLOSED" {
		_, err := m.db.ExecContext(ctx, `UPDATE incident_cases SET status = ?, closed_at = NOW(), updated_at = NOW() WHERE case_id = ?`, status, caseID)
		return err
	}
	_, err := m.db.ExecContext(ctx, `UPDATE incident_cases SET status = ?, updated_at = NOW() WHERE case_id = ?`, status, caseID)
	return err
}

// Get returns a single incident.
func (m *IncidentManager) Get(ctx context.Context, caseID string) (*IncidentCase, error) {
	var c IncidentCase
	var sourceID, details, assigned sql.NullString
	var closedAt sql.NullTime
	err := m.db.QueryRowContext(ctx, `
SELECT case_id, title, severity, status, source_type, source_id, details, assigned_to, closed_at
FROM incident_cases WHERE case_id = ?
`, caseID).Scan(&c.CaseID, &c.Title, &c.Severity, &c.Status, &c.SourceType, &sourceID, &details, &assigned, &closedAt)
	if err != nil {
		return nil, err
	}
	c.SourceID = sourceID.String
	c.Details = details.String
	c.AssignedTo = assigned.String
	if closedAt.Valid {
		t := closedAt.Time
		c.ClosedAt = &t
	}
	return &c, nil
}

// ListOpen returns incidents that are not CLOSED, newest first.
func (m *IncidentManager) ListOpen(ctx context.Context, limit int) ([]IncidentCase, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := m.db.QueryContext(ctx, `
SELECT case_id, title, severity, status, source_type, COALESCE(source_id,''), COALESCE(details,''), COALESCE(assigned_to,'')
FROM incident_cases WHERE status != 'CLOSED' ORDER BY created_at DESC LIMIT ?
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []IncidentCase
	for rows.Next() {
		var c IncidentCase
		var sourceID, details, assigned string
		if err := rows.Scan(&c.CaseID, &c.Title, &c.Severity, &c.Status, &c.SourceType, &sourceID, &details, &assigned); err != nil {
			return nil, err
		}
		c.SourceID = sourceID
		c.Details = details
		c.AssignedTo = assigned
		out = append(out, c)
	}
	return out, rows.Err()
}
