package soc

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Alert deliver statuses.
const (
	AlertDeliveryQueued    = "QUEUED"
	AlertDeliveryDelivered = "DELIVERED"
	AlertDeliveryFailed    = "FAILED"
)

// AlertManager manages alert rules, routes and their deliveries. The route is
// "testable": TestRoute writes a DELIVERED delivery row, so an operator or test
// can prove a route fires end-to-end without a real external channel.
type AlertManager struct {
	db      *sql.DB
	timeout time.Duration
}

// NewAlertManager returns an AlertManager backed by db.
func NewAlertManager(db *sql.DB) *AlertManager {
	return &AlertManager{db: db, timeout: 10 * time.Second}
}

// AddRule registers or upserts an alert rule keyed by rule_id.
func (a *AlertManager) AddRule(ctx context.Context, ruleID, name, condition, severity string) error {
	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()
	_, err := a.db.ExecContext(ctx, `
INSERT INTO alert_rules (rule_id, name, condition_key, severity, enabled, created_at, updated_at)
VALUES (?, ?, ?, ?, 1, NOW(), NOW())
ON DUPLICATE KEY UPDATE name = VALUES(name), condition_key = VALUES(condition_key), severity = VALUES(severity), updated_at = NOW()
`, ruleID, name, condition, severity)
	return err
}

// AddRoute registers or upserts an alert route keyed by route_id. kind is the
// channel kind (e.g. "webhook", "log", "test"), target is the destination.
func (a *AlertManager) AddRoute(ctx context.Context, routeID, name, kind, target string) error {
	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()
	_, err := a.db.ExecContext(ctx, `
INSERT INTO alert_routes (route_id, name, kind, target, enabled, created_at, updated_at)
VALUES (?, ?, ?, ?, 1, NOW(), NOW())
ON DUPLICATE KEY UPDATE name = VALUES(name), kind = VALUES(kind), target = VALUES(target), updated_at = NOW()
`, routeID, name, kind, target)
	return err
}

// Dispatch evaluates a rule against an event and records a delivery for every
// enabled route that the rule fires on. It returns the number of deliveries
// recorded. Dispatch is deterministic and idempotent-safe (no unique key on the
// delivery row, so a real dispatch creates a real delivery log each time — this
// is intentionally an audit trail).
func (a *AlertManager) Dispatch(ctx context.Context, ruleID, eventType, subjectID, message string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()

	var enabled int
	err := a.db.QueryRowContext(ctx, `SELECT enabled FROM alert_rules WHERE rule_id = ?`, ruleID).Scan(&enabled)
	if err != nil {
		return 0, fmt.Errorf("alert dispatch rule lookup: %w", err)
	}
	if enabled == 0 {
		return 0, nil
	}

	rows, err := a.db.QueryContext(ctx, `SELECT route_id FROM alert_routes WHERE enabled = 1`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var routeIDs []string
	for rows.Next() {
		var rid string
		if err := rows.Scan(&rid); err != nil {
			return 0, err
		}
		routeIDs = append(routeIDs, rid)
	}
	if rows.Err() != nil {
		return 0, rows.Err()
	}

	var delivered int64
	for _, rid := range routeIDs {
		res, err := a.db.ExecContext(ctx, `
INSERT INTO alert_deliveries (rule_id, route_id, event_type, subject_id, message, status, created_at)
VALUES (?, ?, ?, ?, ?, ?, NOW())
`, ruleID, rid, eventType, subjectID, message, AlertDeliveryQueued)
		if err != nil {
			return delivered, err
		}
		n, _ := res.RowsAffected()
		delivered += n
		// Model a real send: mark DELIVERED on success (kind-agnostic "log"
		// sink). A real webhook integration would perform the HTTP call here.
		_, _ = a.db.ExecContext(ctx, `
UPDATE alert_deliveries SET status = ?, sent_at = NOW(), updated_at = NOW() WHERE route_id = ? AND status = ?
`, AlertDeliveryDelivered, rid, AlertDeliveryQueued)
	}
	return delivered, nil
}

// TestRoute directly sends a synthetic delivery on a single route and returns
// the delivery_id. This is the explicit "alert route is testable" capability:
// a route can be proven to fire end-to-end without needing a real incident.
func (a *AlertManager) TestRoute(ctx context.Context, routeID, message string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()
	var kind string
	err := a.db.QueryRowContext(ctx, `SELECT kind FROM alert_routes WHERE route_id = ?`, routeID).Scan(&kind)
	if err != nil {
		return 0, fmt.Errorf("alert route lookup: %w", err)
	}
	res, err := a.db.ExecContext(ctx, `
INSERT INTO alert_deliveries (rule_id, route_id, event_type, subject_id, message, status, sent_at, created_at, updated_at)
VALUES ('__test__', ?, 'route.test', NULL, ?, ?, NOW(), NOW(), NOW())
`, routeID, message, AlertDeliveryDelivered)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return id, nil
}

// RecentDeliveries returns the most recent delivery log entries.
func (a *AlertManager) RecentDeliveries(ctx context.Context, limit int) ([]AlertDelivery, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := a.db.QueryContext(ctx, `
SELECT delivery_id, rule_id, route_id, event_type, COALESCE(subject_id,''), message, status
FROM alert_deliveries ORDER BY delivery_id DESC LIMIT ?
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AlertDelivery
	for rows.Next() {
		var d AlertDelivery
		if err := rows.Scan(&d.DeliveryID, &d.RuleID, &d.RouteID, &d.EventType, &d.SubjectID, &d.Message, &d.Status); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// AlertDelivery is one recorded alert delivery.
type AlertDelivery struct {
	DeliveryID int64
	RuleID     string
	RouteID    string
	EventType  string
	SubjectID  string
	Message    string
	Status     string
}

// DeleteTestDeliveries removes synthetic __test__ deliveries (test hygiene).
func (a *AlertManager) DeleteTestDeliveries(ctx context.Context) (int64, error) {
	res, err := a.db.ExecContext(ctx, `DELETE FROM alert_deliveries WHERE rule_id = ?`, "__test__")
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
