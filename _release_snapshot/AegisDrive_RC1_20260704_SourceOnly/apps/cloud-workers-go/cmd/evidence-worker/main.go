package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/cloud-workers-go/internal/evidence"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	worker, err := evidence.NewWorker(ctx, cfg, logger)
	if err != nil {
		logger.Fatalf("create evidence-worker: %v", err)
	}
	defer worker.Close()

	logger.Printf("starting %s batch_size=%d poll_interval=%s", cfg.WorkerName, cfg.EvidenceBatchSize, cfg.PollInterval)
	if err := worker.Run(ctx); err != nil && ctx.Err() == nil {
		logger.Fatalf("evidence-worker stopped: %v", err)
	}
}
