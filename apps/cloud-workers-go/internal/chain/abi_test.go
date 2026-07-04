package chain

import (
	"encoding/hex"
	"math/big"
	"strings"
	"testing"
)

// TestAbiConstants verifies the view function signatures are defined.
func TestAbiConstants(t *testing.T) {
	if SigGetBatch != "getBatch(string)" {
		t.Errorf("SigGetBatch = %q, want %q", SigGetBatch, "getBatch(string)")
	}
	if SigVerifyBatchExists != "verifyBatchExists(string,string)" {
		t.Errorf("SigVerifyBatchExists = %q, want %q", SigVerifyBatchExists, "verifyBatchExists(string,string)")
	}
}

// TestDecodeBoolResult covers the bool decoder used by verifyBatchExists.
func TestDecodeBoolResult(t *testing.T) {
	cases := []struct {
		name    string
		hex     string
		want    bool
		wantErr bool
	}{
		{"true", "0x" + strings.Repeat("00", 31) + "01", true, false},
		{"false", "0x" + strings.Repeat("00", 32), false, false},
		{"no 0x prefix", strings.Repeat("00", 31) + "01", true, false},
		{"too short", "0x0000", false, true},
		{"empty", "", false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := decodeBoolResult(c.hex)
			if c.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if got != c.want {
				t.Errorf("decodeBoolResult(%q) = %v, want %v", c.hex, got, c.want)
			}
		})
	}
}

// TestDecodeStringAtOffset verifies extracting an ABI-encoded string at a
// given byte offset within a tuple's encoded data.
func TestDecodeStringAtOffset(t *testing.T) {
	// Build a synthetic tail: length=11 ("hello world") + length=5 ("world")
	hello := []byte("hello world")
	world := []byte("world")
	tail := make([]byte, 0, 64+64)
	// first string: 32-byte length + 32-byte padded data
	tail = append(tail, encodeUint256Bytes(uint64(len(hello)))...)
	tail = append(tail, padTo32(hello)...)
	// second string
	tail = append(tail, encodeUint256Bytes(uint64(len(world)))...)
	tail = append(tail, padTo32(world)...)

	// Decode first string at offset 0
	s, err := decodeStringAtOffset(tail, 0)
	if err != nil {
		t.Fatalf("decodeStringAtOffset(0): %v", err)
	}
	if s != "hello world" {
		t.Errorf("got %q, want %q", s, "hello world")
	}
	// Decode second string at offset 64 (after first 32+32 bytes)
	s2, err := decodeStringAtOffset(tail, 64)
	if err != nil {
		t.Fatalf("decodeStringAtOffset(64): %v", err)
	}
	if s2 != "world" {
		t.Errorf("got %q, want %q", s2, "world")
	}
	// Out-of-range offset
	_, err = decodeStringAtOffset(tail, len(tail)+100)
	if err == nil {
		t.Errorf("expected error for out-of-range offset")
	}
	// Bogus length (point to a slot whose value is huge)
	bogus := encodeUint256Bytes(1 << 60) // length = 2^60
	_, err = decodeStringAtOffset(bogus, 0)
	if err == nil {
		t.Errorf("expected length-out-of-range error")
	}
}

// TestDecodeEvidenceBatchTupleFirstTwoStrings uses a golden hex vector
// captured from the live Besu node to verify that the GetBatchOnChain decoder
// correctly extracts the first two string fields (batchId, merkleRoot) from
// the EvidenceBatch struct.
//
// This is a static unit test — no live Besu required. The hex below is the
// real eth_call result for batchId="BATCH-1783152559510010688-evidence-worker"
// anchored on the AegisDrive Besu QBFS testnet, with merkleRoot
// "9587e12819df4497cbab51a8669248e70413c77fe780799aca28cf2417ee8f9d".
func TestDecodeEvidenceBatchTupleFirstTwoStrings(t *testing.T) {
	// Truncated golden hex containing the outer offset word + struct head
	// (first 14 slots = 448 bytes) + the first two string entries in the tail
	// (batchId at offset 0x1c0, merkleRoot at offset 0x220).
	//
	// Layout:
	//   byte [   0:  32] = 0x20 (outer offset to struct encoding)
	//   byte [  32:  64] = 0x1c0 = 448 (batchId offset, relative to struct start)
	//   byte [  64:  96] = 0x220 = 544 (merkleRoot offset, relative to struct start)
	//   ...
	//   byte [ 480: 512] = 0x29 = 41 (batchId length)
	//   byte [ 512: 576] = "BATCH-1783152559510010688-evidence-worker" padded
	//   byte [ 576: 608] = 0x40 = 64 (merkleRoot length)
	//   byte [ 608: 672] = merkleRoot hex string (64 ASCII chars)
	goldenHex := "0000000000000000000000000000000000000000000000000000000000000020" +
		"00000000000000000000000000000000000000000000000000000000000001c0" +
		"0000000000000000000000000000000000000000000000000000000000000220" +
		"0000000000000000000000000000000000000000000000000000000000000280" +
		"00000000000000000000000000000000000000000000000000000000000002e0" +
		"0000000000000000000000000000000000000000000000000000000000000340" +
		"0000000000000000000000000000000000000000000000000000000000000007" +
		"0000000000000000000000000000000000000000000000000000000000000007" +
		"0000000000000000000000000000000000000000000000000000000000000001" +
		"00000000000000000000000000000000000000000000000000000000000003a0" +
		"000000000000000000000000000000000000000000000000000000006a48bfaf" + // startTime = 1783152559
		"000000000000000000000000000000000000000000000000000000006a48bfaf" + // endTime = 1783152559
		"0000000000000000000000000000000000000000000000000000000000000000" +
		"00000000000000000000000000000000000000000000000000000000000003e0" +
		"000000000000000000000000000000000000000000000000000000006a48bfb0" + // timestamp = 1783152560
		// tail: batchId
		"0000000000000000000000000000000000000000000000000000000000000029" + // length = 41
		"42415443482d313738333135323535393531303031303638382d65766964656e" + // batchId[0:32]
		"63652d776f726b65720000000000000000000000000000000000000000000000" + // batchId[32:41] + padding
		// tail: merkleRoot
		"0000000000000000000000000000000000000000000000000000000000000040" + // length = 64
		"3935383765313238313964663434393763626162353161383636393234386537" + // merkleRoot[0:32]
		"3034313363373766653738303739396163613238636632343137656538663964" // merkleRoot[32:64]

	data, err := hex.DecodeString(goldenHex)
	if err != nil {
		t.Fatalf("decode golden hex: %v", err)
	}

	// Verify outer offset
	outerOffset := int(bytesToBigInt(data[0:32]).Int64())
	if outerOffset != 32 {
		t.Fatalf("outer offset = %d, want 32", outerOffset)
	}

	structData := data[32:]
	// Field 1 (merkleRoot) head slot at struct bytes [32:64]
	merkleOffset := int(bytesToBigInt(structData[32:64]).Int64())
	if merkleOffset != 544 {
		t.Errorf("merkleRoot offset = %d, want 544", merkleOffset)
	}
	merkleRoot, err := decodeStringAtOffset(structData, merkleOffset)
	if err != nil {
		t.Fatalf("decode merkleRoot: %v", err)
	}
	wantRoot := "9587e12819df4497cbab51a8669248e70413c77fe780799aca28cf2417ee8f9d"
	if merkleRoot != wantRoot {
		t.Errorf("merkleRoot = %q, want %q", merkleRoot, wantRoot)
	}

	// Field 0 (batchId) head slot at struct bytes [0:32]
	batchIDOffset := int(bytesToBigInt(structData[0:32]).Int64())
	if batchIDOffset != 448 {
		t.Errorf("batchId offset = %d, want 448", batchIDOffset)
	}
	batchID, err := decodeStringAtOffset(structData, batchIDOffset)
	if err != nil {
		t.Fatalf("decode batchId: %v", err)
	}
	wantBatchID := "BATCH-1783152559510010688-evidence-worker"
	if batchID != wantBatchID {
		t.Errorf("batchId = %q, want %q", batchID, wantBatchID)
	}
}

// encodeUint256Bytes returns a 32-byte big-endian word for the given uint64.
func encodeUint256Bytes(v uint64) []byte {
	word := make([]byte, 32)
	for i := 0; i < 8; i++ {
		word[31-i] = byte(v >> (8 * i))
	}
	return word
}

// padTo32 right-pads data with zero bytes to a multiple of 32.
func padTo32(data []byte) []byte {
	paddedLen := ((len(data) + 31) / 32) * 32
	out := make([]byte, paddedLen)
	copy(out, data)
	return out
}

// bytesToBigInt returns a *big.Int from a big-endian byte slice.
func bytesToBigInt(b []byte) *big.Int {
	return new(big.Int).SetBytes(b)
}

var _ = big.NewInt // ensure math/big is used
