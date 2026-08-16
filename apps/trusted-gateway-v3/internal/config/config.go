// Package config loads the Trusted Gateway v3 runtime configuration from the
// environment, fail-closed. Every external dependency (cloud authority, KERI
// verifier, chain governance, vehicle/OVB bridge) is optional by URL but
// REQUIRED to produce a real ALLOW: an unconfigured or unreachable provider
// yields BLOCKED, never a fabricated decision.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	// ListenAddr is the Gateway decision API / console bind address.
	ListenAddr string
	// GatewayID is this gateway's identity (bound to a vehicle).
	GatewayID string
	// VehicleID is the vehicle this gateway is bound to.
	VehicleID string

	// TrustAnchorPEM is the Cloud Authority signer public key (P-256 PEM).
	// Permits are only accepted when signed by this anchor.
	TrustAnchorPEM string

	// CloudAPIBaseURL is the AegisDrive cloud API base (e.g. http://cloud-api:8001).
	// When empty, cloud authority is BLOCKED (no permit issuance).
	CloudAPIBaseURL string

	// KeriVerifierURL is the isolated KERI verifier service base
	// (e.g. http://keri-verifier:8082). GET /v1/aids/{aid}/state is the
	// KEL authority for control state.
	KeriVerifierURL string

	// ChainGovernanceURL is the chain governance state endpoint. It must
	// return the dual-state gate inputs: chainHead.status / controlEpoch /
	// eventSaidRef / sequence. When empty, governance gate is BLOCKED
	// (no optimistic ALLOW). This is the KB-06 dual-state consumption point.
	ChainGovernanceURL string

	// VehicleBackend selects the execution backend: "ovb" (HTTP bridge to
	// OVB) or "simulator". Defaults to "simulator".
	VehicleBackend string
	// OVBBridgeURL is the OVB HTTP bridge base URL (Linux OVB host).
	OVBBridgeURL string

	// DemoTruth enables the SIMULATED truth provider (lab/demo only). When
	// true, decisions carry source=simulated and are never presented as
	// cloud-verified. Default false (fail closed).
	DemoTruth bool

	// MQTT vehicle channel (M8). When MQTTBrokerURL is set, the gateway
	// connects to the broker as the vehicle identity and serves commands/OTA
	// over MQTT in addition to the HTTP decide API.
	MQTTBrokerURL string
	MQTTCAFile    string
	MQTTCertFile  string
	MQTTKeyFile   string
	MQTTClientID  string
	MQTTSignerPub string
	// MQTTSignerKey is the path to the hex Ed25519 SEED used to sign
	// vehicle→cloud result envelopes (demo; empty = unsigned outbound).
	MQTTSignerKey string
}

func Load(getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	cfg := Config{
		ListenAddr:         firstNonEmpty(getenv("AEGIS_LISTEN_ADDR"), "127.0.0.1:8090"),
		GatewayID:          getenv("AEGIS_GATEWAY_ID"),
		VehicleID:          getenv("AEGIS_VEHICLE_ID"),
		TrustAnchorPEM:     getenv("AEGIS_TRUST_ANCHOR_PEM"),
		CloudAPIBaseURL:    strings.TrimRight(getenv("AEGIS_CLOUD_API_URL"), "/"),
		KeriVerifierURL:    strings.TrimRight(getenv("AEGIS_KERI_VERIFIER_URL"), "/"),
		ChainGovernanceURL: strings.TrimRight(getenv("AEGIS_CHAIN_GOVERNANCE_URL"), "/"),
		VehicleBackend:     firstNonEmpty(getenv("AEGIS_VEHICLE_BACKEND"), "simulator"),
		OVBBridgeURL:       strings.TrimRight(getenv("AEGIS_OVB_BRIDGE_URL"), "/"),
		DemoTruth:          getenv("AEGIS_DEMO_TRUTH") == "1" || getenv("AEGIS_DEMO_TRUTH") == "true",

		MQTTBrokerURL: getenv("AEGIS_MQTT_BROKER_URL"),
		MQTTCAFile:    getenv("AEGIS_MQTT_CA_FILE"),
		MQTTCertFile:  getenv("AEGIS_MQTT_CERT_FILE"),
		MQTTKeyFile:   getenv("AEGIS_MQTT_KEY_FILE"),
		MQTTClientID:  getenv("AEGIS_MQTT_CLIENT_ID"),
		MQTTSignerPub: getenv("AEGIS_MQTT_SIGNER_PUB"),
	MQTTSignerKey: getenv("AEGIS_MQTT_SIGNER_KEY"),
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	var missing []string
	if strings.TrimSpace(c.GatewayID) == "" {
		missing = append(missing, "AEGIS_GATEWAY_ID")
	}
	if strings.TrimSpace(c.VehicleID) == "" {
		missing = append(missing, "AEGIS_VEHICLE_ID")
	}
	if strings.TrimSpace(c.TrustAnchorPEM) == "" {
		missing = append(missing, "AEGIS_TRUST_ANCHOR_PEM")
	}
	if len(missing) > 0 {
		return fmt.Errorf("fail-closed configuration missing: %s", strings.Join(missing, ", "))
	}
	switch c.VehicleBackend {
	case "ovb":
		if c.OVBBridgeURL == "" {
			return errors.New("fail-closed: AEGIS_VEHICLE_BACKEND=ovb requires AEGIS_OVB_BRIDGE_URL")
		}
	case "simulator":
	default:
		return fmt.Errorf("fail-closed: unsupported AEGIS_VEHICLE_BACKEND %q (ovb|simulator)", c.VehicleBackend)
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}