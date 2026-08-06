# TASK: TASK-001-GOVFRAMEWORK 治理框架落地

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED（待提交后独立审计） |
| final_status | READY_FOR_COMMIT |
| commit | null |
| cr | CR-002 |
| 能力切片 | governance（元能力） |
| base_commit | d732fd7 |
| max_remediation_rounds | 2 |

> 状态说明：执行与预验收已完成（本文件列出的验收命令全部 PASS，证据在
> `evidence/current/TASK-001-GOVFRAMEWORK/`）。尚未生成治理集成提交，故
> `integration_status = NOT_COMMITTED`、`final_status = READY_FOR_COMMIT`。
> 集成提交生成并经 CR-002-POST-INTEGRATION-AUDIT 复核后，本任务移入
> `tasks/completed/`，状态更新为 ACCEPTED 并记录 commit 哈希。

## 基础提交

BASE_COMMIT = d732fd7（wp10 提交，2026-08-06）

## 任务目标

按 CR-002 建立六层治理体系：

1. 基线层：docs/baseline/README.md（受控索引，声明权威源与边界）
2. 治理层：docs/governance/（policies / change-requests / decisions / audits）
3. 状态层：docs/project-management/PROJECT.yaml + capabilities.yaml（机器可读）
4. 任务层：tasks/（生命周期目录 + 模板 + P0 封闭任务包）
5. 证据层：evidence/（规范 + manifest 模板 + current/archive 目录）
6. 根级 AGENTS.md（Agent 操作规则）

## 允许修改

```text
docs/governance/**
docs/baseline/**
docs/project-management/PROJECT.yaml
docs/project-management/capabilities.yaml
docs/project-management/STATUS.md
docs/project-management/BACKLOG.md
docs/project-management/DECISION_LOG.md
docs/PROJECT_STRUCTURE.md
INDEX.md
AGENTS.md
tasks/**
evidence/**
```

## 禁止修改

```text
产品源码（apps/ cockpit-runtime/ contracts/ packages/ src/ tests/）
docs/protocols/**、docs/architecture/**（基线权威文档）
infra/**、configs/**、scripts/**
contracts/artifacts/**
任何 *.env / *.pem / *.key
evidence/archive/**（历史证据）
```

## 验收命令

```text
# YAML 语法校验
python -c "import yaml,sys; [yaml.safe_load(open(f,encoding='utf-8')) for f in
['docs/project-management/PROJECT.yaml','docs/project-management/capabilities.yaml']]; print('YAML OK')"

# 结构校验
Test-Path docs/governance/policies/operating-policies.md
Test-Path docs/governance/policies/boundary-contract.md
Test-Path docs/governance/policies/acceptance-evidence.md
Test-Path docs/governance/change-requests/README.md
Test-Path docs/governance/change-requests/CR-001-evidence-merkle-migration.md
Test-Path docs/governance/change-requests/CR-002-governance-framework.md
Test-Path docs/governance/decisions/README.md
Test-Path docs/governance/audits/README.md
Test-Path docs/baseline/README.md
Test-Path tasks/README.md
Test-Path tasks/templates/TASK-template.md
Test-Path evidence/README.md
Test-Path evidence/templates/evidence-manifest.json
Test-Path AGENTS.md
Test-Path docs/audit/2026-08-06_governance_framework_audit.md

# 路径一致性：capabilities.yaml 的 total 与实际叶子数一致（期望 27）
```

## 必须产生的证据

- 本任务文件（含状态更新）
- YAML 校验输出
- 结构校验输出
- 审计报告（docs/audit/2026-08-06_governance_framework_audit.md）
- changed-paths 清单

## 提交条件

- 全部验收 PASS → RESULT = PASS，提交为单一 chore(governance) 提交
- 任一失败 → RESULT = FAIL，COMMIT = NONE

## 审计要求

审计 Agent 核对：新建路径是否都在允许范围内；capabilities.yaml 叶子计数与
summary.total 一致（27）；无产品源码被改动；证据目录已建。
