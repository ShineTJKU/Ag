# TASK: P4-01 Fresh-DB gate fix — multiStatements in production migration DSN

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（Owner 2026-08-15：P4 real-env acceptance，Fresh DB gate 必须 PASS） |
| implementation_status | COMPLETED |
| validation_status | VALIDATED（2026-08-15：Fresh DB 0→113 PASS；Existing DB 102→113 PASS；build/vet/tests exit=0） |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED（待独立审计） |
| final_status | COMMITTED |
| commit | （集成后填写） |
| cr | 无新 CR：P4 acceptance gate 修复（运行期缺陷，非治理变更） |
| 能力切片 | migrations / runtime |
| base_commit | 607e6956（P3 done） |
| max_remediation_rounds | 2 |

## 任务目标（可验收）

修复 Fresh DB 迁移门禁失败：生产迁移入口（cmd/migrate、cloud-api 启动、
aegis-db-migrate.ps1）经 config.parseDatabaseURL 生成的 go-sql-driver DSN
缺少 `multiStatements=true`，而历史迁移 up96（不可改写，registry 铁律 #1）
在同一 db.Exec 中执行两条 CREATE TABLE → Fresh DB 从零迁移在 up96 失败。

修复：parseDatabaseURL 输出 DSN 追加 `multiStatements=true`（与集成测试
DSN 一致；up97 为单语句误报，无需处理）。

## 允许修改

```text
- apps/cloud-api-go/internal/config/config.go（parseDatabaseURL 追加 multiStatements=true）
- apps/cloud-api-go/internal/config/config_rm2_test.go（新增 DSN 回归测试）
- evidence/current/TASK-P4-01/
```

## 禁止修改

```text
- up96.go / up97.go 等历史迁移源码（registry 铁律 #1：不重写）
- docs/baseline/**、docs/governance/policies/**；公共接口契约；其他测试
- evidence/archive/**、tasks/completed/**
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./internal/config/ ./cmd/migrate/
cd apps/cloud-api-go && go test ./internal/config/ ./internal/infrastructure/migrations/ -count=1
# Fresh DB gate（真实 MySQL 33308）：
#   DROP+CREATE aegisdrive_p4_fresh → DATABASE_URL=…33308/aegisdrive_p4_fresh → go run ./cmd/migrate
#   → 103 applied, max version 113, 186 tables
# Existing DB gate（真实 MySQL 33308）：
#   DATABASE_URL=…33308/aegisdrive_migdrift_220042（pre-110，102 applied）→ go run ./cmd/migrate
#   → forward-only 103..113 applied，max version 113
```
全部退出码 0 为 PASS。

## 必须产生的证据

验收输出 + 退出码；changed-paths；manifest.sha256（evidence/current/TASK-P4-01/）。

## 提交条件

全部 PASS → VALIDATED + COMMITTED；失败 → REJECTED + 修复轮次（max=2）。

## 审计要求

独立重放：Fresh DB 与 Existing DB 迁移门禁；确认未改任何历史迁移源码；
DSN 变更仅追加 multiStatements=true（不改变其余参数）。

## 停止条件

max_remediation_rounds = 2。超限 → 根因报告 → 新 CR/ADR。
