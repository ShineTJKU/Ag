# 19 — OWNER DECISION CARDS（Owner 决策卡，每冲突一张）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
GENERATED    = 2026-08-15
STATUS       = OWNER ADJUDICATION COMPLETE（19/19 拍板，PENDING=0，2026-08-15）
```

> 本文件把 `15_GOVERNANCE_CONFLICT_REGISTER.md` 的 19 项冲突转成逐张决策卡。每张卡只陈述事实与选项，
> **不替 owner 拍板**。owner 逐条填写 `OWNER DECISION = ...` 后，才进入生成
> `AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 — BINDING` 阶段。代码修复一律冻结到总表之后。

## 0. Owner 预声明：12 条总治理表铁律（本文件与未来总表的强制前置）

```text
1.  ONE FACT → ONE AUTHORITY
2.  ONE AUTHORITATIVE OBJECT → ONE CANONICAL SEMANTIC WRITER
3.  ONE LIFECYCLE → ONE TRANSITION OWNER
4.  UNKNOWN MUST NOT BE SYNTHESIZED INTO SUCCESS
5.  HTTP 200 != BUSINESS SUCCESS
6.  TX HASH != ANCHORED
7.  CODE EXISTS != DEPLOYED != VERIFIED
8.  FRONTEND / CPDL MUST NOT REDEFINE BACKEND AUTHORITY
9.  UPSTREAM-OWNED FACT MUST NOT BE REDEFINED DOWNSTREAM
10. SAME ID + DIFFERENT CONTENT = GOVERNANCE CONFLICT
11. CHANGE OF FROZEN SEMANTICS REQUIRES CR/ADR
12. HISTORICAL EVIDENCE MUST NOT BE REWRITTEN TO LOOK CANONICAL
```

## 1. 固定优先级映射（register → owner 清单）

| 优先级 | owner 清单项 | 冲突卡 |
|---|---|---|
| P0-A | 1 CR/ADR 受控跟踪 | CARD 09（已基本解决：基线提交 fdf9dc3a） |
| P0-A | 2 migration provenance 矛盾 | CARD 07（证据已仲裁：60-63/103-108 = EVIDENCE_CONFLICT） |
| P0-B | 3 ANCHORED authority/finality | CARD 01 |
| P0-B | 4 Evidence canonical writer | CARD 02 |
| P0-B | 5 fake truth / hardcoded status | CARD 05、06、12、18 |
| P0-C | 6 vehicles.status writers | CARD 03（含 #7 gateway binding 写者，同决策族） |
| P0-C | 8 OTA campaign writers/state machine | CARD 04 |
| P0-C | 9 DK state/writer conflicts | CARD 12（+03 矩阵 DK 行） |
| P1 | 10 failure semantics | CARD 15、17 |
| P1 | 11 RBAC ownership | CARD 10、11 |
| P1 | 12 runtime/deployment ownership | CARD 08、14、19 |
| P1 | 13 no-writer/dead-state objects | CARD 13 |
| P2 | 14 documentation/registry drift | CARD 16 |

## 2. 前置状态（owner 三个治理前置问题的当前事实）

```text
P0-A-1 CR/ADR 受控跟踪 = DONE（治理基线提交 fdf9dc3a：CR-009..015 + FE-TRUTH + 提案 + ADR-013 + 注册表 README 全部入受控；
         未改技术内容、未 RATIFY；CR-009=AUTHORIZED、CR-010..015=SUBMITTED/NOT_RATIFIED、ADR-013=PROPOSED）
P0-A-2 migration 证据仲裁 = DONE（10B_MIGRATION_EVIDENCE_ARBITRATION.md + 10 号矩阵更新：
         MIGRATION 60-63 = EVIDENCE_CONFLICT；MIGRATION 103-108 = EVIDENCE_CONFLICT / CANONICAL_NOT_FROZEN；
         不选版本、不重编号、不宣布已解决）
P0-B   load-bearing 证据重核 = DONE（CURRENT FACT A/B 均已更新为 HEAD 67e8ef23 核验行号；ARCHIVED 引用已逐冲突标注）
```

## 3. Load-bearing 重核摘要（ARCHIVED-20260815 → HEAD 67e8ef23）

| 冲突 | 关键主张 | HEAD 重核结果 |
|---|---|---|
| 01 | 零地址锚定 / 无合约守卫 | CONFIRMED（system.go:519 `var toAddr [20]byte` 未赋值；anchor 包无 GetCode/eth_getCode 调用） |
| 02 | 三写者 | CONFIRMED+（01 矩阵：evidence_events ≥8 写路径；evidencesvc/service.go:562-563 读 up45 已删列） |
| 03 | 强制 ACTIVE | CONFIRMED（vehicle.go:596） |
| 04 | OTA 双状态机 | CONFIRMED（ota_extra.go:725/759/783 vs otainstalltaskssvc:598-620/716） |
| 05 | AUTHORITATIVE 误标 | CONFIRMED（console.go:151-161：有行即标 AUTHORITATIVE/CURRENT，不重验） |
| 06 | 硬编码 chain 字段 | CONFIRMED（vehicle.go:917 chain_confirmed:true；:924 now+30d；chain.go:21-23/113-118；healthmatrixsvc/service.go:267） |
| 08 | settlement 无部署 | PARTIAL（compose 定义存在：infra/docker/docker-compose.aegisdrive-final.yml:282；部署状态 HEAD 未复测） |
| 10/11 | RBAC/AUTH 缺口 | CONFIRMED（router.go:77-81 三 OTA 路由在签名中间件外；:106 /auth/users Auth-only） |
| 13 | trust_events 时间线 | CONFIRMED（cloud-api-go 无任何 INSERT/UPDATE trust_events） |
| 14 | keri_control_outbox 无仓库代码 | CONFIRMED（apps 全仓零引用） |
| 15 | 200-with-failure | CONFIRMED（digitalkeyopssvc:376 `n, _ := res.RowsAffected()`；v2xopssvc:157/243 `_, _ = s.writeEvidence`） |
| 17 | 执行面 SIMULATED | CONFIRMED（gateway-go execution/executors.go:14-96 全部 SIMULATED） |
| 16 | API 注册表过时 | PARTIAL（注册表 v1.0/2026-06-27；162 vs 124 路由差未逐条重数） |
| 07/19 | migration / 双 states.go | CONFIRMED（10B 仲裁；两文件逐字重复） |

---

# CARD 01 — CONFLICT-01：Evidence ANCHORED authority/finality
```text
PRIORITY = P0-B #3

CONFLICT ID: CONFLICT-01
OBJECT: Evidence ANCHORED（evidence_batches.status / evidence_events.anchor_status / evidence_anchors）

CURRENT FACT A: 契约定义 ANCHORED = 链上最终锚定（runtime_status_contract.md §3.4/:159-195 需 receipt 0x1 + tx_hash + block_number；evidence_integrity_contract §5.1 anchor worker 拥有 submitBatch）
CURRENT FACT B: 实现无合约代码守卫即可提升 ANCHORED（HEAD 核验：apps/cloud-workers-go/internal/anchor 无 GetCode/eth_getCode/HasCode）；handler 恢复路径直写 ANCHORED/FAILED（evidence_extra.go:562-594）；单锚定零地址（system.go:519）

CURRENT AUTHORITY: evidence_integrity_contract + runtime_status_contract（BINDING；CR-010 拟修订 T1）
CURRENT WRITER(S): anchor worker（意图 canonical）；handler evidence_extra.go（bypass）；ingest/batch（EV-03）
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 实现把 "receipt 0x1 + block>0" 当作 ANCHORED；未验证目标合约存在（eth_getCode=0x 仍可 ANCHORED）；handler 恢复路径绕过 canonical worker
SECURITY IMPACT: 审计链零链上证明；锚定可伪造（铁律 #6 TX HASH != ANCHORED 被违反）
RUNTIME IMPACT: 伪 ANCHORED 记录；读取面假绿

EXISTING CONTRACT: evidence_integrity_contract.md §5.1；runtime_status_contract.md §3.4/§8
EXISTING CR / ADR: CR-010（T1，SUBMITTED/NOT_RATIFIED）；CR-009（AUTHORIZED）

DECISION OPTIONS:
A. 冻结 T1 定义 + 强制 code-existence guard（eth_getCode != 0x 才可 ANCHORED）+ 移除 handler 直写（fail-closed）
B. 弱化语义：ANCHORED 定义为 "已提交链上"（不推荐：违反铁律 #6）
C. 双状态分离：TX_SUBMITTED（tx 已发）与 ANCHORED（code+receipt 验证通过）

RECOMMENDED OPTION: A
RATIONALE: 唯一满足铁律 #1/#6/#11 的选项；与 CR-010 T1 目标一致；最少语义漂移；B 直接违反预声明铁律

WHAT BECOMES FROZEN: ANCHORED 精确定义；唯一提升路径 = anchor worker；禁止 handler/DB/前端自行 ANCHORED

AFTER FREEZE:
WHO MAY WRITE: anchor worker（唯一）
WHO MAY DERIVE: 读取面（展示派生状态）
WHO MAY DISPLAY: 审计/console/CPDL（标注来源）
WHO MUST NOT INFER: handler、worker、DB default、test fixture、前端/CPDL（不得自判 ANCHORED）

CHANGE CONTROL: CR_REQUIRED（T1 冻结）；MIGRATION_GOVERNANCE（若加约束列）
CODE CHANGE REQUIRED: YES（guard + 移除 bypass）
MIGRATION REQUIRED: 可能
RUNTIME REVALIDATION REQUIRED: YES（REAL_BESU 重验）

OWNER DECISION = A+ — A_WITH_FINALITY_PROOF_CONSTRAINTS
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-01 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 02 — CONFLICT-02：Evidence canonical writer
```text
PRIORITY = P0-B #4

CONFLICT ID: CONFLICT-02
OBJECT: evidence_events（写入权威）

CURRENT FACT A: evidence_integrity_contract 隐含单写口；CR-011 T2 拟 "EvidenceWriter 单写口"
CURRENT FACT B: HEAD 核验 ≥8 写路径（PostEvent、ingest raw、batch/anchor、声誉 raw INSERT、handler 恢复等；01 矩阵 F 域）；声誉路径空 payload_hash（v2xopssvc writeEvidence 直插）；evidencesvc/service.go:562-563 读 up45 已删列（batch_root/is_legacy_merkle）——迁移冲突

CURRENT AUTHORITY: evidence_integrity_contract（BINDING）
CURRENT WRITER(S): ≥8 写路径（MULTI_WRITER_CONFLICT）
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 多写者各自计算哈希链基线（uuid/global-seq vs 发送者 seq）；完整性弱于文档
SECURITY IMPACT: 证据链连续性依赖发送者诚实性；哈希链基线不一
RUNTIME IMPACT: EV-03 三写者 + 声誉空哈希行不可 merkle

EXISTING CONTRACT: evidence_integrity_contract（CR-011 拟修订 T2）
EXISTING CR / ADR: CR-011（SUBMITTED/NOT_RATIFIED）；CR-009

DECISION OPTIONS:
A. 冻结 T2：唯一写口 EvidenceWriter.PostEvent；其余写路径迁移或 fail-closed；空 payload_hash 禁止写入
B. 维持多写者但统一哈希链计算函数（次优：写者仍多）
C. 只读治理：承认现状并登记（不推荐：铁律 #2）

RECOMMENDED OPTION: A
RATIONALE: 铁律 #2（ONE OBJECT → ONE CANONICAL WRITER）；修复 evidencesvc 读已删列属 DIRECT_BUGFIX 子项

WHAT BECOMES FROZEN: evidence_events 唯一写者；哈希链基线公式；禁止 raw INSERT

AFTER FREEZE:
WHO MAY WRITE: EvidenceWriter.PostEvent（唯一）
WHO MAY DERIVE: 读取/审计派生
WHO MAY DISPLAY: 审计/console
WHO MUST NOT INFER: 声誉服务、ingest worker、前端（不得绕过 PostEvent）

CHANGE CONTROL: CR_REQUIRED（T2）；DIRECT_BUGFIX（evidencesvc 读已删列）
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 是（列/约束）
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A+ — A_WITH_CR011_FROZEN_CONSTRAINTS
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-02 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 03 — CONFLICT-03：vehicles.status 写者与语义
```text
PRIORITY = P0-C #6（关联 #7 gateway binding 写者，同决策族）

CONFLICT ID: CONFLICT-03
OBJECT: vehicles.status + vehicle_gateway_bindings.status

CURRENT FACT A: runtime_status_contract §9：vehicle 镜像 binding runtime 状态；binding 经链上 receipt 才 ACTIVE（ANCHORED waypoint）
CURRENT FACT B: HEAD 核验 5 条 vehicles 写路径（RegisterVehicle vehicle.go:68-71、RegisterEntity governance.go:177-180、EnrollGateway :596 强制 ACTIVE、outbox 回写 :602-607、RevokeEntity :352-354）；binding 6 条写路径（EnrollGateway :498/552-575、RegisterEntity :186-189、outbox :578-623、RevokeEntity :363-365、RevokeAuthorization :473-477、outbox SubjectRevocation :669-673）；binding 跳过 ANCHORED waypoint（outbox.go:579-583）；DDL DEFAULT 'ACTIVE'（migrations.go:1519）

CURRENT AUTHORITY: runtime_status_contract §9（BINDING）
CURRENT WRITER(S): 见 FACT B（MULTI_WRITER_CONFLICT）
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 绑定 PENDING_RECEIPT 时车辆已 ACTIVE；绑定 ANCHORED 阶段被跳过；DDL 默认值制造潜在假 ACTIVE
SECURITY IMPACT: 未确认/链不可用时车辆呈现 ACTIVE（身份/状态误导）
RUNTIME IMPACT: fleet/console/CPDL 三处消费同一 status，语义互相矛盾

EXISTING CONTRACT: runtime_status_contract.md §9.1/§9.2
EXISTING CR / ADR: CR-013（T4，SUBMITTED/NOT_RATIFIED）

DECISION OPTIONS:
A. 冻结 T4：vehicle 状态机与 binding 状态机分离；ACTIVE 仅由 receipt 驱动；DDL default 改 WAITING_GATEWAY；统一 transition owner
B. 保留镜像语义但强制 ANCHORED waypoint（次优）
C. 现状登记（不推荐）

RECOMMENDED OPTION: A
RATIONALE: 铁律 #1/#2/#3；与 CR-013 T4 目标一致；消除 ACTIVE 双义

WHAT BECOMES FROZEN: vehicles.status 语义 + 唯一写者；binding ACTIVE 前提（ANCHORED）

AFTER FREEZE:
WHO MAY WRITE: 单一 lifecycle 服务（T4 裁定后命名）
WHO MAY DERIVE: fleet/console 派生展示
WHO MAY DISPLAY: fleet/console/CPDL
WHO MUST NOT INFER: 任何 handler/DB default（禁止未 receipt 置 ACTIVE）

CHANGE CONTROL: CR_REQUIRED；MIGRATION_GOVERNANCE（DDL default）
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 是（default + 约束）
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A* — A_WITH_SEPARATED_LIFECYCLES
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-03 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 04 — CONFLICT-04：OTA campaign 状态机
```text
PRIORITY = P0-C #8

CONFLICT ID: CONFLICT-04
OBJECT: ota_campaigns.status

CURRENT FACT A: 无任何 docs/protocols 或 ratified CR 定义 ota_campaigns.status
CURRENT FACT B: HEAD 核验 ≥3 套词汇：statemachine DomainOTACampaign DRAFT/PUBLISHED/STARTED/.../ARCHIVED（statemachine.go:69-77，零生产调用）；handler 写 STARTED/STARTED_WITH_ERRORS/PAUSED/REVOKED（ota_extra.go:725/759/783）；otainstalltaskssvc 写 RUNNING/PAUSED/REVOKED/CLOSED（:598-620/716）；packages/otaupgrade PROPOSED/APPROVED/ACTIVE/...（types.go:40-46）；keygrantsvc 白名单 IN(CREATED,STARTED,PAUSED)（:355）→ RUNNING 活动无法 key-grant（403）

CURRENT AUTHORITY: 无（PROTOCOL_MISSING）
CURRENT WRITER(S): 双 handler + service（MULTI_WRITER_CONFLICT）
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 双词汇互斥；活动经 /actions START 后永远无法授权安装
SECURITY IMPACT: 授权阻断（非安全泄露，但能力失效）
RUNTIME IMPACT: 403；状态展示矛盾

EXISTING CONTRACT: 无（ota_install_response_contract 仅覆盖 install response）
EXISTING CR / ADR: CR-014（T5，SUBMITTED/NOT_RATIFIED）

DECISION OPTIONS:
A. 冻结 T5：单一 campaign 状态机 + 单一 transition writer；/start 与 /actions START 合并
B. 仅统一词汇表（保留双写者，不推荐：铁律 #3）
C. 现状登记

RECOMMENDED OPTION: A
RATIONALE: 铁律 #2/#3；与 CR-014 T5 目标一致

WHAT BECOMES FROZEN: campaign 状态枚举 + 唯一 transition writer + key-grant 前置态

AFTER FREEZE:
WHO MAY WRITE: T5 裁定的单一服务
WHO MAY DERIVE: console 展示
WHO MAY DISPLAY: console/CPDL
WHO MUST NOT INFER: 双 handler、keygrantsvc（按冻结枚举执行）

CHANGE CONTROL: CR_REQUIRED；MIGRATION_GOVERNANCE（CHECK 约束）
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 是（加 CHECK）
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A+ — A_WITH_CANONICAL_CAMPAIGN_ENUM
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-04 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 05 — CONFLICT-05：Effective Authority / control_states 投影
```text
PRIORITY = P0-B #5

CONFLICT ID: CONFLICT-05
OBJECT: control_states（身份投影 authority 标注）

CURRENT FACT A: KERI 上游（UPSTREAM_OWNED）；CR-009 §1.2 明确后端不得重定义；后端只消费 verifier canonical output
CURRENT FACT B: HEAD 核验 console.go:151-161：查到 control_states 行即标 authority=AUTHORITATIVE/freshness=CURRENT，不做 verifier 重验；control_states 含测试残留（ELEGACY 合成行，VEH-F10/FS-10）；ADR-012:45-49（PROPOSED）拟将其降级为派生缓存

CURRENT AUTHORITY: KERI WORKLINE（上游）；投影语义无冻结
CURRENT WRITER(S): VerifiedControlStateSink（controlstate/sql_store.go:126-164/179-239）+ 测试残留
CURRENT OWNER: KERI WORKLINE（上游）；投影 owner UNKNOWN

WHY CONFLICTS: 合成/残留行可被投影为 AUTHORITATIVE；后端投影未验证上游
SECURITY IMPACT: 身份伪造风险（colliding vehicle_id 可呈现为权威身份）
RUNTIME IMPACT: console identity 块误导

EXISTING CONTRACT: ADR-012（PROPOSED）；CR-009 §1.2（out of scope 边界）
EXISTING CR / ADR: ADR-012（NOT_RATIFIED）；CR-008（AUTHORIZED）

DECISION OPTIONS:
A. 冻结投影边界：仅上游 canonical output 可标 AUTHORITATIVE；读取时校验（verifier 重验或 fail-closed UNKNOWN）；清理合成行
B. 按 ADR-012 降级 control_states 为派生缓存并标注 provenance（不标 AUTHORITATIVE）
C. 现状登记（不推荐）

RECOMMENDED OPTION: A + B 组合（投影不得标 AUTHORITATIVE；上游行另以 verifier 校验）
RATIONALE: 铁律 #4/#9；与 ADR-012 方向一致；KERI 侧只做 UPSTREAM_COORDINATION

WHAT BECOMES FROZEN: 投影 authority 标注规则；读取校验义务

AFTER FREEZE:
WHO MAY WRITE: 上游/控制面 sink（唯一）
WHO MAY DERIVE: 投影（标注 DERIVED，不标 AUTHORITATIVE）
WHO MAY DISPLAY: console（显示来源）
WHO MUST NOT INFER: 后端投影、前端/CPDL（不得自判权威）

CHANGE CONTROL: UPSTREAM_COORDINATION + CR_REQUIRED
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 可能（清理残留）
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A+B — A_PLUS_B_DERIVED_CONTROL_CACHE
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-05 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 06 — CONFLICT-06：chain_confirmed / chain_connected 假真值
```text
PRIORITY = P0-B #5

CONFLICT ID: CONFLICT-06
OBJECT: chain_confirmed / chain_connected / peer-N / deployed_at（API 真值字段）

CURRENT FACT A: （应来自链上事实）无协议定义
CURRENT FACT B: HEAD 核验：vehicle.go:917 chain_confirmed:true 硬编码；:924 valid_until 假 now+30d；chain.go:21-23 deployed_at/version/chain_id 硬编码；chain.go:113-118 peer-N 编造 + GetPeerCount 错误仍 connected:true；healthmatrixsvc/service.go:267 ChainConnected=AnchoredEvents>0 代理；evidence_extra.go:63 chain_connected:true

CURRENT AUTHORITY: 无（PROTOCOL_MISSING；CR-012 T3 拟新建）
CURRENT WRITER(S): 各 handler 硬编码（无写者，纯造假）
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 安全/状态字段编造；铁律 #4 违反
SECURITY IMPACT: 误导安全判断（网关被告知链上已确认）
RUNTIME IMPACT: 仪表盘假绿

EXISTING CONTRACT: 无
EXISTING CR / ADR: CR-012（T3，SUBMITTED/NOT_RATIFIED）

DECISION OPTIONS:
A. 冻结 T3 真值语义：无证据即 UNKNOWN/UNAVAILABLE；移除全部硬编码；链字段必须来自 RPC 探测
B. 保留代理口径并标注 DERIVED（healthmatrix 可保留但必须标 DERIVED）
C. 现状登记（不推荐）

RECOMMENDED OPTION: A（B 仅限 healthmatrix 派生展示）
RATIONALE: 铁律 #4/#5；与 CR-012 T3 目标一致

WHAT BECOMES FROZEN: 每个字段的 SOURCE 类型（AUTHORITATIVE/DERIVED/CONFIGURED/UNKNOWN）+ 禁止硬编码

AFTER FREEZE:
WHO MAY WRITE: 探测/读取服务（唯一）
WHO MAY DERIVE: healthmatrix（标注 DERIVED）
WHO MAY DISPLAY: 全部（带来源标注）
WHO MUST NOT INFER: handler、前端（不得自造 true）

CHANGE CONTROL: CR_REQUIRED
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 否
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A — A_WITH_DERIVED_HEALTH_EXCEPTION
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-06 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 07 — CONFLICT-07：migration provenance 矛盾
```text
PRIORITY = P0-A #2（证据已仲裁，本卡只裁定后续政策）

CONFLICT ID: CONFLICT-07
OBJECT: migration 60-63 / 103-108（+109）

CURRENT FACT A: 源码注释声明 up60-62 为治理预留空档（migrations.go:2277/2304/2385/2457/2561/2651/2784/2845/4471）；任何 ref 无 up60-63 文件
CURRENT FACT B: 103-108 为 KERI workline 变体（kb01=103/104@9dfbb708、kb05=105/106@a1e78be1、kb06=107@e9d83cbd、kb08=108@1badb24c、Wave-A=109@feefc45f）；gc-04 分支 up100-104 同号异内容；当前分支止于 102；live DB max=104 为 ARCHIVED 时点事实（HEAD 未复测）

CURRENT AUTHORITY: 无单一权威（并行分支各自登记）
CURRENT WRITER(S): 多分支并行（MULTI_AUTHORITY + CONTENT_CONFLICT）
CURRENT OWNER: UNKNOWN（KERI 侧 = KERI WORKLINE）

WHY CONFLICTS: 同一版本号不同内容；预留槽位被绕过风险；铁律 #10
SECURITY IMPACT: schema 来源不可复现
RUNTIME IMPACT: 未来迁移冲突

EXISTING CONTRACT: 无（migrations.go 注释为事实性 policy 雏形）
EXISTING CR / ADR: 无（需 MIGRATION_GOVERNANCE 新政）

DECISION OPTIONS:
A. 采纳仲裁登记（60-63=EVIDENCE_CONFLICT；103-108=EVIDENCE_CONFLICT/CANONICAL_NOT_FROZEN）+ 建立单一版本 registry + per-version checksum/commit 登记 + 冻结预留槽位规则
B. 指定某一分支为 canonical 并合并 103-108（本轮禁止：owner 明确不选版本）
C. 现状登记

RECOMMENDED OPTION: A
RATIONALE: 铁律 #10/#11；owner 指示不选版本不重编号

WHAT BECOMES FROZEN: 版本分配政策（单一 registry、预留槽位不可占用、同号异内容 = 冲突）

AFTER FREEZE:
WHO MAY WRITE: 唯一 registry 分配的 owner
WHO MAY DERIVE: 校验工具
WHO MAY DISPLAY: 迁移清单
WHO MUST NOT INFER: 并行分支（禁止自行取号）

CHANGE CONTROL: MIGRATION_GOVERNANCE
CODE CHANGE REQUIRED: 否（政策）
MIGRATION REQUIRED: 是（登记/对齐，由 owner 后续指令）
RUNTIME REVALIDATION REQUIRED: 是（live DB 复测）

OWNER DECISION = A+ — A_WITH_GLOBAL_MIGRATION_REGISTRY
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-07 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 08 — CONFLICT-08：Settlement 终态与部署
```text
PRIORITY = P1 #12

CONFLICT ID: CONFLICT-08
OBJECT: settlement_record / settlement_outbox / operations 终态（SETTLED/COMPLETED）

CURRENT FACT A: settlement 流水线 = settlement worker（settlement/worker.go processMessage :162-234）+ up79 触发器（SETTLED 需 batch ANCHORED）+ up78 词汇（PENDING/PROCESSING/SETTLED/BLOCKED）
CURRENT FACT B: HEAD 核验 compose 定义存在（infra/docker/docker-compose.aegisdrive-final.yml:282 cloud-settlement-feedback-worker）；ARCHIVED（5e55621f 时点）实测从未部署、表 0 行；当前 HEAD 部署状态未复测；settlement_record.state 无 CHECK，12 态枚举 vs 2 个持久值漂移

CURRENT AUTHORITY: 无 docs/protocols owner（代码+触发器为准）
CURRENT WRITER(S): settlement worker（单一）
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 能力存在但从未运行 → operations 无法到达治理终态；文档缺失
SECURITY IMPACT: 结算缺失（能力失效）
RUNTIME IMPACT: 终态不可达

EXISTING CONTRACT: 无（migration 头 up74/78/79 + evidencev29 为准）
EXISTING CR / ADR: 无

DECISION OPTIONS:
A. 部署 settlement worker 并纳入生产拓扑（DEPLOYMENT_ONLY）+ 冻结 vocabulary（12 态 vs 2 值仲裁）+ 补协议 owner
B. 仅登记能力不可用（fail-closed 诚实）
C. 现状登记

RECOMMENDED OPTION: A
RATIONALE: 铁律 #7（CODE EXISTS != DEPLOYED != VERIFIED）；终态冻结依赖该 worker

WHAT BECOMES FROZEN: settlement 词汇（SETTLED_TRUSTED/UNTRUSTED 等）+ 唯一写者 + 部署拓扑

AFTER FREEZE:
WHO MAY WRITE: settlement worker（唯一）
WHO MAY DERIVE: operations 终态消费
WHO MAY DISPLAY: console（标注部署状态）
WHO MUST NOT INFER: 其它 worker（不得伪造 SETTLED）

CHANGE CONTROL: DEPLOYMENT_ONLY + CR_REQUIRED（语义）
CODE CHANGE REQUIRED: 否（部署为主）
MIGRATION REQUIRED: 可能（CHECK）
RUNTIME REVALIDATION REQUIRED: YES（REAL_PROCESS/RESTART）

OWNER DECISION = A* — A_WITH_RELEASE_GATE_SEPARATION
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-08 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 09 — CONFLICT-09：CR 注册表受控跟踪
```text
PRIORITY = P0-A #1

CONFLICT ID: CONFLICT-09
OBJECT: CR/ADR 治理资产（docs/governance/change-requests + decisions）

CURRENT FACT A: 审计时 CR-009..015/ADR-013 全部 untracked；注册表 README 与文件状态存在漂移风险
CURRENT FACT B: 已由治理基线提交 fdf9dc3a（2026-08-15）全部受控；文件内部状态与 owner 标签一致（CR-009=AUTHORIZED、CR-010..015=SUBMITTED/NOT_RATIFIED、ADR-013=PROPOSED）

CURRENT AUTHORITY: 注册表 README + 各文件（已一致）
CURRENT WRITER(S): 治理流程（CR 提交者）
CURRENT OWNER: 治理工作线

WHY CONFLICTS: 已解决（受控跟踪）；残留：注册表与文件需持续一致性校验（DOC_DRIFT 门禁）
SECURITY IMPACT: 低（已受控）
RUNTIME IMPACT: 无

EXISTING CONTRACT: CR 注册表流程（operating-policies）
EXISTING CR / ADR: 本次基线提交

DECISION OPTIONS:
A. 关闭本冲突（受控完成）+ 建立 CR↔注册表一致性校验门禁
B. 额外把 RATIFY/ACCEPT 流程固化为政策
C. 现状登记

RECOMMENDED OPTION: A
RATIONALE: 前置问题已解决；剩余为流程门禁

WHAT BECOMES FROZEN: 治理资产必须受控；未受控文档不具治理效力（铁律 #12 精神）

AFTER FREEZE:
WHO MAY WRITE: 治理流程
WHO MAY DERIVE: 状态看板
WHO MAY DISPLAY: 注册表
WHO MUST NOT INFER: Agent/实现（不得引用未受控状态）

CHANGE CONTROL: CR_REQUIRED（治理资产变更）
CODE CHANGE REQUIRED: 否
MIGRATION REQUIRED: 否
RUNTIME REVALIDATION REQUIRED: 否

OWNER DECISION = A+ — A_WITH_TRACKED_DOC_AUTHORITY
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-09 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 10 — CONFLICT-10：RBAC 读取面覆盖
```text
PRIORITY = P1 #11

CONFLICT ID: CONFLICT-10
OBJECT: 读取面权限（/auth/users PII、约 17 敏感读端点）

CURRENT FACT A: permission 模型存在（CR-002；permissions=23、role_permissions=23 种子）
CURRENT FACT B: HEAD 核验 router.go:106 /auth/users 仅 Auth 无 permission；:110 /auth/permissions 同；fleet/runtime/deployment/ops/operations/reports 读端点 Auth-only（GOV-AUTHZ-01/02）

CURRENT AUTHORITY: CR-002 RBAC
CURRENT WRITER(S): 中间件（未覆盖读取面）
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 模型存在但读取面未应用
SECURITY IMPACT: 任何登录用户可读 PII/全量实体/链数据
RUNTIME IMPACT: 权限审计缺失

EXISTING CONTRACT: CR-002；operating-policies
EXISTING CR / ADR: 无（需 RBAC 覆盖 CR）

DECISION OPTIONS:
A. 冻结读取面 RBAC 矩阵（每个敏感读端点绑定 permission）
B. 先收窄 PII 端点（/auth/users 加 user:manage）
C. 现状登记（不推荐）

RECOMMENDED OPTION: A（B 为 P0 子项先行）
RATIONALE: 铁律 #1/#11；安全影响为 HIGH

WHAT BECOMES FROZEN: 端点→permission 映射表；读取面 RBAC 覆盖

AFTER FREEZE:
WHO MAY WRITE: 认证服务（唯一）
WHO MAY DERIVE: 权限评估
WHO MAY DISPLAY: 授权用户
WHO MUST NOT INFER: 中间件（按冻结映射执行）

CHANGE CONTROL: CR_REQUIRED
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 否
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A — A
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-10 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 11 — CONFLICT-11：OTA mutation 无鉴权
```text
PRIORITY = P1 #11

CONFLICT ID: CONFLICT-11
OBJECT: /ota/ecus/bind-target、/ota/ecus/execute-sim、/ota/oem/release-proposals

CURRENT FACT A: 应鉴权（mutation 必须 Auth）
CURRENT FACT B: HEAD 核验 router.go:77-81 三路由注册在 GatewaySignature 中间件之外；handler 无自校验（OTA-F02）

CURRENT AUTHORITY: 无（违反 operating-policies 安全边界）
CURRENT WRITER(S): 匿名调用者
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 匿名可写 OTA 治理对象
SECURITY IMPACT: 未授权 ECU 绑定/发布提案/模拟安装
RUNTIME IMPACT: 数据污染

EXISTING CONTRACT: 无
EXISTING CR / ADR: 无

DECISION OPTIONS:
A. 加鉴权（GSIG/JWT + permission）或下线路由（fail-closed）
B. 仅加日志（不推荐）
C. 现状登记（不推荐）

RECOMMENDED OPTION: A
RATIONALE: 铁律 #1/#11；安全 HIGH

WHAT BECOMES FROZEN: 路由→鉴权要求映射

AFTER FREEZE:
WHO MAY WRITE: 授权调用者（唯一）
WHO MAY DERIVE: —
WHO MAY DISPLAY: —
WHO MUST NOT INFER: handler（不得自行决定鉴权）

CHANGE CONTROL: CR_REQUIRED（API 契约）+ DIRECT_BUGFIX（中间件）
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 否
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A — A
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-11 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 12 — CONFLICT-12：DK 授权链上真实性
```text
PRIORITY = P0-C #9（关联 P0-B #5 假真值）

CONFLICT ID: CONFLICT-12
OBJECT: digital_key_grants / gateway profile 授权展示

CURRENT FACT A: 应链上确认才显示 chain_confirmed
CURRENT FACT B: HEAD 核验 vehicle.go:917 chain_confirmed:true 硬编码；:924 valid_until 假 now+30d；digital_key_grants.evidence_id/anchor_status 死列（DK-F7）；DecideRequest/RevokeGrant 无 RowsAffected 校验（digitalkeyopssvc:376 `n, _ := res.RowsAffected()`）；offline_dk_leases 列名漂移（runtime.go:780-781 读 valid_from/issued_at，up90 实为 validity_start/validity_end）

CURRENT AUTHORITY: 无
CURRENT WRITER(S): ops 服务（单写者，但校验缺失）
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 假 chain 确认；死列；列名漂移（DOC_DRIFT）
SECURITY IMPACT: 网关被告知授权已链上确认（实无）
RUNTIME IMPACT: 状态聚合不完整/报错

EXISTING CONTRACT: 无（CR-009 提案外）
EXISTING CR / ADR: 无

DECISION OPTIONS:
A. 冻结：移除硬编码 chain_confirmed；列名对齐（DIRECT_BUGFIX 子项）；RowsAffected 校验；决定 evidence 链接
B. 保留但标注 UNKNOWN/UNVERIFIED
C. 现状登记

RECOMMENDED OPTION: A
RATIONALE: 铁律 #4/#5/#6

WHAT BECOMES FROZEN: DK 授权真值来源 + 状态校验义务

AFTER FREEZE:
WHO MAY WRITE: ops 服务（唯一，带 RowsAffected 校验）
WHO MAY DERIVE: gateway profile 派生
WHO MAY DISPLAY: 网关/console（标注来源）
WHO MUST NOT INFER: 前端/网关（不得自造 confirmed）

CHANGE CONTROL: CR_REQUIRED + DIRECT_BUGFIX（列名/RowsAffected）
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 是（列对齐）
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A* — A_WITH_NO_DUPLICATE_EVIDENCE_TRUTH
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-12 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 13 — CONFLICT-13：trust_events 时间线
```text
PRIORITY = P1 #13

CONFLICT ID: CONFLICT-13
OBJECT: trust_events / trust_event（up57）

CURRENT FACT A: 文档称 trust_events 为 canonical 信任时间线
CURRENT FACT B: HEAD 核验 cloud-api-go 无任何 INSERT/UPDATE trust_events；v2xopssvc EvaluateCandidate 不写（V2X-F04）；trust_event（up57）status 列无生产写者（死表）；唯一 enforced statemachine 消费者 = trustevent/transition.go（TRUST_EVENT/TRUST_RESTRICTION）

CURRENT AUTHORITY: packages/trust + statemachine（CANONICAL_CODE）
CURRENT WRITER(S): worker（有限）；ops 决策不写
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 时间线不完整；死表
SECURITY IMPACT: 审计缺口
RUNTIME IMPACT: 决策不可追溯

EXISTING CONTRACT: 无
EXISTING CR / ADR: 无

DECISION OPTIONS:
A. 冻结 V2X/Governance 决策→trust_events 映射（EvaluateCandidate 必须写）；决定 up57 vs up42 归属
B. 移除死表 trust_event（up57）
C. 现状登记

RECOMMENDED OPTION: A（B 为子项）
RATIONALE: 铁律 #1/#2；补全 canonical 时间线

WHAT BECOMES FROZEN: trust 事件写者 + 时间线语义

AFTER FREEZE:
WHO MAY WRITE: 裁定写者（worker + ops 决策）
WHO MAY DERIVE: 审计聚合
WHO MAY DISPLAY: /governance/trust-events
WHO MUST NOT INFER: 其它服务（不得伪造信任事件）

CHANGE CONTROL: CR_REQUIRED
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 是（死表处置）
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A* — A_WITH_TRUST_DOMAIN_LOG_SCOPE
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-13 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 14 — CONFLICT-14：keri_control_outbox 外部写者
```text
PRIORITY = P1 #12

CONFLICT ID: CONFLICT-14
OBJECT: keri_control_outbox

CURRENT FACT A: 上游 KERI 工作线（kb05-e3-worker）为外部写者
CURRENT FACT B: HEAD 核验 apps 全仓零引用（FS-10）；归档时点 outbox 4-8 行 PENDING/FAILED，propose FAILED 40 次

CURRENT AUTHORITY: KERI WORKLINE（UPSTREAM）
CURRENT WRITER(S): 外部写者（不在仓库）
CURRENT OWNER: KERI WORKLINE

WHY CONFLICTS: 仓库无消费方/结算方；outbox 永不结算
SECURITY IMPACT: 控制面悬空
RUNTIME IMPACT: 控制状态不推进

EXISTING CONTRACT: ADR-012（PROPOSED）
EXISTING CR / ADR: CR-008（AUTHORIZED）

DECISION OPTIONS:
A. 明确外部写者边界契约 + 仓库内消费方（结算/回读）或 fail-closed 停用
B. 仅登记为 UPSTREAM_OWNED 不处理
C. 现状登记

RECOMMENDED OPTION: A
RATIONALE: 铁律 #9；UPSTREAM_COORDINATION

WHAT BECOMES FROZEN: outbox 生命周期边界 + 消费方

AFTER FREEZE:
WHO MAY WRITE: 上游写者（唯一）
WHO MAY DERIVE: 控制面结算
WHO MAY DISPLAY: 控制面状态
WHO MUST NOT INFER: 后端（不得代写/代判）

CHANGE CONTROL: UPSTREAM_COORDINATION + CR_REQUIRED
CODE CHANGE REQUIRED: 是（消费方或停用）
MIGRATION REQUIRED: 否
RUNTIME REVALIDATION REQUIRED: 是

OWNER DECISION = B+ — B_WITH_UPSTREAM_PRIVATE_BOUNDARY
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-14 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 15 — CONFLICT-15：失败语义 / 200-with-failure
```text
PRIORITY = P1 #10

CONFLICT ID: CONFLICT-15
OBJECT: 关键 mutation 失败语义（DK、OTA、Evidence、V2X、Governance）

CURRENT FACT A: HTTP 200 语义 = 业务成功（铁律 #5）
CURRENT FACT B: HEAD 核验 ≥8 类 200-with-failure：digitalkeyopssvc:376 RowsAffected 错误吞掉；v2xopssvc:157/243 `_, _ = writeEvidence`、:293 werr==nil guard；OTA 审计错误忽略（05 T3）；evidence_extra.go:562-594 恢复路径；EV-08 ingress 先写后副作用

CURRENT AUTHORITY: 无（CR-015 T6 拟新建）
CURRENT WRITER(S): 各 mutation 服务
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 成功返回但副作用未发生/无法证明
SECURITY IMPACT: 误导操作与审计
RUNTIME IMPACT: 数据不一致

EXISTING CONTRACT: 无
EXISTING CR / ADR: CR-015（T6，SUBMITTED/NOT_RATIFIED）

DECISION OPTIONS:
A. 冻结 T6 Action Matrix：每 mutation 定义 ATOMIC/DURABLE_EXTERNAL/BEST_EFFORT 语义；失败不得返回 200（RowsAffected/副作用校验）
B. 仅文档化现状
C. 现状登记

RECOMMENDED OPTION: A
RATIONALE: 铁律 #5；与 CR-015 T6 目标一致

WHAT BECOMES FROZEN: 每 mutation 的失败语义 + 200 判定规则

AFTER FREEZE:
WHO MAY WRITE: 各 mutation 服务（按 Action Matrix）
WHO MAY DERIVE: —
WHO MAY DISPLAY: 失败原因（reason code）
WHO MUST NOT INFER: handler（不得吞错返回 200）

CHANGE CONTROL: CR_REQUIRED
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 否
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A+ — A_WITH_T6_RESULT_MODEL
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-15 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 16 — CONFLICT-16：API 注册表漂移
```text
PRIORITY = P2 #14

CONFLICT ID: CONFLICT-16
OBJECT: docs/api_interface_registry.md / docs/API_REFERENCE.md

CURRENT FACT A: 注册表 v1.0（2026-06-27）声称 124 路由/0 PLANNED（ARCHIVED FS-04）
CURRENT FACT B: 实际路由 162（ARCHIVED api_inventory）；/api/v2、/console、ops 缺登记；当前 HEAD 未逐条重数（PARTIAL）

CURRENT AUTHORITY: 代码路由（事实）；注册表（文档）
CURRENT WRITER(S): 文档维护（无 owner）
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 基线引用误导
SECURITY IMPACT: 低
RUNTIME IMPACT: 治理引用失真

EXISTING CONTRACT: 基线 README 引用注册表
EXISTING CR / ADR: 无

DECISION OPTIONS:
A. 冻结 API 注册表生成流程（从 router 自动生成或定期核对）+ 补齐 /api/v2、/console、ops
B. 标注注册表为 DERIVED_DOC（降级）
C. 现状登记

RECOMMENDED OPTION: A（B 为过渡）
RATIONALE: 铁律 #1/#12

WHAT BECOMES FROZEN: 注册表权威性与生成方式

AFTER FREEZE:
WHO MAY WRITE: API 域 owner
WHO MAY DERIVE: 前端/CPDL 消费
WHO MAY DISPLAY: 全部
WHO MUST NOT INFER: 文档（不得自称权威当代码已变）

CHANGE CONTROL: CR_REQUIRED（契约登记）
CODE CHANGE REQUIRED: 否
MIGRATION REQUIRED: 否
RUNTIME REVALIDATION REQUIRED: 否

OWNER DECISION = A+B — A_PLUS_B_DERIVED_REGISTRY
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-16 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 17 — CONFLICT-17：gateway 执行结果真实性
```text
PRIORITY = P1 #10

CONFLICT ID: CONFLICT-17
OBJECT: gateway 执行结果（EXECUTED/EVIDENCED）

CURRENT FACT A: EXECUTED 语义 = 真实副作用发生；EVIDENCED = 有持久化证据
CURRENT FACT B: HEAD 核验 gateway-go 全部执行器 SIMULATED（execution/executors.go:14-96；result.go:62-63 强制 SIMULATED 才可上报）；OTA-F09 EvidenceService nil 仍返回 EVIDENCED

CURRENT AUTHORITY: 无
CURRENT WRITER(S): gateway-v2（模拟执行）
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 模拟执行仍报 EXECUTED；无证据仍报 EVIDENCED
SECURITY IMPACT: 终态真实性误导
RUNTIME IMPACT: 上层消费假终态

EXISTING CONTRACT: 无（GWV2 边界注释）
EXISTING CR / ADR: CR-004（AUTHORIZED，实现未完成）

DECISION OPTIONS:
A. 冻结：SIMULATED 执行必须标 provider=SIMULATED（已做）+ 不得报 EVIDENCED（无证据时 UNKNOWN）+ 终态语义
B. 标注 PLANNED 降级
C. 现状登记

RECOMMENDED OPTION: A
RATIONALE: 铁律 #4/#5/#7

WHAT BECOMES FROZEN: 执行结果语义 + provider 标注义务

AFTER FREEZE:
WHO MAY WRITE: 执行服务（唯一）
WHO MAY DERIVE: —
WHO MAY DISPLAY: 结果（带 provider 标注）
WHO MUST NOT INFER: 上层（不得把 SIMULATED 当真实）

CHANGE CONTROL: CR_REQUIRED
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 否
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A* — A_WITH_MODE_OUTCOME_EVIDENCE_SPLIT
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-17 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 18 — CONFLICT-18：control_states 写者边界
```text
PRIORITY = P0-B #5（投影权威；与 CARD 05 同一决策族）

CONFLICT ID: CONFLICT-18
OBJECT: control_states（写者/数据卫生）

CURRENT FACT A: 唯一 in-repo 写者 = VerifiedControlStateSink（controlstate/sql_store.go:126-164/179-239）；ADR-012:45-49 拟降级派生缓存
CURRENT FACT B: 测试残留（ELEGACY 合成行）可被投影为 AUTHORITATIVE（VEH-F10）；kel_* 表由 worker DDL 建（keri/durable.go:30-66），不在 cloud-api 迁移 registry

CURRENT AUTHORITY: KERI 上游 + ADR-012（PROPOSED）
CURRENT WRITER(S): sink（单一 in-repo）+ 残留
CURRENT OWNER: KERI WORKLINE（上游）

WHY CONFLICTS: 数据卫生 vs 权威标注；迁移 registry 外 DDL
SECURITY IMPACT: 合成行冒权威
RUNTIME IMPACT: 投影误导

EXISTING CONTRACT: ADR-012（PROPOSED）；CR-008
EXISTING CR / ADR: CR-008（AUTHORIZED）

DECISION OPTIONS:
A. 冻结：sink 为唯一写者 + 清理残留 + 读取校验 + kel_* DDL 纳入迁移 registry
B. 仅清理残留
C. 现状登记

RECOMMENDED OPTION: A
RATIONALE: 铁律 #2/#9/#10

WHAT BECOMES FROZEN: control_states 写者 + 数据卫生门禁

AFTER FREEZE:
WHO MAY WRITE: sink（唯一）
WHO MAY DERIVE: 投影（DERIVED）
WHO MAY DISPLAY: console（来源标注）
WHO MUST NOT INFER: 测试/工具（不得制造生产行）

CHANGE CONTROL: UPSTREAM_COORDINATION + CR_REQUIRED + MIGRATION_GOVERNANCE（kel DDL）
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 是
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A* — A_WITH_KERI_SCHEMA_OWNERSHIP
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-18 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

# CARD 19 — CONFLICT-19：双份 internal/protocol/states.go
```text
PRIORITY = P1 #12（PIA-01，ADR_REQUIRED）

CONFLICT ID: CONFLICT-19
OBJECT: 规范状态常量（internal/protocol/states.go）

CURRENT FACT A: apps/cloud-api-go/internal/protocol/states.go（:10-26/30-43/47-52）自称权威
CURRENT FACT B: apps/cloud-workers-go/internal/protocol/states.go（:10-26/30-43/55-60/96-101）逐字重复同值常量（EvidenceState*/BatchState*/OTAPhase*/V2XStatus* + worker 独有 Legacy 阶段）；双份自我声明权威（MULTI_AUTHORITY）

CURRENT AUTHORITY: 无（双源）
CURRENT WRITER(S): 双份声明（漂移风险）
CURRENT OWNER: UNKNOWN

WHY CONFLICTS: 同 ID 同值在不同布局；后续单边修改即产生语义分裂（铁律 #10）
SECURITY IMPACT: 状态语义双源 → 越权重定义风险
RUNTIME IMPACT: 常量漂移

EXISTING CONTRACT: 无
EXISTING CR / ADR: CR-009 PIA-01（packages/protocol 单一实现源，PROPOSED）

DECISION OPTIONS:
A. 冻结 PIA-01：packages/protocol 单一 Go 实现源；两处 internal/protocol 改为引用/删除
B. 保留双份但禁止单边修改（登记为已知风险）
C. 现状登记

RECOMMENDED OPTION: A
RATIONALE: 铁律 #1/#2/#10；与 CR-009 PIA-01 一致（ADR_REQUIRED）

WHAT BECOMES FROZEN: 状态常量单一源 + 修改路径

AFTER FREEZE:
WHO MAY WRITE: packages/protocol owner（唯一）
WHO MAY DERIVE: 各 app 引用
WHO MAY DISPLAY: —
WHO MUST NOT INFER: 任何 app（不得自行声明权威常量）

CHANGE CONTROL: ADR_REQUIRED（PIA-01）+ CR_REQUIRED
CODE CHANGE REQUIRED: YES
MIGRATION REQUIRED: 否
RUNTIME REVALIDATION REQUIRED: YES

OWNER DECISION = A — A
OWNER CONSTRAINTS: 完整冻结约束（owner 原文，2026-08-15）见 AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 §2 CARD-19 —— 禁止后续口头改定义；变更一律按本卡 CHANGE CONTROL 走 CR/ADR/UPSTREAM/MIGRATION 流程
```

---

## 使用说明

1. owner 对每张卡填写 `OWNER DECISION = 选项X（可附加约束/理由）`；卡片不得被 Agent 代填。
2. 全部 19 张填完后，按 owner 拍板结果生成 `AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 — BINDING`
   （字段：OBJECT / NAMESPACE / AUTHORITY / OWNER / CANONICAL WRITER / TRANSITION OWNER / STORAGE OWNER /
   API OWNER / READERS / ALLOWED DERIVATION / FORBIDDEN INFERENCE / STATE MODEL / FAILURE MODEL /
   ACCEPTANCE LEVEL / CHANGE CONTROL / CANONICAL SOURCE）。
3. 冻结后：`CHANGE_CONTROL = CR_REQUIRED` → 无 CR 不得改；`OWNER = KERI_WORKLINE` → 后端无权定义；
   `CANONICAL_WRITER = EvidenceWriter.PostEvent` → 其它 direct INSERT 一律视为违规。
4. 铁律 1-12 为 owner 预声明，直接进入总表前置，本轮不再讨论。

## COUNT SUMMARY

```text
DECISION_CARD_COUNT = 19
OWNER_DECISION_PENDING_COUNT = 0
P0_A_CARD_COUNT = 2（07、09）
P0_B_CARD_COUNT = 5（01、02、05、06、12、18 中 6 张按主题归入 5 项）
P0_C_CARD_COUNT = 3（03、04、12）
P1_CARD_COUNT = 8（08、10、11、13、14、15、17、19）
P2_CARD_COUNT = 1（16）
RECOMMENDED_OPTION_A_COUNT = 19（全部建议 fail-closed/单源化方向；owner 可改判）
```