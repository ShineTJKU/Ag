// mqtt-publisher — Deployable Vehicle-Cloud Connectivity Runtime (M8).
// Drains message_outbox (PENDING) and publishes each row over real MQTT QoS1;
// marks PUBLISHED only after PUBACK (ADR-014 R9). Reuses the M3 outbox
// Publisher; the MQTT transport is the M1 client.
//
// Env:
//
//	MQTT_BROKER_URL    tls://host:8883
//	MQTT_CA_FILE       TLS CA PEM
//	MQTT_CLOUD_CERT    cloud publisher cert PEM (CN=cloud-operator)
//	MQTT_CLOUD_KEY     cloud publisher key PEM
//	MYSQL_DSN          cloud-workers DSN
//	WORKER_ID          publisher worker id (default mqtt-publisher)
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"aegisdrive/cloud-workers-go/internal/messaging/mqtt"
	"aegisdrive/cloud-workers-go/internal/messaging/outbox"

	_ "github.com/go-sql-driver/mysql"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	logger := log.New(os.Stdout, "mqtt-publisher: ", log.LstdFlags|log.LUTC)

	dsn := envOr("MYSQL_DSN", "")
	if dsn == "" {
		logger.Fatal("MYSQL_DSN required")
	}
	brokerURL := envOr("MQTT_BROKER_URL", "tls://127.0.0.1:8883")
	workerID := envOr("WORKER_ID", "mqtt-publisher")

	// outbox store
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		logger.Fatalf("open db: %v", err)
	}
	ob, err := outbox.New(db)
	if err != nil {
		logger.Fatalf("open outbox: %v", err)
	}

	// MQTT client (cloud publisher identity)
	client, err := mqtt.New(mqtt.Config{
		BrokerURL:      brokerURL,
		ClientID:       "cloud-operator",
		CAFile:         envOr("MQTT_CA_FILE", ""),
		CertFile:       envOr("MQTT_CLOUD_CERT", ""),
		KeyFile:        envOr("MQTT_CLOUD_KEY", ""),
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

	pub := outbox.NewPublisher(ob, func(c context.Context, topic string, payload []byte) error {
		if err := client.PublishQoS1(c, topic, payload); err != nil {
			return err
		}
		// Broker PUBACK received: a command.request is now on the vehicle
		// channel — advance cloud_commands to DELIVERED so the result
		// ingestor (which matches status='DELIVERED') can ACK it.
		if strings.HasSuffix(topic, "/commands/request") {
			if err := markCommandDelivered(c, db, payload); err != nil {
				logger.Printf("publisher: mark command delivered error=%v", err)
			}
		}
		return nil
	}, workerID)
	logger.Printf("publisher running worker_id=%s", workerID)
	if err := pub.Run(ctx); err != nil {
		logger.Fatalf("publisher stopped: %v", err)
	}
}

// markCommandDelivered transitions cloud_commands PENDING → DELIVERED after
// the broker acknowledged the command envelope publish (message_id ==
// command_id, the codebase convention; see command.OutboxDispatcher).
func markCommandDelivered(ctx context.Context, db *sql.DB, envelopeBytes []byte) error {
	var id struct {
		MessageID string `json:"message_id"`
	}
	if err := json.Unmarshal(envelopeBytes, &id); err != nil || id.MessageID == "" {
		return fmt.Errorf("command envelope message_id missing")
	}
	res, err := db.ExecContext(ctx, `UPDATE cloud_commands
SET status = ?, delivered_at = NOW(), updated_at = NOW()
WHERE command_id = ? AND status = ?
`, "DELIVERED", id.MessageID, "PENDING")
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("command %s not PENDING (or unknown)", id.MessageID)
	}
	return nil
}