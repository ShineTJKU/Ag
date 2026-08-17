# 10B — MIGRATION EVIDENCE ARBITRATION（迁移证据仲裁）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
GENERATED    = 2026-08-15
STATUS       = EVIDENCE_CONFLICT / CANONICAL_NOT_FROZEN（owner 指示，本轮不裁决版本）
```

> 本报告只仲裁**证据**，不选版本、不重编号、不宣布已解决。两套相互矛盾的审计结论（Wave-A/A07 早期 vs 本次治理调查）在此统一口径后，作为治理矩阵的冻结事实基础。

## 1. 矛盾双方

| 来源 | 60-63 结论 | 103-108 结论 |
|---|---|---|
| Wave-A / A07（早期，其他 worktree/HEAD） | historical intentional gaps | KERI workline variants；multiple checksum/content conflicts |
| 本次治理调查（HEAD 67e8ef23，初版 10 号矩阵） | migration conflict（live DB only） | 103-104 live DB only；source 止于 102 |

## 2. 统一口径后的证据（DIRECT，HEAD 67e8ef23 核验）

### 2.1 60-63：源码明确预留空档

- 任何 ref（`git log --all --diff-filter=A`）均**不存在** `up60.go..up63.go` 专用文件。
- 当前工作树 `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` 共 **8 处**迁移编号注释声明
  `up60-62 governance-reserved (do not occupy)`：:2277-2278、:2304、:2385-2386、:2457-2458、:2561、:2651、
  :2784、:2845；:4471 另有 `explicit governance decision, never by re-using a reserved slot`。
- "63" 未在任何注释中被显式预留或占用 → 从未创建、从未登记。
- **结论**：60-63 在源码侧是**有文档的治理预留空档**（intentional gap）。Wave-A 的 "historical intentional gaps" 被源码注释直接证实。

### 2.2 103-108：KERI workline 变体 + 并行分支内容冲突

| 版本 | 首个引入提交 | 分支/工作线 | 内容主题 |
|---|---|---|---|
| up103 | `9dfbb708` | KB-01（feature/kb01-authority-bypass-remediation） | controlstate provenance |
| up104 | `9dfbb708` | KB-01 | controlstate provenance（续） |
| up105 | `a1e78be1` | KB-05（KERI->Besu bridge） | bridge outbox/receipt |
| up106 | `a1e78be1` | KB-05 | bridge（续） |
| up107 | `e9d83cbd` | KB-06（dual authorization） | governance projection + dual auth gate |
| up108 | `1badb24c` | KB-08（remediation loop） | settlement->KERI remediation |
| up109 | `feefc45f` | Wave-A（feature/backend-bugfix-wave-a） | revoked_tokens 持久化（JWT revocation） |

- KERI worktrees（kb01..kb10）文件清单实测：kb01-04 含 up103/up104；kb05 起含 up105/up106；kb06/07 含 up107；kb08-10 含 up108。**与 git provenance 完全一致**。
- **内容冲突（checksum/content conflict）实锤**：gc-04 分支（`50429250`、`3b7260b9`、`778684be`、`1f8f68aa`）在同一版本号
  `up100/101/102/103/104` 上登记了**不同内容**（trust-epoch、policy_rules、reputation policy、tgr_anchor_outbox），
  而当前分支 `feature/rm2-01b-keri-go` 的 up100/101/102 是 TASK-05/06/09 内容（operation_id、governance grants）——
  **同一版本号、不同内容**（违反 12 铁律 #10：SAME ID + DIFFERENT CONTENT = GOVERNANCE CONFLICT）。
- 当前分支源码止于 up102；103-109 全部存在于其他分支/工作树，**未合入当前分支**。

### 2.3 live DB 证据（ARCHIVED-20260815 @ 5e55621f，时点事实）

- 归档审计实测：live `schema_migrations` 最大版本 = **104**；60-63 与 103/104 不在当时工作树源码。
- 未在 HEAD 67e8ef23 复测 live DB（进程/连接未在本轮重跑）→ live DB 现状 **UNVERIFIED at HEAD**。

## 3. 仲裁结论（治理矩阵登记值，owner 已指示）

```text
MIGRATION 60-63
  STATUS = EVIDENCE_CONFLICT
  证据：源码 = 有文档的治理预留空档（migrations.go:2277/2304/2385/2457/2561/2651/2784/2845/4471）；
        live DB ledger 是否存在 60-63 行 = UNVERIFIED（HEAD 未复测）。
  不选择：不启用预留槽位；不重编号。

MIGRATION 103-108
  STATUS = EVIDENCE_CONFLICT / CANONICAL_NOT_FROZEN
  证据：KERI workline 变体（kb01..kb10，provenance 见上表）；gc-04 并行分支同号异内容；
        当前分支止于 102，103-109 未合入。
  不选择：不承认任一分支为 canonical；不合并；不重编号。

MIGRATION >=109
  STATUS = UNKNOWN（Wave-A up109 存在；未来分配政策未定）
```

## 4. 未来 version allocation policy 的事实输入（本轮不决策）

1. 唯一权威编号源 = `migrations.go` 的 version registry（当前 1..102）+ 各分支的 up*.go 文件。
2. 必须建立 per-version 登记：SOURCE COMMIT / BRANCH / CHECKSUM / 内容摘要（当前缺失）。
3. 必须将"预留槽位规则"（up60-62 governance-reserved）固化为政策，禁止任何分支占用。
4. 同号异内容已发生（up100-104 跨分支）→ 必须回填 checksum 冲突登记，冻结前裁决唯一 canonical 分支。
5. 后续版本号只能由单一 registry 分配（MIGRATION_GOVERNANCE），禁止并行取号。

## COUNT SUMMARY

```text
MIGRATION_60_63_STATUS = EVIDENCE_CONFLICT
MIGRATION_103_108_STATUS = EVIDENCE_CONFLICT / CANONICAL_NOT_FROZEN
SOURCE_DOCUMENTED_RESERVED_SLOT_COUNT = 8（migrations.go 注释）
KERI_VARIANT_MIGRATION_COUNT = 6（103-108）
PARALLEL_BRANCH_CONTENT_CONFLICT_COUNT = 2（up103、up104 跨分支异内容；up100-102 亦有跨分支异内容）
LIVE_DB_HEAD_VERIFIED = NO
```
