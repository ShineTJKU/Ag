package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/bus"
	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/cloud-workers-go/internal/v2x"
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

	db, err := sql.Open("mysql", cfg.DatabaseDSN)
	if err != nil {
		logger.Fatalf("open mysql: %v", err)
	}
	db.SetMaxOpenConns(12)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		logger.Fatalf("ping mysql: %v", err)
	}
	defer db.Close()

	v2xCfg := v2x.NewV2XConfig(cfg)
	worker := v2x.NewWorker(v2xCfg, messageBus, db, cfg.WorkerName, logger)

	logger.Printf("starting %s stream=%s group=%s consumer=%s dead_letter=%s",
		cfg.WorkerName, v2xCfg.Stream, v2xCfg.Group, v2xCfg.Consumer, v2xCfg.DeadLetterStream)
	if err := worker.Run(ctx); err != nil && ctx.Err() == nil {
		logger.Fatalf("v2x-worker stopped: %v", err)
	}
}
