// service.go — M5 Remote Command entry point (TASK-054).
// HTTP POST creates a cloud_commands row (PENDING) and enqueues the SAME
// command into the MQTT outbox; the command worker delivers it to the vehicle
// over real MQTT (real downstream, replacing the PLANNED simulated delivery).
package command

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"aegisdrive/cloud-workers-go/internal/messaging/envelope"
	"aegisdrive/cloud-workers-go/internal/messaging/outbox"
)

// StatusQueued is the HTTP-visible status right after creation.
const StatusQueued = "QUEUED"

// CreateRequest is the HTTP POST body.
type CreateRequest struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// CreateResponse is the 202 response.
type CreateResponse struct {
	CommandID string `json:"command_id"`
	Status    string `json:"status"`
}

// CommandService creates commands (HTTP → DB → outbox).
type CommandService struct {
	db        *sql.DB
	outbox    *outbox.Outbox
	signKey   ed25519.PrivateKey
	vehicleID string
	timeout   time.Duration
}

// NewCommandService builds the command service.
func NewCommandService(db *sql.DB, ob *outbox.Outbox, signKey ed25519.PrivateKey, vehicleID string) (*CommandService, error) {
	if db == nil || ob == nil {
		return nil, errors.New("command: nil db or outbox")
	}
	return &CommandService{db: db, outbox: ob, signKey: signKey, vehicleID: vehicleID, timeout: 10 * time.Second}, nil
}

// EnsureSchema creates cloud_commands if absent (compatible column set with
// the existing command worker).
func (s *CommandService) EnsureSchema(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	_, err := s.db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS cloud_commands (
	id            BIGINT AUTO_INCREMENT PRIMARY KEY,
	command_id    VARCHAR(64) NOT NULL,
	vehicle_id    VARCHAR(64) NOT NULL,
	gateway_id    VARCHAR(64) NOT NULL DEFAULT '',
	command_type  VARCHAR(64) NOT NULL,
	payload       LONGBLOB NULL,
	status        VARCHAR(16) NOT NULL DEFAULT 'PENDING',
	retry_count   INT NOT NULL DEFAULT 0,
	worker_id     VARCHAR(64) NOT NULL DEFAULT '',
	delivered_at  DATETIME NULL,
	ack_received  TINYINT NOT NULL DEFAULT 0,
	acked_at      DATETIME NULL,
	ack_data      LONGBLOB NULL,
	evidence_id   VARCHAR(64) NULL,
	timeout_at    DATETIME NULL,
	updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	UNIQUE KEY uk_cloud_commands_command_id (command_id),
	KEY idx_cloud_commands_status (status)
) ENGINE=InnoDB`)
	if err != nil {
		return fmt.Errorf("command schema: %w", err)
	}
	return nil
}

// Create inserts the command and enqueues the outbox. Returns the command_id.
func (s *CommandService) Create(ctx context.Context, req CreateRequest) (string, error) {
	if req.Type == "" {
		return "", errors.New("command: type required")
	}
	commandID := "CMD-" + fmt.Sprintf("%d", time.Now().UnixNano())
	vehicleID := s.vehicleID
	now := time.Now().UTC()
	payload := req.Payload
	if len(payload) == 0 {
		payload = json.RawMessage("{}")
	}

	env := &envelope.SignedEnvelopeV1{
		Version: envelope.Version,
		MessageID: commandID, CorrelationID: commandID,
		MessageType: "command.request", VehicleID: vehicleID,
		Issuer: envelope.Issuer{AID: "DAegisCommandSigner0000000000000000000000000000000001", SubjectID: "operator"},
		Authority: envelope.Authority{KELSequence: 0, KELEventDigest: "Esigner", ControlEpoch: 0, CapabilityID: "CAP-remote-command"},
		Freshness: envelope.Freshness{CreatedAt: now.Format(time.RFC3339), ExpiresAt: now.Add(300 * time.Second).Format(time.RFC3339), Nonce: "n-" + commandID},
		Payload: payload,
	}
	if _, err := envelope.Sign(env, s.signKey, 0); err != nil {
		return "", fmt.Errorf("command sign: %w", err)
	}
	envBytes, err := envelope.MarshalJSON(env)
	if err != nil {
		return "", err
	}

	topic := "aegisdrive/v1/vehicles/" + vehicleID + "/commands/request"
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	if _, err := s.db.ExecContext(ctx, `
INSERT INTO cloud_commands (command_id, vehicle_id, command_type, payload, status, timeout_at)
VALUES (?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE command_id = command_id
`, commandID, vehicleID, req.Type, payload, StatusPending, now.Add(300*time.Second)); err != nil {
		return "", fmt.Errorf("command insert: %w", err)
	}
	if _, err := s.outbox.Enqueue(ctx, outbox.Message{
		MessageID: commandID, Topic: topic, MessageType: "command.request",
		VehicleID: vehicleID, Payload: envBytes, QoS: 1,
	}); err != nil {
		return "", fmt.Errorf("command enqueue: %w", err)
	}
	return commandID, nil
}

// Get returns the current command status.
func (s *CommandService) Get(ctx context.Context, commandID string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	var status string
	err := s.db.QueryRowContext(ctx, `SELECT status FROM cloud_commands WHERE command_id = ?`, commandID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrCommandNotFound
	}
	if err != nil {
		return "", err
	}
	return status, nil
}

// ErrCommandNotFound is returned for unknown command ids.
var ErrCommandNotFound = errors.New("command: command not found")

// HTTPService is the HTTP adapter (independent testable unit; cloud-api route
// wiring lands in M6+).
type HTTPService struct {
	svc *CommandService
}

// NewHTTPService builds the HTTP adapter.
func NewHTTPService(svc *CommandService) *HTTPService {
	return &HTTPService{svc: svc}
}

// CreateCommand is the POST handler (returns 202 + command_id).
func (h *HTTPService) CreateCommand(ctx context.Context, vehicleID string, req CreateRequest) (CreateResponse, error) {
	commandID, err := h.svc.Create(ctx, req)
	if err != nil {
		return CreateResponse{}, err
	}
	return CreateResponse{CommandID: commandID, Status: StatusQueued}, nil
}
