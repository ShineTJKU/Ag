# Evidence Merkle Tree 补全方案

## Progress Tracker（2026-07-04 续接）

| Phase | 状态 | 说明 |
|---|---|---|
| A1 Go 协议库 `cloud-api-go/internal/protocol/merkle.go` | ✅ 完成 | LeafHash/ParentHash/BuildMerkleTree/GenerateMerkleProof/VerifyMerkleProof/VerifyBatch/IsLegacyBatch |
| A2 Go 协议库 `cloud-workers-go/internal/protocol/merkle.go` | ✅ 完成 | A1 镜像副本 |
| A3 C++ 协议层 `gateway-cpp/include/.../protocol_contract.hpp` + `src/protocol/protocol_contract.cpp` | ✅ 完成 | ProofNode/MerkleTreeResult/MerkleProofResult/VerifyBatchResult 结构 + 实现 |
| B DB 迁移 `migrations.go up44` | ✅ 完成 | evidence_events.leaf_hash/merkle_index/merkle_proof；evidence_batches.merkle_levels_json/is_legacy_merkle；历史回填 is_legacy_merkle=1 |
| C1 evidence/worker.go ClaimBatch | ✅ 完成 | 计算 merkleRoot + per-event proofs + 写 merkle_root/levels_json/is_legacy_merkle=0 + 回写 leaf_hash/merkle_index/merkle_proof |
| C2 anchor/worker.go submitBatch | ✅ 完成 | 加载 merkle_root/is_legacy_merkle；新批次传真实 merkle_root 给合约；legacy 批次回退 batch_root 并记日志 |
| F1 cloud-api-go merkle_test.go | ✅ 完成 | 13 测试全 PASS |
| F2 cloud-workers-go merkle_test.go | ✅ 完成 | 13 测试全 PASS |
| **D chain/client.go + abi.go view call 读方法** | ⏳ 待办 | eth_call getBatch/verifyBatchExists + decodeStringResult/decodeBoolResult |
| **E1 evidencesvc/service.go 验证服务** | ⏳ 待办 | VerifyBatchIntegrity/GetMerkleProof/VerifyEventProof + BatchIntegrityReport |
| **E2 evidence_merkle.go handler 文件** | ⏳ 待办 | 3 个 HTTP handler |
| **E3 router.go 路由注册** | ⏳ 待办 | 在 /evidence group 追加 3 条路由 |
| **F3 evidence/worker_test.go 扩展** | ⏳ 待办 | 验证新批次 merkle_root != batch_root、is_legacy_merkle=0、leaf_hash/merkle_proof 非空 |
| **F4 C++ test_protocol_contract.cpp 扩展** | ⏳ 待办 | Merkle 黄金向量与 Go 字节级一致 |
| **F5 evidencesvc/service_test.go 扩展** | ⏳ 待办 | VerifyBatchIntegrity 对 legacy/新批次分别测试 |
| **G1 docs/protocols/evidence_integrity_contract.md** | ⏳ 待办 | 协议契约文档 |
| **编译验证** | ⏳ 待办 | go build/go vet 各模块；aegis-cpp-check.ps1 |

### 续接执行顺序（严格按序）

1. **编译验证 C2**：`cd apps\cloud-workers-go && go build ./internal/anchor/... && go vet ./internal/anchor/...`
2. **Phase D**：chain/client.go + abi.go view call 读方法
3. **Phase E1**：evidencesvc/service.go 新增 3 个方法 + BatchIntegrityReport
4. **Phase E2**：evidence_merkle.go handler 文件
5. **Phase E3**：router.go 路由注册
6. **Phase F3**：evidence/worker_test.go 扩展
7. **Phase F4**：C++ test_protocol_contract.cpp 扩展
8. **Phase F5**：evidencesvc/service_test.go 扩展
9. **Phase G1**：docs/protocols/evidence_integrity_contract.md
10. **最终编译验证**：go build/vet 全模块 + aegis-cpp-check.ps1 + verify_full.ps1

---

## Summary

经审计确认：当前 AegisDrive 的证据完整性机制确实**不是**标准 Merkle Tree。`merkle_root` 字段当前存储的是 `sha256(join(sorted_by_seq(event_hashes), "|"))` 线性拼接哈希（与 `batch_root` 完全相同），代码注释已明确承认 "This is a linear concat-hash, NOT a Merkle tree"（[evidence_hash.go:62-64](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/protocol/evidence_hash.go#L62-L86)）。链上 `verifyBatchExists` 仅做字符串等值比较且从未被调用，不存在 proof generation / proof verification / 链上 root 对照验证闭环。

本方案采用**并行新增**策略：保留 `batch_root` 作为 legacy concat-hash（兼容历史批次/旧锚定/旧审计/旧测试），正式启用 `merkle_root` 字段存储真实 Merkle Tree root，新增 `leaf_hash` / `merkle_proof` 列，实现完整 Merkle proof 生成与验证闭环，并在 worker 上链时改传真实 `merkle_root`（不再以 concat-hash 冒充）。

## Current State Analysis（审计结论）

### 已存在
| 能力 | 位置 | 状态 |
|---|---|---|
| EvidenceEvent 模型 + prev_event_hash 链 | [models.go:6-31](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/domain/evidence/models.go#L6-L31) | 完整，7 字段 EventHash 公式 Go/C++ 一致 |
| EvidenceBatch + batch_root + merkle_root 字段 | [worker.go:31-39](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/evidence/worker.go#L31-L39) | `merkle_root` 是 `batch_root` 的副本（[worker.go:239,286-287](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/evidence/worker.go#L239-L287)） |
| BatchRoot = concat-hash | [evidence_hash.go:70-86](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/protocol/evidence_hash.go#L70-L86) | 显式注释 "NOT a Merkle tree" |
| Besu 锚定 registerBatch | [GatewayEvidenceAnchorRegistry.sol:58-107](file:///c:/Users/29170/Desktop/AegisDrive/contracts/contracts/GatewayEvidenceAnchorRegistry.sol#L58-L107) | 合约接收任意 64 hex 字符串，不区分 concat/merkle |
| tx_hash / block_number 回写 | [anchor/worker.go:268-309](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/anchor/worker.go#L268-L309) | 完整 |
| PENDING→BATCHED→ANCHORING→PENDING_RECEIPT→ANCHORED 状态机 | [statemachine.go:41-61](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/statemachine/statemachine.go#L41-L61) | 完整，无需改动 |
| 链下 VerifyChain（重算 event hash） | [evidencesvc/service.go:179-235](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/application/evidencesvc/service.go#L179-L235) | 仅事件级，非 batch 级，非 Merkle |

### 缺失（本方案补全）
1. **无 Merkle Tree 数据结构** — 无 leaf hash、无层级、无 pairwise parent hashing
2. **无 proof generation** — 无 sibling path
3. **无 proof verification** — 链下/链上均无
4. **`merkle_root` 字段语义错误** — 与 `batch_root` 同值（concat-hash）
5. **链上 root 对照验证闭环缺失** — `verifyBatchExists` 是死代码，`getBatch` 从未被调用，`chain/client.go` 无 eth_call 读方法
6. **`gatewayIdHash` / `policyHash` / `gatewaySignatureHash` 在 anchor worker 中传零占位符**（本方案不修，标记为已知问题，v2 处理）

## Assumptions & Decisions

| 决策项 | 选择 | 理由 |
|---|---|---|
| 兼容策略 | 并行新增 | 用户明确指定；遵守硬约束"不破坏已跑通的 OTA/Evidence 主链" |
| batch_root 命运 | 保留为 legacy concat-hash，标记 deprecated/audit_compat | 历史批次/旧锚定/旧审计/旧测试不迁移 |
| merkle_root 语义 | 新批次必须存储真实 Merkle root，不得继续存 concat-hash | 用户硬性要求"不允许把 concat-hash 冒充 Merkle root" |
| 叶子哈希 | `sha256(0x00 ‖ bytes(event_hash))` 域分隔 | 防止 second-preimage / leaf vs internal 混淆 |
| 内部节点哈希 | `sha256(0x01 ‖ bytes(left) ‖ bytes(right))` 域分隔 | 同上 |
| 奇数叶子处理 | duplicate-last（复制最后一个叶子） | 用户建议 |
| 单叶子 batch | root = leaf_hash | 标准做法 |
| 空 batch | 不允许生成 merkle_root，返回 error | 用户要求文档固定 |
| 排序规则 | 按 `seq ASC, id ASC`（项目现有权威顺序） | 复用现有 `ORDER BY id ASC` + seq 排序 |
| 上链传参 | 新批次传真实 `merkle_root` 给合约 `merkleRoot` 参数 | 用户硬性要求 |
| 旧批次处理 | 不重锚，不迁移；DB 标记 `merkle_root IS NULL OR merkle_root = batch_root` 为 legacy | 避免破坏已锚定链路 |
| 合约改动 | 本轮**不修改** Solidity 合约；OpenZeppelin MerkleProof.sol 验证留待 v2 | 用户指示"后续 v2 合约再切换" |
| 链上对照 | 新增 eth_call `getBatch`/`verifyBatchExists` 读方法，off-chain 重算 root 与链上 root 比对 | 实现闭环 |
| C++ 镜像 | 同步 Merkle 函数到 C++ protocol 层（协议一致性硬约束） | 项目硬约束要求 Go/C++ protocol parity |

## Proposed Changes

### Phase A — Merkle Tree 协议库（Go + C++）

**A1. 新建 `apps/cloud-api-go/internal/protocol/merkle.go`**

定义标准 Merkle Tree 函数（全部基于 hex 字符串 event_hash）：

```go
// 域分隔前缀
const leafPrefix  = byte(0x00)
const innerPrefix = byte(0x01)

// 空 batch 不允许生成 root；调用方须保证 len(entries) > 0
const EmptyMerkleRoot = "" // 仅作占位；BuildMerkleTree 对空输入返回 error

// LeafHash: sha256(0x00 ‖ sha256_bytes(event_hash_hex))
func LeafHash(eventHashHex string) string

// ParentHash: sha256(0x01 ‖ left_bytes ‖ right_bytes)
func ParentHash(leftHex, rightHex string) string

// BuildMerkleTree 返回 (root, levels, leafHashes, error)
//   - entries 按 SequenceNumber ASC 排序
//   - 叶子 = LeafHash(entry.EventHash)
//   - 奇数层 duplicate-last
//   - 单叶子 root = leaf_hash
//   - 空输入返回 error
func BuildMerkleTree(entries []EventHashEntry) (root string, levels [][]string, leafHashes []string, err error)

// GenerateMerkleProof 返回 sibling path（hex 字符串数组）
//   - leafIndex 越界返回 error
//   - proof[i] 是第 i 层 sibling 的 hash
func GenerateMerkleProof(entries []EventHashEntry, leafIndex int) (proof []string, err error)

// VerifyMerkleProof 自底向上哈希，比对 root
//   - proof 为 sibling 数组；leafIndex 在调用方传入时已确定方向
//   - 为避免 leafIndex 依赖，采用 (leafHash, proof, root) 形式：
//     每一步尝试 left/right 两种顺序不可行 —— 改为传入 proofSiblings + proofPositions
//   - 简化版：约定 proof 数组元素为 sibling，方向由调用方按 index 奇偶性已编码
//     VerifyMerkleProof 按"当前节点是左/右"轮流不安全 → 必须传入 direction flags
//   - 最终签名: VerifyMerkleProof(leafHashHex string, proof []ProofNode, rootHex string) bool
//     ProofNode{ SiblingHash string; IsLeft bool }  // IsLeft=true 表示 sibling 在左侧
func VerifyMerkleProof(leafHashHex string, proof []ProofNode, rootHex string) bool

// VerifyBatch 重算 root 并与 expectedRootHex 比对，返回 (ok, recomputedRoot, err)
func VerifyBatch(entries []EventHashEntry, expectedRootHex string) (bool, string, error)

// IsLegacyBatch 判断 batch 是否为 legacy（merkle_root 为空或等于 batch_root）
func IsLegacyBatch(merkleRoot, batchRoot string) bool
```

**A2. 新建 `apps/cloud-workers-go/internal/protocol/merkle.go`** — 与 A1 完全一致的副本（项目现有 `evidence_hash.go` 已是 cloud-api-go / cloud-workers-go 双副本模式，保持一致）

**A3. C++ 镜像**
- `apps/gateway-cpp/include/aegisdrive_gateway/protocol/protocol_contract.hpp` — 声明 `LeafHash`/`ParentHash`/`BuildMerkleTree`/`GenerateMerkleProof`/`VerifyMerkleProof`/`VerifyBatch`/`IsLegacyBatch` 及 `ProofNode` 结构
- `apps/gateway-cpp/src/protocol/protocol_contract.cpp` — 实现（复用 `::aegisdrive::sha256_hex`，与现有 `EventHash`/`BatchRoot` 同款风格）

### Phase B — DB Schema 迁移

**B1. `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` 新增 `up44`**

```sql
-- evidence_events: 存储 Merkle 叶子与 proof
ALTER TABLE evidence_events
  ADD COLUMN leaf_hash     VARCHAR(64) NULL COMMENT 'Merkle leaf hash (sha256(0x00||event_hash_bytes))',
  ADD COLUMN merkle_index  INT         NULL COMMENT '叶子在 batch 中的索引（按 seq ASC, id ASC）',
  ADD COLUMN merkle_proof  TEXT        NULL COMMENT 'JSON array of {sibling_hash, is_left}';

-- evidence_batches: merkle_root 列已存在（up32），新增 levels 缓存与 legacy 标记
ALTER TABLE evidence_batches
  ADD COLUMN merkle_levels_json LONGTEXT NULL COMMENT 'JSON 数组的数组，缓存每层节点哈希，便于按需重生成 proof',
  ADD COLUMN is_legacy_merkle TINYINT(1) NOT NULL DEFAULT 0 COMMENT '1=merkle_root 实为 concat-hash（历史批次），0=真实 Merkle root';
```

**B2.** 在 `migrationRegister` 列表追加 `up44`（参照现有 `up43` 注册位置）

### Phase C — Worker 计算真实 Merkle root + 生成 proof

**C1. `apps/cloud-workers-go/internal/evidence/worker.go` `ClaimBatch`（[L147-291](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/evidence/worker.go#L147-L291)）**

在 Step 4（L203 `batchRoot := protocol.BatchRoot(hashEntries)`）之后插入：

```go
// 计算真实 Merkle root（新协议字段）
merkleRoot, levels, leafHashes, err := protocol.BuildMerkleTree(hashEntries)
if err != nil {
    return nil, fmt.Errorf("build merkle tree: %w", err)
}
// 为每个事件生成 proof
proofs := make([][]protocol.ProofNode, len(hashEntries))
for i := range hashEntries {
    p, err := protocol.GenerateMerkleProof(hashEntries, i)
    if err != nil {
        return nil, fmt.Errorf("generate merkle proof[%d]: %w", i, err)
    }
    proofs[i] = p
}
levelsJSON, _ := json.Marshal(levels)
```

修改 Step 6 INSERT（L232-243）：
- `batch_root` 仍写入 `batchRoot`（legacy）
- `merkle_root` 改写入 `merkleRoot`（真实，不再写 `batchRoot`）
- 新增 `merkle_levels_json = ?`、`is_legacy_merkle = 0`

新增 Step 6.5 — 回写每个事件的 leaf_hash / merkle_index / merkle_proof：
```sql
UPDATE evidence_events
SET leaf_hash = ?, merkle_index = ?, merkle_proof = ?
WHERE evidence_id = ?
```
（批量循环执行；merkle_proof 序列化为 JSON）

修改返回值 `Batch` 结构（L283-291）：`MerkleRoot: merkleRoot`（不再 `= batchRoot`）

**C2. `apps/cloud-workers-go/internal/anchor/worker.go` `submitBatch`（[L163-321](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-workers-go/internal/anchor/worker.go#L163-L321)）**

修改 L232-237 `w.chain.RecordBatch(...)` 调用：
- 第二参数 `merkleRootHex` 改传 `batch.MerkleRoot`（真实 Merkle root），不再传 `batch.BatchRoot`
- 若 `batch.IsLegacyMerkle == 1`（历史批次重锚场景），仍传 `batch.BatchRoot` 并在 `anchor_error` 注记 "legacy batch anchored with concat-hash"
- 新批次严禁以 concat-hash 冒充 merkle root

需扩展 `Batch` 结构与 `LoadAnchoredBatches` 查询，加载 `is_legacy_merkle` 字段。

### Phase D — Chain Client 读方法（eth_call）

**D1. `apps/cloud-workers-go/internal/chain/abi.go` 新增签名常量**

```go
SigGetBatch          = "getBatch(string)"
SigVerifyBatchExists = "verifyBatchExists(string,string)"
```

**D2. `apps/cloud-workers-go/internal/chain/client.go` 新增 view call 支持**

新增 `callContractView(ctx, to, data) (json.RawMessage, error)` — 复用 `c.call("eth_call", ...)`，`to` 为合约地址，`from` 用零地址，`data` 为 ABI 编码的 selector+args。

新增：
```go
func (c *Client) GetBatchOnChain(ctx, batchID) (onChainMerkleRoot, onChainPrevRoot string, err error)
// eth_call getBatch(batchId) → 解码返回的 tuple，提取 merkleRoot + previousBatchRoot

func (c *Client) VerifyBatchExistsOnChain(ctx, batchID, merkleRoot) (bool, error)
// eth_call verifyBatchExists(batchId, merkleRoot) → 解码 bool
```

需在 `abi.go` 新增 ABI 解码辅助（decode string / bool 返回值）。现有 `packStringCall` 仅做编码，需补充 `decodeStringResult` / `decodeBoolResult`。

### Phase E — 验证服务与 HTTP 端点

**E1. `apps/cloud-api-go/internal/application/evidencesvc/service.go` 新增方法**

```go
type BatchIntegrityReport struct {
    BatchID              string
    IsLegacy             bool   // merkle_root == batch_root 或 merkle_root 为空
    OffChainMerkleOK     bool   // 重算 merkle_root 与 DB merkle_root 比对
    OffChainLegacyOK     bool   // 重算 batch_root 与 DB batch_root 比对（legacy 兼容）
    ProofsOK             bool   // 全部事件 VerifyMerkleProof 通过
    OnChainRootMatch     bool   // 链上 getBatch.merkleRoot 与 DB merkle_root 比对（仅 ANCHORED 批次）
    OnChainChecked       bool
    EventCount           int
    RecomputedMerkleRoot string
    RecomputedBatchRoot  string
    OnChainMerkleRoot    string
    FailedEvents         []string
}

func (s *Service) VerifyBatchIntegrity(ctx, batchID) (*BatchIntegrityReport, error)
func (s *Service) GetMerkleProof(ctx, batchID, evidenceID) (*MerkleProofResponse, error)
func (s *Service) VerifyEventProof(ctx, batchID, evidenceID) (bool, error) // 用 DB 存的 proof+leaf+root 本地验证
```

`VerifyBatchIntegrity` 流程：
1. 加载 batch + 事件列表（按 seq ASC, id ASC）
2. 若 `is_legacy_merkle=1` 或 `merkle_root == batch_root` → IsLegacy=true，仅做 legacy batch_root 重算比对 + 链上 root 比对（链上存的是 concat-hash）
3. 否则：重算 merkle_root（BuildMerkleTree）→ 比对 DB；逐事件 VerifyMerkleProof；若 ANCHORED → GetBatchOnChain 比对
4. 返回完整报告

**E2. `apps/cloud-api-go/internal/http/handlers/evidence_merkle.go`（新文件）**

3 个 handler：
- `VerifyBatchIntegrity` → `POST /evidence/batches/{batchId}/verify-integrity`
- `GetMerkleProof` → `GET /evidence/batches/{batchId}/events/{evidenceId}/merkle-proof`
- `VerifyEventProof` → `POST /evidence/batches/{batchId}/events/{evidenceId}/verify-proof`

**E3. `apps/cloud-api-go/internal/http/router.go`（[L155-166](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/router.go#L155-L166)）**

在 `/evidence` route group 追加 3 条路由。

### Phase F — 测试

**F1. `apps/cloud-api-go/internal/protocol/merkle_test.go`（新文件）** — 覆盖用户要求 #9 全部场景：
- 1 event（单叶子 root = leaf hash）
- 2 events
- 3 events（奇数 duplicate-last）
- 顺序变化 → root 不同
- proof 成功验证
- proof 篡改 → 失败
- leaf 篡改 → 失败
- legacy batch_root 与 merkle_root 同时存在且不同
- 空 batch → error
- IsLegacyBatch 判定

**F2. `apps/cloud-workers-go/internal/protocol/merkle_test.go`（新文件）** — F1 镜像

**F3. `apps/cloud-workers-go/internal/evidence/worker_test.go` 扩展** — 验证新批次 `merkle_root != batch_root`、`is_legacy_merkle=0`、`evidence_events.leaf_hash/merkle_proof` 非空

**F4. `apps/gateway-cpp/src/protocol/protocol_contract_test.cpp` 扩展** — C++ Merkle 函数与 Go 同款测试用例（黄金向量比对：相同输入 Go 与 C++ 产出相同 root/proof）

**F5. `apps/cloud-api-go/internal/application/evidencesvc/service_test.go` 扩展** — VerifyBatchIntegrity 对 legacy 批次与新批次分别测试

### Phase G — 协议文档

**G1. 新建 `docs/protocols/evidence_integrity_contract.md`**

内容（用户要求 #5）：
- `batch_root` 是 legacy concat-hash（deprecated / audit_compat），不再作为 Merkle 证明字段
- `merkle_root` 是真实 Merkle Tree root（新协议完整性证明根）
- 叶子哈希公式：`sha256(0x00 ‖ sha256_bytes(event_hash))`
- 内部节点公式：`sha256(0x01 ‖ left_bytes ‖ right_bytes)`
- 奇数叶子：duplicate-last
- 单叶子：root = leaf_hash
- 空 batch：不允许生成 merkle_root（返回 error）
- 排序规则：`seq ASC, id ASC`
- proof 格式：JSON 数组 `[{sibling_hash, is_left}]`
- 验证闭环：off-chain 重算 root 比对 + 链上 getBatch root 比对 + per-event proof 验证
- 历史批次（`is_legacy_merkle=1` 或 `merkle_root == batch_root`）仅走 legacy batch_root 审计路径，报告标记 legacy，不参与 Merkle proof 验证
- 上链规则：新批次 `registerBatch.merkleRoot` 传真实 merkle_root；历史批次不重锚

**G2. 最终报告文档**（用户要求 #10）— 在现有 release 报告中追加一节，明确声明：
- 历史批次 `batch_root` 为 legacy concat-hash，非真实 Merkle Tree
- 本轮新增真实 `merkle_root` + Merkle proof/verify 闭环
- `batch_root` 保留用于历史审计兼容，不再作为 Merkle Tree 证明字段

## 实施顺序

1. Phase A（协议库）→ F1/F2/F4 单测先行 ✅
2. Phase B（DB 迁移）✅
3. Phase C（worker 改造）→ F3 单测 ⏳（F3 待办）
4. Phase D（chain client 读方法）⏳
5. Phase E（验证服务 + 端点）→ F5 单测 ⏳
6. Phase G（文档）⏳

---

## 续接实施细节（待办阶段）

### Phase D — Chain Client View Call（eth_call 读方法）

**D1. `apps/cloud-workers-go/internal/chain/abi.go` 追加常量与解码辅助**

在现有 `SigRecordAudit` / `SigRegisterBatch` 常量后追加：
```go
SigGetBatch          = "getBatch(string)"
SigVerifyBatchExists = "verifyBatchExists(string,string)"
```

新增解码辅助函数（参照 `packStringCall` 的反向操作）：
```go
// decodeStringResult 解码 eth_call 返回的 ABI 编码 string。
// 输入为 "0x" + 32 字节 offset + 32 字节 length + padded data。
// 失败返回 ("", error)。
func decodeStringResult(rawHex string) (string, error)

// decodeBoolResult 解码 eth_call 返回的 ABI 编码 bool。
// 输入为 "0x" + 32 字节（最后 1 字节 0/1）。
func decodeBoolResult(rawHex string) (bool, error)

// decodeBytes32Result 解码 eth_call 返回的 ABI 编码 bytes32。
// 返回 64 字符 hex（无 0x 前缀）。
func decodeBytes32Result(rawHex string) (string, error)
```

实现要点：
- `trim0x` 去前缀
- `hex.DecodeString` 解码
- string: 前 32 字节为大端 offset（应为 0x20），次 32 字节为 length，后续为 padded data
- bool: 第 32 字节末位 0/1
- bytes32: 直接取前 32 字节 hex

**D2. `apps/cloud-workers-go/internal/chain/client.go` 新增 view call**

新增 `callContractView` 内部方法（复用 `c.call("eth_call", ...)`）：
```go
// callContractView 执行 eth_call 只读调用，返回结果 hex 字符串。
// from 用零地址 0x0000000000000000000000000000000000000000。
func (c *Client) callContractView(ctx context.Context, to, dataHex string) (string, error)
```

参数：
- `to`: 合约地址（用 `ResolveContractAddress("AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY", "GatewayEvidenceAnchorRegistry", AddrGatewayEvidenceAnchorRegistry)`）
- `dataHex`: "0x" + selector + 编码参数

eth_call params 格式：`[{to, data}, "latest"]`

新增两个公开方法：
```go
// GetBatchOnChain 调用 GatewayEvidenceAnchorRegistry.getBatch(batchId) 返回链上锚定的 merkleRoot 与 previousBatchRoot。
// 合约返回 tuple(string merkleRoot, string previousBatchRoot, ...) — 仅取前两个 string 字段。
// 批次不存在时返回 ("", "", nil) 或 error（视合约实现）。
func (c *Client) GetBatchOnChain(ctx context.Context, batchID string) (onChainMerkleRoot, onChainPrevRoot string, err error)

// VerifyBatchExistsOnChain 调用 GatewayEvidenceAnchorRegistry.verifyBatchExists(batchId, merkleRoot) 返回 bool。
func (c *Client) VerifyBatchExistsOnChain(ctx context.Context, batchID, merkleRoot string) (bool, error)
```

实现要点：
- `GetBatchOnChain`：用 `packStringCall(SigGetBatch, batchID)` 编码，`callContractView` 调用，然后解码返回值。合约 `getBatch` 返回多字段 tuple，需用 offset 表解码前两个 string（参照 `packStringCall` 的反向逻辑）。**简化方案**：若合约 `getBatch` 返回多个 string 字段，按 ABI tuple 编码规则：head 区每字段 32 字节 offset，tail 区依次存放 string length+data。可以复用 `decodeStringResult` 配合 offset 偏移读取。
- `VerifyBatchExistsOnChain`：用 `packStringCall(SigVerifyBatchExists, batchID, merkleRoot)` 编码，`callContractView` 调用，`decodeBoolResult` 解码。

**D3. 单元测试**（可选，本轮可只做编译验证；如需测试可在 `client_test.go` 用 mock RPC server）

### Phase E1 — evidencesvc/service.go 验证服务

**E1.1 `apps/cloud-api-go/internal/application/evidencesvc/service.go` 新增结构与方法**

```go
// BatchIntegrityReport 是 VerifyBatchIntegrity 的完整报告。
type BatchIntegrityReport struct {
    BatchID              string   `json:"batch_id"`
    IsLegacy             bool     `json:"is_legacy"`               // true = merkle_root 为空或等于 batch_root（历史批次）
    OffChainMerkleOK     bool     `json:"off_chain_merkle_ok"`     // 重算 merkle_root 与 DB merkle_root 比对（新批次）
    OffChainLegacyOK     bool     `json:"off_chain_legacy_ok"`     // 重算 batch_root 与 DB batch_root 比对（legacy 兼容）
    ProofsOK             bool     `json:"proofs_ok"`               // 全部事件 VerifyMerkleProof 通过（新批次）
    OnChainRootMatch     bool     `json:"on_chain_root_match"`     // 链上 getBatch.merkleRoot 与 DB 比对（仅 ANCHORED）
    OnChainChecked       bool     `json:"on_chain_checked"`        // 是否执行了链上对照
    EventCount           int      `json:"event_count"`
    RecomputedMerkleRoot string   `json:"recomputed_merkle_root"`
    RecomputedBatchRoot  string   `json:"recomputed_batch_root"`
    OnChainMerkleRoot    string   `json:"on_chain_merkle_root"`
    FailedEvents         []string `json:"failed_events"`
}

// MerkleProofResponse 是 GetMerkleProof 的响应。
type MerkleProofResponse struct {
    BatchID    string                 `json:"batch_id"`
    EvidenceID string                 `json:"evidence_id"`
    LeafHash   string                 `json:"leaf_hash"`
    LeafIndex  int                    `json:"leaf_index"`
    Proof      []protocol.ProofNode   `json:"proof"`
    MerkleRoot string                 `json:"merkle_root"`
    IsLegacy   bool                   `json:"is_legacy"`
}
```

新增 3 个方法（挂在 `*EvidenceService` 上，参照 `VerifyChain` 的 `(ctx, db)` 风格）：

```go
// VerifyBatchIntegrity 验证一个批次的完整性：
//   1. 加载 batch + 事件列表（按 seq ASC, id ASC）
//   2. IsLegacy 判定：is_legacy_merkle=1 或 merkle_root == batch_root 或 merkle_root 为空
//   3. 若 IsLegacy: 重算 batch_root 比对（OffChainLegacyOK），跳过 proof 验证
//      否则: 重算 merkle_root（BuildMerkleTree）比对（OffChainMerkleOK）+ 逐事件 VerifyMerkleProof（ProofsOK）
//   4. 若 batch.Status == "ANCHORED" 且 chain client 可用: GetBatchOnChain 比对（OnChainRootMatch）
//      - 新批次比对 merkle_root；legacy 批次比对 batch_root（链上存的是 concat-hash）
//   5. 返回完整报告
func (s *EvidenceService) VerifyBatchIntegrity(ctx context.Context, db *sql.DB, batchID string) (*BatchIntegrityReport, error)

// GetMerkleProof 从 DB 读取单个事件的 leaf_hash + merkle_proof + merkle_index。
// legacy 批次返回 error（"legacy batch has no merkle proof"）。
func (s *EvidenceService) GetMerkleProof(ctx context.Context, db *sql.DB, batchID, evidenceID string) (*MerkleProofResponse, error)

// VerifyEventProof 用 DB 存的 proof+leaf+root 本地验证单个事件。
// 返回 (ok, error)。
func (s *EvidenceService) VerifyEventProof(ctx context.Context, db *sql.DB, batchID, evidenceID string) (bool, error)
```

实现要点：
- 加载 batch：`SELECT batch_root, merkle_root, is_legacy_merkle, status, event_count FROM evidence_batches WHERE batch_id = ?`
- 加载事件：`SELECT evidence_id, COALESCE(current_hash, event_hash, evidence_id), COALESCE(seq, 0), leaf_hash, merkle_index, merkle_proof FROM evidence_events WHERE batch_id = ? ORDER BY seq ASC, id ASC`
- 重算 merkle_root：`protocol.BuildMerkleTree(hashEntries)` — 与 worker 同款
- 重算 batch_root：`protocol.BatchRoot(hashEntries)` — legacy
- 链上对照：`EvidenceService` 当前不持有 chain client；**决策**：本轮 `VerifyBatchIntegrity` 接受可选 `chainClient *chain.Client` 参数。为避免破坏现有 `EvidenceService` 结构，**采用方案**：新增 `VerifyBatchIntegrityWithChain(ctx, db, batchID, chainClient)`，原 `VerifyBatchIntegrity(ctx, db, batchID)` 内部调用前者传 nil（跳过链上对照，OnChainChecked=false）。Handler 层根据配置决定是否注入 chain client。
- proof 验证：`protocol.VerifyMerkleProof(leafHash, proof, root)` — proof 从 `merkle_proof` JSON 反序列化为 `[]protocol.ProofNode`

**E1.2 chain client 跨模块引用问题**
- `cloud-api-go` 与 `cloud-workers-go` 是独立模块，`chain.Client` 在 `cloud-workers-go/internal/chain`
- **决策**：在 `cloud-api-go` 不直接依赖 `cloud-workers-go`。本轮 `VerifyBatchIntegrity` 的链上对照通过 **接口注入** 实现：
  ```go
  // 在 evidencesvc/service.go 定义接口
  type ChainBatchViewer interface {
      GetBatchOnChain(ctx context.Context, batchID string) (merkleRoot, prevRoot string, err error)
  }
  ```
  `VerifyBatchIntegrityWithChain` 接受 `ChainBatchViewer` 接口；`cloud-workers-go/internal/chain.Client` 已天然满足该接口（duck typing）。Handler 层在启动时根据配置注入实现（或在 cloud-api-go 内部实现一个轻量 RPC client 调用 cloud-workers-go，但本轮**不做**——handler 直接传 nil 跳过链上对照，OnChainChecked=false，并在响应中提示"chain view not configured"）。
- **简化**：本轮 Phase E 只做链下验证闭环（重算 root + proof 验证）；链上对照闭环留待后续 wiring（在 Phase D 实现完成后，handler 可选注入）。文档 G1 须说明链上对照是可选扩展点。

### Phase E2 — evidence_merkle.go Handler 文件

**E2.1 新建 `apps/cloud-api-go/internal/http/handlers/evidence_merkle.go`**

参照 `evidence_extra.go` 的 `Handlers` 接收者风格 + `response` 包响应风格：

```go
package handlers

import (
    "encoding/json"
    "net/http"

    "github.com/go-chi/chi/v5"

    "aegisdrive/cloud-api-go/internal/application/evidencesvc"
    "aegisdrive/cloud-api-go/internal/http/response"
)

// VerifyBatchIntegrity POST /evidence/batches/{batchId}/verify-integrity
func (h *Handlers) VerifyBatchIntegrity(w http.ResponseWriter, r *http.Request) {
    batchID := chi.URLParam(r, "batchId")
    if batchID == "" {
        response.JSON(w, http.StatusBadRequest, map[string]string{"error": "batch_id required"})
        return
    }
    svc := evidencesvc.NewEvidenceService()
    report, err := svc.VerifyBatchIntegrity(r.Context(), h.DB, batchID)
    if err != nil {
        response.JSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
        return
    }
    response.JSON(w, http.StatusOK, report)
}

// GetMerkleProof GET /evidence/batches/{batchId}/events/{evidenceId}/merkle-proof
func (h *Handlers) GetMerkleProof(w http.ResponseWriter, r *http.Request) {
    batchID := chi.URLParam(r, "batchId")
    evidenceID := chi.URLParam(r, "evidenceId")
    // ... 同款
}

// VerifyEventProof POST /evidence/batches/{batchId}/events/{evidenceId}/verify-proof
func (h *Handlers) VerifyEventProof(w http.ResponseWriter, r *http.Request) {
    batchID := chi.URLParam(r, "batchId")
    evidenceID := chi.URLParam(r, "evidenceId")
    // ... 返回 {verified: bool}
}
```

参照 [evidence_extra.go](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/handlers/evidence_extra.go) 的 `h.DB` 字段、`response.JSON` 调用风格。

### Phase E3 — router.go 路由注册

**E3.1 修改 `apps/cloud-api-go/internal/http/router.go`（[L155-166](file:///c:/Users/29170/Desktop/AegisDrive/apps/cloud-api-go/internal/http/router.go#L155-L166)）**

在 `/evidence` route group 内追加 3 条路由（位于现有 `r.Post("/tamper-check", h.TamperCheck)` 之后）：
```go
r.Post("/batches/{batchId}/verify-integrity", h.VerifyBatchIntegrity)
r.Get("/batches/{batchId}/events/{evidenceId}/merkle-proof", h.GetMerkleProof)
r.Post("/batches/{batchId}/events/{evidenceId}/verify-proof", h.VerifyEventProof)
```

### Phase F3 — evidence/worker_test.go 扩展

**F3.1 修改 `apps/cloud-workers-go/internal/evidence/worker_test.go`**

现有文件仅有 `TestBatchRootReproducibility`。追加 Merkle 相关测试（**不需 DB**，只测协议层逻辑）：
```go
func TestNewBatchWritesRealMerkleRoot(t *testing.T) {
    // 构造 hashEntries，调用 protocol.BuildMerkleTree 得 expectedRoot
    // 调用 protocol.BatchRoot 得 legacyRoot
    // 断言 expectedRoot != legacyRoot（证明新批次 merkle_root != batch_root）
    // 断言 IsLegacyMerkle 判定逻辑：is_legacy_merkle=0 时 IsLegacyBatch(root, root)=false
}

func TestLegacyBatchDetection(t *testing.T) {
    // merkle_root == batch_root → IsLegacyBatch=true
    // merkle_root == "" → IsLegacyBatch=true
    // merkle_root != batch_root 且均非空 → IsLegacyBatch=false
}

func TestPerEventProofFields(t *testing.T) {
    // 构造 3 个事件，BuildMerkleTree + GenerateMerkleProof
    // 断言每个事件 leaf_hash 非空、merkle_proof JSON 非空、merkle_index 在范围内
    // 断言 VerifyMerkleProof(leafHash, proof, root) 全部通过
}
```

**注**：完整 worker 集成测试（带 DB）本轮不做，因为现有 `worker_test.go` 也是无 DB 单测风格。端到端验证靠手工触发。

### Phase F4 — C++ test_protocol_contract.cpp 扩展

**F4.1 修改 `apps/gateway-cpp/tests/test_protocol_contract.cpp`**

参照现有 `CHECK_EQ` 宏 + `test_*` 函数风格。新增 Merkle 黄金向量测试，**值必须与 Go 测试中的黄金向量一致**（从 `cloud-api-go/internal/protocol/merkle_test.go` 拷贝）：

```cpp
void test_merkle_single_leaf() {
    // 单叶子 root = leaf_hash
    // 输入 event_hash = "abc..."（与 Go 测试同款）
    // 期望 root = LeafHash(event_hash) = sha256(0x00 || bytes(event_hash))
    std::string eventHash = "...";  // 与 Go 测试一致
    std::string leaf = aegisdrive::protocol::MerkleLeafHash(eventHash);
    auto result = aegisdrive::protocol::BuildMerkleTree({{1, eventHash}});
    CHECK_EQ(result.root, leaf);
}

void test_merkle_two_leaves() { /* 与 Go 测试一致 */ }
void test_merkle_three_leaves_odd() { /* duplicate-last */ }
void test_merkle_order_matters() { /* 反序 root 不同 */ }
void test_merkle_proof_verify() { /* proof 成功 */ }
void test_merkle_proof_tamper() { /* proof 篡改失败 */ }
void test_merkle_leaf_tamper() { /* leaf 篡改失败 */ }
void test_merkle_empty_error() { /* 空 batch 返回 error */ }
```

在 `main()` 中调用这些测试函数。

**黄金向量来源**：从 `cloud-api-go/internal/protocol/merkle_test.go` 的 hardcoded 期望值拷贝，确保 Go 与 C++ 字节级一致。

### Phase F5 — evidencesvc/service_test.go 扩展

**F5.1 修改 `apps/cloud-api-go/internal/application/evidencesvc/service_test.go`**

参照现有测试风格，新增：
```go
func TestVerifyBatchIntegrity_LegacyBatch(t *testing.T) {
    // mock DB: batch_root == merkle_root, is_legacy_merkle=1
    // 期望 IsLegacy=true, OffChainLegacyOK=true, OffChainMerkleOK=false, ProofsOK=false
}

func TestVerifyBatchIntegrity_NewBatch(t *testing.T) {
    // mock DB: merkle_root != batch_root, is_legacy_merkle=0, leaf_hash/merkle_proof 非空
    // 期望 IsLegacy=false, OffChainMerkleOK=true, ProofsOK=true
}

func TestVerifyBatchIntegrity_TamperedBatch(t *testing.T) {
    // mock DB: merkle_root 被篡改
    // 期望 OffChainMerkleOK=false
}
```

**注**：若现有 service_test.go 不用 mock DB 而是真 DB，参照其风格；若过于复杂，本轮 F5 可降级为只测试 `IsLegacyBatch` 判定逻辑 + `protocol.VerifyBatch` 调用（不调 DB）。

### Phase G1 — 协议契约文档

**G1.1 新建 `docs/protocols/evidence_integrity_contract.md`**

内容结构（用户要求 #5 + #10）：

```markdown
# Evidence Integrity Contract

## 字段语义

### batch_root（LEGACY / DEPRECATED）
- 类型：VARCHAR(128)
- 语义：线性拼接哈希 sha256_hex(join(sorted_by_seq(event_hashes), "|"))
- 状态：deprecated / audit_compat
- 用途：仅用于历史批次审计兼容，不再作为 Merkle Tree 证明字段
- 不允许在新协议中宣称为 Merkle root

### merkle_root（CURRENT）
- 类型：VARCHAR(128)
- 语义：真实 Merkle Tree root
- 新批次（is_legacy_merkle=0）必须存储真实 Merkle root
- 历史批次（is_legacy_merkle=1）此字段为空或等于 batch_root

### is_legacy_merkle
- 0 = merkle_root 是真实 Merkle Tree root
- 1 = merkle_root 实为 concat-hash（历史批次）

### leaf_hash / merkle_index / merkle_proof
- leaf_hash = sha256(0x00 || event_hash_bytes)
- merkle_index = 叶子在 batch 中的索引（按 seq ASC, id ASC）
- merkle_proof = JSON 数组 [{sibling_hash, is_left}]

## Merkle Tree 规范

### 叶子哈希
sha256(0x00 || bytes(event_hash))

### 内部节点哈希
sha256(0x01 || left_bytes || right_bytes)

### 奇数叶子处理
duplicate-last（复制当前层最后一个节点作为右孩子）

### 单叶子 batch
root = leaf_hash

### 空 batch
不允许生成 merkle_root（BuildMerkleTree 返回 error）

### 排序规则
按 sequence_number ASC, id ASC（项目现有权威顺序）

## Proof 格式
JSON 数组 [{sibling_hash, is_left}]
- sibling_hash: 兄弟节点 hex 哈希
- is_left: true = 兄弟在左侧（当前节点是右孩子）；false = 兄弟在右侧

## 验证闭环

### 链下验证（VerifyBatchIntegrity）
1. 加载 batch + 事件
2. IsLegacy 判定
3. 重算 root 比对 DB
4. 逐事件 VerifyMerkleProof
5. 返回 BatchIntegrityReport

### 链上对照（可选扩展点）
- 新批次：GetBatchOnChain(batchId).merkleRoot == DB.merkle_root
- legacy 批次：GetBatchOnChain(batchId).merkleRoot == DB.batch_root（链上存的是 concat-hash）
- 需要 ChainBatchViewer 接口注入

## 上链规则

### 新批次（is_legacy_merkle=0）
- registerBatch.merkleRoot 参数传真实 merkle_root
- 严禁以 concat-hash 冒充

### 历史批次（is_legacy_merkle=1）
- 不重锚
- 保持原 batch_root 上链记录
- 审计走 legacy 路径

## 历史声明（用户要求 #10）

历史批次 `batch_root` 为 legacy concat-hash，非真实 Merkle Tree。
本轮已新增真实 `merkle_root` + Merkle proof/verify 闭环。
`batch_root` 保留用于历史审计兼容，不再作为 Merkle Tree 证明字段。

## Out of Scope
- Solidity 合约引入 OpenZeppelin MerkleProof.sol（v2 合约再切换）
- 历史批次 merkle_root 回填 / 重锚
- 周期性后台验证 worker（本轮提供按需端点）
- Console Web 前端展示 Merkle proof
```

## Verification Steps

每阶段验证命令：
```powershell
# Phase A/B
cd apps\cloud-api-go; go test ./internal/protocol/... -run Merkle -v
cd apps\cloud-workers-go; go test ./internal/protocol/... -run Merkle -v
cd apps\gateway-cpp; .\aegis-cpp-check.ps1  # 含 protocol_contract_test

# Phase C
cd apps\cloud-workers-go; go test ./internal/evidence/... -v; go vet ./...; go build ./...

# Phase D/E
cd apps\cloud-api-go; go test ./internal/application/evidencesvc/... -v; go vet ./...; go build ./...
cd apps\cloud-workers-go; go test ./internal/chain/... -v

# 端到端（手工）
# 1. 启动栈，触发 OTA E2E 生成新批次
# 2. 查询 evidence_batches：确认新批次 merkle_root != batch_root，is_legacy_merkle=0
# 3. 查询 evidence_events：确认 leaf_hash/merkle_proof 非空
# 4. POST /evidence/batches/{batchId}/verify-integrity → 全部 OK
# 5. GET /evidence/batches/{batchId}/events/{evidenceId}/merkle-proof → 返回 proof
# 6. 对历史批次调用 verify-integrity → IsLegacy=true，OffChainLegacyOK=true，OnChainRootMatch=true（链上存的是 concat-hash）
# 7. 链上 getBatch 读回 merkleRoot，与新批次 DB merkle_root 一致

# 全量回归
.\verify_full.ps1
```

## Out of Scope（本轮不处理）

- Solidity 合约引入 OpenZeppelin `MerkleProof.sol`（v2 合约再切换）
- `gatewayIdHash` / `policyHash` / `gatewaySignatureHash` 占位符问题（v2 处理）
- 历史批次 merkle_root 回填 / 重锚（保持 legacy）
- 周期性后台验证 worker（本轮提供按需端点 + CLI 可触发；后台调度留待后续）
- Console Web 前端展示 Merkle proof（本轮仅 API）
