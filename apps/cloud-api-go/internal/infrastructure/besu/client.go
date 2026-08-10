package besu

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
	"time"

	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// DefaultGasLimit for contract write transactions. The Besu free-gas network
// still requires gasLimit to be set high enough for the EVM execution.
const DefaultGasLimit = 500000

// Client is a Besu JSON-RPC client that supports contract reads (eth_call)
// and contract writes (signed raw transactions to contract addresses).
type Client struct {
	rpcURL      string
	chainID     int64
	privateKey  string // hex, no 0x prefix
	signerAddr  string // 0x-prefixed address derived from privateKey
	httpClient  *http.Client
}

// NewClient creates a new Besu JSON-RPC client.
// privateKeyHex: hex-encoded ECDSA private key (no 0x prefix).
// chainID: the Besu chain ID (e.g. 20261209).
func NewClient(rpcURL string, chainID int64, privateKeyHex string) (*Client, error) {
	if rpcURL == "" {
		return nil, fmt.Errorf("besu rpc url is empty")
	}

	c := &Client{
		rpcURL:     rpcURL,
		chainID:    chainID,
		privateKey: privateKeyHex,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}

	// Derive signer address if private key is provided.
	if privateKeyHex != "" {
		privKey, err := appcrypto.HexToECDSA(privateKeyHex)
		if err != nil {
			return nil, fmt.Errorf("parse signer private key: %w", err)
		}
		pubX := privKey.PublicKey.X.Bytes()
		pubY := privKey.PublicKey.Y.Bytes()
		rawPub := make([]byte, 64)
		copy(rawPub[32-len(pubX):], pubX)
		copy(rawPub[64-len(pubY):], pubY)
		addrHash := appcrypto.Keccak256(rawPub)
		c.signerAddr = "0x" + hex.EncodeToString(addrHash[12:])
	}

	return c, nil
}

// SignerAddress returns the Ethereum address derived from the configured private key.
func (c *Client) SignerAddress() string {
	return c.signerAddr
}

// ChainID returns the configured chain ID.
func (c *Client) ChainID() int64 {
	return c.chainID
}

// ---------------------------------------------------------------------------
// JSON-RPC plumbing
// ---------------------------------------------------------------------------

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

func (c *Client) call(ctx context.Context, method string, params ...interface{}) (json.RawMessage, error) {
	reqBody := rpcRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		ID:      1,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.rpcURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("rpc call: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var rpcResp rpcResponse
	if err := json.Unmarshal(body, &rpcResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w (body: %s)", err, string(body))
	}
	if rpcResp.Error != nil {
		return nil, fmt.Errorf("rpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	return rpcResp.Result, nil
}

// ---------------------------------------------------------------------------
// Chain reads
// ---------------------------------------------------------------------------

// GetBlockNumber returns the latest block number as a hex string (0x...).
func (c *Client) GetBlockNumber(ctx context.Context) (string, error) {
	result, err := c.call(ctx, "eth_blockNumber")
	if err != nil {
		return "", err
	}
	var blockNum string
	if err := json.Unmarshal(result, &blockNum); err != nil {
		return "", fmt.Errorf("unmarshal block number: %w", err)
	}
	return blockNum, nil
}

// SyncingInfo reports eth_syncing. An empty/absent result means the node is
// fully synced (not downloading).
func (c *Client) GetSyncing(ctx context.Context) (bool, error) {
	result, err := c.call(ctx, "eth_syncing")
	if err != nil {
		return false, err
	}
	// "false" (bare boolean) => not syncing.
	if string(result) == "false" {
		return false, nil
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(result, &obj); err == nil {
		return true, nil
	}
	return false, nil
}

// WaitForNodeSync blocks until the node reports not-syncing (or timeout), so a
// beacon/histogram-syncing QBFT node will accept new transactions. QBFT Besu
// disables the transaction pool while the node is behind on sync, surfacing
// -32002 (Transaction pool not enabled).
func (c *Client) WaitForNodeSync(ctx context.Context, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		syncing, err := c.GetSyncing(ctx)
		if err == nil && !syncing {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("besu: node still syncing after %s", timeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
}

// GetNetVersion returns the network ID.
func (c *Client) GetNetVersion(ctx context.Context) (string, error) {
	result, err := c.call(ctx, "net_version")
	if err != nil {
		return "", err
	}
	var netID string
	if err := json.Unmarshal(result, &netID); err != nil {
		return "", fmt.Errorf("unmarshal net version: %w", err)
	}
	return netID, nil
}

// EthCall performs a read-only contract call (eth_call).
// to: contract address (0x-prefixed).
// data: ABI-encoded calldata (0x-prefixed hex).
// Returns the result as a hex string (0x-prefixed).
func (c *Client) EthCall(ctx context.Context, to, data string) (string, error) {
	callObj := map[string]string{
		"to":   to,
		"data": data,
	}
	result, err := c.call(ctx, "eth_call", callObj, "latest")
	if err != nil {
		return "", err
	}
	var resultStr string
	if err := json.Unmarshal(result, &resultStr); err != nil {
		return "", fmt.Errorf("unmarshal eth_call result: %w", err)
	}
	return resultStr, nil
}

// HasRole checks if an address has a specific role on a contract.
// contractAddr: the contract address.
// roleHash: keccak256 of the role name (32 bytes, hex or raw).
// account: the address to check (0x-prefixed).
func (c *Client) HasRole(ctx context.Context, contractAddr string, roleHash []byte, account string) (bool, error) {
	// hasRole(bytes32,address) selector
	selector := FunctionSelector("hasRole(bytes32,address)")

	// Encode bytes32 role
	roleWord := make([]byte, 32)
	copy(roleWord, roleHash)

	// Encode address
	addrWord, err := encodeAddress(account)
	if err != nil {
		return false, fmt.Errorf("encode address: %w", err)
	}

	calldata := "0x" + hex.EncodeToString(append(selector, append(roleWord, addrWord...)...))

	result, err := c.EthCall(ctx, contractAddr, calldata)
	if err != nil {
		return false, fmt.Errorf("eth_call hasRole: %w (calldata=%s)", err, calldata)
	}

	return DecodeBool(result, 0)
}

// ---------------------------------------------------------------------------
// Chain writes (signed raw transactions to contract addresses)
// ---------------------------------------------------------------------------

// TxReceipt holds the mined transaction receipt fields.
type TxReceipt struct {
	Hash         string
	BlockNumber  string
	BlockHash    string
	Status       string // "0x1" = success, "0x0" = revert
	GasUsed      string
	From         string
	To           string
	ContractAddr string // only for contract creation
}

// SendContractCall signs and sends a transaction that calls a contract method.
// to: contract address (0x-prefixed).
// data: ABI-encoded calldata (raw bytes, will be hex-encoded).
// gasLimit: gas limit for the transaction (use DefaultGasLimit if unsure).
// Returns the transaction hash and mined receipt (if available within the polling window).
func (c *Client) SendContractCall(ctx context.Context, to string, data []byte, gasLimit uint64) (*TxReceipt, error) {
	if c.privateKey == "" {
		return nil, fmt.Errorf("no signer private key configured")
	}

	// Parse private key.
	privKey, err := appcrypto.HexToECDSA(c.privateKey)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}

	// Get nonce.
	nonce, err := c.getTransactionCount(ctx, c.signerAddr)
	if err != nil {
		return nil, fmt.Errorf("get nonce: %w", err)
	}

	// Parse destination address.
	toAddr, err := parseAddress(to)
	if err != nil {
		return nil, fmt.Errorf("parse contract address: %w", err)
	}

	// Build and sign transaction (EIP-155).
	gasPriceHex, _ := c.GetGasPrice(ctx)
	gasPrice, err := strconv.ParseUint(trim0x(gasPriceHex), 16, 64)
	if err != nil || gasPrice == 0 {
		gasPrice = 7 // fallback to minimum wei for QBFT
	}
	if gasLimit == 0 {
		gasLimit = DefaultGasLimit
	}
	value := big.NewInt(0)
	chainIDBig := big.NewInt(c.chainID)

	unsignedRLP := appcrypto.EncodeUnsignedTxRLP(nonce, gasPrice, gasLimit, toAddr, value, data, chainIDBig)
	hash := appcrypto.Keccak256(unsignedRLP)

	r, s, recID, err := appcrypto.SignEthereum(hash, privKey)
	if err != nil {
		return nil, fmt.Errorf("sign transaction: %w", err)
	}

	v := new(big.Int).Mul(chainIDBig, big.NewInt(2))
	v.Add(v, big.NewInt(35))
	v.Add(v, big.NewInt(int64(recID)))

	signedRLP := appcrypto.EncodeSignedTxRLP(nonce, gasPrice, gasLimit, toAddr, value, data, v, r, s)
	rawHex := "0x" + hex.EncodeToString(signedRLP)

	// Send.
	txHash, err := c.sendRawTransaction(ctx, rawHex)
	if err != nil {
		return nil, fmt.Errorf("send raw tx: %w", err)
	}

	// Poll for receipt (up to 24 seconds).
	receipt, err := c.pollReceipt(ctx, txHash, 12)
	if err != nil {
		// Return hash without receipt if polling fails.
		return &TxReceipt{Hash: txHash}, nil
	}
	if receipt == nil {
		return &TxReceipt{Hash: txHash}, nil
	}

	receipt.Hash = txHash
	return receipt, nil
}

// GrantRole calls AccessControl.grantRole(bytes32,address) on a contract.
func (c *Client) GrantRole(ctx context.Context, contractAddr string, roleHash []byte, account string) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeBytes32, Value: roleHash},
		{Type: TypeAddress, Value: account},
	}
	data, err := PackCall("grantRole(bytes32,address)", args...)
	if err != nil {
		return nil, fmt.Errorf("encode grantRole: %w", err)
	}
	return c.SendContractCall(ctx, contractAddr, data, DefaultGasLimit)
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

func (c *Client) getTransactionCount(ctx context.Context, address string) (uint64, error) {
	result, err := c.call(ctx, "eth_getTransactionCount", address, "latest")
	if err != nil {
		return 0, err
	}
	var hexStr string
	if err := json.Unmarshal(result, &hexStr); err != nil {
		return 0, fmt.Errorf("unmarshal nonce: %w", err)
	}
	hexStr = trim0x(hexStr)
	nonce, err := strconv.ParseUint(hexStr, 16, 64)
	if err != nil {
		return 0, fmt.Errorf("parse nonce hex: %w", err)
	}
	return nonce, nil
}

func (c *Client) sendRawTransaction(ctx context.Context, rawHex string) (string, error) {
	result, err := c.call(ctx, "eth_sendRawTransaction", rawHex)
	if err != nil {
		return "", err
	}
	var txHash string
	if err := json.Unmarshal(result, &txHash); err != nil {
		return "", fmt.Errorf("unmarshal tx hash: %w", err)
	}
	return txHash, nil
}

// GetTransactionReceipt calls eth_getTransactionReceipt and returns mined receipt fields.
func (c *Client) GetTransactionReceipt(ctx context.Context, txHash string) (*TxReceipt, error) {
	result, err := c.call(ctx, "eth_getTransactionReceipt", txHash)
	if err != nil {
		return nil, err
	}

	// Result can be null if tx is still pending.
	if len(result) == 0 || string(result) == "null" {
		return nil, nil
	}

	var receiptMap map[string]interface{}
	if err := json.Unmarshal(result, &receiptMap); err != nil {
		return nil, fmt.Errorf("unmarshal receipt: %w", err)
	}

	receipt := &TxReceipt{}
	if v, ok := receiptMap["blockNumber"].(string); ok {
		receipt.BlockNumber = v
	}
	if v, ok := receiptMap["blockHash"].(string); ok {
		receipt.BlockHash = v
	}
	if v, ok := receiptMap["status"].(string); ok {
		receipt.Status = v
	}
	if v, ok := receiptMap["gasUsed"].(string); ok {
		receipt.GasUsed = v
	}
	if v, ok := receiptMap["from"].(string); ok {
		receipt.From = v
	}
	if v, ok := receiptMap["to"].(string); ok {
		receipt.To = v
	}
	if v, ok := receiptMap["contractAddress"].(string); ok {
		receipt.ContractAddr = v
	}

	return receipt, nil
}

func (c *Client) pollReceipt(ctx context.Context, txHash string, maxRetries int) (*TxReceipt, error) {
	for i := 0; i < maxRetries; i++ {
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

// parseAddress converts a hex address string to a 20-byte array.
func parseAddress(addr string) ([20]byte, error) {
	var result [20]byte
	addr = trim0x(addr)
	b, err := hex.DecodeString(addr)
	if err != nil {
		return result, fmt.Errorf("invalid address hex: %w", err)
	}
	if len(b) != 20 {
		return result, fmt.Errorf("address must be 20 bytes, got %d", len(b))
	}
	copy(result[:], b)
	return result, nil
}

// ---------------------------------------------------------------------------
// Extended chain reads (for besu.go / chain.go handlers)
// ---------------------------------------------------------------------------

// GetClientVersion calls web3_clientVersion.
func (c *Client) GetClientVersion(ctx context.Context) (string, error) {
	result, err := c.call(ctx, "web3_clientVersion")
	if err != nil {
		return "", err
	}
	var version string
	if err := json.Unmarshal(result, &version); err != nil {
		return "", fmt.Errorf("unmarshal client version: %w", err)
	}
	return version, nil
}

// GetEthChainID calls eth_chainId.
func (c *Client) GetEthChainID(ctx context.Context) (string, error) {
	result, err := c.call(ctx, "eth_chainId")
	if err != nil {
		return "", err
	}
	var chainID string
	if err := json.Unmarshal(result, &chainID); err != nil {
		return "", fmt.Errorf("unmarshal chainId: %w", err)
	}
	return chainID, nil
}

// GetGasPrice calls eth_gasPrice.
func (c *Client) GetGasPrice(ctx context.Context) (string, error) {
	result, err := c.call(ctx, "eth_gasPrice")
	if err != nil {
		return "0x0", nil // free-gas network, default to 0
	}
	var gasPrice string
	if err := json.Unmarshal(result, &gasPrice); err != nil {
		return "0x0", nil
	}
	return gasPrice, nil
}

// BlockInfo holds decoded block fields.
type BlockInfo struct {
	Number       string
	Hash         string
	ParentHash   string
	Timestamp    string // hex
	GasUsed      string // hex
	GasLimit     string // hex
	TxCount      int
	Miner        string
	ExtraData    string
}

// GetBlockByNumber calls eth_getBlockByNumber and decodes key fields.
// blockParam: "latest", "pending", or hex block number like "0x123".
func (c *Client) GetBlockByNumber(ctx context.Context, blockParam string) (*BlockInfo, error) {
	result, err := c.call(ctx, "eth_getBlockByNumber", blockParam, false)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 || string(result) == "null" {
		return nil, fmt.Errorf("block not found")
	}

	var blockMap map[string]interface{}
	if err := json.Unmarshal(result, &blockMap); err != nil {
		return nil, fmt.Errorf("unmarshal block: %w", err)
	}

	block := &BlockInfo{}
	if v, ok := blockMap["number"].(string); ok {
		block.Number = v
	}
	if v, ok := blockMap["hash"].(string); ok {
		block.Hash = v
	}
	if v, ok := blockMap["parentHash"].(string); ok {
		block.ParentHash = v
	}
	if v, ok := blockMap["timestamp"].(string); ok {
		block.Timestamp = v
	}
	if v, ok := blockMap["gasUsed"].(string); ok {
		block.GasUsed = v
	}
	if v, ok := blockMap["gasLimit"].(string); ok {
		block.GasLimit = v
	}
	if v, ok := blockMap["miner"].(string); ok {
		block.Miner = v
	}
	if v, ok := blockMap["extraData"].(string); ok {
		block.ExtraData = v
	}
	if txs, ok := blockMap["transactions"].([]interface{}); ok {
		block.TxCount = len(txs)
	}

	return block, nil
}

// GetPeerCount calls net_peerCount.
func (c *Client) GetPeerCount(ctx context.Context) (string, error) {
	result, err := c.call(ctx, "net_peerCount")
	if err != nil {
		return "0x0", nil
	}
	var count string
	if err := json.Unmarshal(result, &count); err != nil {
		return "0x0", nil
	}
	return count, nil
}

// GetTransactionByHash calls eth_getTransactionByHash.
type TxInfo struct {
	Hash         string
	BlockNumber  string
	From         string
	To           string
	Value        string
	Gas          string
	GasPrice     string
	Nonce        string
	Input        string
	// From receipt
	Status   string
	GasUsed  string
}

// GetTransactionDetail fetches both the transaction and its receipt.
func (c *Client) GetTransactionDetail(ctx context.Context, txHash string) (*TxInfo, error) {
	// Get transaction
	result, err := c.call(ctx, "eth_getTransactionByHash", txHash)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 || string(result) == "null" {
		return nil, fmt.Errorf("transaction not found")
	}

	var txMap map[string]interface{}
	if err := json.Unmarshal(result, &txMap); err != nil {
		return nil, fmt.Errorf("unmarshal transaction: %w", err)
	}

	tx := &TxInfo{Hash: txHash}
	if v, ok := txMap["blockNumber"].(string); ok {
		tx.BlockNumber = v
	}
	if v, ok := txMap["from"].(string); ok {
		tx.From = v
	}
	if v, ok := txMap["to"].(string); ok {
		tx.To = v
	}
	if v, ok := txMap["value"].(string); ok {
		tx.Value = v
	}
	if v, ok := txMap["gas"].(string); ok {
		tx.Gas = v
	}
	if v, ok := txMap["gasPrice"].(string); ok {
		tx.GasPrice = v
	}
	if v, ok := txMap["nonce"].(string); ok {
		tx.Nonce = v
	}
	if v, ok := txMap["input"].(string); ok {
		tx.Input = v
	}

	// Get receipt for status
	receipt, err := c.GetTransactionReceipt(ctx, txHash)
	if err == nil && receipt != nil {
		tx.Status = receipt.Status
		tx.GasUsed = receipt.GasUsed
		if tx.BlockNumber == "" {
			tx.BlockNumber = receipt.BlockNumber
		}
	}

	return tx, nil
}

// GetQBFTValidators calls qbft_getValidatorsByBlockNumber.
func (c *Client) GetQBFTValidators(ctx context.Context, blockParam string) ([]string, error) {
	result, err := c.call(ctx, "qbft_getValidatorsByBlockNumber", blockParam)
	if err != nil {
		return nil, err
	}
	var validators []string
	if err := json.Unmarshal(result, &validators); err != nil {
		return nil, fmt.Errorf("unmarshal validators: %w", err)
	}
	return validators, nil
}

// GetQBFTPendingVotes calls qbft_getPendingVotes.
func (c *Client) GetQBFTPendingVotes(ctx context.Context) (map[string]interface{}, error) {
	result, err := c.call(ctx, "qbft_getPendingVotes", "latest")
	if err != nil {
		return map[string]interface{}{}, nil
	}
	if len(result) == 0 || string(result) == "null" {
		return map[string]interface{}{}, nil
	}
	var votes map[string]interface{}
	if err := json.Unmarshal(result, &votes); err != nil {
		return map[string]interface{}{}, nil
	}
	return votes, nil
}

// GetCode calls eth_getCode and returns the deployed bytecode at the given address.
// Returns "0x" if the address has no code (empty contract or EOA).
// Distinguishes RPC/JSON-null anomalies from a true empty code result (RM2-00A
// manifest checker accuracy fix): a JSON `null` result or an RPC error is NOT
// treated as "no code" — callers must surface BLOCKED_INDETERMINATE /
// BLOCKED_RPC_ERROR instead of CONTRACT_CODE_MISSING.
func (c *Client) GetCode(ctx context.Context, address string) (string, error) {
	result, err := c.call(ctx, "eth_getCode", address, "latest")
	if err != nil {
		return "", err
	}
	// JSON `null` result (e.g. Besu node without world state for the block, or
	// a node that cannot answer state queries) is NOT the same as "0x" (no code).
	if len(result) == 0 || string(result) == "null" {
		return "", fmt.Errorf("eth_getCode returned null for %s: node state unavailable or indeterminate (BLOCKED_INDETERMINATE)", address)
	}
	var code string
	if err := json.Unmarshal(result, &code); err != nil {
		return "", fmt.Errorf("unmarshal code: %w", err)
	}
	return code, nil
}

// GetTotalTransactionCount estimates total transactions from the latest block number.
// This is an approximation based on block number since Besu doesn't have a direct
// eth_transactionCount method. For a more accurate count, indexing would be needed.
func (c *Client) GetTotalTransactionCount(ctx context.Context) (int64, error) {
	blockNumHex, err := c.GetBlockNumber(ctx)
	if err != nil {
		return 0, err
	}
	blockNumHex = trim0x(blockNumHex)
	n, err := strconv.ParseInt(blockNumHex, 16, 64)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func trim0x(s string) string {
	if len(s) >= 2 && (s[:2] == "0x" || s[:2] == "0X") {
		return s[2:]
	}
	return s
}
