# TASK: RM2-04P Production TypedAuthorization Wiring（P1）


> **2026-08-13 状态对齐（代码事实）**：main: authorityruntime/{prod,adapters,capability_adapter,control_adapter,eligibility_adapter,ecu_target_binding_gate}.go + production_wiring 集成测试；NewProductionRuntime 生产组合根（handlers.go:97）。implementation/validation 按 main HEAD 证据更新；acceptance 保持 NOT_REVIEWED，待独立审计。
## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | COMPLETED |
| cr | RM2_06C_DEPENDENCY_REMEDIATION（A+） |
| 能力切片 | authorization/typed-production |
| base_commit | <RM2-04 + RM2-03A + RM2-05A COMMITTED 后 HEAD> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = <RM2-04 HEAD（2af04f3/6004002/a0a2bd5）+ RM2-03A + RM2-05A>

## 任务目标（A+ 裁决 #5/#8/#9；RM2-D2 §33-36）

**结论上限: `PRODUCTION TYPED AUTHZ = WIRED`**

职责（仅此，禁止 UI/Projection/Panorama）：
```text
真实业务入口（OTA/DK/V2X handler）
→ AuthorityRuntime.AuthorizeTyped()
→ production adapters（identity/binding/eligibility/capability/trust/risk/control）
→ persisted decision（authorization_decisions 表）
→ AuthoritySnapshot（authority_snapshots 表）
→ reason code → 返回业务 handler
```
硬约束：
- **禁止 mock/default-ALLOW fallback**：AuthorizeTyped 硬要求而某正式端口未实现 → 结果 BLOCKED(DEPENDENCY_UNAVAILABLE)，不得 DefaultControl=VALID/DefaultEligibility=ACTIVE/Risk=LOW
- Control/Binding 先接现有身份/绑定表（CURRENT profile，G3 不等 KERI）
- Eligibility=RM2-03A port、Risk=RM2-05A port、Capability=RM2-06 SQLCapabilityAdapter
- 不得复制第二套 AuthorizeTyped（防双入口语义漂移）

## 允许修改

```text
apps/cloud-api-go/internal/**（authorization host、handlers 接线、adapter 装配）
apps/cloud-workers-go/internal/authorityruntime/**（adapter）
tools/e2e_typed_authz_production_test.py（新增）
evidence/rm2/rm2-04p/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、依赖版本、构建配置
UI / Projection / API-v2 全景（RM2-11 范围）
```

## 验收命令

```text
cd apps/cloud-api-go && go build ./... && go test ./internal/authorization/... ./internal/authorityruntime/... -count=1
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_typed_authz_production_test.py   # 全 PASS（经生产 handler 触发 AuthorizeTyped；决策+snapshot 落库；缺失端口→BLOCKED）
# 回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-04p/<ts>/：git/build/tests/api.txt（live handler→AuthorizeTyped 状态码与 reason code）/
  db.txt（authorization_decisions + authority_snapshots 落库）/ negative-tests.txt（缺失端口→BLOCKED）/
  production-callers.md / final-report.md / manifest.sha256

## 提交条件

- 全 PASS + 决策/snapshot 落库 + 缺失端口 BLOCKED 实证 → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：无 mock fallback；AuthorizeTyped 从生产 handler 可达；决策持久化；
未建 UI/Projection。

## 停止条件

max_remediation_rounds = 2。
