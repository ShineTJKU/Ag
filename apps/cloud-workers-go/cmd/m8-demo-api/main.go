// m8-demo-api — M8 Deployable Vehicle-Cloud Connectivity Runtime demo API.
// Exposes the HTTP entry points of the closed loop (POST /commands and
// POST /ota/campaigns) by reusing the cloud-workers business services
// (CommandService / OTAService + outbox). NOT a cloud-api route — this is the
// demonstration control surface for the local/serverside E2E.
//
// Env:
//
//	LISTEN_ADDR        (default 127.0.0.1:8300)
//	MYSQL_DSN          cloud-workers DSN
//	MQTT_SIGNER_KEY    path to operator Ed25519 PEM for envelope signing
//	VEHICLE_ID         default target vehicle (default VEH-001)
package main

import (
	"crypto/ed25519"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"context"

	"aegisdrive/cloud-workers-go/internal/command"
	"aegisdrive/cloud-workers-go/internal/messaging/outbox"
	"aegisdrive/cloud-workers-go/internal/ota"

	_ "github.com/go-sql-driver/mysql"
)

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// loadSignerKey reads a raw 64-byte Ed25519 seed from a hex file (demo only;
// production signing uses KMS). Generates one when the file is absent.
func loadSignerKey(path string) (ed25519.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err == nil {
		b, err := hex.DecodeString(string(raw))
		if err != nil || len(b) != ed25519.SeedSize {
			return nil, logAndErr("signer key: expected 32-byte hex seed")
		}
		return ed25519.NewKeyFromSeed(b), nil
	}
	// generate + persist
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, err
	}
	_ = pub
	if err := os.WriteFile(path, []byte(hex.EncodeToString(priv.Seed())), 0o600); err != nil {
		return nil, err
	}
	log.Printf("generated demo signer key at %s", path)
	return priv, nil
}

func logAndErr(msg string) error {
	log.Println(msg)
	return os.ErrInvalid
}

type createCommandBody struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type createCampaignBody struct {
	ReleaseID      string `json:"release_id"`
	Name           string `json:"name"`
	ManifestURL    string `json:"manifest_url"`
	ManifestDigest string `json:"manifest_digest"`
	VehicleID      string `json:"vehicle_id"`
}

func main() {
	logger := log.New(os.Stdout, "m8-demo-api: ", log.LstdFlags|log.LUTC)
	listen := envOr("LISTEN_ADDR", "127.0.0.1:8300")
	dsn := envOr("MYSQL_DSN", "")
	if dsn == "" {
		logger.Fatal("MYSQL_DSN required")
	}
	vehicleID := envOr("VEHICLE_ID", "VEH-001")

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		logger.Fatalf("open db: %v", err)
	}
	defer db.Close()

	ob, err := outbox.New(db)
	if err != nil {
		logger.Fatalf("open outbox: %v", err)
	}
	signKey, err := loadSignerKey(envOr("MQTT_SIGNER_KEY", "m8_demo_signer.key"))
	if err != nil {
		logger.Fatalf("signer: %v", err)
	}

	cmdSvc, err := command.NewCommandService(db, ob, signKey, vehicleID)
	if err != nil {
		logger.Fatalf("command service: %v", err)
	}
	if err := cmdSvc.EnsureSchema(context.Background()); err != nil {
		logger.Fatalf("command schema: %v", err)
	}
	otaSvc, err := ota.NewOTAService(db, ob, signKey)
	if err != nil {
		logger.Fatalf("ota service: %v", err)
	}
	if err := otaSvc.EnsureSchema(context.Background()); err != nil {
		logger.Fatalf("ota schema: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /commands", func(w http.ResponseWriter, r *http.Request) {
		var body createCommandBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		cmdID, err := cmdSvc.Create(r.Context(), command.CreateRequest{Type: body.Type, Payload: body.Payload})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"command_id": cmdID, "status": "QUEUED"})
	})
	mux.HandleFunc("POST /ota/campaigns", func(w http.ResponseWriter, r *http.Request) {
		var body createCampaignBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		campID, err := otaSvc.Create(r.Context(), ota.CreateCampaignRequest{
			ReleaseID: body.ReleaseID, Name: body.Name, ManifestURL: body.ManifestURL,
			ManifestDigest: body.ManifestDigest, VehicleID: body.VehicleID,
		})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"campaign_id": campID, "status": "CREATED"})
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger.Printf("m8 demo api listening on %s (vehicle=%s)", listen, vehicleID)
	if err := http.ListenAndServe(listen, mux); err != nil {
		logger.Fatalf("server: %v", err)
	}
	<-ctx.Done()
}