# RM2-11 Closure Attempt — BLOCKED (2026-08-12)

> 结果: **BLOCKED**（非 RM2-11 代码问题，非迁移冲突；根因 = HEAD 构建破坏，源于 32aa442 的 G6-FEEDBACK vendor-only 不对称）
> 日期: 2026-08-12 | run-id: evidence/rm2/rm2-11/20260812-closure-BLOCKED
> 分支/HEAD: main @ d9b753f（+ 干净 worktree feature/rm2-11-projection-api-closure @ d9b753f）

## 1. 执行记录（两次验收尝试，均 7 PASS / 2 FAIL）

| 运行 | 环境 | 结果 | 证据 |
|------|------|------|------|
| Run 1 | 主工作树（159 项脏改） | PASS=7 FAIL=2 | e2e-dirty-worktree.txt |
| Run 2 | 干净 worktree（HEAD + 仅 RM2-11 范围 15 文件） | PASS=7 FAIL=2 | e2e-clean-worktree.txt |

两次失败的 2 项完全相同：`cloud-workers-go go build ./...` + `go vet ./...`。
RM2-11 自身的 5 组测试全部 PASS（up94 迁移、API v2 7 端点、治理读模型 fold、projection 回归 ×2）。

## 2. 根因（Git 事实链，全部实证）

1. **32aa442（2026-08-08）** `feat(evidencev29): G6-FEEDBACK ... (P0-3)` 提交了 G6-FEEDBACK 扩展的**消费者与类型**，但只写入 `apps/cloud-workers-go/vendor/aegisdrive/evidencev29/`（vendor 副本，手工加入）；**源模块 `packages/evidencev29`（go.mod replace 目标）从未获得该扩展**——06E 证据 final-report.md 已自认"packages/evidencev29 本就不含 coordinator.go（32aa442 遗留不对称）"。
2. **本机构建环境**：`go env GOFLAGS = -mod=mod`（`go env -w` 持久配置）→ vendor 模式被绕过 → `aegisdrive/evidencev29` 解析到 `packages/evidencev29`（实证：`go list -m` 输出 `=> ...\packages\evidencev29`）。
3. 因此 `internal/authorityruntime/feedback.go`、`internal/evidence/worker.go`、`internal/transitionexec/executor.go`、多处测试引用的 `evidencev29.FeedbackPolicy / ReqLowerTrust / TransitionEvidence / TransitionCoordinator / TransitionExecutor / NewTransitionCoordinator / Settlement.SubjectID` 全部 undefined。
4. **92af1fb（RM2-11 上次 PASS 基线）的提交树同样不可构建**（实证：独立 worktree @ 92af1fb `go build` 同错）——08-09/08-11 的历史 PASS 均依赖当时工作树中的未提交扩展文件（现已丢失），**提交链自 32aa442 起在本机环境从未在干净树上构建通过**。

## 3. 影响判定

- RM2-11 closure 验收在**任何基于 HEAD 的干净树**上无法通过 build → 无法提交 → **12B BASE_COMMIT 冻结继续被阻塞**。
- 依赖链 Git 事实更新：RM2-09/06E/10/11 的"已提交"状态在干净树可构建性上**全部存疑**（至少 06E 的 G6-FEEDBACK 相关代码确定不可构建）。
- 这不是 mock/fallback 问题——是模块不对称（vendor 有、源模块无）+ 环境构建模式（-mod=mod）的组合缺陷。

## 4. 修复方案（待拍板，见 12B 卡/汇报）

在 `packages/evidencev29` 同步 G6-FEEDBACK 扩展（内容与已提交 vendor 副本逐字节一致，非新造语义）：
- 新增 `packages/evidencev29/coordinator.go`（413 行，来自 vendor 已提交版本）
- 新增 `packages/evidencev29/coordinator_test.go`（来自 vendor 已提交版本）
- `settlement.go` 合并 vendor 差异（+SubjectID 等，约 +3/-9）
- `state_transition.go` 合并 vendor 差异（+2 行：ReqLowerTrust/ReqRestoreTrust 常量）
- 独立 fix commit；之后重跑 RM2-11 验收 → 通过后提交 RM2-11 → 冻结 12B BASE

## 5. 附加治理发现

- RM2-09/06E/10/11 四卡文档状态陈旧（NOT_STARTED/UNTESTED），与 Git+证据事实不符（按 Git 事实校准）。
- `go env -w GOFLAGS=-mod=mod` 为本机持久配置——影响所有 Go 构建的模块解析语义（vendor 副本形同虚设）；是否改为默认 vendor 模式需单独评估（涉及构建配置，属 CR 范畴）。
