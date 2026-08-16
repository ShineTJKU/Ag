// mqtt_revoke.go — M7 digital-key revocation over the messaging platform
// (TASK-056). HTTP triggers a revocation: the existing
// digital_key_authorizations row is marked REVOKED and signed revocation
// envelopes are enqueued to the outbox (digital-key/notify + credentials/revoke)
// for real MQTT delivery to the vehicle.
package digitalkey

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

// RevokeRequest is the HTTP POST body.
type RevokeRequest struct {
	KeyID     string `json:"key_id"`
	VehicleID string `json:"vehicle_id"`
	Reason    string `json:"reason"`
}

// RevokeResponse is the 202 response.
type RevokeResponse struct {
	RevokeID string `json:"revoke_id"`
	Status   string `json:"status"`
}

// RevokeService marks a key revoked and enqueues the revocation envelopes.
type RevokeService struct {
	db      *sql.DB
	outbox  *outbox.Outbox
	signKey ed25519.PrivateKey
	timeout time.Duration
}

// NewRevokeService builds the revoke service.
func NewRevokeService(db *sql.DB, ob *outbox.Outbox, signKey ed25519.PrivateKey) (*RevokeService, error) {
	if db == nil || ob == nil {
		return nil, errors.New("digitalkey mqtt: nil db or outbox")
	}
	return &RevokeService{db: db, outbox: ob, signKey: signKey, timeout: 10 * time.Second}, nil
}

// EnsureSchema creates digital_key_authorizations if absent (compatible set).
func (s *RevokeService) EnsureSchema(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	_, err := s.db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS digital_key_authorizations (
	id          BIGINT AUTO_INCREMENT PRIMARY KEY,
	key_id      VARCHAR(64) NOT NULL UNIQUE,
	vehicle_id  VARCHAR(64) NOT NULL,
	status      VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
	revoke_reason VARCHAR(256) NOT NULL DEFAULT '',
	created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	revoked_at  DATETIME NULL
) ENGINE=InnoDB`)
	if err != nil {
		return fmt.Errorf("digitalkey mqtt schema: %w", err)
	}
	return nil
}

// Revoke marks the key REVOKED and enqueues both revocation envelopes.
func (s *RevokeService) Revoke(ctx context.Context, req RevokeRequest) (string, error) {
	if req.KeyID == "" || req.VehicleID == "" {
		return "", errors.New("digitalkey mqtt: key_id and vehicle_id required")
	}
	revokeID := "REV-" + fmt.Sprintf("%d", time.Now().UnixNano())
	now := time.Now().UTC()

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	// mark revoked (idempotent on key_id)
	if _, err := s.db.ExecContext(ctx, `
UPDATE digital_key_authorizations
SET status = 'REVOKED', revoke_reason = ?, revoked_at = NOW()
WHERE key_id = ?
`, req.Reason, req.KeyID); err != nil {
		return "", fmt.Errorf("digitalkey revoke update: %w", err)
	}

	// signed revocation envelope (both topics)
	payload, _ := json.Marshal(map[string]interface{}{
		"revoke_id": revokeID, "key_id": req.KeyID, "reason": req.Reason,
		"revoke_epoch": 1,
	})
	env := &envelope.SignedEnvelopeV1{
		Version: envelope.Version,
		MessageID: revokeID, CorrelationID: revokeID,
		MessageType: "credentials.revoke", VehicleID: req.VehicleID,
		Issuer: envelope.Issuer{AID: "DAegisDKSigner0000000000000000000000000000000000000001", SubjectID: "operator"},
		Authority: envelope.Authority{KELSequence: 0, KELEventDigest: "Esigner", ControlEpoch: 0, CapabilityID: "CAP-credential-revoke"},
		Freshness: envelope.Freshness{CreatedAt: now.Format(time.RFC3339), ExpiresAt: now.Add(300 * time.Second).Format(time.RFC3339), Nonce: "n-" + revokeID},
		Payload: payload,
	}
	if _, err := envelope.Sign(env, s.signKey, 0); err != nil {
		return "", fmt.Errorf("digitalkey revoke sign: %w", err)
	}
	envBytes, err := envelope.MarshalJSON(env)
	if err != nil {
		return "", err
	}

	// both cloud→vehicle topics
	for _, topic := range []string{
		"aegisdrive/v1/vehicles/" + req.VehicleID + "/credentials/revoke",
		"aegisdrive/v1/vehicles/" + req.VehicleID + "/digital-key/notify",
	} {
		if _, err := s.outbox.Enqueue(ctx, outbox.Message{
			MessageID: revokeID + "-" + topic[len(topic)-12:], Topic: topic,
			MessageType: "credentials.revoke", VehicleID: req.VehicleID,
			Payload: envBytes, QoS: 1,
		}); err != nil {
			return "", fmt.Errorf("digitalkey revoke enqueue: %w", err)
		}
	}
	return revokeID, nil
}

// RevokeHTTP is the HTTP adapter (independent testable unit).
type RevokeHTTP struct {
	svc *RevokeService
}

// NewRevokeHTTP builds the adapter.
func NewRevokeHTTP(svc *RevokeService) *RevokeHTTP {
	return &RevokeHTTP{svc: svc}
}

// RevokeKey is the POST handler (returns 202 + revoke_id).
func (h *RevokeHTTP) RevokeKey(ctx context.Context, req RevokeRequest) (RevokeResponse, error) {
	revokeID, err := h.svc.Revoke(ctx, req)
	if err != nil {
		return RevokeResponse{}, err
	}
	return RevokeResponse{RevokeID: revokeID, Status: "REVOKED"}, nil
}
