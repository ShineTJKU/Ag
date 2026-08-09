# AegisTrust V2.9.1+V2.9.2 全量真闭环验收 — 安全审计报告（closed-loop-audit）

> 日期   : 2026-08-08
> 任务卡 : kanban t_19fe132294234（audit-全量真闭环验收）
> 角色   : auditor（模块复核 = integrator 可独立复现）
> 分支   : main @ HEAD 229024d
> 看板   : aegistrust-v29
> 模式   : 只读核对 + 正式命令独立复现（go build/vet/静态检索；未启容器 / 未 git 写操作 / 未改任何代码）
> 交付物 : evidence\v29\v292-closedloop-audit\closed-loop-audit.md（本文件）+ 七件套
> 依据（唯一范围来源）: AegisTrust V2.9.1 权威文档（9991 行）§63/§67 + AegisTrust V2.9.2 修订版权威文档（10550 行，SHA a3ff4bc4…）§97/§98/§99/§100/§101 + V2.9.2 工作包拆解计划 + 既有 evidence/v29/*（G0..G5、final-acceptance、v292-* 全套审计报告）+ 上一轮 final-acceptance（PASS-with-limits，GAP-C MAJOR open）+ 代码事实

---

## 0. 核对起点声明

- 开工先读（最新 evidence / final_acceptance / 授权状态）：
  - `evidence\v29\final-acceptance.md`（G-Final，PASS-with-limits；**GAP-C(MAJOR)：chain-event→MySQL 投影 consumer 未交付，WP5 为内存投影**）
  - `evidence\v29\gate-approval.md`（G0..G5 全节）
  - `evidence\v29\v292-*.md` 六个审计报告：audit-wiring(PASS, GAP-1 移交OTA-E2E) / audit-projection(需复核, FIND-1) / audit-fix-projection(PASS, FIND-1 CLOSED) / audit-feedback(PASS, OBS-1 生产executor未接线DB=P0-4/P1-1) / audit-ota-e2e(需复核, GAP-1) / audit-ota-e2e-fix(PASS, GAP-1 CLOSED)
  - AUTH-PROTOCOL-01(final-report, FIND-SIG-01 MAJOR登记)；ENVELOPE-01(PROPOSED, NOT WIRED)
  - V2.9.2 工作包拆解计划（状态语义 §3：PRODUCTION-WIRED / NOT_USED(PRODUCTION)；"禁止把库级 PASS 写成生产可用"）
- 授权状态：本卡=auditor 全量真闭环验收（只读 + 正式命令复现），**NEXT DEVELOPMENT AUTHORIZATION=NONE**，无实现性编码授权，无启动/停止容器授权。任务 body 定义"真闭环 = 从业务入口(HTTP API/链事件)出发，每环真实可达终局(链上锚定+结算+状态反馈)并返回；不是每层有代码+测试"，且明令 `fail-closed：查不到真实接线 = NOT CLOSED`。
- 结论二元框架：fail-closed——只要有一个环节的"生产接线"查不到真实调用点，即记 NOT CLOSED / PARTIAL，不注水 PASS。

---

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支：main；HEAD：`229024db969a787e94204e302bc2936de2549c69`（`git rev-parse HEAD` 实得）。
- 提交链（自 G4 GAP-1 起，全部 `git log -1 --format=%P` 逐一核对孩子-父线性连续，无 merge）：
  `9369636 → 6ce7b96 → c174e81 → c0f6177 → a7aeda1 → d9743da → 32aa442 → d638ce2 → d592fd2 → adb5e44 → c9bc0c1 → 9bdd2b1 → 229024d`
  各步 parent 全命中；`git merge-base --is-ancestor 9369636 229024d` exit=0（G4 GAP-1 是 HEAD 祖先）。
- HEAD 提交性质：229024d = AUTH-PROTOCOL-01（认证契约+集成测试，+FIND-SIG-01 MAJOR 登记，不改生产 auth）；9bdd2b1 = ENVELOPE-01（设计契约，**PROPOSED, NOT WIRED**）。
- 工作区：`git status --porcelain` 行数 9625（审计前=审计后，未新增/未改动；既有 G1 卫生积压，非本卡引入）。被审包 `apps/cloud-workers-go/internal/{ota,deposition,authorityruntime,v2x,digitalkey,evidence,anchor,projection,projectioningest}` 与 `apps/cloud-api-go/internal/http/handlers` 相关路径无新增脏改动。
- **独立复现（正式命令，全部通过）**：cloud-workers-go `go build ./...` exit=0、`go build ./cmd/...` exit=0、`go vet ./internal/{deposition,ota,authorityruntime}/` exit=0；HEAD 已提交代码可编译、daemon 二进制可构建。

---

## 2. 证据文档清单（各角色置信度）

| 文档 | 角色 | 独立核对 |
|---|---|---|
| V2.9.2 权威文档（285,613 B / 10550 行）§97/§98/§99/§100/§101 | 唯一范围来源 | §97=9567、§98=9608、§98.1=9610、§99=9681、§100/§101 纵向核对 |
| V2.9.2 工作包拆解计划 | 范围拆解 | 状态语义 §3 逐条 |
| final-acceptance.md（G-Final） | 上轮验收 | 全读；GAP-C(MAJOR) 承接 |
| gate-approval.md（G0..G5） | Gate 产物 | 全读；G3/G5 相关节 |
| v292-* 六个审计报告 | 各 WP 独立审计 | 全读，缺口承接 |
| git 提交链 + 源码（apps/packages/cmd） | 事实源 | 行号级检索，见 §3 |
| production cmd/ 12 个 daemon main.go | 生产入口事实 | 全列并逐个检索闭环符号 |

---

## 3. 权威链每环接线核对（授权→执行→证据→锚定→结算→Transition→新状态）

任务要求对 OTA / 数字钥匙 / V2X 三条业务链 + 公共底座（证据锚定结算 / 投影 / 反馈）逐环列出"生产调用点(文件:行)"或明确停止点。以下每项均以**非测试、非 vendor** 代码检索为准（fail-closed：查不到生产调用点 = NOT CLOSED）。

### 3.1 公共底座 — 证据 → Merkle 批 → Besu 锚定（real 生产链路）

| 环 | 生产调用点(文件:行) | 真实/归档/库层 | 结论 |
|---|---|---|---|
| 证据入口 | `cmd/evidence-ingest-worker/main.go` → `internal/evidence/ingest_worker.go:ProcessMessage`（normalize→validated→dedup→INSERT 到 evidence_events, anchor_status=UPLOADED） | 真实（Redis Stream consumer 生产 daemon） | **CLOSED** |
| Merkle 批 | `cmd/evidence-worker/main.go` → `internal/evidence/worker.go:ClaimBatch`（RFC6962 Merkle, evidence_batches BATCHED） | 真实（daemon + FOR UPDATE SKIP LOCKED 事务） | **CLOSED** |
| 锚定 | `cmd/anchor-worker/main.go` → `internal/anchor/worker.go:submitBatch`（crash-safe anchor_requests → `chain.RecordBatch` → 回执 → ANCHORED, 用 `chain.NewClient(cfg.ChainRPCURL,...)`） | 真实（real chain.Client + GatewayEvidenceAnchorRegistry 合约；回执/区块/终局判定 fail-closed） | **CLOSED（链可达时）** |
| HTTP 锚定(发布物) | `cloud-api-go/internal/http/handlers/ota.go:258 AnchorRelease` → `h.ChainRegistry.ReleaseFirmware`（real Besu FirmwareReleaseRegistry）→ INSERT chain_anchors | 真实（HTTP 入口→链→DB） | **CLOSED** |

→ **证据→锚定公共链是真实生产闭环**（evidence-ingest → evidence → anchor 三 daemon + real chain.Client）。这回答了上轮 GAP-C 的"投影 consumer"一侧：证据入库经真实 daemon 消费。

### 3.2 业务执行 → 权威评估 → 证据（三业务 worker，real 生产消费）

| 业务 | 环 | 生产调用点(文件:行) | 真实/归档/库层 | 结论 |
|---|---|---|---|---|
| V2X | 评估 | `internal/v2x/worker.go:handleEvent→evaluateTrustInTx`，经 `v2xAuthority`(=authorityruntime.NewV2XAdapter(),:68)调用规范库 | 真实（Redis Stream 消费者 + MySQL 事务），去复刻已由 audit-WIRING PASS 复核 | **CLOSED（评估/证据侧）** |
| V2X | 证据 | `worker.go:insertEvidenceInTx`（evidence_events UPLOADED）→ 泵入 §3.1 锚定链 | 真实 | **CLOSED** |
| 数字钥匙 | 评估/证据 | `internal/digitalkey/worker.go:processReputationPenalty/processRevocation`，经 `dkAuthority`(NewTrustAdapter(),:58) + `insertEvidence`/`insertTrustEvent` | 真实 daemon（SQL 轮询），去复刻 audit-WIRING 复核 | **CLOSED（评估/证据/信任事件侧）** |
| OTA | 消费 | `internal/ota/worker.go:ProcessMessage→BuildResult→store.Save` | 真实（Redis Stream 消费者）**但见下方 GAP-A** | **PARTIAL（执行侧）** |

→ **三业务 worker 真实消费事件并产生证据/信任事件/状态更新**，这是生产存在的"执行→证据"半环。

### 3.3 结算 → Transition 反馈 → 新状态 → 返回（核心核查：真闭环的终局段）

| 环 | 生产调用点(文件:行) | 真实/归档/库层 | 结论 |
|---|---|---|---|
| 结算对象构造 | `internal/deposition/settle.go:95 ProduceSettledTrusted` / `:104`（Settlement） | **定义存在，无任何生产调用方**（全仓库非测试 0 命中，仅 settle.go 自身） | **NOT CLOSED（孤儿调用点）** |
| 结算(真实链核验) | `internal/deposition/settle.go:135 SettleTrusted` | 同上，0 生产调用方 | **NOT CLOSED** |
| OTA 闭环编排 | `internal/ota/e2e.go:126 NewE2EOrchestrator` / `:141 Run`（authorize→gate→evidence→anchor→settle→feedback→rebuildBundle） | **仅 `e2e_integration_test.go:198 TestOTAE2E` 调用**；12 个 cmd daemon 与 HTTP handler 均不引用 | **NOT CLOSED（仅测试驱动）** |
| OTA 实时门禁(§20) | `internal/ota/worker.go:187 RecheckOnAccept`（O13/O24 via otaupgrade） | 定义存在，**无生产调用方**（cloud-api-go 不调用；仅 worker_test.go） | **NOT CLOSED** |
| 结算→Transition | `internal/authorityruntime/feedback.go:82 RunSettlementFeedback`（TransitionAdapter→TransitionCoordinator） | 适配器实例化于 E2E 编排（e2e.go:232）；无独立生产 consumer | **NOT CLOSED** |
| TransitionCoordinator | 值 `evidencev29.NewTransitionCoordinator`（feedback.go:55） | 仅 E2E 编排路径可达；无生产 daemon 承载 | **NOT CLOSED** |
| 结算持久化 | `internal/ota/e2e_store.go:97 settlement_provenance_verification` / `:145 trust_events` | settlement_provenance_verification **仅 e2e_store.go（测试驱动 E2E）写**；production worker 不写 | **NOT CLOSED（结算账本无生产写）** |
| 新状态反馈落库 | OBS-1(先例): 生产 executor 未接线 DB 权威层，"apps 级 DB 持久化新 epoch 属后续 P0-4/P1-1" | 无生产代码把 SATISFIED/新 epoch 写进业务状态 | **NOT CLOSED** |
| operation_id 贯穿 | e2e.go 全程 / e2e_store.go:6 注释 | 仅 E2E 编排；生产 HTTP/worker 无 operation_id 生成并贯穿(授权→执行→结算→bundle)，deposition/settle.go:107 为硬编码 "deposition-"+id | **NOT CLOSED** |
| AuditBundle 从 operation_id 重建 | `e2e.go:530 rebuildBundle` | 仅 E2E/TestOTAE2E 步骤5 | **NOT CLOSED** |

→ **结算 + TransitionCoordinator 状态反馈 + operation_id 重建（真闭环的"结算+反馈→新状态"终局段）在产线没有任何生产调用点**。该段代码完整、有测试（§63.5 #112 出处强制、G6-FEEDBACK Case A、G7-E2E 三路径均真实可复现），但**全部由测试（TestOTAE2E）及既有审计复现驱动，未接入任何 cmd daemon 或 HTTP 入口**。

### 3.4 MySQL 投影（chain-event → read model）

| 环 | 生产调用点(文件:行) | 真实/归档/库层 | 结论 |
|---|---|---|---|
| 投影进线 | `cmd/projection-worker/main.go:67 NewProjector` + `internal/projectioningest/ingestor.go:163 Project` | 真实 daemon（FIX-PROJECTION-01，audit PASS FIND-1 CLOSED；real-DB + daemon once 实跑 verified） | **CLOSED** |
| 投影查询 | `internal/projectioningest/query.go:92 ReadDerivedState`（HTTP GET /projection/state） | 真实 | **CLOSED** |

→ **GAP-C（上轮 MAJOR）已由 FIX-PROJECTION-01 关闭**：MySQL 投影 consumer 是生产 daemon + HTTP 查询，非内存 Store。**但该投影输入源是"链事件"（finalized chain-event），其生产喂入依赖真实 Besu eth_getLogs router（部署方 stub，见 audit-fix-projection OBS-2）**，见 GAP-E。

---

## 4. 真闭环清单 / 假闭环清单 / 部分闭环清单（按严重度）

### 4.1 真闭环（从入口到终局真实接线、可独立复现）
| 链 | 入口→终局 | 证据 |
|---|---|---|
| 证据→Merkle→Besu 锚定 | 链事件/信令入口 → evidence-ingest → evidence(批) → anchor→链回执→ANCHORED | §3.1，real chain.Client，三 daemon |
| 发布物 HTTP→链锚定 | POST /ota/releases/{id}/anchor → ChainRegistry.ReleaseFirmware → chain_anchors | §3.1 |

### 4.2 部分闭环（执行→证据半环真实；结算→反馈→新状态终局段缺失）
| 链 | 已接 | 停止点（fail-closed 标 PARTIAL） |
|---|---|---|
| OTA | worker 消费→存结果（§3.2）；命令/证据侧经命令 worker 入锚定链 | **authorize/accept 阶段 RecheckOnAccept(§20) 无生产调用；Settlement→Transition→新状态→返回无生产入口** |
| 数字钥匙 | worker→权威评估→声誉/证据/信任事件→锚定链 | **无生产 Settlement/Transition 反馈**（撤销/审计只到证据+trust_event） |
| V2X | worker→权威评估→声誉/证据→锚定链 | **无生产 Settlement/Transition 反馈**（事件只到证据/信任） |

### 4.3 假闭环（声明为闭环但产线未接 / 无生产入口），按严重度
| # | 严重度 | 现象 | 证据 |
|---|---|---|---|
| GAP-A | BLOCKER | OTA 生产闭环（G7-E2E）编排器 `E2EOrchestrator` / `ProduceSettledTrusted` / `RecheckOnAccept` / `RunSettlementFeedback` / `TransitionCoordinator` 全部**仅测试驱动**，12 个 cmd daemon + HTTP handler 0 引用 | §3.3；全仓库非测试非 vendor 检索 0 生产调用方 |
| GAP-B | BLOCKER | 结算账本 `settlement_provenance_verification` 无生产写路径（仅测试 e2e_store.go）；Settlement 对象仅测试编排构造 | §3.3；非测试 INSERT 检索仅有 e2e_store.go |
| GAP-C | BLOCKER | operation_id 贯穿（API→worker→Evidence→Settlement→AuditBundle 重建）只存在于测试驱动 E2E；生产 HTTP/worker 无 operation_id 生成与贯穿；deposition/settle.go:107 硬编码前缀 | §3.3 |
| GAP-D | MAJOR | **AUTH-PROTOCOL-01 FIND-SIG-01**（high-S 签名经 ecdsa.VerifyASN1 被接受，low-S 未强制）——登记且实证，未修（未授权） | AUTH-PROTOCOL final-report §四 |
| GAP-E | MAJOR | 投影/锚定输入依赖 live Besu eth_getLogs+QBFT 终局路由为**部署方 stub**（本环境无 live Besu，归档 fixture 验证）；链终局证据为归档非实链 | audit-fix-projection OBS-2；audit-ota-e2e "live Besu BLOCKED" |
| GAP-F | MAJOR | ENVELOPE-01 跨服务信封契约为 **PROPOSED, NOT WIRED**（设计文档，无生产接线） | commit 9bdd2b1 |
| GAP-G | MINOR | vendor 依赖包（otaupgrade/trust/canonical）未 git 跟踪 → fresh checkout 构建不可复现（仓库可复现性债） | audit-ota-e2e-fix §3.7 GAP-FIX-2 |

---

## 5. 对"业务闭环"五个维度的裁决（任务维度1-5）

1. **三业务端到端闭环**：NOT CLOSED。每业务有真实 worker 消费+证据+锚定，但**结算+Transition 状态反馈段无生产入口**；真闭环定义要求"每环真实可达终局（链上锚定+结算+状态反馈）并返回"，结算与反馈未达终局即停。
2. **权威链每环接线**：授权/执行/证据为真（§3.1/§3.2）；锚定真（evidence-anchor, release-anchor）；**结算→Transition→新状态→返回 = 无生产调用点**（§3.3），明确停止点 = e2e.go/TestOTAE2E 测试入口。
3. **MySQL 投影 consumer**：**CLOSED**（GAP-C 已关闭，production daemon + HTTP query，real-DB DELETE→replay→reconstruct 可复现）；但依赖 stub 链事件路由（GAP-E）。
4. **operation_id 贯穿**：NOT CLOSED（仅测试 E2E；生产无贯穿，GAP-C）。
5. **停止点清单**：OTA/digitalkey/V2X 三条业务链全部停于"结算/反馈"前；evidence-anchor 链与 release-anchor 链停于"链上 ANCHORED"（链路本身闭环但无 Settlement→业务状态反馈）。

---

## 6. 迁移链记录完整性

- HEAD 迁移链 (`apps/cloud-api-go/internal/infrastructure/migrations/migrations.go`)：1..59 ∪ 64..76（up76 = projection），预留槽 60-62 未占用、63 未复用；up60-62 为 ISE-R RM2 worktree 预留，本线未篡改。此前各 WP 审计均已核查（up73/74/75/76 real-DB 全链 PASS；本卡据此记录，未重跑迁移以免扰动）。
- V2.9.2 各 WP 提交均无新增迁移号（e2e 复用 up14/15/42/75，projection 复用 up76；ad a1/ota 无迁移），不占预留位 → **合规**。

---

## 7. 缺口列表（GAP-N 汇总）

| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| GAP-A | BLOCKER | OTA 生产闭环编排器/结算/Transition 仅测试驱动（E2EOrchestrator/ProduceSettledTrusted/RecheckOnAccept/RunSettlementFeedback/TransitionCoordinator 0 生产调用点） | "OTA 真闭环"无法从任一生产入口触发；§100.1 首攻闭环未上线 | 建设结算/反馈 daemon 或把闭环编排接入 cloud-api authorize/accept 生产路径，并接线真实 executor + DB 权威层（P0-4/P1-1 落地）+ 接回 RecheckOnAccept |
| GAP-B | BLOCKER | 结算账本 settlement_provenance_verification 无生产写 | 结算裁决不可在产线落库，跨主体审计无真实结算取证源 | 生产结算路径写该账本（沿用 e2e_store.go 逻辑接生产） |
| GAP-C | BLOCKER | operation_id 贯穿仅测试驱动 | 授权→执行→证据→结算→审计导出无法按 operation_id 对账；违反 V2.9.2 §97 | 生产 HTTP/worker 生成并贯穿 operation_id，bundle 重建接 HTTP 查询出口 |
| GAP-D | MAJOR | FIND-SIG-01 high-S ECDSA 被接受 | 签名平面受 malleability 影响 | 授权修复：low-S 强制 + 回归测试 |
| GAP-E | MAJOR | 投影/锚定依赖 stub 链事件路由；无 live Besu 终局实证 | 链事件→投影→查询的生产端到端仅归档/模拟验证 | 部署 real Besu eth_getLogs router + live 终局验证 |
| GAP-F | MAJOR | ENVELOPE-01 NOT WIRED | 跨服务操作契约无生产接线 | 依设计落地接线后复核 |
| GAP-G | MINOR | vendor 未跟踪 | fresh checkout 构建不可复现 | G1 卫生/上游补跟踪 vendor 包 |
| GAP-H | INFO | 工作树 9625 条既有未提交变更（G1 卫生积压） | 仓库卫生 G1 未过 | 既有项，非本卡引入 |

---

## 8. 结论（二元）

**需人工复核（fail-closed：全量真闭环 = NO）**

判定依据：
1. **真闭环定义（任务 body）**：从业务入口出发、每环真实可达"链上锚定+结算+状态反馈"并返回。现有产线：**证据→锚定链真实闭环**（evidence-ingest/evidence/anchor 三 daemon + real chain.Client，§3.1），**发布物 HTTP→链锚定真实闭环**（§3.1），**业务 worker→权威评估→证据/信任事件真实存在**（§3.2）。但**每条业务链的"结算→TransitionCoordinator→新状态→返回"终局段没有任何生产调用点**（§3.3，全仓库非测试 0 命中）。
2. **不是"每层有代码+测试"即可**：本系统恰好处于——**每环代码+测试齐备**（§63.5 出处强制 PASS、G6-FEEDBACK Case A PASS、G7-E2E 三路径 PASS 均真实可复现），但**"结算+反馈"这段未接入任一 cmd daemon 或 HTTP 入口**。这正是任务要抓的"假闭环"形态。按任务明令 fail-closed 与 V2.9.2 计划状态语义"禁止把库级 PASS 写成生产可用 / NOT_USED(PRODUCTION)"，**不注水 PASS**。
3. 叠加产线真实缺陷/缺口：FIND-SIG-01(high-S) MAJOR 未修、live Besu 终局仅归档（stub 路由）、ENVELOPE-01 明确 NOT WIRED。
4. **已经是真闭环的部分**（证据锚定链、HTTP 发布物锚定、投影 consumer GAP-C 关闭）**如实记为真**；不能因整体未闭环而否定这些真实接线。

**因此**：AegisTrust V2.9.1+V2.9.2 **不满足"全量真闭环"**。真闭环 = 部分（证据锚定链/发布物锚定/投影/权威评估到达证据段）；业务结算→状态反馈终局段 = NOT CLOSED；另有 FIND-SIG-01 与 live Besu/bin-wiring 缺口。任何把"OTA/digitalkey/V2X 业务闭环已上线并产生结算反馈"当作已完成证据的声明，**禁止在未接线前显示为 PASS**。

---

## 9. 审计不变性声明

- 本审计全程**只读 + 正式命令复现**（git rev-parse/log/show/status/merge-base、go build ./.../cmd/...、go vet、Select-String/全仓静态检索）；唯一新增落盘 = 本 evidence\v29\v292-closedloop-audit\ 七件套（任务卡明示交付物）。
- **未修改任何源码/迁移/配置/测试/合约/数据库对象定义；未执行任何 git 写操作（无 add/commit/push/reset/checkout/stash/clean）。**
- **未启动/停止任何容器**；未连接 MySQL/Besu（本卡为静态接线审计 + HEAD 已提交代码编译/vet 复现，未跑行为测试——行为真实性由既有各 WP 审计已独立复现并承接，本卡聚焦"生产接线存在性"）。
- 未创建 hermes-verify-* 或任何临时验证脚本；现场命令均为正式 go/git/Select-String。
- 工作区相对审计起点无新增脏改动（9625 行既有未提交为仓库 G1 卫生积压，非本卡引入）。
- 本报告所有"文件:行"均来自本卡现场直接读取/检索（非转引），可由独立审计员复现。

— auditor, 2026-08-08
