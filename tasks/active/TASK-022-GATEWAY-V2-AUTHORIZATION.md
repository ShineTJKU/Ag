# TASK: TASK-022 Gateway V2 治理授权与首任务释放

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | READY_FOR_AUDIT |
| commit | c9b27930d41352d1c859d29503c385b33ae9b95d / evidence e5b3fffbd54fb3f20764ce156796ba4303935356 |
| cr | CR-004 |
| 能力切片 | project-management / gateway-v2-authorization |
| base_commit | d266b54c5ae00fe9981f348f4418728d358f2943 |
| max_remediation_rounds | 2 |

## 授权来源

2026-08-09 Product Owner 明确要求规划/收敛 Agent 自行规划、自行授权并按既定项目路径执行。

## 任务目标

正式授权 CR-004，记录授权范围、理由和约束；批准 TASK-013..020 的任务范围，但只释放 TASK-013，
后续任务继续等待前序 ACCEPTED。不得编写产品代码或提升产品能力状态。

## 允许修改

```text
docs/architecture/aegistrust_gateway_v2_design.md（仅状态）
docs/governance/change-requests/CR-004-aegistrust-gateway-v2.md
docs/governance/change-requests/README.md
docs/project-management/README.md
docs/project-management/BACKLOG.md
docs/project-management/DECISION_LOG.md
docs/project-management/RISK_REGISTER.md
docs/project-management/STATUS.md
docs/project-management/gateway-v2/**
tasks/active/TASK-021-GATEWAY-V2-PLANNING.md（仅状态）
tasks/active/TASK-022-GATEWAY-V2-AUTHORIZATION.md
tasks/blocked/TASK-013-GATEWAY-V2-FOUNDATION.md
tasks/blocked/TASK-014-GATEWAY-V2-AUTHORITY.md
tasks/blocked/TASK-015-GATEWAY-V2-OTA.md
tasks/blocked/TASK-016-GATEWAY-V2-DIGITALKEY.md
tasks/blocked/TASK-017-GATEWAY-V2-V2X.md
tasks/blocked/TASK-018-GATEWAY-V2-EVIDENCE.md
tasks/blocked/TASK-019-GATEWAY-V2-AAOS.md
tasks/blocked/TASK-020-GATEWAY-V2-CUTOVER.md
tasks/authorized/TASK-013-GATEWAY-V2-FOUNDATION.md
evidence/current/TASK-022-GATEWAY-V2-AUTHORIZATION/**
```

## 禁止修改

```text
产品源码
docs/baseline/**
docs/governance/policies/**
docs/project-management/PROJECT.yaml
docs/project-management/capabilities.yaml
evidence/archive/**
tasks/completed/**
```

## 验收命令

```text
git diff --cached --check
rg -n "AUTHORIZED|RATIFIED|NOT_STARTED|BLOCKED" docs/governance/change-requests/CR-004-aegistrust-gateway-v2.md docs/project-management/gateway-v2 tasks
git status --short -- apps packages services cockpit-runtime
```

全仓库 `git diff --check` 仍由本任务外的
`apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` 尾部空行阻塞；本任务不得修改该文件，
因此以允许路径检查作为授权提交门禁，并在证据中保留全仓库结果。

## 必须产生的证据

- 授权记录和理由
- 状态/追溯检查输出
- changed-paths
- git diff --check 输出
- 产品源码目录状态快照
- manifest.sha256

## 提交条件

CR 决策状态为 RATIFIED、实现状态仍为 NOT_STARTED、TASK-013 之外的实现任务继续 BLOCKED、
没有本任务引入的产品源码修改，才允许治理提交。

## 审计要求

独立核对授权来源、边界、任务顺序和状态真实性。本授权不等于产品验收。

## 停止条件

max_remediation_rounds = 2。
