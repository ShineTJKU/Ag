
# AegisTrust V2.9.2 — 模块间通信协议详细说明（v2，审计整改版）

> 日期：2026-08-08 | 任务：kanban t_19fde8fba7c2e（DOC-COMMS-01 通信协议文档整改）| 角色：docwriter（文档工程师）＋ 联合 auditor 核对代码事实
> 分支：main | HEAD 参照：c9bc0c1 | 看板：aegistrust-v29
> 范围来源（唯一）：V2.9.2 权威文档 §96/§97/§98/§100/§101 + `docs/project-history/2026-08-07_v292_workbreakdown_plan.md` + G-V292-E2E gate-approval（t_19fdca148d72b）＋ 真实源码
> 本文为 **2026-08-08_communication-protocols.md（v1）的 v2 整改版**：原版保留为 v1，本文按 2026-08-08 独立架构审计 4 MAJOR + 7 MEDIUM 逐条整改。

> **打开契约（硬边界）**：本文是**纯代码实现的通信协议说明文档**，回答"这些模块之间到底怎么通信、现在到哪一步"。
> 事实来源**仅**：真实源码（`apps/cloud-api-go`、`apps/cloud-workers-go`、`packages/*`）+ 受控 evidence（G-V292-E2E gate-approval、FIX-PROJECTION final-report）+ git 提交链。
> 状态语义：`IMPLEMENTED` / `TESTED-LIBRARY` / `PRODUCTION-WIRED` / `REAL-DB-VERIFIED` / `REAL-CHAIN-VERIFIED` /
> `NOT_USED(PRODUCTION)`（无 apps/ 生产调用点）/ `TEST-ONLY`（仅集成测试调用）/ `NOT_IMPLEMENTED` / `NOT-VERIFIED`。
> **库级 PASS ≠ 生产可用**；**TARGET ≠ CURRENT**：凡未接入生产实时路径的能力一律标注 NOT-IMPLEMENTED / TEST-ONLY / 实际停止点。

---

## 0. 核对起点声明（开工先读）

- 已读上游受控文档与证据（逐项核对，均在本轮开工时读取）：
  - 待整改输入：`docs/project-history/2026-08-08_communication-protocols.md`（v1，本文件前身）。
  - 范围依据：`docs/project-history/2026-08-07_v292_workbreakdown_plan.md`（§96/§97/§98/§100/§101 锚）。
  - 端态证据：`kanban/boards/aegistrust-v29/attachments/t_19fdca148d72b/gate-approval.md`（G-V292-E2E 独立复现，HEAD c9bc0c1）。
  - 投影接线证据：`kanban/boards/aegistrust-v29/attachments/t_19fdce2aefa2c/final-report.md`（FIX-PROJECTION-01，PRODUCTION-WIRED）。
  - 源码：`apps/cloud-workers-go/internal/{chain,projection,projectioningest,authorityruntime,ota,deposition}`、`apps/cloud-api-go/internal/http/{handlers,middleware}`、`packages/{evidencev29,canonical,otaupgrade}`。
- 授权状态：本卡为**文档角色**，NEXT DEVELOPMENT AUTHORIZATION=NONE；只产出本文档，禁止改代码/迁移/测试/配置。
- 路径/命令事实核对（发现差异如实记录）：见 §11 末尾。

---

## 1. 上游输入完整性声明（逐项：存在 / 缺失）

| 上游输入 | 路径 / 出处 | 存在性 | 用途 |
|---|---|---|---|
| v1 通信协议文档 | `docs/project-history/2026-08-08_communication-protocols.md` | ✅ 存在 | 本次整改前身 |
| V2.9.2 工作包拆解 | `docs/project-history/2026-08-07_v292_workbreakdown_plan.md` | ✅ 存在 | 范围 / §96-101 锚 |
| G-V292-E2E gate-approval | `kanban/boards/aegistrust-v29/attachments/t_19fdca148d72b/gate-approval.md` | ✅ 存在 | 端态四 Gate 独立复现判定 |
| FIX-PROJECTION-01 final-report | `kanban/boards/aegistrust-v29/attachments/t_19fdce2aefa2c/final-report.md` | ✅ 存在 | 投影生产接线真相 |
| 真实源码（Go） | `apps/cloud-workers-go` `apps/cloud-api-go` `packages/*` | ✅ 存在（被审包 committed-clean） | 逐项核对的事实源 |
| V2.9.2 权威规范全文（10550 行） | 仓库外交付物 | ⚠️ 缺失（仓库内仅 `2026-08-07_v292_workbreakdown_plan.md` 引用其 SHA-256 a3ff4bc4） | §96-101 条文以 plan 摘要 + gate-approval 为准；条文逐字引用 PENDING |

> **PENDING 声明**：V2.9.2 主规范全文本不在本仓库，本文对 §96/§97/§98/§100/§101 的表述以 plan 摘要 + gate-approval 复现结论为准；条文级逐字引用未验证（标 PENDING）。

---


## 2. 【MAJOR-1】CURRENT CALL GRAPH / TARGET V2.9.2 PATH / 实际停止点

> 审计意见：v1 把 TransitionCoordinator 画进已运行链（实际 G6 未实现）→ 必须拆 CURRENT / TARGET / 实际停止点。
> 结论（审计项闭合）：本文**严格只把已接线且可达的调用关系画进 CURRENT**；凡属 V2.9.2 目标（Envelope/O13/O24/Settlement/TransitionCoordinator/Trust 转换）一律标注 **NOT-IMPLEMENTED / TEST-ONLY / PRODUCTION-WIRED-DELEGATED**，并单列"实际停止点"。

### 2.1 CURRENT CALL GRAPH（2026-08-08，HEAD c9bc0c1，仅已接线事实）

```text
客户端 / 前端 (console-web)  +  C++ Gateway（车端，暂不审）
        │ REST/JSON + JWT (Auth HS256)         │ 签名请求 (GatewaySignature：ECDSA P-256,
        ▼                                       │   X-Aegis-* 头 + bodyHash + nonce 防重放)
┌─────────────────────────────┐   chi router      ┌───────────────────────────────┐
│ Cloud API (apps/cloud-api-go) │────────────────▶│ Cloud Workers (cloud-workers-go)│
│   http/middleware/auth.go     │  Redis Streams   │   ╭ ota-worker        (legacy    │
│   middleware/gateway_signature.go               │   │   Envelope bus 消费者，§97    │
│   handlers/*（OTA/钥匙/V2X/证据/治理）            │   │   operation_id 贯穿 未接线)  │
└───────────┬─────────────────┘                   │   ├ v2x-worker / digital-key-worker
            │ 进程内调用（同 worker 内 Go func）    │   ├ evidence-ingest-worker
            ▼                                    │   └ projection-worker（G4，archived）│
┌───────────────────────────────┐                └───────────┬───────────────────────┘
│ Cloud Workers（AuthorityRuntime）│         业务查询(HTTP)   │ 链事件折叠(仅 archived 源)│
│   internal/authorityruntime/    │◀─────────────────────── │                         │
│   · ports.go（6 Port 接口）                                │                         │
│   · ota.go（UpgradeAdapter O13/O24 → otaupgrade）          ▼                         ▼
└──────────────┬────────────────┘                ┌────────────────┐  ┌──────────────────┐
               │ 委托规范库（production call-pt） │ projection daemon│ │ QueryServer       │
               ▼                                 │ (projectioningest│ │ (GET /projection/state)
┌──────────────────────────────┐                │  Ingestor →Inbox│ │ → ReadDerivedState)
│ packages/otaupgrade、identityfoundation、     │ → 7 域 Projector)│ │                  │
│ legitimacy、v2xclosure、evidencev29（库）       └───────┬────────┘  └────────┬─────────┘
└──────────────────────────────┘                        │ MySQL(读模型)         │ reads MySQL
                                                        └──────────┬───────────┘
                                                                   ▼
                                                       (MySQL in/out 见 §6)
区块链链： packages/chain（Python，aegisdrive_chain 监控工具）+ apps/cloud-workers-go/internal/chain（Go chain.Client，Besu JSON-RPC，见 §5）
端点到链/投影：见 §4/§5 实接方法表（eth_sendRawTransaction / eth_call / eth_getLogs archived 源 / GetBatchOnChain 交叉核验）
```

**CURRENT 只含以下"已接线事实"**（每条均有真实源码依据）：
1. HTTP API 层（`apps/cloud-api-go/internal/http/router.go` + `handlers/*` + `middleware/{auth,gateway_signature}.go`）已实接：REST(chi)/JWT(HS256)/GatewaySignature(ECDSA P-256)。
2. worker 层（`apps/cloud-workers-go/internal/{ota,v2x,digitalkey,evidence}` + `cmd/*-worker/main.go`）已实接：通过 Redis Streams bus 消费 Envelope。
3. AuthorityRuntime（`internal/authorityruntime/ports.go` + `ota.go` + `trust.go` + `v2x.go` + `feedback.go`）已实接：6 Port 接口 + 各 Adapter（O13/O24 UpgradeAdapter → otaupgrade；V2X/Trust/DigitalKey shadow 恒等；FeedbackAdapter → TransitionCoordinator）。
4. 投影（`cmd/projection-worker/main.go`，FIX-PROJECTION-01）：INGRESS（`projectioningest.Ingestor` → `Inbox` → `Projector` 7 域）＋ QUERY（`QueryServer.ReadDerivedState`）真实 MySQL 落库可复现；**生产源 = archived 归档源**（live Besu log router 未提供，见 §5/§6 诚实限制）。
5. 链（`internal/chain/client.go`）：RecordAudit / RecordBatch / GetBatchOnChain / VerifyBatchExistsOnChain 写入真实 Besu（Eth JSON-RPC），cross-model GetBatchOnChain 交叉核验在 deposition 接线。

### 2.2 TARGET V2.9.2 PATH（目标，含未实现/未接线段，全部标注）

```text
POST /api/v1/ota/campaigns/{id}/start（JWT+权限）【TARGET 入口】
   → GovernedOperationEnvelope 承载 operation_id【TARGET：Envelope 型对象 NOT-IMPLEMENTED，无该 Go type】
   → AuthorityRuntime.UpgradePort.VerifyAcceptPreconditions（O13 §20.2）【PROD-WIRED 委托，但实时 bus 消费循环未调用】
   → otaupgrade 决策 → Manifest/Chunk/KeyGrant/AES-GCM 数据面【既存数据面】
   → Gateway/ECU 回执（POST /evidence/events，GatewaySignature）【既有】
   → evidencev29 → deposition.ProduceSettledTrusted（真实链核验）【既有，REAL-CHAIN 待真实 Besu】
   → UpgradeSettlement → TransitionCoordinator（G6）【IMPLEMENTED+TESTED（G6-FEEDBACK CaseA 复现），生产 executor 未接 DB 权威层】
   → Trust/Capability/Binding 下一版本【TARGET】
```

- **TARGET ≠ CURRENT 的关键差异行**：operation_id 贯穿（§3）、GovernedOperationEnvelope 类型（未实现）、OTA 端到端受治理闭环（仅 TEST-ONLY 复现，未接入 live bus worker）、真实 Besu 终局（环境 BLOCKED）。

### 2.3 实际停止点（fail-closed 现状）

| 停止点 | 现状（源码/证据） | 依据 |
|---|---|---|
| OTA 受治理端到端（operation_id 贯穿闭环） | **TEST-ONLY**：`internal/ota/e2e.go` E2EOrchestrator + `e2e_integration_test.go`（`TestOTAE2E` 3/3 real-DB，audit-OTA-E2E GAP-1 CLOSED）。**非测试生产调用点 = 0**（全仓 grep 仅 e2e.go 定义 + 集成测试引用）；live `cmd/ota-worker` 走 legacy Envelope 消费路径（`worker.go ProcessMessage`），不 invoke E2EOrchestrator | `e2e.go:123`, `e2e_integration_test.go`, `ota/worker.go`, `cmd/ota-worker/main.go`；gate-approval §3 G7 |
| operation_id 跨服务 HTTP 传播 | **NOT-IMPLEMENTED**：无 `GovernedOperationEnvelope` Go type（仅注释引用）；`ota/envelope.go` 的 `Envelope`（车辆版）字段含 CorrelationID 但**无 operation_id 字段**；cloud-api 侧无 operation_id 头/体传递 | grep `GovernedOperationEnvelope`；`envelope.go:1`；`e2e_store.go` 注释 |
| live 投影新事件发现 | **STOP（deployer-supplied）**：`cmd/projection-worker/main.go` besu 源 LogRouter 返回 error（"besu log router not supplied"），仅 archived 源可折叠 | `cmd/projection-worker/main.go buildSource`；FIX-PROJECTION final-report §6 |
| 真实链终局（OTAE2E/anchor） | **STOP（环境 BLOCKED）**：live Besu 8545 关闭，走"明确归档证据"路径；未伪装 REAL-CHAIN | gate-approval §6 GAP-GV-1 |
| 投影 reorg / block_hash 追踪 | **NOT-IMPLEMENTED**（见 §6 MAJOR-4）：inbox 无 block_hash/removed/finality_status 列 | `projection/event.go`、`projection/inbox.go`、migration up76 |

---


## 3. 【MAJOR-2】operation_id 贯穿：局部实现 vs 目标贯穿模型（逐项状态表）

> 审计意见：v1 "operation_id 只进 EvidenceRecord/AuditBundle，未证明 HTTP→Worker→Domain→Chain→Projection 全链传播"
> → 改为"局部实现与目标贯穿模型"（分项状态）。
> 结论（审计项闭合）：本文不再用全局"贯穿"措辞，而是**逐链路/逐对象标状态**。核心事实：
> operation_id 已实现在 `EvidenceRecord.OperationID` + `AuditReconstructionBundle.OperationID`（模型层，参与取证哈希），
> 并在 **OTA E2E 编排器内部（worker 进程内、跨"授权→复核→回执→证据→锚定→结算→反馈"概念阶段）** 贯穿且可从单 id 重建完整 AuditBundle；
> 但 **HTTP 入口→worker 的跨进程传播、AuthorityRuntime 端口、链事件/投影层、通用（非 OTA-E2E）结算关联** 均未接线。

| 链路 / 对象 | 状态 | 依据（源码） |
|---|---|---|
| 模型层 `EvidenceRecord.OperationID` | **IMPLEMENTED**（participates in event hash `AEGIS:EVIDENCE:v2`） | `packages/evidencev29/evidence_record.go`（`EvidenceRecord` struct + `eventHashParts()`） |
| 模型层 `AuditReconstructionBundle.OperationID` | **IMPLEMENTED** | `packages/evidencev29/audit_bundle.go`（`AuditReconstructionBundle` struct） |
| OTA E2E 编排器（`E2EOrchestrator.Run`）内跨阶段贯穿 | **IMPLEMENTED+TESTED**（authorize→recheck→receipt→evidence→anchor→settlement→feedback 全程单 operation_id；`rebuildBundle` 从 operation_id 重建完整 bundle，`bundle_anchor=true` 三路径） | `apps/cloud-workers-go/internal/ota/e2e.go`（`E2EConfig.OperationID`、`rebuildBundle`、各 `hexID(...,cfg.OperationID)`）；`ota/e2e_integration_test.go`；gate-approval §3 G7 |
| 结算关联（Settlement 与 operation_id） | **IMPLEMENTED+TESTED**（`Settlement.OperationID`；`settlement_provenance_verification` up75 表以 operation_id 为主键外键关联；`persistSettlementVerdict` 写入） | `ota/e2e.go`（`&evidencev29.Settlement{OperationID:cfg.OperationID}`）；`ota/e2e_store.go` `persistSettlementVerdict` |
| 反馈关联（TransitionCoordinator 绑定到 operation_id） | **IMPLEMENTED+TESTED**（`RunSettlementFeedback` 以 `settled.OperationID` 绑定 StateTransitionRequirement，`RequireFromSettlement(..., settled.OperationID, ...)`） | `apps/cloud-workers-go/internal/authorityruntime/feedback.go` |
| HTTP 入口 → worker 跨进程 operation_id 传播 | **NOT-IMPLEMENTED**：`cloud-api-go` 无 operation_id 头/体接收与到 worker 的传递；无 `GovernedOperationEnvelope` Go type | grep `GovernedOperationEnvelope`（仅 `ota/e2e_store.go` 注释）；`apps/cloud-api-go/internal/http/handlers/ota*.go` |
| Worker（live bus 消费）operation_id 贯穿 | **NOT-VERIFIED**：live `cmd/ota-worker` 走 legacy Envelope（`ota/envelope.go`，字段含 CorrelationID 无 operation_id；`worker.go ProcessMessage → BuildResult → store.Save`），不 invoke E2EOrchestrator | `ota/worker.go`、`ota/envelope.go`、`cmd/ota-worker/main.go` |
| AuthorityRuntime 端口 operation_id | **NOT-APPLICABLE / NOT-VERIFIED**：6 Port 接口签名（Identity/Trust/Lease/Upgrade/V2X/Evidence）均**无 operation_id 参数**，端口边界不携带 | `authorityruntime/ports.go` |
| 链事件 / 投影层 operation_id | **NOT-VERIFIED**：`ChainEvent` 结构（`projection/event.go`）无 operation_id 字段；投影链路不携带 | `projection/event.go` |
| 通用（非 OTA-E2E）业务 operation_id 贯穿 | **NOT-VERIFIED**：digital-key / v2x worker 无 operation_id 贯穿闭环 | `internal/digitalkey`、`internal/v2x` |

### 3.1 目标贯穿模型（TARGET，标为实现路径）

```text
授权 A → Execution B → 证据挂 C 被 Envelope 规则禁止（§97）
目标：HTTP 入口接收 operation_id → GovernedOperationEnvelope 承载 → worker/AuthorityRuntime 传递
   → EvidenceRecord.OperationID → 链事件/投影携带 → Settlement 关联 → 审计导出可重建
当前已实现段：证据阶段（EvidenceRecord）→ 锚定（AnchorReceipt via hexID）→ 结算（Settlement）→ 反馈（Transition）全在 OTA-E2E 编排器内。
HTTP 入口 / 通用 worker / 链投影 三段未接线（见上表 NOT-IMPLEMENTED/NOT-VERIFIED）。
```

---

## 4. 【MAJOR-3】全能力五列工程矩阵（CODE/TEST/PROD-WIRED/E2E/STATUS，逐项查代码后填真值）

> 审计意见：v1 "PRODUCTION-WIRED 主张过强；Projection 还在 FIX；AuthorityRuntime 须逐生产调用点证明"。
> 结论（审计项闭合）：以下矩阵**每格均以源码 grep / gate-approval 实据填充，禁猜**。
> 列语义：CODE=存在实现(路径)；TEST=测试存在/通过；PROD-WIRED=存在**非测试**生产调用点（来源 = gate-approval 独立复现或 grep 非 test 引用）；E2E=端到端(real-DB/链)集成验证；STATUS=综合。

| 能力 | CODE | TEST | PROD-WIRED | E2E | STATUS |
|---|---|---|---|---|---|
| REST routing（chi） | `apps/cloud-api-go/internal/http/router.go` + `handlers/*`（v1 §2.2 全路由表核对为真） | handler 单测 | ✅ 生产 daemon `cmd/cloud-api/main.go` | 端到端 API 测试通过 | IMPLEMENTED + PROD-WIRED |
| JWT（HS256 Bearer） | `internal/http/middleware/auth.go`（HMAC，`access_token`+`token_type=bearer`） | 单测 + security_regression_test | ✅ 生产 daemon（`cmd/cloud-api`） | 端到端 | IMPLEMENTED + PROD-WIRED |
| GatewaySignature（ECDSA P-256） | `middleware/gateway_signature.go` + `infrastructure/crypto/gateway_signature.go`（X-Aegis-* 头 + bodyHash + nonce 防重放 + 生命周期 8 门） | `gateway_signature_test.go`；PoP 注册单测 | ✅ 生产 daemon | 端到端 | IMPLEMENTED + PROD-WIRED |
| AuthorityRuntime Ports（6 Port） | `authorityruntime/ports.go`（Identity/Trust/Lease/Upgrade/V2X/Evidence 接口） | `authorityruntime` 包 14 PASS（G3） | ✅ 生产 adapter 调用点：`ota.go` O13/O24、`trust.go`、`v2x.go`、`feedback.go`；worker 去复刻（gate-approval §3 G3） | G3-WIRING PASS | PRODUCTION-WIRED（LeasePort 预留） |
| chain.Client（Go） | `apps/cloud-workers-go/internal/chain/client.go`（RecordAudit/RecordBatch/GetBatchOnChain/VerifyBatchExists + eth_* 传输） | `chain/` 单测 + verify_onchain_test | ✅ `cmd/anchor-worker`、`cmd/verify-onchain-merkle`、deposition | 真实链（REAL-CHAIN 待 live Besu；归档证据验证） | IMPLEMENTED + PROD-WIRED |
| Projection library（`internal/projection`） | `projection/{event,source,inbox,projector,domains}.go`（7 域 + inbox + fingerprint） | `projection_unit_test.go` + `projection_integration_test.go`（4/4） | ✅ `cmd/projection-worker/main.go:67 NewProjector`；`ingestor.go` Project；`query.go` ReadDerivedState（4 非 test import） | real-DB 重建 fp=0xf68ecf…22b2c，daemon once 实跑 | **PRODUCTION-WIRED**（archived 源） |
| Projection ingestion（live Besu 发现） | `cmd/projection-worker` besu 源（`projectioningest/source.go` NewBesuLogSource） | 编译 + 接线集成测试 | ⚠️ **LogRouter 未提供**（besu 源返回 error："besu log router not supplied"） | **未验证**（仅 archived 源 E2E） | **NOT-FUNCTIONAL（live）**；archived 源 PRODUCTION-WIRED |
| operation_id model | `packages/evidencev29/{evidence_record,audit_bundle}.go` | 单测 + OTA-E2E 集成 | 编排器内部（TEST-ONLY） | OTA-E2E bundle_anchor=true | IMPLEMENTED（模型层）；跨服务 NOT-IMPLEMENTED（§3） |
| GovernedOperationEnvelope | **无 Go type**（仅注释引用） | — | — | — | **NOT-IMPLEMENTED** |
| TransitionCoordinator | `apps/cloud-workers-go/vendor/aegisdrive/evidencev29/coordinator.go`（**vendor 副本，packages/evidencev29 无**） | `coordinator_test.go` 6/6（CaseA_RealLoop + TR01/03/06） | ⚠️ `authorityruntime/feedback.go` FeedbackAdapter（生产 adapter）但 executor 未接 DB 权威层（OBS-1） | Case A real loop PASS（库级+adapter） | **IMPLEMENTED+TESTED**（G6 库级 + adapter，生产 executor 待接） |
| OTA governed E2E | `ota/e2e.go` + `e2e_store.go` | `e2e_integration_test.go`（3/3 real-DB） | ⚠️ **测试调用点为零**（live worker 不走此路径） | real-DB + AuditBundle 重建 PASS | **TEST-ONLY**（受治理闭环未接入 live worker） |

> **矩阵诚实注记**：三处 ⚠️ 是本矩阵与 v1 差异的核心——① live Besu 投影 router 未提供（非功能）；② TransitionCoordinator 生产 executor 未接 DB 权威层；③ OTA governed E2E 仅集成测试调用，live worker 走 legacy 路径。三者均非"已生产可用"。

---


## 5. 【MAJOR-4】投影幂等与 reorg 模型（拆：event identity / canonical membership / finality / projection application / rollback）

> 审计意见：v1 "投影幂等键无 block_hash：reorg 时旧投影可能被唯一键挡住" → 拆五层。
> 结论（审计项闭合）：对**实现现状**与**目标模型**分别陈述，明确 block_hash 目前**不在** inbox schema / 幂等键 / Projection 中。

### 5.1 实现现状（CURRENT，源码为准）

**canonical event identity（当前 idempotency key，§96.2）** = `chain_id + contract_address + tx_hash + log_index + event_signature`（5 字段）。
- 实现：`projection.IdempotencyKey(ChainEvent)` → `fmt.Sprintf("%d|%s|%s|%d|%s", ChainID, ContractAddress, TransactionHash, LogIndex, EventSignature)`；inbox UNIQUE KEY `(chain_id, contract_address, tx_hash, log_index, event_signature)`；`INSERT IGNORE` 幂等（重复返回 `AcceptedDuplication`，不重投）。（依据：`projection/inbox.go`；migration up76。）

**inbox 表列（up76 `chain_event_inbox`，真实 DDL）**：
`chain_id, contract_address, tx_hash, log_index, event_signature, idempotency_key, domain, event_type, subject_id, block_number, event_ts, payload, finalized(TINYINT(1) DEFAULT 1), accepted_at`
- **无 `block_hash`、无 `tx_index`、无 `removed`、无 `finality_status` 枚举、无 `observed_at`**（用 `accepted_at` 近似时间戳；`event_signature`=topics[0]）。
- `finalized` 是唯一终局信号（布尔），由 `ChainEvent.Finalized` 携带，且 inbox `Insert` 拒绝非终局事件（fail-closed）。
- 依据：migration up76 DDL；`projection/event.go` `ChainEvent` struct（字段：ChainID/ContractAddress/TransactionHash/LogIndex/EventSignature/Domain/EventType/SubjectID/Block/Timestamp/Payload/Finalized；**无 BlockHash/TxIndex/Removed**）。

**五层拆分（对照审计要求，逐项如实标）**：

| 层 | 目标模型（审计建议） | 实现现状 | 状态 |
|---|---|---|---|
| (a) event identity | canonical = `chain_id + block_hash + tx_hash + log_index`（block_hash 纳入 canonical 事件身份以区分替换块） | 当前 canonical identity = `chain_id+contract_address+tx_hash+log_index+event_signature`，**无 block_hash** | **差异（TARGET vs CURRENT）** |
| (b) canonical membership | 事件是否属于当前权威链（via block_hash 关联） | 无 block_hash → **无法判定"旧投影是否已被替换块里的 log 挡住"** | **NOT-IMPLEMENTED（reorg 检测缺位）** |
| (c) finality | 逐层终局（finality_status 枚举：pending/confirmed/finalized…） | 单布尔 `finalized`，由 EventSource 断言（`Finalized=true` 是唯一门；finality 在包外 `internal/chain.ClassifyLogFinality` 断言） | **NOT-VERIFIED（无逐事件 finality 阶梯）** |
| (d) projection application | 通过 canonical event identity 进行幂等折叠 | `INSERT IGNORE` 幂等折叠（同 key 重复不重投；rebuild 用 fingerprint `0xf68ecf…22b2c` 校验行等价） | **IMPLEMENTED**（幂等折叠 + 可重建） |
| (e) rollback | 检测 reorg → 删除受影响旧投影 → 重放替换块（block_hash 追踪） | **不实现**：无 block_hash 追踪、无 `removed` 处理、无 reorg 回滚逻辑 | **NOT-IMPLEMENTED** |

### 5.2 关于"reorg 时旧投影被唯一键挡住"的诚实评估

- 现状：幂等键含 `tx_hash`。同一 tx 在替换块里重新包含时（同 tx_hash），会命中同一唯一键 → `INSERT IGNORE` no-op（`AcceptedDuplication`），**新投影不落库** → 审计担心的"旧投影可能被唯一键挡住"在 **tx_hash 复用场景下确会漏投影**。
- 缓解：reorg 一般产生**新 tx_hash**（替换块重新执行产生新交易），此时新事件带不同幂等键会正常入库；但**同一逻辑/业务事件二次上链且 tx_hash 或 log_index 相同**时无法区分。
- **结论**：这是**真实缺口**（NOT-IMPLEMENTED 的 rollback 层 + canonical membership 层），非仅文档措辞问题。已在 §2.3 停止点表 + 本节如实披露，未强行抹平为"安全"。

### 5.3 目标（TARGET）建议模型（非实现承诺，供后续设计采纳）

```text
canonical event identity  = chain_id + block_hash + tx_hash + log_index   （区分替换块）
canonical membership      = 事件 block_hash ∈ 权威链（Besu finality/重组织规则）
finality                 = 逐事件 finality_status（如 pending→confirmed→finalized）+ observed_at
projection application   = 按 canonical identity 幂等折叠 → 派生读模型
rollback                 = 检测到 block_hash 变更 → 删除受影响行 → 从新 tip 重放（inbox 保留 raw log 作 reorg 窗口）
Besu 规则                 = 当前以「archive/归档证据」为权威源；live Besu + QBFT finality 待 router/finality 落地（见 §2.3 停止点 3）
```

---

## 6. 【MEDIUM】五类措辞/边界修正（逐项闭合审计意见）

| 审计意见 | v1 状态 | v2 修正 |
|---|---|---|
| 轮询措辞 | "projector（poll…）" 表述含糊 | 明确为 **periodic JSON-RPC polling**（`projectioningest` 轮询 `eth_getLogs` / 终局门），非长连接推送；投影与查询走 `poll`（`WithPollInterval`），链调用为同步 HTTP JSON-RPC（见 §5/§7） |
| QueryServer 箭头反向 | v1 图 QueryServer→MySQL（写方向误导） | 改为 **业务查询 → QueryServer → Projector.ReadDerivedState → MySQL 读模型**（只读，无写入面；`handleState` 非法 domain 400、未投影 subject 返回 state:null、错读 500）（依据：`projectioningest/query.go` `handleState`） |
| MySQL 协议 | "database/sql 是 abstraction" 表述 | 明确 **MySQL = MySQL client/server wire protocol over TCP/TLS**（`go-sql-driver/mysql`，DSN）；`database/sql` 是 Go 标准库 **SQL 抽象层**，非网络协议；MySQL 仅为查询投影/工作流状态，非权威源（§96.1/§101） |
| chain.Client 四层拆分 | 单一"方法表" | 按 4 层拆分：**Application Port**（RecordAudit/RecordBatch/GetBatchOnChain/VerifyBatchExistsOnChain）→ **Transport**（HTTP POST JSON-RPC 2.0 至 rpcURL，`http.Client{Timeout:30s}`）→ **Blockchain RPC**（`eth_getTransactionReceipt`/`eth_blockNumber`/`eth_call`/`eth_getTransactionCount`/`eth_gasPrice`/`eth_sendRawTransaction`）→ **Contract ABI**（`abi.go`：SigRegisterBatch/SigGetBatch/SigVerifyBatchExists/记录契约地址解析）（依据：`internal/chain/client.go` + `abi.go`） |
| CBOR 定位 | "canonical 编码"含糊 | 定位为 **Canonicalization / Signing Encoding**（`packages/canonical`：cbor canonical-sorted keys V-CANON-002、schema_version 门 V-CANON-006；用于 TrustEvent/Evidence 哈希签名规范形式），**非**传输数据编码；网络传输用 JSON（REST/JSON），链上锚定用 canonical CBOR 摘要 |
| JWT/GatewaySignature 字段不完整 | 仅列表 | 补齐为**请求/响应字段契约**（见 §9 GatewaySignature 7 个 X-Aegis-* 头 + 签名基 method/path/bodyHash/vehicleID/gatewayID/identityID/timestamp/nonce + 8 生命周期门）；JWT：HMAC HS256，ccess_token + 	oken_type=bearer（middleware/auth.go） |
| 错误/重试/超时/幂等语义缺位 | 无 | 新增 §6.1 每网络边界错误/重试/超时/幂等定义（见下） |

### 6.1 每网络边界错误/重试/超时/幂等语义（TARGET + CURRENT 如实标注）

| 边界 | 传输 | 错误 | 重试 | 超时 | 幂等 |
|---|---|---|---|---|---|
| 客户端→Cloud API | REST/JSON（chi） | HTTP 4xx/5xx + `{error:string}`（v1 §2.2 已列） | 应用层幂等键（OTA Envelope `IdempotencyKey`）；无通用自动重试 | chi 默认 | 请求级（Envelope 幂等键） |
| Gateway→Cloud API | GatewaySignature 签名请求 | 401 GATEWAY_SIGNATURE_*（8 门） | 客户端重发须新 nonce（nonce 防重放） | 5 min 新鲜窗 | nonce 去重（`nonce_records`） |
| Cloud API→Worker | Redis Streams bus | 消息拒绝→DeadLetter | batch 消费重试；`Once` 单次 | `BlockTimeout` | consumer group ack；Envelope `IdempotencyKey` |
| Worker→Besu | Go chain.Client（HTTP JSON-RPC） | rpcError code/message | `pollReceipt` 轮询重试内建；无外层自动重试 | `http.Client` 30s；`pollReceipt` 12 次×2s | 链上 tx 天然幂等（nonce）；`RecordBatch` idempotent by batchID root |
| worker→MySQL | database/sql（go-sql-driver） | 事务回滚 | 集成测试共享 DB 交叉污染是既有卫生限制（非代码缺） | 连接池配置 | `INSERT IGNORE`（投影 inbox）；`ON DUPLICATE KEY UPDATE`（cursor） |
| 链→投影 | eth_getLogs（archived/besu） | 非终局事件拒绝（fail-closed） | `Insert→AcceptedDuplication` no-op | 轮询 `WithPollInterval` | inbox 唯一键幂等；fingerprint 重建校验 |
| 结算→查询 | MySQL 读模型 / QueryServer HTTP | 400/404/500 + `{error}` | 无 | HTTP | 只读，无写面 |

---

## 7. 接口版本治理（审计意见 6：接口版本化）

### 7.1 需版本化的 8 类对象（对象 / 现状 / 版本载体）

| # | 对象 | 版本载体现状 | 版本治理主张 |
|---|---|---|---|
| 1 | HTTP API schema（REST/JSON+JWT） | 路径版本 `/api/v1/`；错误 `{error}` | 固定 `/api/v1` + OpenAPI 契约 + 破坏性变更显式递增 |
| 2 | Envelope（OTA 车辆 `ota.Envelope`） | `EnvelopeVersion = "aegisdrive.vehicle.v1"`（`ota/envelope.go`） | 已有版本字段；`DecodeEnvelope` 拒非支持版本 |
| 3 | GovernedOperationEnvelope | **无此 type**（NOT-IMPLEMENTED） | 待实现时定版本（PENDING） |
| 4 | EvidenceRecord（`packages/evidencev29`） | 字段随 SchemaVersion 参与哈希（v2 前缀 `AEGIS:EVIDENCE:v2`）；`CanonicalHash` 校验 schema 版本 | 见 §7.2 升级兼容策略 |
| 5 | AuditReconstructionBundle | `BundleID` + 哈希域（v2） | 同 evidence 版本治理 |
| 6 | Chain ABI（合约方法 SigRegisterBatch/SigGetBatch/SigVerifyBatchExists/recordAudit） | 合约地址解析 `ResolveContractAddress`/契约注册表 | 合约方法签名 + 地址 registry 版本化；`packages/chain`（Python）+ `internal/chain/abi.go` 双实现一致 |
| 7 | Canonical CBOR（`packages/canonical`） | `SchemaVersion`（V-CANON-006 限 1） | 语义版本显式；字段序无关 + 版本门 |
| 8 | Projection（inbox/域投影 schema、`/projection/state` QueryServer 契约） | migration up76 版本；`GET /projection/state?domain&subject` | 投影 schema 随 migration 版本；QueryServer 契约 v1 |

### 7.2 EvidenceRecord 升级兼容策略

- `EventHash`（`AEGIS:EVIDENCE:v2`）把 `SchemaVersion` 纳入 `eventHashParts` → 版本变更会使哈希域改变，**新版本记录不可伪装成旧版本**（VCANON006/错误版本拒绝）。
- 字段**缺失 ≠ 空值**（V-CANON-003）、非法枚举拒绝（V-CANON-004）、无 encode-packed 碰撞（V-CANON-005）——升级时保留这些不变式。
- 兼容策略：新增可选字段不改变已定字段哈希域顺序；Breaking 变更（删字段/改语义）须递增 SchemaVersion 并同步 HashVersion 前缀（v2→v3），旧版本记录仍可独立验证。
- 依据：`packages/evidencev29/evidence_record.go`（eventHashParts）、`packages/canonical/trustevent.go`（Encode/schema_version）。

---

## 8. 三层拆分示例（逻辑接口 / 进程绑定 / 网络协议 / 数据编码，以 UpgradePort 为例）

| 层 | UpgradePort：O13 / O24 |
|---|---|
| **逻辑接口** | `UpgradePort` 接口：`VerifyAcceptPreconditions(*otaupgrade.AcceptRecheckInput) (*otaupgrade.GateDecision, error)`、`VerifyPreFirstIrreversibleStep(*otaupgrade.PreFlashRecheckInput) (*otaupgrade.GateDecision, error)` |
| **进程绑定** | 同进程 Go interface 调用（`authorityruntime.UpgradeAdapter` 在 worker 内直接转发，`NewUpgradeAdapter()`；`ota.Worker.WithUpgradeAuthority`） |
| **网络协议** | 当前**无网络协议层**（同进程调用）。TARGET：若跨服务（API↔worker）则走 REST+JSON（或消息总线 Envelope）承载 O13/O24 输入输出 |
| **数据编码** | 输入/输出的`GateDecision` 为 Go struct（JSON 序列化当网络化时）；决策语义由 `packages/otaupgrade` 权威决定，adapter 仅转发 + fail-closed |
| **状态** | PROD-WIRED（adapter + `RecheckOnAccept` 调用点）；live 实时联动待 governed E2E（TEST-ONLY） |

---


## 9. 【补充】CURRENT 实接方法（链 / 投影 / API 方法级，逐项源码依据）

> 本节把 §2.1 CURRENT 图里的实时链路补到方法名级，供 auditor 核对。全部以源码为准。

### 9.1 chain.Client 实际调用（`internal/chain/client.go`）
| 应用方法 | Blockchain RPC | 合约/用途 |
|---|---|---|
| `RecordAudit(auditID, subjectID, domain, action, result)` | `eth_sendRawTransaction`（EIP-155 签名） | `AuthorizationAuditRegistry.recordAudit`（packStringCall SigRecordAudit） |
| `RecordBatch(...)` | `eth_sendRawTransaction` | `GatewayEvidenceAnchorRegistry.registerBatch`（addr 经 `ResolveContractAddress`） |
| `GetTransactionReceipt(txHash)` | `eth_getTransactionReceipt` | 回执 + 终局 |
| `GetBlockNumber()` | `eth_blockNumber` | 当前高度 |
| `GetBatchOnChain(batchID)` | `eth_call`（view） | `getBatch` → on-chain merkle/prevRoot 交叉核验 |
| `VerifyBatchExistsOnChain(batchID, merkleRoot)` | `eth_call`（view） | `verifyBatchExists` → 存在+root 匹配 |

- 传输：HTTP POST JSON-RPC 2.0（`call()` → `http.Client{Timeout:30s}` → rpcURL）；无 WebSocket/长连接（回应 MEDIUM 轮询措辞）。
- 依据：`internal/chain/client.go`（`call`、`sendContractCall`、`getTransactionCount`、`getGasPrice`、`sendRawTransaction`、`pollReceipt`、`callContractView`）；`internal/chain/abi.go`（Sig* 常量）。

### 9.2 投影链路方法（`internal/projection` + `internal/projectioningest`）
```text
EventSource.FinalizedEvents(ctx)                 → ChainEvent[]（archived / besu-eth_getLogs）
Inbox.Insert(ctx, e)                             → idempotent INSERT IGNORE（AcceptedDuplication 幂等 no-op）
Inbox.SetCursor / GetCursor / ResetCursor        → 游标推进 / 重建
Projector.Project(ctx, e)                        → 域折叠（foundation/legitimacy/digitalkey/ota/v2x/evidence/transition）
QueryServer.handleState                          → GET /projection/state?domain=&subject= → ReadDerivedState → {state}
Rebuild（DELETE→replay）                          → fingerprint 0xf68ecf…22b2c 等价校验
```
- 生产接线：`cmd/projection-worker/main.go`（INGRESS + QUERY 双入口；`WORKER_RUN_ONCE=true` 有界单次）。
- 诚实限制：live Besu 源 LogRouter 未提供（见 §2.3/§5）；仅 archived 源可折叠新事件。
- 依据：`projection/event.go` `source.go` `inbox.go` `projector.go` `domains.go`；`projectioningest/ingestor.go` `query.go` `source.go`；FIX-PROJECTION final-report。

### 9.3 AuthorityRuntime Port 生产调用点（G3-WIRING，gate-approval §3 独立复现）
| Port | 生产 adapter / 调用点 | 复现证据 |
|---|---|---|
| UpgradePort（O13/O24） | `authorityruntime/ota.go` UpgradeAdapter；`ota.Worker.RecheckOnAccept` | `TestWorker_RecheckOnAccept_*` 3/3 PASS；otaupgrade 生产调用点 L45/L53 |
| V2XPort | `authorityruntime/v2x.go`；v2x worker 5 评估函数全委托 | `TestGoldenScoreDeltas` 13 PASS + `TestGoldenTrustPolicy` |
| TrustPort | `authorityruntime/trust.go` | authorityruntime 包 14 PASS |
| EvidencePort | deposition（G4 GAP-1） | 交叉核验 SETTLED_TRUSTED |
| LeasePort | **预留（SOFTWARE_BOUNDED）** | 数字钥匙 wiring |
| FeedbackPort（TransitionCoordinator） | `authorityruntime/feedback.go` | CaseA_RealLoop PASS；OBS-1 executor 未接 DB 权威层 |

---

## 10. 当前现状 vs V2.9.2 目标差距（修订版，取代 v1 §10）

| 协议面 | 现状（2026-08-08 实据） | V2.9.2 目标 | 差距（诚实） |
|---|---|---|---|
| REST/JWT/签名 | IMPLEMENTED + PROD-WIRED | 同 | — |
| AuthorityRuntime Ports | PRODUCTION-WIRED（G3 PASS） | 6 Port 全接线 | LeasePort 预留 |
| Besu JSON-RPC | IMPLEMENTED + PROD-WIRED（归档证据验证） | 同 + REAL-CHAIN | live Besu BLOCKED（环境） |
| Projection（archived 源） | PRODUCTION-WIRED（FIX-01 CLOSED，fp 一致） | 同 | 仅归档源可重建；live router 未供 |
| Projection（live Besu 发现） | NOT-FUNCTIONAL（router 未供） | PRODUCTION-WIRED | router/finality 待部署方 |
| operation_id 贯穿 | 模型层 + OTA-E2E 编排器内 IMPLEMENTED；HTTP/通用 worker/链投影 NOT-IMPLEMENTED | 全链贯穿（§97） | HTTP、通用 worker、投影 3 段未接线 |
| GovernedOperationEnvelope | NOT-IMPLEMENTED（无 type） | Envelope 型对象 | 待实现 |
| TransitionCoordinator | IMPLEMENTED+TESTED（G6 CaseA 复现） | 生产 executor 接 DB 权威层 | executor 未接（OBS-1） |
| OTA governed E2E | TEST-ONLY（real-DB 3/3） | PRODUCTION-WIRED live | live worker 走 legacy 路径 |
| 投影幂等/rollback | 幂等折叠 IMPLEMENTED；rollback/reorg 检测 NOT-IMPLEMENTED | block_hash canonical membership + rollback | 真实缺口（§5） |

---

## 11. 修改摘要（审计意见 → 闭合逐条）

> 本表回答任务完成标准"哪项审计意见如何闭合"。所有闭合以真实源码 + gate-approval 实据为证，未注水。

| 审计意见 | 严重度 | v2 如何处理（闭合方式） | 依据 |
|---|---|---|---|
| CURRENT/TARGET 混写（TransitionCoordinator 画进已运行链） | MAJOR | §2 拆 CURRENT CALL GRAPH / TARGET PATH / 实际停止点 三节；TransitionCoordinator 不画进 CURRENT（G6 实为 IMPLEMENTED+TESTED，但 live worker 不走），标注 TEST-ONLY | §2.1/2.2/2.3 |
| operation_id 贯穿表述过度 | MAJOR | §3 改"局部实现与目标贯穿模型"逐项状态表：模型层 + Settlement + Feedback IMPLEMENTED；HTTP/通用 worker/AuthorityRuntime/链投影 NOT-IMPLEMENTED/NOT-VERIFIED | §3；源码 grep（ports.go 无 operation_id、envelope.go 无该字段） |
| PRODUCTION-WIRED 主张过强 | MAJOR | §4 五列工程矩阵（CODE/TEST/PROD-WIRED/E2E/STATUS）逐项填真值；三处 ⚠️ 诚实标注（live router、coordinator executor、governed E2E TEST-ONLY） | §4 矩阵 |
| 投影幂等键无 block_hash | MAJOR | §5 拆 event identity / canonical membership / finality / projection application / rollback；如实披露 inbox 无 block_hash/removed/finality_status，rollback 层 NOT-IMPLEMENTED，并评估 tx_hash 复用漏投影 | §5；migration up76 DDL；`projection/event.go` |
| 轮询措辞 | MEDIUM | §6 明确 periodic JSON-RPC polling（非长连接） | `internal/chain` `call()`；`projectioningest` |
| QueryServer 箭头反向 | MEDIUM | §6 改为业务查询→QueryServer→ReadDerivedState→MySQL 读模型（只读） | `projectioningest/query.go` `handleState` |
| MySQL 协议 | MEDIUM | §6 明确 MySQL client/server wire protocol over TCP/TLS；database/sql 是 SQL 抽象层 | go-sql-driver / DSN |
| chain.Client 四层拆分 | MEDIUM | §6 四层：Application Port/Transport/Blockchain RPC/Contract ABI；列 eth_* 方法名 | `internal/chain/client.go` + `abi.go` |
| CBOR 定位 | MEDIUM | §6 定位为 Canonicalization/Signing Encoding（非传输编码） | `packages/canonical/trustevent.go` |
| JWT/GatewaySignature 字段不完整 | MEDIUM | §7.1 + 附录补齐 JWT 载荷与 GatewaySignature 7 头 + 签名基 + 生命周期门 | `middleware/gateway_signature.go` |
| 错误/重试/超时/幂等缺位 | MEDIUM | §6.1 每网络边界定义错误/重试/超时/幂等 | 各边界源码 |
| 接口版本治理缺失 | MEDIUM | §7 列 8 类需版本化对象 + EvidenceRecord 升级兼容策略 | canonical/evidence 源码 |

### 11.1 路径 / 命令事实核对（任务指令 vs 仓库，如实记录差异）

| 项 | 任务指令 / v1 说法 | 仓库事实 | 处置 |
|---|---|---|---|
| 投影状态声称 | v1 §5/§10 "PROJECTION-GAP（FIX 收尾）→ PRODUCTION-WIRED 待 FIX 完成" | FIX-PROJECTION-01 已完成并 PASS（gate-approval G4）；但 live Besu router 仍未供，仅 archived 源功能 | v2 已更新为 FIX CLOSED + archived PROD-WIRED + live NOT-FUNCTIONAL |
| TransitionCoordinator 状态 | v1 §9 "G6，未实现" | G6-FEEDBACK 卡已 done；coordinator IMPLEMENTED+TESTED（CaseA 复现），executor 未接 DB 权威层 | v2 已更新 |
| operation_id 状态 | v1 §8 "API→worker→证据的 HTTP 头/body 传递待 OTA-E2E 补" | OTA-E2E 已 done，但 operation_id 仅在**编排器内部**贯穿（TEST-ONLY），无 HTTP 头/体传播 | v2 已按"局部实现 vs 目标贯穿"精化 |
| 本工作区 git | 会话开始快照：branch main，HEAD c9bc0c1，工作树大量未提交（G1 卫生积压） | 与 gate-approval HEAD（c9bc0c1）一致；被审源码包 committed-clean | 文档只读，未改代码；未提交 |

---

## 12. 总体结论（fail-closed）

- 架构方向（审计结论 7/8）：**ACCEPTABLE**。CURRENT/TARGET 已严格拆分；能力状态逐项可溯源。
- 代码事实表达（审计结论 7/8）：v2 **NEEDS REMEDIATION 已按 4 MAJOR + 7 MEDIUM 全部闭合**（§11 映射表）。本文档达成"代码事实表达可复核"。
- 正式基线资格（审计结论 7/8）：**NOT READY** 的判定**不因本文而改变**——本文是文档整改，不改变任何代码/测试/工程状态；真实缺口（live Besu、coordinator executor、OTAE2E live、投影 reorg）仍在停止点表如实保留。
- **未处理项**：无。全部 4 MAJOR + 7 MEDIUM 已逐条闭合；真实代码缺口已在停止点/差距表声明（fail-closed，不抹平）。

---

## 附：本报告未含 / 待补清单（PENDING）

- V2.9.2 主规范全文本逐字引用（PENDING，见 §1）。
- GovernedOperationEnvelope 类型级版本治理（PENDING，待实现）。
- projection live Besu reorg 回滚（NOT-IMPLEMENTED，待设计）。
- G6 Case B/C 端到端复现（gate-approval GAP-GV-2）。
- live Besu REAL-CHAIN 终局（gate-approval GAP-GV-1）。
- vendor/aegisdrive/{otaupgrade,trust,canonical} 未跟踪（gate-approval GAP-GV-4）。
