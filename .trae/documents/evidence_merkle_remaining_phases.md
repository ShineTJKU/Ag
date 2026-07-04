# Evidence Merkle Tree 补全 — 剩余阶段 (F4-C++ / F5 / G1 / 最终验证)

## 摘要

AegisDrive 证据完整性补全工作已完成 Phase A/B/C/D/E1/E2/E3/F1/F2/F3/F4(Go 侧)。
本计划覆盖剩余 4 项工作：

1. **Phase F4 (C++ 侧)**: 在 `apps/gateway-cpp/tests/test_protocol_contract.cpp` 添加 Merkle 黄金向量 parity 测试
2. **Phase F5**: 在 `apps/cloud-api-go/internal/application/evidencesvc/service_test.go` 扩展 VerifyBatchIntegrity 协议层测试
3. **Phase G1**: 新建 `docs/protocols/evidence_integrity_contract.md` 协议契约文档
4. **最终编译验证**: go build/vet/test 全模块 + C++ build + 运行 protocol_contract 测试 + aegis-cpp-check.ps1

用户 10 项硬性要求中的 1-8 已由前序阶段满足；本计划完成第 9 项（测试覆盖）和第 10 项（最终报告/文档）。

---

## 当前状态分析 (Phase 1 探索结果)

### 已完成阶段确认

| 阶段 | 状态 | 证据 |
|------|------|------|
| A1 Go merkle.go | ✅ | `apps/cloud-api-go/internal/protocol/merkle.go` 存在 |
| A2 workers merkle.go | ✅ | `apps/cloud-workers-go/internal/protocol/merkle.go` 存在 |
| A3 C++ protocol_contract.cpp | ✅ | `apps/gateway-cpp/src/protocol/protocol_contract.cpp` L271-397 含 BuildMerkleTree/GenerateMerkleProof/VerifyMerkleProof/VerifyBatch/IsLegacyBatch/MerkleLeafHash/MerkleParentHash |
| B DB migration | ✅ | up44 已添加 merkle_root/is_legacy_merkle 列 |
| C1 evidence worker | ✅ | ClaimBatch 改造完成 |
| C2 anchor worker | ✅ | submitBatch 改造完成 |
| D chain view call | ✅ | `chain/client.go` L133/164/210 含 callContractView/GetBatchOnChain/VerifyBatchExistsOnChain |
| E1 evidencesvc | ✅ | `service.go` L336-529 含 ChainBatchViewer/BatchIntegrityReport/MerkleProofResponse/VerifyBatchIntegrity/VerifyBatchIntegrityWithChain/GetMerkleProof/VerifyEventProof |
| E2 handler | ✅ | `evidence_merkle.go` 3 个 handler 完整 |
| E3 router | ✅ | `router.go` L170-172 3 条路由注册 |
| F1 Go merkle_test.go | ✅ | 13 测试 |
| F2 workers merkle_test.go | ✅ | 13 测试 |
| F3 worker_test.go 扩展 | ✅ | 4 测试: TestNewBatchWritesRealMerkleRoot/TestLegacyBatchDetection/TestPerEventProofFields/TestNewBatchIsLegacyMerkleFlagFalse |
| F4 Go golden test | ✅ | `merkle_golden_test.go` pinned root=`4302585f6fcf39d6522f1a6d1699ed83b4bc99db7e8e6b58a89cc7a1e378d3aa` |

### 剩余缺口

| 阶段 | 缺口 |
|------|------|
| F4 C++ | `test_protocol_contract.cpp` 当前无任何 Merkle 测试（仅有 canonical JSON/fingerprint/signing/legacy batch_root/V2X/OTA phase） |
| F5 | `service_test.go` 当前无 VerifyBatchIntegrity / Merkle proof 相关测试（仅有 PostEvent/payload_hash/legacy chain 测试） |
| G1 | `docs/protocols/evidence_integrity_contract.md` 不存在 |
| 文档 | `docs/architecture/aegisdrive_protocol_contract_v1.md` L235 仍写 "real Merkle tree is PLANNED" — 需交叉引用新协议文档 |

### 关键约定

- **C++ 测试风格**: `CHECK_EQ(actual, expected)` 宏 + `test_*()` 函数 + `main()` 调用 + `g_failures` 计数
- **C++ 黄金向量来源**: Go `merkle_golden_test.go` pinned 值必须与 C++ 字节级一致
- **service_test.go 风格**: DB-free 协议层测试（无 sqlmock）；DB 集成测试留待 HTTP 端点手动触发
- **协议文档风格**: 中文为主 + 英文术语；头部含 文档日期/文档性质/关联文档/状态
- **C++ 测试可执行文件**: `aegisdrive_gateway_protocol_contract_tests`（由 CMakeLists.txt L128 构建，无脚本运行，需手动执行）
- **构建标志**: Go 模块需 `-buildvcs=false`（git 元数据 BROKEN）

---

## 提议变更

### 变更 1: Phase F4 — C++ Merkle 黄金向量 parity 测试

**文件**: `apps/gateway-cpp/tests/test_protocol_contract.cpp`

**为什么**: 用户要求第 9 项测试覆盖 + Go/C++ 字节级 parity 是项目硬约束。当前 C++ 实现完整但无测试，无法捕获 Go/C++ 漂移。

**做什么**: 在 namespace 内追加 11 个 `test_merkle_*` 函数，覆盖用户 9 项场景 + golden parity + IsLegacyBatch；在 `main()` 中调用。

**怎么做**:

新增测试函数（参照现有 `test_batch_root_sorts_by_sequence` 风格）：

1. `test_merkle_golden_vector_parity` — **核心 parity 测试**
   - 输入: 与 Go `merkle_golden_test.go` 完全相同的 3 个 64-hex event_hash
   - 断言: `BuildMerkleTree` root == `4302585f6fcf39d6522f1a6d1699ed83b4bc99db7e8e6b58a89cc7a1e378d3aa`
   - 断言: 3 个 leaf_hash 与 Go pinned 值一致
   - `98522b22b5d3632464471b1ea2666eefd72e87d5813dde2206cbe74b4a32e063`
   - `0575af6e77e9c30b5896a39d2ea992fd16de685037041f1172c4fabba20e17a0`
   - `941754ed4c2a24d53cd935dc4f0bf8b8e8d835478abd6dc3dd203fb67ec9a57d`

2. `test_merkle_single_leaf` — 1 event: root == leaf_hash, 空 proof, VerifyMerkleProof true

3. `test_merkle_two_leaves` — 2 events: root == ParentHash(l0,l1), proof[0] sibling 验证

4. `test_merkle_three_leaves_odd` — 3 events: 3 levels, level1 = [Parent(0,1), Parent(2,2)] duplicate-last

5. `test_merkle_order_matters` — 相同 hash 不同 seq 分配 → 不同 root

6. `test_merkle_proof_verify` — 4 leaves, 每个叶子 proof 验证成功

7. `test_merkle_proof_tamper_fails` — 篡改 proof sibling → 验证失败

8. `test_merkle_leaf_tamper_fails` — 篡改 leaf_hash → 验证失败

9. `test_merkle_empty_error` — 空输入 → `BuildMerkleTree.ok == false`

10. `test_merkle_root_differs_from_batch_root` — 3 leaves: `BatchRoot` (legacy concat) != `BuildMerkleTree.root` (true Merkle)

11. `test_is_legacy_batch` — 空 merkle_root 或 merkle_root==batch_root → true；不同 → false

在 `main()` 中 `test_map_ota_phase_legacy_alias();` 之后追加调用这 11 个函数。

**辅助 helper**: 在 namespace 顶部追加 `makeMerkleHashes()` / `makeMerkleEntries()` helper（对应 Go `makeHashes`/`entriesFromHashes`），确保测试输入与 Go 端一致。

---

### 变更 2: Phase F5 — evidencesvc VerifyBatchIntegrity 协议层测试

**文件**: `apps/cloud-api-go/internal/application/evidencesvc/service_test.go`

**为什么**: 用户要求第 9 项测试覆盖；当前 service_test.go 无 Merkle/VerifyBatchIntegrity 测试。DB-backed 集成测试由 HTTP 端点 `/evidence/batches/{id}/verify-integrity` 手动触发，本测试聚焦协议层闭环逻辑。

**做什么**: 在文件末尾追加 5 个测试，覆盖 IsLegacyBatch 路由、新/旧批次重算、golden vector、proof 响应结构。

**怎么做**:

1. `TestVerifyBatchIntegrity_LegacyDetection` — 测试 `protocol.IsLegacyBatch` 路由判定（service.go L410 使用此 helper）
   - 空 merkle_root → IsLegacy=true
   - merkle_root==batch_root → IsLegacy=true
   - merkle_root!=batch_root → IsLegacy=false

2. `TestVerifyBatchIntegrity_OffChainRecompute_NewBatch` — 模拟新批次协议层重算
   - 构造 3 个 EventHashEntry
   - `BuildMerkleTree` 重算 root
   - 逐事件 `GenerateMerkleProof` + `VerifyMerkleProof` 全部 true
   - 断言 merkle_root != batch_root

3. `TestVerifyBatchIntegrity_OffChainRecompute_LegacyBatch` — 模拟旧批次协议层重算
   - 构造 3 个 EventHashEntry
   - `BatchRoot` 重算（legacy concat）
   - 断言 `IsLegacyBatch("", batchRoot)` == true
   - 旧批次无 merkle_proof，仅 batch_root 比对

4. `TestVerifyBatchIntegrity_GoldenVectorParity` — service 层 golden vector 一致性
   - 使用与 Go golden test 相同的 3-leaf 输入
   - 断言 root == `4302585f6fcf39d6522f1a6d1699ed83b4bc99db7e8e6b58a89cc7a1e378d3aa`
   - 与 worker_test.go 的 TestNewBatchWritesRealMerkleRoot 形成跨模块交叉验证

5. `TestMerkleProofResponse_Shape` — 验证 `MerkleProofResponse` 结构字段完整性
   - 构造 proof，断言 LeafHash/Proof/MerkleRoot/LeafIndex 字段非空
   - 断言 VerifyMerkleProof 对该 proof 返回 true

**注**: 不引入 sqlmock/DB mock，保持与现有 service_test.go 风格一致。`VerifyBatchIntegrity` 的 DB 路径由 Phase E2 handler 通过 HTTP 手动验证。

---

### 变更 3: Phase G1 — evidence_integrity_contract.md 协议契约文档

**文件**: `docs/protocols/evidence_integrity_contract.md` (新建)

**为什么**: 用户要求第 5 项 + 第 10 项；当前 `aegisdrive_protocol_contract_v1.md` §8.1 仍声明 batch_root 是 linear concat 且 "real Merkle tree is PLANNED"，需新文档正式区分 legacy vs true Merkle。

**做什么**: 新建协议契约文档，正式声明 batch_root 为 legacy、merkle_root 为 true Merkle root，记录算法、排序、proof、锚定策略、迁移策略、测试矩阵。

**文档结构** (参照 `gateway_profile_fingerprint.md` 风格):

```
# Evidence Integrity Protocol Specification
- 文档日期: 2026-07-04
- 文档性质: 证据完整性协议（batch_root legacy / merkle_root true Merkle）
- 关联文档: aegisdrive_protocol_contract_v1.md §8
- 状态: PARTIAL → FULL（merkle_root 已实现，链上锚定仍用 batch_root 兼容）

## 1. 背景与迁移策略
   - 历史 batch_root 是 ordered concat-hash，非真 Merkle Tree
   - 本轮新增 true merkle_root + Merkle proof/verify
   - 策略: 并行新增（不删除/重命名 batch_root）
   - batch_root 标记 deprecated/legacy/audit_compat

## 2. 字段定义
   ### 2.1 batch_root (LEGACY)
   - 公式: sha256_hex(join(sorted_by(seq, event_hash), "|"))
   - 状态: deprecated，仅用于历史兼容
   - 不可作为 Merkle Tree 证明字段
   ### 2.2 merkle_root (CANONICAL)
   - 算法: RFC 6962 domain-separated Merkle Tree
   - leaf = sha256(0x00 || event_hash_bytes)
   - inner = sha256(0x01 || left_bytes || right_bytes)
   - 单叶子: root = leaf_hash
   - 奇数叶子: duplicate-last
   - 空 batch: 返回 error（BuildMerkleTree.ok=false）
   - 排序: SequenceNumber ASC

## 3. Merkle Proof
   - ProofNode = {sibling_hash, is_left}
   - GenerateMerkleProof(entries, leaf_index)
   - VerifyMerkleProof(leaf_hash, proof, root)
   - 单叶子 batch: 空 proof，leaf==root 即验证通过

## 4. Legacy 批次检测
   - IsLegacyBatch(merkle_root, batch_root)
   - merkle_root 空 → legacy
   - merkle_root == batch_root → legacy
   - 否则 → new batch

## 5. 锚定策略
   - 当前: 链上合约仍锚定 batch_root（兼容旧链路，不破坏）
   - DB 同时记录 merkle_root 和 batch_root
   - 未来 v2 合约: 切换为锚定 merkle_root
   - 禁止: 把 concat-hash 冒充 Merkle root 上链

## 6. 验证闭环
   ### 6.1 Off-chain 重算
   - 新批次: BuildMerkleTree 重算 + 逐事件 VerifyMerkleProof
   - 旧批次: BatchRoot 重算 + 比对
   ### 6.2 On-chain 对照
   - chain.Client.GetBatchOnChain(batchID) 读取链上 root
   - 与 DB merkle_root 比对（仅 ANCHORED 批次）
   - OnChainChecked=true 仅当 ChainBatchViewer 注入

## 7. HTTP 端点
   - POST /evidence/batches/{batchId}/verify-integrity
   - GET  /evidence/batches/{batchId}/events/{evidenceId}/merkle-proof
   - POST /evidence/batches/{batchId}/events/{evidenceId}/verify-proof

## 8. 跨语言 Parity
   - Go (cloud-api-go/internal/protocol/merkle.go)
   - Go (cloud-workers-go/internal/protocol/merkle.go)
   - C++ (gateway-cpp/src/protocol/protocol_contract.cpp)
   - 黄金向量: 3-leaf 输入 root=4302585f...d3aa，pin 在 Go/C++ 测试中

## 9. 测试覆盖矩阵
   | 场景 | Go merkle_test | Go golden | Go worker_test | Go service_test | C++ test |
   |------|----------------|-----------|----------------|-----------------|----------|
   | 1 leaf | ✅ | | | ✅(F5) | ✅(F4) |
   | 2 leaves | ✅ | | | ✅(F5) | ✅(F4) |
   | 3 leaves odd | ✅ | ✅ | ✅ | ✅(F5) | ✅(F4) |
   | order matters | ✅ | | | ✅(F5) | ✅(F4) |
   | proof verify | ✅ | | ✅ | ✅(F5) | ✅(F4) |
   | proof tamper | ✅ | | | ✅(F5) | ✅(F4) |
   | leaf tamper | ✅ | | | ✅(F5) | ✅(F4) |
   | empty error | ✅ | | | | ✅(F4) |
   | legacy coexist | ✅ | | ✅ | ✅(F5) | ✅(F4) |
   | golden parity | | ✅ | | ✅(F5) | ✅(F4) |

## 10. 迁移声明
   - 历史 batch_root 为 legacy concat-hash，不是真 Merkle Tree
   - 本轮已新增 true merkle_root 与 Merkle proof/verify
   - batch_root 保留用于兼容历史审计，不再作为 Merkle Tree 证明字段
```

---

### 变更 4: 交叉引用更新

**文件**: `docs/architecture/aegisdrive_protocol_contract_v1.md` L235

**为什么**: 当前声明 "real Merkle tree is PLANNED" 已过时，需更新为已实现并指向新协议文档。

**做什么**: 将 L235 替换为:
```
- The current `batch_root` is a linear concat-hash (LEGACY, deprecated). A true
  Merkle tree (`merkle_root`) is now implemented — see
  `docs/protocols/evidence_integrity_contract.md` for the full specification.
```

---

## 假设与决策

1. **C++ 测试不修改 CMakeLists.txt**: `aegisdrive_gateway_protocol_contract_tests` target 已存在（L128-133），新增测试函数只在 `test_protocol_contract.cpp` 内，无需改构建配置。
2. **service_test.go 保持 DB-free**: 引入 sqlmock 会破坏现有风格一致性；DB 集成测试由 HTTP 端点手动触发（已在 evidence_merkle.go 注释中说明）。
3. **不修改 aegis-cpp-check.ps1**: 该脚本只做 gateway 健康探测，不运行单元测试；C++ 测试通过手动执行 `aegisdrive_gateway_protocol_contract_tests.exe` 验证。不在本计划扩展该脚本。
4. **黄金向量值固定**: root=`4302585f6fcf39d6522f1a6d1699ed83b4bc99db7e8e6b58a89cc7a1e378d3aa` 及 3 个 leaf hash 已由 Go 测试确认，C++ 必须 pin 相同值。
5. **协议文档状态标记 PARTIAL → FULL**: merkle_root 已实现，但链上锚定仍用 batch_root 兼容，故整体状态为 FULL（off-chain 闭环完整）/ PARTIAL（on-chain 切换待 v2 合约）。
6. **不删除 batch_root 字段或其测试**: 用户要求第 1 项明确禁止；现有 `test_batch_root_sorts_by_sequence` / `test_batch_root_empty` 保留。

---

## 验证步骤

### 步骤 1: Go 编译验证
```powershell
cd c:\Users\29170\Desktop\AegisDrive\apps\cloud-api-go
go build -buildvcs=false ./...
go vet ./...

cd c:\Users\29170\Desktop\AegisDrive\apps\cloud-workers-go
go build -buildvcs=false ./...
go vet ./...
```
期望: 两条命令均 exit 0。

### 步骤 2: Go 测试验证
```powershell
# cloud-api-go
cd c:\Users\29170\Desktop\AegisDrive\apps\cloud-api-go
go test ./internal/protocol/... -v        # F1 + F4-Go golden
go test ./internal/application/evidencesvc/... -v   # F5

# cloud-workers-go
cd c:\Users\29170\Desktop\AegisDrive\apps\cloud-workers-go
go test ./internal/protocol/... -v        # F2
go test ./internal/evidence/... -v        # F3
```
期望: 全部 PASS，无 FAIL。

### 步骤 3: C++ 构建验证
```powershell
cd c:\Users\29170\Desktop\AegisDrive
.\scripts\aegis-cpp-build.ps1 -Configuration Release
```
期望: cmake build exit 0。

### 步骤 4: C++ protocol_contract 测试运行
```powershell
# 探测测试可执行文件路径
$candidates = @(
  "apps\gateway-cpp\build\Release\aegisdrive_gateway_protocol_contract_tests.exe",
  "apps\gateway-cpp\build\aegisdrive_gateway_protocol_contract_tests.exe",
  "apps\gateway-cpp\build\Debug\aegisdrive_gateway_protocol_contract_tests.exe"
)
# 运行: & $exePath
```
期望: 输出 "protocol_contract: all tests PASS"，exit 0。

### 步骤 5: aegis-cpp-check.ps1 健康探测
```powershell
.\scripts\aegis-cpp-check.ps1 -Configuration Release
```
期望: "[aegis-cpp-check] PASS"，exit 0。

### 步骤 6: 文档验证
- 确认 `docs/protocols/evidence_integrity_contract.md` 存在且包含 10 个章节
- 确认 `docs/architecture/aegisdrive_protocol_contract_v1.md` L235 已更新交叉引用

---

## 实施顺序

1. **F4 (C++ 测试)** — 修改 `test_protocol_contract.cpp`，追加 11 个测试函数 + main() 调用
2. **F5 (service 测试)** — 修改 `service_test.go`，追加 5 个测试
3. **G1 (协议文档)** — 新建 `evidence_integrity_contract.md`
4. **交叉引用** — 更新 `aegisdrive_protocol_contract_v1.md` L235
5. **最终验证** — 按上述 6 步顺序执行
