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

// main is the PRODUCTION COMPOSITION ROOT for the v2x-worker.
//
// RM2-12C RM1-C1 (BLOCKER D1 resolution): the production startup path MUST
// construct and inject the RM2-12C authenticity chain:
//
//	main.go
//	→ construct dependencies
//	→ NewRootResolver(db)                  (12B, authority-bound, read-only)
//	→ NewSyntheticProvider(...)            (12A, SIMULATED/SYNTHETIC labelled)
//	→ NewWitnessRepository(db)             (12C RM1-C3, production consumer)
//	→ NewAuthenticityGateChain(db, root, location, witnesses)
//	→ worker.SetAuthenticityGateChain(chain)
//	→ worker.Run(ctx)
//
// Fail-fast dependency policy (RM1 §2.1):
//   - any nil dependency or chain construction error → startup FAIL
//     (logger.Fatalf) — NEVER a silent fallback to the reputation-only path
//   - legacy events without location metadata are handled INSIDE the chain
//     (Skipped / FR-14) — that is EVENT_HAS_INSUFFICIENT_DATA (legal
//     business state), which is distinct from CHAIN_NOT_CONFIGURED
//     (production configuration error → startup FAIL)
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

	// ---- RM2-12C RM1-C1: production composition root (fail-fast) ----
	// The chain is REQUIRED (V2X_AUTHENTICITY_REQUIRED defaults to true).
	// Constructing it here — in the production binary — is the ONLY
	// legitimate wiring point; tests that manually inject the chain are test
	// harnesses, not production wiring evidence.
	rootResolver := v2x.NewRootResolver(db)
	locProvider := v2x.NewSyntheticProvider("prod-v2x-worker") // SIMULATED provider (honest labelling)
	witnessRepo := v2x.NewWitnessRepository(db)                // production witness consumer (RM1-C3)
	chain, err := v2x.NewAuthenticityGateChain(db, rootResolver, locProvider, witnessRepo)
	if err != nil {
		logger.Fatalf("v2x-worker: RM2-12C authenticity chain construction FAILED (startup FAIL, no fallback): %v", err)
	}
	worker.SetAuthenticityGateChain(chain)
	// Belt-and-braces: Run() re-checks CHAIN_NOT_CONFIGURED under
	// AuthenticityRequired, so a future wiring regression fails startup.
	// ----------------------------------------------------------------

	logger.Printf("starting %s stream=%s group=%s consumer=%s dead_letter=%s authenticity=REQUIRED",
		cfg.WorkerName, v2xCfg.Stream, v2xCfg.Group, v2xCfg.Consumer, v2xCfg.DeadLetterStream)
	if err := worker.Run(ctx); err != nil && ctx.Err() == nil {
		logger.Fatalf("v2x-worker stopped: %v", err)
	}
}
