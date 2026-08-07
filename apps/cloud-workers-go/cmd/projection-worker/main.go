package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/chain"
	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/cloud-workers-go/internal/projection"
	"aegisdrive/cloud-workers-go/internal/projectioningest"
)

// projection-worker — G4-PROJECTION production wiring (FIX-PROJECTION-01).
//
// This daemon is the production entry that closes audit FIND-1 (MAJOR):
// internal/projection previously had NO non-test caller. It owns BOTH
// production entry points:
//
//  1. INGRESS: consumes the authoritative finalized-event stream
//     (projectioningest.Source) and folds every accepted event through the
//     idempotent inbox -> domain projector -> MySQL read model, via
//     projectioningest.Ingestor (a production caller of
//     projection.NewProjector + Project).
//  2. QUERY: serves projectioningest.QueryServer (a production caller of
//     ReadDerivedState) over HTTP at cfg.Projection.QueryAddr:
//     GET /projection/state?domain=<d>&subject=<s>
//
// Source modes:
//   - archived (default): PROJECTION_ARCHIVE_PATH must point at a committed
//     projection.Archive JSON. Deterministic; used for rebuild and the explicit
//     "明确归档证据" ingestion.
//   - besu: poll live Besu via CHAIN_RPC_URL / CHAIN_ID / PROJECTION_CONTRACT
//     with a finality gate. Requires a deployer-supplied log router (below).
//
// Run modes: single pass (WORKER_RUN_ONCE=true) ingests the source once then
// continues serving the query endpoint; otherwise it ingests every
// OTA_WORKER_POLL_MS (reuse the generic poll knob) indefinitely.
func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := sql.Open("mysql", cfg.DatabaseDSN)
	if err != nil {
		logger.Fatalf("projection-worker: open mysql: %v", err)
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		logger.Fatalf("projection-worker: mysql unreachable (set DATABASE_URL): %v", err)
	}
	if cfg.DatabaseDSN == "" {
		logger.Fatalf("projection-worker: DATABASE_URL is empty; cannot wire projection")
	}

	proj := projection.NewProjector(db)

	source, err := buildSource(ctx, cfg, logger)
	if err != nil {
		logger.Fatalf("projection-worker: build source: %v", err)
	}

	cursorName := cfg.Projection.CursorName
	if cursorName == "" {
		cursorName = source.Name()
	}

	ingOpts := []projectioningest.IngestorOption{
		projectioningest.WithPollInterval(cfg.PollInterval),
	}
	if cfg.Once {
		ingOpts = append(ingOpts, projectioningest.WithOnce())
	}
	ingestor := projectioningest.NewIngestor(proj, source, logger, ingOpts...)
	query := projectioningest.NewQueryServer(proj, cfg.Projection.QueryAddr, logger)

	logger.Printf("projection-worker starting source=%s cursor=%s query=%s once=%v",
		cfg.Projection.SourceMode, cursorName, cfg.Projection.QueryAddr, cfg.Once)

	// Run ingress in the foreground (ingestor itself may be a loop); serve the
	// query endpoint in a goroutine so both entry points live in one daemon.
	queryErr := make(chan error, 1)
	go func() {
		queryErr <- query.Run(ctx)
	}()

	runErr := ingestor.Run(ctx)

	// Drain the query goroutine on shutdown / error.
	select {
	case err := <-queryErr:
		if err != nil && !errors.Is(err, context.Canceled) {
			logger.Fatalf("projection-worker: query server failed: %v", err)
		}
	default:
	}

	if runErr != nil && !errors.Is(runErr, context.Canceled) {
		logger.Fatalf("projection-worker: ingest loop failed: %v", runErr)
	}
	logger.Printf("projection-worker stopped")
}

// buildSource constructs the authoritative finalized-event source from config.
func buildSource(ctx context.Context, cfg config.Config, logger *log.Logger) (projectioningest.Source, error) {
	switch cfg.Projection.SourceMode {
	case "archived":
		if cfg.Projection.ArchivePath == "" {
			return nil, errors.New("PROJECTION_SOURCE_MODE=archived requires PROJECTION_ARCHIVE_PATH")
		}
		src, err := projectioningest.NewArchivedSourceFromFile("archived", cfg.Projection.ArchivePath)
		if err != nil {
			return nil, err
		}
		logger.Printf("projection-worker archive_path=%s chain_id=%d contract=%s events=%d",
			cfg.Projection.ArchivePath, src.ChainID, src.Contract, len(src.Events))
		return src, nil

	case "besu":
		if cfg.ChainRPCURL == "" {
			return nil, errors.New("PROJECTION_SOURCE_MODE=besu requires CHAIN_RPC_URL")
		}
		if cfg.Projection.Contract == "" {
			return nil, errors.New("PROJECTION_SOURCE_MODE=besu requires PROJECTION_CONTRACT")
		}
		// The chain client needs no signer for read-only GetLogs/GetBlockNumber.
		client, err := chain.NewClient(cfg.ChainRPCURL, cfg.ChainID, "")
		if err != nil {
			return nil, err
		}
		// A live-Besu consumption requires a contract-ABI-aware log router to map
		// a raw log to a domain-typed ChainEvent. The projection package stays
		// ABI-agnostic by design; a concrete router is deployer-supplied. For
		// this card the archived path is the reproducible ingress; the besu path
		// is wired and compiles/honest-limited (see final-report non-goal).
		router := func(_ context.Context, chainID uint64, l chain.LogEntry) (projection.ChainEvent, error) {
			return projection.ChainEvent{}, errors.New("projection-worker: besu log router not supplied for chain " +
				itoa64(chainID) + " log " + l.TransactionHash)
		}
		return projectioningest.NewBesuLogSource(client, router, uint64(cfg.ChainID),
			cfg.Projection.Contract, cfg.Projection.FromBlock, "besu-logs",
			projectioningest.WithFinalityDepth(cfg.Projection.FinalityDepth),
			projectioningest.WithBlockWindow(cfg.Projection.BlockWindow),
			projectioningest.WithTopic(cfg.Projection.Topic0))
	default:
		return nil, errors.New("PROJECTION_SOURCE_MODE must be 'archived' or 'besu', got " + cfg.Projection.SourceMode)
	}
}

func itoa64(v uint64) string {
	if v == 0 {
		return "0"
	}
	var b [24]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
