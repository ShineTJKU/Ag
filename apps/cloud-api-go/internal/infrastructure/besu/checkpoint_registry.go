package besu

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// KeyStateCheckpointRegistry contract client (RM2-D2 §13 + RM2_P2_SCOPE
// DECISIONS D/E). Wraps the Besu JSON-RPC Client for the specifically-deployed
// KeyStateCheckpointRegistry.sol. The contract anchors the canonical
// state_digest (RM2-D2 §12) — NOT the full KEL (RM2-D2 §13). This client is
// read/write helper used by the deploy/E2E tooling and the cloud-api verify
// path; it never re-implements KERI or recomputes the digest (the digest is
// computed by apps/cloud-workers-go/internal/controlstate.ComputeStateDigest).
type KeyStateCheckpointRegistryContract struct {
	client *Client
	addr   string
}

// NewKeyStateCheckpointRegistryContract binds a client to the deployed address.
func NewKeyStateCheckpointRegistryContract(c *Client, addr string) *KeyStateCheckpointRegistryContract {
	return &KeyStateCheckpointRegistryContract{client: c, addr: addr}
}

// ContractAddress returns the bound contract address.
func (k *KeyStateCheckpointRegistryContract) ContractAddress() string {
	return k.addr
}

// SigCheckpointPropose is propose(bytes32,bytes32,uint256,bytes32,bytes32,bytes32,uint256).
const SigCheckpointPropose = "propose(bytes32,bytes32,uint256,bytes32,bytes32,bytes32,uint256)"

// SigCheckpointFinalize = finalize(bytes32).
const SigCheckpointFinalize = "finalize(bytes32)"

// SigCheckpointDispute = dispute(bytes32,uint256).
const SigCheckpointDispute = "dispute(bytes32,uint256)"

// SigCheckpointSupersede = supersede(bytes32,bytes32).
const SigCheckpointSupersede = "supersede(bytes32,bytes32)"

// SigGetCheckpoint = getCheckpoint(bytes32).
const SigGetCheckpoint = "getCheckpoint(bytes32)"

// SigIsFinalized = isFinalized(bytes32).
const SigIsFinalized = "isFinalized(bytes32)"

// SigCheckpointWriterRole = CHECKPOINT_WRITER_ROLE.
const SigCheckpointWriterRole = "CHECKPOINT_WRITER_ROLE"

// SigGrantRole reused from AccessControl.

// Propose anchors a checkpoint as PROPOSED on chain.
func (k *KeyStateCheckpointRegistryContract) Propose(ctx context.Context, checkpointID, subjectHash, stateDigest, evidenceRoot, policyVersionHash []byte, seq, src uint64) (*TxReceipt, error) {
	data, err := PackCall(SigCheckpointPropose,
		ABIArg{Type: TypeBytes32, Value: checkpointID},
		ABIArg{Type: TypeBytes32, Value: subjectHash},
		ABIArg{Type: TypeUint256, Value: big.NewInt(int64(seq))},
		ABIArg{Type: TypeBytes32, Value: stateDigest},
		ABIArg{Type: TypeBytes32, Value: evidenceRoot},
		ABIArg{Type: TypeBytes32, Value: policyVersionHash},
		ABIArg{Type: TypeUint256, Value: big.NewInt(int64(src))},
	)
	if err != nil {
		return nil, fmt.Errorf("checkpoint encode propose: %w", err)
	}
	return k.client.SendContractCall(ctx, k.addr, data, DefaultGasLimit)
}

// Finalize transitions PROPOSED -> FINALIZED on chain.
func (k *KeyStateCheckpointRegistryContract) Finalize(ctx context.Context, checkpointID []byte) (*TxReceipt, error) {
	data, err := PackCall(SigCheckpointFinalize, ABIArg{Type: TypeBytes32, Value: checkpointID})
	if err != nil {
		return nil, fmt.Errorf("checkpoint encode finalize: %w", err)
	}
	return k.client.SendContractCall(ctx, k.addr, data, DefaultGasLimit)
}

// Dispute transitions a non-finalized checkpoint -> DISPUTED.
func (k *KeyStateCheckpointRegistryContract) Dispute(ctx context.Context, checkpointID []byte, src uint64) (*TxReceipt, error) {
	data, err := PackCall(SigCheckpointDispute,
		ABIArg{Type: TypeBytes32, Value: checkpointID},
		ABIArg{Type: TypeUint256, Value: big.NewInt(int64(src))})
	if err != nil {
		return nil, fmt.Errorf("checkpoint encode dispute: %w", err)
	}
	return k.client.SendContractCall(ctx, k.addr, data, DefaultGasLimit)
}

// Supersede transitions FINALIZED -> SUPERSEDED.
func (k *KeyStateCheckpointRegistryContract) Supersede(ctx context.Context, checkpointID, originalStateDigest []byte) (*TxReceipt, error) {
	data, err := PackCall(SigCheckpointSupersede,
		ABIArg{Type: TypeBytes32, Value: checkpointID},
		ABIArg{Type: TypeBytes32, Value: originalStateDigest})
	if err != nil {
		return nil, fmt.Errorf("checkpoint encode supersede: %w", err)
	}
	return k.client.SendContractCall(ctx, k.addr, data, DefaultGasLimit)
}

// GetCheckpoint reads the on-chain anchor. Returns zero-value CheckpointAnchor
// when the checkpoint id is absent (exists=false).
func (k *KeyStateCheckpointRegistryContract) GetCheckpoint(ctx context.Context, checkpointID []byte) (*CheckpointAnchor, error) {
	data, err := PackCall(SigGetCheckpoint, ABIArg{Type: TypeBytes32, Value: checkpointID})
	if err != nil {
		return nil, fmt.Errorf("checkpoint encode getCheckpoint: %w", err)
	}
	res, err := k.client.EthCall(ctx, k.addr, "0x"+hex.EncodeToString(data))
	if err != nil {
		return nil, fmt.Errorf("eth_call getCheckpoint: %w", err)
	}
	a := &CheckpointAnchor{}
	exists, err := DecodeBool(res, 0)
	if err != nil {
		return nil, fmt.Errorf("decode exists: %w", err)
	}
	a.Exists = exists
	a.SubjectHash, err = DecodeBytes32(res, 32)
	if err != nil {
		return nil, err
	}
	seq, err := DecodeUint256(res, 64)
	if err != nil {
		return nil, err
	}
	if seq != nil {
		a.SequenceNumber = seq.Uint64()
	}
	a.StateDigest, err = DecodeBytes32(res, 96)
	if err != nil {
		return nil, err
	}
	a.EvidenceRoot, err = DecodeBytes32(res, 128)
	if err != nil {
		return nil, err
	}
	a.PolicyVersionHash, err = DecodeBytes32(res, 160)
	if err != nil {
		return nil, err
	}
	status, err := DecodeUint256(res, 192)
	if err != nil {
		return nil, err
	}
	if status != nil {
		a.Status = uint8(status.Uint64() & 0xff)
	}
	return a, nil
}

// IsFinalized reads isFinalized(bytes32).
func (k *KeyStateCheckpointRegistryContract) IsFinalized(ctx context.Context, checkpointID []byte) (bool, error) {
	data, err := PackCall(SigIsFinalized, ABIArg{Type: TypeBytes32, Value: checkpointID})
	if err != nil {
		return false, fmt.Errorf("checkpoint encode isFinalized: %w", err)
	}
	res, err := k.client.EthCall(ctx, k.addr, "0x"+hex.EncodeToString(data))
	if err != nil {
		return false, fmt.Errorf("eth_call isFinalized: %w", err)
	}
	return DecodeBool(res, 0)
}

// CheckpointAnchor mirrors the on-chain getCheckpoint return tuple.
type CheckpointAnchor struct {
	Exists           bool
	SubjectHash      []byte
	SequenceNumber   uint64
	StateDigest      []byte
	EvidenceRoot     []byte
	PolicyVersionHash []byte
	Status           uint8 // 1=PROPOSED 2=FINALIZED 3=DISPUTED 4=SUPERSEDED
}

// StatusLabel maps the numeric on-chain status to a stable label.
func StatusLabel(s uint8) string {
	switch s {
	case 1:
		return "PROPOSED"
	case 2:
		return "FINALIZED"
	case 3:
		return "DISPUTED"
	case 4:
		return "SUPERSEDED"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", s)
	}
}

// CheckpointLogEvent is one decoded Checkpoint* event read back from the chain.
type CheckpointLogEvent struct {
	EventName       string
	CheckpointID    []byte
	SubjectHash     []byte
	SequenceNumber  uint64
	StateDigest     []byte
	Src             uint64
	BlockNumber     uint64
	TxHash          string
}

// LogTopicCheckpointProposed is the topic0 of CheckpointProposed (indexed
// checkpointId/subjectHash/sequenceNumber). Computed from the event signature.
var LogTopicCheckpointProposed = eventTopic0("CheckpointProposed(bytes32,bytes32,uint256,bytes32,uint256)")

// LogTopicCheckpointFinalized = CheckpointFinalized(bytes32,bytes32,uint256).
var LogTopicCheckpointFinalized = eventTopic0("CheckpointFinalized(bytes32,bytes32,uint256)")

// LogTopicCheckpointDisputed = CheckpointDisputed(bytes32,bytes32,uint256).
var LogTopicCheckpointDisputed = eventTopic0("CheckpointDisputed(bytes32,bytes32,uint256)")

// LogTopicCheckpointSuperseded = CheckpointSuperseded(bytes32,bytes32,uint256,bytes32).
var LogTopicCheckpointSuperseded = eventTopic0("CheckpointSuperseded(bytes32,bytes32,uint256,bytes32)")

func eventTopic0(sig string) []byte {
	// Event topic0 is keccak256(full event signature) — a 32-byte keccak, NOT
	// the 4-byte function selector used for calldata dispatch.
	return appcrypto.Keccak256([]byte(sig))
}

// ethLog is the minimal eth_getLogs result shape.
type ethLog struct {
	Address          string   `json:"address"`
	Topics           []string `json:"topics"`
	Data             string   `json:"data"`
	BlockNumber      string   `json:"blockNumber"`
	TransactionHash  string   `json:"transactionHash"`
	TransactionIndex string   `json:"transactionIndex"`
	BlockHash        string   `json:"blockHash"`
	LogIndex         string   `json:"logIndex"`
	Removed          bool     `json:"removed"`
}

// GetCheckpointEvents reads CheckpointProposed events for a contract on the
// finalized chain (block range), used by the E2E to prove chain round-trip.
// filterCheckpointID (optional) narrows events to one checkpoint id (topic1).
func (k *KeyStateCheckpointRegistryContract) GetCheckpointEvents(ctx context.Context, fromBlock, toBlock uint64, checkpointID []byte) ([]CheckpointLogEvent, error) {
	params := map[string]interface{}{
		"address":   k.addr,
		"fromBlock": "0x" + big.NewInt(int64(fromBlock)).Text(16),
		"toBlock":   "0x" + big.NewInt(int64(toBlock)).Text(16),
	}
	topics := []interface{}{"0x" + hex.EncodeToString(LogTopicCheckpointProposed)}
	if checkpointID != nil {
		topics = append(topics, "0x"+hex.EncodeToString(checkpointID))
	}
	params["topics"] = topics

	payload := map[string]interface{}{"jsonrpc": "2.0", "method": "eth_getLogs", "params": []interface{}{params}, "id": 1}
	b, _ := json.Marshal(payload)
	reqSize := len(b)

	resp, err := k.client.call(ctx, "eth_getLogs", params)
	if err != nil {
		return nil, fmt.Errorf("eth_getLogs: %w", err)
	}
	var logs []ethLog
	if err := json.Unmarshal(resp, &logs); err != nil {
		return nil, fmt.Errorf("decode eth_getLogs: %w", err)
	}
	_ = reqSize
	out := make([]CheckpointLogEvent, 0, len(logs))
	for _, lg := range logs {
		if lg.Removed {
			continue // never trust reorged logs
		}
		ev := CheckpointLogEvent{EventName: "CheckpointProposed", TxHash: lg.TransactionHash}
		if len(lg.Topics) > 1 {
			ev.CheckpointID = decodeHashTopic(lg.Topics[1])
		}
		if len(lg.Topics) > 2 {
			ev.SubjectHash = decodeHashTopic(lg.Topics[2])
		}
		if len(lg.Topics) > 3 {
			bn, _ := new(big.Int).SetString(strings.TrimPrefix(lg.Topics[3], "0x"), 16)
			if bn != nil {
				ev.SequenceNumber = bn.Uint64()
			}
		}
		// Data: stateDigest(32) + src(32) => stateDigest at offset 0, src at offset 32.
		data := strings.TrimPrefix(lg.Data, "0x")
		if len(data) >= 128 {
			if sd, err := hex.DecodeString(data[:64]); err == nil {
				ev.StateDigest = sd
			}
			if srcBytes, err := hex.DecodeString(data[64:128]); err == nil {
				ev.Src = new(big.Int).SetBytes(srcBytes).Uint64()
			}
		}
		if bn, ok := new(big.Int).SetString(strings.TrimPrefix(lg.BlockNumber, "0x"), 16); ok {
			ev.BlockNumber = bn.Uint64()
		}
		out = append(out, ev)
	}
	return out, nil
}

func decodeHashTopic(t string) []byte {
	t = strings.TrimPrefix(t, "0x")
	b, err := hex.DecodeString(t)
	if err != nil {
		return []byte{}
	}
	return b
}