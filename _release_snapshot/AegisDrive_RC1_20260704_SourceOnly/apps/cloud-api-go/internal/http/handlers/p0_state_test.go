package handlers

import "testing"

func TestValidReceiptBlockNumberRequiresPositiveBlock(t *testing.T) {
	if _, ok := validReceiptBlockNumber(""); ok {
		t.Fatal("empty block number must not be valid")
	}
	if _, ok := validReceiptBlockNumber("0x0"); ok {
		t.Fatal("zero block number must not be valid")
	}
	if block, ok := validReceiptBlockNumber("0x2a"); !ok || block != 42 {
		t.Fatalf("expected block 42 to be valid, got block=%d ok=%v", block, ok)
	}
}
