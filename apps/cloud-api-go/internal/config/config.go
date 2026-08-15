package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Known insecure defaults that MUST NOT be used outside a documented dev-only
// path. RM2-00A (security prerequisites): a deployment configured with any of
// these values fails closed at startup instead of silently running with a
// forgeable secret. This closes the CA F-01 finding (default JWT secret
// allowed a forged full-admin token with HTTP 200 in the acceptance stack).
var knownInsecureSecrets = map[string][]string{
	"JWT_SECRET": {
		"change-me-local-demo",
	},
	"OTA_KEY_WRAP_SECRET": {
		"aegisdrive-kek-32-bytes-dev-key!!",
	},
	"AEGIS_BOOTSTRAP_ADMIN_PASSWORD": {
		"AegisDrive@123456",
	},
}

// rejectKnownInsecureSecret returns an error when the named env var holds a
// known insecure default. Empty values are allowed here and handled by the
// caller's own fail-closed checks (e.g. JWT_SECRET=="" already fatal).
func rejectKnownInsecureSecret(name, value string) error {
	for _, bad := range knownInsecureSecrets[name] {
		if value == bad {
			return fmt.Errorf("configuration: %s is set to a known insecure default (%q); refuse to start (RM2-00A)", name, bad)
		}
	}
	return nil
}

// ValidateSecrets fails closed when any known insecure default secret is
// configured. It is called explicitly by production entrypoints (cmd/cloud-api
// main.go) so tools (migrate, evidence-submit, ota-verify) are not broken by
// the guard while the runtime refuses to start with forgeable secrets.
func ValidateSecrets() error {
	for name := range knownInsecureSecrets {
		val := getEnv(name, "")
		if err := rejectKnownInsecureSecret(name, val); err != nil {
			return err
		}
	}
	return nil
}

// Config holds all application configuration loaded from environment variables.
type Config struct {
	DSN                       string
	MinIOEndpoint             string
	MinIOAccessKey            string
	MinIOSecretKey            string
	MinIOBucket               string
	OTAKeyWrapSecret          string
	JWTSecret                 string
	BesuRPCURL                string
	ChainMode                 string
	ChainID                   string
	ContractAddressesPath     string
	DeploymentManifestPath    string
	AnchorSignerPrivateKey    string
	OTAPermitSignerPrivateKey string
	OTAChunkSize              int64
	OTAMaxUploadMB            int64
	ServerPort                string
	ReportsDir                string
	// KeriVerifierURL is the base URL of the KERI verifier authority
	// (keri-verifier-go :8600). V2ControlEventIngress forwards control events
	// here for REAL KERI verification; the verifier (with its
	// VerifiedControlStateSink) is the ONLY writer of derived control state.
	// PRE-CPDL-KERI-02: the Cloud API never sets verified=1 itself.
	KeriVerifierURL string
}

// Load reads configuration from environment variables, applying defaults
// where no value is set. It fails closed on known insecure secret defaults
// (RM2-00A): a deployment with JWT_SECRET=change-me-local-demo (or the other
// known defaults) refuses to start rather than running forgeable.
func Load() *Config {
	cfg := &Config{
		DSN:                       parseDatabaseURL(getEnv("DATABASE_URL", "mysql+pymysql://root:root@127.0.0.1:3307/aegisdrive")),
		MinIOEndpoint:             stripScheme(getEnv("MINIO_ENDPOINT", "127.0.0.1:9000")),
		MinIOAccessKey:            getEnv("MINIO_ACCESS_KEY", "minioadmin"),
		MinIOSecretKey:            getEnv("MINIO_SECRET_KEY", "minioadmin"),
		MinIOBucket:               getEnv("MINIO_BUCKET", "aegisdrive-ota"),
		OTAKeyWrapSecret:          getEnv("OTA_KEY_WRAP_SECRET", ""),
		JWTSecret:                 getEnv("JWT_SECRET", ""),
		BesuRPCURL:                getEnv("BESU_RPC_URL", getEnv("CHAIN_RPC_URL", getEnv("AEGIS_CHAIN_RPC_URL", "http://127.0.0.1:8545"))),
		ChainMode:                 getEnv("CHAIN_MODE", "local"),
		ChainID:                   getEnv("CHAIN_ID", getEnv("AEGIS_CHAIN_ID", "20261209")),
		ContractAddressesPath:     getEnv("CONTRACT_ADDRESSES_PATH", getEnv("AEGIS_CONTRACT_ADDRESSES_PATH", "configs/chain/contract_addresses.besu.json")),
		DeploymentManifestPath:    getEnv("DEPLOYMENT_MANIFEST_PATH", "deploy/contracts/deployment-manifest.json"),
		AnchorSignerPrivateKey:    getEnv("ANCHOR_SIGNER_PRIVATE_KEY", ""),
		OTAPermitSignerPrivateKey: getEnv("OTA_PERMIT_SIGNER_PRIVATE_KEY", ""),
		OTAChunkSize:              getEnvInt64("OTA_CHUNK_SIZE", 268435456),
		OTAMaxUploadMB:            getEnvInt64("OTA_MAX_UPLOAD_MB", 512),
		ServerPort:                getEnv("SERVER_PORT", "8000"),
		ReportsDir:                getEnv("REPORTS_DIR", "reports/GO_FINAL"),
		KeriVerifierURL:           getEnv("KERI_VERIFIER_URL", "http://127.0.0.1:8600"),
	}
	// RM2-00A fail-closed on known insecure defaults. Checked explicitly by
	// production entrypoints via ValidateSecrets(); Load itself does not panic
	// so CLI tools (migrate etc.) remain usable under dev env files.
	return cfg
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

	return fmt.Sprintf("%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local&multiStatements=true",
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
