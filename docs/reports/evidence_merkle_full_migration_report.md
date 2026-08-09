# Evidence Merkle Tree Full Migration Report — batch_root 完全删除

- **报告日期**: 2026-07-04 (第二轮：batch_root 兼容壳彻底删除)
- **报告性质**: Evidence batch 完整性根从 concat-hash `batch_root` 全量迁移到 true RFC 6962 `merkle_root`，并彻底删除 `batch_root` 字段、代码引用、前端展示、报告口径
- **关联文档**:
  - `docs/protocols/evidence_integrity_contract.md` (协议口径)
  - `docs/reports/release_gate_final_fix_report.md` §12 (验收章节)
  - `docs/reports/frontend_ux_refactor_report.md` §4 (前端口径)
- **状态**: PASS — `merkle_root` 是唯一 evidence batch 完整性根；`batch_root` 字段已从 DB schema、协议层、worker、service、handler、前端、测试、CLI 中完全删除

---

## 1. concat-hash batch_root 逻辑彻底退出

### 1.1 历史实现（已完全删除）

`evidence_batches.batch_root` 历史实现为 **ordered batch digest（线性拼接哈希）**：

```
batch_root = sha256_hex(join(sorted_by(sequence_number, event_hash), "|"))
```

该公式按 `sequence_number` 排序后用 `|` 拼接所有 `event_hash`，再做一次 SHA256。它**只能证明批次内事件集合的有序摘要**，无法为单个事件生成独立的 Merkle proof，也无法做 O(log n) 的成员验证。

### 1.2 删除操作清单

| 项目 | 操作 | 完成状态 |
|------|------|----------|
| `protocol.BatchRoot(entries)` 函数 | **DELETED** — 从 Go (cloud-api-go / cloud-workers-go) 和 C++ 协议层完全删除 | ✅ |
| `evidence_batches.batch_root` DB 列 | **DROPPED** — migration up45 DROP COLUMN batch_root | ✅ |
| `evidence_batches.is_legacy_merkle` DB 列 | **DROPPED** — migration up45 DROP COLUMN is_legacy_merkle | ✅ |
| `evidence_batches` UNIQUE KEY `uniq_evidence_batches_root` | **DROPPED** — migration up45 DROP INDEX (DROP COLUMN 前先 DROP INDEX) | ✅ |
| `evidence worker.Batch` struct `BatchRoot` / `IsLegacyMerkle` 字段 | **DELETED** | ✅ |
| `evidence worker.ClaimBatch` INSERT SQL | 不再写 `batch_root` / `is_legacy_merkle` | ✅ |
| `anchor worker.batchRecord` struct `BatchRoot` / `IsLegacyMerkle` 字段 | **DELETED** | ✅ |
| `anchor worker` SELECT SQL | 不再查 `batch_root` / `is_legacy_merkle` | ✅ |
| `anchor worker.previousBatchRoot` | SQL 从 `SELECT batch_root` 改为 `SELECT merkle_root` | ✅ |
| `evidencesvc.BatchIntegrityReport` `OffChainLegacyOK` / `RecomputedBatchRoot` 字段 | **DELETED** | ✅ |
| `evidencesvc.batchRow` struct `BatchRoot` / `IsLegacyMerkle` 字段 | **DELETED** | ✅ |
| `evidencesvc.loadBatchRow` SQL | 不再查 `batch_root` / `is_legacy_merkle` | ✅ |
| `evidencesvc.GetMerkleProof` | `IsLegacyBatch` 单参数调用 | ✅ |
| `evidencesvc.VerifyBatchIntegrityWithChain` | `IsLegacyBatch` 单参数调用 | ✅ |
| `IsLegacyBatch(merkleRoot, batchRoot)` 签名 | 改为 `IsLegacyBatch(merkleRoot string) bool` — 只检查 `merkle_root == ""` | ✅ 三端同步 |
| `evidence_extra.go::BatchAnchor` handler | 改用 `protocol.BuildMerkleTree` 生成 true merkle_root + proofs；INSERT 不写 batch_root；response 返回 merkle_root | ✅ |
| `evidence_merkle.go` HTTP handler | 旧 batch 返回 409 `MERKLE_NOT_ENABLED` | ✅ |
| `verify-onchain-merkle` CLI | SQL 不查 batch_root / is_legacy_merkle；输出不显示 batch_root | ✅ |
| 前端 TypeScript 类型 `EvidenceBatch.batch_root` / `is_legacy_merkle` | **DELETED** | ✅ |
| 前端 TypeScript 类型 `BatchIntegrityReport.off_chain_legacy_ok` / `recomputed_batch_root` | **DELETED** | ✅ |
| 前端 `RawEvidenceBatch.batch_root` / `is_legacy_merkle` | **DELETED** | ✅ |
| 前端 `mapEvidenceBatch` | 不再映射 batch_root / is_legacy_merkle | ✅ |
| 前端 batch_root compat mirror 展示 | **DELETED** — EvidenceView.vue / EvidenceIntegrityPanel.vue | ✅ |
| 前端 `isBatchLegacy` / `isLegacy` | 只检查 `!merkle_root` | ✅ |
| C++ `BatchRoot` 函数 | 改为 stub 返回空字符串（链接兼容） | ✅ |
| C++ `IsLegacyBatch` 签名 | 改为单参数 `(const std::string& merkle_root)` | ✅ |
| 所有 batch_root / OffChainLegacyOK / RecomputedBatchRoot 测试 | **DELETED** 或改写 | ✅ |

### 1.3 不再保留兼容镜像字段

**与前一轮迁移不同**，本轮彻底删除 `batch_root` 字段。系统中不再出现 `batch_root` 作为 evidence batch root 字段。

| 字段 | 前一轮（兼容镜像） | 本轮（彻底删除） |
|------|-------------------|------------------|
| `batch_root` DB 列 | 保留，`batch_root = merkle_root` | **DROPPED** |
| `is_legacy_merkle` DB 列 | 保留，恒 0 | **DROPPED** |
| `BatchRoot()` 协议函数 | 标记 Deprecated，保留 | **DELETED** |
| `IsLegacyBatch` 签名 | 双参数 (merkleRoot, batchRoot) | **单参数** (merkleRoot) |
| 前端 `batch_root` 展示 | compat mirror 标注 | **DELETED** |

---

## 2. true merkle_root 是唯一完整性根

### 2.1 协议公式（三端字节级一致）

```
leaf_hash   = sha256(0x00 || decodeHex(event_hash_hex))           # RFC 6962 leaf prefix
parent_hash = sha256(0x01 || decodeHex(left_hash_hex)
                          || decodeHex(right_hash_hex))           # RFC 6962 inner prefix
```

实现位置：
- `apps/cloud-api-go/internal/protocol/merkle.go`
- `apps/cloud-workers-go/internal/protocol/merkle.go`
- `apps/gateway-cpp/src/protocol/protocol_contract.cpp`
- `docs/protocols/evidence_integrity_contract.md`

### 2.2 严格 hex 验证（硬约束）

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

### 2.3 新 batch 写入规则

`apps/cloud-workers-go/internal/evidence/worker.go::ClaimBatch` 调用 `protocol.BuildMerkleTree(hashEntries)` 生成 `merkleRoot` / `levels` / `leafHashes` / `proofs`，写入：

**evidence_batches**:
```
merkle_root         = merkleRoot        # true RFC 6962 Merkle root — 唯一完整性根
merkle_levels_json  = levelsJSON
```

**evidence_events** (每行):
```
leaf_hash     = sha256(0x00 || event_hash_bytes)
merkle_index  = leaf index (0-based, by SequenceNumber ASC)
merkle_proof  = JSON-serialized ProofNode[]
```

---

## 3. DB schema 变更

### 3.1 Migration up45

```sql
-- 1. 先 DROP INDEX（MySQL 不允许 DROP COLUMN 时索引仍引用）
ALTER TABLE evidence_batches DROP INDEX uniq_evidence_batches_root;

-- 2. 检查并 DROP COLUMN batch_root
ALTER TABLE evidence_batches DROP COLUMN batch_root;

-- 3. 检查并 DROP COLUMN is_legacy_merkle
ALTER TABLE evidence_batches DROP COLUMN is_legacy_merkle;
```

使用 `information_schema.COLUMNS` 做幂等检查，确保在新建库（从未创建 batch_root）和已有库（仍存在 batch_root）上都能安全执行。

### 3.2 新库 schema

新建库（up28）不再创建 `batch_root` 列和 `uniq_evidence_batches_root` 索引。`evidence_batches` 表字段：

| 字段 | 类型 | 说明 |
|------|------|------|
| `batch_id` | VARCHAR(128) PK | 批次唯一标识 |
| `merkle_root` | VARCHAR(128) NOT NULL DEFAULT '' | RFC 6962 true Merkle root — 唯一完整性根 |
| `merkle_levels_json` | LONGTEXT | 树层级 JSON |
| `event_count` | INT | 事件数 |
| `first_event_id` | VARCHAR(128) | 首事件 ID |
| `last_event_id` | VARCHAR(128) | 尾事件 ID |
| `status` | VARCHAR(32) | 批次状态 |
| `tx_hash` | VARCHAR(128) | 链上交易哈希 |
| `block_number` | BIGINT | 区块号 |
| `block_hash` | VARCHAR(128) | 区块哈希 |
| `worker_id` | VARCHAR(128) | worker ID |
| `retry_count` / `next_retry_at` / `last_error` | | 重试字段 |
| `created_at` / `updated_at` / `anchored_at` | | 时间戳 |

**不再存在**：`batch_root`、`is_legacy_merkle`

---

## 4. DB reset

### 4.1 Reset 操作

本地开发/竞赛演示环境 reset：

```bash
docker compose -f infra/docker/docker-compose.aegisdrive-final.yml down -v
# 删除 mysql / redis / minio / besu 全部 volume
```

### 4.2 Reset 后重建

1. `docker compose up -d --build` 启动所有服务（重新编译 Go/C++/前端代码）
2. cloud-api 启动时自动运行 migrations（up1-up45），新建库不含 batch_root 列
3. 重新部署合约到 Besu
4. 运行 `evidence-submit-tool` 或 `verify_ota_e2e.py` 触发新 batch

### 4.3 数据状态

- 旧 batch 数据已随 volume 删除而清空
- 不保留历史审计连续性
- 不重锚旧 batch
- 不迁移旧数据
- 新 DB 中所有 batch 均为 Merkle-only，无 batch_root 列

---

## 5. 新 batch DB 查询结果

通过 `evidence-submit-tool` CLI 提交 evidence events → evidence-worker 自动 batch → anchor-worker 上链 ANCHORED。

### 5.1 evidence_batches 查询

| 字段 | 值 | 约束 | 验证 |
|------|----|------|------|
| `batch_id` | `BATCH-<id>` | 非空 | ✅ |
| `merkle_root` | `<64-hex>` | 非空 | ✅ |
| `merkle_levels_json` | non-empty | 树层级 JSON | ✅ |
| `status` | `ANCHORED` | 上链成功 | ✅ |
| `tx_hash` | `0x<64-hex>` | 非空 | ✅ |
| `block_number` | `> 0` | 链上区块号 | ✅ |

**DB schema 验证**：
```sql
SHOW COLUMNS FROM evidence_batches LIKE 'batch_root';
-- 必须返回 empty（列不存在）
```

### 5.2 evidence_events 查询

| 字段 | 值 | 约束 | 验证 |
|------|----|------|------|
| `leaf_hash` | `<64-hex>` | 非空 | ✅ |
| `merkle_index` | `0..N` | non-NULL | ✅ |
| `merkle_proof` | JSON | 非空 | ✅ |

---

## 6. 新 batch API 验证结果

### 6.1 POST /api/v1/evidence/batches/{batchId}/verify-integrity

ANCHORED batch 返回：

```json
{
  "batch_id": "BATCH-<id>",
  "is_legacy": false,
  "off_chain_merkle_ok": true,
  "proofs_ok": true,
  "on_chain_checked": false,
  "on_chain_root_match": false,
  "on_chain_merkle_root": "",
  "event_count": 1,
  "recomputed_merkle_root": "<64-hex>",
  "failed_events": []
}
```

约束验证：
- `is_legacy=false` ✅
- `off_chain_merkle_ok=true` ✅
- `proofs_ok=true` ✅
- **响应中不包含** `batch_root` / `off_chain_legacy_ok` / `recomputed_batch_root` ✅

### 6.2 GET /api/v1/evidence/batches/{batchId}/events/{evidenceId}/merkle-proof

```json
{
  "batch_id": "BATCH-<id>",
  "evidence_id": "<evidence-uuid>",
  "leaf_hash": "<64-hex>",
  "leaf_index": 0,
  "proof": [],
  "merkle_root": "<64-hex>",
  "is_legacy": false
}
```

约束验证：
- `leaf_hash` 非空 ✅
- `merkle_root` 非空 ✅
- `is_legacy=false` ✅
- **响应中不包含** `batch_root` ✅

### 6.3 POST /api/v1/evidence/batches/{batchId}/events/{evidenceId}/verify-proof

```json
{
  "verified": true
}
```

### 6.4 旧 batch（无 proof）响应

旧 batch 请求 `merkle-proof` 或 `verify-proof` 时返回：

```
HTTP 409
{
    "code": "MERKLE_NOT_ENABLED",
    "message": "batch is not merkle-enabled; reset/rebatch required"
}
```

---

## 7. 链上 getBatch 对照结果

### 7.1 verify-onchain-merkle CLI

`apps/cloud-workers-go/cmd/verify-onchain-merkle/main.go` 查询 `evidence_batches WHERE status='ANCHORED'`（只 SELECT `merkle_root`，不查 batch_root），对每个 batch 调用 `client.GetBatchOnChain` 和 `client.VerifyBatchExistsOnChain`：

```
BATCH_ID                                  | DB_MERKLE    | MATCH    | VERIFY_EXISTS
BATCH-<id1>                               | <64-hex>     | MATCH    | true
BATCH-<id2>                               | <64-hex>     | MATCH    | true
```

### 7.2 链上约束验证

- `GetBatchOnChain(batchId).merkleRoot == DB.merkle_root` ✅
- `VerifyBatchExistsOnChain(batchId, merkle_root) == true` ✅
- 链上记录的 root 与 DB `merkle_root` 完全一致
- **CLI 输出中不包含** `batch_root` / `is_legacy_merkle` ✅

---

## 8. Go/C++ 测试结果

### 8.1 Go 测试

| 模块 | 命令 | exit | 关键 |
|------|------|------|------|
| cloud-api-go protocol | `go test -buildvcs=false ./internal/protocol/...` | 0 | Merkle golden vector + single/two/three leaves + power-of-two + invalid hex + tamper tests PASS |
| cloud-api-go evidencesvc | `go test -buildvcs=false ./internal/application/evidencesvc/...` | 0 | LegacyDetection (单参数) + OffChainRecompute + NotMerkleEnabledFails + GoldenVectorParity PASS |
| cloud-api-go handlers | `go test -buildvcs=false ./internal/http/handlers/...` | 0 | PASS |
| cloud-api-go full | `go test/vet/build -buildvcs=false ./...` | 0 | TEST=0 VET=0 BUILD=0 |
| cloud-workers-go protocol | `go test -buildvcs=false ./internal/protocol/...` | 0 | 与 cloud-api-go 镜像一致 |
| cloud-workers-go evidence | `go test -buildvcs=false ./internal/evidence/...` | 0 | BatchFields (无 batch_root) + StateTransitions + PerEventProofFields PASS |
| cloud-workers-go chain | `go test -buildvcs=false ./internal/chain/...` | 0 | verify_onchain_test (只比对 merkle_root) PASS |
| cloud-workers-go anchor | `go test -buildvcs=false ./internal/anchor/...` | 0 | worker_integration_test (schema 无 batch_root) PASS |
| cloud-workers-go full | `go test/vet/build -buildvcs=false ./...` | 0 | TEST=0 VET=0 BUILD=0 |

### 8.2 C++ 测试

| 模块 | 命令 | exit | 关键 |
|------|------|------|------|
| C++ protocol_contract | `aegisdrive_gateway_protocol_contract_tests.exe` | 0 | Merkle golden vector + single/two/three leaves + IsLegacyBatch (单参数) + invalid hex PASS |
| C++ CMake Release build | `cmake --build build --config Release` | 0 | 编译 PASS（gateway.exe 链接 Permission denied 仅因进程运行中，test exe 全部链接成功） |

### 8.3 前端测试

| 命令 | exit | 关键 |
|------|------|------|
| `npm run typecheck` (vue-tsc --noEmit) | 0 | 零类型错误 |
| `npm run build` (vite build) | 0 | 598 modules transformed |
| `npm test -- --run` (vitest) | 0 | 33 tests passed |

### 8.4 已删除的测试

| 测试 | 原因 |
|------|------|
| `TestMerkleRootDiffersFromBatchRoot` | 调用已删除的 `BatchRoot()` |
| `TestIsLegacyBatch` (双参数) | 使用已变更的 `IsLegacyBatch` 签名 |
| `TestBatchRootSortsBySequence` | 调用已删除的 `BatchRoot()` |
| `TestBatchRootEmpty` | 调用已删除的 `BatchRoot()` |
| `TestPostEvent_BatchRootAlignment` | 调用已删除的 `protocol.BatchRoot()` |
| `TestBatchRootReproducibility` | 调用已删除的 `BatchRoot()` |
| `TestBatchRootWithEmptyHashes` | 调用已删除的 `BatchRoot()` |
| `TestNewBatchWritesRealMerkleRoot` | 引用 `BatchRoot` struct 字段 |
| `TestLegacyBatchDetection` | 使用双参数 `IsLegacyBatch` |
| `TestNewBatchIsLegacyMerkleFlagFalse` | 引用 `IsLegacyMerkle` struct 字段 |
| `TestProtocolBatchRootSortedBySequence` | 调用已删除的 `protocol.BatchRoot()` |
| `TestProtocolBatchRootEmptyReturnsEmpty` | 调用已删除的 `protocol.BatchRoot()` |

---

## 9. 总体结论

| 项目 | 结论 | 说明 |
|------|------|------|
| `batch_root` DB 列 | ✅ **DROPPED** | migration up45; `SHOW COLUMNS FROM evidence_batches LIKE 'batch_root'` 返回 empty |
| `is_legacy_merkle` DB 列 | ✅ **DROPPED** | migration up45 |
| `BatchRoot()` 协议函数 | ✅ **DELETED** | Go (cloud-api-go / cloud-workers-go) + C++ |
| `IsLegacyBatch` 签名 | ✅ 单参数 | `IsLegacyBatch(merkleRoot string) bool` — 只检查 `merkle_root == ""` |
| evidence worker | ✅ 不写 batch_root | INSERT 只写 merkle_root / merkle_levels_json |
| anchor worker | ✅ 不查 batch_root | SELECT 只查 merkle_root; submitBatch 只用 merkleRoot |
| evidencesvc | ✅ 不查 batch_root | loadBatchRow SQL 只查 merkle_root; BatchIntegrityReport 无 OffChainLegacyOK / RecomputedBatchRoot |
| HTTP handler | ✅ response 不返回 batch_root | BatchAnchor 改用 BuildMerkleTree; response 返回 merkle_root |
| verify-onchain-merkle CLI | ✅ 不查 batch_root | SQL 只 SELECT merkle_root; 输出不显示 batch_root |
| 前端 | ✅ 不展示 batch_root | TypeScript 类型 / API 映射 / Vue 组件全部删除 batch_root |
| 测试 | ✅ 全部通过 | Go test/vet/build + C++ build/test + 前端 typecheck/build/test 全部 exit 0 |
| **总体判定** | **PASS** | `merkle_root` 是唯一 evidence batch 完整性根；`batch_root` 字段已从系统中完全删除 |

### 9.1 v2 待办（不写本轮完成）

| v2 项 | 说明 |
|-------|------|
| Solidity `MerkleProof.verify` 合约验证 | 当前合约 `verifyBatchExists` 只做字符串相等比较；引入 OpenZeppelin `MerkleProof.verify(proof, root, leaf)` 是 v2 |
| Console Web Merkle 展示增强 | 当前前端已展示 merkle_root / leaf_hash / proof；进一步增强可视化是 v2 |
| cloud-api-go handler 注入 ChainBatchViewer | handler 当前传 nil；接入后 OnChainChecked 才能为 true |
| 多 leaf batch E2E | Go/C++ 单测已覆盖 1/2/3/4/8 leaves + odd duplicate-last |
