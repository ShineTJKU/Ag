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
	"aegisdrive/trusted-gateway-v3/internal/mqttc"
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
	var httpProviders *gate.Providers
	if cfg.DemoTruth {
		state := truth.NewDemoState()
		srv = console.NewDemoServer(state, executor, cfg.GatewayID, cfg.VehicleID)
		log.Printf("trusted-gateway: DEMO TRUTH mode (source=simulated) — decisions are NOT cloud-verified")
	} else {
		httpProviders = &gate.Providers{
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

	// M8: MQTT vehicle channel (parallel to the HTTP decide API). When the
	// broker URL is configured, the gateway serves commands/OTA over MQTT.
	var mqttChan *mqttc.Channel
	if cfg.MQTTBrokerURL != "" {
		clientID := cfg.MQTTClientID
		if clientID == "" {
			clientID = "gateway-" + cfg.GatewayID
		}
		var chain *gate.Chain
		var source string
		if cfg.DemoTruth {
			chain = gate.New(gate.Providers{
				Keri:       truth.NewDemoProvider(srv.DemoState),
				Governance: truth.NewDemoProvider(srv.DemoState),
				Binding:    truth.NewDemoProvider(srv.DemoState),
				Trust:      truth.NewDemoProvider(srv.DemoState),
				Policy:     truth.NewDemoProvider(srv.DemoState),
			}, "simulated")
			source = "simulated"
		} else {
			chain = gate.New(*httpProviders, "cloud")
			source = "cloud"
		}
		mqttChan = mqttc.New(mqttc.Config{
			BrokerURL:       cfg.MQTTBrokerURL,
			CAFile:          cfg.MQTTCAFile,
			CertFile:        cfg.MQTTCertFile,
			KeyFile:         cfg.MQTTKeyFile,
			ClientID:        clientID,
			GatewayID:       cfg.GatewayID,
			VehicleID:       cfg.VehicleID,
			SignerPublicKey: cfg.MQTTSignerPub,
			DemoKELSeq:      7, // match trusted-gateway-v3 demo truth state
			DemoControlEpoch: 3,
		}, chain, executor, source, log.Default())
		if err := mqttChan.Connect(ctx); err != nil {
			log.Fatalf("trusted-gateway: mqtt connect: %v", err)
		}
		log.Printf("trusted-gateway v3 MQTT channel on %s (vehicle=%s)", cfg.MQTTBrokerURL, cfg.VehicleID)
	}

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