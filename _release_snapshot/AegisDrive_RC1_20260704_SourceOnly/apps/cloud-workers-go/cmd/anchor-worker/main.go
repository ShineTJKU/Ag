package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"aegisdrive/cloud-workers-go/internal/anchor"
	"aegisdrive/cloud-workers-go/internal/config"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	worker, err := anchor.NewWorker(ctx, cfg, logger)
	if err != nil {
		logger.Fatalf("create anchor-worker: %v", err)
	}
	defer worker.Close()

	logger.Printf("starting %s chain_mode=%s chain_id=%d rpc=%s", cfg.WorkerName, cfg.ChainMode, cfg.ChainID, cfg.ChainRPCURL)
	if err := worker.Run(ctx); err != nil && ctx.Err() == nil {
		logger.Fatalf("anchor-worker stopped: %v", err)
	}
}
