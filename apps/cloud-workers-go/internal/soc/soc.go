package soc

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"
)

// Soc groups the WP9 observability components around a single MySQL handle.
// It is the assembly point a cloud worker or a /metrics handler can call to
// produce a rendered Prometheus snapshot plus the current SOC dashboard state.
type Soc struct {
	db       *sql.DB
	outbox   *EvidenceOutbox
	recon    *Reconciler
	alerts   *AlertManager
	incident *IncidentManager
	export   *ExportWriter
	metrics  *Metrics
	log      *log.Logger
}

// New returns a Soc bound to db.
func New(db *sql.DB, logger *log.Logger) *Soc {
	if logger == nil {
		logger = log.Default()
	}
	return &Soc{
		db:       db,
		outbox:   NewEvidenceOutbox(db),
		recon:    NewReconciler(db),
		alerts:   NewAlertManager(db),
		incident: NewIncidentManager(db),
		export:   NewExportWriter(db),
		metrics:  NewMetrics(),
		log:      logger,
	}
}

// Snapshot runs one reconciliation sweep and exports a deterministic Prometheus
// text snapshot covering outbox backlog, last reconcile outcome, open incidents
// and alert deliveries in the last hour. It returns the rendered text.
func (s *Soc) Snapshot(ctx context.Context) (string, error) {
	reconIssues, err := s.recon.Run(ctx)
	if err != nil {
		return "", fmt.Errorf("soc snapshot reconcile: %w", err)
	}

	m := s.metrics
	if m == nil {
		m = NewMetrics()
	}

	pending, err := s.outbox.CountPending(ctx)
	if err != nil {
		return "", err
	}
	m.Gauge("aegisdrive_evidence_outbox_pending", "Evidence intents awaiting anchor", float64(pending), nil)
	m.Gauge("aegisdrive_reconcile_found_issues", "Issues found in last reconcile run", float64(reconIssues), nil)

	openInc, err := s.incident.ListOpen(ctx, 1000)
	if err != nil {
		return "", err
	}
	m.Gauge("aegisdrive_incident_open", "Open incident cases", float64(len(openInc)), nil)

	// Alert deliveries in last hour (proxy for alert routing health).
	var delivered int64
	_ = s.db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM alert_deliveries WHERE created_at >= DATE_SUB(NOW(), INTERVAL 1 HOUR)
`).Scan(&delivered)
	m.Counter("aegisdrive_alert_deliveries_total", "Alert deliveries in the last hour", float64(delivered), nil)

	return m.Render(), nil
}

// RunLoop is a blocking worker loop: it periodically takes a Snapshot and logs
// its outcome. It is intended for a dedicated soc-worker process. ctx.Done()
// stops the loop.
func (s *Soc) RunLoop(ctx context.Context, interval time.Duration) error {
	if interval <= 0 {
		interval = 60 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if _, err := s.Snapshot(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			s.log.Printf("soc-worker snapshot error=%v", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
