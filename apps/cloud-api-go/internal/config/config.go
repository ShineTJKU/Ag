package config

import (
	"crypto/sha256"
	"encoding/hex"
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
	"MINIO_ACCESS_KEY": {
		"minioadmin",
	},
	"MINIO_SECRET_KEY": {
		"minioadmin",
	},
	"ANCHOR_SIGNER_PRIVATE_KEY": {
		// start.ps1 / local scripts shipped this exact dev key; it must never
		// be accepted by a runtime deployment (RUNTIME-CONFIG-01).
		"cade718ebeee57f45196f2c9d8948815e472808c63bb8eb805e5b75ed67d14be",
	},
}

// devAllowsInsecureSecrets reports whether the process was explicitly launched
// in a dev-only mode that tolerates known insecure secrets
// (AEGIS_DEV_ALLOW_INSECURE_SECRETS=true). Runtime V1 application containers
// never set this; acceptance credentials come from approved secret injection.
func devAllowsInsecureSecrets() bool {
	return os.Getenv("AEGIS_DEV_ALLOW_INSECURE_SECRETS") == "true"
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

// Migration mode constants (RUNTIME-CONFIG-01 §23-24).
const (
	// MigrationModeApply is ONLY for the dedicated migration-runner job.
	MigrationModeApply = "apply"
	// MigrationModeVerifyOnly is the default for application containers:
	// verify schema state, never mutate it.
	MigrationModeVerifyOnly = "verify-only"
	// MigrationModeDisabled skips migration checks entirely (strictly
	// pre-conditioned environments only).
	MigrationModeDisabled = "disabled"
)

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

	// ---- Runtime V1 deployment identity (RUNTIME-CONFIG-01) ----
	// MigrationMode controls who may mutate the schema:
	//   apply        ONLY the dedicated migration-runner job
	//   verify-only  application containers (cloud-api, workers) — default
	//   disabled     explicit skip for strictly pre-conditioned environments
	MigrationMode string
	// ConfigProfile names the deployment profile (runtime-v1-acceptance,
	// runtime-v1-demo, dev). It is recorded in /runtime/info and startup logs.
	ConfigProfile string
	// ExpectedSignerAddress, when set, is the public address the
	// ANCHOR_SIGNER_PRIVATE_KEY must derive to (SIGNER_ID check). Mismatch is
	// fail-closed at startup.
	ExpectedSignerAddress string
	// RequireChainManifest / RequireContractAddresses make chain identity and
	// contract manifest loading fail-closed. Runtime V1 defaults true whenever
	// a Besu RPC is configured and the profile is not dev.
	RequireChainManifest     bool
	RequireContractAddresses bool
	// ConfigDigest is a sha256 over normalized non-secret config plus secret
	// reference identities (never secret values). Exposed via /runtime/info.
	ConfigDigest string
	// SecretSource records where each required secret came from ("env" or
	// "file:<path>") — presence/identity only, never the value.
	SecretSource map[string]string
}

// Load reads configuration from environment variables, applying defaults
// where no value is set. It fails closed on known insecure secret defaults
// (RM2-00A): a deployment with JWT_SECRET=change-me-local-demo (or the other
// known defaults) refuses to start rather than running forgeable.
func Load() *Config {
	// Secret source abstraction (RUNTIME-CONFIG-01 §6): a required secret may
	// come from the process environment (NAME) or from a mounted secret file
	// (NAME_FILE=<path>, docker-secret pattern). The file source wins when both
	// are set so the deployment source of truth is the injected secret file,
	// never a shell export.
	secretSource := map[string]string{}
	secret := func(name string) string {
		if v := SecretValue(name); v != "" {
			if f := os.Getenv(name + "_FILE"); f != "" {
				secretSource[name] = "file:" + f
			} else {
				secretSource[name] = "env"
			}
			return v
		}
		secretSource[name] = "missing"
		return ""
	}

	cfg := &Config{
		DSN:                       parseDatabaseURL(getEnv("DATABASE_URL", "mysql+pymysql://root:root@127.0.0.1:3307/aegisdrive")),
		MinIOEndpoint:             stripScheme(getEnv("MINIO_ENDPOINT", "127.0.0.1:9000")),
		MinIOAccessKey:            secret("MINIO_ACCESS_KEY"),
		MinIOSecretKey:            secret("MINIO_SECRET_KEY"),
		MinIOBucket:               getEnv("MINIO_BUCKET", "aegisdrive-ota"),
		OTAKeyWrapSecret:          secret("OTA_KEY_WRAP_SECRET"),
		JWTSecret:                 secret("JWT_SECRET"),
		BesuRPCURL:                getEnv("BESU_RPC_URL", getEnv("CHAIN_RPC_URL", getEnv("AEGIS_CHAIN_RPC_URL", "http://127.0.0.1:8545"))),
		ChainMode:                 getEnv("CHAIN_MODE", "local"),
		ChainID:                   getEnv("CHAIN_ID", getEnv("AEGIS_CHAIN_ID", "20261209")),
		ContractAddressesPath:     getEnv("CONTRACT_ADDRESSES_PATH", getEnv("AEGIS_CONTRACT_ADDRESSES_PATH", "configs/chain/contract_addresses.besu.json")),
		DeploymentManifestPath:    getEnv("DEPLOYMENT_MANIFEST_PATH", "deploy/contracts/deployment-manifest.json"),
		AnchorSignerPrivateKey:    secret("ANCHOR_SIGNER_PRIVATE_KEY"),
		OTAPermitSignerPrivateKey: secret("OTA_PERMIT_SIGNER_PRIVATE_KEY"),
		OTAChunkSize:              getEnvInt64("OTA_CHUNK_SIZE", 268435456),
		OTAMaxUploadMB:            getEnvInt64("OTA_MAX_UPLOAD_MB", 512),
		ServerPort:                getEnv("SERVER_PORT", "8000"),
		ReportsDir:                getEnv("REPORTS_DIR", "reports/GO_FINAL"),
		KeriVerifierURL:           getEnv("KERI_VERIFIER_URL", "http://127.0.0.1:8600"),
		MigrationMode:             normalizeMigrationMode(getEnv("MIGRATIONS_MODE", "")),
		ConfigProfile:             getEnv("CONFIG_PROFILE", "dev"),
		ExpectedSignerAddress:     getEnv("EXPECTED_SIGNER_ADDRESS", ""),
		SecretSource:              secretSource,
	}
	// Runtime V1 fail-closed defaults: whenever a chain RPC is configured and
	// the profile is not dev, the deployment manifest and contract address
	// file are REQUIRED — a missing/wrong manifest must BLOCK startup instead
	// of silently serving a stale contract set.
	chainConfigured := cfg.BesuRPCURL != ""
	isDev := cfg.ConfigProfile == "dev"
	cfg.RequireChainManifest = getEnvBool("AEGIS_REQUIRE_CHAIN_MANIFEST", chainConfigured && !isDev)
	cfg.RequireContractAddresses = getEnvBool("AEGIS_REQUIRE_CONTRACT_ADDRESSES", chainConfigured && !isDev)
	cfg.ConfigDigest = ComputeConfigDigest(cfg)
	// RM2-00A fail-closed on known insecure defaults. Checked explicitly by
	// production entrypoints via ValidateSecrets(); Load itself does not panic
	// so CLI tools (migrate etc.) remain usable under dev env files.
	return cfg
}

// normalizeMigrationMode maps MIGRATIONS_MODE input to a canonical value.
// Empty input falls back to verify-only for runtime safety (application
// containers must never apply migrations by default). Unknown values are
// treated as verify-only and reported via /runtime/info.
func normalizeMigrationMode(mode string) string {
	switch mode {
	case MigrationModeApply:
		return MigrationModeApply
	case MigrationModeDisabled:
		return MigrationModeDisabled
	case "verify", "verify-only", "":
		return MigrationModeVerifyOnly
	default:
		return MigrationModeVerifyOnly
	}
}

// ValidMigrationMode reports whether the given mode is one of the canonical
// values.
func ValidMigrationMode(mode string) bool {
	switch mode {
	case MigrationModeApply, MigrationModeVerifyOnly, MigrationModeDisabled:
		return true
	}
	return false
}

// getEnvBool reads a boolean env var; absent → fallback.
func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	}
	return fallback
}

// SecretValue resolves a secret value from the environment (name) or a mounted
// secret file (name_FILE pointing at a file whose trimmed content is the
// secret). The file source wins when both are set.
func SecretValue(name string) string {
	if f := os.Getenv(name + "_FILE"); f != "" {
		if b, err := os.ReadFile(f); err == nil {
			if v := strings.TrimSpace(string(b)); v != "" {
				return v
			}
		}
	}
	return os.Getenv(name)
}

// ValidateRequiredSecrets fails closed when a required secret is missing,
// empty, or a known insecure default. Runtime V1 semantics: required secret
// missing → startup FAIL; empty → FAIL; known insecure default → FAIL
// (unless AEGIS_DEV_ALLOW_INSECURE_SECRETS=true is set explicitly).
func ValidateRequiredSecrets(cfg *Config) error {
	required := []struct {
		name string
		val  string
	}{
		{"JWT_SECRET", cfg.JWTSecret},
		{"MINIO_ACCESS_KEY", cfg.MinIOAccessKey},
		{"MINIO_SECRET_KEY", cfg.MinIOSecretKey},
	}
	if cfg.BesuRPCURL != "" {
		required = append(required, struct {
			name string
			val  string
		}{"ANCHOR_SIGNER_PRIVATE_KEY", cfg.AnchorSignerPrivateKey})
	}
	for _, r := range required {
		if r.val == "" {
			return fmt.Errorf("configuration: required secret %s is missing or empty — set %s (env) or %s_FILE (mounted secret file); startup FAIL (RUNTIME-CONFIG-01)", r.name, r.name, r.name)
		}
		if err := rejectKnownInsecureSecret(r.name, r.val); err != nil {
			if devAllowsInsecureSecrets() {
				continue
			}
			return err
		}
	}
	return nil
}

// ComputeConfigDigest produces a sha256 digest over normalized non-secret
// configuration plus secret REFERENCE identities (source type + presence),
// never the secret values themselves. It is exposed via /runtime/info and
// recorded in deployment evidence so a running process can be identified.
func ComputeConfigDigest(cfg *Config) string {
	h := sha256.New()
	write := func(s string) { h.Write([]byte(s)); h.Write([]byte{0}) }
	write("profile:" + cfg.ConfigProfile)
	write("dsn_identity:" + dbIdentity(cfg.DSN))
	write("minio_endpoint:" + cfg.MinIOEndpoint)
	write("minio_bucket:" + cfg.MinIOBucket)
	write("besu_rpc:" + cfg.BesuRPCURL)
	write("chain_id:" + cfg.ChainID)
	write("chain_mode:" + cfg.ChainMode)
	write("contract_addresses_path:" + cfg.ContractAddressesPath)
	write("manifest_path:" + cfg.DeploymentManifestPath)
	write("keri_url:" + cfg.KeriVerifierURL)
	write("server_port:" + cfg.ServerPort)
	write("migration_mode:" + cfg.MigrationMode)
	write("signer_expected:" + cfg.ExpectedSignerAddress)
	write("require_manifest:" + fmt.Sprintf("%t", cfg.RequireChainManifest))
	// Secret reference identities (presence/source only — never values).
	for _, name := range []string{"JWT_SECRET", "ANCHOR_SIGNER_PRIVATE_KEY", "MINIO_ACCESS_KEY", "MINIO_SECRET_KEY", "OTA_KEY_WRAP_SECRET", "AEGIS_BOOTSTRAP_ADMIN_PASSWORD"} {
		src, ok := cfg.SecretSource[name]
		if !ok {
			src = "not-read"
		}
		write("secret_ref:" + name + "=" + src)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// dbIdentity returns a non-secret identity of the DSN (host:port/db) so the
// digest is stable across password rotation.
func dbIdentity(dsn string) string {
	idx := strings.LastIndex(dsn, "@tcp(")
	if idx < 0 {
		return dsn
	}
	rest := dsn[idx+len("@tcp("):]
	if end := strings.Index(rest, ")"); end > 0 {
		hostPort := rest[:end]
		if slash := strings.Index(rest[end:], "/"); slash > 0 {
			return hostPort + rest[end+slash:]
		}
		return hostPort
	}
	return rest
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
