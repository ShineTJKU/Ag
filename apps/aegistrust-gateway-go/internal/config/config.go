package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	ListenAddr           string
	DatabasePath         string
	GatewayID            string
	AuthorityTrustAnchor string
	KeriVerifierURL      string
	VehicleAdapter       string
	KeyProvider          string
	// CloudBaseURL is the AegisTrust cloud API base (e.g. http://cloud-api:8001)
	// that Gateway-v2 POSTs its GatewayExecutionResult envelope to. Optional: a
	// gateway not configured for cloud evidence reporting runs in local-only
	// execution mode (repair / degraded offline) and simply does not report.
	CloudBaseURL string
	// ExecutionSignerKeyPath is the path to the P-256 private key used to sign
	// the AEGIS-SIGN-V1 request to CloudBaseURL (TEST-ONLY in the CUTOVER env per
	// RM2_INT_GWV2_DECISION_TESTKEYS.md). Optional; when empty cloud reporting
	// is disabled.
	ExecutionSignerKeyPath string
}

type Readiness struct {
	Ready  bool     `json:"ready"`
	Checks []string `json:"checks"`
}

func Load(getenv func(string) string) Config {
	if getenv == nil {
		getenv = os.Getenv
	}
	return Config{
		ListenAddr:             firstNonEmpty(getenv("AEGIS_GATEWAY_LISTEN_ADDR"), "127.0.0.1:8080"),
		DatabasePath:           getenv("AEGIS_GATEWAY_DATABASE_PATH"),
		GatewayID:              getenv("AEGIS_GATEWAY_ID"),
		AuthorityTrustAnchor:   getenv("AEGIS_AUTHORITY_TRUST_ANCHOR"),
		KeriVerifierURL:        getenv("AEGIS_KERI_VERIFIER_URL"),
		VehicleAdapter:         getenv("AEGIS_VEHICLE_ADAPTER"),
		KeyProvider:            getenv("AEGIS_GATEWAY_KEY_PROVIDER"),
		CloudBaseURL:           getenv("AEGIS_CLOUD_BASE_URL"),
		ExecutionSignerKeyPath: getenv("AEGIS_GATEWAY_EXECUTION_SIGNER_PRIVATE_KEY_PATH"),
	}
}

func (c Config) Validate() error {
	missing := make([]string, 0, 6)
	if strings.TrimSpace(c.DatabasePath) == "" {
		missing = append(missing, "AEGIS_GATEWAY_DATABASE_PATH")
	}
	if strings.TrimSpace(c.GatewayID) == "" {
		missing = append(missing, "AEGIS_GATEWAY_ID")
	}
	if strings.TrimSpace(c.AuthorityTrustAnchor) == "" {
		missing = append(missing, "AEGIS_AUTHORITY_TRUST_ANCHOR")
	}
	if strings.TrimSpace(c.KeriVerifierURL) == "" {
		missing = append(missing, "AEGIS_KERI_VERIFIER_URL")
	}
	if strings.TrimSpace(c.VehicleAdapter) == "" {
		missing = append(missing, "AEGIS_VEHICLE_ADAPTER")
	}
	if strings.TrimSpace(c.KeyProvider) == "" {
		missing = append(missing, "AEGIS_GATEWAY_KEY_PROVIDER")
	}
	if len(missing) > 0 {
		return fmt.Errorf("fail-closed configuration missing: %s", strings.Join(missing, ", "))
	}
	if c.VehicleAdapter == "none" || c.KeyProvider == "none" {
		return errors.New("fail-closed configuration rejects disabled vehicle/key providers")
	}
	return nil
}

func (c Config) Readiness(journalReady bool) Readiness {
	checks := []string{}
	if err := c.Validate(); err != nil {
		checks = append(checks, err.Error())
	}
	if !journalReady {
		checks = append(checks, "journal is not ready")
	}
	return Readiness{Ready: len(checks) == 0, Checks: checks}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
