// Package outbox implements the durable DB→MQTT outbox (ADR-014 R9,
// CR-16, TASK-052 M3). Business transactions enqueue a message; an
// independent Publisher claims rows, publishes over MQTT QoS1 and marks
// PUBLISHED only after PUBACK. A broker outage never loses a message: the
// row stays PENDING and is retried (DB commit success ≠ publish success).
// Claiming uses FOR UPDATE SKIP LOCKED + worker_id (aligned with the SOC
// evidence outbox precedent, internal/soc/outbox.go).
package outbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Status values for message_outbox.
const (
	StatusPending   = "PENDING"
	StatusPublished = "PUBLISHED"
	StatusFailed    = "FAILED"
)

// Message is one outbox row (the durable publish intent).
type Message struct {
	ID          int64
	MessageID   string
	Topic       string
	MessageType string
	VehicleID   string
	Payload     []byte
	QoS         byte
	Status      string
	Attempt     int
	LastError   string
	CreatedAt   time.Time
}

// Outbox is the durable message queue backing store.
type Outbox struct {
	db      *sql.DB
	timeout time.Duration
}

var schemaDDL = []string{
	`CREATE TABLE IF NOT EXISTS message_outbox (
		id            BIGINT AUTO_INCREMENT PRIMARY KEY,
		message_id    VARCHAR(64) NOT NULL,
		topic         VARCHAR(255) NOT NULL,
		message_type  VARCHAR(64) NOT NULL,
		vehicle_id    VARCHAR(64) NOT NULL,
		payload       LONGBLOB NOT NULL,
		qos           TINYINT NOT NULL DEFAULT 1,
		status        VARCHAR(16) NOT NULL DEFAULT 'PENDING',
		attempt_count INT NOT NULL DEFAULT 0,
		worker_id     VARCHAR(64) NOT NULL DEFAULT '',
		last_error    TEXT NULL,
		published_at  DATETIME NULL,
		created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uk_msg_outbox_message_id (message_id),
		KEY idx_msg_outbox_status (status)
	) ENGINE=InnoDB`,
}

// New builds the outbox and applies the schema (idempotent).
func New(db *sql.DB) (*Outbox, error) {
	if db == nil {
		return nil, errors.New("outbox: nil db")
	}
	o := &Outbox{db: db, timeout: 10 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), o.timeout)
	defer cancel()
	for _, ddl := range schemaDDL {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return nil, fmt.Errorf("outbox schema: %w", err)
		}
	}
	return o, nil
}

// Enqueue inserts a publish intent as PENDING. It is idempotent on
// message_id (duplicate insert is a no-op returning the existing id).
// Call inside the business transaction with the canonical state update.
func (o *Outbox) Enqueue(ctx context.Context, m Message) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	res, err := o.db.ExecContext(ctx, `
INSERT INTO message_outbox (message_id, topic, message_type, vehicle_id, payload, qos, status)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE message_id = message_id
`, m.MessageID, m.Topic, m.MessageType, m.VehicleID, m.Payload, m.QoS, StatusPending)
	if err != nil {
		return 0, fmt.Errorf("outbox enqueue: %w", err)
	}
	if id, err := res.LastInsertId(); err == nil && id > 0 {
		return id, nil
	}
	var id int64
	err = o.db.QueryRowContext(ctx, `SELECT id FROM message_outbox WHERE message_id = ?`, m.MessageID).Scan(&id)
	return id, err
}

// ClaimBatch atomically claims up to limit PENDING rows for workerID
// (FOR UPDATE SKIP LOCKED). Crashes after claim are recovered by RecoverStuck.
func (o *Outbox) ClaimBatch(ctx context.Context, workerID string, limit int) ([]Message, error) {
	tx, err := o.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
SELECT id, message_id, topic, message_type, vehicle_id, payload, qos, status, attempt_count, COALESCE(last_error,'')
FROM message_outbox
WHERE status = ?
ORDER BY id ASC
LIMIT ? FOR UPDATE SKIP LOCKED
`, StatusPending, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []Message
	for rows.Next() {
		var m Message
		var lastErr string
		if err := rows.Scan(&m.ID, &m.MessageID, &m.Topic, &m.MessageType, &m.VehicleID, &m.Payload, &m.QoS, &m.Status, &m.Attempt, &lastErr); err != nil {
			return nil, err
		}
		m.LastError = lastErr
		msgs = append(msgs, m)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	if len(msgs) == 0 {
		return nil, nil
	}
	for _, m := range msgs {
		if _, err := tx.ExecContext(ctx, `
UPDATE message_outbox SET status = ?, worker_id = ?, attempt_count = attempt_count + 1, updated_at = NOW() WHERE id = ?
`, StatusPending, workerID, m.ID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return msgs, nil
}

// MarkPublished records a successful PUBACK (PUBLISHED). A PUBLISHED row is
// never claimed again — crash after publish before mark is the only at-risk
// window and is reconciled by dedup on the consumer side (R10).
func (o *Outbox) MarkPublished(ctx context.Context, messageID string) error {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	_, err := o.db.ExecContext(ctx, `
UPDATE message_outbox SET status = ?, worker_id = '', published_at = NOW(), last_error = NULL, updated_at = NOW() WHERE message_id = ?
`, StatusPublished, messageID)
	if err != nil {
		return fmt.Errorf("outbox mark published: %w", err)
	}
	return nil
}

// Fail records a publish failure (FAILED) and clears the worker lock so a
// later run or operator can inspect/retry.
func (o *Outbox) Fail(ctx context.Context, messageID string, cause error) error {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	_, err := o.db.ExecContext(ctx, `
UPDATE message_outbox SET status = ?, worker_id = '', last_error = ?, updated_at = NOW() WHERE message_id = ?
`, StatusFailed, cause.Error(), messageID)
	if err != nil {
		return fmt.Errorf("outbox fail: %w", err)
	}
	return nil
}

// RecoverStuck clears the worker lock on rows claimed by a worker whose lease
// has not renewed (worker_id set and updated_at older than threshold), so a
// crashed publisher's work is reclaimed (crash after claim, before mark).
func (o *Outbox) RecoverStuck(ctx context.Context, threshold time.Duration) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	res, err := o.db.ExecContext(ctx, `
UPDATE message_outbox SET worker_id = '', updated_at = NOW()
WHERE worker_id != '' AND updated_at < DATE_SUB(NOW(), INTERVAL ? SECOND)
`, int64(threshold.Seconds()))
	if err != nil {
		return 0, fmt.Errorf("outbox recover stuck: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// CountByStatus returns the number of rows in a status (evidence helper).
func (o *Outbox) CountByStatus(ctx context.Context, status string) (int64, error) {
	var n int64
	err := o.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_outbox WHERE status = ?`, status).Scan(&n)
	return n, err
}

// Publisher is the independent outbox→MQTT worker (ADR-014 R9).
type Publisher struct {
	outbox    *Outbox
	publish   func(ctx context.Context, topic string, payload []byte) error
	workerID  string
	interval  time.Duration
	batchSize int
}

// NewPublisher builds a publisher. publish is the MQTT QoS1 publish adapter.
func NewPublisher(o *Outbox, publish func(ctx context.Context, topic string, payload []byte) error, workerID string) *Publisher {
	return &Publisher{outbox: o, publish: publish, workerID: workerID, interval: time.Second, batchSize: 50}
}

// Run drains the outbox until ctx is cancelled. On publish error the row is
// left claimed (worker_id stays) and retried on the next tick — the message is
// NEVER lost and NEVER dropped to FAILED on transient broker errors.
func (p *Publisher) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(p.interval):
			if err := p.drainOnce(ctx); err != nil {
				// transient error — keep retrying, never lose the message
				continue
			}
		}
	}
}

func (p *Publisher) drainOnce(ctx context.Context) error {
	msgs, err := p.outbox.ClaimBatch(ctx, p.workerID, p.batchSize)
	if err != nil || len(msgs) == 0 {
		return err
	}
	for _, m := range msgs {
		if err := p.publish(ctx, m.Topic, m.Payload); err != nil {
			// transient (e.g. broker down): leave claimed for retry; don't FAIL
			continue
		}
		if err := p.outbox.MarkPublished(ctx, m.MessageID); err != nil {
			// publish succeeded but DB mark failed: consumer dedup handles
			// a re-delivery; message is not lost
			continue
		}
	}
	return nil
}
