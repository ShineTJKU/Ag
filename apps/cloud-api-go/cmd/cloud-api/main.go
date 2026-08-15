package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"aegisdrive/cloud-api-go/internal/application/auditunifiedsvc"
	"aegisdrive/cloud-api-go/internal/application/audstatussvc"
	"aegisdrive/cloud-api-go/internal/application/authsvc"
	"aegisdrive/cloud-api-go/internal/application/digitalkeyopssvc"
	"aegisdrive/cloud-api-go/internal/application/evidencesvc"
	"aegisdrive/cloud-api-go/internal/application/healthmatrixsvc"
	"aegisdrive/cloud-api-go/internal/application/keygrantsvc"
	"aegisdrive/cloud-api-go/internal/application/operationssvc"
	"aegisdrive/cloud-api-go/internal/application/opssvc"
	"aegisdrive/cloud-api-go/internal/application/otainstalltaskssvc"
	"aegisdrive/cloud-api-go/internal/application/otaprechecksvc"
	"aegisdrive/cloud-api-go/internal/application/otasvc"
	"aegisdrive/cloud-api-go/internal/application/reputationsvc"
	"aegisdrive/cloud-api-go/internal/application/v2xopssvc"
	"aegisdrive/cloud-api-go/internal/config"
	"aegisdrive/cloud-api-go/internal/domain/evidence"
	apphttp "aegisdrive/cloud-api-go/internal/http"
	"aegisdrive/cloud-api-go/internal/http/handlers"
	"aegisdrive/cloud-api-go/internal/http/middleware"
	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
	"aegisdrive/cloud-api-go/internal/infrastructure/migrations"
	"aegisdrive/cloud-api-go/internal/infrastructure/minio"
	"aegisdrive/cloud-api-go/internal/infrastructure/mysql"
	"aegisdrive/cloud-api-go/internal/infrastructure/outbox"
	"database/sql"
)

func main() {
	// Structured JSON logger on stdout.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	// ---- Configuration ----
	// RM2-00A: refuse to start with known insecure default secrets (e.g.
	// JWT_SECRET=change-me-local-demo) before anything else runs. This closes
	// CA F-01 (forged full-admin JWT with the default secret returned HTTP 200
	// in the acceptance stack).
	if err := config.ValidateSecrets(); err != nil {
		log.Fatal(err.Error())
	}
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
	if err := migrations.EnsureBootstrapAdmin(db); err != nil {
		log.Fatalf("bootstrap admin: %v", err)
	}
	slog.Info("migrations applied")

	// BACKEND-BUGFIX-WAVE-A A06: JWT revocation is durable — the revoked_tokens
	// table (migration 109) must exist before the store is wired.
	middleware.InitTokenRevocationStore(db)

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
	// Operations console aggregation services (P0): Entity Panorama, Unified
	// Audit, AUD acceptance status. These replace the frontend's parallel
	// Promise.allSettled拼接 with backend-driven aggregation.
	opsSvc := opssvc.NewService()
	auditUnifiedSvc := auditunifiedsvc.NewService()
	audStatusSvc := audstatussvc.NewService()
	healthMatrixSvc := healthmatrixsvc.NewService()
	otaPrecheckSvc := otaprechecksvc.NewService()
	otaInstallTaskSvc := otainstalltaskssvc.NewService()

	// P0 business state machines (this round): unified reputation service is
	// the foundation; digitalkeyopssvc and v2xopssvc depend on it for atomic
	// reputation impact (R6 fix). The adapter wraps reputationsvc.Service to
	// satisfy the lightweight ReputationClient interface both services expect
	// (avoids a hard import cycle).
	reputationSvc := reputationsvc.NewService()
	reputationAdapter := &reputationClientAdapter{svc: reputationSvc}
	// PRE-CPDL-DKEVIDENCE-07: the DK service emits CANONICAL, hash-chained
	// evidence through evidencesvc.PostEvent (payload_hash, prev/event hash,
	// operation_id, batch eligibility) — never a raw INSERT with empty hash.
	digitalKeyOpsSvc := digitalkeyopssvc.NewService(reputationAdapter, &dkEvidenceWriterAdapter{svc: evidenceSvc})
	v2xOpsSvc := v2xopssvc.NewService(reputationAdapter, &v2xEvidenceWriterAdapter{svc: evidenceSvc})

	operationsSvc := operationssvc.NewService()
	// ---- Besu Blockchain Client ----
	var chainRegistry *besu.Registry
	if cfg.BesuRPCURL != "" {
		chainIDInt, err := strconv.ParseInt(cfg.ChainID, 10, 64)
		if err != nil || chainIDInt == 0 {
			chainIDInt = 20261209
		}

		if err := besu.LoadContractAddresses(cfg.ContractAddressesPath, "/app/configs/chain/contract_addresses.besu.json", "configs/chain/contract_addresses.besu.json"); err != nil {
			slog.Error("failed to load besu contract addresses", "error", err)
			if os.Getenv("AEGIS_REQUIRE_CONTRACT_ADDRESSES") == "true" {
				os.Exit(1)
			}
		}

		// ---- Chain/contract deployment manifest (fail-closed identity) ----
		var deploymentManifest *besu.DeploymentManifest
		if dm, derr := besu.LoadDeploymentManifest(cfg.DeploymentManifestPath); derr != nil {
			slog.Error("failed to load deployment manifest", "error", derr)
			if os.Getenv("AEGIS_REQUIRE_CHAIN_MANIFEST") == "true" {
				os.Exit(1)
			}
		} else {
			deploymentManifest = dm
		}

		besuClient, err := besu.NewClient(cfg.BesuRPCURL, chainIDInt, cfg.AnchorSignerPrivateKey)
		if err != nil {
			slog.Error("failed to create besu client", "error", err)
		} else {
			chainRegistry = besu.NewRegistry(besuClient)

			// Fail-closed chain identity: if a deployment manifest is configured,
			// the connected chain MUST match manifest chain_id + genesis_hash, every
			// contract must have code, and runtime bytecode hash must match manifest.
			// Any mismatch is BLOCKED (no warn-and-continue).
			if deploymentManifest != nil {
				idCtx, idCancel := context.WithTimeout(context.Background(), 15*time.Second)
				if idErr := besuClient.VerifyChainIdentityFailClosed(idCtx, deploymentManifest); idErr != nil {
					idCancel()
					slog.Error("BLOCKED: chain/contract identity does not match deployment manifest", "error", idErr)
					os.Exit(1)
				}
				idCancel()
				slog.Info("chain identity verified against deployment manifest",
					"chain_id", deploymentManifest.ChainID,
					"genesis_hash", deploymentManifest.GenesisHash,
					"contracts", len(deploymentManifest.Contracts))
			}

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
	h := handlers.NewHandlers(db, cfg, storage, authSvc, otaSvc, keyGrantSvc, evidenceSvc, chainRegistry,
		opsSvc, auditUnifiedSvc, audStatusSvc, healthMatrixSvc, otaPrecheckSvc, otaInstallTaskSvc,
		reputationSvc, digitalKeyOpsSvc, v2xOpsSvc,
		operationsSvc)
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

	slog.Info("starting AegisDrive Go Cloud API", "port", cfg.ServerPort, "chain_mode", cfg.ChainMode, "chain_rpc_url", cfg.BesuRPCURL)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}

	slog.Info("server stopped")
}

// reputationClientAdapter wraps *reputationsvc.Service to satisfy the
// lightweight ReputationClient interface expected by digitalkeyopssvc and
// v2xopssvc. The interface only needs ApplyReputationEvent with positional
// args; the adapter translates that to reputationsvc.ReputationEventInput.
//
// This indirection avoids a hard import cycle: digitalkeyopssvc and v2xopssvc
// declare their own ReputationClient interface, and main.go wires the concrete
// reputationsvc.Service via this adapter. Both interfaces have identical
// signatures, so a single adapter satisfies both.
type reputationClientAdapter struct {
	svc *reputationsvc.Service
}

// ApplyReputationEvent implements the ReputationClient interface used by
// digitalkeyopssvc and v2xopssvc.
func (a *reputationClientAdapter) ApplyReputationEvent(
	ctx context.Context, db *sql.DB,
	subjectID, subjectType, domain, eventType string,
	scoreDelta float64,
	reasonCode, sourceEventID, idempotencyKey string,
) error {
	if a == nil || a.svc == nil {
		return nil
	}
	_, _, err := a.svc.ApplyReputationEvent(ctx, db, reputationsvc.ReputationEventInput{
		SubjectID:      subjectID,
		SubjectType:    subjectType,
		Domain:         domain,
		EventType:      eventType,
		ScoreDelta:     scoreDelta,
		ReasonCode:     reasonCode,
		SourceEventID:  sourceEventID,
		IdempotencyKey: idempotencyKey,
	})
	return err
}

// dkEvidenceWriterAdapter implements digitalkeyopssvc.EvidenceWriter on top
// of the canonical evidence service (PRE-CPDL-DKEVIDENCE-07). Every DK
// lifecycle event becomes a hash-chained evidence_events row with a real
// payload_hash and the operation_id it belongs to.
type dkEvidenceWriterAdapter struct{ svc *evidencesvc.EvidenceService }

func (a *dkEvidenceWriterAdapter) PostDKEvidence(ctx context.Context, db *sql.DB, in digitalkeyopssvc.DKEvidenceInput) (string, error) {
	if a == nil || a.svc == nil {
		return "", fmt.Errorf("dk evidence writer not wired")
	}
	eid, err := a.svc.PostEvent(ctx, db, &evidence.EvidenceEvent{
		EventType:   in.EventType,
		EntityType:  "digital_key_request",
		EntityID:    in.RequestID,
		Actor:       in.GatewayID,
		Data:        fmt.Sprintf(`{"request_id":"%s","detail":"%s"}`, in.RequestID, in.Detail),
		VehicleID:   in.VehicleID,
		GatewayID:   in.GatewayID,
		OperationID: in.OperationID,
	})
	if err != nil {
		return "", fmt.Errorf("dk evidence post: %w", err)
	}
	return eid, nil
}

// v2xEvidenceWriterAdapter implements v2xopssvc.EvidenceWriter on top of the
// canonical evidence service (PRE-CPDL-V2XEVIDENCE-08).
type v2xEvidenceWriterAdapter struct{ svc *evidencesvc.EvidenceService }

func (a *v2xEvidenceWriterAdapter) PostV2XEvidence(ctx context.Context, db *sql.DB, in v2xopssvc.V2XEvidenceInput) (string, error) {
	if a == nil || a.svc == nil {
		return "", fmt.Errorf("v2x evidence writer not wired")
	}
	eid, err := a.svc.PostEvent(ctx, db, &evidence.EvidenceEvent{
		EventType:   in.EventType,
		EntityType:  "v2x_candidate",
		EntityID:    in.CandidateID,
		Actor:       in.GatewayID,
		Data:        fmt.Sprintf(`{"candidate_id":"%s","subject_id":"%s"}`, in.CandidateID, in.SubjectID),
		VehicleID:   in.VehicleID,
		GatewayID:   in.GatewayID,
		OperationID: in.OperationID,
	})
	if err != nil {
		return "", fmt.Errorf("v2x evidence post: %w", err)
	}
	return eid, nil
}
