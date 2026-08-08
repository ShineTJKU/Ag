package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"aegisdrive/cloud-workers-go/internal/authorityruntime"
	"aegisdrive/cloud-workers-go/internal/chain"
	"aegisdrive/cloud-workers-go/internal/config"
	"aegisdrive/cloud-workers-go/internal/deposition"
	"aegisdrive/cloud-workers-go/internal/settlement"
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
// TransitionCoordinator via authorityruntime.TransitionAdapter. The production
// TransitionExecutor that writes authoritative business state (CapabilityEpoch /
// Binding / reputation) is supplied by P0-3; until then a nil executor makes the
// untrusted feedback leg fail closed (the settlement records truthfully as
// SETTLED but the operation does not claim a fabricated terminal transition).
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

	// Feedback adapter: drives the §98 TransitionCoordinator on untrusted
	// settlements. The authoritative TransitionExecutor is the P0-3 production
	// wiring; nil here keeps the untrusted feedback leg fail-closed.
	feedback := authorityruntime.NewTransitionAdapter(nil)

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
