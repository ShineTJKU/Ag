# FIX-V2XREP-01 final-report.md

## 1. 结论 (Result)
**PASS** — commit `3fdb906`, base `229024d`

## 2. 缺陷与根因
- 现象：`tools/e2e_no_vehicle_test.py` 抓 `GET /api/v1/v2x/reputation` 返回 HTTP 500
  （`INTERNAL_ERROR / DB_QUERY_FAILED`）。
- 根因：`apps/cloud-api-go/internal/http/handlers/trust_events.go:314-321`
  (`ListV2XReputation`) 的 SELECT 引用了 `last_event_at`、`updated_at` 两列，
  但 `v2x_reputation` 表（迁移 up33 + up37）实际列是
  `entity_id/score/level/service_status/identity_status/event_count/
   positive_count/negative_count/consecutive_rejected/last_update/last_trust_event_id`，
  表里唯一的 DATETIME 是 `last_update`，**不存在** `last_event_at` / `updated_at`
  → MySQL “Unknown column” → 500。属实：对运行中 `aegisdrive-mysql` 跑
  `DESCRIBE v2x_reputation` 实证无这两列。

## 3. 修复内容（文件级）
- `trust_events.go` `ListV2XReputation`：SELECT 由
  `COALESCE(last_event_at, updated_at), updated_at` 改为 `last_update, last_update`，
  使 struct `V2XReputationEntry` 两个时间字段 `LastEventAt` / `UpdatedAt` 都映射到
  真实列 `last_update`（表只有单个 DATETIME；不改迁移结构，up33 为权威）。
  scan 目标数不变（9 列 → 9 个字段）。
- `trust_events_test.go`：将旧测试
  `TestV2XReputationHandlesMissingColumnsGracefully`（断言 `COALESCE(last_event_at`
  —— 正是缺陷列）改写为
  `TestV2XReputationQueryUsesRealSchemaColumns`：断言查询引用真实列 `last_update`，
  并拒绝回归出现的 `last_event_at` / `updated_at` 幻影列（FIX-V2XREP-01 回归护栏）。
- `v2x_ops.go` `GetV2XOpsReputation`（同服务同类缺陷，任务 FIX 要求 #2 检查项之一）：
  同样的 `COALESCE(last_event_at, updated_at), updated_at` → `last_update, last_update`。
  已修+实测通过；但该文件是 **v292 批次未跟踪(untracked)新文件**，本次提交只基线了
  两个跟踪文件，v2x_ops.go 整体基线留给 integrator 决策（见 §6 差异记录）。

## 4. 验证证据（正式命令 + 原始输出）
- `go build ./...`（cwd=apps/cloud-api-go）exit 0
- `go vet ./internal/http/handlers/` exit 0
- `go test -count=1 ./...` —— 16 个包全部 ok，exit 0
  （含新的 `TestV2XReputationQueryUsesRealSchemaColumns` PASS）
- 真实库列解析（live `aegisdrive-mysql:3307`）：
  `DESCRIBE v2x_reputation` 无 `last_event_at`/`updated_at`；修复后两个 SELECT
  （9 列 / 7 列）只读执行 exit 0，列解析通过。
- 行路径实证（隔离测试库 `aegisdrive-rm2-mysql:33308`，种子行 rm2-test-veh-01）：
  两个修复后 SELECT 均返回正确列值；种子行已清理。
- Docker 集成：重建 `aegisdrive-cloud-api-go:latest`（docker compose build cloud-api）并
  `--force-recreate` 该容器后，`python tools/e2e_no_vehicle_test.py`
  **PASS=19 FAIL=0**（基线为 PASS=18 FAIL=1，`v2x/reputation` 由 FAIL→PASS）。
  `GET /api/v1/v2x/reputation` 由 HTTP 500 → HTTP 200 `{count:0,items:[]}`。

## 5. 变更清单（changed-paths）
- apps/cloud-api-go/internal/http/handlers/trust_events.go        [tracked, committed]
- apps/cloud-api-go/internal/http/handlers/trust_events_test.go   [tracked, committed]
- apps/cloud-api-go/internal/http/handlers/v2x_ops.go             [untracked v292-batch; same-class fix applied+verified, baseline pending]

## 6. 差异记录 / 待办
- 同服务 `opssvc/service.go:383-386` 查询 `score, level, COALESCE(service_status,'')`
  均为真实列，无需改动（任务 FIX 要求 #2 确认项）。
- `healthmatrixsvc/service.go:388` `SELECT COUNT(*) FROM v2x_reputation` 无列引用问题。
- 运行中栈 cloud-api 实际端口为 **8000**（e2e `BASE=http://127.0.0.1:8000`；任务/记忆早前记 8001 为旧值，以运行栈为准）。
- e2e 用 `python`（3.14，stdlib only）运行——`uv run` 因 python314.dll 与 uv python 冲突、`python3` 因 msys64 的 _hashlib 损坏均不可用，已如实记录。
- 未创建任何 hermes-verify-* 脚本；未改迁移表结构（up33 为权威，符合硬边界）。

## 7. 附录
- 本目录：metadata.json / git-status.txt / commit-range.txt / changed-paths.txt /
  build-command.txt / build-output.txt / test-command.txt / test-output.txt /
  e2e-feature-output.txt / realdb-verify.txt / http-before-after.txt / fix-diff.txt /
  manifest.sha256 / final-report.md
