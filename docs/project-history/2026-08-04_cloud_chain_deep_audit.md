# AegisDrive 云端与链上交互深度审计报告（第二轮）

> 审计日期：2026-08-04 | 性质：严格只读代码审计 + 现有环境测试执行
> 范围：云端（cloud-api-go / cloud-workers-go）与链上（Besu/合约）交互、核心功能模块真实性（状态机/数据库/MinIO/区块链认证/Merkle 聚合查询）、完整链路评估
> 关联文档：`docs/project-history/2026-08-04_workspace_history_integration.md`（历史对话整合）、首轮 ISE 审计报告

---

## 1. 审计方法与环境

- **代码路径**：apps/cloud-api-go（API 层）、apps/cloud-workers-go（worker 层）、contracts/（Solidity）、cockpit-runtime/gateway-cpp（车端，仅交叉引用）。
- **动态验证**：`go test`（protocol/evidencesvc/handlers/workers 等，全部通过）；C++ gateway 测试（首轮已跑）。live 全栈（Besu 8545、Docker、cloud-api）当前未运行 → 链上运行时行为 BLOCKED（以代码路径为证）。
- **数据库**：本地 MySQL 3306 运行中但凭据未知，未暴力尝试 → 运行时数据 BLOCKED；表结构以 migrations 源码（up14~up53+，共 80KB/2166 行）为准。

---

## 2. 核心模块真实性判定

| 模块 | 判定 | 关键证据 |
|---|---|---|
| MinIO 对象存储 | **IMPLEMENTED** | `internal/infrastructure/minio/storage.go`：真实 minio-go v7 客户端（Put/Get/BucketExists/MakeBucket，行 20-91）。上传链路 `otasvc/service.go:189-210`：包/manifest/checksums/分块全部写 MinIO；下载链路 `ota.go:354-396`（GetReleaseManifest/GetReleaseChunk 从 MinIO 读）。DB 记录 storage_backend/storage_bucket/storage_key。**非本地文件模拟** |
| 数据库模型与迁移 | **IMPLEMENTED** | migrations.go 2166 行，up14-up53+：evidence_events（up14+up23/24/32/44/52 增列）、evidence_batches（up28+up44）、ota_install_tasks（up46，全字段+8 索引+唯一键 uq_oit_task）、gateway_identities（up18+up50/53）、nonce_records（up20）、governance_anchor_outbox、chain_anchors、digital_key_*（up47）、v2x_*、entity_reputation 等。含幂等（addColumnIfMissing/addUniqueIndexIfMissing）与去重唯一索引（up52 (vehicle_id,current_hash)） |
| OTA 任务状态机 | **IMPLEMENTED（SQL 门控式）** | CreateTasksForCampaign（otainstalltaskssvc/service.go:765-804）INSERT IGNORE 幂等 + 唯一约束；StartCampaign 幂等建授权（INSERT IGNORE + STARTED_WITH_ERRORS）；任务状态由 `WHERE status IN (...)` 原子门控 + 内联逻辑驱动（见 §4 状态机发现） |
| 区块链客户端 | **IMPLEMENTED** | workers `chain/client.go` 与 cloud-api `besu/client.go` 均为**手写 RLP 编码 + Keccak256 + ECDSA 签名（SignEthereum）+ eth_sendRawTransaction + 轮询 receipt（12×2s）**，非 mock（client.go:239-340）。GetTransactionReceipt/eth_call/eth_getCode 真实 RPC |
| 链上提交队列 | **IMPLEMENTED（崩溃安全）** | outbox：FOR UPDATE SKIP LOCKED 原子领取 + worker_id 盖章 + recoverStuck + TX_SUBMITTED→receipt 轮询→ANCHORED 写回业务表（outbox.go:170-386） |
| Merkle 聚合查询 | **IMPLEMENTED** | protocol/merkle.go（Go×2 份，语义字节一致）+ C++ protocol_contract.cpp:282-415：RFC 6962 风格域分隔（leaf=sha256(0x00‖hash)，inner=sha256(0x01‖L‖R)）、严格 64-hex 校验、duplicate-last、空 batch 报错。API：verify-integrity / merkle-proof / verify-proof（evidence_merkle.go:47-118，非 merkle-enabled 返回 409 MERKLE_NOT_ENABLED）。链上闭环工具 `cmd/verify-onchain-merkle`（DB ANCHORED batches ↔ 合约 getBatch/verifyBatchExists 比对，main.go:56-100）。**测试**：Go merkle 测试全过、跨语言 golden parity（TestProtocolEventHashCrossLangParity）PASS |
| 区块链认证 | **PARTIAL**（见 §3） | 交易层真实；链上身份数据层有占位缺陷 |

---

## 3. 区块链认证审计（重点）

### 3.1 链上身份数据缺陷（新发现，本报告最重要发现）

**enrollment 链上注册的公钥是占位哈希，不是真实公钥。**

```go
// outbox.go:311-315 (submitTx)
case SubjectVehicleBinding, SubjectGatewayIdentity:
    receipt, err = w.registry.RegisterEntity(ctx, e.SubjectID, "gateway",
        e.PayloadHash, e.PayloadHash, "gateway:vehicle_binding",
        time.Now().Unix(), time.Now().AddDate(5, 0, 0).Unix(), 80, 1)
//                                            ↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑↑
//        publicKeyHash = e.PayloadHash = publicKeyPem = e.PayloadHash（同一个占位哈希）

// outbox.go:78 HashPayload = sha256(parts...) 的 hex
// vehicle.go:507  Enqueue 时 payloadHash = HashPayload(gateway_id,"gateway",fingerprint,"gateway:vehicle_binding")
```

- 入链的 `publicKeyPem` = `sha256(gateway_id|"gateway"|fingerprint|"gateway:vehicle_binding")` 的 hex 串，**不是 AEGIS-ECDH-P256 公钥也不是 PEM**。
- 后果：链上 EntityIdentityRegistry 中由 enrollment 产生的身份**无法执行任何链上签名验证**（resolveEntity 拿到的 publicKeyPem 不可用）；链上身份仅是"存在性标记"。与治理手动注册路径（governance.go:217-236 用真实公钥+sha256 公钥哈希）**语义不一致**——同一条链上两种身份数据格式。
- 影响 ISE：Identity 层"链上身份可信验证"目前既**不参与认证决策**（首轮已证），其数据本身**也不具备验证能力**（本轮新增）。

### 3.2 交易与签名层（真实）

- 锚定交易：anchor worker → `chain.RecordBatch` → `sendContractCall`（手写 RLP+ECDSA，client.go:239-286）→ registerBatch 合约方法；receipt 轮询；ANCHORED 需 status≠0x0 且 block>0（anchor/worker.go:684-709）。
- 治理交易：outbox submitTx → RegisterEntity/GrantAccess/RevokeEntity（outbox.go:310-323）→ besu.Client.SendContractCall（client.go:237-342）。
- 角色：EnsureRoles 启动时幂等授予签名者 GOVERNANCE_ROLE/ANCHOR_WRITER_ROLE（registry.go:67-111）。
- 链上读取：GetBatchOnChain / VerifyBatchExistsOnChain（client.go:150-237，ABI v2 struct 0x20 偏移已修复——历史 topics 记录该 bug）。

### 3.3 认证决策（沿用首轮结论，补充确认）

- GatewaySignature 中间件（gateway_signature.go）认证决策**只查 MySQL**（gateway_identities 的 key_status/status/binding_status/trust_status/revoked_at/expires_at/fingerprint），**从不查询链**。链不可用不影响请求认证。
- 链上身份（EntityIdentityRegistry）仅治理写路径 + 只读展示。

```text
BLOCKCHAIN AUTHENTICATION VERDICT = PARTIAL
链交易层 = IMPLEMENTED（真实签名交易+receipt）
链上身份数据 = PARTIAL（enrollment 路径公钥为占位哈希；治理路径为真实公钥——两轨不一致）
链上身份参与认证 = NOT_IMPLEMENTED（仅 MySQL 决策）
```

---

## 4. 状态机真实性发现（新发现）

**中央状态机包是死代码：`IsValidTransition` 无任何生产调用点。**

- `apps/cloud-workers-go/internal/statemachine/statemachine.go` 定义了 8 个域的状态转移表（V2X_EVENT/EVIDENCE_EVENT/EVIDENCE_BATCH/OTA_CAMPAIGN/OTA_ACCESS_GRANT/DIGITAL_KEY_AUTH/COMMAND_TASK/TELEMETRY_RETENTION，行 33-100）。
- 全仓搜索 `IsValidTransition`：21 处匹配**全部位于 statemachine.go 自身与其测试**（statemachine_test.go），生产代码（handlers/workers/services）**零调用**。
- 实际状态控制方式：**SQL 原子门控**（如 anchor worker `WHERE status IN ('BATCHED','RETRYABLE_FAILED')` 行 364-368、evidence worker 的 BATCHING 中间态、outbox 的 FOR UPDATE SKIP LOCKED）+ 各服务内联 if/switch。
- 结论：状态机语义**由 SQL WHERE + 内联逻辑真实执行**（行为上有效），但"中央状态机"是未被执行的规范文档化代码。风险：状态转移合法性缺乏统一入口校验，未来新 worker 可能绕过；宜在写路径接入 IsValidTransition 或明确删除死代码。

---

## 5. 完整链路评估（云端↔链上，除车端）

### 5.1 已闭合链路（代码路径完整、测试通过）

```text
① 上传链路：UploadRelease → 分块+sha256+MerkleRoot → MinIO(包/manifest/checksums/chunks) → MySQL(firmware_releases/firmware_chunks)
② 发布链路：PublishRelease → 状态 PUBLISHED（RequirePermission ota:publish）
③ 授权链路：StartCampaign → ota_access_grants（INSERT IGNORE 幂等）→ ota_install_tasks（CreateTasksForCampaign）
④ 密钥链路：KeyGrant（签名保护+身份绑定+授权校验+撤销/过期检查）→ AES-256-GCM CEK + ECDH 信封包装（WrapDataKeyForGateway）
⑤ 证据链路：/evidence/events（签名保护+身份绑定）→ ingest（真实验签）→ evidence-worker（Merkle 批量）→ anchor-worker（崩溃安全）→ registerBatch 链上
⑥ 聚合查询：verify-integrity/merkle-proof/verify-proof（409 语义）→ verify-onchain-merkle CLI（DB↔链比对）
```

### 5.2 潜在问题清单（按严重度）

| # | 问题 | 证据 | 影响 |
|---|---|---|---|
| P1 | enrollment 链上身份公钥=占位哈希 | outbox.go:311-315 + HashPayload | 链上身份无法验签；"链上认证"无密码学基础 |
| P1 | 无合约时 enrollment 伪造 tx_hash 置 ACTIVE | vehicle.go:494-504 | 链上绑定状态可被本地假哈希替代（首轮已报，本轮确认仍在） |
| P2 | 中央状态机死代码 | statemachine.go 无生产调用 | 状态合法性无统一入口；维护风险 |
| P2 | 链上身份与 DB 身份双轨不同步 | outbox（哈希）vs governance（真公钥）vs MySQL（真公钥） | 链上数据无法作为可信参考 |
| P2 | `/gateways/{id}/profile`、`/ota/releases/{id}/manifest` 无认证 | router.go:67-73 | 公钥/绑定/授权元数据泄露面（非直接攻破） |
| P3 | KeyGrant 指纹升级路径存在"首次授权时以请求体公钥登记"窗口 | ota.go:633-654 | 需依赖签名绑定约束，属合理设计但值得审计关注 |
| P3 | evidence_events 去重唯一索引 (vehicle_id,current_hash) up52 | migrations.go:1269-1275 | 同一事件重复上报被静默去重（需确认业务语义） |
| P3 | chain_anchors/evidence_anchors/evidence_events 三表锚定状态由 markBatchStatus 多表同写 | anchor/worker.go:733-754 | 无事务包裹（单条 UPDATE 各自成功）；崩溃中间态可能不一致（有 recover 兜底） |
| P3 | 合约单角色控制（GOVERNANCE_ROLE 可改全部身份） | EntityIdentityRegistry.sol | 与"多组织联盟链治理"宣传不符 |

---

## 6. 测试执行结果（现有环境，未污染仓库）

```text
go test ./internal/protocol/ -run 'Merkle|Golden'           → PASS（含篡改/非法hex/空batch/proof 全场景）
go test ./internal/application/evidencesvc/...               → ok
go test ./internal/http/handlers/ -run 'OTA|Campaign|Chain|Besu|Governance' → ok（hermetic）
go test ./internal/evidence/ -run 'CrossLangParity|PayloadHash' → PASS（Go/C++ 跨语言哈希一致性）
C++ gateway 测试（首轮）：evidence_hash 9/9、evidence_policy 12/12、identity PASS
```

---

## 7. 结论

1. **MinIO**：真实对象存储闭环（上传/下载/分块/manifest/checksums），非模拟。
2. **数据库**：迁移与表结构完整、索引/唯一约束/幂等设计扎实。
3. **Merkle 聚合查询**：**真实实现**——Go/C++ 字节一致、RFC 6962 风格、严格校验、API 409 语义、链上比对 CLI 齐全，测试全过。
4. **区块链交互**：交易层**真实**（手写 RLP+ECDSA+eth_sendRawTransaction+receipt 轮询）；锚定/outbox 崩溃安全协议扎实。
5. **区块链认证**：**PARTIAL**——交易与签名真实，但 enrollment 链上身份公钥是占位哈希、链上身份不参与认证决策；"链上身份认证"目前不具备密码学闭环。
6. **状态机**：行为级状态控制真实（SQL 门控），中央状态机包为死代码（建议接入或清理）。
7. **完整链路**：除车端外的云端↔链上主链路（上传→发布→授权→密钥→证据→Merkle→锚定→聚合查询）代码路径完整且测试通过；运行时全栈验证因环境（链/Docker 未运行）BLOCKED。

**与 ISE 机制的关系**：本轮审计进一步坐实——Audit 层（Merkle+锚定）与 Identity 交易层可作为 ISE 底座；Identity 的"链上可信身份"、Execution 的独立见证仍需新建；State 层仍为零。
