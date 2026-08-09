package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	DSN                    string
	MinIOEndpoint          string
	MinIOAccessKey         string
	MinIOSecretKey         string
	MinIOBucket            string
	OTAKeyWrapSecret       string
	JWTSecret              string
	BesuRPCURL             string
	ChainMode              string
	ChainID                string
	ContractAddressesPath  string
	DeploymentManifestPath string
	AnchorSignerPrivateKey string
	OTAChunkSize           int64
	OTAMaxUploadMB         int64
	ServerPort             string
	ReportsDir             string
}

// Load reads configuration from environment variables, applying defaults
// where no value is set.
func Load() *Config {
	return &Config{
		DSN:                    parseDatabaseURL(getEnv("DATABASE_URL", "mysql+pymysql://root:root@127.0.0.1:3307/aegisdrive")),
		MinIOEndpoint:          stripScheme(getEnv("MINIO_ENDPOINT", "127.0.0.1:9000")),
		MinIOAccessKey:         getEnv("MINIO_ACCESS_KEY", "minioadmin"),
		MinIOSecretKey:         getEnv("MINIO_SECRET_KEY", "minioadmin"),
		MinIOBucket:            getEnv("MINIO_BUCKET", "aegisdrive-ota"),
		OTAKeyWrapSecret:       getEnv("OTA_KEY_WRAP_SECRET", ""),
		JWTSecret:              getEnv("JWT_SECRET", ""),
		BesuRPCURL:             getEnv("BESU_RPC_URL", getEnv("CHAIN_RPC_URL", getEnv("AEGIS_CHAIN_RPC_URL", "http://127.0.0.1:8545"))),
		ChainMode:              getEnv("CHAIN_MODE", "local"),
		ChainID:                getEnv("CHAIN_ID", getEnv("AEGIS_CHAIN_ID", "20261209")),
		ContractAddressesPath:  getEnv("CONTRACT_ADDRESSES_PATH", getEnv("AEGIS_CONTRACT_ADDRESSES_PATH", "configs/chain/contract_addresses.besu.json")),
		DeploymentManifestPath: getEnv("DEPLOYMENT_MANIFEST_PATH", "deploy/contracts/deployment-manifest.json"),
		AnchorSignerPrivateKey: getEnv("ANCHOR_SIGNER_PRIVATE_KEY", ""),
		OTAChunkSize:           getEnvInt64("OTA_CHUNK_SIZE", 268435456),
		OTAMaxUploadMB:         getEnvInt64("OTA_MAX_UPLOAD_MB", 512),
		ServerPort:             getEnv("SERVER_PORT", "8000"),
		ReportsDir:             getEnv("REPORTS_DIR", "reports/GO_FINAL"),
	}
}

// parseDatabaseURL converts a Python-style mysql+pymysql:// DSN into a
// go-sql-driver/mysql DSN. If the URL does not use the mysql+pymysql
// scheme it is returned unchanged.
func parseDatabaseURL(rawURL string) string {
	if !strings.HasPrefix(rawURL, "mysql+pymysql://") {
		return rawURL
	}

	rest := strings.TrimPrefix(rawURL, "mysql+pymysql://")

	parts := strings.SplitN(rest, "@", 2)
	if len(parts) != 2 {
		return rawURL
	}
	userPass := parts[0]
	hostDB := parts[1]

	hostParts := strings.SplitN(hostDB, "/", 2)
	hostPort := hostParts[0]
	dbName := ""
	if len(hostParts) == 2 {
		dbAndQuery := hostParts[1]
		if idx := strings.Index(dbAndQuery, "?"); idx >= 0 {
			dbName = dbAndQuery[:idx]
		} else {
			dbName = dbAndQuery
		}
	}

	return fmt.Sprintf("%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		userPass, hostPort, dbName)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}

// stripScheme removes http:// or https:// prefix from an endpoint string.
func stripScheme(endpoint string) string {
	endpoint = strings.TrimPrefix(endpoint, "https://")
	endpoint = strings.TrimPrefix(endpoint, "http://")
	return endpoint
}
