package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/cloud-workers-go/internal/digitalkey"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	worker, err := digitalkey.NewWorker(ctx, cfg, logger)
	if err != nil {
		logger.Fatalf("create digital-key-worker: %v", err)
	}
	defer worker.Close()

	logger.Printf("starting %s batch_size=%d scan_interval=%s poll_interval=%s",
		cfg.WorkerName, cfg.DigitalKeyBatchSize, cfg.DigitalKeyScanInterval, cfg.PollInterval)
	if err := worker.Run(ctx); err != nil && ctx.Err() == nil {
		logger.Fatalf("digital-key-worker stopped: %v", err)
	}
}
