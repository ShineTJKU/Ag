# AegisDrive 后端治理总表冻结前事实审计 — 共享审计协议（所有审计 Agent 必须先读本文件）

> TASK = BACKEND-GOVERNANCE-FREEZE-SURVEY
> MODE = STRICT READ-ONLY
> GENERATED = 2026-08-15

---

## 0. 审计事实（冻结，不要重新推导）

```
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
WORKTREE     = DIRTY
GIT_STATUS   = 修改的 console-web 组件；未跟踪：docs/governance/change-requests/CR-009..CR-015、
              BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md、CR-FE-TRUTH-前端真值契约.md、
              docs/governance/decisions/ADR-013-backend-truth-protocol-architecture.md、
              evidence/current/* 审计目录、outputs/*.md
BASELINE_REFERENCE = HEAD 67e8ef23（事实源）；历史提交 5e55621f / 03be37a4 只作历史参考
```

注意：CR-009..015 与 ADR-013 的**文件存在于当前 worktree 但未被 git 跟踪**（`git status` 显示 `??`），
这是重要审计事实，必须如实记录。不要假定聊天记录中的 CR 状态。

## 1. 仓库地图（已验证路径）

- 后端 Go API：`apps/cloud-api-go`（internal/{application,domain,http,infrastructure,protocol,authorityruntime,authorization,observability,config,gatewaysigrig}）
- 后端 Go Workers：`apps/cloud-workers-go`（internal/{anchor,evidence,ota,digitalkey,v2x,trustevent,settlement,controlstate,keri,chain,command,projection,telemetry,soc,statemachine,transitionexec,deposition,propagation,statefeedback,resilience,retention,authorityruntime,bus,protocol,research}）
- 网关：`apps/aegistrust-gateway-go`（gateway-v2）、`apps/gateway-cpp`（旧 C++）、`apps/vehicle-ingress-go`
- Go 包：`packages/{canonical,digitalkey,digitalkeyv29,evidence,evidencev29,ota,otaupgrade,v2x,v2xclosure,v2xlight,trust,lifecycle,legitimacy,identityfoundation,authorityprotocol,taplus,contractmigration,workloadbinding}`
- Migrations：`apps/cloud-api-go/internal/infrastructure/migrations/`（up80.go..up102.go 单文件，更早版本在 migrations.go 中内嵌；大量 *_integration_test.go）。注意 `apps/cloud-api-go/migrations/` 目录为空。
- 协议：`docs/protocols/*.md`（evidence_integrity_contract.md、runtime_status_contract.md、ota_install_response_contract.md、gateway_signed_request_contract.md、gateway_profile_identity_contract.md、gateway_profile_fingerprint.md、docker_network_contract.md）
- 治理：`docs/governance/{policies,change-requests,decisions,audits,templates}`；CR 注册表 `docs/governance/change-requests/README.md`；ADR `docs/governance/decisions/`（ADR-011、ADR-012、ADR-013、CR-2026-0814-RM2-GOVERNANCE-CLOSURE）
- 其他文档：`docs/baseline/`、`docs/architecture/system_architecture.md`、`docs/api_interface_registry.md`、`docs/API_REFERENCE.md`、`docs/keri-besu/`、`docs/migration/`、`docs/verification/release_gate_checklist.md`、`docs/audit/`、`docs/project-management/`（capabilities.yaml、PROJECT.yaml、STATUS.md）
- 部署：`deploy/besu/docker-compose.yml`、`deploy/contracts/`、`deploy/README.md`；`infra/`、`configs/`、`runtime/`
- 证据：`evidence/current/<TASK-ID>/`、`evidence/archive/`
- 任务：`tasks/{active,authorized,blocked,completed,templates}`
- 本次审计产出目录：`C:\Users\29170\Desktop\AegisDrive\outputs\governance-freeze-survey-2026-08-15\`

## 2. 绝对纪律（必须遵守）

STRICT READ-ONLY。**禁止**：

- 修改任何生产代码、治理文档、协议、CR/ADR、migration、数据库、compose
- commit / merge / rebase / stage / checkout / reset / clean / apply 等任何 git 写操作
- 自动修复 finding；为了“完整”发明缺失的 owner；为了“统一”自动选择某一现有实现为权威
- 输出“修复清单”（禁止“建议修改 xx.go / 建议重构 service / 建议新增接口”）
- 用 mock/fallback 掩盖缺失能力并声称完成

**允许**：只读 git 命令（git log / git show / git grep / git rev-parse）、文件读取、grep 搜索、目录列举；
只写你自己的交付文件（位于 `outputs/governance-freeze-survey-2026-08-15/` 下）。

发现冲突 → 记录冲突。发现没有权威 → `GOVERNANCE_GAP`。发现多个 writer → `MULTI_WRITER_CONFLICT`。
发现多个规范源 → `MULTI_AUTHORITY_CONFLICT`。禁止猜。

## 3. 证据要求

所有重要结论必须附 `FILE:LINE`，或 migration version、route、table/column、test、runtime config、commit。
禁止“看起来/应该/可能/推测”。无法证明 → `UNKNOWN`。

## 4. 分类 token（必须原样使用）

- 对象状态：`GOVERNED` / `PARTIALLY_GOVERNED` / `GOVERNANCE_GAP` / `CONFLICTING` / `LEGACY` / `PROPOSED_NOT_FROZEN` / `UPSTREAM_OWNED`
- 写者：`SINGLE_WRITER_OK` / `MULTI_WRITER_BY_DESIGN` / `MULTI_WRITER_CONFLICT` / `NO_PRODUCTION_WRITER` / `UNKNOWN`
- 状态词汇：`SAME_TOKEN_SAME_MEANING` / `SAME_TOKEN_DIFFERENT_OBJECT` / `SEMANTIC_COLLISION` / `LEGACY_ALIAS` / `CONTRACT_CONFLICT`
- 失败语义：`ATOMIC_MANDATORY` / `DURABLE_EXTERNAL` / `BEST_EFFORT_OBSERVABILITY` / `UNDEFINED` / `CONFLICTING`
- API：`AUTH_OK` / `RBAC_OK` / `AUTH_GAP` / `RBAC_GAP` / `OWNER_UNKNOWN`
- Migration：`CANONICAL` / `RESERVED` / `UPSTREAM_OWNED` / `CONTENT_CONFLICT` / `UNKNOWN_PROVENANCE` / `DEPRECATED`
- 变更控制：`DIRECT_BUGFIX` / `CR_REQUIRED` / `ADR_REQUIRED` / `CR_AND_ADR` / `UPSTREAM_COORDINATION` / `DEPLOYMENT_ONLY` / `MIGRATION_GOVERNANCE` / `UNKNOWN`
- 冲突类型：`MULTI_AUTHORITY` / `MULTI_WRITER` / `STATE_COLLISION` / `TRANSITION_BYPASS` / `PROTOCOL_MISSING` / `PROTOCOL_AMBIGUOUS` / `PROTOCOL_CONFLICT` / `DOC_DRIFT` / `MIGRATION_CONFLICT` / `DEPLOYMENT_OWNERSHIP_GAP`
- 规范源类型：`BINDING_PROTOCOL` / `GOVERNANCE_DECISION` / `CANONICAL_CODE` / `DATABASE_CONSTRAINT` / `PRODUCTION_IMPLEMENTATION` / `API_CONTRACT` / `DEPLOYMENT_CONTRACT` / `TEST_ACCEPTANCE` / `DERIVED_DOC` / `LEGACY_DOC` / `PROPOSED_ONLY` / `UNKNOWN`

## 5. 交付约定

- 每个交付文件头部必须含：

```text
AUDIT_HEAD = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH = feature/rm2-01b-keri-go
READ_ONLY = YES
GENERATED = 2026-08-15
```

- 字段名严格使用任务规范中的英文 token（OBJECT、DOMAIN、BUSINESS_MEANING 等）。
- 文件末尾追加 `COUNT SUMMARY` 块，用机器可读行汇总分类计数，例如：
  `GOVERNANCE_GAP_COUNT = N`、`MULTI_WRITER_CONFLICT_COUNT = N`、`TRANSITION_BYPASS_COUNT = N` 等
  （按你产出矩阵的分类统计）。
- 工具用法：用 read 读文件、grep 搜内容、glob 发现文件、pwsh 跑只读 git 与目录列举。不要用 shell cat/grep/rg。

---

# 任务规范（SPEC）— 各 Agent 按分配节号执行

## 0. 核心目标

彻底审计 AegisDrive 后端现有的：权威源、语义所有权、状态所有权、写入所有权、协议所有权、
服务所有权、API 所有权、DB 表/字段所有权、migration 所有权、failure semantics、
runtime/deployment responsibility、前端/CPDL 消费边界、acceptance/evidence 门禁、change-control 规则。

最终为 `AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1` 提供唯一事实基础。

回答：1 每个关键语义谁说了算？2 每个关键状态什么意思？3 谁可以写？4 谁只能读？
5 哪些可派生、哪些禁止推断？6 哪个 protocol/CR/ADR 是规范源？7 无协议是否 GOVERNANCE_GAP？
8 哪些旧实现违反规范？9 哪些对象多 writer/多 owner/多状态机？10 哪些冻结后必须经新 CR 才能改？

## 1-2. 审计 HEAD 与仓库状态

见本协议第 0 节。当前仓库 HEAD 是事实源；历史报告中的 5e55621f、03be37a4、CR 状态只作历史参考。

## 3. 权威源全仓发现

不要只扫 docs/protocols。搜索全部可能具有规范意义的源：

- A. Governance：docs/governance/**、CR、ADR、policy、registry、task contracts
- B. Protocol：docs/protocols/**、architecture/security/**、golden cases、protocol contracts
- C. Canonical Code：packages/canonical/**、packages/protocol/**、internal/protocol/**、shared semantic packages
- D. Database Constraints：migrations/**、CHECK、UNIQUE、FK、NOT NULL、defaults、triggers
- E. Production State Machines：services、handlers、workers、repositories、transition functions
- F. API Contracts：router、DTO、OpenAPI/API registry、console/CPDL
- G. Runtime/Deployment：compose、worker topology、contract manifests、chain config、MinIO/Redis/MySQL wiring
- H. Acceptance：tests、evidence、release gates、VVP、task acceptance criteria

每个规范源分类：`BINDING_PROTOCOL` / `GOVERNANCE_DECISION` / `CANONICAL_CODE` / `DATABASE_CONSTRAINT` /
`PRODUCTION_IMPLEMENTATION` / `API_CONTRACT` / `DEPLOYMENT_CONTRACT` / `TEST_ACCEPTANCE` / `DERIVED_DOC` /
`LEGACY_DOC` / `PROPOSED_ONLY` / `UNKNOWN`。

## 4. 建立 GOVERNED OBJECT INVENTORY（至少审计以下对象）

- A. Vehicle：VehicleRegistrationState、GatewayBindingState、GatewayRuntimeState、VehicleAvailability、Vehicle identity projection
- B. Control/Authority（只审计后端如何消费，禁止审计/修改 KERI 内部算法；KERI/KEL = UPSTREAM AUTHORITY、OWNED BY KERI WORKLINE）：CryptographicControlStatus、GovernanceFinalityStatus、RootControlEpoch、CapabilityEpoch、EffectiveAuthorityStatus —— 后端从哪里消费？如何持久化？如何投影？谁允许读取？谁禁止重新解释？
- C. Digital Key：authorization、grant、request、lease、revoke、status、offline lease、capability binding
- D. OTA：campaign、campaign authorization、release、install task、permit、key grant、campaign state、install response
- E. V2X：candidate、decision、trust event、reputation、witness evidence、risk、settlement input
- F. Evidence：evidence event、sequence、prev_hash、payload_hash、event_hash、batch、Merkle root、anchor、anchor status、integrity classification
- G. Operations：operation、operation status、operation_id、business result、terminal states
- H. Governance：grant、proposal、endorsement、finality、RBAC、permissions、actor/provenance
- I. Settlement：settlement record、settlement outbox、remediation requirement
- J. Truth/Platform：Availability、Freshness、AuthoritySource、UNKNOWN、UNAVAILABLE、STALE、CONFIGURED、DERIVED、AUTHORITATIVE
- K. Runtime：worker states、gateway runtime、chain connectivity、contract availability、deployment readiness、process readiness

## 5. 对每个对象回答 20 个字段（01_GOVERNED_OBJECT_MATRIX.md）

1 OBJECT / 2 DOMAIN / 3 BUSINESS_MEANING / 4 CANONICAL_AUTHORITY_SOURCE / 5 GOVERNANCE_OWNER /
6 IMPLEMENTATION_OWNER / 7 CANONICAL_WRITER / 8 ALLOWED_SECONDARY_WRITERS / 9 READERS/CONSUMERS /
10 STORAGE / 11 CANONICAL STATE ENUM / 12 STATE TRANSITION OWNER / 13 API SURFACE /
14 PROTOCOL/CR/ADR / 15 FAILURE SEMANTICS / 16 TRUTH/FRESHNESS RULE / 17 RUNTIME DEPENDENCY /
18 ACCEPTANCE LEVEL / 19 CHANGE CONTROL RULE / 20 CURRENT STATUS。

CURRENT STATUS 只能：`GOVERNED` / `PARTIALLY_GOVERNED` / `GOVERNANCE_GAP` / `CONFLICTING` / `LEGACY` / `PROPOSED_NOT_FROZEN` / `UPSTREAM_OWNED`。

## 6. Authority Matrix（02_AUTHORITY_OWNERSHIP_MATRIX.md）

对每个关键事实回答：FACT / AUTHORITATIVE SOURCE / MAY WRITE / MAY DERIVE / MAY DISPLAY / MUST NOT INFER / FAIL-CLOSED BEHAVIOR。

重点：KEL valid、Besu finalized、Effective Authority、Vehicle registered、Gateway bound、Capability valid、
Evidence created、Evidence anchored、Settlement completed、OTA running、DK authorized、V2X trusted、
Chain connected、Runtime healthy。

必须能识别：Vehicle REGISTERED != Gateway BOUND != Effective Authority ACTIVE；
Evidence CREATED != BATCHED != ANCHORED != SETTLED；KERI_VALID != business authorization；
tx_hash != ANCHORED；HTTP 200 != APPLIED。

## 7. Canonical Writer Matrix（03_CANONICAL_WRITER_MATRIX.md）

字段：OBJECT / EXPECTED_CANONICAL_WRITER / ACTUAL_PRODUCTION_WRITERS / WRITE PATH COUNT /
DIRECT SQL WRITERS / WORKER WRITERS / HANDLER WRITERS / CONFLICT / REQUIRED GOVERNANCE ACTION。

重点查：evidence_events、vehicles.status、gateway binding、ota_campaigns.status、digital_key_grants、
digital_key_leases、v2x_candidates、trust_events、operations、settlement_record、governance grants、
control state projections。

分类：`SINGLE_WRITER_OK` / `MULTI_WRITER_BY_DESIGN` / `MULTI_WRITER_CONFLICT` / `NO_PRODUCTION_WRITER` / `UNKNOWN`。

## 8. State Vocabulary Matrix（04_STATE_VOCABULARY_MATRIX.md）

全仓搜索 token：ACTIVE、PENDING、BOUND、VERIFIED、READY、RUNNING、STARTED、FAILED、BLOCKED、
ANCHORED、SETTLED、COMPLETED、EXECUTED、NORMAL、TRUSTED、UNKNOWN、UNAVAILABLE、STALE、FROZEN。

每个 token：TOKEN / OBJECT / SEMANTIC MEANING / AUTHORITY / WRITER / CONSUMER / CONFLICTING USAGES。

回答：同一字符串是否被不同对象用于不同含义？是 → 不要自动统一，分类：
`SAME_TOKEN_SAME_MEANING` / `SAME_TOKEN_DIFFERENT_OBJECT` / `SEMANTIC_COLLISION` / `LEGACY_ALIAS` / `CONTRACT_CONFLICT`。

## 9. Transition Ownership Audit（05_STATE_MACHINE_OWNERSHIP.md）

每个 lifecycle：CURRENT STATE MODEL / CANONICAL TRANSITION SERVICE / DIRECT UPDATE PATHS /
HANDLER BYPASS / WORKER BYPASS / DB BYPASS / PROTOCOL OWNER。

至少：Vehicle、Gateway Binding、OTA Campaign、OTA Install、Digital Key Grant、Operations、Evidence、
Anchor、Settlement、Governance Grant、V2X Candidate。

查找：`UPDATE ... status`、`INSERT ... state`、SetStatus、Transition、Decide、Start、Finalize、Approve、Revoke。
任何 handler 直接 UPDATE state 但协议要求必须经过 canonical transition service → 标 `TRANSITION_BYPASS`。

## 10. Truth/Fake-Value Audit（06_TRUTH_SOURCE_MATRIX.md）

对 API 响应安全/状态字段抽样+全局搜索：chain_confirmed、chain_connected、risk_level、status、health、
peer、total_tx、valid_until、last_updated、availability、freshness、authority、verified、trusted。

字段：DTO FIELD / SOURCE / SOURCE TYPE / AUTHORITATIVE? / DERIVED? / CONFIGURED? / HARDCODED? /
UNKNOWN SUPPORTED? / CURRENT VIOLATION。

重点识别：hardcoded true、hardcoded ACTIVE、hardcoded LOW、now()+30d、fake peer-N、
block count as tx count、self-check PASS、empty string pretending address。

## 11. Failure Semantics Audit（07_FAILURE_SEMANTICS_MATRIX.md）

关键 mutation：ACTION / PRIMARY MUTATION / AUDIT SIDE EFFECT / EVIDENCE SIDE EFFECT / OUTBOX /
EXTERNAL EFFECT / ROWS_AFFECTED / CURRENT RETURN / CAN RETURN 200 WITH FAILURE? / PROTOCOL OWNER / STATUS。

分类：`ATOMIC_MANDATORY` / `DURABLE_EXTERNAL` / `BEST_EFFORT_OBSERVABILITY` / `UNDEFINED` / `CONFLICTING`。
重点：DK、OTA、Evidence、V2X、Governance、Settlement。

## 12. API Ownership/RBAC Matrix（08_API_GOVERNANCE_MATRIX.md）

每个关键 API：METHOD / PATH / DOMAIN / OWNER / AUTH / REQUIRED_PERMISSION / MUTATION|READ /
CANONICAL SERVICE / DIRECT DB ACCESS? / PROTOCOL / CURRENT STATUS。

重点验证：mutation 必须有 Auth；sensitive read 必须有 permission；admin 不等于 bypass。
标记：`AUTH_OK` / `RBAC_OK` / `AUTH_GAP` / `RBAC_GAP` / `OWNER_UNKNOWN`。

## 13. Database Ownership Matrix（09_DATABASE_OWNERSHIP_MATRIX.md）

重点表：vehicles、gateways、evidence_events、evidence_batches、evidence_anchors、operations、
settlement_record、digital_key_*、ota_*、v2x_*、trust_events、control_states、governance_*、revoked_tokens。

字段：TABLE / DOMAIN OWNER / CANONICAL WRITER / READERS / AUTHORITATIVE COLUMNS / DERIVED COLUMNS /
LEGACY COLUMNS / DEAD COLUMNS / CONSTRAINTS / MIGRATION OWNER / CHANGE CONTROL。

特别检查：一张表是否被多个 domain 当作自己的权威真值。

## 14. Migration Governance Audit（10_MIGRATION_GOVERNANCE_MATRIX.md）

字段：VERSION / OWNER / SOURCE COMMIT / CANONICAL BRANCH / CHECKSUM / CURRENT TREE / LIVE DB / CONFLICT / STATUS。

特别检查：60-63、103-108、109、>=110（注意：本次盘点发现单文件只有 up80..up102，更早版本内嵌在
migrations.go；60-63/103+ 是否存在、以什么形式存在，必须核实后如实记录，不得假定）。

分类：`CANONICAL` / `RESERVED` / `UPSTREAM_OWNED` / `CONTENT_CONFLICT` / `UNKNOWN_PROVENANCE` / `DEPRECATED`。
必须提出未来 migration version allocation policy 所需事实，但本轮不要决定新编号。

## 15. Runtime/Deployment Ownership（11_RUNTIME_OWNERSHIP_MATRIX.md）

每个进程：cloud-api、gateway-v2、anchor-worker、settlement-worker、ota-worker、dk-worker、v2x-worker、
telemetry-worker、command-worker、projection-worker、Redis、MySQL、MinIO、Besu。

字段：PROCESS / CODE OWNER / DEPLOYMENT OWNER / CONFIG SOURCE / REQUIRED? / OPTIONAL? /
PRODUCTION TOPOLOGY / HEALTH CHECK / CURRENTLY DEPLOYED? / ACCEPTANCE GATE。

识别：CODE EXISTS != WIRED != DEPLOYED != RUNNING != VERIFIED。

## 16. Acceptance Governance Matrix（12_ACCEPTANCE_GOVERNANCE_MATRIX.md）

冻结事实层级：CODE / UNIT / REAL_DB / REAL_PROCESS / REAL_EXTERNAL / RESTART / FAILURE_INJECTION。

每个关键能力：CURRENT HIGHEST VERIFIED LEVEL / REQUIRED RELEASE LEVEL / EVIDENCE PATH / OWNER / MISSING GATE。
禁止：UNIT PASS → PRODUCT READY；REAL_DB PASS → EXTERNAL VERIFIED。
参考：docs/project-management/capabilities.yaml、evidence/current/**、docs/verification/release_gate_checklist.md、tools/governance/。

## 17. Change-Control Matrix（13_CHANGE_CONTROL_MATRIX.md）

字段：OBJECT / CURRENT AUTHORITY / CURRENT GOVERNANCE DOC / CHANGE REQUIRES / WHO MAY PROPOSE /
WHO MUST REVIEW / DEPENDENT DOMAINS / MIGRATION REQUIRED? / BACKWARD COMPAT REQUIRED? / RUNTIME REVALIDATION REQUIRED?。

CHANGE_REQUIRES 只能：`DIRECT_BUGFIX` / `CR_REQUIRED` / `ADR_REQUIRED` / `CR_AND_ADR` / `UPSTREAM_COORDINATION` / `DEPLOYMENT_ONLY` / `MIGRATION_GOVERNANCE` / `UNKNOWN`。

示例：DK SQL 列名错误 → DIRECT_BUGFIX；Evidence canonical writer → CR_REQUIRED；
packages/protocol 单一源 → ADR_REQUIRED；KERI control semantics → UPSTREAM_COORDINATION。

## 18. Forbidden Redefinition Matrix（14_FORBIDDEN_REDEFINITION_MATRIX.md）

定义哪些事实 MUST NOT be redefined by：frontend、CPDL、handler、worker、DB default、test fixture、fallback constant。

至少：Effective Authority、Evidence ANCHORED、Vehicle Registration、Gateway Binding、OTA Campaign State、
Operation State、Settlement State、Capability Epoch、Evidence Hash、Canonical Writer、Failure Result。
当前没有正式权威源 → 写 `NOT YET FROZEN`，不能假装已冻结。

## 19. Governance Conflict Register（15_GOVERNANCE_CONFLICT_REGISTER.md）

每个 conflict：ID / OBJECT / SOURCE A / SOURCE B / TYPE / RUNTIME IMPACT / SECURITY IMPACT / BLOCKS FREEZE? / REQUIRED DECISION。

TYPE：`MULTI_AUTHORITY` / `MULTI_WRITER` / `STATE_COLLISION` / `TRANSITION_BYPASS` / `PROTOCOL_MISSING` /
`PROTOCOL_AMBIGUOUS` / `PROTOCOL_CONFLICT` / `DOC_DRIFT` / `MIGRATION_CONFLICT` / `DEPLOYMENT_OWNERSHIP_GAP`。

## 20. Current CR/ADR Status（16_CR_ADR_STATUS_MATRIX.md）

独立检查：CR-009、CR-010、CR-011、CR-012、CR-013、CR-014、CR-015、ADR-013。直接读仓库文件，不要用聊天记录。

字段：ID / TITLE / ACTUAL STATUS / AUTHORIZED? / RATIFIED? / PROTOCOL FROZEN? / PRE-AUDIT DONE? /
IMPLEMENTATION ALLOWED? / DEPENDENCIES / OPEN DECISIONS。

ACTUAL STATUS 用五维分离：decision_status / implementation_status / validation_status / integration_status / acceptance_status。
记录每个 CR 文件是否被 git 跟踪（当前均为未跟踪 `??`）。

## 21. KERI Boundary（17_UPSTREAM_BOUNDARY_MATRIX.md）

只记录：UPSTREAM OBJECT / OWNER / BACKEND INPUT CONTRACT / BACKEND MAY CACHE? / BACKEND MAY PROJECT? /
BACKEND MAY REDEFINE? / BACKEND FAIL-CLOSED BEHAVIOR。

KERI/KEL：CANONICAL OWNER = KERI WORKLINE。Backend MUST NOT：create fake KEL state、rewrite KERI key、
reinterpret KERI validity、synthesize KERI VERIFIED、bypass upstream result。
参考 docs/keri-besu/、packages/authorityprotocol/、apps/cloud-workers-go/internal/keri/、docs/governance/decisions/ADR-012。

## 22-23. 最终（由主 Agent 完成，各 Agent 只需提供 COUNT SUMMARY）

18_GOVERNANCE_FREEZE_READINESS.md（Q1..Q16，YES/NO/PARTIAL）+ FINAL_GOVERNANCE_SURVEY_REPORT.md。

## 24-26. 特别要求

本轮不是 remediation。最终报告只允许：FACT / OWNER / AUTHORITY / CONFLICT / GAP / REQUIRED GOVERNANCE DECISION。
代码修复留到治理总表冻结以后。完成全部矩阵后立即停止，不修改治理文档、不创建正式版 Matrix、不 RATIFY CR、
不 ACCEPT ADR、不修代码、不改 migration、不改状态、不 commit。等待 owner 基于审计结果统一拍板。
