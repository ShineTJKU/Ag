# TASK: RM2-06C-A OTA Capability Feedback Component Closure

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | RM2_06C_DEPENDENCY_REMEDIATION（A+） |
| 能力切片 | ota/capability-feedback-component |
| base_commit | <RM2-06 HEAD: 3d8d03f/43b0950 之后> |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 43b0950（RM2-06 CapabilityEpoch productionization 提交）

## 任务目标（RM2-D2 §19-20、§57 组件级；A+ 裁决 06C-A）

**结论上限: `OTA CAPABILITY FEEDBACK COMPONENT = CLOSED`（不得称生产闭环）**

范围严格限定为真实组件反馈回路（real MySQL、无手工 SQL、production implementation 非 mock）：
```text
真实 Settlement → Transition → CAS → CapabilityEpoch N→N+1 → CapabilityPort.Resolve() → 读 N+1
```
必须验证：
1. duplicate settlement 不推进两次（UNIQUE source_settlement_id 约束生效）
2. stale expected_epoch → CONFLICT（CAS 拒绝）
3. SUSPENDED / REVOKED 被 CapabilityPort 正确解析
4. crash/retry 幂等（重放不二次推进）
5. 读侧 = statefeedback.CapabilityReader 或等价真实组件（非 mock）

## 允许修改

```text
apps/cloud-workers-go/internal/settlement/**（测试）
apps/cloud-workers-go/internal/transitionexec/**（测试）
apps/cloud-workers-go/internal/statefeedback/**（测试/接线）
apps/cloud-workers-go/internal/authorityruntime/**（OTA adapter）
tools/e2e_ota_capability_component_test.py（新增）
evidence/rm2/rm2-06c-a/**
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、已有 e2e 脚本参数（新增文件除外）、依赖版本、构建配置
生产 AuthorizeTyped host（= RM2-04P 范围，不越界）
```

## 验收命令

```text
cd apps/cloud-workers-go && go build ./... && go test ./internal/settlement/... ./internal/transitionexec/... ./internal/statefeedback/... -count=1
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_ota_capability_component_test.py   # 全 PASS（含 5 项负向）
# 回归：python tools/e2e_no_vehicle_test.py 19/0
```

## 必须产生的证据

- evidence/rm2/rm2-06c-a/<ts>/：git/build/tests/db-before-after.txt（epoch records+heads）/
  negative-tests.txt（duplicate settlement / stale CAS / SUSPENDED/REVOKED 解析 / crash 幂等）/
  production-callers.md / final-report.md / manifest.sha256

## 提交条件

- 全 PASS + 5 项负向实证 + 结论上限为组件级 → VALIDATED → COMMITTED

## 审计要求

审计 Agent 重放：无手工 SQL；duplicate settlement 不推进两次；读侧真实组件；
报告未宣称生产闭环（结论上限遵守）。

## 停止条件

max_remediation_rounds = 2。
