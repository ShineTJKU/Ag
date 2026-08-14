# PRE-CPDL-SEC-01 完成报告：/api/v2 安全边界整改

- 日期: 2026-08-15 00:17
- 分支: feature/rm2-01b-keri-go
- 状态: **COMPLETE（验收 PASS）**

## 1. 问题（Phase 1 审计证实）

- `/api/v2` 组（router.go:342-367）注册在 `middleware.Auth` 组之外，**匿名可达**
- `POST /api/v2/control/events` 可匿名投递 KERI 控制事件（写 control_events + eager projection）
- 6 条读接口（governance/capabilities/eligibility/authorizations/operations/audit-bundle/control-subjects）匿名可读

## 2. Route Matrix（before → after）

| Route | Method | Before | After |
|---|---|---|---|
| /api/v2/control/events | POST | 匿名可达 | **JWT + RequirePermission("identity:control")** |
| /api/v2/control/subjects/{id} | GET | 匿名可达 | **JWT** |
| /api/v2/subjects/{id}/governance | GET | 匿名可达 | **JWT** |
| /api/v2/subjects/{id}/capabilities | GET | 匿名可达 | **JWT** |
| /api/v2/subjects/{id}/eligibility | GET | 匿名可达 | **JWT** |
| /api/v2/authorizations/{id} | GET | 匿名可达 | **JWT** |
| /api/v2/operations/{operation_id} | GET | 匿名可达 | **JWT** |
| /api/v2/operations/{id}/audit-bundle | GET | 匿名可达 | **JWT** |

## 3. 实现（复用现有安全机制，未自造）

| 文件 | 变更 |
|---|---|
| internal/http/router.go:348-370 | /api/v2 组加 `r.Use(middleware.Auth(...))`；control/events 加 `RequirePermission("identity:control")` |
| internal/infrastructure/migrations/up98.go（新增） | **唯一**引入 identity:control 的 migration：幂等 INSERT IGNORE permission + admin role 绑定 |
| internal/http/handlers/pre_cpdl_sec01_integration_test.go（新增） | 负向集成测试（5 子测试） |
| internal/http/handlers/api_v2_projection_integration_test.go | 更新为与生产一致的安全边界（Auth + token） |

**migration 不可变性**：历史 migration（up22）**未修改**——`identity:control` 只由新增的 up98 引入。
- 新库从 1 跑到 98：up98 INSERT IGNORE 得到权限 + admin 绑定 ✅
- 存量库 97→98：up98 幂等补丁得到同一权限 ✅
- 不重写 migration 历史 ✅

**机制复用**：`middleware.Auth`（JWT，auth.go:28）+ `RequirePermission`（auth.go:76）——未造第四套认证协议。

## 4. KERI verifier :8600 暴露核查

- compose：`ports: - "127.0.0.1:8600:8600"`（仅本机回环）✅
- nginx：无 keri 反代（无外部暴露路径）✅
- **结论：外部不可达，现状安全，无需修改**

## 5. 验收结果（全部 PASS）

```
go test -p 1 -tags=integration -run "TestV2SecurityBoundary|TestAPIV2Projection" ./internal/http/handlers/
```

| 断言 | 结果 |
|---|---|
| anonymous GET 7 条读接口 → 401 | ✅ PASS |
| anonymous POST control/events → 401 | ✅ PASS |
| anonymous write 后 control_events/control_states/governance_subject_projection 零行 | ✅ PASS |
| 有 JWT 无 identity:control → 403 + 零副作用 | ✅ PASS |
| 有 JWT + identity:control → 200 + control_events 1 行 | ✅ PASS |
| 合法读在认证后可达（不误伤） | ✅ PASS |
| 全量 handlers 集成测试（含回归） | ✅ PASS（43s） |
| go build ./... | ✅ PASS |

## 6. 证据位置

- `evidence/current/PRE-CPDL-SEC-01/20260815-001709/`
  - test_output.txt（命令 + 输出 + 退出码）
  - build_output.txt
  - timestamp.txt

## 7. Remaining Gap（SEC-01 containment 语义，TASK-02 必读）

**`JWT + identity:control` 对 `POST /api/v2/control/events` 只是 PRE-CPDL SEC-01 临时止血，不是最终 KERI 控制权威模型。**

- ⚠️ 拥有 `identity:control` 的管理员当前仍可直接提交控制事件（handler 无条件 verified=1 直写 control_events + governance_subject_projection）
- **TASK-02（KERI-TRUTH）将**：从该 Cloud API handler 移除直接 trusted-state mutation，路由控制事件经真实 KERI verifier → KEL commit → derived control state
- **硬约束**：human/admin permission **永远不足以制造 verified KERI state**；必须经过 KERI 密码学验证
- SEC-01 的贡献 = 把匿名/普通用户挡在门外（止血）；TASK-02 的贡献 = 根除"权限即验证"（治本）

TASK-01 完成，可放行 TASK-02（KERI-TRUTH）/ TASK-03（RBAC）/ TASK-04（AUDIT-ACTOR），但 02/03/04 必须以本 commit 为 canonical parent 开 worktree。
