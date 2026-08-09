# TASK: TASK-014 Gateway V2 AegisTrust Authority/KERI 接线

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IMPLEMENTED_VERIFIED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED |
| final_status | ACCEPTED |
| commit | 988897c |
| cr | CR-004 |
| 能力切片 | identity-authz/gateway-identity |
| base_commit | 6a2820b73020ee885337383d4081caf91dce7c7f |
| max_remediation_rounds | 2 |

## 任务目标

Cloud AuthorizeTyped 签发 AuthorityPermit；Gateway 验证 signer、operation、key-state sequence、binding version、
capability epoch、expiry；接 KERI ControlState，旧 key/fork/stale 全部 fail-closed。

## 允许修改

```text
packages/authorityprotocol/**
apps/aegistrust-gateway-go/internal/authority/**
apps/aegistrust-gateway-go/internal/config/**（KERI verifier endpoint 配置）
apps/aegistrust-gateway-go/internal/service/**（接入 permit 验证与消费）
apps/aegistrust-gateway-go/internal/journal/**（持久化 permit replay/consumption）
apps/cloud-api-go/internal/authorityruntime/**
apps/cloud-api-go/go.mod（复用公共 authorityprotocol 类型）
apps/cloud-api-go/internal/http/handlers/gateway_v2_authority.go
services/keri-verifier/**（仅 API 对接）
scripts/verification/aegistrust_gateway_v2/authority.ps1
evidence/current/TASK-014-GATEWAY-V2-AUTHORITY/**
```

## 释放记录

TASK-013 已于 `6a2820b` 提交并经独立证据重放接受。按 Product Owner
2026-08-10“继续做到交付”的明确指令，释放 TASK-014；新增的 service/journal
路径仅用于把 Authority/KERI gate 接入已存在的 Foundation，不扩大 CR-004 的产品边界。

## 验收收敛

TASK-014 于 `988897c` 提交并通过 Cloud AuthorityRuntime、Gateway authority/service
及 `scripts/verification/aegistrust_gateway_v2/authority.ps1`。证据归档于
`evidence/current/TASK-014-GATEWAY-V2-AUTHORITY/20260810T010000Z/`，因此五维状态
收敛为 IMPLEMENTED_VERIFIED / VALIDATED / COMMITTED / ACCEPTED。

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
