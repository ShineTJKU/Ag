package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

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
