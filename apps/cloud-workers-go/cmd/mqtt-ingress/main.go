// mqtt-ingress — Deployable Vehicle-Cloud Connectivity Runtime (M8).
// Subscribes vehicle→cloud MQTT topics, writes each message to message_inbox
// (dedup), verifies the SignedEnvelopeV1 + Authority, then routes to the
// business ingestor (telemetry / presence / command result / OTA / events).
//
// Env:
//
//	MQTT_BROKER_URL    tls://host:8883
//	MQTT_CA_FILE       TLS CA PEM
//	MQTT_VEHICLE_CERT  vehicle cert PEM (CN=vehicle_VEH-001)
//	MQTT_VEHICLE_KEY   vehicle key PEM
//	MYSQL_DSN          cloud-workers DSN
//	WORKER_ID          ingress worker id (default mqtt-ingress)
package main

import (
	"context"
	"database/sql"
	"crypto/ed25519"
	"encoding/hex"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"aegisdrive/cloud-workers-go/internal/authority"
	"aegisdrive/cloud-workers-go/internal/messaging/ingress"
	"aegisdrive/cloud-workers-go/internal/messaging/inbox"
	"aegisdrive/cloud-workers-go/internal/messaging/mqtt"
	"aegisdrive/cloud-workers-go/internal/messaging/topics"

	_ "github.com/go-sql-driver/mysql"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	logger := log.New(os.Stdout, "mqtt-ingress: ", log.LstdFlags|log.LUTC)

	dsn := envOr("MYSQL_DSN", "")
	if dsn == "" {
		logger.Fatal("MYSQL_DSN required")
	}
	brokerURL := envOr("MQTT_BROKER_URL", "tls://127.0.0.1:8883")

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		logger.Fatalf("open db: %v", err)
	}
	defer db.Close()

	client, err := mqtt.New(mqtt.Config{
		BrokerURL:      brokerURL,
		ClientID:       "mqtt-ingress",
		CAFile:         envOr("MQTT_CA_FILE", ""),
		CertFile:       envOr("MQTT_VEHICLE_CERT", ""),
		KeyFile:        envOr("MQTT_VEHICLE_KEY", ""),
		ConnectTimeout: 10 * time.Second,
		ReconnectBase:  1 * time.Second,
		ReconnectMax:   15 * time.Second,
	})
	if err != nil {
		logger.Fatalf("mqtt client: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := client.Connect(ctx); err != nil {
		logger.Fatalf("mqtt connect: %v", err)
	}
	defer client.Disconnect(200 * time.Millisecond)
	logger.Printf("connected to %s", brokerURL)

	// inbox + handler (demo engine for E2E; production engine wiring is M9+)
	ib, err := inbox.New(db)
	if err != nil {
		logger.Fatalf("open inbox: %v", err)
	}
	var engine *authority.Engine
	if signerKeyPath := envOr("AEGIS_SIGNER_KEY", ""); signerKeyPath != "" {
		seedHex, err := os.ReadFile(signerKeyPath)
		if err != nil {
			logger.Fatalf("AEGIS_SIGNER_KEY: %v", err)
		}
		seed, derr := hex.DecodeString(strings.TrimSpace(string(seedHex)))
		if derr != nil || len(seed) != ed25519.SeedSize {
			logger.Fatalf("AEGIS_SIGNER_KEY: expected 32-byte hex ed25519 seed")
		}
		priv := ed25519.NewKeyFromSeed(seed)
		engine = authority.NewDemoEngine(priv.Public().(ed25519.PublicKey))
		logger.Printf("ingress: demo authority engine active (signer key file)")
	} else if signerPubHex := envOr("AEGIS_SIGNER_PUB", ""); signerPubHex != "" {
		raw, derr := hex.DecodeString(signerPubHex)
		if derr != nil || len(raw) != ed25519.PublicKeySize {
			logger.Fatalf("AEGIS_SIGNER_PUB: expected 32-byte hex ed25519 pubkey")
		}
		engine = authority.NewDemoEngine(ed25519.PublicKey(raw))
		logger.Printf("ingress: demo authority engine active (signer pub configured)")
	}
	h, err := ingress.New(db, ib, engine, logger)
	if err != nil {
		logger.Fatalf("ingress handler: %v", err)
	}
	if err := h.EnsureSchemas(ctx); err != nil {
		logger.Fatalf("ensure schemas: %v", err)
	}

	// subscribe to all vehicle→cloud topics (wildcard per vehicle)
	subs := []topics.Kind{
		topics.KindTelemetry,
		topics.KindPresence,
		topics.KindCommandResult,
		topics.KindOTAProgress,
		topics.KindOTAResult,
		topics.KindEventRisk,
		topics.KindEventSecurity,
		topics.KindV2XEvidence,
	}
	for _, kind := range subs {
		topic := "aegisdrive/v1/vehicles/+/" + string(kind)
		if err := client.SubscribeQoS1(ctx, topic, func(t string, p []byte) {
			h.Handle(ctx, t, p)
		}); err != nil {
			logger.Fatalf("subscribe %s: %v", topic, err)
		}
	}
	logger.Printf("ingress subscribed; running (dedup + verify + route)")
	<-ctx.Done()
}