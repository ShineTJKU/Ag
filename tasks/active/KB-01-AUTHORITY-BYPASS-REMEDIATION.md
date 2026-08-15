# TASK: KB-01-AUTHORITY-BYPASS-REMEDIATION — KERI–Besu 授权旁路封堵（control_states 权威降级 + provenance + 拒绝规则）

## 状态（五维分离，语义见 operating-policies.md）

| 字段 | 值 |
|------|-----|
| decision_status | AUTHORIZED（2026-08-15，本任务卡所在 TASK BASELINE COMMIT = 授权提交） |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| commit | NONE（实现验收后填写） |
| cr | CR-008（AUTHORIZED 2026-08-15） |
| 能力切片 | NONE（capabilities.yaml 27 个切片中无 KERI identity / control-state 切片；最接近的 `identity-authz/gateway-identity` 是 gateway-cpp 身份管理器，非 KERI 控制状态） |
| base_commit | SOURCE_BASELINE = 47a4990925e24310112b3384aca23065f674056f；IMPLEMENTATION_BASE = <本任务卡所在 TASK BASELINE COMMIT 的 HEAD，任务授权时冻结、dispatcher 解析> |
| max_remediation_rounds | 2 |

## 基础提交

```text
SOURCE_BASELINE_COMMIT = 47a4990925e24310112b3384aca23065f674056f
  —— PRE-KB 治理源基线：KB-00 治理/设计/任务三笔提交之前的 HEAD（branch
     feature/rm2-01b-keri-go，subject「docs(final): Round 2 — TASK-09 PASS + CPDL
     E2/E3 + E4 RELEASED (chain fully connected)」）。
  —— 该提交【不包含】ADR-012 / CR-008 / 四份 KB 文档 / 本任务卡，
     因此禁止直接作为 KB-01 实现基线（否则实现 worktree 将缺失治理基线）。

IMPLEMENTATION_BASE = <本任务卡所在 TASK BASELINE COMMIT 的 HEAD>
  —— 即包含本任务卡的「task(keri-besu): authorize KB-01 authority-bypass
     remediation」提交的 HEAD；其中包含 ADR-012 / CR-008（AUTHORIZED）/
     四份 KB 文档（PROPOSED）/ 本任务卡。
  —— 解析方式：dispatcher 在创建 KB-01 实现 worktree 时以该提交的实际 HEAD 为准
     （expected_parent 语义，与仓库既有任务包字段一致，见
     tasks/completed/TASK-003-GATES-S1.md「expected_parent」；base_commit 按
     「依赖链描述 + 任务授权时冻结」惯例，见 tasks/active/RM2-12C-V2X-DIVERSITY-SETTLEMENT.md）。
  —— 禁止回退到 SOURCE_BASELINE_COMMIT；不得为把该 hash 写回本任务卡而制造
     第四个「只更新 hash」的 status-only commit。
```

（KB-00 FINAL pre-audit 已在 quiescent 工作树（HEAD 47a49909）上 PASS；
授权/冻结状态见 `docs/audit/AUDIT_KERI_WITNESS_LEDGER.md` 与
`evidence/current/KB-00-GOVERNANCE-BASELINE/<timestamp>/` 的 seal audit。）

实现 Agent 必须从 IMPLEMENTATION_BASE 创建干净 worktree，禁止携带未提交改动进入任务。

## 依据文档（TARGET 基线，全部 PROPOSED / NOT IMPLEMENTED）

- AD-KB-ARCH-001 `docs/keri-besu/01_AEGISDRIVE_KERI_BESU_ARCHITECTURE.md` §21-25、§17
- AD-KB-SEC-001 `docs/keri-besu/02_AEGISDRIVE_KERI_BESU_SECURITY_SPEC.md` §29-30、§37
- AD-KB-PLAN-001 `docs/keri-besu/03_AEGISDRIVE_KERI_BESU_TASK_PLAN.md` §KB-01
- AD-KB-VVP-001 `docs/keri-besu/04_AEGISDRIVE_KERI_BESU_VVP.md` §4（V-KB01-01..06）
- `docs/keri-besu/ACCEPTANCE_MAPPING.md` §KB-01（:22-31）
- `docs/audit/AUDIT_KERI_WITNESS_LEDGER.md`（KB-00 审计台账：F-3/F-6、GAP-3）
- `docs/governance/policies/acceptance-evidence.md`（证据规范）
- `docs/governance/change-requests/CR-008-aegisdrive-keri-besu-dual-finality.md`（AUTHORIZED 2026-08-15）

## 任务目标

封死 `DB → fake control_state → Authorization ALLOW` 旁路（AD-KB-PLAN-001 §KB-01 目标）。

**可验收的客观目标：**

1. 不存在任何路径允许「仅有 control_states 行、而无匹配的已验证 KEL head」产出授权
   ALLOW。control_states 必须降级为**带 provenance 的 derived cache**（AD-KB-ARCH-001
   §23-24），不再是 authority（AD-KB-SEC-001 §29）。
2. 授权/控制解析必须拒绝以下四类输入（AD-KB-PLAN-001 §KB-01 任务 5）：
   - **missing provenance**（provenance 列缺失/空 → 非权威，AD-KB-ARCH-001 §24 `NON_AUTHORITATIVE`）
   - **unknown KEL head**（kel_head_digest 在 KEL 权威表中无匹配）
   - **stale sequence**（projection sequence < KEL 权威 sequence，AD-KB-VVP-001 V-KB01-04）
   - **mismatched SAID**（kel_event_said / kel_event_said_ref 与 KEL head 不一致）
3. 现存孤儿/seed control_states 行必须 snapshot → classify → evidence → quarantine，
   **禁止盲目 DELETE**（AD-KB-PLAN-001 §KB-01 任务 4；AD-KB-VVP-001 V-KB01-02）。
4. 非授权 worker 无权写入 authority 表（DB role split，AD-KB-ARCH-001 §25）。

## 当前事实锚点（read-only 核实，实现前必须复核）

- 生产写者唯一：`apps/cloud-workers-go/internal/controlstate/sql_store.go:112-169`
  `RecordVerified`（INSERT control_states :151），仅在 KEL Apply 成功后调用
  （`internal/keri/api.go:374/431/556`，见 AUDIT_KERI_WITNESS_LEDGER.md F-3）。
- 其它写者（须 inventory 分类）：`sql_store.go` `UpsertEvents`（INSERT :234）与
  `MarkForked`（UPDATE :283）；`apps/cloud-workers-go/internal/keri/rebuild.go:122-177`
  （从 kel_current_state 派生重建，INSERT :157、ON DUPLICATE UPDATE :161-168）；
  测试 seed：`apps/cloud-api-go/internal/infrastructure/migrations/up80_integration_test.go:56-63`、
  `apps/cloud-workers-go/internal/projection/governance_integration_test.go:47`、
  `apps/cloud-workers-go/internal/controlstate/sql_store_integration_test.go:54`（测试内建 DDL 副本）。
- 占位/seed 行证据：`evidence/rm2/rm2-01b/20260813-G9-CUTOVER/G9-CUTOVER-GATE.md:14-19`
  （2026-08-13 control_states 仅 2 条 RM2-11 占位行：AIDX seq=7 ROTATING、
  AID-RM2-11 seq=5 '0xdeadbeef'）。
- **F-6 UNVERIFIED**：「control_states=15 vs live kel_current_state=2」仅见于未跟踪文档
  AD-KB-ARCH-001:1085-1090，无已提交证据。KB-01 实施前必须先对 quiescent DB 做只读
  SELECT，产出 dated 证据后该计数才能作为事实引用。
- control_states 读者：`apps/cloud-workers-go/internal/projection/governance.go:157-166`
  （GovernanceMaterializer.control，缺行 → ('PENDING',0,'') fail-closed）、
  `apps/cloud-workers-go/internal/controlstate/sql_store.go:262`（GetState）、
  `apps/cloud-api-go/internal/http/handlers/console.go:152`（vehicle 身份展示）。
- 当前生产授权门（AuthorizeTyped step-2）读 `gateway_identities.key_status`
  （`apps/cloud-api-go/internal/authorityruntime/control_adapter.go:24-44`、
  `adapters.go:36`），**没有生产授权门直接读 control_states**（F-3）；KB-01 的解析
  加固覆盖所有消费 control_states 的授权/控制解析路径。
- 现 schema 无 provenance：`up80.go:34-55`（control_states DDL）无
  kel_sequence / kel_event_said / kel_event_said_ref / kel_head_digest /
  verification_bundle_digest / source_verifier_instance / projection_version 列。

## 任务分解（来自 AD-KB-PLAN-001 §KB-01）

### 任务 1：Writer Inventory

全仓搜索 `INSERT/UPDATE control_states`、`control_events`、`RecordVerified`、seed、
fixture、migration、admin script，逐处分类：

```text
authoritative       —— 仅 keri-verifier 成功 KEL Apply 后的派生写（sql_store.go RecordVerified）
migration-only      —— 迁移/DML 中建表与回填（若有）
test-only           —— *_test.go / *_integration_test.go 内 seed 与内建 DDL 副本
unsafe              —— 任何绕过 KEL 验证的直写（须在本任务内封堵）
```

输出：`control-state-writers-inventory.md`（evidence 附件，含每个写者的 file:line、
调用条件、分类结论）。注意 rebuild.go 属 derived-from-KEL 重建，非 unsafe，但必须带
kel_* 权威引用。

### 任务 2：Provenance Schema

给 control_states 投影增加 provenance 列（AD-KB-PLAN-001 任务 2；完整集合见
AD-KB-ARCH-001 §24 / AD-KB-SEC-001 §29）：

```text
kel_sequence
kel_event_said
kel_event_said_ref
kel_head_digest
verification_bundle_digest
source_verifier_instance
projection_version
```

实现约束：新增列走新迁移（append-only，禁止改写已注册 up80/up81/up94 的历史语义）；
所有权威写者与 derived 重建路径必须同步填充这些列；provenance 缺失的行在授权解析中
判定 NON_AUTHORITATIVE（绝不视为有效）。

### 任务 3：DB Role Split

建立数据库角色（AD-KB-ARCH-001 §25；AD-KB-PLAN-001 任务 3）：

```text
keri_verifier_writer       —— 唯一可写 authority/derived 表的运行时写者
authority_runtime_reader   —— 授权运行时只读
governance_projector       —— 投影物化只读
migration_admin            —— 仅迁移/隔离运维
```

禁止 `all workers = full DB write`。非授权 worker 无权写 authority 表
（V-KB01-01：production writer 唯一且权限正确）。

### 任务 4：现有孤儿/seed 数据

对现存非权威行（含 G9 占位行与任何孤儿行）执行：

```text
snapshot → classify → evidence → quarantine
```

隔离方式（二选一，须在 evidence 中声明）：移到 quarantine 表，或置
`authority=false` / 排除出 production authority query（AD-KB-SEC-001 §30：
测试/seed 数据 `authority=false` 或根本不出现在 production authority query）。
**禁止** `DELETE FROM control_states` 后宣称问题消失（AD-KB-PLAN-001 任务 4）。
隔离后的行在任何授权解析中必须 cannot authorize（V-KB01-02）。

### 任务 5：Authorization Resolve Hardening

授权/控制解析加固，满足 ALLOW iff（AD-KB-ARCH-001 §22）中对 KEL 权威的绑定：

```text
localKeri.valid == true
AND localKeri.fork == false
AND kel_head_digest / kel_event_said / kel_event_said_ref 匹配已验证 KEL head
AND projection sequence == KEL sequence（不落后）
AND SAID 匹配（kel_event_said == KEL head SAID）
AND status == ACTIVE
```

拒绝：missing provenance / unknown KEL head / stale sequence / mismatched SAID。
禁止所有 shortcut（AD-KB-SEC-001 §37）：`if chain error: trust control_states`、
`if fork: select newest` 等一律禁止；fail-closed（默认 DENY/BLOCKED）。

## 允许修改

```text
候选清单 —— 实现 Agent 必须逐项核实后才可修改；未列出路径一律禁止：
- apps/cloud-api-go/internal/http/handlers/api_v2_projection.go
- apps/cloud-workers-go/internal/controlstate/（sql_store.go、adapter.go、ports.go）
- apps/cloud-api-go/internal/infrastructure/migrations/ 中 control_states/projection
  schema 属主：up80.go、up81.go、up94.go（只读引用其语义）+ 新增 provenance 迁移文件
  + migrations.go 仅追加新迁移注册行
- 读取 control_states 的授权/控制解析代码（候选，须逐处核实）：
  - apps/cloud-api-go/internal/authorityruntime/（adapters.go、control_adapter.go、prod.go）
  - apps/cloud-workers-go/internal/projection/governance.go
  - apps/cloud-api-go/internal/http/handlers/console.go
  - apps/cloud-workers-go/internal/keri/rebuild.go（仅投影重建/写路径，禁止触碰验证语义）
- 上述包的测试（*_test.go / *_integration_test.go，含测试内建 control_states DDL 副本）
```

## 禁止修改

```text
- docs/baseline/**
- docs/governance/policies/**
- evidence/archive/**、tasks/completed/**
- KERI 密码学核心：apps/cloud-workers-go/internal/keri 的验证语义
  （SAID / 签名 / threshold / sequence / prior / next-commitment / fork / recovery
  判定 MUST NOT 改变）—— 本任务只允许触碰其中的 rebuild.go 投影写路径
- Solidity 合约（contracts/**）—— KeriControlRegistry 属 KB-02 范围
- 数据库凭据/秘密（*.env、*.pem、*.key、明文 DSN、密码、助记词）
- 依赖版本 / 构建配置 / 公共接口 / 协议契约 / 其他未列出的迁移与包
- git 破坏性操作（force push、历史重写）；未经验收不提交
- 本任务（authoring round）不产生任何生产代码 / 迁移 / DB / docker / 提交动作
```

## 验收命令（可复现，含退出码判定条件）

```text
# 1. 构建与单元测试（受影响包）
cd apps/cloud-workers-go && go build ./... && go test ./internal/controlstate/... ./internal/keri/... ./internal/projection/...
cd apps/cloud-api-go && go build ./... && go test ./internal/authorityruntime/... ./internal/http/handlers/... ./internal/infrastructure/migrations/...
#   期望：exit code 0

# 2. 负向测试（必须全部存在并 PASS；映射 AD-KB-VVP-001 §4）
#    V-KB01-03 Fake DB State: subject valid + status ACTIVE + KEL absent -> DENY/BLOCKED
#    V-KB01-04 Stale Projection: projection sequence < KEL -> REJECT
#    V-KB01-05 Cross-AID: 复制 AID-A 状态给 Subject-B -> REJECT
#    seed row -> NON_AUTHORITATIVE（authority=false 或不出现在 production query）
#    unknown KEL head（kel_head_digest 无 KEL 匹配）-> REJECT
#    mismatched SAID（kel_event_said != KEL head SAID）-> REJECT
#    missing provenance -> NON_AUTHORITATIVE（无默认 ACTIVE fallback）
go test -run 'TestKB01|TestFakeControlState|TestStaleProjection|TestCrossAID|TestUnknownKELHead|TestSeedRowNonAuthoritative|TestMismatchedSAID|TestMissingProvenance' ./...
#   期望：exit code 0，全部负向用例 FAIL 即整体 FAIL

# 3. V-KB01-06 Restart 持久性：重启 MySQL + keri-verifier 后
#    authoritative KEL（kel_current_state/kel_events）不变，重建投影与 KEL head 一致
#    （命令与步骤由实现 Agent 声明并归档，含重启前后 SELECT 证据）

# 4. V-KB01-02 orphan 隔离：quiescent DB 只读 SELECT 盘点（F-6 计数先出 dated 证据），
#    隔离后重跑盘点：孤儿/seed 行全部 classified + quarantined，且 cannot authorize

# 5. V-KB01-01 writer 唯一性：inventory 结论 + DB role split 生效验证
#    （非 keri_verifier_writer 账户写 authority 表必须被拒绝）

# 6. 残留检查：无遗留进程/端口/临时文件；changed-paths 全部在允许范围内；
#    git status 确认未触碰禁止路径
```

## 必须产生的证据

依据 `docs/governance/policies/acceptance-evidence.md`（验收包结构 + metadata.json +
manifest.sha256），归档到 `evidence/current/KB-01-AUTHORITY-BYPASS-REMEDIATION/<YYYYMMDDTHHMMSSZ>/`：

- metadata.json（task=KB-01-AUTHORITY-BYPASS-REMEDIATION、cr=CR-008、
  implementation_base（= TASK BASELINE COMMIT HEAD，seal 时解析）、
  result ∈ {PASS,FAIL,ERROR,BLOCKED,SKIPPED,DISABLED}、failed_checks 非空当失败）
- git-status.txt / commit-range.txt / changed-paths.txt
- build-command.txt + build-output.txt；test-command.txt + test-output.txt（含负向用例清单与退出码）
- quiescent-DB 只读 SELECT 盘点输出（任务 4 前后各一份，dated；F-6 计数核实）
- restart 持久性证据（V-KB01-06，含重启前后 KEL/投影对照）
- writer inventory 附件（任务 1 输出）
- residue-check.txt（进程/端口/临时文件）
- manifest.sha256（目录内全部文件哈希）
- final-report.md

## 提交条件

- 全部验收 PASS → 允许提交（单一意图，如 `fix(controlstate): provenance + reject rules for KB-01` 或等价），
  validation_status = VALIDATED，integration_status = COMMITTED，candidate_commit = <sha>
- 任一验收失败 → validation_status = REJECTED，COMMIT = NONE，保留工作区供审计；
  进入修复轮次（max_remediation_rounds = 2）
- 超过修复轮次上限 → 暂停任务，输出根因报告，必要时新建 CR/ADR

## 审计要求

由审计 Agent 独立重放全部验收命令，核对：
1. 变更路径全部在允许范围内（无 KERI 验证语义改动、无合约、无 docs/baseline/** 等）
2. 负向测试存在且可重放，结果与存档一致（不允许"失败却写 PASS"）
3. 无 mock/fallback 掩盖；无 `if chain error: trust control_states` 类 shortcut 残留
4. manifest.sha256 完整；restart 证据真实（非仅进程重启无对照）
5. KERI 核心语义（SAID/签名/sequence/prior/next-commitment/fork/recovery）未被改动

## 停止条件

max_remediation_rounds = 2。第 3 轮仍失败：暂停 → 根因报告 →
需求/设计/测试/工具判定 → 新 CR/ADR（如需要）。

出现以下情形必须 BLOCKED（AD-KB-PLAN-001 §8）：
`cannot prevent DB authority bypass`（无法封死 DB-only 授权旁路）、
KERI spec 语义不确定、需要改写 KEL 历史、需要 threshold=0 fallback、
需要静默 RB 降级。
