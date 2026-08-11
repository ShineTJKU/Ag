package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/cloud-workers-go/internal/chain"
	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/cloud-workers-go/internal/deposition"
	"aegisdrive/cloud-workers-go/internal/settlement"
	"aegisdrive/cloud-workers-go/internal/transitionexec"
	"aegisdrive/cloud-workers-go/internal/v2x"
	"aegisdrive/evidencev29"
)

// settlement-feedback-worker — AegisTrust V2.9.2 P0-2 (task t_19fe168680738)
// public settlement-feedback-worker daemon. This is the PRODUCTION ENTRY for the
// shared OTA / DigitalKey / V2X governance terminal (decision D2).
//
// It consumes ANCHOR_FINALIZED handoffs from the settlement_outbox (written by
// the anchor worker within its finalization transaction) and runs each through:
//
//	evidence collection -> real-chain finality verify -> §46 Settlement ->
//	settlement_record provenance -> §98 feedback transition ->
//	operations REQUESTED..COMPLETED
//
// Fail-closed (D2 hard rule): no handoff reaches SETTLED unless the real Besu
// chain confirms receipt.success && block>0 && finality && evidence_root match.
// Without a real chain reader, SETTLED is DENIED and the handoff is BLOCKED.
//
// Feedback leg (P0-3 boundary): the settlement worker calls the §98
// TransitionCoordinator via authorityruntime.TransitionAdapter. P0-3 supplies the
// PRODUCTION TransitionExecutor (internal/transitionexec) that writes authoritative
// business state (SUSPENDED CapabilityEpoch / FROZEN digital-key lease / retired
// use-key epoch) to MySQL. If the executor's DB is unavailable the untrusted
// feedback leg fails closed (the settlement records truthfully as SETTLED but the
// operation does not claim a fabricated terminal transition — never a false
// SATISFIED).
func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Real-chain reader: the finality source of truth. A missing RPC URL yields
	// a fail-closed reader (SETTLED denied -> BLOCKED) — never a synthetic anchor.
	client, chainErr := chain.NewClient(cfg.ChainRPCURL, cfg.ChainID, "")
	reader := evidencev29.ChainReader(nil)
	if chainErr != nil {
		logger.Printf("settlement-feedback-worker chain client unavailable: %v (SETTLED will be DENIED/BLOCKED, fail-closed)", chainErr)
	} else {
		reader = deposition.NewRealChainReader(client, deposition.FinalityDepth)
	}

	// Feedback adapter (P0-3 wiring): drives the §98 TransitionCoordinator on
	// untrusted settlements with the PRODUCTION TransitionExecutor that persists
	// the authoritative business state (SUSPENDED CapabilityEpoch / FROZEN
	// digital-key lease / retired use-key epoch) in MySQL. The next
	// Authorization reads this state change (P0-4). A nil/broken executor keeps
	// the untrusted feedback leg fail-closed (no fabricated SATISFIED).
	execDB, execOpened, errOpen := openExecDB(cfg)
	if errOpen != nil {
		logger.Printf("settlement-feedback-worker: authoritative executor DB unavailable: %v (untrusted feedback leg DENIED/BLOCKED, fail-closed)", errOpen)
	}
	executor := transitionexec.New(execDB)
	var feedback authorityruntime.FeedbackPort = authorityruntime.NewTransitionAdapter(executor)
	if execOpened {
		defer execDB.Close()
	}
	// RM2-12B physical-root governance leg (2026-08-12 裁决 A): an adverse V2X
	// settlement ALSO transitions the offending source's PhysicalObservationRoot
	// ACTIVE→MONITORED→SUSPENDED — independent of the RM2-06E trust leg
	// (frozen boundary: Trust/Reputation State ≠ Physical Root State; no
	// capability_v2x_epoch advancement is claimed by RM2-12B). Composed at the
	// composition root to avoid the authorityruntime↔v2x import cycle.
	if execOpened {
		rootGov := v2x.NewRootGovernance(execDB)
		feedback = &dualFeedback{trust: feedback, rootGov: rootGov}
	}

	worker, err := settlement.NewWorker(ctx, cfg, logger,
		settlement.WithChainReader(reader),
		settlement.WithFeedback(feedback),
	)
	if err != nil {
		logger.Fatalf("create settlement-feedback-worker: %v", err)
	}
	defer worker.Close()

	logger.Printf("starting %s chain_rpc=%s chain_id=%d poll_interval=%s once=%v",
		cfg.WorkerName, cfg.ChainRPCURL, cfg.ChainID, cfg.PollInterval, cfg.Once)
	if err := worker.Run(ctx); err != nil && ctx.Err() == nil {
		logger.Fatalf("settlement-feedback-worker stopped: %v", err)
	}
}

// openExecDB opens a dedicated MySQL handle for the authoritative
// TransitionExecutor (P0-3). It returns (db, true(opened here), error). On
// failure it returns (nil, false, err) so the caller binds a fail-closed
// executor (nil db => every transition errors, no SATISFIED fabrication).
func openExecDB(cfg config.Config) (*sql.DB, bool, error) {
	if cfg.DatabaseDSN == "" {
		return nil, false, errorsMissingDSN()
	}
	db, err := sql.Open("mysql", cfg.DatabaseDSN)
	if err != nil {
		return nil, false, err
	}
	db.SetMaxOpenConns(6)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(15 * time.Minute)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, false, err
	}
	return db, true, nil
}

type errMissing string

func (e errMissing) Error() string { return string(e) }
func errorsMissingDSN() error      { return errMissing("transitionexec: DATABASE_URL not configured") }

// dualFeedback composes the RM2-06E trust leg (TransitionAdapter → LOWER_TRUST
// → v2x_reputation) with the RM2-12B physical-root governance leg
// (ApplyAdverseSettlement → PhysicalObservationRoot ACTIVE→MONITORED→SUSPENDED)
// for V2X adverse settlements. Both legs are idempotent; a root-governance
// error fails the handoff closed so the worker retries (never a silently
// half-applied governance outcome).
type dualFeedback struct {
	trust   authorityruntime.FeedbackPort
	rootGov *v2x.RootGovernance
}

func (d *dualFeedback) RunSettlementFeedback(ctx context.Context, settled *evidencev29.Settlement) (*evidencev29.StateTransitionRequirement, *evidencev29.TransitionEvidence, error) {
	req, evid, err := d.trust.RunSettlementFeedback(ctx, settled)
	if err != nil {
		return nil, nil, err
	}
	if settled.Type == evidencev29.SettlementV2XEvent &&
		settled.Result == string(evidencev29.StateSettledUntrusted) {
		if _, gerr := d.rootGov.ApplyAdverseSettlement(ctx, settled.SubjectID, settled.SettlementID, "V2X_MALICIOUS"); gerr != nil {
			return nil, nil, fmt.Errorf("settlement-feedback-worker: root governance leg: %w", gerr)
		}
	}
	return req, evid, nil
}
