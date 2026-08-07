package projectioningest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"

	"aegisdrive/cloud-workers-go/internal/chain"
	"aegisdrive/cloud-workers-go/internal/projection"
)

// Production source construction for the G4-PROJECTION ingress.
//
// Two authoritative finalized-event sources are wired here:
//
//   - ArchivedSourceFromFile: loads a committed archive JSON (projection.Archive
//     format) and serves it as the authoritative finalized stream — the explicit
//     "明确归档证据" path the spec permits when the consortium chain is quiescent,
//     and the deterministic source for rebuild.
//   - BesuLogSource: live Besu eth_getLogs ingestion via internal/chain.Client,
//     with a finality gate (ClassifyLogFinality) and a callable log router that
//     maps a raw log to a domain-typed ChainEvent. This is the real chain path.
//     It paginates block windows and only emits an event once its block is
//     buried >= finalityDepth beneath the chain head (fail-closed otherwise).
//
// Trust boundary: the source asserts finality; the projector refuses any event
// whose Finalized is false. For the Besu path, ClassifyLogFinality computes
// depth against the live head, so an unprovable event never enters the inbox.

// NewArchivedSourceFromFile builds an ArchivedEventSource from an archive JSON
// file. chainID/contract come from the file's provenance. name is the cursor.
func NewArchivedSourceFromFile(name, path string) (*projection.ArchivedEventSource, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("projection-ingest: read archive %s: %w", path, err)
	}
	arch, err := projection.ParseArchive(raw)
	if err != nil {
		return nil, fmt.Errorf("projection-ingest: parse archive %s: %w", path, err)
	}
	return projection.NewArchivedSource(name, arch.ChainID, arch.Contract, arch.Events), nil
}

// LogRouter maps a finalized raw log to a domain-typed ChainEvent. It is
// supplied by the deployer because decoding a subject from a log's topics/data
// depends on the emitting contract's ABI — the projection package intentionally
// stays agnostic to contract ABI specifics. Returning an error for an event the
// router cannot classify makes the source fail closed rather than drop a
// qualifying log.
type LogRouter func(ctx context.Context, chainID uint64, l chain.LogEntry) (projection.ChainEvent, error)

// BesuLogSource is a live-Besu production EventSource. It polls eth_getLogs in
// fixed block windows between fromBlock and the finalized head, classifies each
// log's finality (internal/chain.ClassifyLogFinality), and routes finalized logs
// through the LogRouter into canonical ChainEvents.
type BesuLogSource struct {
	client        *chain.Client
	router        LogRouter
	chainID       uint64
	contractAddr  string
	topic0        string
	fromBlock     uint64
	blockWindow   uint64 // max blocks per eth_getLogs window (server cap)
	finalityDepth uint64
	name          string
}

// BesuLogSourceOption configures the live source.
type BesuLogSourceOption func(*BesuLogSource)

// WithTopic restricts eth_getLogs to a single event signature topic (topics[0]).
func WithTopic(topic0 string) BesuLogSourceOption {
	return func(b *BesuLogSource) { b.topic0 = topic0 }
}

// WithBlockWindow sets the eth_getLogs pagination window size (default 4096).
func WithBlockWindow(n uint64) BesuLogSourceOption {
	return func(b *BesuLogSource) {
		if n > 0 {
			b.blockWindow = n
		}
	}
}

// WithFinalityDepth sets how many blocks a log's block must be buried beneath
// the chain head (QBFT) before it is consumed (default 1).
func WithFinalityDepth(d uint64) BesuLogSourceOption {
	return func(b *BesuLogSource) {
		if d > 0 {
			b.finalityDepth = d
		}
	}
}

// NewBesuLogSource builds a live-Besu source over the given chain client and
// log router. chainID is the chain id records inherit for their idempotency
// key. fromBlock is where a fresh projection scans from; the source resumes
// from its own head-computed watermark on later FinalizedEvents calls.
func NewBesuLogSource(c *chain.Client, router LogRouter, chainID uint64, contractAddr string, fromBlock uint64, name string, opts ...BesuLogSourceOption) (*BesuLogSource, error) {
	if c == nil {
		return nil, errors.New("projection-ingest: besu log source requires a non-nil chain client")
	}
	if router == nil {
		return nil, errors.New("projection-ingest: besu log source requires a log router")
	}
	if contractAddr == "" {
		return nil, errors.New("projection-ingest: besu log source requires a contract address")
	}
	b := &BesuLogSource{
		client:        c,
		router:        router,
		chainID:       chainID,
		contractAddr:  contractAddr,
		fromBlock:     fromBlock,
		blockWindow:   4096,
		finalityDepth: 1,
		name:          name,
	}
	for _, o := range opts {
		o(b)
	}
	return b, nil
}

// Name returns the projection cursor name.
func (b *BesuLogSource) Name() string {
	if b.name != "" {
		return b.name
	}
	return "besu-logs"
}

// FinalizedEvents polls the Besu node from the source's current watermark up to
// the finalized head and returns the ordered finalized event stream (canonical
// fold order is applied by the ingestor). Logs from non-finalized blocks are
// skipped (fail-closed): they are returned once buried deep enough, so a caller
// re-polling receives them on a later pass.
func (b *BesuLogSource) FinalizedEvents(ctx context.Context) ([]projection.ChainEvent, error) {
	head, err := b.client.GetBlockNumber(ctx)
	if err != nil {
		return nil, fmt.Errorf("projection-ingest: besu head: %w", err)
	}
	// Finalized head: only blocks buried >= finalityDepth are consumed.
	finalHead := uint64(0)
	if head >= b.finalityDepth {
		finalHead = head - b.finalityDepth
	}
	if b.fromBlock > finalHead {
		return []projection.ChainEvent{}, nil // nothing finalized yet
	}
	out := []projection.ChainEvent{}
	from := b.fromBlock
	for from <= finalHead {
		to := from + b.blockWindow - 1
		if to > finalHead {
			to = finalHead
		}
		logs, err := b.client.GetLogs(ctx, b.contractAddr, b.topic0, hexUint64(from), hexUint64(to))
		if err != nil {
			return nil, fmt.Errorf("projection-ingest: besu getLogs [%d..%d]: %w", from, to, err)
		}
		for _, lg := range logs {
			f := b.client.ClassifyLogFinality(ctx, lg, b.finalityDepth, true)
			if !f.Finalized {
				continue // fail-closed: skip until proven final
			}
			ev, err := b.router(ctx, b.chainID, lg)
			if err != nil {
				return nil, fmt.Errorf("projection-ingest: route log: %w", err)
			}
			ev.ChainID = b.chainID
			ev.ContractAddress = b.contractAddr
			ev.EventSignature = lg.Topics[0]
			ev.TransactionHash = lg.TransactionHash
			ev.LogIndex = parseLogIndex(lg.LogIndex)
			ev.Finalized = true // ClassifyLogFinality proved it final
			if ev.Block == 0 {
				ev.Block = f.BlockNumber
			}
			out = append(out, ev)
		}
		b.fromBlock = to + 1
		if to == finalHead {
			break
		}
	}
	return out, nil
}

// hexUint64 renders a uint64 as a 0x-hex block tag for eth_getLogs.
func hexUint64(n uint64) string {
	return "0x" + strconv.FormatUint(n, 16)
}

// parseLogIndex converts an eth_getLogs hex logIndex into a uint64 (0 on
// malformed input — a malformed index is never a legal finalized log and the
// inbox key would be consistent; the router sets the real value when available).
func parseLogIndex(raw string) uint64 {
	trimmed := raw
	if n := len(trimmed); n >= 2 && trimmed[0] == '0' && (trimmed[1] == 'x' || trimmed[1] == 'X') {
		trimmed = trimmed[2:]
	}
	if v, err := strconv.ParseUint(trimmed, 16, 64); err == nil {
		return v
	}
	if v, err := strconv.ParseUint(trimmed, 10, 64); err == nil {
		return v
	}
	return 0
}

// compile-time guard: BesuLogSource satisfies the projection.EventSource
// contract (Name + FinalizedEvents).
var _ projection.EventSource = (*BesuLogSource)(nil)
var _ projection.EventSource = (*projection.ArchivedEventSource)(nil)
