# 10 — MIGRATION GOVERNANCE MATRIX（迁移治理矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

分类：CANONICAL / RESERVED / UPSTREAM_OWNED / CONTENT_CONFLICT / UNKNOWN_PROVENANCE / DEPRECATED。
证据来源：DIRECT（目录/文件列表）/ ARCHIVED-20260815（live DB 事实，5e55621f 时点）/ UNKNOWN。

## 迁移系统事实

- 迁移位置：`apps/cloud-api-go/internal/infrastructure/migrations/`
  - 内嵌早期版本：`migrations.go`（含 up1..up79 一带，行级未见；DDL 默认值行号来自 ARCHIVED）
  - 单文件版本：`up80.go` .. `up102.go`（DIRECT 列表；up100/101/102 存在）
  - 测试：`up*_integration_test.go`（含 up70 guard、up72 livecheck、up68/69 集成等）
- `apps/cloud-api-go/migrations/` 为空目录（DIRECT）。
- ARCHIVED（live DB，5e55621f 时点）：`schema_migrations` 最大版本 **104**；工作树源码止于 **102**；
  **103/104 不在源码**；**版本 60-63 不在源码**（V2X-F12）。
- 迁移运行器/校验：migrations.go + 测试（up70_guard_test.go 等存在）；校验方式未逐行核验 → UNKNOWN。

## 版本审计

| VERSION | OWNER | SOURCE COMMIT | CANONICAL BRANCH | CHECKSUM | CURRENT TREE | LIVE DB | CONFLICT | STATUS | EVIDENCE |
|---|---|---|---|---|---|---|---|---|---|
| 1..59（含） | UNKNOWN | UNKNOWN | feature/rm2-01b-keri-go（假设） | 无跟踪 | 内嵌 migrations.go | 存在（schema_migrations 覆盖） | 无发现 | CANONICAL（形式）；OWNER UNKNOWN | DIRECT：migrations.go 存在 |
| 60-63 | UNKNOWN | UNKNOWN（无专用文件；源码注释声明 up60-62 为治理预留空档，migrations.go:2277/2304/2385/2457/2561/2651/2784/2845） | — | 无跟踪 | **不在源码（预留空档，任何 ref 均无 up60-63 文件）** | live DB ledger 存在性 UNVERIFIED（HEAD 未复测） | 两套审计结论矛盾（intentional gap vs live-only） | **EVIDENCE_CONFLICT**（owner 指示；不启用、不重编号） | DIRECT：migrations.go 注释；ARCHIVED V2X-F12；10B 仲裁 |
| 64-79（约） | UNKNOWN | UNKNOWN | — | 无跟踪 | 内嵌 migrations.go | 存在 | 无发现 | CANONICAL（形式） | DIRECT |
| 80-102 | UNKNOWN | UNKNOWN | — | 无跟踪 | 单文件 up80.go..up102.go | 存在 | 无发现 | CANONICAL（形式） | DIRECT：文件列表 |
| 103-108 | KERI WORKLINE（KB-01..KB-08 变体） | kb01=103/104（9dfbb708）、kb05=105/106（a1e78be1）、kb06=107（e9d83cbd）、kb08=108（1badb24c） | KERI 分支 | 无跟踪（未合入当前分支） | **不在当前分支**（存在于 kb01..kb10 工作树） | live 最大 104（ARCHIVED，时点事实） | KERI 变体 vs gc-04 并行分支同号异内容（up100-104） | **EVIDENCE_CONFLICT / CANONICAL_NOT_FROZEN**（owner 指示；不承认任一分支 canonical、不合并、不重编号） | DIRECT：worktree 列表 + git provenance；10B 仲裁 |
| 109 | Wave-A（feature/backend-bugfix-wave-a） | feefc45f（revoked_tokens 持久化） | Wave-A | 无跟踪 | 不在当前分支 | UNKNOWN | 与 103-108 同属未合入 | **EVIDENCE_CONFLICT / CANONICAL_NOT_FROZEN** | DIRECT：git provenance；10B 仲裁 |
| >=110 | — | — | — | — | 不存在 | 不存在 | — | UNKNOWN | 未发现 |

## 未来 version allocation policy 所需事实（本轮不定编号）

1. 当前源码最高版本 = **102**；live DB 已应用至 **104**。
2. 存在两个“只存在于 live、不在源码”的版本区间（60-63、103-104）→ 编号冲突风险真实存在。
3. 无 checksum / provenance 跟踪（git 历史可追但未做）→ 需要 per-version source commit + checksum 登记。
4. 迁移 owner 无任何声明 → 需要为每个迁移版本登记 owner（domain 归属）。
5. `apps/cloud-api-go/migrations/` 空目录是命名陷阱（与 internal/infrastructure/migrations 并存）。
6. 编号分配必须由单一 registry 控制（MIGRATION_GOVERNANCE），禁止分支并行取号（当前 103/104 疑似并行分支产物）。

## COUNT SUMMARY

```text
MIGRATION_VERSION_COUNT（当前分支源码可见）= 102（内嵌 1-79 + 单文件 80-102）
MIGRATION_VERSION_COUNT（live，ARCHIVED 时点）= 104（HEAD 未复测）
MIGRATION_60_63 = EVIDENCE_CONFLICT（源码 = 有文档预留空档；live 未复测）
MIGRATION_103_108 = EVIDENCE_CONFLICT / CANONICAL_NOT_FROZEN（KERI workline 变体 + gc-04 同号异内容）
MIGRATION_109 = EVIDENCE_CONFLICT / CANONICAL_NOT_FROZEN（Wave-A revoked_tokens，未合入）
CONTENT_CONFLICT_COUNT = 0（已按 owner 指示改写为 EVIDENCE_CONFLICT 登记）
KERI_VARIANT_COUNT = 6（103-108）
PARALLEL_BRANCH_CONTENT_CONFLICT_COUNT = 2（up103、up104 跨分支异内容；up100-102 亦存在）
OWNER_UNKNOWN_COUNT = 全部（迁移 owner 无声明）
CHECKSUM_TRACKED_COUNT = 0
LIVE_DB_HEAD_VERIFIED = NO
```
