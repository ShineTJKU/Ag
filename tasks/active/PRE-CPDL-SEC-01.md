# TASK: PRE-CPDL-SEC-01 /api/v2 安全边界整改

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户任务书 TASK-01） |
| implementation_status | COMPLETE（2026-08-15） |
| validation_status | PASS（负向测试 5/5 + 全量 handlers 集成 + build 0） |
| integration_status | VERIFIED（合法读兼容，TestAPIV2Projection PASS） |
| acceptance_status | **ACCEPTED**（canonical = bc9bae87，2026-08-15 冻结；用户确认不再改动） |

## 目标

封闭 `/api/v2` 安全边界（当前 Auth 组外，匿名可 POST control/events）+ KERI verifier :8600 暴露核查。
**不做 KERI 语义整改**（那是 TASK-02）；不碰 CPDL。

## 允许修改路径

- `apps/cloud-api-go/internal/http/router.go`
- `apps/cloud-api-go/internal/http/middleware/*`
- `apps/cloud-api-go/internal/http/handlers/api_v2_projection.go`
- `apps/cloud-api-go/internal/http/handlers/*_test.go`（新增负向测试）
- `infra/nginx/conf.d/*`（若 KERI :8600 暴露需收缩，仅网络层）
- `infra/docker/docker-compose.*`（若需限制 KERI 服务网络）

## 禁止

- 禁止只在前端隐藏接口
- 禁止 CORS 当认证
- 禁止"有 JWT 就允许提交任意 KERI event"
- 禁止返回 200 后在 handler 里静默拒绝
- 禁止自造第四套认证协议（必须复用 JWT/RequirePermission/GatewaySignature/typed auth 之一）
- 禁止改 KEL 语义 / 标 verified / 动 control_states 数据语义（TASK-02 范围）
- 禁止修改 CLOSED_LOOP 链

## 任务步骤

1. 枚举 router.go:342-367 全部 /api/v2 路由 → 分类 READ_ONLY_CONSOLE / INTERNAL_CONTROL_MUTATION / OTHER
2. 读接口纳入现有 middleware.Auth
3. POST /api/v2/control/events：核查现有 service identity / typed authorization / GatewaySignature 机制，复用最窄兼容机制；不允许变成"任意登录用户可投递控制事件"
4. 核查 keri-verifier-go :8600 部署暴露面（docker/nginx），外部可达则收缩内部网络或加服务认证
5. 负向集成测试：未授权请求对 control_events / control_states / governance_subject_projection 零副作用
6. 现有合法读行为保持兼容

## 验收命令

```text
go test ./internal/http/... -run TestV2SecurityBoundary -v
# 期望：anonymous GET /api/v2/subjects/x/governance → 401
#       anonymous POST /api/v2/control/events → 401/403
#       unauthorized control write 零行副作用
```

## 输出

- changed paths
- route matrix before/after
- tests + 输出
- security boundary evidence（DB 前后对比：unauthorized 请求零副作用）
- remaining blockers
- 证据归档 evidence/current/PRE-CPDL-SEC-01/<ts>/

## Remaining Gap（TASK-02 必读，防遗忘）

**`JWT + identity:control` 对 `POST /api/v2/control/events` 只是 SEC-01 临时止血，不是最终 KERI ingress 安全模型。**

- 当前语义：拥有 `identity:control` 后台权限的管理员可直接提交控制事件（handler 仍无条件 verified=1 直写 control_events + projection）
- **TASK-02 必须改造**：authenticated internal/service ingress → KERI verifier → KEL commit → derived control state
- **硬约束**：human/admin permission 永远不足以制造 verified KERI state；必须经过 KERI 密码学验证
- SEC-01 不解除本 gap；TASK-02 完成前，/api/v2/control/events 的 verified=1 直写仍存在（已被权限门限制，但未根除）

## 治理约束（主计划 §统一治理约束）
