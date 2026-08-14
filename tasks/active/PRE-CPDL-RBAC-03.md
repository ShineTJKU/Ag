# TASK: PRE-CPDL-RBAC-03 高危写接口权限整改

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户任务书 TASK-03） |
| implementation_status | NOT_STARTED |
| validation_status | NOT_STARTED |
| integration_status | NOT_STARTED |
| acceptance_status | NOT_REVIEWED |

## 背景（Phase 1 审计）

- 写操作仅 JWT 无 RequirePermission：DK online/revoke、V2X action、OTA campaign actions、Governance、audit 读
- DK revoke 部分路径连 RM2 typed authorization 门都没有
- 三层分离目标：**JWT=谁 / RequirePermission=人能不能做 / RM2 typed auth=目标业务是否允许**

## Worktree

- 路径: `C:\Users\29170\Desktop\AegisDrive-wt-rbac`
- 分支: `pre-cpdl-rbac`
- BASE: `bc9bae87`（canonical）

## 允许修改

- `apps/cloud-api-go/internal/http/router.go`
- `apps/cloud-api-go/internal/http/middleware/auth*`
- `apps/cloud-api-go/internal/infrastructure/migrations/`（权限 seed）
- `apps/cloud-api-go/internal/http/handlers/*_test.go`（权限集成测试）
- DK / OTA / V2X / Governance / Audit read 路由

## 禁止

- 禁止修改 KERI SAID/signature/KEL/state semantics
- 禁止修改 controlstate.Adapter / projection materializer
- 禁止改 Evidence 链
- 禁止把 `identity:control` 解释成"管理员可制造 KERI 控制事件"（那是 TASK-02 containment，完成后可能退役）
- 禁止自造 permission 体系（先查现有命名/seed，能复用就复用）

## 实施步骤

1. 先检查现有 permission seed（migrations.go up22 + 现有 6 路由 RequirePermission 模式）
2. 建立最终 permission taxonomy（参考）：`digital-key:operate/revoke`、`v2x:manage`、`ota:manage/publish/revoke`、`identity:read/recover`、`governance:manage`、`binding:revoke`、`audit:read`（以现有命名为准）
3. 重点路由：/digital-key/ops/*、/digital-key/authorizations/*/revoke、/governance/*、/v2x/ops/candidates/*/action、/ota/campaigns/*/actions、/api/v2 sensitive reads/writes
4. 每条 action 输出：ROUTE / JWT? / PERMISSION? / TYPED AUTH? / MUTATION? / AUDIT?
5. 对缺 typed authorization 门的 DK revoke 双路径：补 RM2 typed 门（复用 authorization_ingress.go 机制）
6. migration：新增权限点（additive，不修改历史 migration）+ admin/role 绑定

## 硬验收

每个高危 action：

```text
no JWT → 401
JWT no permission → 403
permission + policy deny → fail closed
permission + business authorization → success
```

## 共享测试规则（Wave-1）

**real-DB integration tests 串行执行**：共用 aegisdrive_rm2_test，禁止与其他 worktree 并行跑 resetSchema 套件。

## 验收命令

```go
go build ./...
go vet ./internal/http/...
go test -p 1 -tags=integration -count=1 -run "TestRBAC|TestPermission" ./internal/http/handlers/
（串行，单独 DB schema 复位后执行）
```

## 输出

- ROUTE×PERMISSION×TYPED-AUTH matrix（before/after）
- changed paths
- migration paths
- tests + 输出
- remaining gaps
- 证据归档 evidence/current/PRE-CPDL-RBAC-03/<ts>/

## 治理约束（主计划 §统一治理约束）

- 保护 CLOSED_LOOP 链
- 不碰 CPDL、不碰 KERI 语义、不碰 TASK-05+
