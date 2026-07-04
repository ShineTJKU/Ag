package besu

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"

	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// ---------------------------------------------------------------------------
// ABI type system (minimal subset for AegisDrive registry contracts)
// ---------------------------------------------------------------------------

// ArgType identifies the ABI type of a single argument.
type ArgType int

const (
	TypeString ArgType = iota // dynamic
	TypeUint256               // static, 32 bytes
	TypeBool                  // static, 32 bytes
	TypeAddress               // static, 32 bytes (20 bytes right-padded)
	TypeBytes32               // static, 32 bytes
)

// ABIArg represents a single ABI-encoded argument.
type ABIArg struct {
	Type  ArgType
	Value interface{} // string, *big.Int, bool, [32]byte, or string (hex for address/bytes32)
}

// IsDynamic returns true for types that use head/tail encoding.
func (a ABIArg) IsDynamic() bool {
	return a.Type == TypeString
}

// ---------------------------------------------------------------------------
// Function selector
// ---------------------------------------------------------------------------

// FunctionSelector returns the first 4 bytes of keccak256(signature).
func FunctionSelector(signature string) []byte {
	hash := appcrypto.Keccak256([]byte(signature))
	return hash[:4]
}

// ---------------------------------------------------------------------------
// Single-word encoders (32 bytes each)
// ---------------------------------------------------------------------------

// encodeUint256 encodes a *big.Int as a 32-byte big-endian word.
func encodeUint256(val *big.Int) ([]byte, error) {
	word := make([]byte, 32)
	if val == nil {
		return word, nil
	}
	if val.Sign() < 0 {
		return nil, fmt.Errorf("negative uint256 not supported")
	}
	b := val.Bytes()
	if len(b) > 32 {
		return nil, fmt.Errorf("uint256 overflow: %d bytes", len(b))
	}
	copy(word[32-len(b):], b)
	return word, nil
}

// encodeBool encodes a bool as a 32-byte word (0 or 1).
func encodeBool(val bool) []byte {
	word := make([]byte, 32)
	if val {
		word[31] = 1
	}
	return word
}

// encodeAddress encodes a hex address string as a 32-byte word (right-padded).
func encodeAddress(addr string) ([]byte, error) {
	word := make([]byte, 32)
	addr = strings.TrimPrefix(addr, "0x")
	b, err := hex.DecodeString(addr)
	if err != nil {
		return nil, fmt.Errorf("invalid address hex: %w", err)
	}
	if len(b) != 20 {
		return nil, fmt.Errorf("address must be 20 bytes, got %d", len(b))
	}
	copy(word[12:], b) // ABI: address is uint160, right-aligned with 12 leading zeros
	return word, nil
}

// encodeBytes32 encodes a hex string or raw bytes as a 32-byte word.
func encodeBytes32(val string) ([]byte, error) {
	word := make([]byte, 32)
	val = strings.TrimPrefix(val, "0x")
	b, err := hex.DecodeString(val)
	if err != nil {
		return nil, fmt.Errorf("invalid bytes32 hex: %w", err)
	}
	if len(b) > 32 {
		return nil, fmt.Errorf("bytes32 overflow: %d bytes", len(b))
	}
	copy(word[32-len(b):], b)
	return word, nil
}

// encodeBytes32FromHash takes a raw 32-byte hash and returns it as-is.
func encodeBytes32FromHash(hash []byte) ([]byte, error) {
	if len(hash) != 32 {
		return nil, fmt.Errorf("hash must be 32 bytes, got %d", len(hash))
	}
	result := make([]byte, 32)
	copy(result, hash)
	return result, nil
}

// ---------------------------------------------------------------------------
// Dynamic type encoding
// ---------------------------------------------------------------------------

// encodeStringData encodes a string as ABI dynamic data: 32-byte length prefix
// followed by the string bytes right-padded to a multiple of 32.
func encodeStringData(s string) []byte {
	data := []byte(s)
	lengthWord := make([]byte, 32)
	length := new(big.Int).SetInt64(int64(len(data)))
	lb := length.Bytes()
	copy(lengthWord[32-len(lb):], lb)

	// Pad data to multiple of 32.
	paddedLen := (len(data) + 31) / 32 * 32
	if paddedLen == 0 {
		paddedLen = 32 // ensure at least one word even for empty string? No — empty string still has length 0 + 0 data words
		paddedLen = 0
	}
	paddedData := make([]byte, paddedLen)
	copy(paddedData, data)

	return append(lengthWord, paddedData...)
}

// ---------------------------------------------------------------------------
// PackCall — encode a complete function call (selector + args)
// ---------------------------------------------------------------------------

// PackCall encodes a contract function call: 4-byte selector + ABI-encoded args.
// signature should be the canonical Solidity signature, e.g.
// "registerEntity(string,string,string,string,string,uint256,uint256,uint256,uint256)".
func PackCall(signature string, args ...ABIArg) ([]byte, error) {
	selector := FunctionSelector(signature)

	// Build head and tail sections.
	numArgs := len(args)
	headSize := numArgs * 32
	var head []byte
	var tail []byte
	tailOffset := headSize

	for _, arg := range args {
		switch arg.Type {
		case TypeString:
			s, ok := arg.Value.(string)
			if !ok {
				return nil, fmt.Errorf("TypeString expects string value, got %T", arg.Value)
			}
			// Head: offset (uint256 pointing to tail position)
			offsetWord, err := encodeUint256(big.NewInt(int64(tailOffset)))
			if err != nil {
				return nil, err
			}
			head = append(head, offsetWord...)
			// Tail: length + data
			encoded := encodeStringData(s)
			tail = append(tail, encoded...)
			tailOffset += len(encoded)

		case TypeUint256:
			val, ok := arg.Value.(*big.Int)
			if !ok {
				// Also accept int64
				if n, ok2 := arg.Value.(int64); ok2 {
					val = big.NewInt(n)
				} else {
					return nil, fmt.Errorf("TypeUint256 expects *big.Int or int64, got %T", arg.Value)
				}
			}
			word, err := encodeUint256(val)
			if err != nil {
				return nil, err
			}
			head = append(head, word...)

		case TypeBool:
			b, ok := arg.Value.(bool)
			if !ok {
				return nil, fmt.Errorf("TypeBool expects bool, got %T", arg.Value)
			}
			head = append(head, encodeBool(b)...)

		case TypeAddress:
			addr, ok := arg.Value.(string)
			if !ok {
				return nil, fmt.Errorf("TypeAddress expects string, got %T", arg.Value)
			}
			word, err := encodeAddress(addr)
			if err != nil {
				return nil, err
			}
			head = append(head, word...)

		case TypeBytes32:
			// Accept either string (hex) or []byte (raw hash)
			if s, ok := arg.Value.(string); ok {
				word, err := encodeBytes32(s)
				if err != nil {
					return nil, err
				}
				head = append(head, word...)
			} else if b, ok := arg.Value.([]byte); ok {
				word, err := encodeBytes32FromHash(b)
				if err != nil {
					return nil, err
				}
				head = append(head, word...)
			} else {
				return nil, fmt.Errorf("TypeBytes32 expects string or []byte, got %T", arg.Value)
			}

		default:
			return nil, fmt.Errorf("unsupported arg type: %d", arg.Type)
		}
	}

	return append(selector, append(head, tail...)...), nil
}

// ---------------------------------------------------------------------------
// ABI decoding helpers (for eth_call results)
// ---------------------------------------------------------------------------

// DecodeUint256 reads a uint256 from a hex-encoded word at the given byte offset.
func DecodeUint256(hexData string, byteOffset int) (*big.Int, error) {
	data, err := hexDecode(hexData)
	if err != nil {
		return nil, err
	}
	if byteOffset+32 > len(data) {
		return nil, fmt.Errorf("offset %d out of range (data len %d)", byteOffset, len(data))
	}
	return new(big.Int).SetBytes(data[byteOffset : byteOffset+32]), nil
}

// DecodeBool reads a bool from a hex-encoded word at the given byte offset.
func DecodeBool(hexData string, byteOffset int) (bool, error) {
	data, err := hexDecode(hexData)
	if err != nil {
		return false, err
	}
	if byteOffset+32 > len(data) {
		return false, fmt.Errorf("offset %d out of range (data len %d)", byteOffset, len(data))
	}
	return data[byteOffset+31] != 0, nil
}

// DecodeString reads a dynamic string from ABI-encoded data.
// wordOffset is the byte offset of the offset word (which points to the string data).
func DecodeString(hexData string, wordOffset int) (string, error) {
	data, err := hexDecode(hexData)
	if err != nil {
		return "", err
	}
	if wordOffset+32 > len(data) {
		return "", fmt.Errorf("word offset %d out of range", wordOffset)
	}
	// Read the offset value (where the string data actually starts).
	dataOffset := new(big.Int).SetBytes(data[wordOffset : wordOffset+32]).Int64()
	if int(dataOffset)+32 > len(data) {
		return "", fmt.Errorf("string data offset %d out of range", dataOffset)
	}
	// Read the string length.
	strLen := new(big.Int).SetBytes(data[dataOffset : dataOffset+32]).Int64()
	if int(dataOffset)+32+int(strLen) > len(data) {
		return "", fmt.Errorf("string length %d exceeds data bounds", strLen)
	}
	// Read the string bytes.
	return string(data[int(dataOffset)+32 : int(dataOffset)+32+int(strLen)]), nil
}

// DecodeBytes32 reads a raw 32-byte value from hex data at the given offset.
func DecodeBytes32(hexData string, byteOffset int) ([]byte, error) {
	data, err := hexDecode(hexData)
	if err != nil {
		return nil, err
	}
	if byteOffset+32 > len(data) {
		return nil, fmt.Errorf("offset %d out of range", byteOffset)
	}
	result := make([]byte, 32)
	copy(result, data[byteOffset:byteOffset+32])
	return result, nil
}

// hexDecode strips optional 0x prefix and decodes hex.
func hexDecode(s string) ([]byte, error) {
	s = strings.TrimPrefix(s, "0x")
	s = strings.TrimPrefix(s, "0X")
	if len(s)%2 != 0 {
		s = "0" + s
	}
	return hex.DecodeString(s)
}

// ---------------------------------------------------------------------------
// Convenience: role hash computation
// ---------------------------------------------------------------------------

// RoleHash computes keccak256(roleName) and returns it as a hex string.
func RoleHash(roleName string) string {
	hash := appcrypto.Keccak256([]byte(roleName))
	return "0x" + hex.EncodeToString(hash)
}

// RoleHashBytes returns keccak256(roleName) as raw 32 bytes.
func RoleHashBytes(roleName string) []byte {
	return appcrypto.Keccak256([]byte(roleName))
}
