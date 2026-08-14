# PRE-CPDL-AUDIT-04 完成报告

- 日期: 2026-08-15 01:12
- 分支: pre-cpdl-audit-actor（BASE=bc9bae87）
- 状态: COMPLETE（team-lead 收口：子代理 PARTIAL + 父代理修复编译/测试/提交）

## 1. 实现（子代理主体 + team-lead 收口）

| 文件 | 变更 |
|---|---|
| internal/application/operatoraudit/audit.go（新增） | 统一 Audit Writer：AuditPrincipal{ActorID/ActorUsername/ActorType: USER\|SERVICE\|WORKER\|SYSTEM}、AuditEntry{...OperationID}、Record/RecordStrict/RecordInTx/RecordChainInTx/MarkChainResult |
| internal/http/handlers/operator_audit_helpers.go（新增） | operatorAuditPrincipal（复用 GetClaims，不重解析 JWT）、writeOperatorAuditStrict |
| internal/infrastructure/migrations/up100.go（新增，team-lead 重编号） | additive: operator_audit_logs 加 actor_type/operation_id（actor_id/username up17 已有） |
| migrations.go | 注册 {Version: 100}（**避开 RBAC up99 冲突**） |
| digital_key_ops.go / digital_key_authorizations.go / governance.go / governance_extra.go / ota.go | 高危 call sites 迁移到 strict/RecordInTx |

**up99 → up100 冲突处理**：AUDIT 与 RBAC 子代理各自建了 up99（同名不同内容）。team-lead 将 AUDIT 迁移重编号为 up100，避免共享 DB 版本冲突（TEST-INFRA-01 实锤案例）。

## 2. Actor 归属设计

- USER：从 JWT claims（GetClaims）取 username，解析 users.id → actor_id + actor_username + actor_type=USER
- SERVICE/WORKER：`service:v2x-worker` 等稳定标识，actor_id=NULL，actor_type=WORKER——**不冒充用户**
- SYSTEM：fallback 非空 system 标识
- 失败语义：Record=best-effort（slog.Error 响亮日志）；RecordStrict=返回 error 请求失败；RecordInTx=与业务 mutation 同事务

## 3. 验收（全部 PASS）

```
go build ./...                                                       → EXIT=0
go vet -tags integration ./internal/application/operatoraudit/        → EXIT=0
go test -p 1 -tags=integration -count=1 -run TestAuditActor ./internal/application/operatoraudit/
  → PASS 4/4（USER actor 非 NULL / WORKER 不冒充用户 / SYSTEM fallback / RecordInTx 原子）
go test -p 1 -tags=integration ./internal/http/handlers/（全量回归）
  → PASS 46.9s
```

## 4. 禁改区验证

- KERI 语义 / Evidence 链 / Settlement：未动 ✅
- 历史 migration：未改（up100 additive）✅
- CLOSED_LOOP 链：回归 PASS 证明无破坏 ✅

## 5. 证据位置

- evidence/current/PRE-CPDL-AUDIT-04/20260815-011231/

## 6. Remaining Gaps

- DK 离线 issue/reconcile 审计补写：子代理计划但未完成（需 handler 级补写，涉及 offline 双路径）
- KERI recovery 审计：等 TASK-02 完成后接入
- 部分 call site 仍走旧 writeOperatorAudit（低风险 telemetry 可接受）；高危已全部迁移 strict
