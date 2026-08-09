package ingress

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTraceDecodeValid(t *testing.T) {
	raw := []byte(`[
		{"timestamp":1785900001,"sender_id":"veh-001","message_type":"BSM","payload":"{\"speed\":12.5}","signature":"sig-abc","position":"31.20,121.50","vehicle_id":"veh-001","gateway_id":"gw-001"},
		{"timestamp":1785900002,"sender_id":"rsu-009","message_type":"SPAT","payload":"{\"phase\":\"G\"}","signature":"","position":"","vehicle_id":"rsu-009","gateway_id":"gw-r9"}
	]`)
	entries, err := DecodeTrace(raw)
	if err != nil {
		t.Fatalf("DecodeTrace: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("want 2 entries, got %d", len(entries))
	}
	e0 := entries[0]
	if e0.Timestamp != 1785900001 || e0.SenderID != "veh-001" || e0.MessageType != "BSM" ||
		e0.Payload != `{"speed":12.5}` || e0.Signature != "sig-abc" || e0.Position != "31.20,121.50" {
		t.Fatalf("entry0 six fields not preserved: %+v", e0)
	}
	if e0.VehicleID != "veh-001" || e0.GatewayID != "gw-001" {
		t.Fatalf("entry0 transport binding not preserved: %+v", e0)
	}
	// Entry1 sender must equal its own vehicle_id (P0-1 binding).
	if entries[1].SenderID != entries[1].VehicleID {
		t.Fatalf("entry1 sender != vehicle: %+v", entries[1])
	}
}

func TestTraceDecodeRejectsMalformed(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"empty input", ""},
		{"not json", "not-json"},
		{"empty array", "[]"},
		{"entry missing timestamp", `[{"sender_id":"a","message_type":"BSM","payload":"p","vehicle_id":"a","gateway_id":"g"}]`},
		{"entry missing sender_id", `[{"timestamp":1,"message_type":"BSM","payload":"p","vehicle_id":"a","gateway_id":"g"}]`},
		{"entry missing message_type", `[{"timestamp":1,"sender_id":"a","payload":"p","vehicle_id":"a","gateway_id":"g"}]`},
		{"entry missing payload", `[{"timestamp":1,"sender_id":"a","message_type":"BSM","vehicle_id":"a","gateway_id":"g"}]`},
		{"entry missing vehicle_id", `[{"timestamp":1,"sender_id":"a","message_type":"BSM","payload":"p","gateway_id":"g"}]`},
		{"entry missing gateway_id", `[{"timestamp":1,"sender_id":"a","message_type":"BSM","payload":"p","vehicle_id":"a"}]`},
		{"timestamp zero", `[{"timestamp":0,"sender_id":"a","message_type":"BSM","payload":"p","vehicle_id":"a","gateway_id":"g"}]`},
		{"sender differs from vehicle (P0-1)", `[{"timestamp":1,"sender_id":"b","message_type":"BSM","payload":"p","vehicle_id":"a","gateway_id":"g"}]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DecodeTrace([]byte(tc.raw)); err == nil {
				t.Fatalf("expected error for %q", tc.name)
			}
		})
	}
}

func TestTraceRejectsNonArray(t *testing.T) {
	if _, err := DecodeTrace([]byte(`{"timestamp":1}`)); err == nil {
		t.Fatal("expected error for a JSON object (not array)")
	}
}

func TestEntryToV2XMessage(t *testing.T) {
	e := TraceEntry{
		Timestamp: 1785900100, SenderID: "veh-002", MessageType: "BSM",
		Payload: `{"speed":8}`, Signature: "captured-sig", Position: "39.9,116.4",
		VehicleID: "veh-002", GatewayID: "gw-002",
	}
	m := e.ToV2XMessage("replay-000001", 1)
	if m.Timestamp != e.Timestamp || m.SenderID != e.SenderID || m.MessageType != e.MessageType ||
		m.Payload != e.Payload || m.Signature != e.Signature || m.Position != e.Position {
		t.Fatalf("six canonical fields not carried: %+v", m)
	}
	if m.VehicleID != "veh-002" || m.GatewayID != "gw-002" {
		t.Fatalf("transport binding not carried: %+v", m)
	}
	if m.SigVerified {
		t.Fatal("SigVerified must be false for a replayed (captured-signature) entry")
	}
	if m.MessageID != "replay-000001" || m.Seq != 1 {
		t.Fatalf("derived stream identity not set: %+v", m)
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "SigVerified") || strings.Contains(string(b), "sigverified") {
		t.Fatalf("SigVerified leaked into wire JSON: %s", string(b))
	}
}
