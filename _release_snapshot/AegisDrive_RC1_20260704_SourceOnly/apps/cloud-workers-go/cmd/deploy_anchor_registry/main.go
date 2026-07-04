// Command deploy_anchor_registry compiles and deploys GatewayEvidenceAnchorRegistry
// to a local Besu dev network, then grants ANCHOR_WRITER_ROLE to the deployer.
//
// AUD-13: This tool is the bridge between "contract compiled by Hardhat" and
// "contract live on Besu with real tx_hash + block_number". It does NOT mock
// anything — every step requires a real Besu JSON-RPC response.
//
// Usage:
//   go run ./cmd/deploy_anchor_registry \
//     -besu http://127.0.0.1:8545 \
//     -chain-id 20261209 \
//     -signer-key <DEV_ONLY_KEY> \
//     -artifact ../../contracts/artifacts/contracts/GatewayEvidenceAnchorRegistry.sol/GatewayEvidenceAnchorRegistry.json
//
// NOTE: The signer key shown in examples (59c6995e...) is the Hardhat default
// dev account #0 — DEV_ONLY / TEST_ONLY. Never use production keys in scripts
// or documentation. Production deployments must inject keys via KMS/HSM.
package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"aegisdrive/cloud-workers-go/internal/chain"
)

// artifactJSON mirrors the Hardhat artifact format (only the fields we need).
type artifactJSON struct {
	ABI      json.RawMessage `json:"abi"`
	Bytecode string          `json:"bytecode"`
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

type receipt struct {
	ContractAddress string `json:"contractAddress"`
	BlockNumber     string `json:"blockNumber"`
	Status          string `json:"status"`
	TransactionHash string `json:"transactionHash"`
}

func main() {
	besuURL := flag.String("besu", "http://127.0.0.1:8545", "Besu JSON-RPC URL")
	chainID := flag.Int64("chain-id", 20261209, "Besu chain ID")
	signerKey := flag.String("signer-key", "", "Funded signer private key (hex, no 0x)")
	artifactPath := flag.String("artifact", "", "Path to Hardhat artifact JSON")
	gasLimit := flag.Uint64("gas-limit", 6000000, "Gas limit for deploy tx")
	flag.Parse()

	if *signerKey == "" {
		fmt.Fprintln(os.Stderr, "ERROR: -signer-key is required (funded account private key, hex, no 0x)")
		os.Exit(2)
	}
	if *artifactPath == "" {
		fmt.Fprintln(os.Stderr, "ERROR: -artifact is required (path to GatewayEvidenceAnchorRegistry.json)")
		os.Exit(2)
	}
	*signerKey = strings.TrimPrefix(strings.TrimPrefix(*signerKey, "0x"), "0X")

	// Step 1: load the compiled bytecode from the Hardhat artifact.
	artifact, err := loadArtifact(*artifactPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load artifact: %v\n", err)
		os.Exit(1)
	}
	bytecode, err := hex.DecodeString(strings.TrimPrefix(artifact.Bytecode, "0x"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "decode bytecode: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("artifact loaded: bytecode=%d bytes abi=%d entries\n", len(bytecode), len(artifact.ABI))

	// Step 2: derive the signer address from the private key.
	privKey, err := chain.HexToECDSA(*signerKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid signer key: %v\n", err)
		os.Exit(1)
	}
	pubX := privKey.PublicKey.X.Bytes()
	pubY := privKey.PublicKey.Y.Bytes()
	rawPub := make([]byte, 64)
	copy(rawPub[32-len(pubX):], pubX)
	copy(rawPub[64-len(pubY):], pubY)
	addrHash := chain.Keccak256(rawPub)
	signerAddr := "0x" + hex.EncodeToString(addrHash[12:])
	fmt.Printf("signer address: %s\n", signerAddr)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Step 3: verify the signer is funded.
	balHex, err := rpcCall(ctx, *besuURL, "eth_getBalance", signerAddr, "latest")
	if err != nil {
		fmt.Fprintf(os.Stderr, "getBalance: %v\n", err)
		os.Exit(1)
	}
	var balStr string
	if err := json.Unmarshal(balHex, &balStr); err != nil {
		fmt.Fprintf(os.Stderr, "unmarshal balance: %v\n", err)
		os.Exit(1)
	}
	bal := new(big.Int)
	bal.SetString(strings.TrimPrefix(balStr, "0x"), 16)
	fmt.Printf("signer balance: %s wei (%s ETH)\n", bal.String(), weiToEther(bal))
	if bal.Sign() == 0 {
		fmt.Fprintln(os.Stderr, "ERROR: signer has zero balance — use a genesis-funded account")
		os.Exit(1)
	}

	// Step 4: deploy the contract (contract creation tx: to=nil).
	nonce, err := getTransactionCount(ctx, *besuURL, signerAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "getTransactionCount: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("deploy nonce: %d\n", nonce)

	gasPrice := uint64(0)
	gpHex, err := rpcCall(ctx, *besuURL, "eth_gasPrice")
	if err == nil {
		var gpStr string
		_ = json.Unmarshal(gpHex, &gpStr)
		if parsed, perr := strconv.ParseUint(strings.TrimPrefix(gpStr, "0x"), 16, 64); perr == nil {
			gasPrice = parsed
		}
	}
	if gasPrice == 0 {
		gasPrice = 1 // Besu min-gas-price=0, but tx pool may require >=1 for acceptance
	}
	fmt.Printf("gas price: %d\n", gasPrice)

	chainIDBig := big.NewInt(*chainID)
	unsigned := encodeContractCreationTxRLP(nonce, gasPrice, *gasLimit, big.NewInt(0), bytecode, chainIDBig)
	hash := chain.Keccak256(unsigned)
	r, s, recID, err := chain.SignEthereum(hash, privKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "sign deploy tx: %v\n", err)
		os.Exit(1)
	}
	v := new(big.Int).Mul(chainIDBig, big.NewInt(2))
	v.Add(v, big.NewInt(35))
	v.Add(v, big.NewInt(int64(recID)))
	signed := encodeSignedContractCreationTxRLP(nonce, gasPrice, *gasLimit, big.NewInt(0), bytecode, v, r, s)

	rawHex := "0x" + hex.EncodeToString(signed)
	txHashRaw, err := rpcCall(ctx, *besuURL, "eth_sendRawTransaction", rawHex)
	if err != nil {
		fmt.Fprintf(os.Stderr, "sendRawTransaction (deploy): %v\n", err)
		os.Exit(1)
	}
	var txHash string
	if err := json.Unmarshal(txHashRaw, &txHash); err != nil {
		fmt.Fprintf(os.Stderr, "unmarshal tx hash: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("deploy tx submitted: %s\n", txHash)

	// Step 5: wait for the receipt (real block_number, real contract address).
	rec, err := pollReceipt(ctx, *besuURL, txHash, 60)
	if err != nil {
		fmt.Fprintf(os.Stderr, "poll deploy receipt: %v\n", err)
		os.Exit(1)
	}
	if rec == nil {
		fmt.Fprintf(os.Stderr, "ERROR: deploy tx %s never mined — Besu miner not producing blocks\n", txHash)
		os.Exit(1)
	}
	if rec.Status != "0x1" {
		fmt.Fprintf(os.Stderr, "ERROR: deploy tx failed (status=%s)\n", rec.Status)
		os.Exit(1)
	}
	if rec.ContractAddress == "" {
		fmt.Fprintln(os.Stderr, "ERROR: deploy tx succeeded but no contractAddress in receipt")
		os.Exit(1)
	}
	contractAddr := rec.ContractAddress
	blockNum := new(big.Int)
	blockNum.SetString(strings.TrimPrefix(rec.BlockNumber, "0x"), 16)
	fmt.Printf("DEPLOYED: contract=%s block_number=%s tx_hash=%s\n", contractAddr, blockNum.String(), txHash)

	// Step 6: grant ANCHOR_WRITER_ROLE to the signer so it can call registerBatch.
	// ANCHOR_WRITER_ROLE = keccak256("ANCHOR_WRITER_ROLE")
	anchorRoleHash := chain.Keccak256([]byte("ANCHOR_WRITER_ROLE"))
	// grantRole(bytes32,address) selector = keccak256("grantRole(bytes32,address)")[:4]
	grantRoleSelector := chain.Keccak256([]byte("grantRole(bytes32,address)"))[:4]
	// ABI-encode: selector + roleHash(32 bytes) + address(32 bytes, left-padded with zeros)
	addrBytes, err := hex.DecodeString(strings.TrimPrefix(signerAddr, "0x"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "decode signer addr: %v\n", err)
		os.Exit(1)
	}
	addrPadded := make([]byte, 32)
	copy(addrPadded[12:], addrBytes)
	grantData := append(append(grantRoleSelector, anchorRoleHash...), addrPadded...)

	// Step 7: send the grantRole transaction.
	nonce2 := nonce + 1
	unsignedGrant := encodeCallTxRLP(nonce2, gasPrice, 500000, contractAddr, big.NewInt(0), grantData, chainIDBig)
	hashGrant := chain.Keccak256(unsignedGrant)
	r2, s2, recID2, err := chain.SignEthereum(hashGrant, privKey)
	if err != nil {
		fmt.Fprintf(os.Stderr, "sign grant tx: %v\n", err)
		os.Exit(1)
	}
	v2 := new(big.Int).Mul(chainIDBig, big.NewInt(2))
	v2.Add(v2, big.NewInt(35))
	v2.Add(v2, big.NewInt(int64(recID2)))
	signedGrant := encodeSignedCallTxRLP(nonce2, gasPrice, 500000, contractAddr, big.NewInt(0), grantData, v2, r2, s2)
	rawGrantHex := "0x" + hex.EncodeToString(signedGrant)
	grantTxHashRaw, err := rpcCall(ctx, *besuURL, "eth_sendRawTransaction", rawGrantHex)
	if err != nil {
		fmt.Fprintf(os.Stderr, "sendRawTransaction (grantRole): %v\n", err)
		os.Exit(1)
	}
	var grantTxHash string
	if err := json.Unmarshal(grantTxHashRaw, &grantTxHash); err != nil {
		fmt.Fprintf(os.Stderr, "unmarshal grant tx hash: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("grantRole tx submitted: %s\n", grantTxHash)

	recGrant, err := pollReceipt(ctx, *besuURL, grantTxHash, 60)
	if err != nil {
		fmt.Fprintf(os.Stderr, "poll grant receipt: %v\n", err)
		os.Exit(1)
	}
	if recGrant == nil {
		fmt.Fprintf(os.Stderr, "ERROR: grantRole tx %s never mined\n", grantTxHash)
		os.Exit(1)
	}
	if recGrant.Status != "0x1" {
		fmt.Fprintf(os.Stderr, "ERROR: grantRole tx failed (status=%s)\n", recGrant.Status)
		os.Exit(1)
	}
	grantBlock := new(big.Int)
	grantBlock.SetString(strings.TrimPrefix(recGrant.BlockNumber, "0x"), 16)
	fmt.Printf("GRANT_ROLE: status=0x1 block_number=%s tx_hash=%s\n", grantBlock.String(), grantTxHash)

	// Step 8: verify the role was granted by calling hasRole.
	hasRoleSelector := chain.Keccak256([]byte("hasRole(bytes32,address)"))[:4]
	hasRoleData := append(append(hasRoleSelector, anchorRoleHash...), addrPadded...)
	code, err := rpcCall(ctx, *besuURL, "eth_call", map[string]interface{}{
		"to":   contractAddr,
		"data": "0x" + hex.EncodeToString(hasRoleData),
	}, "latest")
	if err != nil {
		fmt.Fprintf(os.Stderr, "WARN: hasRole call failed: %v\n", err)
	} else {
		var resultStr string
		if err := json.Unmarshal(code, &resultStr); err == nil {
			fmt.Printf("hasRole(ANCHOR_WRITER_ROLE, signer) = %s\n", resultStr)
		}
	}

	// Step 9: output the final contract address for abi.go update.
	fmt.Println("\n=== DEPLOYMENT SUMMARY ===")
	fmt.Printf("contract_address: %s\n", contractAddr)
	fmt.Printf("deploy_block: %s\n", blockNum.String())
	fmt.Printf("grant_block: %s\n", grantBlock.String())
	fmt.Printf("signer_address: %s\n", signerAddr)
	fmt.Printf("chain_id: %d\n", *chainID)
	fmt.Println("=== UPDATE abi.go AddrGatewayEvidenceAnchorRegistry with the address above ===")
}

// loadArtifact reads a Hardhat artifact JSON file.
func loadArtifact(path string) (*artifactJSON, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var a artifactJSON
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, err
	}
	if a.Bytecode == "" || a.Bytecode == "0x" {
		return nil, fmt.Errorf("artifact has empty bytecode")
	}
	return &a, nil
}

func rpcCall(ctx context.Context, url string, method string, params ...interface{}) (json.RawMessage, error) {
	body, err := json.Marshal(rpcRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		ID:      1,
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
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
		return nil, fmt.Errorf("unmarshal rpc response: %w (body: %s)", err, string(raw))
	}
	if rpcResp.Error != nil {
		return nil, fmt.Errorf("rpc error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}
	return rpcResp.Result, nil
}

func getTransactionCount(ctx context.Context, url, addr string) (uint64, error) {
	result, err := rpcCall(ctx, url, "eth_getTransactionCount", addr, "latest")
	if err != nil {
		return 0, err
	}
	var raw string
	if err := json.Unmarshal(result, &raw); err != nil {
		return 0, err
	}
	n, err := strconv.ParseUint(strings.TrimPrefix(raw, "0x"), 16, 64)
	if err != nil {
		return 0, fmt.Errorf("parse nonce %q: %w", raw, err)
	}
	return n, nil
}

func pollReceipt(ctx context.Context, url, txHash string, retries int) (*receipt, error) {
	for i := 0; i < retries; i++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
		result, err := rpcCall(ctx, url, "eth_getTransactionReceipt", txHash)
		if err != nil {
			continue
		}
		if len(result) == 0 || string(result) == "null" {
			continue
		}
		var r receipt
		if err := json.Unmarshal(result, &r); err != nil {
			return nil, fmt.Errorf("unmarshal receipt: %w", err)
		}
		if r.BlockNumber != "" {
			return &r, nil
		}
	}
	return nil, nil
}

func weiToEther(wei *big.Int) string {
	ether := new(big.Rat).SetFrac(wei, big.NewInt(1e18))
	return ether.FloatString(4)
}

// encodeContractCreationTxRLP encodes an unsigned legacy (type-0) contract
// creation transaction. The key difference from a regular call: the `to` field
// is RLP-encoded as an empty byte string (0x80), NOT as 20 zero bytes.
func encodeContractCreationTxRLP(nonce, gasPrice, gasLimit uint64, value *big.Int, data []byte, chainID *big.Int) []byte {
	zero := big.NewInt(0)
	items := [][]byte{
		rlpEncodeBytes(encodeBigEndianUint(nonce)),
		rlpEncodeBytes(encodeBigEndianUint(gasPrice)),
		rlpEncodeBytes(encodeBigEndianUint(gasLimit)),
		rlpEncodeBytes(nil), // to = nil (contract creation) → 0x80
		rlpEncodeBigInt(value),
		rlpEncodeBytes(data),
		rlpEncodeBigInt(chainID),
		rlpEncodeBigInt(zero),
		rlpEncodeBigInt(zero),
	}
	return rlpEncodeList(items)
}

func encodeSignedContractCreationTxRLP(nonce, gasPrice, gasLimit uint64, value *big.Int, data []byte, v, r, s *big.Int) []byte {
	items := [][]byte{
		rlpEncodeBytes(encodeBigEndianUint(nonce)),
		rlpEncodeBytes(encodeBigEndianUint(gasPrice)),
		rlpEncodeBytes(encodeBigEndianUint(gasLimit)),
		rlpEncodeBytes(nil), // to = nil (contract creation) → 0x80
		rlpEncodeBigInt(value),
		rlpEncodeBytes(data),
		rlpEncodeBigInt(v),
		rlpEncodeBigInt(r),
		rlpEncodeBigInt(s),
	}
	return rlpEncodeList(items)
}

func encodeCallTxRLP(nonce, gasPrice, gasLimit uint64, to string, value *big.Int, data []byte, chainID *big.Int) []byte {
	toBytes, _ := hex.DecodeString(strings.TrimPrefix(to, "0x"))
	zero := big.NewInt(0)
	items := [][]byte{
		rlpEncodeBytes(encodeBigEndianUint(nonce)),
		rlpEncodeBytes(encodeBigEndianUint(gasPrice)),
		rlpEncodeBytes(encodeBigEndianUint(gasLimit)),
		rlpEncodeBytes(toBytes),
		rlpEncodeBigInt(value),
		rlpEncodeBytes(data),
		rlpEncodeBigInt(chainID),
		rlpEncodeBigInt(zero),
		rlpEncodeBigInt(zero),
	}
	return rlpEncodeList(items)
}

func encodeSignedCallTxRLP(nonce, gasPrice, gasLimit uint64, to string, value *big.Int, data []byte, v, r, s *big.Int) []byte {
	toBytes, _ := hex.DecodeString(strings.TrimPrefix(to, "0x"))
	items := [][]byte{
		rlpEncodeBytes(encodeBigEndianUint(nonce)),
		rlpEncodeBytes(encodeBigEndianUint(gasPrice)),
		rlpEncodeBytes(encodeBigEndianUint(gasLimit)),
		rlpEncodeBytes(toBytes),
		rlpEncodeBigInt(value),
		rlpEncodeBytes(data),
		rlpEncodeBigInt(v),
		rlpEncodeBigInt(r),
		rlpEncodeBigInt(s),
	}
	return rlpEncodeList(items)
}

// RLP helpers (same encoding logic as chain/crypto.go, repeated here because
// the originals are unexported).

func rlpEncodeBytes(data []byte) []byte {
	if len(data) == 0 {
		return []byte{0x80}
	}
	if len(data) == 1 && data[0] < 0x80 {
		return []byte{data[0]}
	}
	if len(data) <= 55 {
		return append([]byte{0x80 + byte(len(data))}, data...)
	}
	lenBytes := encodeBigEndianUint(uint64(len(data)))
	return append(append([]byte{0xb7 + byte(len(lenBytes))}, lenBytes...), data...)
}

func rlpEncodeList(items [][]byte) []byte {
	var payload []byte
	for _, item := range items {
		payload = append(payload, item...)
	}
	if len(payload) <= 55 {
		return append([]byte{0xc0 + byte(len(payload))}, payload...)
	}
	lenBytes := encodeBigEndianUint(uint64(len(payload)))
	return append(append([]byte{0xf7 + byte(len(lenBytes))}, lenBytes...), payload...)
}

func rlpEncodeBigInt(value *big.Int) []byte {
	if value == nil || value.Sign() == 0 {
		return []byte{0x80}
	}
	return rlpEncodeBytes(value.Bytes())
}

func encodeBigEndianUint(value uint64) []byte {
	if value == 0 {
		return []byte{}
	}
	buf := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		buf[i] = byte(value)
		value >>= 8
	}
	i := 0
	for i < 8 && buf[i] == 0 {
		i++
	}
	return buf[i:]
}
