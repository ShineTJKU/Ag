// Package presence implements the vehicle presence six-state model
// (ADR-014 §决策 5, TASK-053 M4). States: CONNECTED → AUTHENTICATED →
// AUTHORIZED / DEGRADED / REVOKED → OFFLINE. ONLINE ≠ TRUSTED: presence
// records transport/authz state, NOT business trust (Authority Engine owns
// that).
package presence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// State is the frozen presence state machine.
type State string

const (
	StateConnected     State = "CONNECTED"
	StateAuthenticated State = "AUTHENTICATED"
	StateAuthorized    State = "AUTHORIZED"
	StateDegraded      State = "DEGRADED"
	StateRevoked       State = "REVOKED"
	StateOffline       State = "OFFLINE"
)

// Valid reports whether s is a legal presence state.
func (s State) Valid() bool {
	switch s {
	case StateConnected, StateAuthenticated, StateAuthorized, StateDegraded, StateRevoked, StateOffline:
		return true
	}
	return false
}

// Record is one vehicle_presence row.
type Record struct {
	VehicleID      string
	State          State
	MQTTClientID   string
	TLSFingerprint string
	KERIAID        string
	BindingEpoch   uint64
	LastSeenAt     time.Time
}

// Store persists presence state to MySQL.
type Store struct {
	db      *sql.DB
	timeout time.Duration
}

var schemaDDL = []string{
	`CREATE TABLE IF NOT EXISTS vehicle_presence (
		vehicle_id       VARCHAR(64) NOT NULL,
		state            VARCHAR(16) NOT NULL,
		mqtt_client_id   VARCHAR(128) NOT NULL DEFAULT '',
		tls_fingerprint  VARCHAR(64) NOT NULL DEFAULT '',
		keri_aid         VARCHAR(64) NOT NULL DEFAULT '',
		binding_epoch    BIGINT NOT NULL DEFAULT 0,
		last_seen_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (vehicle_id)
	) ENGINE=InnoDB`,
}

// NewStore builds the presence store and applies the schema.
func NewStore(db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, errors.New("presence: nil db")
	}
	s := &Store{db: db, timeout: 10 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	for _, ddl := range schemaDDL {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return nil, fmt.Errorf("presence schema: %w", err)
		}
	}
	return s, nil
}

// Set upserts the presence state (idempotent on vehicle_id).
func (s *Store) Set(ctx context.Context, r Record) error {
	if !r.State.Valid() {
		return fmt.Errorf("presence: invalid state %q", r.State)
	}
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	_, err := s.db.ExecContext(ctx, `
INSERT INTO vehicle_presence (vehicle_id, state, mqtt_client_id, tls_fingerprint, keri_aid, binding_epoch, last_seen_at)
VALUES (?, ?, ?, ?, ?, ?, NOW())
ON DUPLICATE KEY UPDATE
	state = VALUES(state),
	mqtt_client_id = VALUES(mqtt_client_id),
	tls_fingerprint = VALUES(tls_fingerprint),
	keri_aid = VALUES(keri_aid),
	binding_epoch = VALUES(binding_epoch),
	last_seen_at = NOW()
`, r.VehicleID, string(r.State), r.MQTTClientID, r.TLSFingerprint, r.KERIAID, r.BindingEpoch)
	if err != nil {
		return fmt.Errorf("presence set: %w", err)
	}
	return nil
}

// Get returns the current presence record for a vehicle.
func (s *Store) Get(ctx context.Context, vehicleID string) (Record, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	var r Record
	var state string
	var epoch int64
	err := s.db.QueryRowContext(ctx, `
SELECT vehicle_id, state, mqtt_client_id, tls_fingerprint, keri_aid, binding_epoch, last_seen_at
FROM vehicle_presence WHERE vehicle_id = ?
`, vehicleID).Scan(&r.VehicleID, &state, &r.MQTTClientID, &r.TLSFingerprint, &r.KERIAID, &epoch, &r.LastSeenAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, ErrNotFound
	}
	if err != nil {
		return Record{}, err
	}
	r.State = State(state)
	r.BindingEpoch = uint64(epoch)
	return r, nil
}

// ErrNotFound is returned when no presence record exists.
var ErrNotFound = errors.New("presence: not found")
