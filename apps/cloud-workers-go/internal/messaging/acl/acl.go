// Package acl generates broker ACL rules for the AegisDrive Topic
// Namespace V1 (ADR-016 §3, docs/architecture/VEHICLE_CLOUD_PROTOCOL_BOUNDARY.md §3).
//
// ACLs provide transport isolation ONLY. Final authorization is performed by
// the unified Authority Engine (ADR-017). The generator is used to produce
// broker configuration (e.g. Mosquitto acl_file) and to validate that a
// concrete client/topic pair is within the vehicle's allowed scope.
package acl

import (
	"fmt"
	"strings"

	"aegisdrive/cloud-workers-go/internal/messaging/topics"
)

// VehicleACL describes the frozen per-vehicle publish/subscribe scope.
type VehicleACL struct {
	VehicleID string
	// Publish is the set of topic patterns the vehicle may publish to.
	Publish []string
	// Subscribe is the set of topic patterns the vehicle may subscribe to.
	Subscribe []string
}

// PublishPatterns returns the exact publish topic for each vehicle→cloud kind.
func PublishPatterns(vehicleID string) []string {
	// 8 vehicle→cloud kinds; VehicleTopic always succeeds for registered kinds.
	var out []string
	for _, k := range []topics.Kind{
		topics.KindTelemetry,
		topics.KindPresence,
		topics.KindEventRisk,
		topics.KindEventSecurity,
		topics.KindV2XEvidence,
		topics.KindCommandResult,
		topics.KindOTAProgress,
		topics.KindOTAResult,
	} {
		if t, err := topics.VehicleTopic(vehicleID, k); err == nil {
			out = append(out, t)
		}
	}
	return out
}

// SubscribePatterns returns the exact subscribe topic for each cloud→vehicle kind.
func SubscribePatterns(vehicleID string) []string {
	var out []string
	for _, k := range []topics.Kind{
		topics.KindCommandRequest,
		topics.KindOTANotify,
		topics.KindPolicyUpdate,
		topics.KindCredentialsRevoke,
		topics.KindDigitalKeyNotify,
	} {
		if t, err := topics.VehicleTopic(vehicleID, k); err == nil {
			out = append(out, t)
		}
	}
	return out
}

// ForVehicle builds the frozen ACL scope for a vehicle.
func ForVehicle(vehicleID string) VehicleACL {
	return VehicleACL{
		VehicleID: vehicleID,
		Publish:   PublishPatterns(vehicleID),
		Subscribe: SubscribePatterns(vehicleID),
	}
}

// MosquittoACL renders the Mosquitto acl_file fragment for one vehicle
// (ACL v2 syntax, topic patterns only; the acl_file must also carry the
// anonymous-deny / pattern rules from the boundary doc).
func MosquittoACL(vehicleID string) string {
	acl := ForVehicle(vehicleID)
	var b strings.Builder
	fmt.Fprintf(&b, "# Vehicle %s — transport isolation (ACL), authority still enforced by Authority Engine\n", vehicleID)
	for _, p := range acl.Publish {
		fmt.Fprintf(&b, "topic write %s\n", p)
	}
	for _, s := range acl.Subscribe {
		fmt.Fprintf(&b, "topic read %s\n", s)
	}
	// Explicit deny of every other vehicle's namespace is enforced by the
	// per-client username pattern in mosquitto.conf (user_%s); the generator
	// only emits the allowed scope for THIS vehicle.
	return b.String()
}

// AuthorizeTopic is the transport-scope check: reports whether clientID (a
// MQTT client bound to vehicleID per VehicleMessagingIdentity) may publish or
// subscribe to topic under ACL v1. It does NOT replace Authority Engine.
func AuthorizeTopic(clientID, vehicleID, topic string, write bool) (bool, error) {
	// Client identity binding: MQTT client_id is vehicle-scoped (TASK-050).
	// The full binding (TLS cert ↔ client_id ↔ vehicle_id ↔ KERI AID) is
	// validated by the authority layer in M2.
	if clientID != "vehicle_"+vehicleID {
		return false, fmt.Errorf("acl: client_id %q not bound to vehicle %q", clientID, vehicleID)
	}
	topicVehicle, kind, err := topics.ParseVehicleTopic(topic)
	if err != nil {
		return false, err
	}
	// ADR-016 §3.1: the vehicle_id inside the topic MUST equal the bound
	// vehicle_id. Never trust a topic that claims another vehicle.
	if topicVehicle != vehicleID {
		return false, fmt.Errorf("acl: topic vehicle %q != bound vehicle %q", topicVehicle, vehicleID)
	}
	spec, err := topics.For(kind)
	if err != nil {
		return false, err
	}
	allowed := false
	switch spec.Direction {
	case topics.VehicleToCloud:
		allowed = write
	case topics.CloudToVehicle:
		allowed = !write
	}
	return allowed, nil
}
