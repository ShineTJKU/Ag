package handlers

// runtime_identity.go implements Runtime V1 identity endpoints:
//   GET /runtime/info — build identity + config profile + chain instance +
//                        manifest digest + migration mode (no secrets)
//   GET /ready         — true only when the process can safely serve business
//                        traffic (schema verified, chain identity verified,
//                        deps reachable). Separate from /health (liveness).

import (
	"context"
	"net/http"
	"time"

	"aegisdrive/cloud-api-go/internal/buildinfo"
	"aegisdrive/cloud-api-go/internal/http/response"
	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
)

// GetRuntimeInfo returns the runtime self-identity: which code, which image,
// which config profile, which chain instance, which manifest, which migration
// mode. It NEVER exposes secret values — only secret source identities.
func (h *Handlers) GetRuntimeInfo(w http.ResponseWriter, r *http.Request) {
	info := map[string]interface{}{
		"build":           buildinfo.Identity(),
		"config_profile":  h.Config.ConfigProfile,
		"migration_mode":  h.Config.MigrationMode,
		"config_digest":   h.Config.ConfigDigest,
		"server_port":     h.Config.ServerPort,
		"chain": map[string]interface{}{
			"rpc_url":         h.Config.BesuRPCURL,
			"chain_id":        h.Config.ChainID,
			"chain_mode":      h.Config.ChainMode,
			"manifest_path":   h.Config.DeploymentManifestPath,
			"require_manifest": h.Config.RequireChainManifest,
		},
		"secret_sources": h.Config.SecretSource,
	}
	if h.DeploymentManifest != nil {
		info["chain_instance"] = map[string]interface{}{
			"chain_id":       h.DeploymentManifest.ChainID,
			"genesis_hash":   h.DeploymentManifest.GenesisHash,
			"network":        h.DeploymentManifest.Network,
			"consensus":      h.DeploymentManifest.Consensus,
			"validator_count": h.DeploymentManifest.ValidatorCnt,
			"deployer":       h.DeploymentManifest.Deployer,
			"anchor_signer":  h.DeploymentManifest.AnchorSigner,
			"contract_count": len(h.DeploymentManifest.Contracts),
			"contract_names": besu.CanonicalContractNames,
		}
	}
	if h.MigrationState != nil {
		info["migrations"] = map[string]interface{}{
			"max_applied":      h.MigrationState.MaxApplied,
			"max_expected":     h.MigrationState.MaxExpected,
			"complete":         h.MigrationState.Complete,
			"applied_versions": h.MigrationState.AppliedVersions,
		}
	}
	response.Success(w, r, info)
}

// GetReadiness implements GET /ready (RUNTIME-CONFIG-01 §43): a process can
// only claim READY when every capability contract that gates business traffic
// is satisfied. /health may stay alive while /ready=false (e.g. wrong genesis,
// manifest mismatch, migration drift, dependency unavailable).
func (h *Handlers) GetReadiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	checks := map[string]interface{}{}
	ready := true

	// 1. Database reachable + schema verified.
	if h.DB != nil {
		if err := h.DB.PingContext(ctx); err != nil {
			checks["database"] = map[string]interface{}{"ready": false, "reason": "unreachable"}
			ready = false
		} else if h.MigrationState != nil && !h.MigrationState.Complete {
			checks["database"] = map[string]interface{}{"ready": false, "reason": "migration state incomplete (verify-only drift)"}
			ready = false
		} else {
			checks["database"] = map[string]interface{}{"ready": true, "migration_max_applied": h.migrationMaxApplied(), "migration_max_expected": h.migrationMaxExpected()}
		}
	} else {
		checks["database"] = map[string]interface{}{"ready": false, "reason": "not wired"}
		ready = false
	}

	// 2. Chain identity + contract set (fail-closed gate already ran at
	// startup; readiness re-verifies the live chain identity when a manifest
	// is configured).
	if h.ChainRegistry != nil && h.DeploymentManifest != nil {
		idCtx, idCancel := context.WithTimeout(ctx, 10*time.Second)
		if err := h.ChainRegistry.Client().VerifyChainIdentityFailClosed(idCtx, h.DeploymentManifest); err != nil {
			idCancel()
			checks["chain"] = map[string]interface{}{"ready": false, "reason": err.Error()}
			ready = false
		} else {
			idCancel()
			checks["chain"] = map[string]interface{}{"ready": true, "chain_id": h.DeploymentManifest.ChainID, "genesis_hash": h.DeploymentManifest.GenesisHash, "contracts": len(h.DeploymentManifest.Contracts)}
		}
	} else if h.ChainRegistry != nil {
		checks["chain"] = map[string]interface{}{"ready": true, "note": "connected without deployment manifest (dev profile)"}
	} else {
		checks["chain"] = map[string]interface{}{"ready": false, "reason": "chain not configured"}
		ready = false
	}

	// 3. Storage (MinIO) reachable + bucket available (RUNTIME-CONFIG-01 §28).
	if h.Storage != nil {
		ok, err := h.Storage.BucketExists(ctx)
		if err != nil {
			checks["storage"] = map[string]interface{}{"ready": false, "reason": err.Error()}
			ready = false
		} else if !ok {
			checks["storage"] = map[string]interface{}{"ready": false, "reason": "bucket missing: " + h.Config.MinIOBucket}
			ready = false
		} else {
			checks["storage"] = map[string]interface{}{"ready": true, "bucket": h.Config.MinIOBucket}
		}
	} else {
		checks["storage"] = map[string]interface{}{"ready": false, "reason": "storage not wired"}
		ready = false
	}

	// 4. KERI verifier reachable (when configured).
	if h.Config.KeriVerifierURL != "" {
		checks["keri"] = map[string]interface{}{"ready": true, "endpoint": h.Config.KeriVerifierURL, "note": "endpoint configured; reachability handled by verifier itself"}
	}

	status := "ready"
	if !ready {
		status = "not_ready"
	}
	response.Success(w, r, map[string]interface{}{
		"status":  status,
		"ready":   ready,
		"checks":  checks,
		"service": "AegisDrive Go Cloud API",
	})
}

func (h *Handlers) migrationMaxApplied() int {
	if h.MigrationState != nil {
		return h.MigrationState.MaxApplied
	}
	return 0
}

func (h *Handlers) migrationMaxExpected() int {
	if h.MigrationState != nil {
		return h.MigrationState.MaxExpected
	}
	return 0
}
