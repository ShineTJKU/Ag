# TASK: TASK-018 Gateway V2 Evidence/Anchor/Settlement/Transition 闭环

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IMPLEMENTED_VERIFIED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED |
| final_status | ACCEPTED |
| commit | 0cbeea1 |
| cr | CR-004 |
| 能力切片 | evidence-chain/evidence-policy |
| base_commit | fb42230 |
| max_remediation_rounds | 2 |

## 任务目标

实现本地 canonical evidence/hash chain/outbox，Cloud 幂等接收，真实 anchor 状态回读，operation 与
settlement/transition 关联；断网和崩溃不得丢失或重复产生业务执行。

## 允许修改

```text
apps/aegistrust-gateway-go/internal/evidence/**
apps/aegistrust-gateway-go/internal/operation/**
apps/cloud-api-go/internal/http/handlers/gateway_v2_evidence.go
apps/cloud-workers-go/internal/settlement/**（仅 Gateway V2 adapter）
scripts/verification/aegistrust_gateway_v2/evidence.ps1
evidence/current/TASK-018-GATEWAY-V2-EVIDENCE/**
```

## 禁止修改

证据既有格式、合约、release gate、旧 Gateway、基线/政策，除非另行 CR。

## 验收命令

```text
go test ./apps/aegistrust-gateway-go/internal/evidence/... ./apps/aegistrust-gateway-go/internal/operation/... -count=1
powershell -File scripts/verification/aegistrust_gateway_v2/evidence.ps1
```

## 必须产生的证据

hash chain、断网 outbox、重复 ACK、假 receipt/wrong chain/root、settlement 幂等、三域 next-auth 变化、manifest.sha256。

## 审计要求

确认 ANCHORED/SETTLED/TRANSITIONED 均由权威回执驱动，UI/文件存在不构成终局。

## 停止条件

max_remediation_rounds = 2。

## 释放记录

TASK-017 已于 `fb42230` ACCEPTED，证据位于
`evidence/current/TASK-017-GATEWAY-V2-V2X/20260810T023000Z/`。按前置门禁释放
TASK-018；本任务仍只允许修改 evidence/operation 与指定 Gateway V2 adapter 路径。

## 验收收敛

TASK-018 于 `0cbeea1` 提交并通过 evidence/operation 包测试及
`scripts/verification/aegistrust_gateway_v2/evidence.ps1`。证据归档于
`evidence/current/TASK-018-GATEWAY-V2-EVIDENCE/20260810T030000Z/`，五维状态收敛为
IMPLEMENTED_VERIFIED / VALIDATED / COMMITTED / ACCEPTED。
