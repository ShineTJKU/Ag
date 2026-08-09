package protocol

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
)

// Merkle Tree 实现 — 真实标准 Merkle Tree，是 Evidence batch 完整性的唯一
// 根生成入口。legacy BatchRoot（线性拼接哈希）函数及对应的 batch_root DB 列
// 已被彻底删除（见 migrations up45 与 evidence_hash.go）。merkle_root 是
// evidence batch 的唯一完整性根。
//
// 域分隔前缀（RFC 6962 风格）防止 leaf 与 internal node 二义性：
//   - leaf  node: sha256(0x00 || event_hash_bytes)
//   - inner node: sha256(0x01 || left_bytes || right_bytes)
//
// 奇数节点处理：duplicate-last（复制当前层最后一个节点作为右孩子）。
// 单叶子 batch：root = leaf_hash。
// 空 batch：BuildMerkleTree 返回 error，不允许生成 merkle_root。
//
// 排序规则：按 SequenceNumber ASC，调用方须保证 SequenceNumber 唯一且单调递增。
//
// 该实现与 apps/cloud-workers-go/internal/protocol/merkle.go 及 C++
// gateway-cpp/src/protocol/protocol_contract.cpp 中的实现保持字节级一致。

const (
	leafPrefix  = byte(0x00)
	innerPrefix = byte(0x01)
)

// EmptyMerkleRoot 是空 batch 的占位根。BuildMerkleTree 对空输入返回 error，
// 该常量仅供文档/日志占位，不应作为有效 root 使用。
const EmptyMerkleRoot = ""

// ProofNode 表示 Merkle proof 中的一个兄弟节点。
// IsLeft=true 表示兄弟节点在左侧（当前节点是右孩子）；
// IsLeft=false 表示兄弟节点在右侧（当前节点是左孩子）。
type ProofNode struct {
	SiblingHash string `json:"sibling_hash"`
	IsLeft      bool   `json:"is_left"`
}

// validateEventHashHex 验证 s 是合法的 64 字符 hex 字符串（32 字节 SHA256 输出）。
// 不允许非 hex 字符；不允许长度 != 64。违反时返回 error。
// 该验证在 BuildMerkleTree / GenerateMerkleProof / VerifyBatch 入口强制执行，
// 确保 event_hash 永远是真实字节解码，不 fallback 到 raw string bytes。
func validateEventHashHex(s string) error {
	if len(s) != 64 {
		return fmt.Errorf("merkle: event_hash must be 64 hex chars, got %d", len(s))
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return fmt.Errorf("merkle: event_hash contains non-hex char at position %d: %q", i, c)
		}
	}
	return nil
}

// LeafHash 计算叶子节点哈希：sha256(0x00 || event_hash_bytes)。
// 输入必须是 64 字符 hex 字符串（event_hash），输出为 64 字符 hex 字符串。
// hex 解码失败时返回空字符串——不 fallback 到 raw string bytes。
// 调用方应通过 validateEventHashHex 在入口验证，确保不会传入非法 hex。
func LeafHash(eventHashHex string) string {
	leafBytes, err := hex.DecodeString(eventHashHex)
	if err != nil {
		return "" // strict: 不 fallback 到 raw string bytes
	}
	buf := make([]byte, 0, 1+len(leafBytes))
	buf = append(buf, leafPrefix)
	buf = append(buf, leafBytes...)
	sum := sha256.Sum256(buf)
	return hex.EncodeToString(sum[:])
}

// ParentHash 计算内部节点哈希：sha256(0x01 || left_bytes || right_bytes)。
// 输入/输出均为 64 字符 hex 字符串。
// hex 解码失败时返回空字符串——不 fallback 到 raw string bytes。
func ParentHash(leftHex, rightHex string) string {
	leftBytes, err := hex.DecodeString(leftHex)
	if err != nil {
		return "" // strict: 不 fallback 到 raw string bytes
	}
	rightBytes, err := hex.DecodeString(rightHex)
	if err != nil {
		return "" // strict: 不 fallback 到 raw string bytes
	}
	buf := make([]byte, 0, 1+len(leftBytes)+len(rightBytes))
	buf = append(buf, innerPrefix)
	buf = append(buf, leftBytes...)
	buf = append(buf, rightBytes...)
	sum := sha256.Sum256(buf)
	return hex.EncodeToString(sum[:])
}

// BuildMerkleTree 构建 Merkle Tree 并返回根、各层节点、叶子哈希。
//   - entries 按 SequenceNumber ASC 排序
//   - 叶子 = LeafHash(entry.EventHash)
//   - 奇数层 duplicate-last
//   - 单叶子 root = leaf_hash
//   - 空输入返回 error
//
// levels[0] = 叶子层，levels[len-1] = [root]。
func BuildMerkleTree(entries []EventHashEntry) (root string, levels [][]string, leafHashes []string, err error) {
	if len(entries) == 0 {
		return "", nil, nil, errors.New("merkle: empty entries not allowed")
	}
	// 强制验证所有 event_hash 是合法 64 字符 hex——不允许 fallback 到 raw bytes。
	for i, e := range entries {
		if err := validateEventHashHex(e.EventHash); err != nil {
			return "", nil, nil, fmt.Errorf("merkle: entry[%d] invalid event_hash: %w", i, err)
		}
	}
	sorted := make([]EventHashEntry, len(entries))
	copy(sorted, entries)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].SequenceNumber < sorted[j].SequenceNumber
	})

	leafHashes = make([]string, len(sorted))
	for i, e := range sorted {
		leafHashes[i] = LeafHash(e.EventHash)
	}

	levels = make([][]string, 0, 4)
	current := make([]string, len(leafHashes))
	copy(current, leafHashes)
	levels = append(levels, current)

	for len(current) > 1 {
		next := make([]string, 0, (len(current)+1)/2)
		for i := 0; i < len(current); i += 2 {
			left := current[i]
			var right string
			if i+1 < len(current) {
				right = current[i+1]
			} else {
				right = current[i] // duplicate-last
			}
			next = append(next, ParentHash(left, right))
		}
		levels = append(levels, next)
		current = next
	}
	root = current[0]
	return root, levels, leafHashes, nil
}

// GenerateMerkleProof 为指定叶子生成兄弟路径（authentication path）。
// 返回的 proof 从叶子层向上到 root 下一层，长度 = tree 高度 - 1。
// leafIndex 越界返回 error。
func GenerateMerkleProof(entries []EventHashEntry, leafIndex int) ([]ProofNode, error) {
	if len(entries) == 0 {
		return nil, errors.New("merkle: empty entries not allowed")
	}
	if leafIndex < 0 || leafIndex >= len(entries) {
		return nil, fmt.Errorf("merkle: leaf index %d out of range [0,%d)", leafIndex, len(entries))
	}
	_, levels, _, err := BuildMerkleTree(entries)
	if err != nil {
		return nil, err
	}
	proof := make([]ProofNode, 0, len(levels)-1)
	idx := leafIndex
	for level := 0; level < len(levels)-1; level++ {
		nodes := levels[level]
		var siblingIdx int
		var isLeft bool
		if idx%2 == 0 {
			siblingIdx = idx + 1
			if siblingIdx >= len(nodes) {
				siblingIdx = idx // duplicate-last: sibling is self
			}
			isLeft = false // sibling on right
		} else {
			siblingIdx = idx - 1
			isLeft = true // sibling on left
		}
		proof = append(proof, ProofNode{SiblingHash: nodes[siblingIdx], IsLeft: isLeft})
		idx /= 2
	}
	return proof, nil
}

// VerifyMerkleProof 自底向上哈希验证 proof，比对 root。
// 空 proof 且 leafHash == root 时返回 true（单叶子 batch）。
// 任何输入（leafHash / proof siblings / root）为非法 hex 时返回 false——
// 不 fallback 到 raw string bytes。
func VerifyMerkleProof(leafHashHex string, proof []ProofNode, rootHex string) bool {
	if err := validateEventHashHex(leafHashHex); err != nil {
		return false
	}
	if err := validateEventHashHex(rootHex); err != nil {
		return false
	}
	for _, node := range proof {
		if err := validateEventHashHex(node.SiblingHash); err != nil {
			return false
		}
	}
	current := leafHashHex
	for _, node := range proof {
		if node.IsLeft {
			current = ParentHash(node.SiblingHash, current)
		} else {
			current = ParentHash(current, node.SiblingHash)
		}
	}
	return current == rootHex
}

// VerifyBatch 重算 Merkle root 并与 expectedRootHex 比对。
// 返回 (ok, recomputedRoot, err)。空 entries 返回 error。
func VerifyBatch(entries []EventHashEntry, expectedRootHex string) (bool, string, error) {
	root, _, _, err := BuildMerkleTree(entries)
	if err != nil {
		return false, "", err
	}
	return root == expectedRootHex, root, nil
}

// IsLegacyBatch 判断 batch 是否缺少 Merkle proof 能力。
//
// Merkle-only 迁移完成后，merkle_root 是 evidence batch 的唯一完整性根。
// batch_root 列已被移除（见 migrations up45），因此唯一可靠的
// not-merkle-enabled 信号是 merkle_root 为空。
//
// 主流程遇到返回 true 的旧数据时直接返回失败
// (409 / "batch is not merkle-enabled; reset/rebatch required")。
func IsLegacyBatch(merkleRoot string) bool {
	return merkleRoot == ""
}
