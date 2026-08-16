// Package inbox implements the MQTT→DB inbox with QoS1 dedup (ADR-014 R10,
// CR-16, TASK-052 M3). Inbound messages are INSERTed with message_id as the
// UNIQUE key — a QoS1 duplicate is rejected at the DB, so the business layer
// executes exactly once. Consumers then verify the envelope + Authority
// Engine (M2) before processing.
package inbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Status values for message_inbox.
const (
	StatusReceived  = "RECEIVED"
	StatusVerified  = "VERIFIED"
	StatusProcessed = "PROCESSED"
	StatusRejected  = "REJECTED"
)

// Message is one inbox row (the received message record).
type Message struct {
	ID           int64
	MessageID    string
	Topic        string
	VehicleID    string
	MessageType  string
	Payload      []byte
	PayloadHash  string
	Status       string
	DecisionCode string
	ReceivedAt   time.Time
}

// Inbox is the durable inbound message store.
type Inbox struct {
	db      *sql.DB
	timeout time.Duration
}

var schemaDDL = []string{
	`CREATE TABLE IF NOT EXISTS message_inbox (
		id            BIGINT AUTO_INCREMENT,
		message_id    VARCHAR(64) NOT NULL,
		topic         VARCHAR(255) NOT NULL,
		vehicle_id    VARCHAR(64) NOT NULL,
		message_type  VARCHAR(64) NOT NULL,
		payload       LONGBLOB NOT NULL,
		payload_digest VARCHAR(64) NOT NULL DEFAULT '',
		status        VARCHAR(16) NOT NULL DEFAULT 'RECEIVED',
		decision_code VARCHAR(48) NOT NULL DEFAULT '',
		received_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		verified_at   DATETIME NULL,
		processed_at  DATETIME NULL,
		updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (message_id),
		KEY idx_msg_inbox_id (id),
		KEY idx_msg_inbox_status (status)
	) ENGINE=InnoDB`,
}

// New builds the inbox and applies the schema (idempotent).
func New(db *sql.DB) (*Inbox, error) {
	if db == nil {
		return nil, errors.New("inbox: nil db")
	}
	ib := &Inbox{db: db, timeout: 10 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), ib.timeout)
	defer cancel()
	for _, ddl := range schemaDDL {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return nil, fmt.Errorf("inbox schema: %w", err)
		}
	}
	return ib, nil
}

// ErrDuplicate is returned when message_id already exists (QoS1 redelivery).
var ErrDuplicate = errors.New("inbox: duplicate message_id")

// Insert records a received message. It returns ErrDuplicate when the
// message_id is already present — the caller ACKs but MUST NOT re-execute
// (R10: QoS1 at-least-once + idempotency).
func (ib *Inbox) Insert(ctx context.Context, m Message) error {
	ctx, cancel := context.WithTimeout(ctx, ib.timeout)
	defer cancel()
	_, err := ib.db.ExecContext(ctx, `
INSERT INTO message_inbox (message_id, topic, vehicle_id, message_type, payload, payload_digest, status)
VALUES (?, ?, ?, ?, ?, ?, ?)
`, m.MessageID, m.Topic, m.VehicleID, m.MessageType, m.Payload, m.PayloadHash, StatusReceived)
	if err != nil {
		// MySQL error 1062 = duplicate entry
		if isDuplicate(err) {
			return ErrDuplicate
		}
		return fmt.Errorf("inbox insert: %w", err)
	}
	return nil
}

// MarkVerified transitions a row to VERIFIED (envelope + signature OK).
func (ib *Inbox) MarkVerified(ctx context.Context, messageID string) error {
	return ib.updateStatus(ctx, messageID, StatusVerified, "")
}

// MarkProcessed transitions a row to PROCESSED (business execution done).
func (ib *Inbox) MarkProcessed(ctx context.Context, messageID string) error {
	ctx, cancel := context.WithTimeout(ctx, ib.timeout)
	defer cancel()
	_, err := ib.db.ExecContext(ctx, `
UPDATE message_inbox SET status = ?, processed_at = NOW(), updated_at = NOW() WHERE message_id = ?
`, StatusProcessed, messageID)
	return err
}

// MarkRejected transitions a row to REJECTED with the decision code
// (AUTHORIZED used only when the business step itself failed after authz).
func (ib *Inbox) MarkRejected(ctx context.Context, messageID, decisionCode string) error {
	ctx, cancel := context.WithTimeout(ctx, ib.timeout)
	defer cancel()
	_, err := ib.db.ExecContext(ctx, `
UPDATE message_inbox SET status = ?, decision_code = ?, updated_at = NOW() WHERE message_id = ?
`, StatusRejected, decisionCode, messageID)
	return err
}

// MarkDecision records the authority decision code (status stays RECEIVED;
// the consumer transitions to PROCESSED/REJECTED after business execution).
func (ib *Inbox) MarkDecision(ctx context.Context, messageID, decisionCode string) error {
	ctx, cancel := context.WithTimeout(ctx, ib.timeout)
	defer cancel()
	_, err := ib.db.ExecContext(ctx, `
UPDATE message_inbox SET decision_code = ?, verified_at = NOW(), updated_at = NOW() WHERE message_id = ?
`, decisionCode, messageID)
	return err
}

// CountByStatus returns the number of rows in a status (evidence helper).
func (ib *Inbox) CountByStatus(ctx context.Context, status string) (int64, error) {
	var n int64
	err := ib.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM message_inbox WHERE status = ?`, status).Scan(&n)
	return n, err
}

// HasProcessed reports whether messageID is already PROCESSED (used to gate
// business re-execution after a consumer crash + redelivery).
func (ib *Inbox) HasProcessed(ctx context.Context, messageID string) (bool, error) {
	var status string
	err := ib.db.QueryRowContext(ctx, `SELECT status FROM message_inbox WHERE message_id = ?`, messageID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return status == StatusProcessed, nil
}

func (ib *Inbox) updateStatus(ctx context.Context, messageID, status, decisionCode string) error {
	ctx, cancel := context.WithTimeout(ctx, ib.timeout)
	defer cancel()
	_, err := ib.db.ExecContext(ctx, `
UPDATE message_inbox SET status = ?, decision_code = ?, verified_at = NOW(), updated_at = NOW() WHERE message_id = ?
`, status, decisionCode, messageID)
	return err
}

func isDuplicate(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return len(s) >= 4 && s[:4] == "Error" || containsStr(s, "Duplicate entry")
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}
