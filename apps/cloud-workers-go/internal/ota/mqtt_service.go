// mqtt_service.go — M6 OTA control-plane entry (TASK-055).
// HTTP creates an ota_campaigns row and enqueues a signed ota.install.notify
// envelope into the MQTT outbox; the publisher delivers it over real MQTT.
// MQTT = control plane, HTTPS = data plane (manifest/firmware download).
package ota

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

// CampaignStatus mirrors ota_campaigns.status.
const (
	CampaignCreated   = "CREATED"
	CampaignRunning   = "RUNNING"
	CampaignCompleted = "COMPLETED"
	CampaignFailed    = "FAILED"
)

// CreateCampaignRequest is the HTTP POST body.
type CreateCampaignRequest struct {
	ReleaseID string `json:"release_id"`
	Name      string `json:"name"`
	Strategy  string `json:"strategy"`
	ManifestURL    string `json:"manifest_url"`
	ManifestDigest string `json:"manifest_digest"`
	VehicleID      string `json:"vehicle_id"`
}

// CreateCampaignResponse is the 202 response.
type CreateCampaignResponse struct {
	CampaignID string `json:"campaign_id"`
	Status     string `json:"status"`
}

// OTAService creates campaigns and enqueues the notify envelope.
type OTAService struct {
	db            *sql.DB
	outbox        *outbox.Outbox
	signKey       ed25519.PrivateKey
	timeout       time.Duration
}

// NewOTAService builds the OTA service.
func NewOTAService(db *sql.DB, ob *outbox.Outbox, signKey ed25519.PrivateKey) (*OTAService, error) {
	if db == nil || ob == nil {
		return nil, errors.New("ota mqtt: nil db or outbox")
	}
	return &OTAService{db: db, outbox: ob, signKey: signKey, timeout: 10 * time.Second}, nil
}

// EnsureSchema creates ota_campaigns if absent (compatible with cloud-api up27).
func (s *OTAService) EnsureSchema(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	_, err := s.db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS ota_campaigns (
	id              BIGINT AUTO_INCREMENT PRIMARY KEY,
	campaign_id     VARCHAR(128) NOT NULL UNIQUE,
	release_id      VARCHAR(128) NOT NULL DEFAULT '',
	name            VARCHAR(256) NOT NULL DEFAULT '',
	status          VARCHAR(32)  NOT NULL DEFAULT 'CREATED',
	strategy        VARCHAR(32)  NOT NULL DEFAULT 'IMMEDIATE',
	target_count    INT          NOT NULL DEFAULT 0,
	completed_count INT          NOT NULL DEFAULT 0,
	failed_count    INT          NOT NULL DEFAULT 0,
	started_at      DATETIME     NULL,
	completed_at    DATETIME     NULL,
	created_at      DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
	INDEX idx_ota_campaigns_status (status),
	INDEX idx_ota_campaigns_release (release_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	if err != nil {
		return fmt.Errorf("ota mqtt schema: %w", err)
	}
	return nil
}

// Create inserts the campaign and enqueues the notify envelope.
func (s *OTAService) Create(ctx context.Context, req CreateCampaignRequest) (string, error) {
	if req.ReleaseID == "" || req.VehicleID == "" {
		return "", errors.New("ota mqtt: release_id and vehicle_id required")
	}
	campaignID := "CAMP-" + fmt.Sprintf("%d", time.Now().UnixNano())
	strategy := req.Strategy
	if strategy == "" {
		strategy = "IMMEDIATE"
	}
	now := time.Now().UTC()

	// campaign row
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	if _, err := s.db.ExecContext(ctx, `
INSERT INTO ota_campaigns (campaign_id, release_id, name, status, strategy, target_count)
VALUES (?, ?, ?, ?, ?, 1)
ON DUPLICATE KEY UPDATE campaign_id = campaign_id
`, campaignID, req.ReleaseID, req.Name, CampaignCreated, strategy); err != nil {
		return "", fmt.Errorf("ota campaign insert: %w", err)
	}

	// signed notify envelope
	notify := map[string]interface{}{
		"campaign_id":     campaignID,
		"version":         "1.0",
		"manifest_url":    req.ManifestURL,
		"manifest_digest": req.ManifestDigest,
		"expires_at":      now.Add(24 * time.Hour).Format(time.RFC3339),
		"policy":          "download-verify-install",
	}
	payload, _ := json.Marshal(notify)
	env := &envelope.SignedEnvelopeV1{
		Version: envelope.Version,
		MessageID: campaignID, CorrelationID: campaignID,
		MessageType: "ota.install.notify", VehicleID: req.VehicleID,
		Issuer: envelope.Issuer{AID: "DAegisOTASigner00000000000000000000000000000000000001", SubjectID: "operator"},
		Authority: envelope.Authority{KELSequence: 0, KELEventDigest: "Esigner", ControlEpoch: 0, CapabilityID: "CAP-ota-install"},
		Freshness: envelope.Freshness{CreatedAt: now.Format(time.RFC3339), ExpiresAt: now.Add(300 * time.Second).Format(time.RFC3339), Nonce: "n-" + campaignID},
		Payload: payload,
	}
	if _, err := envelope.Sign(env, s.signKey, 0); err != nil {
		return "", fmt.Errorf("ota notify sign: %w", err)
	}
	envBytes, err := envelope.MarshalJSON(env)
	if err != nil {
		return "", err
	}

	topic := "aegisdrive/v1/vehicles/" + req.VehicleID + "/ota/notify"
	if _, err := s.outbox.Enqueue(ctx, outbox.Message{
		MessageID: campaignID, Topic: topic, MessageType: "ota.install.notify",
		VehicleID: req.VehicleID, Payload: envBytes, QoS: 1,
	}); err != nil {
		return "", fmt.Errorf("ota notify enqueue: %w", err)
	}
	return campaignID, nil
}

// GetCampaign returns the current campaign status.
func (s *OTAService) GetCampaign(ctx context.Context, campaignID string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	var status string
	err := s.db.QueryRowContext(ctx, `SELECT status FROM ota_campaigns WHERE campaign_id = ?`, campaignID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrOTANotFound
	}
	if err != nil {
		return "", err
	}
	return status, nil
}

// ErrOTANotFound is returned for unknown campaign ids.
var ErrOTANotFound = errors.New("ota mqtt: campaign not found")

// OTAHTTP is the HTTP adapter (independent testable unit; cloud-api wiring in M7+).
type OTAHTTP struct {
	svc *OTAService
}

// NewOTAHTTP builds the HTTP adapter.
func NewOTAHTTP(svc *OTAService) *OTAHTTP {
	return &OTAHTTP{svc: svc}
}

// CreateCampaign is the POST handler (returns 202 + campaign_id).
func (h *OTAHTTP) CreateCampaign(ctx context.Context, req CreateCampaignRequest) (CreateCampaignResponse, error) {
	campaignID, err := h.svc.Create(ctx, req)
	if err != nil {
		return CreateCampaignResponse{}, err
	}
	return CreateCampaignResponse{CampaignID: campaignID, Status: CampaignCreated}, nil
}
