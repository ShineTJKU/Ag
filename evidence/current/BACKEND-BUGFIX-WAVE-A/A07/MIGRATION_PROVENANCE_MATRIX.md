# MIGRATION PROVENANCE MATRIX — AegisDrive cloud-api-go

**Task:** BACKEND-BUGFIX-WAVE-A / A07（V2X-F12 / OPS-02）
**Date:** 2026-08-15 · **Mode:** READ-ONLY INVESTIGATION（未改任何 1-108 号 migration）
**Branch:** feature/backend-bugfix-wave-a（base 5e55621f）
**Live DB:** aegisdrive_rm2_test @127.0.0.1:33308（docker aegisdrive-rm2-mysql）

> 结论先行：**103–108 属于 KERI 工作线（kb 分支），由该线负责收敛并入；
> 本分支不移植、不重编号、不伪造。60–63 是 Go 链建立时的历史跳号，不是漂移。
> 109（revoked_tokens）由 BACKEND-BUGFIX-WAVE-A / A06 使用，前置检查确认空闲。**

---

## 1. 全景分类（1–109）

| 区间 | 分类 | 依据 |
|---|---|---|
| 1–59 | CANONICAL_IN_CURRENT_BRANCH | 当前分支源码注册 + live DB 已应用 |
| 60–63 | NEVER_EXISTED（历史跳号） | Go 链从未注册；commit b7c4ef14 同一提交引入 59 与 64，跳过 60–63；live DB applied 集同样无 60–63（104 行 = 1–59 + 64–108） |
| 64–102 | CANONICAL_IN_CURRENT_BRANCH | 当前分支源码注册 + live DB 已应用 |
| 103–108 | OWNED_BY_KERI_WORKLINE（含 CONTENT_CONFLICT） | kb 分支注册并应用于 live DB；当前分支源码无；各分支内容互不一致（见 §3） |
| 109 | FREE → 本轮由 A06 使用 | 任何可见工作线均未注册；live DB 原无 109（has_109=0）；运行器语义为逐版本 membership 检查，无 max-watermark |

## 2. 运行器语义（A06 前置检查结论）

`migrations.RunMigrations`（migrations.go:127-164）：
- 读取 `schema_migrations` 全部已应用版本 → `appliedSet`
- 遍历**注册表切片**（升序），仅执行 `!appliedSet[v]` 的版本
- **无 `MAX(version)` watermark / 无 "version > current" 逻辑**

结论：109 在 fresh DB 与 kb 线已迁移 DB 上都会正确执行；编号与并行线（103–108）无碰撞。

## 3. 103–108 逐项明细（checksum = SHA256 前 12 位）

| ID | Name（live DB） | 源分支（首个引入） | commit 来源 | 各分支 checksum | 分类 |
|---|---|---|---|---|---|
| 103 | control_state_provenance | kb01 | 9dfbb708（KB-01.2 KEL 溯源列） | kb01=B9FFA716A3FC；kb02–10=FAF62ED0343F；GC01=A685D60868DC | OWNED_BY_KERI + CONTENT_CONFLICT |
| 104 | control_state_quarantine | kb01 | 9dfbb708（KB-01.4 隔离表） | kb01=BCBBFEFFFCB7；kb02–10=EF2A84DC2EC3；GC01=CDC4C84A6681 | OWNED_BY_KERI + CONTENT_CONFLICT |
| 105 | keri_control_bridge | kb05 | （kb05 桥接线） | kb05=8CF86E1DE992；kb06–10=3EC56061EB89 | OWNED_BY_KERI + CONTENT_CONFLICT |
| 106 | control_state_chain_binding | kb05 | （kb05 桥接线） | kb05=FC8DDBF7528C；kb06–10=B3C5A563243F | OWNED_BY_KERI + CONTENT_CONFLICT |
| 107 | keri_governance_projection | kb06 | （kb06+） | kb06=0811A71D32EB；kb07–10=357E46734EF6 | OWNED_BY_KERI + CONTENT_CONFLICT |
| 108 | control_remediation_requirements | kb08 | （kb08+） | kb08=445172867232；kb09–10=39379CF1DD9D | OWNED_BY_KERI + CONTENT_CONFLICT |

**CONTENT_CONFLICT 含义**：同一 migration id 在不同 kb 分支内容不同（早期 kb01/kb05 与后期 kb06–10、GC01 各自演进）。live DB 应用的是其中某一变体（DDL 效应已确认，见 §4），但无法仅凭列名确定是哪一版。

## 4. live DB schema 效应（docker exec 实测）

| 证据 | 结果 |
|---|---|
| schema_migrations total/max（2026-08-15 审计时） | 104 / 108（1–59 + 64–108） |
| schema_migrations total/max（本轮修复后） | 105 / 109（+109 revoked_tokens，A06） |
| control_states.kel_sequence（up103 效应） | 存在（1 列） |
| control_states_quarantine 表（up104 效应） | 存在 |
| keri_control_outbox 表（up105 效应） | 存在（审计：由仓库外 kb05-e3-worker 写入，propose FAILED） |
| has_109（A06 前置检查） | 0 → 空闲 ✓ |

## 5. 运行期漂移事件（本轮实测，佐证 provenance 不稳定）

2026-08-15 18:14–18:16 期间，共享测试库 schema_migrations 从 104 行被**并行工作**（其他 worktree 的 resetSchema 型集成测试，见 up68/up69/up71 集成测试与 up72_livecheck 注释「WP3/WP4 run their own resetSchema-based integration tests against the SAME shared aegisdrive_rm2_test」）重置为 26 行，导致本分支 A05 测试的 RunMigrations 重放 27+ 失败（列已存在）。已用 §1 分类数据恢复为 105 行（104+109）。**共享测试库不是稳定基线**，后续并行测试会继续触发该问题——建议测试库独立化或 resetSchema 测试改用专属 schema。

## 6. 归属与行动建议

| 对象 | 归属 | 建议动作 |
|---|---|---|
| 103–108 | KERI 工作线（kb 分支） | 由 KERI 线收敛内容冲突后统一并入主线；本分支禁止移植/重编号 |
| 60–63 | 历史跳号（非漂移） | 保持现状；up70_guard 测试已断言其空闲 |
| 109 | BACKEND-BUGFIX-WAVE-A / A06 | 已使用（revoked_tokens）；后续 migration 从 110 起 |
| 共享测试库 | 环境 | 建议独立化 / 加锁，避免并行 resetSchema 互相污染 |

## 7. 证据文件

- 本矩阵（MIGRATION_PROVENANCE_MATRIX.md）
- live DB 查询输出（schema_migrations、INFORMATION_SCHEMA）
- 各分支 checksum 计算记录
- git log 溯源（0347eb8e 初始上传、b7c4ef14 59/64 跳号、9dfbb708 KB-01）
