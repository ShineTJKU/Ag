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
	return receipt, nil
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
