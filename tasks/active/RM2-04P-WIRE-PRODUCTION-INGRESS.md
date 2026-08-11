# TASK: RM2-04P-WIRE TypedAuthorization Production Business-Ingress Wiring（P0）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2_04P_WIRE_PRODUCTION_INGRESS.md（P0） |
| 能力切片 | authorization/production-ingress |
| 授权 | **开发授权 = YES（P0：真实业务 HTTP 入口接入 AuthorizationHost）** |
| migration | 通常无新迁移（复用 authorization_decisions / authority_snapshot） |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-11 后 HEAD>

## 任务目标（RM2_04P_WIRE_PRODUCTION_INGRESS §4/§6）

**结论上限: `TYPED AUTHORIZATION PRODUCTION BUSINESS-INGRESS = PRODUCTION-WIRED`（三域真实 HTTP 入口全部经 AuthorizationHost，无 bypass）**

### 背景
AuthorizationHost 已构造+注入（handlers.go:97）+ 集成测试直连 PASS（8/0），但**真实 OTA/DK/V2X HTTP 业务 handler 从未调用**。本卡只修这一件事。

### 必须完成
1. **OTA**：真实业务 HTTP handler 在产生不可逆业务副作用前调用 `AuthorizationHost.Authorize`；
   DENY/FREEZE/BLOCKED → fail-closed，禁止继续生成 permit/grant/task/执行命令
2. **Digital Key**：真实 issue/unlock/control/offline-use 入口调用同一 TypedAuthorization 权威
3. **V2X**：真实 allocation/publish/confirm 入口经过 TypedAuthorization；
   candidate/reputation policy 保留为 V2X domain policy
4. **operation_id 贯穿**：由现有生产操作链带入，禁止 handler 另造
5. **真实落库**：decision / authority snapshot / reason code 按 RM2-04 语义写
   authorization_decisions / authority_snapshot
6. **不复制判断**：handler 只调 AuthorityRuntime/AuthorizationHost，不复制
   Control/Eligibility/Capability/Trust/Risk 逻辑
7. **依赖缺失 fail-closed**：缺 mandatory authority dependency → BLOCKED/DENY，
   禁默认 ACTIVE/LOW_RISK/ALLOW
8. **Action Mapping**（§5）：POST OTA→OTA_*、POST DK→DK_*、POST V2X→V2X_*；
   纯查询端点（GET /operations/{id}、/audit-bundle、/projection/state）不污染

### 验证矩阵（真实 HTTP 测试，httptest/实际 route，禁直接调 host.Authorize）
- ALLOW → 200
- CAPABILITY_SUSPENDED → DENY（业务表无新副作用）
- ELIGIBILITY_REVOKED → DENY
- CONTROL_FORKED → FREEZE
- AuthorizationHost 不可用 → BLOCKED
- **破坏性证明（§6）**：ACTIVE → 真 HTTP ALLOW → Settlement → Transition → N+1 SUSPENDED
  → 同类型真 HTTP 请求 → DENY → 业务表/命令表无新不可逆副作用
- **anti-bypass**：生产 caller 扫描所有受管理 mutation handler，证明零绕过

## 允许修改

```text
apps/cloud-api-go/internal/http/handlers/ota*.go（授权接线，限本卡）
apps/cloud-api-go/internal/http/handlers/digital_key*.go（授权接线）
apps/cloud-api-go/internal/http/handlers/v2x*.go（授权接线）
apps/cloud-api-go/internal/http/router.go（若需 route 标注）
apps/cloud-api-go/internal/http/handlers/*_wiring_integration_test.go（新增真实 HTTP 测试）
tools/e2e_authorization_ingress_test.py（新增验收脚本）
evidence/rm2/rm2-04p-wire/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
authorityruntime 核心（Runtime/AuthorizationHost/Adapters）——handler 只调用，不改权威
Capability/Eligibility/Trust/Risk 判断逻辑（不复制、不新增）
纯查询端点（不加授权门禁）
已有 e2e 脚本参数（新增文件除外）
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go vet ./...
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_authorization_ingress_test.py  # 全 PASS：
#   ALLOW/200、SUSPENDED→DENY、REVOKED→DENY、FORKED→FREEZE、Host不可用→BLOCKED
#   破坏性证明（N+1 SUSPENDED 后同类型请求 DENY + 无副作用）
#   anti-bypass 扫描（零绕过）
#   回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-04p-wire/<ts>/：git/build/tests/e2e.txt / matrix.txt（5 场景）/
  destructive-proof.txt（N+1 后 DENY）/ anti-bypass.txt（caller 扫描）/ action-mapping.md /
  production-callers.md / final-report.md / manifest.sha256

## 提交条件

- 全 PASS + 破坏性证明 + anti-bypass 零绕过 + 三域接线 → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：真实 HTTP 链（router→handler→AuthorizationHost）；三域接线；
破坏性证明；anti-bypass 零绕过；无 authority 逻辑复制；查询端点未污染。

## 停止条件

max_remediation_rounds = 2。
