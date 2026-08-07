package chain

// events.go — G4-PROJECTION ingress primitive: read contract event logs from
// the Besu RPC node via eth_getLogs and classify them against a finality rule.
//
// AegisDrive is a permissioned/consortium chain (Clique dev single node, or QBFT
// in production). The projector must never project an event from a non-finalized
// block: for a consensus chain the caller supplies a FinalityDepth (blocks the
// log's block must be buried beneath the chain head before it is consumed). An
// archived replay source (see internal/projection) treats every archived event
// as already finalized by construction.
//
// Trust boundary / attack surface:
//   - The RPC node is the chain truth source. This function does NOT trust any
//     caller-asserted finality flag: it either computes depth against the live
//     chain head (eth_blockNumber) or returns Finalized=false so the ingestor
//     refuses the event (fail-closed).
//   - eth_getLogs is capped server-side; callers must paginate by block range
//     (fromBlock/toBlock) rather than assume a single huge window.

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// LogEntry is a single decoded contract log returned by eth_getLogs.
type LogEntry struct {
	Address          string   `json:"address"`
	Topics           []string `json:"topics"`
	Data             string   `json:"data"`
	BlockNumber      string   `json:"blockNumber"`
	BlockHash        string   `json:"blockHash"`
	TransactionHash  string   `json:"transactionHash"`
	TransactionIndex string   `json:"transactionIndex"`
	LogIndex         string   `json:"logIndex"`
	Removed          bool     `json:"removed"`
}

// getLogsFilter is the JSON structure for eth_getLogs.
type getLogsFilter struct {
	FromBlock string   `json:"fromBlock,omitempty"`
	ToBlock   string   `json:"toBlock,omitempty"`
	Address   string   `json:"address,omitempty"`
	Topics    []string `json:"topics,omitempty"`
}

// GetLogs calls eth_getLogs for the given contract address and optional event
// topic signature (topics[0]) over [fromBlock, toBlock]. Block tags are hex
// ("0x0", "0x1", ...), "latest" or a decimal string is converted to hex here.
// Missing / empty results decode to an empty (non-nil) slice.
func (c *Client) GetLogs(ctx context.Context, contractAddr, topic0, fromBlock, toBlock string) ([]LogEntry, error) {
	if contractAddr == "" {
		return nil, fmt.Errorf("chain: getLogs contract address is empty")
	}
	filter := getLogsFilter{
		FromBlock: toHexBlockTag(fromBlock),
		ToBlock:   toHexBlockTag(toBlock),
		Address:   contractAddr,
	}
	if topic0 != "" {
		filter.Topics = []string{topic0}
	}
	result, err := c.call(ctx, "eth_getLogs", filter)
	if err != nil {
		return nil, fmt.Errorf("eth_getLogs: %w", err)
	}
	if len(result) == 0 || string(result) == "null" {
		return []LogEntry{}, nil
	}
	var logs []LogEntry
	if err := json.Unmarshal(result, &logs); err != nil {
		return nil, fmt.Errorf("eth_getLogs: unmarshal: %w", err)
	}
	// Drop logs flagged as chain-reorg-removed (Besu returns removed=true on
	// reorg); a removed log must not enter the projection.
	kept := logs[:0]
	for _, l := range logs {
		if !l.Removed {
			kept = append(kept, l)
		}
	}
	return kept, nil
}

// LogFinality describes whether a log is finalized for projection.
type LogFinality struct {
	Log             LogEntry
	BlockNumber     uint64
	Finalized       bool // true only when buried >= finalityDepth beneath the head
	HeadBlock       uint64
	EventSigOrEmpty string // topics[0] if present
}

// ClassifyLogFinality returns whether a single log is finalised. If fetchHead
// is true the live chain head is read (needed for the live Besu path). For an
// archived ingestion the caller sets Finalized=true directly and passes
// fetchHead=false. A nil client or head-read failure yields Finalized=false
// (fail-closed: an event we cannot prove final never projects).
func (c *Client) ClassifyLogFinality(ctx context.Context, l LogEntry, finalityDepth uint64, fetchHead bool) LogFinality {
	res := LogFinality{Log: l}
	if l.Removed {
		return res // removed log — never final
	}
	if len(l.Topics) > 0 {
		res.EventSigOrEmpty = l.Topics[0]
	}
	bn, err := strconv.ParseUint(strings.TrimPrefix(l.BlockNumber, "0x"), 16, 64)
	if err != nil {
		return res // unparseable block number -> not final
	}
	res.BlockNumber = bn
	if bn == 0 {
		return res // block 0 never finalized for our purposes
	}
	if !fetchHead {
		// Archived path: caller has already asserted finality.
		res.Finalized = true
		return res
	}
	if c == nil {
		return res
	}
	head, err := c.GetBlockNumber(ctx)
	if err != nil {
		return res // cannot prove depth -> fail-closed
	}
	res.HeadBlock = head
	if head >= bn+finalityDepth {
		res.Finalized = true
	}
	return res
}

// toHexBlockTag normalises a user-supplied block tag to the hex form
// eth_getLogs expects. A 0x-prefixed value is treated as hex; a bare decimal
// value is treated as decimal (the least-surprising convention for callers),
// falling back to hex if the decimal parse fails.
func toHexBlockTag(tag string) string {
	if tag == "" {
		return "latest"
	}
	if tag == "latest" || tag == "earliest" || tag == "pending" {
		return tag
	}
	lower := strings.ToLower(tag)
	if strings.HasPrefix(lower, "0x") {
		t := strings.TrimPrefix(lower, "0x")
		if n, err := strconv.ParseUint(t, 16, 64); err == nil {
			return "0x" + strconv.FormatUint(n, 16)
		}
		return "0x0"
	}
	if n, err := strconv.ParseUint(tag, 10, 64); err == nil {
		return "0x" + strconv.FormatUint(n, 16)
	}
	// Not a bare decimal: try hex (e.g. "10" with a-f intent is ambiguous, but a
	// caller passing "ff" likely means hex 0xff).
	if n, err := strconv.ParseUint(tag, 16, 64); err == nil {
		return "0x" + strconv.FormatUint(n, 16)
	}
	return "0x0"
}

// LogKeccak256Topic returns the keccak256 hash of a human event signature
// string ("EventType(arg1,arg2)") as a 0x-prefixed 32-byte hex topic, matching
// the topic[0] the Event() definition emits. Reuses the package keccak.
func LogKeccak256Topic(sig string) string {
	h := Keccak256([]byte(sig))
	return "0x" + hex.EncodeToString(h)
}
