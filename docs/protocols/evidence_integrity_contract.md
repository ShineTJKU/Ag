# Evidence Integrity Protocol Specification

- **文档日期**: 2026-07-04
- **文档性质**: 证据完整性协议（batch_root legacy / merkle_root true Merkle）
- **关联文档**: `docs/architecture/aegisdrive_protocol_contract_v1.md` §8
- **状态**: FULL（off-chain 闭环完整）/ PARTIAL（on-chain 锚定仍用 batch_root 兼容，v2 合约切换待办）

---

## 1. 背景与迁移策略

### 1.1 历史实现

AegisDrive 早期 `evidence_batches.batch_root` 字段实现的是 **ordered batch digest（线性拼接哈希）**，不是标准 Merkle Tree：

```
batch_root = sha256_hex(join(sorted_by(sequence_number, event_hash), "|"))
```

该公式按 `sequence_number` 排序后用 `|` 拼接所有 `event_hash`，再做一次 SHA256。它**只能证明批次内事件集合的有序摘要**，无法为单个事件生成独立的 Merkle proof，也无法做 O(log n) 的成员验证。

### 1.2 本轮补全

本轮新增 **真正的 Merkle Tree**（RFC 6962 domain-separated），启用 `evidence_batches.merkle_root` 字段存储真实 Merkle root，并实现 leaf / levels / proof generation / proof verification 完整闭环。

### 1.3 迁移策略：并行新增（Recommended）

- **不删除、不重命名、不覆盖** 现有 `batch_root`
- `batch_root` 保持 legacy concat-hash 语义，用于兼容历史 evidence batch、已有锚定记录、旧审计报告和旧测试
- `merkle_root` 必须存储真正的 Merkle Tree root，**不得继续存 concat-hash**
- 新 batch 写入时同时写 `batch_root`（legacy）和 `merkle_root`（true Merkle）
- `batch_root` 标记为 **deprecated / legacy / audit_compat**，不再在新协议中宣称为 Merkle root

---

## 2. 字段定义

### 2.1 batch_root (LEGACY)

| 属性 | 值 |
|------|-----|
| 公式 | `sha256_hex(join(sorted_by(seq, event_hash), "\|"))` |
| 状态 | **deprecated**，仅用于历史兼容 |
| 用途 | 旧批次审计、旧锚定记录比对、旧测试 |
| 禁止 | 不可作为 Merkle Tree 证明字段；不得冒充 Merkle root 上链 |

### 2.2 merkle_root (CANONICAL)

| 属性 | 值 |
|------|-----|
| 算法 | RFC 6962 domain-separated Merkle Tree |
| leaf hash | `sha256(0x00 \|\| event_hash_bytes)` |
| inner hash | `sha256(0x01 \|\| left_bytes \|\| right_bytes)` |
| 单叶子 | `root = leaf_hash`（标准做法） |
| 奇数叶子 | **duplicate-last**（复制当前层最后一个节点作为右孩子） |
| 空 batch | 返回 error（`BuildMerkleTree.ok=false`），不生成 merkle_root |
| 排序 | **SequenceNumber ASC**（与 legacy `batch_root` 一致，项目现有权威顺序） |
| hex 严格性 | `event_hash` **必须**是合法 64 字符 hex；非法输入返回 error，**不允许 fallback 到 raw string bytes / ASCII 拼接** |

### 2.2.1 严格 hex 验证（硬约束）

`BuildMerkleTree` / `GenerateMerkleProof` / `VerifyBatch` / `VerifyMerkleProof` 入口强制验证所有 `event_hash` / `leaf_hash` / `sibling_hash` / `root` 是合法 64 字符 lowercase hex。违反时：

- Go: `BuildMerkleTree` / `GenerateMerkleProof` / `VerifyBatch` 返回 `error`
- Go: `VerifyMerkleProof` 返回 `false`
- C++: `BuildMerkleTree` / `GenerateMerkleProof` / `VerifyBatch` 返回 `ok=false`
- C++: `VerifyMerkleProof` 返回 `false`

**禁止**：
- fallback 到 raw string bytes（`[]byte(eventHashHex)`）
- 按 ASCII 字符串拼接
- 对 event_hash 再二次 sha256 后再作为 leaf 输入

**禁止**：用 map 随机顺序排序；用 concat-hash 冒充 Merkle root。

### 2.3 is_legacy_merkle 标记

`evidence_batches.is_legacy_merkle` 布尔列由 evidence-worker 在 `ClaimBatch` 时设置：

- 新批次：`is_legacy_merkle = 0`，`merkle_root` 为真实 Merkle root
- 旧批次（迁移前已存在）：`is_legacy_merkle = 1`，`merkle_root` 为空或等于 `batch_root`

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

- `GenerateMerkleRoot(event_hashes)` — 计算真实 Merkle root
- `GenerateMerkleProof(event_hashes, leaf_index)` — 返回从叶子到 root 的兄弟路径
- `VerifyMerkleProof(leaf_hash, proof, root)` — 从叶子逐层 hash 至 root 并比对
- `VerifyBatch(batch_id, event_hashes, merkle_root)` — 重算 root 并与预期比对

### 3.3 边界情况

- **单叶子 batch**：空 proof，`leaf_hash == root` 即验证通过
- **奇数叶子**：duplicate-last，最后一个节点与自身配对
- **空 batch**：`BuildMerkleTree` 返回 error，不生成 merkle_root
- **leaf_index 越界**：`GenerateMerkleProof` 返回 error

---

## 4. Legacy 批次检测

`IsLegacyBatch(merkle_root, batch_root)` 用于路由批次到正确的审计路径：

| 条件 | IsLegacy | 审计路径 |
|------|----------|----------|
| `merkle_root` 为空 | `true` | 重算 `batch_root` 比对（无 Merkle proof） |
| `merkle_root == batch_root` | `true` | 同上（merkle_root 字段实际存的是 concat-hash） |
| `merkle_root != batch_root` 且非空 | `false` | 重算 `merkle_root` + 逐事件 `VerifyMerkleProof` |

`VerifyBatchIntegrity` 服务层用此 helper 决定走 legacy 路径还是 new 路径。

---

## 5. 锚定策略

### 5.1 当前（v1 合约）

- 链上合约 `GatewayEvidenceAnchorRegistry.registerBatch` 仍锚定 `batch_root`（兼容旧链路，**不破坏**）
- DB 同时记录 `merkle_root` 和 `batch_root`
- 链上 `getBatch(batchId)` 返回 14-field `EvidenceBatch` struct，其中 `merkleRoot` 字段当前存储的是 `batch_root` 值

### 5.2 未来（v2 合约）

- 切换为锚定 `merkle_root`
- `getBatch` 返回的 `merkleRoot` 字段存储真实 Merkle root

### 5.3 硬约束

- **禁止** 把 concat-hash 冒充 Merkle root 上链
- 新批次优先锚定 `merkle_root`（若合约支持）
- 若合约/旧链路仍只支持 `batch_root`，保持 `batch_root` 上链，同时在 DB 和报告中记录 `merkle_root`，后续 v2 合约再切换

---

## 6. 验证闭环

### 6.1 Off-chain 重算

**新批次**：
1. `BuildMerkleTree(event_hashes)` 重算 `merkle_root`
2. 逐事件 `GenerateMerkleProof` + `VerifyMerkleProof` 验证每个叶子
3. 比对 DB 存储的 `merkle_root` 与重算值

**旧批次**：
1. `BatchRoot(event_hashes)` 重算 `batch_root`（legacy concat）
2. 比对 DB 存储的 `batch_root` 与重算值
3. 无 Merkle proof（旧批次无 `leaf_hash` / `merkle_index` / `merkle_proof` 字段）

### 6.2 On-chain 对照

- `chain.Client.GetBatchOnChain(batchID)` 通过 `eth_call` 读取链上 root
- 与 DB `merkle_root` 比对（仅 `ANCHORED` 批次）
- `OnChainChecked = true` 仅当 `ChainBatchViewer` 接口注入（cloud-api-go 通过 duck typing 满足，不直接依赖 cloud-workers-go）

### 6.3 BatchIntegrityReport 结构

```
{
    "batch_id":               string
    "is_legacy":              bool    // IsLegacyBatch 判定结果
    "off_chain_merkle_ok":    bool    // 新批次: 重算 merkle_root 比对
    "off_chain_legacy_ok":    bool    // 旧批次: 重算 batch_root 比对
    "proofs_ok":              bool    // 新批次: 逐事件 proof 验证
    "on_chain_root_match":    bool    // ANCHORED 批次链上比对
    "on_chain_checked":       bool    // 是否执行了链上对照
    "event_count":            int
    "recomputed_merkle_root": string
    "recomputed_batch_root":  string
    "on_chain_merkle_root":   string
    "failed_events":          []string
}
```

---

## 7. HTTP 端点

| Method | Path | 用途 |
|--------|------|------|
| POST | `/evidence/batches/{batchId}/verify-integrity` | 触发完整验证闭环，返回 `BatchIntegrityReport` |
| GET | `/evidence/batches/{batchId}/events/{evidenceId}/merkle-proof` | 获取单事件 Merkle proof |
| POST | `/evidence/batches/{batchId}/events/{evidenceId}/verify-proof` | 本地验证单事件 proof |

**注**：HTTP handler 层不持有 `ChainBatchViewer`，故 `OnChainChecked=false`。需要链上对照时通过服务层 `VerifyBatchIntegrityWithChain` 注入。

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
| legacy batch_root 与 merkle_root 同时存在 | ✅ | | ✅ | ✅ | ✅ |
| 旧 batch 无 merkle_root 仍可 legacy 审计 | ✅ | | ✅ | ✅ | ✅ |
| golden parity | | ✅ | | ✅ | ✅ |

---

## 10. 迁移声明

> **当前历史 `batch_root` 为 legacy concat-hash，不是真 Merkle Tree。**
>
> **本轮已新增 true `merkle_root` 与 Merkle proof/verify 完整闭环。**
>
> **`batch_root` 保留用于兼容历史审计，不再作为 Merkle Tree 证明字段。**

- 新批次必须同时写入 `batch_root`（legacy）和 `merkle_root`（true Merkle）
- 新批次 `is_legacy_merkle = 0`
- 旧批次保持 `is_legacy_merkle = 1`，按 legacy 路径审计
- 旧 batch 没有 `merkle_root` 时仍可按 legacy 路径审计，但报告标记 `is_legacy=true`
- 链上锚定在 v2 合约前保持 `batch_root`，DB 同时记录 `merkle_root`
- **禁止** 把 concat-hash 冒充 Merkle root 上链或写入 `merkle_root` 字段
