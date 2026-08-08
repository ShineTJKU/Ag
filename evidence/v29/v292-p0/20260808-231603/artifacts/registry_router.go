package projectioningest

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"aegisdrive/cloud-workers-go/internal/chain"
	"aegisdrive/cloud-workers-go/internal/projection"
)

// OtaAccessGrantRegistry event signatures (Solidity).
const (
	SigAccessGranted = "AccessGranted(string,string,string,uint256)" // indexed grantId + fw + veh + uint
	SigAccessRevoked = "AccessRevoked(string,string)"                 // indexed grantId + reason
)

// RoutAccessRegistryEvent maps a raw OtaAccessGrantRegistry log to a canonical
// projection.ChainEvent. It implements projectioningest.LogRouter.
//
// IMPORTANT (P0-7 live-Besu): Solidity `indexed string` event args are emitted
// as the keccak-256 hash of the plaintext in the topic, NOT the plaintext. So
// the raw grantId is NOT recoverable from a log. We therefore use the topic
// value itself (topics[1]) as the canonical on-chain subject identity:
// keccak256(grantId) is deterministic, so any party (or the projector query)
// can compute it from the known grantId and look up the derived state. Nodes
// that need plaintext must read the Grant struct via a contract view call.
func RoutAccessRegistryEvent(ctx context.Context, chainID uint64, l chain.LogEntry) (projection.ChainEvent, error) {
	if len(l.Topics) == 0 {
		return projection.ChainEvent{}, fmt.Errorf("registry router: log has no topic (tx=%s)", l.TransactionHash)
	}
	switch l.Topics[0] {
	case chain.LogKeccak256Topic(SigAccessRevoked):
		return decodeAccessRevoked(chainID, l)
	case chain.LogKeccak256Topic(SigAccessGranted):
		return decodeAccessGranted(chainID, l)
	default:
		return projection.ChainEvent{}, fmt.Errorf("registry router: unrecognised topic %s", l.Topics[0])
	}
}

func decodeAccessRevoked(chainID uint64, l chain.LogEntry) (projection.ChainEvent, error) {
	if len(l.Topics) < 2 {
		return projection.ChainEvent{}, fmt.Errorf("AccessRevoked: missing indexed grantId topic")
	}
	subj := l.Topics[1] // canonical keccak-256 identity of the grantId
	reason, err := chain.DecodeDataString(l.Data)
	if err != nil {
		return projection.ChainEvent{}, fmt.Errorf("AccessRevoked: decode reason: %w", err)
	}
	payload, _ := json.Marshal(map[string]interface{}{
		"event":    "CAPABILITY_REVOKED",
		"reason":   reason,
		"contract": l.Address,
	})
	return projection.ChainEvent{
		ChainID:         chainID,
		ContractAddress: strings.ToLower(l.Address),
		Domain:          projection.DomainFoundation,
		EventType:       "CAPABILITY_REVOKED",
		SubjectID:       subj,
		Block:           0,
		Payload:         payload,
	}, nil
}

func decodeAccessGranted(chainID uint64, l chain.LogEntry) (projection.ChainEvent, error) {
	if len(l.Topics) < 2 {
		return projection.ChainEvent{}, fmt.Errorf("AccessGranted: missing indexed grantId topic")
	}
	subj := l.Topics[1] // canonical keccak-256 identity of the grantId
	payload, _ := json.Marshal(map[string]interface{}{
		"event":    "CAPABILITY_GRANTED",
		"contract": l.Address,
	})
	return projection.ChainEvent{
		ChainID:         chainID,
		ContractAddress: strings.ToLower(l.Address),
		Domain:          projection.DomainFoundation,
		EventType:       "CAPABILITY_GRANTED",
		SubjectID:       subj,
		Block:           0,
		Payload:         payload,
	}, nil
}

var _ LogRouter = RoutAccessRegistryEvent