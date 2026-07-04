package ota

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Result struct {
	StreamID       string          `json:"stream_id"`
	MessageID      string          `json:"message_id"`
	IdempotencyKey string          `json:"idempotency_key"`
	FlowID         string          `json:"flow_id"`
	RequestID      string          `json:"request_id"`
	CorrelationID  string          `json:"correlation_id"`
	VehicleID      string          `json:"vehicle_id"`
	GatewayID      string          `json:"gateway_id"`
	EventType      string          `json:"event_type"`
	ReleaseID      string          `json:"release_id"`
	Decision       string          `json:"decision"`
	ReasonCode     string          `json:"reason_code"`
	InstallStatus  string          `json:"install_status"`
	PayloadHash    string          `json:"payload_hash"`
	EvidenceID     string          `json:"evidence_id,omitempty"`
	AnchorStatus   string          `json:"anchor_status,omitempty"`
	TxHash         string          `json:"tx_hash,omitempty"`
	BlockNumber    string          `json:"block_number,omitempty"`
	EnvelopeJSON   json.RawMessage `json:"envelope_json"`
	PayloadJSON    json.RawMessage `json:"payload_json"`
	ReceivedAt     time.Time       `json:"received_at"`
}

type Store interface {
	Save(ctx context.Context, result Result) error
	Close() error
}

type FileStore struct {
	path string
}

func NewFileStore(runtimeDir string) (*FileStore, error) {
	path := filepath.Join(runtimeDir, "ota_worker_results.ndjson")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return &FileStore{path: path}, nil
}

func (s *FileStore) Save(ctx context.Context, result Result) error {
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(append(data, '\n')); err != nil {
		return err
	}
	return nil
}

func (s *FileStore) Close() error {
	return nil
}

type MySQLStore struct {
	db *sql.DB
}

func NewMySQLStore(ctx context.Context, dsn string) (*MySQLStore, error) {
	if dsn == "" {
		return nil, errors.New("DATABASE_URL is required for mysql storage")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(12)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	store := &MySQLStore{db: db}
	if err := store.ensureSchema(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *MySQLStore) ensureSchema(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS ota_worker_results (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  stream_id VARCHAR(128) NOT NULL,
  message_id VARCHAR(128) NOT NULL,
  idempotency_key VARCHAR(160) NOT NULL,
  flow_id VARCHAR(128) NOT NULL,
  request_id VARCHAR(128) NOT NULL,
  correlation_id VARCHAR(128) NOT NULL,
  vehicle_id VARCHAR(128) NOT NULL,
  gateway_id VARCHAR(128) NOT NULL,
  event_type VARCHAR(64) NOT NULL,
  release_id VARCHAR(128) NOT NULL,
  decision VARCHAR(32) NOT NULL,
  reason_code VARCHAR(128) NOT NULL,
  install_status VARCHAR(64) NOT NULL,
  payload_hash VARCHAR(96) NOT NULL,
  evidence_id VARCHAR(128) NULL,
  anchor_status VARCHAR(64) NULL,
  tx_hash VARCHAR(128) NULL,
  block_number VARCHAR(64) NULL,
  envelope_json JSON NOT NULL,
  payload_json JSON NOT NULL,
  received_at TIMESTAMP(6) NOT NULL,
  created_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  updated_at TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  UNIQUE KEY uq_ota_worker_message (message_id),
  UNIQUE KEY uq_ota_worker_idempotency (idempotency_key),
  KEY idx_ota_worker_flow (flow_id),
  KEY idx_ota_worker_vehicle_release (vehicle_id, release_id),
  KEY idx_ota_worker_gateway (gateway_id),
  KEY idx_ota_worker_received_at (received_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`)
	return err
}

func (s *MySQLStore) Save(ctx context.Context, result Result) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO ota_worker_results (
  stream_id, message_id, idempotency_key, flow_id, request_id, correlation_id,
  vehicle_id, gateway_id, event_type, release_id, decision, reason_code,
  install_status, payload_hash, evidence_id, anchor_status, tx_hash, block_number,
  envelope_json, payload_json, received_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
  stream_id = VALUES(stream_id),
  flow_id = VALUES(flow_id),
  request_id = VALUES(request_id),
  correlation_id = VALUES(correlation_id),
  vehicle_id = VALUES(vehicle_id),
  gateway_id = VALUES(gateway_id),
  event_type = VALUES(event_type),
  release_id = VALUES(release_id),
  decision = VALUES(decision),
  reason_code = VALUES(reason_code),
  install_status = VALUES(install_status),
  payload_hash = VALUES(payload_hash),
  evidence_id = VALUES(evidence_id),
  anchor_status = VALUES(anchor_status),
  tx_hash = VALUES(tx_hash),
  block_number = VALUES(block_number),
  envelope_json = VALUES(envelope_json),
  payload_json = VALUES(payload_json),
  received_at = VALUES(received_at)`,
		result.StreamID,
		result.MessageID,
		result.IdempotencyKey,
		result.FlowID,
		result.RequestID,
		result.CorrelationID,
		result.VehicleID,
		result.GatewayID,
		result.EventType,
		result.ReleaseID,
		result.Decision,
		result.ReasonCode,
		result.InstallStatus,
		result.PayloadHash,
		nullable(result.EvidenceID),
		nullable(result.AnchorStatus),
		nullable(result.TxHash),
		nullable(result.BlockNumber),
		string(result.EnvelopeJSON),
		string(result.PayloadJSON),
		result.ReceivedAt.UTC(),
	)
	return err
}

func (s *MySQLStore) Close() error {
	return s.db.Close()
}

func nullable(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}
