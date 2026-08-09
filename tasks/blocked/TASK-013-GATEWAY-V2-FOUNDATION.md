# TASK: TASK-013 AegisTrust Gateway V2 协议与服务骨架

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
| 能力切片 | gateway-runtime/protocol-contract |
| base_commit | 5884b966f3afcb6db8f405e8255a217b0a87687e |
| max_remediation_rounds | 2 |

## 阻塞项

CR-004 已 AUTHORIZED；等待治理授权提交产生，以该提交冻结本任务 base commit 后移入 `tasks/authorized/`。

## 任务目标

建立 `packages/authorityprotocol` 与 `apps/aegistrust-gateway-go`；实现 SignedOperationEnvelope、
AuthorityPermit、Presentation 类型、operation 状态机、SQLite journal、live/ready，全部 fail-closed。

## 允许修改

```text
packages/authorityprotocol/**
apps/aegistrust-gateway-go/**
scripts/verification/aegistrust_gateway_v2/foundation.ps1
evidence/current/TASK-013-GATEWAY-V2-FOUNDATION/**
```

## 禁止修改

```text
docs/baseline/**
docs/governance/policies/**
旧 Gateway 源码
Cloud API / OTA / DK / V2X 业务实现
```

## 验收命令

```text
go test ./packages/authorityprotocol/... -count=1
go test ./apps/aegistrust-gateway-go/... -count=1
powershell -File scripts/verification/aegistrust_gateway_v2/foundation.ps1
```

## 必须产生的证据

测试输出、状态机非法迁移、nonce replay、SQLite crash recovery、默认配置 fail-closed、changed-paths、manifest.sha256。

## 提交条件

全部 PASS 且 CR-004 AUTHORIZED 后允许提交。

## 审计要求

独立重放；确认没有 default ALLOW/grant/key，旧 Gateway 未修改。

## 停止条件

max_remediation_rounds = 2。
