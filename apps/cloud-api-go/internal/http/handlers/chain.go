package handlers

import (
	"context"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	"aegisdrive/cloud-api-go/internal/http/response"
	"aegisdrive/cloud-api-go/internal/infrastructure/besu"

	"github.com/go-chi/chi/v5"
)

// GetChainContracts serves the CANONICAL contract inventory for the connected
// chain instance. Runtime V1 (RUNTIME-CONFIG-01 §17/18): the response MUST come
// from the currently loaded canonical manifest — never from the compiled
// fallback, never a hardcoded subset, never historical deployments. Each entry
// carries its deployment identity (tx hash, block) from the manifest and the
// live verification state (eth_getCode + runtime bytecode hash match).
func (h *Handlers) GetChainContracts(w http.ResponseWriter, r *http.Request) {
	// Source of truth: the loaded deployment manifest (canonical 15). If a
	// runtime profile has no manifest, fall back to the global ContractNames
	// (which the manifest loader has populated) and report the source.
	contracts := []map[string]interface{}{}
	var chainClient *besu.Client
	if h.ChainRegistry != nil {
		chainClient = h.ChainRegistry.Client()
	}

	source := "manifest"
	names := besu.CanonicalContractNames
	addrOf := func(name string) string {
		if h.DeploymentManifest != nil {
			if mc, ok := h.DeploymentManifest.Contracts[name]; ok {
				return mc.ContractAddress
			}
		}
		return besu.ContractNames[name]
	}
	if h.DeploymentManifest == nil {
		source = "compiled-fallback"
	}

	for _, name := range names {
		addr := addrOf(name)
		codeVerified := "UNKNOWN"
		hashMatch := "UNKNOWN"
		if chainClient != nil && addr != "" {
			code, err := chainClient.GetCode(r.Context(), addr)
			switch {
			case err != nil:
				codeVerified = "UNKNOWN"
			case code == "" || code == "0x" || code == "0x0":
				codeVerified = "false"
			default:
				codeVerified = "true"
				if h.DeploymentManifest != nil {
					if mc, ok := h.DeploymentManifest.Contracts[name]; ok && mc.RuntimeCodeHash != "" {
						if onchain, ok2 := runtimeCodeHash(r.Context(), chainClient, addr); ok2 {
							hashMatch = fmt.Sprintf("%t", strings.EqualFold(onchain, mc.RuntimeCodeHash))
						}
					}
				}
			}
		}
		entry := map[string]interface{}{
			"name":               name,
			"address":            addr,
			"version":            "UNKNOWN", // not hardcoded (CARD-06)
			"deployed_at":        nil,
			"chain_id":           nil,
			"code_verified":      codeVerified,
			"runtime_hash_match": hashMatch,
			"source":             source,
		}
		if h.DeploymentManifest != nil {
			if mc, ok := h.DeploymentManifest.Contracts[name]; ok {
				entry["deployment_tx_hash"] = mc.DeployTxHash
				entry["deployment_block"] = mc.DeployBlockNumber
				entry["runtime_code_hash"] = mc.RuntimeCodeHash
			}
		}
		contracts = append(contracts, entry)
	}
	response.Success(w, r, contracts)
}

// runtimeCodeHash recomputes keccak256(eth_getCode(address)) for the live
// verification state. Returns (hash, ok).
func runtimeCodeHash(ctx context.Context, client *besu.Client, addr string) (string, bool) {
	code, err := client.GetCode(ctx, addr)
	if err != nil {
		return "", false
	}
	hexCode := strings.TrimPrefix(code, "0x")
	if hexCode == "" {
		return "", false
	}
	raw, err := hex.DecodeString(hexCode)
	if err != nil {
		return "", false
	}
	sum := appcrypto.Keccak256(raw)
	return "0x" + hex.EncodeToString(sum), true
}

func (h *Handlers) GetChainBlockLatest(w http.ResponseWriter, r *http.Request) {
	if h.ChainRegistry == nil {
		response.Success(w, r, map[string]interface{}{"connected": false})
		return
	}
	client := h.ChainRegistry.Client()
	block, err := client.GetBlockByNumber(r.Context(), "latest")
	if err != nil {
		slog.Warn("chain: get block failed", "error", err)
		response.Success(w, r, map[string]interface{}{"connected": false, "error": err.Error()})
		return
	}

	response.Success(w, r, map[string]interface{}{
		"number":      hexToInt(block.Number),
		"hash":        block.Hash,
		"parent_hash": block.ParentHash,
		"timestamp":   hexToTimestamp(block.Timestamp),
		"tx_count":    block.TxCount,
		"gas_used":    hexToInt(block.GasUsed),
		"gas_limit":   hexToInt(block.GasLimit),
		"miner":       block.Miner,
		"connected":   true,
	})
}

func (h *Handlers) GetChainTx(w http.ResponseWriter, r *http.Request) {
	txHash := chi.URLParam(r, "txHash")
	if h.ChainRegistry == nil {
		response.Success(w, r, map[string]interface{}{
			"hash":      txHash,
			"connected": false,
		})
		return
	}
	client := h.ChainRegistry.Client()
	tx, err := client.GetTransactionDetail(r.Context(), txHash)
	if err != nil {
		slog.Warn("chain: get tx failed", "hash", txHash, "error", err)
		response.Success(w, r, map[string]interface{}{
			"hash":    txHash,
			"status":  "not_found",
			"error":   err.Error(),
		})
		return
	}

	status := "pending"
	if tx.Status == "0x1" {
		status = "success"
	} else if tx.Status == "0x0" {
		status = "reverted"
	}

	response.Success(w, r, map[string]interface{}{
		"hash":         tx.Hash,
		"block_number": hexToInt(tx.BlockNumber),
		"from":         tx.From,
		"to":           tx.To,
		"value":        tx.Value,
		"gas":          hexToInt(tx.Gas),
		"gas_used":     hexToInt(tx.GasUsed),
		"gas_price":    hexToInt(tx.GasPrice),
		"nonce":        hexToInt(tx.Nonce),
		"input":        tx.Input,
		"status":       status,
		"connected":    true,
	})
}

func (h *Handlers) GetChainPeers(w http.ResponseWriter, r *http.Request) {
	// BINDING CARD-06: peer identity must come from the actual RPC source;
	// fabricated peer-N ids are removed. This client only exposes the peer
	// COUNT, so individual peer ids are UNKNOWN (peers_available=false) and
	// never synthesized.
	if h.ChainRegistry == nil {
		response.Success(w, r, map[string]interface{}{
			"peer_count": 0, "peers": []interface{}{}, "connected": false, "peers_available": false,
		})
		return
	}
	client := h.ChainRegistry.Client()
	peerCountHex, err := client.GetPeerCount(r.Context())
	if err != nil {
		slog.Warn("chain: peer count failed", "error", err)
		response.Success(w, r, map[string]interface{}{
			"peer_count": nil, "peers": []interface{}{}, "connected": false,
			"error": err.Error(), "peers_available": false,
		})
		return
	}
	peerCount := hexToInt(peerCountHex)
	response.Success(w, r, map[string]interface{}{
		"peer_count":      peerCount,
		"peers":           []interface{}{},
		"peer_ids":        nil,
		"peers_available": false,
		"connected":       true,
	})
}

func (h *Handlers) GetChainMetricsSummary(w http.ResponseWriter, r *http.Request) {
	// Reuse the Besu metrics handler logic
	h.GetBesuMetricsSummary(w, r)
}
