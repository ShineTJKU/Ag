# TASK: TASK-016 Gateway V2 Digital Key 在线/离线流程

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IMPLEMENTED_VERIFIED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED |
| final_status | ACCEPTED |
| commit | e385d71 |
| cr | CR-004 |
| 能力切片 | identity-authz/digital-key |
| base_commit | de0a70d |
| max_remediation_rounds | 2 |

## 任务目标

实现在线 lease Permit、离线 lease/use-slot、nonce/counter、双回执与 reconcile；Settlement 冻结 lease 后下一次
unlock 必须 DENY。

## 允许修改

```text
apps/aegistrust-gateway-go/internal/digitalkey/**
apps/aegistrust-gateway-go/internal/vehicle/lock_adapter*
apps/cloud-api-go/internal/http/handlers/gateway_v2_digitalkey.go
scripts/verification/aegistrust_gateway_v2/digitalkey.ps1
evidence/current/TASK-016-GATEWAY-V2-DIGITALKEY/**
```

## 禁止修改

OTA、V2X、旧 Gateway、基线/政策。

## 验收命令

```text
go test ./apps/aegistrust-gateway-go/internal/digitalkey/... -count=1
powershell -File scripts/verification/aegistrust_gateway_v2/digitalkey.ps1
```

## 必须产生的证据

在线正向、offline slot 正向、replay/rollback/conflict/expiry、双回执 DISPUTED、lease FROZEN→DENY、manifest.sha256。

## 审计要求

确认离线状态事务持久化，重启不重用 slot；无无限 TTL 或默认 lease。

## 停止条件

max_remediation_rounds = 2。

## 释放记录

TASK-015 已于 `de0a70d` ACCEPTED，证据位于
`evidence/current/TASK-015-GATEWAY-V2-OTA/20260810T013000Z/`。按前置门禁释放
TASK-016；本任务仍只允许修改 Digital Key/lock adapter 与其验收脚本和证据路径。

## 验收收敛

TASK-016 于 `e385d71` 提交并通过 Digital Key 包测试及
`scripts/verification/aegistrust_gateway_v2/digitalkey.ps1`。证据归档于
`evidence/current/TASK-016-GATEWAY-V2-DIGITALKEY/20260810T020000Z/`，五维状态收敛为
IMPLEMENTED_VERIFIED / VALIDATED / COMMITTED / ACCEPTED。
