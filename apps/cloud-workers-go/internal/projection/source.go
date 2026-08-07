package projection

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
)

// EventSource is the authoritative finalized-event stream that feeds the
// projector. Two production-shaped implementations exist:
//
//   - BesuLogSource: live Besu eth_getLogs ingestion (internal/chain.Client)
//     plus a finality gate; only events from blocks buried >= FinalityDepth
//     under the chain head are offered (fail-closed otherwise).
//   - ArchivedEventSource: a committed archived fixture of finalized events
//     (the "明确归档证据" path when the consortium chain is quiescent). Every
//     event in the archive is marked Finalized at archive time and is replayed
//     deterministically for rebuild.
//
// In both cases the source is authoritative for finality and ordering; the
// projector only persists what a source claims is final.
type EventSource interface {
	// FinalizedEvents returns the ordered authoritative finalized event stream
	// for a rebuild / fresh projection from the source's earliest point.
	FinalizedEvents(ctx context.Context) ([]ChainEvent, error)
	// Name identifies the source (also the projection cursor name).
	Name() string
}

// sortFinalizedEvents returns a deterministic block-ordered copy of the event
// stream: by (block, contract, tx, log_index). Every event in the returned
// slice is Finalized; a non-finalized event yields a descriptive error.
func sortFinalizedEvents(events []ChainEvent) ([]ChainEvent, error) {
	out := make([]ChainEvent, len(events))
	copy(out, events)
	for _, e := range out {
		if !e.Finalized {
			return nil, fmt.Errorf("projection: event source offered non-finalized event: %s", IdempotencyKey(e))
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Block != out[j].Block {
			return out[i].Block < out[j].Block
		}
		if out[i].ContractAddress != out[j].ContractAddress {
			return out[i].ContractAddress < out[j].ContractAddress
		}
		if out[i].TransactionHash != out[j].TransactionHash {
			return out[i].TransactionHash < out[j].TransactionHash
		}
		return out[i].LogIndex < out[j].LogIndex
	})
	return out, nil
}

// Archive is the on-disk structure of an archived finalized-event fixture. Its
// format is fixed so it can serve as committed authoritative evidence (the spec
// "明确归档证据" path).
type Archive struct {
	// ChainID the archive was recorded against.
	ChainID uint64 `json:"chain_id"`
	// Contract the source contract the events were read from.
	Contract string `json:"contract"`
	// FinalizedBlock is the highest finalized block the archive covers.
	FinalizedBlock uint64 `json:"finalized_block"`
	// Events is the committed, finalized event list (already final by archive).
	Events []ArchivedEvent `json:"events"`
}

// ArchivedEvent is one committed event in an archive.
type ArchivedEvent struct {
	TxHash    string      `json:"tx_hash"`
	LogIndex  uint64      `json:"log_index"`
	Signature string      `json:"signature"` // topics[0]
	Domain    Domain      `json:"domain"`
	EventType string      `json:"event_type"`
	SubjectID string      `json:"subject_id"`
	Block     uint64      `json:"block"`
	Payload   interface{} `json:"payload,omitempty"`
}

// ToChainEvent converts an archived event to a finalized ChainEvent.
func (a *ArchivedEvent) ToChainEvent(chainID uint64, contract string) ChainEvent {
	payload, _ := json.Marshal(a.Payload)
	return ChainEvent{
		ChainID:         chainID,
		ContractAddress: contract,
		TransactionHash: a.TxHash,
		LogIndex:        a.LogIndex,
		EventSignature:  a.Signature,
		Domain:          a.Domain,
		EventType:       a.EventType,
		SubjectID:       a.SubjectID,
		Block:           a.Block,
		Payload:         payload,
		Finalized:       true, // committed at archive time
	}
}

// ArchivedEventSource replays a committed archived fixture as the
// authoritative finalized-event stream (used when the live consortium chain is
// quiescent and for deterministic rebuild tests).
type ArchivedEventSource struct {
	name     string
	ChainID  uint64
	Contract string
	Events   []ArchivedEvent
}

// NewArchivedSource builds an archived source. name is the projection cursor
// name; chainID/contract must match the archive's provenance.
func NewArchivedSource(name string, chainID uint64, contract string, events []ArchivedEvent) *ArchivedEventSource {
	return &ArchivedEventSource{name: name, ChainID: chainID, Contract: contract, Events: events}
}

// ParseArchive decodes an archive payload.
func ParseArchive(data []byte) (*Archive, error) {
	var a Archive
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *ArchivedEventSource) Name() string { return s.name }

func (s *ArchivedEventSource) FinalizedEvents(_ context.Context) ([]ChainEvent, error) {
	out := make([]ChainEvent, 0, len(s.Events))
	for i := range s.Events {
		out = append(out, s.Events[i].ToChainEvent(s.ChainID, s.Contract))
	}
	return out, nil
}
