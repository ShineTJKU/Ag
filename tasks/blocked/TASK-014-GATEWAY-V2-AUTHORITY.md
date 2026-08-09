# TASK: TASK-014 Gateway V2 AegisTrust Authority/KERI 接线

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
| 能力切片 | identity-authz/gateway-identity |
| base_commit | TASK-013 accepted commit |
| max_remediation_rounds | 2 |

## 任务目标

Cloud AuthorizeTyped 签发 AuthorityPermit；Gateway 验证 signer、operation、key-state sequence、binding version、
capability epoch、expiry；接 KERI ControlState，旧 key/fork/stale 全部 fail-closed。

## 允许修改

```text
packages/authorityprotocol/**
apps/aegistrust-gateway-go/internal/authority/**
apps/cloud-api-go/internal/authorityruntime/**
apps/cloud-api-go/internal/http/handlers/gateway_v2_authority.go
services/keri-verifier/**（仅 API 对接）
scripts/verification/aegistrust_gateway_v2/authority.ps1
evidence/current/TASK-014-GATEWAY-V2-AUTHORITY/**
```

## 禁止修改

旧 Gateway、业务 domain engine、基线/政策、依赖版本（CR-004 未列明者）。

## 验收命令

```text
go test ./apps/cloud-api-go/internal/authorityruntime/... -count=1
go test ./apps/aegistrust-gateway-go/internal/authority/... -count=1
powershell -File scripts/verification/aegistrust_gateway_v2/authority.ps1
```

## 必须产生的证据

rotation/fork/recovery、stale seq/epoch、binding clone、permit tamper/expiry/replay、production callers、manifest.sha256。

## 提交条件

TASK-013 ACCEPTED + CR-004 AUTHORIZED + 全 PASS。

## 审计要求

确认 `key_state_sequence`/`capability_epoch` 非固定 0，KERI/Authority 不可用时无 ALLOW。

## 停止条件

max_remediation_rounds = 2。
