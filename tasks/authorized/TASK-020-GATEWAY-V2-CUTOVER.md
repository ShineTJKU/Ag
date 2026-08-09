# TASK: TASK-020 Gateway V2 系统验收与受控切换

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IMPLEMENTED_VERIFIED |
| validation_status | VALIDATED_WITH_EXTERNAL_SKIPS |
| integration_status | NOT_COMMITTED |
| acceptance_status | BLOCKED |
| final_status | BLOCKED |
| commit | 9e206c1 |
| cr | CR-004 |
| 能力切片 | gateway-runtime / ota / digital-key / v2x / evidence / console |
| base_commit | ae89892 |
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

## 释放记录

TASK-019 已于 `ae89892` ACCEPTED，证据位于
`evidence/current/TASK-019-GATEWAY-V2-AAOS/20260810T033000Z/`。按前置门禁释放
TASK-020；Android APK 构建环境限制已在 TASK-019 证据中保留，系统门禁不得将其
改写为 PASS。

## 系统审计收敛

TASK-020 的实现与系统脚本提交为 `9e206c1`。审计证据位于
`evidence/current/TASK-020-GATEWAY-V2-CUTOVER/20260810T040000Z/`，结果为
`AUDIT_PASSED_WITH_LIMITATIONS`：Go 域、攻击契约、fresh archive 和 compose
config 通过；Android Gradle/emulator、live compose E2E、性能和 Docker build
仍为外部环境 SKIPPED/TIMEOUT。因此不得更新为 ACCEPTED，不得切换或删除旧 Gateway。
