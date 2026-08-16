// mqtt_result.go — M6 OTA progress/result ingestion (TASK-055).
// The vehicle publishes progress (DOWNLOADING/VERIFYING/INSTALLING) and a
// final result (SUCCESS/FAIL_*) on the MQTT ota topics; this module ingests
// them (Inbox dedup → envelope verify → FastPathAuthorize) and updates the
// campaign counters.
package ota

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"aegisdrive/cloud-workers-go/internal/authority"
	"aegisdrive/cloud-workers-go/internal/messaging/envelope"
	"aegisdrive/cloud-workers-go/internal/messaging/inbox"
)

// ProgressPayload is the OTA install progress body.
type ProgressPayload struct {
	CampaignID string `json:"campaign_id"`
	Phase      string `json:"phase"`
	Percent    int    `json:"percent"`
}

// ResultPayload is the OTA install result body.
type OTAResultPayload struct {
	CampaignID string `json:"campaign_id"`
	Status     string `json:"status"` // SUCCESS / FAIL_VERIFY / FAIL_INSTALL / ROLLBACK
	Reason     string `json:"reason,omitempty"`
}

// OTAIngestor handles ota/progress and ota/result messages.
type OTAIngestor struct {
	db      *sql.DB
	inbox   *inbox.Inbox
	engine  *authority.Engine
	timeout time.Duration
}

// NewOTAIngestor builds the ingestor.
func NewOTAIngestor(db *sql.DB, ib *inbox.Inbox, engine *authority.Engine) (*OTAIngestor, error) {
	if db == nil {
		return nil, errors.New("ota mqtt result: nil db")
	}
	return &OTAIngestor{db: db, inbox: ib, engine: engine, timeout: 10 * time.Second}, nil
}

// EnsureProgressSchema creates ota_install_progress if absent (new table).
func (o *OTAIngestor) EnsureProgressSchema(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	_, err := o.db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS ota_install_progress (
	id          BIGINT AUTO_INCREMENT PRIMARY KEY,
	campaign_id VARCHAR(128) NOT NULL,
	vehicle_id  VARCHAR(64) NOT NULL,
	phase       VARCHAR(32) NOT NULL,
	percent     INT NOT NULL DEFAULT 0,
	updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
	KEY idx_oip_campaign (campaign_id)
) ENGINE=InnoDB`)
	if err != nil {
		return fmt.Errorf("ota progress schema: %w", err)
	}
	return nil
}

// IngestProgress processes one ota/progress envelope.
func (o *OTAIngestor) IngestProgress(ctx context.Context, env *envelope.SignedEnvelopeV1, topic string) (bool, authority.DecisionCode, error) {
	// inbox dedup
	err := o.inbox.Insert(ctx, inbox.Message{
		MessageID: env.MessageID, Topic: topic, VehicleID: env.VehicleID,
		MessageType: env.MessageType, Payload: env.Payload, PayloadHash: env.PayloadDigest,
	})
	if errors.Is(err, inbox.ErrDuplicate) {
		return false, "", nil
	}
	if err != nil {
		return false, "", fmt.Errorf("ota progress inbox: %w", err)
	}
	if err := o.engine.VerifySignature(ctx, env); err != nil {
		_ = o.inbox.MarkRejected(ctx, env.MessageID, string(authority.CodeDenyKERIInvalid))
		return false, authority.CodeDenyKERIInvalid, nil
	}
	decision := o.engine.FastPathAuthorize(ctx, authority.AuthorizationContext{
		SubjectID: env.Issuer.SubjectID, VehicleID: env.VehicleID, AID: env.Issuer.AID,
		Action: "record.ota_progress", Resource: "vehicle:" + env.VehicleID,
		CapabilityID: env.Authority.CapabilityID, MessageID: env.MessageID,
		Transport: "mqtt", AuthorityMode: string(envelope.ModeHistorical), Topic: topic,
	})
	if !decision.Allowed {
		_ = o.inbox.MarkRejected(ctx, env.MessageID, string(decision.Code))
		return false, decision.Code, nil
	}
	_ = o.inbox.MarkDecision(ctx, env.MessageID, string(decision.Code))

	var p ProgressPayload
	if err := json.Unmarshal(env.Payload, &p); err != nil {
		return false, authority.CodeDenyKERIInvalid, fmt.Errorf("ota progress payload: %w", err)
	}
	if err := o.saveProgress(ctx, env.VehicleID, p); err != nil {
		return false, authority.CodeErrorAuthorityUnavail, err
	}
	_ = o.inbox.MarkProcessed(ctx, env.MessageID)
	return true, authority.CodeAuthorized, nil
}

func (o *OTAIngestor) saveProgress(ctx context.Context, vehicleID string, p ProgressPayload) error {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	_, err := o.db.ExecContext(ctx, `
INSERT INTO ota_install_progress (campaign_id, vehicle_id, phase, percent)
VALUES (?, ?, ?, ?)
ON DUPLICATE KEY UPDATE phase = VALUES(phase), percent = VALUES(percent), updated_at = NOW()
`, p.CampaignID, vehicleID, p.Phase, p.Percent)
	if err != nil {
		return fmt.Errorf("ota progress save: %w", err)
	}
	return nil
}

// IngestResult processes one ota/result envelope and updates campaign counters.
func (o *OTAIngestor) IngestResult(ctx context.Context, env *envelope.SignedEnvelopeV1, topic string) (bool, authority.DecisionCode, error) {
	err := o.inbox.Insert(ctx, inbox.Message{
		MessageID: env.MessageID, Topic: topic, VehicleID: env.VehicleID,
		MessageType: env.MessageType, Payload: env.Payload, PayloadHash: env.PayloadDigest,
	})
	if errors.Is(err, inbox.ErrDuplicate) {
		return false, "", nil
	}
	if err != nil {
		return false, "", fmt.Errorf("ota result inbox: %w", err)
	}
	if err := o.engine.VerifySignature(ctx, env); err != nil {
		_ = o.inbox.MarkRejected(ctx, env.MessageID, string(authority.CodeDenyKERIInvalid))
		return false, authority.CodeDenyKERIInvalid, nil
	}
	decision := o.engine.FastPathAuthorize(ctx, authority.AuthorizationContext{
		SubjectID: env.Issuer.SubjectID, VehicleID: env.VehicleID, AID: env.Issuer.AID,
		Action: "record.ota_result", Resource: "vehicle:" + env.VehicleID,
		CapabilityID: env.Authority.CapabilityID, MessageID: env.MessageID,
		Transport: "mqtt", AuthorityMode: string(envelope.ModeHistorical), Topic: topic,
	})
	if !decision.Allowed {
		_ = o.inbox.MarkRejected(ctx, env.MessageID, string(decision.Code))
		return false, decision.Code, nil
	}
	_ = o.inbox.MarkDecision(ctx, env.MessageID, string(decision.Code))

	var r OTAResultPayload
	if err := json.Unmarshal(env.Payload, &r); err != nil {
		return false, authority.CodeDenyKERIInvalid, fmt.Errorf("ota result payload: %w", err)
	}
	if err := o.updateCampaign(ctx, r); err != nil {
		return false, authority.CodeErrorAuthorityUnavail, err
	}
	_ = o.inbox.MarkProcessed(ctx, env.MessageID)
	return true, authority.CodeAuthorized, nil
}

// updateCampaign increments completed/failed counters on the campaign.
func (o *OTAIngestor) updateCampaign(ctx context.Context, r OTAResultPayload) error {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	if r.Status == "SUCCESS" {
		_, err := o.db.ExecContext(ctx, `
UPDATE ota_campaigns
SET completed_count = completed_count + 1,
    status = IF(completed_count + 1 >= target_count, 'COMPLETED', status),
    completed_at = IF(completed_count + 1 >= target_count, NOW(), completed_at)
WHERE campaign_id = ?
`, r.CampaignID)
		if err != nil {
			return fmt.Errorf("ota campaign complete: %w", err)
		}
		return nil
	}
	_, err := o.db.ExecContext(ctx, `
UPDATE ota_campaigns
SET failed_count = failed_count + 1
WHERE campaign_id = ?
`, r.CampaignID)
	if err != nil {
		return fmt.Errorf("ota campaign fail: %w", err)
	}
	return nil
}