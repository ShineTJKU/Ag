package projectioningest

import (
	"bytes"
	"context"
	"encoding/hex"
	"testing"

	"aegisdrive/cloud-workers-go/internal/chain"
	"aegisdrive/cloud-workers-go/internal/projection"
)

func padIndexed(s string) string {
	raw := make([]byte, 32)
	copy(raw[32-len(s):], s)
	return "0x" + hex.EncodeToString(raw)
}

func chainWord(n uint64) []byte {
	w := make([]byte, 32)
	for i := 0; i < 8; i++ {
		w[31-i] = byte(n >> (8 * i))
	}
	return w
}

func encodeSingleString(v string) string {
	out := chainWord(0x20)
	out = append(out, chainWord(uint64(len(v)))...)
	pad := make([]byte, ((len(v)+31)/32)*32)
	copy(pad, v)
	out = append(out, pad...)
	return "0x" + hex.EncodeToString(out)
}

func TestRoutAccessRegistryEvent_Revoked(t *testing.T) {
	log := chain.LogEntry{
		Address:         "0xAbC1230000000000000000000000000000000000",
		Topics:          []string{chain.LogKeccak256Topic(SigAccessRevoked), padIndexed("GRANT-REV-7")},
		Data:            encodeSingleString("key-compromised"),
		BlockNumber:     "0x64",
		TransactionHash: "0xdead",
		LogIndex:        "0x0",
	}
	ev, err := RoutAccessRegistryEvent(context.Background(), 20261209, log)
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	if ev.Domain != projection.DomainFoundation {
		t.Errorf("domain = %s, want foundation", ev.Domain)
	}
	if ev.EventType != "CAPABILITY_REVOKED" {
		t.Errorf("event = %s, want CAPABILITY_REVOKED", ev.EventType)
	}
	// Subject is the canonical keccak-256 topic identity (indexed string).
	if ev.SubjectID != log.Topics[1] {
		t.Errorf("subject = %s, want %s", ev.SubjectID, log.Topics[1])
	}
	if !bytes.Contains(ev.Payload, []byte("key-compromised")) {
		t.Errorf("payload missing reason: %s", ev.Payload)
	}
}

func TestRoutAccessRegistryEvent_Granted(t *testing.T) {
	log := chain.LogEntry{
		Address: "0xAbC1230000000000000000000000000000000000",
		Topics:  []string{chain.LogKeccak256Topic(SigAccessGranted), padIndexed("GRANT-ACT-1")},
		Data:    encodeSingleString("FW"),
	}
	ev, err := RoutAccessRegistryEvent(context.Background(), 20261209, log)
	if err != nil {
		t.Fatalf("router: %v", err)
	}
	if ev.EventType != "CAPABILITY_GRANTED" || ev.SubjectID != log.Topics[1] {
		t.Errorf("unexpected granted event: %+v", ev)
	}
}

func TestRoutAccessRegistryEvent_UnknownTopicFailClosed(t *testing.T) {
	log := chain.LogEntry{
		Address: "0xaa",
		Topics:  []string{"0x" + hex.EncodeToString(make([]byte, 32))},
	}
	if _, err := RoutAccessRegistryEvent(context.Background(), 1, log); err == nil {
		t.Fatalf("expected error for unknown topic, got nil")
	}
}

func TestRoutAccessRegistryEvent_MissingTopicsFailClosed(t *testing.T) {
	log := chain.LogEntry{Address: "0xaa"}
	if _, err := RoutAccessRegistryEvent(context.Background(), 1, log); err == nil {
		t.Fatalf("expected error for empty topics, got nil")
	}
}