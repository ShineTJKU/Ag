package handlers

import (
	"log/slog"
	"net/http"

	"aegisdrive/cloud-api-go/internal/http/response"
	"aegisdrive/cloud-api-go/internal/infrastructure/besu"

	"github.com/go-chi/chi/v5"
)

func (h *Handlers) GetChainContracts(w http.ResponseWriter, r *http.Request) {
	// BINDING CARD-06: contract deployment facts come from manifest + runtime
	// code identity, never hardcoded. version/deployed_at are UNKNOWN unless
	// verified; code_verified reflects a live eth_getCode probe.
	contracts := []map[string]interface{}{}
	var chainClient *besu.Client
	if h.ChainRegistry != nil {
		chainClient = h.ChainRegistry.Client()
	}
	for name, addr := range besu.ContractNames {
		codeVerified := "UNKNOWN"
		if chainClient != nil {
			code, err := chainClient.GetCode(r.Context(), addr)
			switch {
			case err != nil:
				codeVerified = "UNKNOWN"
			case code == "" || code == "0x" || code == "0x0":
				codeVerified = "false"
			default:
				codeVerified = "true"
			}
		}
		contracts = append(contracts, map[string]interface{}{
			"address":       addr,
			"name":          name,
			"version":       "UNKNOWN", // not hardcoded (CARD-06)
			"deployed_at":   nil,
			"chain_id":      nil,
			"code_verified": codeVerified,
		})
	}
	response.Success(w, r, contracts)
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
