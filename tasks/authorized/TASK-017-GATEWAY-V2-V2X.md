# TASK: TASK-017 Gateway V2 V2X Pseudonym/Candidate 流程

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IMPLEMENTED_VERIFIED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED |
| final_status | ACCEPTED |
| commit | fb42230 |
| cr | CR-004 |
| 能力切片 | v2x/v2x-policy |
| base_commit | e385d71 |
| max_remediation_rounds | 2 |

## 任务目标

实现 allocation/pseudonym/epoch/counter/freshness/location/rate 验证、独立 observation 去重、可信权重 candidate，
以及 Settlement LOWER_TRUST 后下一次评估变权重。

## 允许修改

```text
apps/aegistrust-gateway-go/internal/v2x/**
apps/cloud-api-go/internal/http/handlers/gateway_v2_v2x.go
scripts/verification/aegistrust_gateway_v2/v2x.ps1
evidence/current/TASK-017-GATEWAY-V2-V2X/**
```

## 禁止修改

OTA、DK、旧 Gateway、基线/政策。

## 验收命令

```text
go test ./apps/aegistrust-gateway-go/internal/v2x/... -count=1
powershell -File scripts/verification/aegistrust_gateway_v2/v2x.ps1
```

## 必须产生的证据

单源 candidate、多源确认、伪造 support_count/sender_trusted 无效、counter replay、allocation stale、trust transition、manifest.sha256。

## 审计要求

确认每个 supporter 来自独立已验签 observation，调用者不能直接提交 quorum 结论。

## 停止条件

max_remediation_rounds = 2。

## 释放记录

TASK-016 已于 `e385d71` ACCEPTED，证据位于
`evidence/current/TASK-016-GATEWAY-V2-DIGITALKEY/20260810T020000Z/`。按前置门禁释放
TASK-017；本任务仍只允许修改 V2X 与其验收脚本和证据路径。

## 验收收敛

TASK-017 于 `fb42230` 提交并通过 V2X 包测试及
`scripts/verification/aegistrust_gateway_v2/v2x.ps1`。证据归档于
`evidence/current/TASK-017-GATEWAY-V2-V2X/20260810T023000Z/`，五维状态收敛为
IMPLEMENTED_VERIFIED / VALIDATED / COMMITTED / ACCEPTED。
