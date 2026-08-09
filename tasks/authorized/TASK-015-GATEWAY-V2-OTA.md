# TASK: TASK-015 Gateway V2 OTA 三 Gate 完整流程

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IMPLEMENTED_VERIFIED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED |
| final_status | ACCEPTED |
| commit | de0a70d |
| cr | CR-004 |
| 能力切片 | ota/ota-install-flow |
| base_commit | 988897c |
| max_remediation_rounds | 2 |

## 任务目标

实现 Gate A Permit 消费、Gate B accept recheck、Gate C first irreversible recheck、manifest/chunk/CEK/
AES-GCM/hash/A-B slot/attestation，并证明两个 revoke race 均 DENY。

## 允许修改

```text
apps/aegistrust-gateway-go/internal/ota/**
apps/aegistrust-gateway-go/internal/vehicle/**
apps/cloud-api-go/internal/http/handlers/gateway_v2_ota.go
scripts/verification/aegistrust_gateway_v2/ota.ps1
evidence/current/TASK-015-GATEWAY-V2-OTA/**
```

## 禁止修改

DK、V2X、旧 Gateway、公共协议（除任务包另批）、基线/政策。

## 验收命令

```text
go test ./apps/aegistrust-gateway-go/internal/ota/... -count=1
powershell -File scripts/verification/aegistrust_gateway_v2/ota.ps1
```

## 必须产生的证据

正向闭环、permit 后 revoke、accept 后 revoke、tag/hash/chunk/slot 负向、崩溃恢复、changed-paths、manifest.sha256。

## 提交条件

前置任务 ACCEPTED + 全 PASS。

## 审计要求

确认首次不可逆步骤前真实 Gate C；请求体不能指定 Cloud URL/token/private-key path。

## 停止条件

max_remediation_rounds = 2。

## 释放记录

TASK-014 已于 `988897c` ACCEPTED，证据位于
`evidence/current/TASK-014-GATEWAY-V2-AUTHORITY/20260810T010000Z/`。按前置门禁释放
TASK-015；本任务仍只允许修改 OTA/vehicle 与其验收脚本和证据路径。

## 验收收敛

TASK-015 于 `de0a70d` 提交并通过 OTA 包测试及
`scripts/verification/aegistrust_gateway_v2/ota.ps1`。证据归档于
`evidence/current/TASK-015-GATEWAY-V2-OTA/20260810T013000Z/`，五维状态收敛为
IMPLEMENTED_VERIFIED / VALIDATED / COMMITTED / ACCEPTED。
