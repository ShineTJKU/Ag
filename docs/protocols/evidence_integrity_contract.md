# Evidence Integrity Protocol Specification

- **文档日期**: 2026-07-04 (第二轮：batch_root 字段彻底删除)
- **文档性质**: 证据完整性协议（Merkle-only — batch_root 字段已删除）
- **关联文档**: `docs/architecture/aegisdrive_protocol_contract_v1.md` §8
- **状态**: FULL — true `merkle_root` 是唯一完整性根，原 concat-hash `batch_root` 字段已从 DB / 协议层 / worker / service / handler / 前端 / 测试 / CLI 完全删除

---

## 1. 背景与迁移策略

### 1.1 历史实现（已完全删除）

AegisDrive 早期 `evidence_batches.batch_root` 字段实现的是 **ordered batch digest（线性拼接哈希）**，不是标准 Merkle Tree：

```
batch_root = sha256_hex(join(sorted_by(sequence_number, event_hash), "|"))
```

该公式按 `sequence_number` 排序后用 `|` 拼接所有 `event_hash`，再做一次 SHA256。它**只能证明批次内事件集合的有序摘要**，无法为单个事件生成独立的 Merkle proof，也无法做 O(log n) 的成员验证。

**当前状态**：
- `batch_root` DB 列已通过 migration up45 DROP COLUMN 删除
- `is_legacy_merkle` DB 列已通过 migration up45 DROP COLUMN 删除
- `protocol.BatchRoot(entries)` 函数已从 Go (cloud-api-go / cloud-workers-go) 和 C++ 协议层完全删除（C++ 保留 stub 仅作链接兼容，返回空字符串）
- 所有 batch_root / OffChainLegacyOK / RecomputedBatchRoot 测试已删除或改写

### 1.2 当前实现：True Merkle Tree（RFC 6962）

当前版本 Evidence batch 完整性根唯一由 true Merkle root（RFC 6962 domain-separated）承载，存储在 `evidence_batches.merkle_root` 字段，并实现 leaf / levels / proof generation / proof verification 完整闭环。

### 1.3 迁移策略：batch_root 字段彻底删除

- **`batch_root` 数据库列已删除** — migration up45 DROP COLUMN batch_root + DROP COLUMN is_legacy_merkle + DROP INDEX uniq_evidence_batches_root
- **`batch_root` 不再作为兼容镜像字段** — 系统中不再出现 `batch_root` 作为 evidence batch root 字段
- `merkle_root` 是**唯一完整性证明根**
- 所有新 batch 必须有 `merkle_root` / `merkle_levels_json` / `leaf_hash` / `merkle_index` / `merkle_proof`
- Anchor worker 上链 root 来自 `merkle_root`
- 旧测试数据已 reset，**不维护 legacy concat-hash 兼容路径**
- 旧 batch 如无 proof，视为 not merkle-enabled，需要 reset/rebatch

---

## 2. 字段定义

### 2.1 merkle_root (CANONICAL — 唯一完整性根)

| 属性 | 值 |
|------|-----|
| 算法 | RFC 6962 domain-separated Merkle Tree |
| leaf hash | `sha256(0x00 \|\| event_hash_bytes)` |
| inner hash | `sha256(0x01 \|\| left_bytes \|\| right_bytes)` |
| 单叶子 | `root = leaf_hash`（标准做法） |
| 奇数叶子 | **duplicate-last**（复制当前层最后一个节点作为右孩子） |
| 空 batch | 返回 error（`BuildMerkleTree` 返回 error），不生成 merkle_root |
| 排序 | **SequenceNumber ASC**（项目现有权威顺序） |
| hex 严格性 | `event_hash` **必须**是合法 64 字符 hex；非法输入返回 error，**不允许 fallback 到 raw string bytes / ASCII 拼接** |

### 2.1.1 严格 hex 验证（硬约束）

`BuildMerkleTree` / `GenerateMerkleProof` / `VerifyBatch` / `VerifyMerkleProof` 入口强制验证所有 `event_hash` / `leaf_hash` / `sibling_hash` / `root` 是合法 64 字符 lowercase hex。违反时：

- Go: `BuildMerkleTree` / `GenerateMerkleProof` / `VerifyBatch` 返回 `error`
- Go: `VerifyMerkleProof` 返回 `false`
- C++: `BuildMerkleTree` / `GenerateMerkleProof` / `VerifyBatch` 返回 `ok=false`
- C++: `VerifyMerkleProof` 返回 `false`

**禁止**：
- fallback 到 raw string bytes（`[]byte(eventHashHex)`）
- 按 ASCII 字符串拼接
- 对 event_hash 再二次 sha256 后再作为 leaf 输入
- 用 concat-hash 冒充 Merkle root

### 2.2 Per-event 字段

所有新 batch 的 evidence_events 必须写入：

| 字段 | 类型 | 说明 |
|------|------|------|
| `leaf_hash` | varchar(64) | `sha256(0x00 \|\| event_hash_bytes)`，64 字符 hex |
| `merkle_index` | int | 叶子在 batch 中的索引（按 SequenceNumber ASC） |
| `merkle_proof` | json | `[]ProofNode`，单叶子 batch 为 `[]`（空数组） |

### 2.3 evidence_batches 表 schema（batch_root 删除后）

| 字段 | 类型 | 说明 |
|------|------|------|
| `batch_id` | VARCHAR(128) PK | 批次唯一标识 |
| `merkle_root` | VARCHAR(128) NOT NULL | RFC 6962 true Merkle root — 唯一完整性根 |
| `merkle_levels_json` | LONGTEXT | 树层级 JSON |
| `event_count` | INT | 事件数 |
| `first_event_id` / `last_event_id` | VARCHAR(128) | 首尾事件 ID |
| `status` | VARCHAR(32) | 批次状态 |
| `tx_hash` / `block_number` / `block_hash` | | 链上锚定信息 |
| `worker_id` / `retry_count` / `next_retry_at` / `last_error` | | worker 字段 |
| `created_at` / `updated_at` / `anchored_at` | | 时间戳 |

**不再存在**：`batch_root`、`is_legacy_merkle`

---

## 3. Merkle Proof

### 3.1 ProofNode 结构

```
ProofNode = {
    sibling_hash: string  // 兄弟节点的 hex hash
    is_left:      bool     // true=兄弟在左(当前是右孩子)，false=兄弟在右(当前是左孩子)
}
```

### 3.2 函数签名

- `BuildMerkleTree(entries)` — 构建 Merkle Tree，返回 (root, levels, leafHashes, err)
- `GenerateMerkleProof(entries, leaf_index)` — 返回从叶子到 root 的兄弟路径
- `VerifyMerkleProof(leaf_hash, proof, root)` — 从叶子逐层 hash 至 root 并比对
- `VerifyBatch(entries, expected_root)` — 重算 root 并与预期比对

> **注**：`protocol.BatchRoot(entries)` 函数已从协议层完全删除（Go 端）。C++ 端保留 stub 返回空字符串仅为链接兼容性，不再承载任何语义。

### 3.3 边界情况

- **单叶子 batch**：空 proof `[]`，`leaf_hash == root` 即验证通过
- **奇数叶子**：duplicate-last，最后一个节点与自身配对
- **空 batch**：`BuildMerkleTree` 返回 error，不生成 merkle_root
- **leaf_index 越界**：`GenerateMerkleProof` 返回 error

---

## 4. Not-Merkle-Enabled 检测

`IsLegacyBatch(merkle_root)` 单参数签名用于识别"未启用 Merkle 的旧 batch"：

| 条件 | IsLegacy | 含义 |
|------|----------|------|
| `merkle_root` 为空 | `true` | not merkle-enabled — 返回失败 |
| `merkle_root` 非空 | `false` | merkle-enabled — 走 Merkle 验证 |

> **注**：Merkle-only 迁移后，`batch_root` 字段已从 DB 删除，`IsLegacyBatch` 签名从双参数 `(merkleRoot, batchRoot)` 简化为单参数 `(merkleRoot)`，只检查 `merkle_root == ""`。

遇到 `IsLegacyBatch=true` 的旧数据时，主流程直接返回失败：

```
409 MERKLE_NOT_ENABLED
"batch is not merkle-enabled; reset/rebatch required"
```

---

## 5. 锚定策略（Merkle-only）

### 5.1 Anchor Worker

- `submitBatch` **只使用** `batch.MerkleRoot` 上链
- `batchRecord` struct 不再包含 `BatchRoot` / `IsLegacyMerkle` 字段
- SELECT SQL 不再查询 `batch_root` / `is_legacy_merkle`
- 如果 `batch.MerkleRoot` 为空，直接失败（`recordRetryableFailure`）
- `RecordBatch` 的 `merkleRootHex` 参数必须来自 true `merkle_root`
- `chain_anchors` / `evidence_batches` 中记录的 anchor root 必须等于 `merkle_root`
- `previousBatchRoot` SQL 已改为 `SELECT merkle_root`

### 5.2 链上合约

- 链上合约 `GatewayEvidenceAnchorRegistry.registerBatch` 锚定 `merkle_root`
- `getBatch(batchId)` 返回 14-field `EvidenceBatch` struct，其中 `merkleRoot` 字段存储真实 Merkle root
- `VerifyBatchExistsOnChain(batchId, merkle_root)` 返回 true

### 5.3 硬约束

- **禁止** 把 concat-hash 冒充 Merkle root 上链
- **禁止** 使用任何 `batch_root` 字段作为 anchor root（字段已删除）
- 新批次 `merkle_root` 为唯一 true Merkle root

---

## 6. 验证闭环（Merkle-only）

### 6.1 Off-chain 重算

**所有 batch**（无 legacy 路径）：
1. 检查 `merkle_root` 非空、`merkle_levels_json` 非空、`leaf_hash` 非空、`merkle_index` 非空、`merkle_proof` 可解析
2. `BuildMerkleTree(event_hashes)` 重算 `merkle_root`
3. 比对 DB 存储的 `merkle_root` 与重算值（`OffChainMerkleOK`）
4. 逐事件 `VerifyMerkleProof(leaf_hash, proof, merkle_root)`（`ProofsOK`）

**旧 batch（无 proof）**：
- 返回失败：`"batch is not merkle-enabled; reset/rebatch required"`
- **不**走 legacy audit_compat 路径
- **不**重算 `batch_root` 作为成功路径（字段已删除）

### 6.2 On-chain 对照

- `chain.Client.GetBatchOnChain(batchID)` 通过 `eth_call` 读取链上 root
- 与 DB `merkle_root` 比对（仅 `ANCHORED` 批次）
- `OnChainChecked = true` 仅当 `ChainBatchViewer` 接口注入
- 链上 root 必须等于 DB `merkle_root`（`OnChainRootMatch`）

### 6.3 BatchIntegrityReport 结构（batch_root 字段已删除）

```
{
    "batch_id":               string
    "is_legacy":              bool    // false for all new batches; true = not merkle-enabled (失败)
    "off_chain_merkle_ok":    bool    // 重算 merkle_root 比对
    "proofs_ok":              bool    // 逐事件 proof 验证
    "on_chain_root_match":    bool    // ANCHORED 批次链上比对
    "on_chain_checked":       bool    // 是否执行了链上对照
    "event_count":            int
    "recomputed_merkle_root": string
    "on_chain_merkle_root":   string
    "failed_events":          []string
}
```

**已删除字段**（不再出现在响应中）：
- `off_chain_legacy_ok` — legacy 路径已删除
- `recomputed_batch_root` — batch_root 字段已删除

---

## 7. HTTP 端点

| Method | Path | 用途 |
|--------|------|------|
| POST | `/api/v1/evidence/batches/{batchId}/verify-integrity` | 触发完整验证闭环，返回 `BatchIntegrityReport` |
| GET | `/api/v1/evidence/batches/{batchId}/events/{evidenceId}/merkle-proof` | 获取单事件 Merkle proof |
| POST | `/api/v1/evidence/batches/{batchId}/events/{evidenceId}/verify-proof` | 本地验证单事件 proof |

### 7.1 响应字段约束

**verify-integrity** 响应 `data` 字段（不包含 batch_root / off_chain_legacy_ok / recomputed_batch_root）：
- `batch_id`, `is_legacy`, `off_chain_merkle_ok`, `proofs_ok`, `on_chain_root_match`, `on_chain_checked`, `event_count`, `recomputed_merkle_root`, `on_chain_merkle_root`, `failed_events`

**merkle-proof** 响应 `data` 字段（不包含 batch_root）：
- `batch_id`, `evidence_id`, `leaf_hash`, `leaf_index`, `proof`, `merkle_root`, `is_legacy`

**verify-proof** 响应 `data` 字段：
- `verified`

### 7.2 旧 batch 响应

旧 batch（无 proof）请求 `merkle-proof` 或 `verify-proof` 时返回：

```
HTTP 409
{
    "code": "MERKLE_NOT_ENABLED",
    "message": "batch is not merkle-enabled; reset/rebatch required"
}
```

`verify-integrity` 对旧 batch 返回 `is_legacy=true`、`off_chain_merkle_ok=false`、`proofs_ok=false`、`failed_events=["batch is not merkle-enabled; reset/rebatch required"]`。

**注**：HTTP handler 层不持有 `ChainBatchViewer`，故 `OnChainChecked=false`。需要链上对照时通过服务层 `VerifyBatchIntegrityWithChain` 注入，或使用 `verify-onchain-merkle` CLI 工具。

---

## 8. 跨语言 Parity

| 语言 | 实现位置 |
|------|----------|
| Go (cloud-api) | `apps/cloud-api-go/internal/protocol/merkle.go` |
| Go (cloud-workers) | `apps/cloud-workers-go/internal/protocol/merkle.go` |
| C++ (gateway) | `apps/gateway-cpp/src/protocol/protocol_contract.cpp` |

### 8.1 黄金向量

3-leaf 输入（pin 在 Go/C++ 测试中，**不得运行时重算**）：

```
event_hash[0] = aaaa1111bbbb2222cccc3333dddd4444eeee5555ffff6666aaaa1111bbbb2222
event_hash[1] = bbbb1111cccc2222dddd3333eeee4444ffff5555aaaa6666bbbb1111cccc2222
event_hash[2] = cccc1111dddd2222eeee3333ffff4444aaaa5555bbbb6666cccc1111dddd2222

merkle_root   = 4302585f6fcf39d6522f1a6d1699ed83b4bc99db7e8e6b58a89cc7a1e378d3aa
leaf_hash[0]  = 98522b22b5d3632464471b1ea2666eefd72e87d5813dde2206cbe74b4a32e063
leaf_hash[1]  = 0575af6e77e9c30b5896a39d2ea992fd16de685037041f1172c4fabba20e17a0
leaf_hash[2]  = 941754ed4c2a24d53cd935dc4f0bf8b8e8d835478abd6dc3dd203fb67ec9a57d
```

### 8.2 Parity 测试位置

| 测试 | 文件 |
|------|------|
| Go golden | `apps/cloud-api-go/internal/protocol/merkle_golden_test.go::TestMerkleGoldenVector_PinnedForCppParity` |
| C++ golden | `apps/gateway-cpp/tests/test_protocol_contract.cpp::test_merkle_golden_vector_parity` |
| Service-layer | `apps/cloud-api-go/internal/application/evidencesvc/service_test.go::TestVerifyBatchIntegrity_GoldenVectorParity` |

---

## 9. 测试覆盖矩阵

| 场景 | Go merkle_test | Go golden | Go worker_test | Go service_test | C++ test |
|------|:---:|:---:|:---:|:---:|:---:|
| 1 个 event | ✅ | | | ✅ | ✅ |
| 2 个 events | ✅ | | | ✅ | ✅ |
| 3 个 events 奇数叶子 | ✅ | ✅ | ✅ | ✅ | ✅ |
| 顺序变化 root 不同 | ✅ | | | ✅ | ✅ |
| proof 成功验证 | ✅ | | ✅ | ✅ | ✅ |
| proof 篡改失败 | ✅ | | | ✅ | ✅ |
| leaf 篡改失败 | ✅ | | | ✅ | ✅ |
| 空 batch 返回 error | ✅ | | | | ✅ |
| invalid hex 返回 error | ✅ | | | | ✅ |
| new batch `merkle_root` 非空 | | | ✅ | | |
| new batch `merkle_levels_json` 非空 | | | ✅ | | |
| new batch `leaf_hash` 非空 | | | ✅ | | |
| new batch `merkle_index` 非空 | | | ✅ | | |
| new batch `merkle_proof` 字段存在 | | | ✅ | | |
| VerifyBatchIntegrity true | | | | ✅ | |
| VerifyMerkleProof true | | | ✅ | ✅ | ✅ |
| anchor worker 只使用 merkle_root | | | | ✅ | |
| DB schema 不存在 batch_root | | | ✅ | | |
| API response 不包含 batch_root | | | | ✅ | |
| 旧 batch 无 proof → 失败 | | | ✅ | ✅ | ✅ |
| golden parity | | ✅ | | ✅ | ✅ |

---

## 10. 迁移声明（batch_root 字段彻底删除）

> **原 concat-hash `batch_root` 逻辑已完全删除。**
>
> **true `merkle_root` 是唯一完整性证明根。**
>
> **`batch_root` 数据库列、协议函数、worker 字段、service 字段、handler 响应、前端展示、测试用例全部删除。**
>
> **系统中不再出现 `batch_root` 作为 evidence batch root 字段。**

- `evidence_batches.batch_root` DB 列已 DROP COLUMN（migration up45）
- `evidence_batches.is_legacy_merkle` DB 列已 DROP COLUMN（migration up45）
- `evidence_batches` UNIQUE KEY `uniq_evidence_batches_root` 已 DROP INDEX
- `protocol.BatchRoot(entries)` Go 函数已删除；C++ 保留 stub 返回空字符串
- `IsLegacyBatch` 签名从 `(merkleRoot, batchRoot)` 简化为 `(merkleRoot)`
- evidence worker `Batch` struct 不含 `BatchRoot` / `IsLegacyMerkle`
- evidence worker INSERT 不写 `batch_root` / `is_legacy_merkle`
- anchor worker `batchRecord` struct 不含 `BatchRoot` / `IsLegacyMerkle`
- anchor worker SELECT 不查 `batch_root` / `is_legacy_merkle`
- anchor worker `submitBatch` 只使用 `batch.MerkleRoot`
- evidencesvc `BatchIntegrityReport` 不含 `OffChainLegacyOK` / `RecomputedBatchRoot`
- evidencesvc `loadBatchRow` SQL 只查 `merkle_root`
- HTTP handler response 不返回 `batch_root` / `off_chain_legacy_ok` / `recomputed_batch_root`
- 前端 TypeScript 类型 `EvidenceBatch` 不含 `batch_root` / `is_legacy_merkle`
- 前端 TypeScript 类型 `BatchIntegrityReport` 不含 `off_chain_legacy_ok` / `recomputed_batch_root`
- 前端 batch_root compat mirror 展示已删除
- `verify-onchain-merkle` CLI 不查 / 不显示 `batch_root` / `is_legacy_merkle`
- 所有 batch_root / OffChainLegacyOK / RecomputedBatchRoot 测试已删除或改写
- 旧测试数据已 reset，不维护 legacy concat-hash 兼容路径
- 旧 batch 如无 proof，视为 not merkle-enabled，需要 reset/rebatch
- **禁止** 把 concat-hash 冒充 Merkle root 上链或写入 `merkle_root` 字段
