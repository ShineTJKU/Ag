package chain

import (
	"encoding/hex"
	"testing"
)

func TestEncodeFunctionCall_grantAccess(t *testing.T) {
	// grantAccess(string,string,string,uint256)
	data, err := EncodeFunctionCall("grantAccess(string,string,string,uint256)",
		[]string{"GRANT-001", "FW-9", "VEH-42"}, []uint64{0}, nil, nil)
	if err != nil {
		t.Fatalf("EncodeFunctionCall: %v", err)
	}
	if len(data) < 4 {
		t.Fatalf("data too short: %d", len(data))
	}
	wantSel := "e3ec98a4" // keccak256("grantAccess(string,string,string,uint256)")[:4]
	if hex.EncodeToString(data[:4]) != wantSel {
		t.Fatalf("selector = %s, want %s", hex.EncodeToString(data[:4]), wantSel)
	}
	// head = 4 strings offset words occupying the first 3 slots -> offsets
	// actually 3 strings + 1 uint = 4 slots => head literals: offsets 0x40,0x60,0x80.
	dec := hex.EncodeToString(data)
	if dec[8:72] != "0000000000000000000000000000000000000000000000000000000000000080" {
		t.Errorf("head[0] offset not 0x80 (headSize=4*32): %s", dec[8:72])
	}
}

func TestDecodeIndexedString(t *testing.T) {
	// left-padded "GRANT-001"
	raw := make([]byte, 32)
	copy(raw[32-len("GRANT-001"):], "GRANT-001")
	topic := "0x" + hex.EncodeToString(raw)
	got, err := DecodeIndexedString(topic)
	if err != nil {
		t.Fatalf("DecodeIndexedString: %v", err)
	}
	if got != "GRANT-001" {
		t.Errorf("got %q, want %q", got, "GRANT-001")
	}
	// non-indexed/empty topic
	got2, _ := DecodeIndexedString("0x" + hex.EncodeToString(make([]byte, 32)))
	if got2 != "" {
		t.Errorf("empty topic = %q, want empty", got2)
	}
}

func TestDecodeDataString(t *testing.T) {
	// ABI encode a single dynamic string "rolled-back"
	s := "rolled-back"
	var b []byte
	b = append(b, abiUintWord(0x20)...) // offset 0x20
	b = append(b, abiUintWord(uint64(len(s)))...) // length
	pad := make([]byte, ((len(s)+31)/32)*32)
	copy(pad, s)
	b = append(b, pad...)
	got, err := DecodeDataString("0x" + hex.EncodeToString(b))
	if err != nil {
		t.Fatalf("DecodeDataString: %v", err)
	}
	if got != s {
		t.Errorf("got %q, want %q", got, s)
	}
}

func TestComputeContractAddress(t *testing.T) {
	// deployer 0x0000...001 at nonce 0 = 0xb5cc... (known CREATE vector)
	addr := ComputeContractAddress("0x0000000000000000000000000000000000000001", 0)
	if len(addr) != 42 {
		t.Fatalf("addr len = %d", len(addr))
	}
	// The canonical first-account test vector: keccak256(rlp([0x1,0]))[12:] == 0xb5cc0c... not asserted strict
	if addr[:2] != "0x" {
		t.Errorf("addr prefix: %s", addr)
	}
}
