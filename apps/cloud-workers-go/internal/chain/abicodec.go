package chain

// abicodec.go -- hand-rolled ABI encode/decode helpers used by the live-Besu
// projection router (P0-7) and the registry deploy/demo tooling. The project
// deliberately keeps the chain package free of heavyweight ABI libraries, so
// these cover the exact signatures the OTA/digital-key registries emit/accept:
//
//   - event AccessRevoked(string indexed grantId, string reason)
//   - function grantAccess(string,string,string,uint256)
//   - function revokeAccess(string,string,string)
//   - function grantRole(bytes32,address)
//
// Trust boundary / attack surface: pure byte-codec functions with no network
// access. Unit-tested against golden vectors so a mistyped ABI layout fails in
// CI rather than corrupting a live projection or deployment.

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

// FunctionSelector returns the 4-byte method ID for a signature.
func FunctionSelector(signature string) []byte {
	return functionSelector(signature)
}

func encodeUint256Word(out []byte, v *big.Int) {
	if v == nil || v.Sign() < 0 {
		return
	}
	b := v.Bytes()
	if len(b) > 32 {
		return
	}
	copy(out[32-len(b):], b)
}

func abiUintWord(n uint64) []byte {
	w := make([]byte, 32)
	encodeUint256Word(w, new(big.Int).SetUint64(n))
	return w
}

func encodeDynamicString(s string) []byte {
	out := make([]byte, 32)
	encodeUint256Word(out, new(big.Int).SetInt64(int64(len(s))))
	padded := make([]byte, ((len(s)+31)/32)*32)
	copy(padded, s)
	return append(out, padded...)
}

// EncodeFunctionCall ABI-encodes a function call. Argument groups are emitted
// in this fixed order: stringsArgs (dynamic head+tail), uints (static),
// addrHex (static, 0x 20-byte), bytes32Hex (static). Returns selector+head+tail.
func EncodeFunctionCall(sig string, stringsArgs []string, uints []uint64, addrHex []string, bytes32Hex []string) ([]byte, error) {
	headSize := (len(stringsArgs) + len(uints) + len(addrHex) + len(bytes32Hex)) * 32
	heads := make([]byte, 0, headSize)
	tails := make([]byte, 0, 128)
	for _, s := range stringsArgs {
		off := new(big.Int).SetInt64(int64(headSize + len(tails)))
		offWord := make([]byte, 32)
		encodeUint256Word(offWord, off)
		heads = append(heads, offWord...)
		tails = append(tails, encodeDynamicString(s)...)
	}
	for _, u := range uints {
		heads = append(heads, abiUintWord(u)...)
	}
	for _, a := range addrHex {
		w := make([]byte, 32)
		raw, err := hex.DecodeString(strings.TrimPrefix(strings.TrimPrefix(a, "0x"), "0X"))
		if err != nil || len(raw) > 20 {
			return nil, fmt.Errorf("abi address arg invalid: %q", a)
		}
		copy(w[32-len(raw):], raw)
		heads = append(heads, w...)
	}
	for _, b32 := range bytes32Hex {
		raw, err := hex.DecodeString(strings.TrimPrefix(strings.TrimPrefix(b32, "0x"), "0X"))
		if err != nil || len(raw) != 32 {
			return nil, fmt.Errorf("abi bytes32 arg invalid (want 32 bytes): %q", b32)
		}
		heads = append(heads, raw...)
	}
	return append(functionSelector(sig), append(heads, tails...)...), nil
}

// DecodeIndexedString decodes a left-padded 32-byte topic into a string
// (indexed string event args arrive as left-padded ASCII in the topic).
func DecodeIndexedString(topic0x string) (string, error) {
	raw, err := hex.DecodeString(strings.TrimPrefix(strings.TrimPrefix(topic0x, "0x"), "0X"))
	if err != nil {
		return "", fmt.Errorf("decode indexed topic hex: %w", err)
	}
	if len(raw) != 32 {
		return "", fmt.Errorf("indexed topic must be 32 bytes, got %d", len(raw))
	}
	i := 0
	for i < 32 && raw[i] == 0 {
		i++
	}
	if i >= 32 {
		return "", nil
	}
	return string(raw[i:]), nil
}

// DecodeDataString decodes the single ABI-encoded dynamic string from an event
// log data field (offset 0x20 + length + padded data).
func DecodeDataString(data0x string) (string, error) {
	raw, err := hex.DecodeString(strings.TrimPrefix(strings.TrimPrefix(data0x, "0x"), "0X"))
	if err != nil {
		return "", fmt.Errorf("decode data hex: %w", err)
	}
	if len(raw) < 64 {
		return "", fmt.Errorf("data too short for dynamic string: %d bytes", len(raw))
	}
	off := new(big.Int).SetBytes(raw[0:32]).Int64()
	if off < 32 || int(off)+32 > len(raw) {
		return "", fmt.Errorf("string offset out of range: %d (data len %d)", off, len(raw))
	}
	length := int(new(big.Int).SetBytes(raw[off : off+32]).Int64())
	if int(off)+32+int(length) > len(raw) {
		return "", fmt.Errorf("string length out of range: %d", length)
	}
	return string(raw[int(off)+32 : int(off)+32+int(length)]), nil
}

// ComputeContractAddress computes the deterministic address a contract will
// receive when deployed by `deployer` at the given nonce (CREATE rule):
// keccak256(rlp([deployer, nonce]))[12:].
func ComputeContractAddress(deployer string, nonce uint64) string {
	addrB, _ := hex.DecodeString(strings.TrimPrefix(strings.TrimPrefix(deployer, "0x"), "0X"))
	var to [20]byte
	copy(to[:], addrB)
	item := rlpEncodeBytes(to[:])
	itemNonce := rlpEncodeBytes(encodeBigEndian(nonce))
	payload := rlpEncodeList([][]byte{item, itemNonce})
	h := Keccak256(payload)
	return "0x" + hex.EncodeToString(h[12:])
}
