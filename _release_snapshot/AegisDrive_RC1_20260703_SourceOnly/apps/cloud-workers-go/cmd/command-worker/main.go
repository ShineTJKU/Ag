package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"aegisdrive/cloud-workers-go/internal/command"
	"aegisdrive/cloud-workers-go/internal/config"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	worker, err := command.NewWorker(ctx, cfg, logger)
	if err != nil {
		logger.Fatalf("create command-worker: %v", err)
	}
	defer worker.Close()

	logger.Printf("starting %s batch_size=%d poll_interval=%s max_retries=%d timeout_sec=%d",
		cfg.WorkerName, cfg.CommandBatchSize, cfg.CommandPollInterval, cfg.CommandMaxRetries, cfg.CommandTimeoutSec)
	if err := worker.Run(ctx); err != nil && ctx.Err() == nil {
		logger.Fatalf("command-worker stopped: %v", err)
	}
}
