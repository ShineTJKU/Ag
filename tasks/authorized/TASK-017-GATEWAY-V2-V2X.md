# TASK: TASK-017 Gateway V2 V2X Pseudonym/Candidate 流程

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
| 能力切片 | v2x/v2x-policy |
| base_commit | TASK-016 accepted commit |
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
