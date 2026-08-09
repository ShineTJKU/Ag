package presentation

import (
	"testing"
	"time"
)

func TestDrivingModeRestrictsInteractionAndSnapshotIsGatewaySourced(t *testing.T){now:=time.Unix(1_700_000_000,0);s:=BuildSnapshot(GatewayInput{GatewayID:"gw-1",Source:GatewaySource,ObservedAt:now,Connectivity:ConnectivityOnline,Signals:VehicleSignals{SpeedKPH:42,Gear:"D"}},now);if s.Interactive||CanInteract(s){t.Fatalf("driving snapshot must be restricted: %+v",s)};if err:=ValidateSnapshot(s);err!=nil{t.Fatal(err)}}
func TestParkedSnapshotAllowsReadOnlyControlAndTimeline(t *testing.T){now:=time.Unix(1_700_000_000,0);s:=BuildSnapshot(GatewayInput{GatewayID:"gw-1",Source:GatewaySource,ObservedAt:now,Connectivity:ConnectivityOnline,Signals:VehicleSignals{SpeedKPH:0,Gear:"P",BatteryPct:88},Events:[]OperationEvent{{OperationID:"op-1",Domain:"OTA",State:"SETTLED",ObservedAt:now.Unix(),ReceiptID:"r-1"}}},now);if !s.Interactive||!CanInteract(s)||!s.TerminalVerified{t.Fatalf("parked snapshot=%+v",s)}}
func TestStaleOfflineAndUnverifiedCannotShowGreen(t *testing.T){now:=time.Unix(1_700_000_100,0);s:=BuildSnapshot(GatewayInput{GatewayID:"gw-1",Source:GatewaySource,ObservedAt:time.Unix(1_700_000_000,0),Connectivity:ConnectivityOffline,Signals:VehicleSignals{Gear:"P"},Events:[]OperationEvent{{OperationID:"op-1",State:"ANCHORED"}}},now);if s.Connectivity!=ConnectivityStale||s.TerminalVerified{t.Fatalf("stale snapshot=%+v",s)};if err:=ValidateSnapshot(s);err!=nil{t.Fatal(err)}}
