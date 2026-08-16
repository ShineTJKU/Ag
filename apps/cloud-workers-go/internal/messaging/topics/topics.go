// Package topics freezes the AegisDrive Vehicle-Cloud Topic Namespace V1.
//
// Source of truth: docs/architecture/VEHICLE_CLOUD_PROTOCOL_BOUNDARY.md §2
// (ADR-016, CR-16). The root is:
//
//	aegisdrive/v1/vehicles/{vehicle_id}/...
//
// Any new topic MUST be registered here first (governed by CR-16); ad-hoc
// topic strings anywhere else are a protocol violation.
package topics

import (
	"errors"
	"fmt"
	"strings"
)

// Root is the frozen V1 topic namespace root.
const Root = "aegisdrive/v1/vehicles"

// Direction of a message flow relative to the vehicle.
type Direction int

const (
	// VehicleToCloud: vehicle publishes, cloud subscribes.
	VehicleToCloud Direction = iota
	// CloudToVehicle: cloud publishes, vehicle subscribes.
	CloudToVehicle
)

// Kind identifies one of the 13 frozen V1 message kinds.
type Kind string

const (
	// Vehicle → Cloud (8)
	KindTelemetry        Kind = "telemetry"
	KindPresence         Kind = "presence"
	KindEventRisk        Kind = "events/risk"
	KindEventSecurity    Kind = "events/security"
	KindV2XEvidence      Kind = "v2x/evidence"
	KindCommandResult    Kind = "commands/result"
	KindOTAProgress      Kind = "ota/progress"
	KindOTAResult        Kind = "ota/result"

	// Cloud → Vehicle (5)
	KindCommandRequest   Kind = "commands/request"
	KindOTANotify        Kind = "ota/notify"
	KindPolicyUpdate     Kind = "policy/update"
	KindCredentialsRevoke Kind = "credentials/revoke"
	KindDigitalKeyNotify Kind = "digital-key/notify"
)

// Spec describes one frozen topic kind.
type Spec struct {
	Kind      Kind
	Direction Direction
	// MessageType is the canonical message_type value carried in the
	// SignedEnvelopeV1 (ADR-015) that may appear on this topic.
	MessageType string
}

// Registry is the frozen V1 topic table (13 entries).
var Registry = []Spec{
	{Kind: KindTelemetry, Direction: VehicleToCloud, MessageType: "vehicle.telemetry"},
	{Kind: KindPresence, Direction: VehicleToCloud, MessageType: "vehicle.presence"},
	{Kind: KindEventRisk, Direction: VehicleToCloud, MessageType: "vehicle.event.risk"},
	{Kind: KindEventSecurity, Direction: VehicleToCloud, MessageType: "vehicle.event.security"},
	{Kind: KindV2XEvidence, Direction: VehicleToCloud, MessageType: "v2x.evidence"},
	{Kind: KindCommandResult, Direction: VehicleToCloud, MessageType: "command.result"},
	{Kind: KindOTAProgress, Direction: VehicleToCloud, MessageType: "ota.install.progress"},
	{Kind: KindOTAResult, Direction: VehicleToCloud, MessageType: "ota.install.result"},

	{Kind: KindCommandRequest, Direction: CloudToVehicle, MessageType: "command.request"},
	{Kind: KindOTANotify, Direction: CloudToVehicle, MessageType: "ota.install.notify"},
	{Kind: KindPolicyUpdate, Direction: CloudToVehicle, MessageType: "policy.update"},
	{Kind: KindCredentialsRevoke, Direction: CloudToVehicle, MessageType: "credentials.revoke"},
	{Kind: KindDigitalKeyNotify, Direction: CloudToVehicle, MessageType: "digital-key.notify"},
}

// lookup indexes the registry by Kind.
var lookup = func() map[Kind]Spec {
	m := make(map[Kind]Spec, len(Registry))
	for _, s := range Registry {
		m[s.Kind] = s
	}
	return m
}()

// For returns the frozen spec for a kind, or an error for unknown kinds.
func For(k Kind) (Spec, error) {
	s, ok := lookup[k]
	if !ok {
		return Spec{}, fmt.Errorf("topics: unknown kind %q (not in V1 registry)", k)
	}
	return s, nil
}

// VehicleTopic returns the frozen V1 topic for a vehicle and kind.
// The returned topic embeds the raw vehicle_id WITHOUT validation: callers
// MUST validate the envelope/topic/binding consistency separately (ADR-016 §3).
func VehicleTopic(vehicleID string, k Kind) (string, error) {
	s, err := For(k)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%s/%s", Root, vehicleID, s.Kind), nil
}

// ParseVehicleTopic validates a concrete topic string against the V1
// namespace and returns the vehicle_id and kind. It rejects:
//   - topics outside the V1 root
//   - unknown kinds
//   - missing vehicle_id segment
//
// ParseVehicleTopic performs lexical validation only; transport-level
// authorization (TLS identity ↔ vehicle_id ↔ binding) is handled by the
// authority layer (ADR-017).
func ParseVehicleTopic(topic string) (vehicleID string, k Kind, err error) {
	parts := strings.Split(topic, "/")
	// aegisdrive / v1 / vehicles / {id} / rest...
	if len(parts) < 5 || parts[0] != "aegisdrive" || parts[1] != "v1" || parts[2] != "vehicles" {
		return "", "", errors.New("topics: topic outside V1 namespace root")
	}
	vehicleID = parts[3]
	if vehicleID == "" {
		return "", "", errors.New("topics: empty vehicle_id segment")
	}
	kindStr := strings.Join(parts[4:], "/")
	s, ok := lookup[Kind(kindStr)]
	if !ok {
		return "", "", fmt.Errorf("topics: unknown kind %q", kindStr)
	}
	return vehicleID, s.Kind, nil
}

// KindForMessageType returns the topic kind that a message_type may be
// carried on (single-topic-per-message-type rule, ADR-016 §3.2). An error is
// returned when the message_type is not registered or maps to multiple kinds.
func KindForMessageType(messageType string) (Kind, error) {
	var found *Spec
	for i := range Registry {
		if Registry[i].MessageType == messageType {
			if found != nil {
				return "", fmt.Errorf("topics: message_type %q maps to multiple kinds", messageType)
			}
			found = &Registry[i]
		}
	}
	if found == nil {
		return "", fmt.Errorf("topics: message_type %q not registered", messageType)
	}
	return found.Kind, nil
}

// MatchKind reports whether a concrete topic string matches a given kind
// (used by ACL and envelope-topic consistency checks).
func MatchKind(topic string, k Kind) bool {
	_, got, err := ParseVehicleTopic(topic)
	return err == nil && got == k
}
