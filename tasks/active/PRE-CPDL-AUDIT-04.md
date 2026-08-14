# TASK: PRE-CPDL-AUDIT-04 修复操作审计 actor 归属

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户任务书 TASK-04） |
| implementation_status | NOT_STARTED |
| validation_status | NOT_STARTED |
| integration_status | NOT_STARTED |
| acceptance_status | NOT_REVIEWED |

## 背景（Phase 1 链 O 审计）

- writeOperatorAudit（digital_key_ops.go:377-386）不写 actor_id/actor_username → 审计行 actor 恒 NULL
- 22+ 个手写 SQL audit call site（auth.go:510、digital_key_authorizations.go:122/255、evidence.go:124/375、governance.go 6 处、governance_extra.go 2 处、ota_extra.go 5 处、runtime.go:747、vehicle.go:299）
- 部分 audit 写失败静默吞（fire-and-forget）
- DK 离线 issue/reconcile 双路径零审计写入

## Worktree

- 路径: `C:\Users\29170\Desktop\AegisDrive-wt-audit`
- 分支: `pre-cpdl-audit-actor`
- BASE: `bc9bae87`（canonical）

## 允许修改

- `apps/cloud-api-go/internal/application/operatoraudit/**`（新增统一 Audit Writer 包，或等价位置）
- `apps/cloud-api-go/internal/http/handlers/*.go`（audit call sites）
- `apps/cloud-api-go/internal/http/middleware/*`（仅读取 principal context）
- `apps/cloud-api-go/internal/infrastructure/migrations/`（如需 actor 列）
- 相关 audit 集成测试

## 禁止

- 禁止修改 KERI 语义 / Evidence 链 / Settlement
- 尽量不碰 router.go（除非确实需读 principal context）
- 禁止自己解析第二遍 JWT（必须复用 Auth middleware 已放 context 的 principal）
- 禁止改 CLOSED_LOOP 链

## 核心设计

```go
AuditPrincipal
    ActorID
    ActorUsername
    ActorType   // USER | SERVICE | WORKER | SYSTEM

AuditEntry
    Action
    Status
    TargetType
    TargetID
    Reason
    RequestPath
    OperationID (if available)
```

**后台 worker ≠ 假装某个管理员**——worker 必须写 `service:v2x-worker` 等 ActorType，不能冒充用户。

## 实施步骤

1. 新增统一 Audit Writer（operatoraudit 包），从 Auth middleware context 提取 principal（复用 GetClaims，不重解析 JWT）
2. 迁移第一批高危 call sites：DK request decision / DK grant revoke / DK authorization revoke / OTA publish/revoke/campaign action / V2X trusted/rejected/mark-risk / Governance entity register/revoke / Governance authorize/revoke（KERI recovery 等 TASK-02 完成后补）
3. actor_id/actor_username 必须真实写入；actor_type 区分 USER/SERVICE/WORKER/SYSTEM
4. 审计失败策略：低风险 telemetry audit 可 best-effort；**高危治理 mutation 审计不能静默吞错**——DB 内 mutation 尽量同事务；链上动作 AUDIT REQUESTED → SUCCEEDED/FAILED
5. DK 离线 issue/reconcile 补审计写入（含 actor）

## 硬验收

```sql
SELECT actor_id, actor_username FROM operator_audit_logs
WHERE action IN ('digital_key.request.decided','digital_key.grant.revoked',...)
-- 新产生的高危动作 actor 不得为 NULL
```

## 共享测试规则（Wave-1）

**real-DB integration tests 串行执行**：共用 aegisdrive_rm2_test，禁止与其他 worktree 并行跑 resetSchema 套件。

## 验收命令

```go
go build ./...
go vet ./internal/...
go test -p 1 -tags=integration -count=1 -run "TestAuditActor|TestOperatorAudit" ./internal/...
（串行，单独 DB schema 复位后执行）
```

## 输出

- AuditPrincipal/AuditEntry 设计
- changed paths
- call site 迁移清单（before/after）
- tests + 输出
- remaining gaps
- 证据归档 evidence/current/PRE-CPDL-AUDIT-04/<ts>/

## 治理约束（主计划 §统一治理约束）

- 保护 CLOSED_LOOP 链
- 不碰 CPDL、不碰 KERI 语义、不碰 TASK-05+
