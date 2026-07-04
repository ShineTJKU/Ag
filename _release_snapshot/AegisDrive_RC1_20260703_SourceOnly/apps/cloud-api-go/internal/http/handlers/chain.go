package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"aegisdrive/cloud-api-go/internal/http/response"
	"aegisdrive/cloud-api-go/internal/infrastructure/besu"

	"github.com/go-chi/chi/v5"
)

func (h *Handlers) GetChainContracts(w http.ResponseWriter, r *http.Request) {
	// Return real deployed contract addresses from besu.ContractNames
	contracts := []map[string]interface{}{}
	for name, addr := range besu.ContractNames {
		contracts = append(contracts, map[string]interface{}{
			"address":      addr,
			"name":         name,
			"version":      "1.0.0",
			"deployed_at":  "2026-06-23T00:00:00Z",
			"chain_id":     20261209,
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
	// Reuse the Besu peers handler logic
	if h.ChainRegistry == nil {
		response.Success(w, r, []map[string]interface{}{})
		return
	}
	client := h.ChainRegistry.Client()
	peerCountHex, err := client.GetPeerCount(r.Context())
	if err != nil {
		slog.Warn("chain: peer count failed", "error", err)
	}

	peerCount := hexToInt(peerCountHex)
	peers := []map[string]interface{}{}
	for i := int64(0); i < peerCount; i++ {
		peers = append(peers, map[string]interface{}{
			"id":     "peer-" + strconv.FormatInt(i+1, 10),
			"status": "connected",
		})
	}

	response.Success(w, r, map[string]interface{}{
		"peer_count": peerCount,
		"peers":      peers,
		"connected":  true,
	})
}

func (h *Handlers) GetChainMetricsSummary(w http.ResponseWriter, r *http.Request) {
	// Reuse the Besu metrics handler logic
	h.GetBesuMetricsSummary(w, r)
}
