package chain

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const defaultGasLimit = 3000000

type Client struct {
	rpcURL     string
	chainID    int64
	privateKey string
	signerAddr string
	httpClient *http.Client
}

type TxReceipt struct {
	Hash        string
	BlockNumber string
	BlockHash   string
	Status      string
	To          string // recipient address (tx.to); used by the CARD-01 finality guard
	Logs        []ReceiptLog // logs emitted by the transaction (CARD-01 "expected event/log exists")
}

// ReceiptLog is a minimal decoded log entry from eth_getTransactionReceipt.
type ReceiptLog struct {
	Address string   `json:"address"`
	Topics  []string `json:"topics"`
}

type rpcRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params"`
	ID      int           `json:"id"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewClient(rpcURL string, chainID int64, privateKeyHex string) (*Client, error) {
	if rpcURL == "" {
		return nil, fmt.Errorf("chain rpc url is empty")
	}
	client := &Client{
		rpcURL:     rpcURL,
		chainID:    chainID,
		privateKey: privateKeyHex,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	if privateKeyHex != "" {
		privKey, err := HexToECDSA(privateKeyHex)
		if err != nil {
			return nil, err
		}
		pubX := privKey.PublicKey.X.Bytes()
		pubY := privKey.PublicKey.Y.Bytes()
		rawPub := make([]byte, 64)
		copy(rawPub[32-len(pubX):], pubX)
		copy(rawPub[64-len(pubY):], pubY)
		hash := Keccak256(rawPub)
		client.signerAddr = "0x" + hex.EncodeToString(hash[12:])
	}
	return client, nil
}

func (c *Client) RecordAudit(ctx context.Context, auditID, subjectID, domain, action, result string) (*TxReceipt, error) {
	data, err := packStringCall(SigRecordAudit, auditID, subjectID, domain, action, result)
	if err != nil {
		return nil, fmt.Errorf("pack recordAudit: %w", err)
	}
	return c.sendContractCall(ctx, AddrAuthorizationAuditRegistry, data)
}

func (c *Client) RecordBatch(ctx context.Context, batchID, merkleRoot, previousBatchRoot, gatewayIDHash, policyHash string, startSeq, endSeq, eventCount uint64, maxRiskLevel string, startTime, endTime uint64, offlineRecovered bool, gatewaySignatureHash string) (*TxReceipt, error) {
	data, err := PackBatchCall(SigRegisterBatch,
		[]string{batchID, merkleRoot, previousBatchRoot, gatewayIDHash, policyHash, maxRiskLevel, gatewaySignatureHash},
		[]uint64{startSeq, endSeq, eventCount, startTime, endTime},
		offlineRecovered)
	if err != nil {
		return nil, fmt.Errorf("pack registerBatch: %w", err)
	}
	addr := ResolveContractAddress("AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY", "GatewayEvidenceAnchorRegistry", AddrGatewayEvidenceAnchorRegistry)
	return c.sendContractCall(ctx, addr, data)
}

func (c *Client) GetTransactionReceipt(ctx context.Context, txHash string) (*TxReceipt, error) {
	result, err := c.call(ctx, "eth_getTransactionReceipt", txHash)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 || string(result) == "null" {
		return nil, nil
	}
	var receiptMap map[string]interface{}
	if err := json.Unmarshal(result, &receiptMap); err != nil {
		return nil, fmt.Errorf("unmarshal receipt: %w", err)
	}
	receipt := &TxReceipt{Hash: txHash}
	if value, ok := receiptMap["blockNumber"].(string); ok {
		receipt.BlockNumber = value
	}
	if value, ok := receiptMap["blockHash"].(string); ok {
		receipt.BlockHash = value
	}
	if value, ok := receiptMap["status"].(string); ok {
		receipt.Status = value
	}
	if value, ok := receiptMap["to"].(string); ok {
		receipt.To = value
	}
	if rawLogs, ok := receiptMap["logs"].([]interface{}); ok {
		for _, raw := range rawLogs {
			if m, ok := raw.(map[string]interface{}); ok {
				log := ReceiptLog{}
				if addr, ok := m["address"].(string); ok {
					log.Address = addr
				}
				if topics, ok := m["topics"].([]interface{}); ok {
					for _, t := range topics {
						if ts, ok := t.(string); ok {
							log.Topics = append(log.Topics, ts)
						}
					}
				}
				receipt.Logs = append(receipt.Logs, log)
			}
		}
	}
	return receipt, nil
}

// GetCode returns the deployed bytecode at the given address via eth_getCode
// ("latest"). Returns "0x" when the address has no code (contract not deployed).
func (c *Client) GetCode(ctx context.Context, address string) (string, error) {
	result, err := c.call(ctx, "eth_getCode", address, "latest")
	if err != nil {
		return "", err
	}
	if len(result) == 0 || string(result) == "null" {
		return "0x", nil
	}
	var code string
	if err := json.Unmarshal(result, &code); err != nil {
		return "", fmt.Errorf("unmarshal eth_getCode: %w", err)
	}
	return code, nil
}

func (c *Client) GetBlockNumber(ctx context.Context) (uint64, error) {
	result, err := c.call(ctx, "eth_blockNumber")
	if err != nil {
		return 0, err
	}
	var raw string
	if err := json.Unmarshal(result, &raw); err != nil {
		return 0, fmt.Errorf("unmarshal blockNumber: %w", err)
	}
	return strconv.ParseUint(trim0x(raw), 16, 64)
}

// callContractView performs a read-only eth_call against `to` with the given
// ABI-encoded `dataHex` (including "0x" prefix). It uses the zero address as
// `from` and targets the "latest" block. Returns the raw result hex string
// (with "0x" prefix) from the RPC node.
//
// This is the read path counterpart to sendContractCall: it does NOT submit a
// transaction, does NOT consume gas, and does NOT require a signer. It is used
// to close the off-chain vs on-chain Merkle root verification loop via
// GatewayEvidenceAnchorRegistry.getBatch / verifyBatchExists.
func (c *Client) callContractView(ctx context.Context, to, dataHex string) (string, error) {
	callObj := map[string]string{
		"to":   to,
		"from": "0x0000000000000000000000000000000000000000",
		"data": dataHex,
	}
	result, err := c.call(ctx, "eth_call", callObj, "latest")
	if err != nil {
		return "", err
	}
	var raw string
	if err := json.Unmarshal(result, &raw); err != nil {
		return "", fmt.Errorf("unmarshal eth_call result: %w", err)
	}
	return raw, nil
}

// GetBatchOnChain calls GatewayEvidenceAnchorRegistry.getBatch(batchId) and
// returns the on-chain anchored merkleRoot and previousBatchRoot. For batches
// that do not exist on chain, the contract returns a default-initialized
// struct with empty strings — callers should treat ("", "", nil) as "not
// anchored".
//
// The contract returns an EvidenceBatch struct (14 fields). Per Solidity ABI
// v2, a struct return is wrapped in an outer offset word (0x20 = 32 bytes)
// pointing to the start of the struct's head+tail encoding. The struct's
// head section is 14 × 32 = 448 bytes; string fields store a 32-byte offset
// pointer (relative to the struct start) in their head slot, with the actual
// length+data in the tail section.
//
// We only decode the two string fields needed for root comparison:
//   - field index 1: merkleRoot (string)
//   - field index 2: previousBatchRoot (string)
func (c *Client) GetBatchOnChain(ctx context.Context, batchID string) (onChainMerkleRoot, onChainPrevRoot string, err error) {
	data, err := packStringCall(SigGetBatch, batchID)
	if err != nil {
		return "", "", fmt.Errorf("pack getBatch: %w", err)
	}
	dataHex := "0x" + hex.EncodeToString(data)
	addr := ResolveContractAddress("AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY", "GatewayEvidenceAnchorRegistry", AddrGatewayEvidenceAnchorRegistry)
	resultHex, err := c.callContractView(ctx, addr, dataHex)
	if err != nil {
		return "", "", fmt.Errorf("eth_call getBatch: %w", err)
	}
	if trim0x(resultHex) == "" {
		// A genuine gateway (valid registry contract) always returns a full
		// EvidenceBatch tuple for getBatch — a NOT-registered batch decodes to a
		// zero-valued struct with empty string fields below (("","")), NOT an empty
		// 0x result. An empty/0x eth_call result therefore means the resolved
		// registry address has NO contract code on the configured chain (registry
		// misconfiguration / wrong CHAIN_RPC_URL). Surface it loudly so the "fake
		// root read-back" cannot silently masquerade as "batch not anchored"
		// (A-AUDIT-2 / GAP-1 root cause: env override pointed at a no-code address).
		return "", "", fmt.Errorf("getBatch returned empty (0x%x): registry address %s has no contract code at configured chain (check AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY and CHAIN_RPC_URL)", resultHex, addr)
	}
	data2, err := hex.DecodeString(trim0x(resultHex))
	if err != nil {
		return "", "", fmt.Errorf("decode getBatch result hex: %w", err)
	}
	// Solidity wraps struct returns in an outer offset word. Verify and skip.
	if len(data2) < 32 {
		return "", "", fmt.Errorf("getBatch result too short for outer offset: %d bytes", len(data2))
	}
	outerOffset := int(new(big.Int).SetBytes(data2[0:32]).Int64())
	if outerOffset != 32 {
		return "", "", fmt.Errorf("getBatch result outer offset expected 32, got %d", outerOffset)
	}
	structData := data2[32:]
	// EvidenceBatch struct has 14 fields → head section is 14 × 32 = 448 bytes.
	const headSize = 14 * 32
	if len(structData) < headSize {
		return "", "", fmt.Errorf("getBatch struct too short for EvidenceBatch tuple: %d bytes", len(structData))
	}
	// Field 1 (merkleRoot) — string, head slot at struct bytes [32:64] holds
	// the byte offset (relative to struct start) to the string's length prefix.
	merkleOffset := int(new(big.Int).SetBytes(structData[32:64]).Int64())
	merkleRoot, err := decodeStringAtOffset(structData, merkleOffset)
	if err != nil {
		return "", "", fmt.Errorf("decode on-chain merkleRoot: %w", err)
	}
	// Field 2 (previousBatchRoot) — string, head slot at struct bytes [64:96].
	prevOffset := int(new(big.Int).SetBytes(structData[64:96]).Int64())
	prevRoot, err := decodeStringAtOffset(structData, prevOffset)
	if err != nil {
		return "", "", fmt.Errorf("decode on-chain previousBatchRoot: %w", err)
	}
	return merkleRoot, prevRoot, nil
}

// VerifyBatchExistsOnChain calls GatewayEvidenceAnchorRegistry.verifyBatchExists(batchId, merkleRoot)
// and returns true only if the batch exists on chain AND its anchored
// merkleRoot matches the provided value.
//
// This is the canonical on-chain root comparison primitive: it lets the
// verifier ask the contract "did you anchor exactly this root for this
// batch?" without decoding the full struct.
func (c *Client) VerifyBatchExistsOnChain(ctx context.Context, batchID, merkleRoot string) (bool, error) {
	data, err := packStringCall(SigVerifyBatchExists, batchID, merkleRoot)
	if err != nil {
		return false, fmt.Errorf("pack verifyBatchExists: %w", err)
	}
	dataHex := "0x" + hex.EncodeToString(data)
	addr := ResolveContractAddress("AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY", "GatewayEvidenceAnchorRegistry", AddrGatewayEvidenceAnchorRegistry)
	resultHex, err := c.callContractView(ctx, addr, dataHex)
	if err != nil {
		return false, fmt.Errorf("eth_call verifyBatchExists: %w", err)
	}
	ok, err := decodeBoolResult(resultHex)
	if err != nil {
		return false, fmt.Errorf("decode verifyBatchExists result: %w", err)
	}
	return ok, nil
}

func (c *Client) sendContractCall(ctx context.Context, to string, data []byte) (*TxReceipt, error) {
	if c.privateKey == "" {
		return nil, fmt.Errorf("anchor signer private key is empty")
	}
	privKey, err := HexToECDSA(c.privateKey)
	if err != nil {
		return nil, err
	}
	nonce, err := c.getTransactionCount(ctx, c.signerAddr)
	if err != nil {
		return nil, err
	}
	toAddr, err := parseAddress(to)
	if err != nil {
		return nil, err
	}
	gasPrice := uint64(7)
	if gasPriceHex, err := c.getGasPrice(ctx); err == nil {
		if parsed, parseErr := strconv.ParseUint(trim0x(gasPriceHex), 16, 64); parseErr == nil && parsed > 0 {
			gasPrice = parsed
		}
	}
	value := big.NewInt(0)
	chainIDBig := big.NewInt(c.chainID)
	unsignedRLP := EncodeUnsignedTxRLP(nonce, gasPrice, defaultGasLimit, toAddr, value, data, chainIDBig)
	hash := Keccak256(unsignedRLP)
	r, s, recID, err := SignEthereum(hash, privKey)
	if err != nil {
		return nil, err
	}
	v := new(big.Int).Mul(chainIDBig, big.NewInt(2))
	v.Add(v, big.NewInt(35))
	v.Add(v, big.NewInt(int64(recID)))
	signedRLP := EncodeSignedTxRLP(nonce, gasPrice, defaultGasLimit, toAddr, value, data, v, r, s)
	txHash, err := c.sendRawTransaction(ctx, "0x"+hex.EncodeToString(signedRLP))
	if err != nil {
		return nil, err
	}
	receipt, err := c.pollReceipt(ctx, txHash, 12)
	if err != nil {
		return &TxReceipt{Hash: txHash}, nil
	}
	if receipt == nil {
		return &TxReceipt{Hash: txHash}, nil
	}
	receipt.Hash = txHash
	return receipt, nil
}

func (c *Client) getTransactionCount(ctx context.Context, address string) (uint64, error) {
	result, err := c.call(ctx, "eth_getTransactionCount", address, "latest")
	if err != nil {
		return 0, err
	}
	var raw string
	if err := json.Unmarshal(result, &raw); err != nil {
		return 0, err
	}
	return strconv.ParseUint(trim0x(raw), 16, 64)
}

func (c *Client) getGasPrice(ctx context.Context) (string, error) {
	result, err := c.call(ctx, "eth_gasPrice")
	if err != nil {
		return "0x0", nil
	}
	var raw string
	if err := json.Unmarshal(result, &raw); err != nil {
		return "0x0", nil
	}
	return raw, nil
}

func (c *Client) sendRawTransaction(ctx context.Context, rawHex string) (string, error) {
	result, err := c.call(ctx, "eth_sendRawTransaction", rawHex)
	if err != nil {
		return "", err
	}
	var txHash string
	if err := json.Unmarshal(result, &txHash); err != nil {
		return "", err
	}
	return txHash, nil
}

func (c *Client) pollReceipt(ctx context.Context, txHash string, retries int) (*TxReceipt, error) {
	for i := 0; i < retries; i++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
		receipt, err := c.GetTransactionReceipt(ctx, txHash)
		if err != nil {
			return nil, err
		}
		if receipt != nil && receipt.BlockNumber != "" {
			return receipt, nil
		}
	}
	return nil, nil
}

func (c *Client) call(ctx context.Context, method string, params ...interface{}) (json.RawMessage, error) {
	body, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		ID:      1,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.rpcURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var rpcResp rpcResponse
	if err := json.Unmarshal(raw, &rpcResp); err != nil {
		return nil, fmt.Errorf("unmarshal rpc response: %w", err)
	}
	if rpcResp.Error != nil {
		return nil, fmt.Errorf("rpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}
	return rpcResp.Result, nil
}

func parseAddress(addr string) ([20]byte, error) {
	var result [20]byte
	b, err := hex.DecodeString(trim0x(addr))
	if err != nil {
		return result, err
	}
	if len(b) != 20 {
		return result, fmt.Errorf("address must be 20 bytes")
	}
	copy(result[:], b)
	return result, nil
}

func trim0x(value string) string {
	return strings.TrimPrefix(strings.TrimPrefix(value, "0x"), "0X")
}
