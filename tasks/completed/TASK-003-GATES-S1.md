# TASK: TASK-003-GATES-S1 自动治理门禁（WS2）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED |
| commit | 2d54878 |
| final_status | READY_FOR_COMMIT |
| cr | NONE（验收门禁定义不变，仅执行） |
| 能力切片 | verification（governance-validators） |
| base_commit | d732fd7 |
| max_remediation_rounds | 2 |

> 集成记录（2026-08-06）：门禁已提交（2d54878），独立审计待排期。执行记录：tools/governance/ 六脚本实现并验证。正面用例
> 5/5 PASS（exit 0）；负面用例三个（active 任务 ACCEPTED、manifest 哈希
> 不匹配+PASS 无输出、能力状态矛盾）均 FAIL（exit 1），无 ERROR/BLOCKED。
> 证据在 `evidence/current/TASK-003-GATES-S1/20260806T231500Z/`。

## 基础提交

BASE_COMMIT = d732fd7

## 任务目标

把关键治理规则从"Agent 阅读文档"变成"可执行检查"。实现
`tools/governance/` 下的自动门禁，fail-closed。

## 允许修改

```text
tools/governance/**
docs/project-management/EVIDENCE_INDEX.md（由门禁产出填充）
docs/project-management/STATUS.md（门禁状态段）
evidence/current/TASK-003-GATES-S1/**
```

## 禁止修改

```text
产品源码
docs/verification/release_gate_checklist.md（门禁定义不可改，除非另走 CR）
docs/governance/policies/**
docs/baseline/**
```

## 交付物

```text
tools/governance/
├── validate_project_state.py      # 项目状态一致性
├── validate_task_package.py       # 任务包完整性
├── validate_change_scope.py       # 修改范围越界检测（git diff）
├── validate_evidence_manifest.py  # 证据 manifest 完整性/哈希
├── validate_capability_trace.py   # 能力追踪字段完备性
└── generate_governance_report.py  # 汇总报告
```

### 必须校验的规则

项目状态一致性：

```text
TASK 完成但 acceptance PASS 且 integration NOT_COMMITTED 而 final READY_FOR_COMMIT → 允许
（当前迁移期状态；最终态校验：）
TASK ACTIVE 但 acceptance PASS → FAIL
CR APPLIED 但没有 integration_commit → FAIL
能力 ACCEPTED 但没有 evidence_path → FAIL
能力 VALIDATED 但测试记录不存在 → FAIL
项目 gate 前进但前置能力未 ACCEPTED → FAIL
```

修改范围（任务包声明 allowed_paths/forbidden_paths/base_commit/expected_parent/
max_commit_count，工具按 git diff 判定越界）。

证据完整性：

```text
manifest 是否覆盖全部正式证据文件
SHA-256 是否一致
是否存在 manifest 未列出的结果文件
metadata 与 git 状态是否一致
PASS 是否有对应成功命令及退出码
FAIL 是否保留失败输出
是否使用固定字符串伪造工具输出
```

能力追踪：每个能力至少关联 requirements / architecture / implementation_paths /
test_cases / evidence_paths / acceptance_decision，缺一项不能进入 ACCEPTED。

### Fail-closed 语义

```text
validator crash → ERROR（退出码 2，不算 PASS）
missing dependency → BLOCKED（退出码 3）
missing evidence → FAIL（退出码 1）
全部通过 → PASS（退出码 0）
```

## 验收命令

```text
python tools/governance/validate_project_state.py     # 期望当前状态 PASS
python tools/governance/validate_task_package.py
python tools/governance/validate_change_scope.py
python tools/governance/validate_evidence_manifest.py
python tools/governance/validate_capability_trace.py
python tools/governance/generate_governance_report.py
# 全部脚本必须可独立运行；任一 crash 即 FAIL
```

## 必须产生的证据

- 每个验证器的运行输出与退出码
- 负面用例：构造一个违规输入（如 ACCEPTED 无证据）确认返回 FAIL
- generate_governance_report.py 的汇总输出

## 提交条件

- 六脚本全部可运行且负面用例能 FAIL → VALIDATED
- 任一脚本 crash 或负面用例返回 PASS → FAIL

## 审计要求

审计 Agent 独立运行全部脚本与负面用例，比对退出码；核对没有修改产品源码。
