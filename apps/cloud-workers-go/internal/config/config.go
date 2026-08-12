package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	WorkerName        string
	RedisURL          string
	DatabaseDSN       string
	RuntimeDir        string
	Stream            string
	Group             string
	Consumer          string
	BlockTimeout      time.Duration
	BatchSize         int
	RetryLimit        int
	PollInterval      time.Duration
	Once              bool
	StorageMode       string
	DeadLetterStream  string
	ChainRPCURL       string
	ChainMode         string
	ChainID           int64
	AnchorSignerKey   string
	EvidenceBatchSize int
	AnchorBatchSize   int
	AnchorReceiptTTL  time.Duration
	// Evidence ingest worker (vehicle.evidence.raw consumer).
	EvidenceStream           string
	EvidenceGroup            string
	EvidenceConsumer         string
	EvidenceDeadLetterStream string
	// Digital Key worker (DB-polling, P3).
	DigitalKeyBatchSize    int
	DigitalKeyScanInterval time.Duration
	DigitalKeyMaxRetries   int
	// V2X worker (vehicle.v2x.decision consumer).
	V2XStream           string
	V2XGroup            string
	V2XConsumer         string
	V2XDeadLetterStream string
	V2XMaxRetries       int
	// V2XAuthenticityRequired (RM2-12C RM1-C1): when true the v2x-worker
	// REQUIRES the RM2-12C AuthenticityGateChain to be wired at startup
	// (production composition root). A missing chain is CHAIN_NOT_CONFIGURED
	// (startup FAIL) — never a silent reputation-only fallback.
	V2XAuthenticityRequired bool
	// Telemetry worker (vehicle.telemetry.raw consumer, P4).
	TelemetryStream           string
	TelemetryGroup            string
	TelemetryConsumer         string
	TelemetryDeadLetterStream string
	// Command worker (DB-polling, P4).
	CommandBatchSize    int
	CommandPollInterval time.Duration
	CommandMaxRetries   int
	CommandTimeoutSec   int
	// G4-PROJECTION production ingress/query wiring (FIX-PROJECTION-01).
	Projection ProjectionConfig
}

func Load() Config {
	return Config{
		WorkerName:        getEnv("WORKER_NAME", "ota-worker"),
		RedisURL:          getEnv("REDIS_URL", "redis://127.0.0.1:6379/0"),
		DatabaseDSN:       parseDatabaseURL(getEnv("DATABASE_URL", "")),
		RuntimeDir:        getEnv("WORKER_RUNTIME_DIR", "runtime/cloud-workers"),
		Stream:            getEnv("OTA_WORKER_STREAM", "vehicle.ota.result"),
		Group:             getEnv("OTA_WORKER_GROUP", "ota-worker"),
		Consumer:          getEnv("OTA_WORKER_CONSUMER", hostnameFallback("ota-worker-local")),
		BlockTimeout:      time.Duration(getEnvInt("OTA_WORKER_BLOCK_MS", 2000)) * time.Millisecond,
		BatchSize:         getEnvInt("OTA_WORKER_BATCH_SIZE", 16),
		RetryLimit:        getEnvInt("OTA_WORKER_RETRY_LIMIT", 3),
		PollInterval:      time.Duration(getEnvInt("OTA_WORKER_POLL_MS", 500)) * time.Millisecond,
		Once:              getEnv("WORKER_RUN_ONCE", "false") == "true",
		StorageMode:       strings.ToLower(getEnv("OTA_WORKER_STORAGE_MODE", "mysql")),
		DeadLetterStream:  getEnv("WORKER_DEAD_LETTER_STREAM", "vehicle.dead_letter"),
		ChainRPCURL:       firstNonEmptyEnv("CHAIN_RPC_URL", "AEGIS_CHAIN_RPC_URL"),
		ChainMode:         getEnv("CHAIN_MODE", "cloudchain"),
		ChainID:           getEnvInt64("CHAIN_ID", 20261209),
		AnchorSignerKey:   getEnv("ANCHOR_SIGNER_PRIVATE_KEY", ""),
		EvidenceBatchSize: getEnvInt("EVIDENCE_WORKER_BATCH_SIZE", 64),
		AnchorBatchSize:   getEnvInt("ANCHOR_WORKER_BATCH_SIZE", 8),
		AnchorReceiptTTL:  time.Duration(getEnvInt("ANCHOR_RECEIPT_TIMEOUT_MINUTES", 60)) * time.Minute,
		EvidenceStream:           getEnv("EVIDENCE_STREAM", "vehicle.evidence.raw"),
		EvidenceGroup:            getEnv("EVIDENCE_GROUP", "evidence-ingest-group"),
		EvidenceConsumer:         getEnv("EVIDENCE_CONSUMER", hostnameFallback("evidence-ingest")),
		EvidenceDeadLetterStream: getEnv("EVIDENCE_DEAD_LETTER_STREAM", "vehicle.evidence.dead_letter"),
		DigitalKeyBatchSize:      getEnvInt("DIGITAL_KEY_BATCH_SIZE", 32),
		DigitalKeyScanInterval:   time.Duration(getEnvInt("DIGITAL_KEY_SCAN_INTERVAL_SEC", 60)) * time.Second,
		DigitalKeyMaxRetries:     getEnvInt("DIGITAL_KEY_MAX_RETRIES", 5),
		V2XStream:                getEnv("V2X_STREAM", "vehicle.v2x.decision"),
		V2XGroup:                 getEnv("V2X_GROUP", "v2x-worker"),
		V2XConsumer:              getEnv("V2X_CONSUMER", hostnameFallback("v2x-worker")),
		V2XDeadLetterStream:      getEnv("V2X_DEAD_LETTER_STREAM", "vehicle.v2x.dead_letter"),
		V2XMaxRetries:            getEnvInt("V2X_MAX_RETRIES", 5),
		V2XAuthenticityRequired:  getEnv("V2X_AUTHENTICITY_REQUIRED", "true") == "true",
		TelemetryStream:           getEnv("TELEMETRY_STREAM", "vehicle.telemetry.raw"),
		TelemetryGroup:            getEnv("TELEMETRY_GROUP", "telemetry-worker"),
		TelemetryConsumer:         getEnv("TELEMETRY_CONSUMER", hostnameFallback("telemetry-worker")),
		TelemetryDeadLetterStream: getEnv("TELEMETRY_DEAD_LETTER_STREAM", "vehicle.telemetry.dead_letter"),
		CommandBatchSize:          getEnvInt("COMMAND_BATCH_SIZE", 32),
		CommandPollInterval:       time.Duration(getEnvInt("COMMAND_POLL_MS", 1000)) * time.Millisecond,
		CommandMaxRetries:         getEnvInt("COMMAND_MAX_RETRIES", 5),
		CommandTimeoutSec:         getEnvInt("COMMAND_TIMEOUT_SEC", 300),
		Projection: ProjectionConfig{
			SourceMode:    getEnv("PROJECTION_SOURCE_MODE", "archived"),
			ArchivePath:   getEnv("PROJECTION_ARCHIVE_PATH", ""),
			Contract:      getEnv("PROJECTION_CONTRACT", ""),
			FromBlock:     uint64(getEnvInt64("PROJECTION_FROM_BLOCK", 0)),
			FinalityDepth: uint64(getEnvInt64("PROJECTION_FINALITY_DEPTH", 1)),
			BlockWindow:   uint64(getEnvInt64("PROJECTION_BLOCK_WINDOW", 4096)),
			Topic0:        getEnv("PROJECTION_TOPIC0", ""),
			QueryAddr:     getEnv("PROJECTION_QUERY_ADDR", "127.0.0.1:8201"),
			CursorName:    getEnv("PROJECTION_CURSOR_NAME", ""),
	GovernanceInterval: time.Duration(getEnvInt64("PROJECTION_GOVERNANCE_INTERVAL_SECONDS", 30)) * time.Second,
		},
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseInt(value, 10, 64); err == nil {
			return parsed
		}
	}
	return fallback
}

func firstNonEmptyEnv(keys ...string) string {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	return ""
}

func hostnameFallback(prefix string) string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		return prefix
	}
	return prefix + "-" + host
}

func parseDatabaseURL(raw string) string {
	if raw == "" || !strings.HasPrefix(raw, "mysql+pymysql://") {
		return raw
	}
	rest := strings.TrimPrefix(raw, "mysql+pymysql://")
	parts := strings.SplitN(rest, "@", 2)
	if len(parts) != 2 {
		return raw
	}
	hostParts := strings.SplitN(parts[1], "/", 2)
	dbName := ""
	if len(hostParts) == 2 {
		dbName = strings.SplitN(hostParts[1], "?", 2)[0]
	}
	return fmt.Sprintf("%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", parts[0], hostParts[0], dbName)
}
