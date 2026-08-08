package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"aegisdrive/cloud-workers-go/internal/bus"
	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/cloud-workers-go/internal/ota"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	messageBus, err := bus.NewRedisStreamsBus(cfg.RedisURL)
	if err != nil {
		logger.Fatalf("create redis bus: %v", err)
	}
	defer messageBus.Close()

	store, err := createStore(ctx, cfg)
	if err != nil {
		logger.Fatalf("create ota result store: %v", err)
	}
	defer store.Close()

	logger.Printf("starting %s stream=%s group=%s consumer=%s storage=%s", cfg.WorkerName, cfg.Stream, cfg.Group, cfg.Consumer, cfg.StorageMode)
	worker := ota.NewWorker(cfg, messageBus, store, logger)
	// P0-5 §20.2: bind the production authoritative gateway-accept re-read so the
	// worker can re-check latest grant / gateway / binding state at Accept time
	// (grant revoked / gateway revoked / binding replaced => accept DENY, fail-closed).
	if db := openAcceptAuthorityDB(cfg); db != nil {
		defer db.Close()
		worker = worker.WithAcceptAuthority(ota.NewAcceptAuthorityReader(db))
	}
	if err := worker.Run(ctx); err != nil && ctx.Err() == nil {
		logger.Fatalf("ota-worker stopped: %v", err)
	}
}

func createStore(ctx context.Context, cfg config.Config) (ota.Store, error) {
	if cfg.StorageMode == "file" {
		return ota.NewFileStore(cfg.RuntimeDir)
	}
	return ota.NewMySQLStore(ctx, cfg.DatabaseDSN)
}

// openAcceptAuthorityDB opens a dedicated read connection to the authoritative
// OTA state for the §20.2 gateway-accept recheck. It returns nil when the DSN is
// not configured so the worker falls back to fail-closed (no authority => deny).
func openAcceptAuthorityDB(cfg config.Config) *sql.DB {
	if cfg.DatabaseDSN == "" {
		return nil
	}
	db, err := sql.Open("mysql", cfg.DatabaseDSN)
	if err != nil {
		return nil
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil
	}
	return db
}
