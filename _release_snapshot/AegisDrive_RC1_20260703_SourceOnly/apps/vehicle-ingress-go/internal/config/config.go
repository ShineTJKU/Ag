package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config contains runtime settings for the vehicle-only ingress plane.
type Config struct {
	ServerPort          string
	DatabaseDSN         string
	StaticRegistryPath  string
	StaticRegistryJSON  string
	DefaultHMACSecret   string
	DefaultAuthScopes   []string
	MessageBusMode      string
	RedisURL            string
	RedisDialTimeout    time.Duration
	StateBackend        string
	TimestampSkew       time.Duration
	MaxBodyBytes        int64
	RateLimitPerMinute  int
	DBMaxOpenConns      int
	DBMaxIdleConns      int
	LogLevelName        string
	PolicyVersion       string
	StrictConfiguration bool
}

func Load() Config {
	cfg := Config{
		ServerPort:          getEnv("VEHICLE_INGRESS_PORT", "8010"),
		DatabaseDSN:         parseDatabaseURL(getEnv("DATABASE_URL", "")),
		StaticRegistryPath:  getEnv("INGRESS_STATIC_REGISTRY_PATH", ""),
		StaticRegistryJSON:  getEnv("INGRESS_STATIC_REGISTRY_JSON", ""),
		DefaultHMACSecret:   getEnv("INGRESS_HMAC_SECRET", ""),
		DefaultAuthScopes:   parseCSV(getEnv("INGRESS_DEFAULT_AUTH_SCOPES", "TELEMETRY_BATCH,OTA_INSTALL_RESULT,OTA_VERIFY_RESULT,OTA_KEY_GRANT_AUDIT,V2X_DECISION,DIGITAL_KEY_AUDIT,EVIDENCE_EVENT,EVIDENCE_BATCH,GATEWAY_HEARTBEAT,GATEWAY_SECURITY_ALERT,OFFLINE_RECOVERY_BATCH,COMMAND_ACK")),
		MessageBusMode:      strings.ToLower(getEnv("MESSAGE_BUS_MODE", "redis")),
		RedisURL:            getEnv("REDIS_URL", "redis://127.0.0.1:6379/0"),
		RedisDialTimeout:    time.Duration(getEnvInt("REDIS_DIAL_TIMEOUT_MS", 1500)) * time.Millisecond,
		StateBackend:        strings.ToLower(getEnv("INGRESS_STATE_BACKEND", "memory")),
		TimestampSkew:       time.Duration(getEnvInt("INGRESS_TIMESTAMP_SKEW_SECONDS", 300)) * time.Second,
		MaxBodyBytes:        int64(getEnvInt("INGRESS_MAX_BODY_BYTES", 1048576)),
		RateLimitPerMinute:  getEnvInt("INGRESS_RATE_LIMIT_PER_MINUTE", 600),
		DBMaxOpenConns:      getEnvInt("INGRESS_DB_MAX_OPEN_CONNS", 20),
		DBMaxIdleConns:      getEnvInt("INGRESS_DB_MAX_IDLE_CONNS", 5),
		LogLevelName:        strings.ToLower(getEnv("LOG_LEVEL", "info")),
		PolicyVersion:       getEnv("INGRESS_POLICY_VERSION", "aegisdrive-vehicle-ingress-v1"),
		StrictConfiguration: getEnv("INGRESS_STRICT_CONFIG", "false") == "true",
	}
	if cfg.StrictConfiguration && cfg.DefaultHMACSecret == "" {
		panic("INGRESS_HMAC_SECRET is required when INGRESS_STRICT_CONFIG=true")
	}
	return cfg
}

func (c Config) LogLevel() slog.Level {
	switch c.LogLevelName {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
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

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			return parsed
		}
	}
	return fallback
}

func parseCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
