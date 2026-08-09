package presentation

import (
	"errors"
	"strings"
	"time"
)

const GatewaySource = "gateway-v2"

type Connectivity string
const (
	ConnectivityOnline Connectivity = "ONLINE"
	ConnectivityOffline Connectivity = "OFFLINE"
	ConnectivityStale Connectivity = "STALE"
)
type VehicleSignals struct { SpeedKPH float64 `json:"speed_kph"`; Gear string `json:"gear"`; BatteryPct float64 `json:"battery_pct"` }
type OperationEvent struct { OperationID string `json:"operation_id"`; Domain string `json:"domain"`; State string `json:"state"`; ObservedAt int64 `json:"observed_at"`; ReceiptID string `json:"receipt_id,omitempty"` }
type GatewayInput struct { GatewayID string; ObservedAt time.Time; Connectivity Connectivity; Signals VehicleSignals; Events []OperationEvent; Source string }
type Snapshot struct { GatewayID string `json:"gateway_id"`; Source string `json:"source"`; ObservedAt int64 `json:"observed_at"`; Connectivity Connectivity `json:"connectivity"`; Signals VehicleSignals `json:"signals"`; Events []OperationEvent `json:"events"`; Interactive bool `json:"interactive"`; TerminalVerified bool `json:"terminal_verified"` }

func BuildSnapshot(in GatewayInput, now time.Time) Snapshot {
	s := Snapshot{GatewayID: in.GatewayID, Source: GatewaySource, ObservedAt: in.ObservedAt.Unix(), Connectivity: in.Connectivity, Signals: in.Signals, Events: append([]OperationEvent(nil), in.Events...)}
	if in.Source != GatewaySource { s.Connectivity = ConnectivityStale }
	if s.ObservedAt <= 0 || now.Unix()-s.ObservedAt > 30 { s.Connectivity = ConnectivityStale }
	s.Interactive = IsParked(in.Signals)
	for _, event := range s.Events { if (event.State == "ANCHORED" || event.State == "SETTLED" || event.State == "TRANSITIONED") && event.ReceiptID == "" { s.TerminalVerified = false; return s } }
	if len(s.Events) > 0 { s.TerminalVerified = true }
	return s
}

func IsParked(signals VehicleSignals) bool { return signals.SpeedKPH <= 0.5 && (strings.EqualFold(signals.Gear,"P") || strings.EqualFold(signals.Gear,"N") || signals.Gear == "") }
func CanInteract(s Snapshot) bool { return s.Interactive && s.Connectivity == ConnectivityOnline }
func ValidateSnapshot(s Snapshot) error { if s.Source != GatewaySource { return errors.New("presentation: non-gateway source") }; if s.Connectivity == ConnectivityStale || s.Connectivity == ConnectivityOffline { if s.TerminalVerified { return errors.New("presentation: stale/offline terminal state") } }; if s.GatewayID == "" { return errors.New("presentation: gateway id required") }; return nil }
