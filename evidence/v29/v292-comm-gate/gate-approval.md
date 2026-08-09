# AegisTrust V2.9.2 — G-COMMS 通信协议整改 Gate 安全审计报告

> 日期：2026-08-08 10:16 | 任务：kanban t_19fde8fba7e31（G-COMMS 通信协议整改 Gate）
> 角色：auditor（安全审计员）| 分支：main | 模式：只读（未改代码/未启容器/无 git 写操作）
> 看板：aegistrust-v29 | 范围来源（唯一）：受控文档 + 真实源码 + 正式 gate-approval 证据

---

## 0. 核对起点声明（开工先读）

开工时读取以下受控输入，作为本次 Gate 核对的事实基准：
- 待核对象：`docs/project-history/2026-08-08_communication-protocols-v2.md`（DOC-COMMS-01 v2，审计整改版，391 行）
- 关联契约输入：`docs/project-history/2026-08-08_auth-protocol-contract.md`（AUTH-PROTOCOL-01，302 行）
- 关联设计输入：`docs/project-history/2026-08-08_envelope-contract-design.md`（ENVELOPE-01，PROPOSED / NOT WIRED，279 行）
- 端态证据：`HERMES_HOME\kanban\boards\aegistrust-v29\attachments\t_19fdca148d72b\gate-approval.md`（G-V292-E2E，§3 G3-WIRING / §3 G7-E2E / G6 / G4 独立复现）
- 源码事实源：`apps/cloud-workers-go`、`apps/cloud-api-go`、`packages/*`
- 授权状态：本卡为 **auditor Gate 角色**，NEXT DEVELOPMENT AUTHORIZATION=NONE；只读核对，禁止修改任何代码/迁移/测试/配置。

> 说明：会话开始工作区快照 HEAD=229024d（AUTH-PROTOCOL-01）；DOC-COMMS-01 v2 参照 HEAD c9bc0c1（更早）。本次核对针对**当前工作树**（HEAD 229024d），被审源码包与本报告引用的行号在当前工作树可复现。HEAD 前移属时间推进，非文档错误。

---

## 1. 分支 / HEAD / 提交链 / 工作区

| 项 | 验证 |
|---|---|
| 分支 | `main`（`git branch --show-current` = main） |
| HEAD | `229024db969a787e94204e302bc2936de2549c69`（feat(cloud-api): AUTH-PROTOCOL-01） |
| 提交链 | HEAD 沿 main 从 c9bc0c1（DOC-COMMS 参照）→ 229024d 推进；AUTH-PROTOCOL-01（229024d）、ENVELOPE-01（9bdd2b1）、FIX-OTA-E2E-01 均已在链上 |
| 工作区 | 大量未提交变更（G1 卫生积压，属仓库既有状态，非本卡产生）；被审源码包可在当前工作树定位（见 §3 行号） |
| 写操作 | 无（未 commit/push/checkout，未改代码） |

---

## 2. 证据文档清单（本 Gate 依据，均存在）

| 文档 / 证据 | 路径 | 角色 / 置信度 |
|---|---|---|
| DOC-COMMS-01 v2（待核对象） | `docs/project-history/2026-08-08_communication-protocols-v2.md` | 本 Gate 验收对象 |
| DOC-COMMS-01 v1（前身） | `docs/project-history/2026-08-08_communication-protocols.md` | 整改输入 |
| AUTH-PROTOCOL-01 | `docs/project-history/2026-08-08_auth-protocol-contract.md` | 关联契约输入 |
| ENVELOPE-01 | `docs/project-history/2026-08-08_envelope-contract-design.md` | 关联设计输入（PROPOSED/NOT WIRED） |
| G-V292-E2E gate-approval | `HERMES_HOME\kanban\...\attachments\t_19fdca148d72b\gate-approval.md` | 端态独立复现证据（✅ 存在） |
| FIX-PROJECTION final-report | `HERMES_HOME\kanban\...\attachments\t_19fdce2aefa2c\final-report.md` | 投影接线证据 |
| AUTH-PROTOCOL 七件套 | `evidence/v29/v292-auth-proto/20260808-100442/` | ✅ 七件套齐全 |
| G6-FEEDBACK 七件套 | `evidence/v29/v292-feedback/20260808-080048/` | ✅ 七件套齐全 |
| 真实源码（Go） | `apps/cloud-workers-go`、`apps/cloud-api-go`、`packages/*` | 逐项核对的事实源 |

---

## 3. 逐项核对（每条附 文件:行号 或 命令输出）

### 3.1 4 MAJOR 闭合核对

**M1 — CURRENT/TARGET 拆分（实际停止点明确）→ 闭合 ✅**
- DOC-COMMS v2 §2 拆三节：§2.1 CURRENT CALL GRAPH（仅已接线事实，5 条实据）、§2.2 TARGET PATH（含 NOT-IMPLEMENTED 标注）、§2.3 实际停止点表（4 停止点，均标 TEST-ONLY/NOT-IMPLEMENTED/BLOCKED）。
- TransitionCoordinator 不再画进 CURRENT（G6 实为 IMPLEMENTED+TESTED，但 live worker 不走，标注 TEST-ONLY）——与 G6-FEEDBACK 证据（OBS-1 executor 未接 DB 权威层）一致。
- 代码印证：`authorityruntime/feedback.go` RunSettlementFeedback 用 `settled.OperationID`（feedback.go:93,101-102）绑定 Transition，但 live `cmd/ota-worker` 走 legacy Envelope（见 M2）。

**M2 — operation_id 贯穿逐项状态准确 → 闭合 ✅**
- §3 逐行状态表：模型层 EvidenceRecord.OperationID / AuditBundle.OperationID / Settlement.OperationID / OTA-E2E 编排器内 = IMPLEMENTED/IMPLEMENTED+TESTED；HTTP 入口→worker、AuthorityRuntime 端口、链事件/投影、通用业务 = NOT-IMPLEMENTED / NOT-VERIFIED / NOT-APPLICABLE。无全局"贯穿"夸大。
- 代码印证（独立核对）：
  - `packages/evidencev29/evidence_record.go:32` OperationID（// bytes32）；`:56-58` 进 eventHashParts；`:74` 空校验含 OperationID；`:77` `AEGIS:EVIDENCE:v2`。→ 与 §3/§7.2 一致 ✅
  - `packages/evidencev29/audit_bundle.go:23-24` BundleID + OperationID。→ 与 §3 一致 ✅
  - `apps/cloud-workers-go/internal/ota/envelope.go:11` `EnvelopeVersion="aegisdrive.vehicle.v1"`、`:19` CorrelationID、**无 operation_id 字段**。→ 与 §3/§7.1#2 一致 ✅
  - `apps/cloud-workers-go/internal/authorityruntime/ports.go` 6 Port 接口（Identity/Trust/Lease/Upgrade/V2X/Evidence），方法签名**均无 operation_id 参数**。→ 与 §3 一致 ✅
  - `apps/cloud-workers-go/internal/projection/event.go:67-90` ChainEvent 结构**无 operation_id / block_hash / tx_index / removed** 字段。→ 与 §3/§5 一致 ✅
  - `apps/cloud-workers-go/internal/ota/e2e.go:60` E2EConfig.OperationID、`:105/141` E2EOrchestrator.Run、`:250` rebuildBundle、`:289-290` EvidenceID=hexID(evidence,...)/OperationID。→ 与 §3（OTA-E2E 编排器内贯穿）一致 ✅

**M3 — 五列工程矩阵真值可查 → 闭合 ✅**
- §4 五列矩阵（CODE/TEST/PROD-WIRED/E2E/STATUS）逐格填路径/证据；三处 ⚠️ 诚实标注（live besu router 未供、coordinator executor 未接 DB、OTAE2E 仅 TEST-ONLY）。矩阵诚实注记明确"三者均非生产可用"。
- 代码印证：
  - `apps/cloud-workers-go/internal/chain/client.go:61` `http.Client{Timeout:30*time.Second}`、`:354` call()、`:251` sendContractCall、`:100` eth_getTransactionReceipt、`:125` eth_blockNumber、`:151` eth_call、`:301` eth_getTransactionCount、`:313` eth_gasPrice、`:325` eth_sendRawTransaction。→ 与 §4/§5/§9.1（chain.Client + 四层拆分）一致 ✅
  - `apps/cloud-workers-go/internal/chain/abi.go:19-25` SigRecordAudit/SigRegisterBatch/SigGetBatch/SigVerifyBatchExists。→ 与 §7.1#6/§9.1 一致 ✅
  - `apps/cloud-workers-go/internal/projectioningest/query.go:53,81,92,124` /projection/state → handleState → ReadDerivedState → writeErr（400/500 语义）。→ 与 §4/§6 QueryServer 箭头修正一致 ✅

**M4 — 投影幂等与 reorg 模型完整 → 闭合 ✅**
- §5 拆五层（event identity / canonical membership / finality / projection application / rollback），如实披露 inbox 无 block_hash/removed/finality_status、rollback 层 NOT-IMPLEMENTED，并评估"tx_hash 复用漏投影"真实缺口（非仅措辞）。
- 代码印证（独立核对）：
  - `apps/cloud-workers-go/internal/projection/inbox.go:28-34` IdempotencyKey = `fmt.Sprintf("%d|%s|%s|%d|%s", ChainID, ContractAddress, TransactionHash, LogIndex, EventSignature)`（5 字段，**无 block_hash**）。→ 与 §5.1 一致 ✅
  - `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go:4181` up76：`chain_event_inbox` 列 chain_id/contract_address/tx_hash/log_index/event_signature/idempotency_key/domain/event_type/subject_id/block_number/event_ts/payload/finalized/accepted_at，**无 block_hash/tx_index/removed/finality_status/observed_at**；PK(idempotency_key)、UNIQUE(chain_id,contract_address,tx_hash,log_index,event_signature)、finalized TINYINT(1) DEFAULT 1。→ 与 §5.1（inbox DDL 逐字段）完全一致 ✅
  - `inbox.go:54` 拒绝非终局事件（fail-closed）、`:75` AcceptedDuplication 幂等 no-op。→ 与 §5.1/§6.1 一致 ✅

### 3.2 7（/8，见 GAP-01）MEDIUM 闭合核对

§6/§6.1/§7 逐项闭合，全部与源码一致：
- 轮询措辞（periodic JSON-RPC polling，非长连接）→ `chain/client.go` call/轮询 ✓
- QueryServer 箭头反向修正（业务查询→QueryServer→ReadDerivedState→MySQL 读模型，只读无写面）→ `projectioningest/query.go` ✓
- MySQL 协议定位（wire protocol over TCP/TLS；database/sql 是 SQL 抽象层）→ go-sql-driver/DSN ✓
- chain.Client 四层拆分（Application Port/Transport/Blockchain RPC/Contract ABI）→ `chain/client.go`+`abi.go` 已核实 ✓
- CBOR 定位（Canonicalization/Signing Encoding 非传输编码）→ `packages/canonical` ✓
- JWT/GatewaySignature 字段补齐 → `middleware/auth.go`/`gateway_signature.go` ✓
- 每网络边界错误/重试/超时/幂等语义（§6.1 8 边界表）→ 各边界源码 ✓
- 接口版本治理（§7 8 类对象 + EvidenceRecord 升级兼容）→ canonical/evidence 源码 + up76 ✓

### 3.3 代码事实抽查结论（≥5+，实际 12+ 项）

全部抽查**与 DOC-COMMS-01 v2 文档声明一致**，无夸大、无伪装。核心事实（envelope/ports/projection/chain/evidence/up76/e2e/query/feedback）均得到行号级独立复核。DOC-COMMS-01 v2 的诚实标注（TEST-ONLY / NOT-IMPLEMENTED / NOT-VERIFIED / BLOCKED）与真实源码状态一致，未注水。

---

## 4. 迁移链 / 版本 / 编号记录完整性

| 检查项 | 结论 |
|---|---|
| migration up76 inbox schema | ✅ 核实现状（见 M4）与文档 §5.1 逐字段一致 |
| migration up18/up20/up50/up53 gateway_identities/nonce_records | ✅ `migrations.go:40,42,47,95,1181,1303` 存在 |
| 版本治理（§7 8 类对象） | ✅ 逐类列出载体与主张，含 GovernedOperationEnvelope PENDING（诚实标 NOT-IMPLEMENTED） |
| 本卡证据产物 | 按任务指令输出至 `evidence/v29/v292-comm-gate/` |

---

## 5. 缺口列表（GAP-N）

### GAP-01（MINOR，不阻塞）DOC-COMMS-01 v2 MEDIUM 计数自相矛盾
- **现象**：DOC-COMMS-01 v2 头部（§1 line 7）声明"按 2026-08-08 独立架构审计 **4 MAJOR + 7 MEDIUM** 逐条整改"；但本文档 **§11 闭合映射表实际列出 4 MAJOR + 8 MEDIUM**（8 个 MEDIUM 中多出"接口版本治理缺失"，§7）。标题/头部与 §11 闭合表对 MEDIUM 数量表述不一致（7 vs 8）。
- **影响**：本 Gate 的验收动作即"逐项核对 4 MAJOR + 7 MEDIUM 是否闭合"。因**原始独立架构审计的原始意见清单未存仓库**（仓库内仅 DOC-COMMS v2/AUTH-PROTOCOL 引用"独立架构审计"，原始清单不可得），无法从权威源证明确切是 7 还是 8 项 MEDIUM。无论 7 或 8，**本次核对确认全部列出项（7 项 §6 + 接口版本治理 §7）均已真实闭合**——差只是计数声明与闭合表不一致，非闭合内容缺失。
- **处置**：建议 docwriter 在下一次修订统一 MEDIUM 计数（头部"7 MEDIUM"→"8 MEDIUM" 或 §11 表收敛为 7 项并说明"接口版本治理"是否独立于 7 MEDIUM 之外）。不阻塞 G-COMMS Gate 通过。

---

## 6. 结论（二值）

**结论：✅ PASS**

- 4 MAJOR + 全部 MEDIUM（§11 表中的 8 项，含接口版本治理）均真实闭合，且经 12+ 处源码行号级独立复核一致。
- DOC-COMMS-01 v2 体现 fail-closed：CURRENT/TARGET 严格拆分、真实缺口（live Besu、coordinator executor、OTAE2E live worker、投影 reorg）如实披露未伪装，未注水 PASS。
- AUTH-PROTOCOL-01 与 ENVELOPE-01 作为关联输入均诚实自评（AUTH-PROTOCOL 列 FIND-SIG-01 MAJOR 等缺口待单独授权修复；ENVELOPE-01 明确 PROPOSED/NOT WIRED）。
- 唯一记录项：**GAP-01（MEDIUM 计数自相矛盾，MINOR，不阻塞）**，交由 docwriter 后续统一。

**NOT_VERIFIED / FAIL 不成立的原因**：各审计项闭合均基于实际代码事实（非文档自述），且关键声明已独立重证。GAP-01 属文档卫生/计数声明问题，未改变任何闭合事实。

---

## 7. 审计不变性声明

- 本审计全程**只读**：未修改任何代码、未改动任何迁移/测试/配置。
- 无任何 git 写操作（无 commit / push / checkout / clean）。
- 未启动/停止任何容器（本卡无需 docker 交互；被审源码包 只读查证）。
- 未创建任何 hermes-verify-* 临时脚本；本报告为仓库内正规 evidence 产物。
- 唯一写入：`evidence/v29/v292-comm-gate/gate-approval.md`（本报告），符合任务卡输出路径约定。
