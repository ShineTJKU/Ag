# TASK: TASK-013 AegisTrust Gateway V2 协议与服务骨架

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | ACCEPTED |
| final_status | ACCEPTED |
| commit | 6a2820b |
| cr | CR-004 |
| 能力切片 | gateway-runtime/protocol-contract |
| base_commit | e5b3fffbd54fb3f20764ce156796ba4303935356 |
| max_remediation_rounds | 2 |

## 授权与前置条件

CR-004 已 AUTHORIZED；治理提交 `c9b2793` 与证据提交 `e5b3fff` 已生成。本任务以
`e5b3fffbd54fb3f20764ce156796ba4303935356` 为唯一基础提交，已于 `6a2820b` 完成，
并经 `evidence/current/TASK-013-GATEWAY-V2-FOUNDATION/20260810T003332Z/` 独立重放通过。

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
