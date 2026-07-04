package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"aegisdrive/cloud-api-go/internal/application/authsvc"
	"aegisdrive/cloud-api-go/internal/application/evidencesvc"
	"aegisdrive/cloud-api-go/internal/application/keygrantsvc"
	"aegisdrive/cloud-api-go/internal/application/otasvc"
	"aegisdrive/cloud-api-go/internal/config"
	apphttp "aegisdrive/cloud-api-go/internal/http"
	"aegisdrive/cloud-api-go/internal/http/handlers"
	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
	"aegisdrive/cloud-api-go/internal/infrastructure/minio"
	"aegisdrive/cloud-api-go/internal/infrastructure/mysql"
	"aegisdrive/cloud-api-go/internal/infrastructure/outbox"
)

func main() {
	// Structured JSON logger on stdout.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	// ---- Configuration ----
	cfg := config.Load()
	if cfg.JWTSecret == "" {
		log.Fatal("configuration: JWT_SECRET must be set")
	}
	slog.Info("configuration loaded")

	// ---- MySQL ----
	db, err := mysql.NewDB(cfg.DSN)
	if err != nil {
		log.Fatalf("mysql: %v", err)
	}
	defer db.Close()
	slog.Info("mysql connected")

	// ---- Database migrations ----
	if err := migrations.RunMigrations(db); err != nil {
		log.Fatalf("migrations: %v", err)
	}
	slog.Info("migrations applied")

	// ---- MinIO ----
	var storage *minio.Storage
	for attempt := 1; attempt <= 5; attempt++ {
		s, e := minio.NewStorage(
			cfg.MinIOEndpoint,
			cfg.MinIOAccessKey,
			cfg.MinIOSecretKey,
			cfg.MinIOBucket,
		)
		if e == nil {
			storage = s
			err = nil
			break
		}
		err = e
		slog.Warn("minio connect failed, retrying", "attempt", attempt, "error", e)
		time.Sleep(time.Duration(attempt) * 3 * time.Second)
	}
	if err != nil {
		log.Fatalf("minio: %v", err)
	}
	slog.Info("minio connected", "bucket", cfg.MinIOBucket)

	// ---- Application Services ----
	authSvc := authsvc.NewAuthService(cfg.JWTSecret)
	otaSvc := otasvc.NewOtaService(cfg)
	keyGrantSvc := keygrantsvc.NewKeyGrantService(cfg)
	evidenceSvc := evidencesvc.NewEvidenceService()

	// ---- Besu Blockchain Client ----
	var chainRegistry *besu.Registry
	if cfg.BesuRPCURL != "" {
		chainIDInt, err := strconv.ParseInt(cfg.ChainID, 10, 64)
		if err != nil || chainIDInt == 0 {
			chainIDInt = 20261209
		}

		besuClient, err := besu.NewClient(cfg.BesuRPCURL, chainIDInt, cfg.AnchorSignerPrivateKey)
		if err != nil {
			slog.Error("failed to create besu client", "error", err)
		} else {
			chainRegistry = besu.NewRegistry(besuClient)
			slog.Info("besu client initialized",
				"rpc_url", cfg.BesuRPCURL,
				"chain_id", chainIDInt,
				"signer_addr", besuClient.SignerAddress(),
			)

			// Verify all contract addresses have deployed code on-chain.
			verifyCtx, verifyCancel := context.WithTimeout(context.Background(), 15*time.Second)
			contractResults := chainRegistry.VerifyContracts(verifyCtx)
			verifyCancel()
			missingCount := 0
			for name, ok := range contractResults {
				if !ok {
					missingCount++
					slog.Error("besu: governance contract NOT deployed", "contract", name)
				}
			}
			if missingCount > 0 {
				slog.Warn("besu: some governance contracts are missing — chain features degraded",
					"missing", missingCount, "total", len(contractResults))
			} else {
				slog.Info("besu: all governance contracts verified on-chain",
					"count", len(contractResults))
			}

			// Grant required roles on all registry contracts (idempotent).
			roleCtx, roleCancel := context.WithTimeout(context.Background(), 60*time.Second)
			chainRegistry.EnsureRoles(roleCtx)
			roleCancel()
			if chainRegistry.RoleCheckFailed() {
				slog.Warn("besu: role initialization had errors — governance health will be degraded",
					"errors", chainRegistry.GetRoleCheckErrors())
			} else {
				slog.Info("besu: all required roles verified")
			}
		}
	} else {
		slog.Warn("besu rpc url not configured — chain features disabled")
	}

	// ---- Governance Anchor Outbox Worker ----
	var outboxWorker *outbox.Worker
	if chainRegistry != nil {
		outboxWorker = outbox.NewWorker(db, chainRegistry, 10*time.Second)
		go outboxWorker.Start()
		slog.Info("governance anchor outbox worker started")
	}

	// ---- HTTP Handlers ----
	h := handlers.NewHandlers(db, cfg, storage, authSvc, otaSvc, keyGrantSvc, evidenceSvc, chainRegistry)

	// ---- HTTP Router ----
	router := apphttp.NewRouter(h, chainRegistry, outboxWorker)

	// ---- HTTP Server ----
	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigCh
		slog.Info("shutting down", "signal", sig.String())

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if outboxWorker != nil {
			outboxWorker.Stop()
			slog.Info("outbox worker stopped")
		}

		if err := srv.Shutdown(ctx); err != nil {
			slog.Error("server forced to shutdown", "error", err)
		}
	}()

	slog.Info("starting AegisDrive Go Cloud API", "port", cfg.ServerPort, "chain_network", "AegisDrive Besu QBFT Permissioned Network")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}

	slog.Info("server stopped")
}
