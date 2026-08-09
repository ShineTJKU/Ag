# TASK: TASK-021 Gateway V2 规划与文档建设

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | READY_FOR_AUDIT |
| commit | c9b27930d41352d1c859d29503c385b33ae9b95d |
| cr | CR-004（规划不等于批准实现） |
| 能力切片 | project-management / gateway-v2 |
| base_commit | 5884b966f3afcb6db8f405e8255a217b0a87687e |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 5884b966f3afcb6db8f405e8255a217b0a87687e

## 任务目标

建立 Gateway V2 的项目控制包，使 CR-004、架构设计、需求、任务、里程碑、风险、决策、验收和周度管理
能够双向追溯。不得编写 Gateway 生产代码或提升能力状态。

## 允许修改

```text
docs/project-management/gateway-v2/**
docs/project-management/README.md
docs/project-management/BACKLOG.md
docs/project-management/RISK_REGISTER.md
docs/project-management/DECISION_LOG.md
docs/project-management/STATUS.md
docs/governance/change-requests/CR-004-aegistrust-gateway-v2.md（仅补管理链接）
docs/architecture/aegistrust_gateway_v2_design.md（仅补管理链接）
tasks/blocked/TASK-013-GATEWAY-V2-*.md ... TASK-020-GATEWAY-V2-*.md（仅追溯链接）
tasks/active/TASK-021-GATEWAY-V2-PLANNING.md
evidence/current/TASK-021-GATEWAY-V2-PLANNING/**
```

## 禁止修改

```text
产品源码
docs/baseline/**
docs/governance/policies/**
docs/project-management/PROJECT.yaml
docs/project-management/capabilities.yaml
evidence/archive/**
```

## 验收命令

```text
git diff --check
rg -n "CR-004|TASK-013|TASK-014|TASK-015|TASK-016|TASK-017|TASK-018|TASK-019|TASK-020" docs/project-management/gateway-v2
rg -n "IMPLEMENTED|VALIDATED|ACCEPTED" docs/project-management/gateway-v2/STATUS.md
```

最后一条命令只允许命中状态语义说明，不允许把 Gateway V2 当前状态写成已实现/已验收。

## 必须产生的证据

- 文档清单与 SHA-256
- 链接/ID 追溯检查
- changed-paths
- git diff --check 输出
- 独立审阅清单

## 提交条件

全部文档评审 PASS、追溯无断链、无产品源码改动，才允许提交。

## 审计要求

核对状态诚实性、CR 未批准时任务仍为 BLOCKED、没有把计划当成实现证据。

## 停止条件

max_remediation_rounds = 2。
