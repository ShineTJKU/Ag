package handlers

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"aegisdrive/cloud-api-go/internal/infrastructure/besu"
	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
	"aegisdrive/cloud-api-go/internal/infrastructure/outbox"

	"aegisdrive/cloud-api-go/internal/http/response"
)

var startTime = time.Now()

// healthCheckCache holds the cached result of the light /health endpoint.
var (
	healthCacheMu  sync.Mutex
	healthCached   map[string]interface{}
	healthCachedAt time.Time
)

func (h *Handlers) chainNetworkName() string {
	if h.Config == nil {
		return "AegisDrive Besu local chain"
	}
	switch strings.ToLower(strings.TrimSpace(h.Config.ChainMode)) {
	case "qbft", "qbft-final":
		return "AegisDrive Besu QBFT Permissioned Network"
	case "cloudchain", "besu", "local":
		return "AegisDrive Besu CloudChain Local Network"
	default:
		return "AegisDrive Besu " + h.Config.ChainMode
	}
}

// HealthCheck is a light health endpoint that probes MySQL, MinIO, and Besu
// concurrently with independent 2-second timeouts. Results are cached for
// 3 seconds to avoid overwhelming dependencies under high traffic.
// Each degraded dependency is reported individually without blocking the
// overall response.
func (h *Handlers) HealthCheck(w http.ResponseWriter, r *http.Request) {
	// Serve from cache when the last check is fresh (< 3 s).
	healthCacheMu.Lock()
	if time.Since(healthCachedAt) < 3*time.Second && healthCached != nil {
		cached := healthCached
		healthCacheMu.Unlock()
		response.Success(w, r, cached)
		return
	}
	healthCacheMu.Unlock()

	type depEntry struct {
		name string
		data map[string]interface{}
	}

	ch := make(chan depEntry, 3)
	minioBucket := ""
	besuRPCURL := ""
	if h.Config != nil {
		minioBucket = h.Config.MinIOBucket
		besuRPCURL = h.Config.BesuRPCURL
	}

	// ---- MySQL ----
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		start := time.Now()
		d := map[string]interface{}{}
		if h.DB == nil {
			d["status"] = "degraded"
			d["error"] = "database client not configured"
			d["latency_ms"] = time.Since(start).Milliseconds()
		} else if err := h.DB.PingContext(ctx); err != nil {
			d["latency_ms"] = time.Since(start).Milliseconds()
			d["status"] = "degraded"
			d["error"] = err.Error()
		} else {
			d["latency_ms"] = time.Since(start).Milliseconds()
			d["status"] = "healthy"
		}
		ch <- depEntry{"database", d}
	}()

	// ---- MinIO ----
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		start := time.Now()
		d := map[string]interface{}{}
		if h.Storage != nil {
			ok, err := h.Storage.BucketExists(ctx)
			lat := time.Since(start).Milliseconds()
			d["latency_ms"] = lat
			d["bucket"] = minioBucket
			if err != nil || !ok {
				d["status"] = "degraded"
				if err != nil {
					d["error"] = err.Error()
				}
			} else {
				d["status"] = "healthy"
			}
		} else {
			d["status"] = "degraded"
			d["error"] = "storage client not configured"
			d["latency_ms"] = time.Since(start).Milliseconds()
		}
		ch <- depEntry{"storage", d}
	}()

	// ---- Besu ----
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		start := time.Now()
		d := map[string]interface{}{"rpc_url": besuRPCURL}
		if besuRPCURL != "" {
			blockNumber, chainID, err := callBesuRPC(ctx, besuRPCURL)
			lat := time.Since(start).Milliseconds()
			d["latency_ms"] = lat
			if err != nil {
				d["status"] = "degraded"
				d["error"] = err.Error()
			} else {
				d["status"] = "healthy"
				d["chain_id"] = chainID
				d["block_number"] = blockNumber
			}
		} else {
			d["status"] = "degraded"
			d["error"] = "chain RPC not configured"
			d["latency_ms"] = time.Since(start).Milliseconds()
		}
		ch <- depEntry{"chain", d}
	}()

	// Collect results from all probes.
	components := make(map[string]interface{})
	for i := 0; i < 3; i++ {
		e := <-ch
		components[e.name] = e.data
	}

	// Determine overall status.
	overallStatus := "healthy"
	for _, v := range components {
		if m, ok := v.(map[string]interface{}); ok {
			if s, _ := m["status"].(string); s == "degraded" {
				overallStatus = "degraded"
				break
			}
		}
	}

	result := map[string]interface{}{
		"status":        overallStatus,
		"service_name":  "AegisDrive Go Cloud API",
		"project":       "AegisDrive",
		"platform":      "Blockchain-Anchored Vehicle Security Platform",
		"chain_network": h.chainNetworkName(),
		"components":    components,
	}

	// Update cache.
	healthCacheMu.Lock()
	healthCached = result
	healthCachedAt = time.Now()
	healthCacheMu.Unlock()

	response.Success(w, r, result)
}

// SystemHealth returns detailed system health information.
func (h *Handlers) SystemHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	components := make(map[string]interface{})

	// MySQL check.
	dbStart := time.Now()
	err := h.DB.PingContext(ctx)
	dbLatency := time.Since(dbStart).Milliseconds()
	if err != nil {
		components["database"] = map[string]interface{}{
			"status":     "unhealthy",
			"error":      err.Error(),
			"latency_ms": dbLatency,
		}
	} else {
		components["database"] = map[string]interface{}{
			"status":     "healthy",
			"latency_ms": dbLatency,
		}
	}

	// MinIO bucket check.
	if h.Storage != nil {
		storageStart := time.Now()
		ok, err := h.Storage.BucketExists(ctx)
		storageLatency := time.Since(storageStart).Milliseconds()
		if err != nil || !ok {
			components["storage"] = map[string]interface{}{
				"status":     "unhealthy",
				"bucket":     h.Config.MinIOBucket,
				"error":      fmt.Sprintf("%v", err),
				"latency_ms": storageLatency,
			}
		} else {
			components["storage"] = map[string]interface{}{
				"status":     "healthy",
				"bucket":     h.Config.MinIOBucket,
				"latency_ms": storageLatency,
			}
		}
	}

	// Besu RPC check.
	if h.Config.BesuRPCURL != "" {
		chainStart := time.Now()
		blockNumber, chainID, err := callBesuRPC(ctx, h.Config.BesuRPCURL)
		chainLatency := time.Since(chainStart).Milliseconds()
		if err != nil {
			components["chain"] = map[string]interface{}{
				"status":     "unhealthy",
				"rpc_url":    h.Config.BesuRPCURL,
				"error":      err.Error(),
				"latency_ms": chainLatency,
			}
		} else {
			components["chain"] = map[string]interface{}{
				"status":       "healthy",
				"rpc_url":      h.Config.BesuRPCURL,
				"chain_id":     chainID,
				"block_number": blockNumber,
				"latency_ms":   chainLatency,
			}
		}
	}

	// Governance / Contract health check.
	govHealth := buildGovernanceHealth(ctx, h.ChainRegistry, nil)
	components["governance"] = govHealth

	// Migration check.
	var migrationCount int
	err = h.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&migrationCount)
	if err != nil {
		components["migrations"] = map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		}
	} else {
		components["migrations"] = map[string]interface{}{
			"status": "healthy",
			"count":  migrationCount,
		}
	}

	// Determine overall status.
	overallStatus := "healthy"
	for _, v := range components {
		if m, ok := v.(map[string]interface{}); ok {
			if s, _ := m["status"].(string); s == "unhealthy" {
				overallStatus = "degraded"
				break
			}
		}
	}
	// Governance degraded also means overall degraded.
	if govHealth != nil {
		if s, _ := govHealth["status"].(string); s == "degraded" {
			overallStatus = "degraded"
		}
	}

	response.Success(w, r, map[string]interface{}{
		"status":        overallStatus,
		"service_name":  "AegisDrive Go Cloud API",
		"project":       "AegisDrive",
		"platform":      "Blockchain-Anchored Vehicle Security Platform",
		"chain_network": h.chainNetworkName(),
		"go_version":    runtime.Version(),
		"uptime":        time.Since(startTime).String(),
		"components":    components,
	})
}

// DatabaseStatus executes SELECT 1 and returns the result.
func (h *Handlers) DatabaseStatus(w http.ResponseWriter, r *http.Request) {
	var result int
	err := h.DB.QueryRowContext(r.Context(), `SELECT 1`).Scan(&result)
	if err != nil {
		response.Error(w, r, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "database query failed: "+err.Error())
		return
	}
	response.Success(w, r, map[string]interface{}{
		"status": "connected",
		"result": result,
	})
}

// StorageStatus checks MinIO connectivity and returns bucket info.
func (h *Handlers) StorageStatus(w http.ResponseWriter, r *http.Request) {
	exists, err := h.Storage.BucketExists(r.Context())
	if err != nil {
		response.Error(w, r, http.StatusServiceUnavailable, "STORAGE_UNAVAILABLE", "storage check failed: "+err.Error())
		return
	}
	if !exists {
		response.Error(w, r, http.StatusServiceUnavailable, "STORAGE_UNAVAILABLE", "bucket does not exist: "+h.Config.MinIOBucket)
		return
	}
	response.Success(w, r, map[string]interface{}{
		"status": "connected",
		"bucket": h.Config.MinIOBucket,
		"exists": exists,
	})
}

// ChainStatus checks Besu RPC connectivity and returns chain info.
func (h *Handlers) ChainStatus(w http.ResponseWriter, r *http.Request) {
	blockNumber, chainID, err := callBesuRPC(r.Context(), h.Config.BesuRPCURL)
	if err != nil {
		response.Error(w, r, http.StatusServiceUnavailable, "CHAIN_UNAVAILABLE", "chain RPC call failed: "+err.Error())
		return
	}

	response.Success(w, r, map[string]interface{}{
		"status":       "connected",
		"chain_mode":   h.Config.ChainMode,
		"chain_id":     chainID,
		"rpc_url":      h.Config.BesuRPCURL,
		"block_number": blockNumber,
	})
}

// ethBlockNumberRequest is a standard JSON-RPC request body.
type ethBlockNumberRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	ID      int           `json:"id"`
}

// ethBlockNumberResponse wraps the JSON-RPC response.
type ethBlockNumberResponse struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      int            `json:"id"`
	Result  string         `json:"result"`
	Error   *jsonRPCCError `json:"error,omitempty"`
}

type jsonRPCCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// callBesuRPC sends eth_blockNumber and net_version JSON-RPC calls to the
// configured Besu endpoint, returning the latest block number and chain ID.
func callBesuRPC(ctx context.Context, rpcURL string) (blockNumber string, chainID string, err error) {
	// eth_blockNumber
	reqBody := ethBlockNumberRequest{
		JSONRPC: "2.0",
		Method:  "eth_blockNumber",
		Params:  []interface{}{},
		ID:      1,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", "", fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, rpcURL, bytes.NewReader(payload))
	if err != nil {
		return "", "", fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return "", "", fmt.Errorf("rpc call: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("read response: %w", err)
	}

	var rpcResp ethBlockNumberResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return "", "", fmt.Errorf("unmarshal response: %w", err)
	}
	if rpcResp.Error != nil {
		return "", "", fmt.Errorf("rpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	blockNumber = rpcResp.Result

	// net_version
	reqBody2 := ethBlockNumberRequest{
		JSONRPC: "2.0",
		Method:  "net_version",
		Params:  []interface{}{},
		ID:      2,
	}
	payload2, _ := json.Marshal(reqBody2)
	httpReq2, _ := http.NewRequestWithContext(ctx, http.MethodPost, rpcURL, bytes.NewReader(payload2))
	httpReq2.Header.Set("Content-Type", "application/json")

	resp2, err := http.DefaultClient.Do(httpReq2)
	if err != nil {
		// net_version is best-effort; fall back to configured chain ID.
		return blockNumber, "", nil
	}
	defer resp2.Body.Close()

	body2, _ := io.ReadAll(resp2.Body)
	var rpcResp2 ethBlockNumberResponse
	if err := json.Unmarshal(body2, &rpcResp2); err == nil && rpcResp2.Error == nil {
		chainID = rpcResp2.Result
	}

	return blockNumber, chainID, nil
}

// ---------------------------------------------------------------------------
// Besu raw transaction helpers
// ---------------------------------------------------------------------------

// sendRawTxRequest is a JSON-RPC request for eth_sendRawTransaction.
type sendRawTxRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	ID      int           `json:"id"`
}

// sendRawTxResponse wraps the eth_sendRawTransaction response.
type sendRawTxResponse struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      int            `json:"id"`
	Result  string         `json:"result"`
	Error   *jsonRPCCError `json:"error,omitempty"`
}

// getTxCountResponse wraps the eth_getTransactionCount response.
type getTxCountResponse struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      int            `json:"id"`
	Result  string         `json:"result"`
	Error   *jsonRPCCError `json:"error,omitempty"`
}

type txReceiptInfo struct {
	BlockNumber string
	BlockHash   string
	Status      string
}

// parseTargetContractAddress validates a caller-supplied hex contract address
// and returns it as a 20-byte array. BACKEND-BUGFIX-WAVE-A A03 (EV-02): a
// missing, malformed, or all-zero address is an ERROR — the caller must fail
// closed instead of sending a bare transfer to 0x000...0.
func parseTargetContractAddress(addrHex string) ([20]byte, error) {
	var zero [20]byte
	raw := strings.TrimPrefix(strings.TrimSpace(addrHex), "0x")
	if raw == "" {
		return zero, fmt.Errorf("anchor contract address is missing (zero/missing contract -> BLOCKED)")
	}
	b, err := hex.DecodeString(raw)
	if err != nil || len(b) != 20 {
		return zero, fmt.Errorf("anchor contract address is not a valid 20-byte hex address: %q", addrHex)
	}
	var out [20]byte
	copy(out[:], b)
	if out == zero {
		return zero, fmt.Errorf("anchor contract address is zero (zero/missing contract -> BLOCKED)")
	}
	return out, nil
}

// sendBesuRawTransaction signs and sends a raw transaction to Besu.
// It returns the transaction hash and mined receipt fields when a receipt is available.
//
// BACKEND-BUGFIX-WAVE-A A03 (EV-02): the destination address is now a required
// parameter. Previously the local toAddr was never assigned, so every "anchor"
// was a bare value transfer to 0x000...0. A missing/zero destination FAILS
// CLOSED before any transaction is built or sent — the caller must resolve a
// real registry contract address. (This closes the zero-address hole only; it
// does NOT redefine ANCHORED finality — that stays protocol-owned, CR-010.)
// BINDING CARD-01: `to` MUST be the configured contract address (never zero).
func sendBesuRawTransaction(
	ctx context.Context,
	rpcURL string,
	privateKeyHex string,
	chainID int64,
	dataHex string,
	toAddrHex string,
) (txHash string, blockNumber string, blockHash string, receiptStatus string, err error) {
	// 0. Fail-closed destination resolution: parse the caller-provided target
	// contract address; refuse to build a transaction to a missing/zero address.
	toAddr, err := parseTargetContractAddress(toAddrHex)
	if err != nil {
		return "", "", "", "", err
	}

	// 1. Parse private key.
	privKey, err := appcrypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return "", "", "", "", fmt.Errorf("parse private key: %w", err)
	}

	// 2. Derive signer address from private key.
	pubX := privKey.PublicKey.X.Bytes()
	pubY := privKey.PublicKey.Y.Bytes()
	rawPub := make([]byte, 64)
	copy(rawPub[32-len(pubX):], pubX)
	copy(rawPub[64-len(pubY):], pubY)
	addrHash := appcrypto.Keccak256(rawPub)
	signerAddr := "0x" + hex.EncodeToString(addrHash[12:])

	// 3. Get nonce via eth_getTransactionCount.
	nonce, err := getTransactionCount(ctx, rpcURL, signerAddr)
	if err != nil {
		return "", "", "", "", fmt.Errorf("get nonce: %w", err)
	}

	// 4. Decode evidence hash from hex to bytes for tx data.
	if len(dataHex) > 2 && dataHex[:2] == "0x" {
		dataHex = dataHex[2:]
	}
	if len(dataHex)%2 != 0 {
		dataHex = "0" + dataHex
	}
	data, err := hex.DecodeString(dataHex)
	if err != nil {
		return "", "", "", "", fmt.Errorf("decode data hex: %w", err)
	}

	// 5. Build unsigned transaction.
	// Use eth_gasPrice because local QBFT profiles may configure a non-zero
	// minimum gas price even when the demo chain has no economic fee model.
	gasPrice := uint64(7)
	if client, clientErr := besu.NewClient(rpcURL, chainID, privateKeyHex); clientErr == nil {
		if gasPriceHex, gasErr := client.GetGasPrice(ctx); gasErr == nil {
			if parsed, parseErr := strconv.ParseUint(strings.TrimPrefix(gasPriceHex, "0x"), 16, 64); parseErr == nil && parsed > 0 {
				gasPrice = parsed
			}
		}
	}
	gasLimit := uint64(30000)
	value := big.NewInt(0)

	chainIDBig := big.NewInt(chainID)

	// 6. RLP encode unsigned tx (EIP-155: 9 fields) and keccak256 hash for signing.
	unsignedRLP := appcrypto.EncodeUnsignedTxRLP(nonce, gasPrice, gasLimit, toAddr, value, data, chainIDBig)
	hash := appcrypto.Keccak256(unsignedRLP)

	// 7. Sign the hash (EIP-155 style).
	r, s, recID, err := appcrypto.SignEthereum(hash, privKey)
	if err != nil {
		return "", "", "", "", fmt.Errorf("sign transaction: %w", err)
	}

	// 8. Compute v = chainID*2 + 35 + recID (EIP-155).
	v := new(big.Int).Mul(chainIDBig, big.NewInt(2))
	v.Add(v, big.NewInt(35))
	v.Add(v, big.NewInt(int64(recID)))

	// 9. RLP encode the signed transaction.
	signedRLP := appcrypto.EncodeSignedTxRLP(nonce, gasPrice, gasLimit, toAddr, value, data, v, r, s)

	// 10. Send via eth_sendRawTransaction.
	rawHex := "0x" + hex.EncodeToString(signedRLP)
	txHash, err = sendRawTransaction(ctx, rpcURL, rawHex)
	if err != nil {
		return "", "", "", "", fmt.Errorf("send raw tx: %w", err)
	}

	// 11. Quick poll for receipt (short, to avoid HTTP timeout).
	receipt, err := pollForReceipt(ctx, rpcURL, txHash, 12)
	if err != nil || receipt.BlockNumber == "" {
		// Non-fatal: just return txHash without a mined receipt.
		return txHash, "", "", "", nil
	}

	return txHash, receipt.BlockNumber, receipt.BlockHash, receipt.Status, nil
}

// getTransactionCount calls eth_getTransactionCount JSON-RPC.
func getTransactionCount(ctx context.Context, rpcURL, address string) (uint64, error) {
	reqBody := sendRawTxRequest{
		JSONRPC: "2.0",
		Method:  "eth_getTransactionCount",
		Params:  []interface{}{address, "latest"},
		ID:      1,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return 0, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, rpcURL, bytes.NewReader(payload))
	if err != nil {
		return 0, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return 0, fmt.Errorf("rpc call: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("read response: %w", err)
	}

	var rpcResp getTxCountResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return 0, fmt.Errorf("unmarshal response: %w", err)
	}
	if rpcResp.Error != nil {
		return 0, fmt.Errorf("rpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	// Parse hex result (0x... format).
	hexStr := rpcResp.Result
	if len(hexStr) > 2 && hexStr[:2] == "0x" {
		hexStr = hexStr[2:]
	}
	nonce, err := strconv.ParseUint(hexStr, 16, 64)
	if err != nil {
		return 0, fmt.Errorf("parse nonce: %w", err)
	}
	return nonce, nil
}

// getTransactionReceipt calls eth_getTransactionReceipt and returns mined receipt fields.
func getTransactionReceipt(ctx context.Context, rpcURL, txHash string) (txReceiptInfo, error) {
	reqBody := sendRawTxRequest{
		JSONRPC: "2.0",
		Method:  "eth_getTransactionReceipt",
		Params:  []interface{}{txHash},
		ID:      1,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return txReceiptInfo{}, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, rpcURL, bytes.NewReader(payload))
	if err != nil {
		return txReceiptInfo{}, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return txReceiptInfo{}, fmt.Errorf("rpc call: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return txReceiptInfo{}, fmt.Errorf("read response: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return txReceiptInfo{}, fmt.Errorf("unmarshal response: %w", err)
	}
	if errObj, ok := result["error"]; ok && errObj != nil {
		return txReceiptInfo{}, fmt.Errorf("rpc error: %v", errObj)
	}

	// Parse mined receipt fields. A null result means the transaction is still pending.
	if receipt, ok := result["result"].(map[string]interface{}); ok && receipt != nil {
		info := txReceiptInfo{}
		if bn, ok := receipt["blockNumber"].(string); ok && bn != "" {
			info.BlockNumber = bn
		}
		if bh, ok := receipt["blockHash"].(string); ok && bh != "" {
			info.BlockHash = bh
		}
		if status, ok := receipt["status"].(string); ok && status != "" {
			info.Status = status
		}
		return info, nil
	}

	return txReceiptInfo{}, nil
}

// pollForReceipt polls eth_getTransactionReceipt until the transaction is mined.
func pollForReceipt(ctx context.Context, rpcURL, txHash string, maxRetries int) (txReceiptInfo, error) {
	for i := 0; i < maxRetries; i++ {
		select {
		case <-ctx.Done():
			return txReceiptInfo{}, ctx.Err()
		case <-time.After(2 * time.Second):
		}

		receipt, err := getTransactionReceipt(ctx, rpcURL, txHash)
		if err != nil {
			return txReceiptInfo{}, err
		}
		if receipt.BlockNumber != "" {
			return receipt, nil
		}
	}
	return txReceiptInfo{}, nil
}

// parseInt64FromHex parses a hex string (with optional "0x" prefix) to int64.
func parseInt64FromHex(s string) (int64, error) {
	if len(s) > 2 && s[:2] == "0x" {
		s = s[2:]
	}
	return strconv.ParseInt(s, 16, 64)
}

// sendRawTransaction calls eth_sendRawTransaction JSON-RPC.
func sendRawTransaction(ctx context.Context, rpcURL, rawHex string) (string, error) {
	reqBody := sendRawTxRequest{
		JSONRPC: "2.0",
		Method:  "eth_sendRawTransaction",
		Params:  []interface{}{rawHex},
		ID:      1,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, rpcURL, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("rpc call: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	var rpcResp sendRawTxResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return "", fmt.Errorf("unmarshal response: %w", err)
	}
	if rpcResp.Error != nil {
		return "", fmt.Errorf("rpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	return rpcResp.Result, nil
}

// SystemTopology returns a summary of the system topology.
func (h *Handlers) SystemTopology(w http.ResponseWriter, r *http.Request) {
	var vehicleCount int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM vehicles`).Scan(&vehicleCount)

	var gatewayCount int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM gateways`).Scan(&gatewayCount)

	var releaseCount int
	h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM firmware_releases`).Scan(&releaseCount)

	response.Success(w, r, map[string]interface{}{
		"vehicles": map[string]interface{}{
			"total": vehicleCount,
		},
		"gateways": map[string]interface{}{
			"total": gatewayCount,
		},
		"releases": map[string]interface{}{
			"total": releaseCount,
		},
		"storage": map[string]interface{}{
			"backend": "minio",
			"bucket":  h.Config.MinIOBucket,
		},
		"chain": map[string]interface{}{
			"mode": h.Config.ChainMode,
		},
	})
}

// ---------------------------------------------------------------------------
// Governance health
// ---------------------------------------------------------------------------

// GovernanceHealth returns a dedicated governance health endpoint.
func GovernanceHealth(chainRegistry *besu.Registry, outboxWorker *outbox.Worker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		govHealth := buildGovernanceHealth(r.Context(), chainRegistry, outboxWorker)
		response.Success(w, r, govHealth)
	}
}

func buildGovernanceHealth(ctx context.Context, chainRegistry *besu.Registry, outboxWorker *outbox.Worker) map[string]interface{} {
	result := map[string]interface{}{
		"status": "healthy",
	}

	if chainRegistry == nil {
		result["status"] = "degraded"
		result["chain_rpc"] = "unavailable"
		result["contracts"] = "missing"
		result["missing_contracts"] = len(besu.ContractNames)
		result["last_error"] = "CHAIN_REGISTRY_NOT_CONFIGURED"
		if outboxWorker == nil {
			result["outbox_worker"] = "not_running"
		} else {
			result["outbox_worker"] = "running"
		}
		return result
	}

	type govCheckResult struct {
		name string
		data map[string]interface{}
	}

	ch := make(chan govCheckResult, 3)

	// ---- Besu RPC check (independent 2 s timeout) ----
	go func() {
		rpcCtx, rpcCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer rpcCancel()

		d := map[string]interface{}{}
		client := chainRegistry.Client()
		start := time.Now()
		if client != nil {
			_, err := client.GetBlockNumber(rpcCtx)
			lat := time.Since(start).Milliseconds()
			d["latency_ms"] = lat
			if err != nil {
				d["status"] = "degraded"
				d["error"] = fmt.Sprintf("CHAIN_UNAVAILABLE: %v", err)
			} else {
				d["status"] = "healthy"
			}
		} else {
			d["status"] = "degraded"
			d["error"] = "CHAIN_UNAVAILABLE: no chain client"
			d["latency_ms"] = time.Since(start).Milliseconds()
		}
		ch <- govCheckResult{"chain_rpc", d}
	}()

	// ---- Contract verification / receipt check (independent 2 s timeout) ----
	go func() {
		ctCtx, ctCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer ctCancel()

		d := map[string]interface{}{}
		start := time.Now()
		contractResults := chainRegistry.VerifyContracts(ctCtx)
		lat := time.Since(start).Milliseconds()
		d["latency_ms"] = lat

		missingContracts := []string{}
		for name, ok := range contractResults {
			if !ok {
				missingContracts = append(missingContracts, name)
			}
		}

		if len(missingContracts) > 0 {
			d["status"] = "degraded"
			d["missing_contracts"] = len(missingContracts)
			d["missing_contract_list"] = missingContracts
		} else {
			d["status"] = "healthy"
			d["missing_contracts"] = 0
		}
		ch <- govCheckResult{"contracts", d}
	}()

	// ---- Outbox worker status (instant check, reported via goroutine for parity) ----
	go func() {
		d := map[string]interface{}{}
		start := time.Now()

		if outboxWorker != nil {
			d["worker"] = "running"
		} else {
			d["worker"] = "not_running"
		}
		d["latency_ms"] = time.Since(start).Milliseconds()
		d["status"] = "healthy"

		ch <- govCheckResult{"outbox", d}
	}()

	// Collect results.
	for i := 0; i < 3; i++ {
		r := <-ch
		switch r.name {
		case "chain_rpc":
			result["chain_rpc"] = r.data["status"]
			result["chain_rpc_latency_ms"] = r.data["latency_ms"]
			if s, _ := r.data["status"].(string); s == "degraded" {
				result["status"] = "degraded"
				if errMsg, ok := r.data["error"].(string); ok {
					result["last_error"] = errMsg
				}
			}
		case "contracts":
			if s, _ := r.data["status"].(string); s == "degraded" {
				result["status"] = "degraded"
				result["contracts"] = "missing"
				result["missing_contracts"] = r.data["missing_contracts"]
				result["missing_contract_list"] = r.data["missing_contract_list"]
				if result["last_error"] == nil {
					result["last_error"] = fmt.Sprintf("CHAIN_CONTRACT_UNAVAILABLE: %d contracts missing",
						r.data["missing_contracts"])
				}
			} else {
				result["contracts"] = "deployed"
				result["missing_contracts"] = 0
			}
			result["contracts_latency_ms"] = r.data["latency_ms"]
		case "outbox":
			result["outbox_worker"] = r.data["worker"]
			result["outbox_latency_ms"] = r.data["latency_ms"]
		}
	}

	// Role check status (in-memory, instantaneous).
	if chainRegistry.RoleCheckFailed() {
		result["status"] = "degraded"
		result["role_check"] = "failed"
		result["role_check_errors"] = chainRegistry.GetRoleCheckErrors()
		if result["last_error"] == nil {
			result["last_error"] = fmt.Sprintf("ROLE_CHECK_FAILED: %d role errors", len(chainRegistry.GetRoleCheckErrors()))
		}
	} else {
		result["role_check"] = "ok"
	}

	return result
}
