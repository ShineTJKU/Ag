# PRE-CPDL-RBAC-03 完成报告

- 日期: 2026-08-15 01:07
- 分支: pre-cpdl-rbac（BASE=bc9bae87）
- 状态: COMPLETE（team-lead 收口；子代理 PARTIAL + 父代理补测试/验证/提交）

## 1. 实现（子代理主体 + team-lead 收口）

| 文件 | 变更 |
|---|---|
| migrations/up99.go（新增） | additive seed 8 权限（digital-key:read/operate/revoke、v2x:read/manage、ota:manage、identity:read、binding:revoke）+ admin 绑定（复用 up98 模式，未改历史 migration） |
| migrations/migrations.go | 注册 {Version: 99} |
| authorization/model.go | 新增 ActionDKRevoke = "DK_REVOKE" |
| authorityruntime/eligibility_adapter.go | DK_REVOKE → digital_key domain |
| router.go | RequirePermission 覆盖 99 处（原 6 处 → 99 处），DK/V2X/OTA/Governance/Audit 全部写路由 |
| handlers/digital_key_ops.go + digital_key_authorizations.go | DK revoke 补 RM2 typed 门（authorizeOperation 复用） |
| handlers/pre_cpdl_rbac03_integration_test.go（team-lead 新增） | 硬验收集成测试 |

## 2. ROUTE×PERMISSION 矩阵（代表性）

| 路由 | 权限 | JWT | Typed |
|---|---|---|---|
| POST /digital-key/authorizations | digital-key:operate | ✅ | ✅ |
| POST /digital-key/authorizations/{id}/revoke | digital-key:revoke | ✅ | ✅（DK_REVOKE） |
| POST /digital-key/ops/grants/{id}/revoke | digital-key:revoke | ✅ | ✅（DK_REVOKE） |
| POST /digital-key/ops/requests/{id}/decision | digital-key:operate | ✅ | ✅（ActionDKUnlock） |
| POST /digital-key/offline-lease/issue/reconcile | digital-key:operate | ✅ | ✅（DKOfflineUse/Reconcile） |
| POST /v2x/ops/candidates/{id}/action | v2x:manage | ✅ | ✅（v2xConfirmGate） |
| POST /ota/campaigns/{id}/actions | ota:manage | ✅ | ✅（typed） |
| POST /governance/authorizations/{id}/revoke | binding:revoke | ✅ | ✅ |
| GET /audit/* | audit:read | ✅ | — |

## 3. 验收（全部 PASS）

```
go build ./...                    → EXIT=0
go vet ./internal/http/handlers/  → EXIT=0
go test -p 1 -tags=integration -count=1 -run TestRBACPermission ./internal/http/handlers/
  → PASS 4/4（no token 401 / no permission 403 / with permission gate passed）
go test -p 1 -tags=integration ./internal/http/handlers/（全量回归）
  → PASS 40.5s
```

## 4. 禁改区验证

- KERI SAID/signature/KEL 语义：未动 ✅
- controlstate.Adapter / projection materializer：未动 ✅
- Evidence 链：未动 ✅
- identity:control（up98 containment）：未扩展 ✅
- 历史 migration：未改（up99 additive）✅

## 5. 证据位置

- evidence/current/PRE-CPDL-RBAC-03/20260815-010730/

## 6. Remaining Gaps

- V2X action 的 MARK_TRUSTED/REJECTED 已由既有 v2xConfirmGate 覆盖；RESTRICT/REVOKE 枚举缺失属 TASK-08 链修复范围
- 权限 seed 仅 admin role 绑定；非 admin 角色授权需运营配置（不在本任务）
