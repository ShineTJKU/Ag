package chain

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
)

const (
	// Default fallback addresses — bound to the 2026-07-03 Besu dev network.
	// For production, set AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY env var or
	// deploy contracts/contract_addresses.besu.json with the real addresses.
	AddrAuthorizationAuditRegistry    = "0x5a9b35ce7e9281ec919e68845596d703c246f117"
	AddrGatewayEvidenceAnchorRegistry = "0x23c294a664e79e9024a5a89d7282757225d4d221"
	SigRecordAudit                    = "recordAuthorizationAudit(string,string,string,string,string)" // DEPRECATED: PARTIAL compat-only — use SigRegisterBatch for evidence anchoring
	SigRegisterBatch                  = "registerBatch(string,string,string,string,string,uint256,uint256,uint256,string,uint256,uint256,bool,string)"
	// View function signatures for GatewayEvidenceAnchorRegistry — used by
	// chain.Client.GetBatchOnChain / VerifyBatchExistsOnChain to close the
	// off-chain vs on-chain Merkle root verification loop.
	SigGetBatch          = "getBatch(string)"
	SigVerifyBatchExists = "verifyBatchExists(string,string)"
)

// decodeStringResult decodes a single ABI-encoded string from an eth_call
// result. The expected layout is: 32-byte offset (0x20) + 32-byte length +
// padded string data. Returns the decoded string value.
func decodeStringResult(rawHex string) (string, error) {
	data, err := hex.DecodeString(trim0x(rawHex))
	if err != nil {
		return "", fmt.Errorf("decode hex: %w", err)
	}
	if len(data) < 64 {
		return "", fmt.Errorf("data too short for string: %d bytes", len(data))
	}
	offset := int(new(big.Int).SetBytes(data[0:32]).Int64())
	if offset+32 > len(data) {
		return "", fmt.Errorf("string offset out of range: %d", offset)
	}
	length := int(new(big.Int).SetBytes(data[offset:offset+32]).Int64())
	if offset+32+length > len(data) {
		return "", fmt.Errorf("string length out of range: %d", length)
	}
	return string(data[offset+32 : offset+32+length]), nil
}

// decodeStringAtOffset decodes an ABI string whose length prefix starts at the
// given byte offset within data. Used for extracting string fields from tuple
// returns (e.g. EvidenceBatch struct fields). The offset points to the
// 32-byte length word, followed by the padded string data.
func decodeStringAtOffset(data []byte, offset int) (string, error) {
	if offset+32 > len(data) {
		return "", fmt.Errorf("offset out of range: %d (data len %d)", offset, len(data))
	}
	length := int(new(big.Int).SetBytes(data[offset:offset+32]).Int64())
	if offset+32+length > len(data) {
		return "", fmt.Errorf("length out of range: %d (offset %d, data len %d)", length, offset, len(data))
	}
	return string(data[offset+32 : offset+32+length]), nil
}

// decodeBoolResult decodes a single ABI-encoded bool from an eth_call result.
// The expected layout is: 32 bytes with the last byte being 0 (false) or 1
// (true).
func decodeBoolResult(rawHex string) (bool, error) {
	data, err := hex.DecodeString(trim0x(rawHex))
	if err != nil {
		return false, fmt.Errorf("decode hex: %w", err)
	}
	if len(data) < 32 {
		return false, fmt.Errorf("data too short for bool: %d bytes", len(data))
	}
	return data[31] == 1, nil
}

// contractAddressesFile is the JSON file searched for contract addresses.
// The search order is: repo root /contracts/contract_addresses.besu.json,
// then /configs/chain/contract_addresses.besu.json.
var contractAddressesFiles = []string{
	"contracts/contract_addresses.besu.json",
	"configs/chain/contract_addresses.besu.json",
}

// ResolveContractAddress resolves a contract address in priority order:
//  1. Environment variable (e.g. AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY)
//  2. contract_addresses.besu.json (searched relative to CWD and repo root)
//  3. Compiled-in default constant
//
// This prevents production/test from permanently depending on a one-time
// dev deployment address baked into the binary.
func ResolveContractAddress(envKey, jsonKey, defaultAddr string) string {
	// 1. Environment variable
	if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
		return v
	}

	// 2. JSON file
	for _, relPath := range contractAddressesFiles {
		if addr := readAddrFromJSON(relPath, jsonKey); addr != "" {
			return addr
		}
	}

	// 3. Default
	return defaultAddr
}

func readAddrFromJSON(relPath, key string) string {
	// Try CWD-relative
	candidates := []string{relPath}
	// Try walking up from CWD to find repo root
	if cwd, err := os.Getwd(); err == nil {
		d := cwd
		for i := 0; i < 6; i++ {
			p := filepath.Join(d, relPath)
			if _, err := os.Stat(p); err == nil {
				candidates = append(candidates, p)
				break
			}
			parent := filepath.Dir(d)
			if parent == d {
				break
			}
			d = parent
		}
	}
	for _, p := range candidates {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var m map[string]interface{}
		if err := json.Unmarshal(raw, &m); err != nil {
			continue
		}
		// Check top-level key
		if v, ok := m[key]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
		// Check nested under "contracts"
		if contracts, ok := m["contracts"].(map[string]interface{}); ok {
			if v, ok := contracts[key]; ok {
				if s, ok := v.(string); ok && s != "" {
					return s
				}
			}
		}
	}
	return ""
}

func functionSelector(signature string) []byte {
	sum := Keccak256([]byte(signature))
	return sum[:4]
}

func packStringCall(signature string, values ...string) ([]byte, error) {
	selector := functionSelector(signature)
	headSize := len(values) * 32
	head := make([]byte, 0, headSize)
	tail := make([]byte, 0, headSize)
	offset := headSize
	for _, value := range values {
		offsetWord, err := encodeUint256(big.NewInt(int64(offset)))
		if err != nil {
			return nil, err
		}
		head = append(head, offsetWord...)
		encoded := encodeStringData(value)
		tail = append(tail, encoded...)
		offset += len(encoded)
	}
	return append(selector, append(head, tail...)...), nil
}

func encodeUint256(value *big.Int) ([]byte, error) {
	word := make([]byte, 32)
	if value == nil {
		return word, nil
	}
	if value.Sign() < 0 {
		return nil, fmt.Errorf("negative uint256 not supported")
	}
	b := value.Bytes()
	if len(b) > 32 {
		return nil, fmt.Errorf("uint256 overflow")
	}
	copy(word[32-len(b):], b)
	return word, nil
}

func encodeStringData(value string) []byte {
	data := []byte(value)
	lengthWord, _ := encodeUint256(big.NewInt(int64(len(data))))
	paddedLen := (len(data) + 31) / 32 * 32
	padded := make([]byte, paddedLen)
	copy(padded, data)
	return append(lengthWord, padded...)
}

type abiParam struct {
	kind string // "string", "uint", "bool"
	str  string
	u    uint64
	b    bool
}

func PackBatchCall(signature string, stringValues []string, uintValues []uint64, boolValue bool) ([]byte, error) {
	selector := functionSelector(signature)

	params := []abiParam{
		{kind: "string", str: stringValues[0]},
		{kind: "string", str: stringValues[1]},
		{kind: "string", str: stringValues[2]},
		{kind: "string", str: stringValues[3]},
		{kind: "string", str: stringValues[4]},
		{kind: "uint", u: uintValues[0]},
		{kind: "uint", u: uintValues[1]},
		{kind: "uint", u: uintValues[2]},
		{kind: "string", str: stringValues[5]},
		{kind: "uint", u: uintValues[3]},
		{kind: "uint", u: uintValues[4]},
		{kind: "bool", b: boolValue},
		{kind: "string", str: stringValues[6]},
	}

	headSize := len(params) * 32
	head := make([]byte, 0, headSize)
	tail := make([]byte, 0, headSize)
	offset := headSize

	for _, p := range params {
		switch p.kind {
		case "string":
			offsetWord, err := encodeUint256(big.NewInt(int64(offset)))
			if err != nil {
				return nil, err
			}
			head = append(head, offsetWord...)
			encoded := encodeStringData(p.str)
			tail = append(tail, encoded...)
			offset += len(encoded)
		case "uint":
			word, err := encodeUint256(new(big.Int).SetUint64(p.u))
			if err != nil {
				return nil, err
			}
			head = append(head, word...)
		case "bool":
			boolWord := make([]byte, 32)
			if p.b {
				boolWord[31] = 1
			}
			head = append(head, boolWord...)
		}
	}

	return append(selector, append(head, tail...)...), nil
}

func bytesToHex(data []byte) string {
	return hex.EncodeToString(data)
}
