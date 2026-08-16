// Trusted Gateway v3 — vehicle-side security execution core with the
// KERI+chain dual-state confirmation chain and the demo console.
//
// Wiring:
//
//	config -> truth providers (cloud HTTP or demo) -> decision chain
//	       -> vehicle executor (OVB bridge or simulator) -> console API
//
// Usage:
//
//	AEGIS_DEMO_TRUTH=1 AEGIS_LISTEN_ADDR=:8090 go run ./cmd/gateway
//
// The demo mode serves the full decision chain with SIMULATED truth so the
// console works without the cloud/KERI/Besu stack. Production mode wires
// the real HTTP providers and BLOCKs when any service is unreachable.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"aegisdrive/trusted-gateway-v3/internal/config"
	"aegisdrive/trusted-gateway-v3/internal/console"
	"aegisdrive/trusted-gateway-v3/internal/gate"
	"aegisdrive/trusted-gateway-v3/internal/truth"
	"aegisdrive/trusted-gateway-v3/internal/vehicle"
)

func main() {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		log.Fatalf("trusted-gateway: %v", err)
	}

	executor, err := vehicle.New(cfg.VehicleBackend, cfg.OVBBridgeURL)
	if err != nil {
		log.Fatalf("trusted-gateway: vehicle backend: %v", err)
	}

	var srv *console.Server
	if cfg.DemoTruth {
		state := truth.NewDemoState()
		srv = console.NewDemoServer(state, executor, cfg.GatewayID, cfg.VehicleID)
		log.Printf("trusted-gateway: DEMO TRUTH mode (source=simulated) — decisions are NOT cloud-verified")
	} else {
		httpProviders := &gate.Providers{
			Keri:       &truth.KeriHTTPProvider{BaseURL: cfg.KeriVerifierURL},
			Governance: &truth.GovernanceHTTPProvider{BaseURL: cfg.ChainGovernanceURL},
			Binding:    &truth.CloudBindingTrustPolicyProvider{BaseURL: cfg.CloudAPIBaseURL},
			Trust:      &truth.CloudBindingTrustPolicyProvider{BaseURL: cfg.CloudAPIBaseURL},
			Policy:     &truth.CloudBindingTrustPolicyProvider{BaseURL: cfg.CloudAPIBaseURL},
		}
		srv = console.NewCloudServer(httpProviders, executor, cfg.GatewayID, cfg.VehicleID)
		log.Printf("trusted-gateway: CLOUD TRUTH mode (source=cloud) — unreachable services BLOCK the chain")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := &http.Server{Addr: cfg.ListenAddr, Handler: srv.Handler()}
	go func() {
		<-ctx.Done()
		_ = server.Shutdown(context.Background())
	}()
	log.Printf("trusted-gateway v3 listening on %s (gateway=%s vehicle=%s backend=%s)",
		cfg.ListenAddr, cfg.GatewayID, cfg.VehicleID, executor.Backend())
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
