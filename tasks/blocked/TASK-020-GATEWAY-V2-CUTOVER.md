# TASK: TASK-020 Gateway V2 系统验收与受控切换

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | BLOCKED |
| commit | NONE |
| cr | CR-004 |
| 能力切片 | gateway-runtime / ota / digital-key / v2x / evidence / console |
| base_commit | TASK-019 accepted commit |
| max_remediation_rounds | 2 |

## 任务目标

完成 fresh-clone、compose、三域 E2E、攻击矩阵、崩溃恢复、AAOS 展示验收；形成是否替换旧 Gateway 的审计结论。

## 允许修改

```text
infra/docker/**（Gateway V2 profile）
scripts/verification/aegistrust_gateway_v2/system.ps1
tests/contracts/gateway_v2/**
evidence/current/TASK-020-GATEWAY-V2-CUTOVER/**
docs/audit/**（只写本任务审计报告）
```

## 禁止修改

旧 Gateway 删除、docs/baseline、能力状态、协议契约；这些需要验收后独立治理/收敛任务。

## 验收命令

```text
powershell -File scripts/verification/aegistrust_gateway_v2/system.ps1
docker compose -f infra/docker/docker-compose.aegisdrive-final.yml --profile gateway-v2 config
```

## 必须产生的证据

fresh clone、build、三域闭环、攻击矩阵、crash/retry、chain receipt、AAOS 截图、性能数据、changed-paths、manifest.sha256。

## 提交条件

TASK-013..019 ACCEPTED；全部系统门禁 PASS；独立审计 AUDIT_PASSED。

## 审计要求

逐项回答 RM2 最终验收问题；未满足不得更新为 ACCEPTED 或删除旧 Gateway。

## 停止条件

max_remediation_rounds = 2。
