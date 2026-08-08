// Command deploy_all deploys ALL 10 AegisDrive contracts to a local Besu dev
// network, grants roles, and writes contract_addresses.besu.json.
//
// Usage:
//   go run ./cmd/deploy_all \
//     -besu http://127.0.0.1:8545 \
//     -chain-id 20261209 \
//     -signer-key <DEV_ONLY_KEY> \
//     -artifacts-dir ../../contracts/artifacts/contracts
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
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aegisdrive/cloud-workers-go/internal/chain"
)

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

var contractOrder = []string{
	"EntityIdentityRegistry",
	"FirmwareReleaseRegistry",
	"OtaAccessGrantRegistry",
	"DigitalKeyRegistry",
	"DigitalKeyAccessEvidenceRegistry",
	"V2XTrustRegistry",
	"V2XEventEvidenceRegistry",
	"GatewayEvidenceAnchorRegistry",
	"AuthorizationAuditRegistry",
	"EventAuditLog",
}

var roleGrants = map[string][]string{
	"ANCHOR_WRITER_ROLE": {
		"AuthorizationAuditRegistry",
		"EventAuditLog",
		"DigitalKeyAccessEvidenceRegistry",
		"V2XEventEvidenceRegistry",
		"GatewayEvidenceAnchorRegistry",
	},
	"OTA_PUBLISHER_ROLE": {
		"FirmwareReleaseRegistry",
	},
	"GOVERNANCE_ROLE": {
		"OtaAccessGrantRegistry",
		"DigitalKeyRegistry",
		"V2XTrustRegistry",
		"EntityIdentityRegistry",
	},
}

func main() {
	besuURL := flag.String("besu", "http://127.0.0.1:8545", "Besu JSON-RPC URL")
	chainID := flag.Int64("chain-id", 20261209, "Besu chain ID")
	signerKey := flag.String("signer-key", "", "Funded signer private key (hex, no 0x)")
	artifactsDir := flag.String("artifacts-dir", "../../contracts/artifacts/contracts", "Path to Hardhat artifacts directory")
	outputDir := flag.String("output-dir", "../..", "Project root for output files")
	gasLimit := flag.Uint64("gas-limit", 8000000, "Gas limit for deploy tx")
	flag.Parse()

	if *signerKey == "" {
		fmt.Fprintln(os.Stderr, "ERROR: -signer-key is required")
		os.Exit(2)
	}
	*signerKey = strings.TrimPrefix(strings.TrimPrefix(*signerKey, "0x"), "0X")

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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	balHex, err := rpcCall(ctx, *besuURL, "eth_getBalance", signerAddr, "latest")
	if err != nil {
		fmt.Fprintf(os.Stderr, "getBalance: %v\n", err)
		os.Exit(1)
	}
	var balStr string
	json.Unmarshal(balHex, &balStr)
	bal := new(big.Int)
	bal.SetString(strings.TrimPrefix(balStr, "0x"), 16)
	if bal.Sign() == 0 {
		fmt.Fprintln(os.Stderr, "ERROR: signer has zero balance")
		os.Exit(1)
	}
	fmt.Printf("signer balance: %s wei\n", bal.String())

	nonce, err := getTransactionCount(ctx, *besuURL, signerAddr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "getTransactionCount: %v\n", err)
		os.Exit(1)
	}

	gasPrice := uint64(1000000000) // 1 gwei — London chain base fee must be covered (eth_gasPrice returns 0 here)
	gpHex, err := rpcCall(ctx, *besuURL, "eth_gasPrice")
	if err == nil {
		var gpStr string
		json.Unmarshal(gpHex, &gpStr)
		if parsed, _ := strconv.ParseUint(strings.TrimPrefix(gpStr, "0x"), 16, 64); parsed > 0 {
			gasPrice = parsed
		}
	}

	chainIDBig := big.NewInt(*chainID)
	addrBytes, _ := hex.DecodeString(strings.TrimPrefix(signerAddr, "0x"))
	addrPadded := make([]byte, 32)
	copy(addrPadded[12:], addrBytes)

	deployed := map[string]string{}
	deploymentTxs := map[string]map[string]interface{}{}

	fmt.Println("\n=== DEPLOYING CONTRACTS ===")
	for _, name := range contractOrder {
		artifactPath := filepath.Join(*artifactsDir, name+".sol", name+".json")
		artifact, err := loadArtifact(artifactPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "load artifact %s: %v\n", name, err)
			os.Exit(1)
		}
		bytecode, err := hex.DecodeString(strings.TrimPrefix(artifact.Bytecode, "0x"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "decode bytecode %s: %v\n", name, err)
			os.Exit(1)
		}

		unsigned := encodeContractCreationTxRLP(nonce, gasPrice, *gasLimit, big.NewInt(0), bytecode, chainIDBig)
		hash := chain.Keccak256(unsigned)
		r, s, recID, err := chain.SignEthereum(hash, privKey)
		if err != nil {
			fmt.Fprintf(os.Stderr, "sign deploy tx %s: %v\n", name, err)
			os.Exit(1)
		}
		v := new(big.Int).Mul(chainIDBig, big.NewInt(2))
		v.Add(v, big.NewInt(35))
		v.Add(v, big.NewInt(int64(recID)))
		signed := encodeSignedContractCreationTxRLP(nonce, gasPrice, *gasLimit, big.NewInt(0), bytecode, v, r, s)

		rawHex := "0x" + hex.EncodeToString(signed)
		txHashRaw, err := rpcCall(ctx, *besuURL, "eth_sendRawTransaction", rawHex)
		if err != nil {
			fmt.Fprintf(os.Stderr, "sendRawTransaction %s: %v\n", name, err)
			os.Exit(1)
		}
		var txHash string
		json.Unmarshal(txHashRaw, &txHash)

		rec, err := pollReceipt(ctx, *besuURL, txHash, 60)
		if err != nil || rec == nil || rec.Status != "0x1" || rec.ContractAddress == "" {
			fmt.Fprintf(os.Stderr, "ERROR deploying %s: rec=%+v err=%v\n", name, rec, err)
			os.Exit(1)
		}
		blockNum := new(big.Int)
		blockNum.SetString(strings.TrimPrefix(rec.BlockNumber, "0x"), 16)

		deployed[name] = rec.ContractAddress
		deploymentTxs[name] = map[string]interface{}{
			"tx_hash":      txHash,
			"block_number": blockNum.Int64(),
		}
		fmt.Printf("  OK %s: %s (block=%s)\n", name, rec.ContractAddress, blockNum.String())
		nonce++
	}

	fmt.Println("\n=== GRANTING ROLES ===")
	roleGrantsResult := map[string]map[string]interface{}{}
	grantRoleSelector := chain.Keccak256([]byte("grantRole(bytes32,address)"))[:4]

	for roleName, contractNames := range roleGrants {
		roleHash := chain.Keccak256([]byte(roleName))
		roleGrantsResult[roleName] = map[string]interface{}{}

		for _, contractName := range contractNames {
			contractAddr, ok := deployed[contractName]
			if !ok {
				fmt.Fprintf(os.Stderr, "WARN: contract %s not found for role %s\n", contractName, roleName)
				continue
			}
			grantData := append(append(grantRoleSelector, roleHash...), addrPadded...)

			unsignedGrant := encodeCallTxRLP(nonce, gasPrice, 500000, contractAddr, big.NewInt(0), grantData, chainIDBig)
			hashGrant := chain.Keccak256(unsignedGrant)
			r, s, recID, err := chain.SignEthereum(hashGrant, privKey)
			if err != nil {
				fmt.Fprintf(os.Stderr, "sign grant tx %s/%s: %v\n", roleName, contractName, err)
				continue
			}
			v := new(big.Int).Mul(chainIDBig, big.NewInt(2))
			v.Add(v, big.NewInt(35))
			v.Add(v, big.NewInt(int64(recID)))
			signedGrant := encodeSignedCallTxRLP(nonce, gasPrice, 500000, contractAddr, big.NewInt(0), grantData, v, r, s)
			rawGrantHex := "0x" + hex.EncodeToString(signedGrant)

			grantTxHashRaw, err := rpcCall(ctx, *besuURL, "eth_sendRawTransaction", rawGrantHex)
			if err != nil {
				fmt.Fprintf(os.Stderr, "  FAIL %s -> %s: %v\n", roleName, contractName, err)
				continue
			}
			var grantTxHash string
			json.Unmarshal(grantTxHashRaw, &grantTxHash)

			recGrant, err := pollReceipt(ctx, *besuURL, grantTxHash, 60)
			if err != nil || recGrant == nil || recGrant.Status != "0x1" {
				fmt.Fprintf(os.Stderr, "  FAIL %s -> %s: receipt error\n", roleName, contractName)
				continue
			}
			grantBlock := new(big.Int)
			grantBlock.SetString(strings.TrimPrefix(recGrant.BlockNumber, "0x"), 16)

			roleGrantsResult[roleName][contractName] = map[string]interface{}{
				"address":      contractAddr,
				"grantee":      signerAddr,
				"tx_hash":      grantTxHash,
				"block_number": grantBlock.Int64(),
			}
			fmt.Printf("  OK %s -> %s (block=%s)\n", roleName, contractName, grantBlock.String())
			nonce++
		}
	}

	payload := map[string]interface{}{
		"chainId":          *chainID,
		"network":          "besu",
		"provider":         "besu",
		"rpc_url":          "http://localhost:8545",
		"deployer":         signerAddr,
		"anchor_signer":    signerAddr,
		"multisig_address": nil,
		"deployedAt":       time.Now().UTC().Format(time.RFC3339Nano),
		"contracts":        deployed,
		"deployment_txs":   deploymentTxs,
		"role_grants":      roleGrantsResult,
	}
	for k, v := range deployed {
		payload[k] = v
	}

	jsonData, _ := json.MarshalIndent(payload, "", "  ")

	out1 := filepath.Join(*outputDir, "configs", "chain", "contract_addresses.besu.json")
	out2 := filepath.Join(*outputDir, "contracts", "contract_addresses.besu.json")
	os.MkdirAll(filepath.Dir(out1), 0755)
	os.WriteFile(out1, jsonData, 0644)
	os.WriteFile(out2, jsonData, 0644)

	fmt.Println("\n=== DEPLOYMENT COMPLETE ===")
	fmt.Printf("Contracts deployed: %d\n", len(deployed))
	fmt.Printf("Output: %s\n", out1)
	fmt.Printf("Output: %s\n", out2)
	for name, addr := range deployed {
		fmt.Printf("  %s: %s\n", name, addr)
	}
}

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
	body, err := json.Marshal(rpcRequest{JSONRPC: "2.0", Method: method, Params: params, ID: 1})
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
	json.Unmarshal(result, &raw)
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

func encodeContractCreationTxRLP(nonce, gasPrice, gasLimit uint64, value *big.Int, data []byte, chainID *big.Int) []byte {
	zero := big.NewInt(0)
	items := [][]byte{
		rlpEncodeBytes(encodeBigEndianUint(nonce)),
		rlpEncodeBytes(encodeBigEndianUint(gasPrice)),
		rlpEncodeBytes(encodeBigEndianUint(gasLimit)),
		rlpEncodeBytes(nil),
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
		rlpEncodeBytes(nil),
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
