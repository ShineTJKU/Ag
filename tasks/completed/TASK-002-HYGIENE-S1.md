# TASK: TASK-002-HYGIENE-S1 根目录工作树分类（WS1）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | VALIDATED |
| integration_status | COMMITTED |
| acceptance_status | NOT_REVIEWED |
| commit | 80765a9 |
| final_status | READY_FOR_COMMIT |
| cr | CR-003 |
| 能力切片 | governance（仓库卫生） |
| base_commit | d732fd7 |
| max_remediation_rounds | 2 |

> 集成记录（2026-08-06）：分类产物已提交（80765a9），独立审计待排期。执行记录：只读分类完成，处置矩阵与快照在
> `evidence/current/TASK-002-HYGIENE-S1/20260806T223000Z/`（14 删除组 +
> 9 修改组 + 11 新增组，100% 覆盖，无 unknown-origin）。后续任务
> TASK-004/005/006/012 已生成。未执行任何 git 索引/内容操作。

## 基础提交

BASE_COMMIT = d732fd7

## 任务目标

对应 BACKLOG PM-001 / R-001。对当前工作树中数千个未审阅删除与修改完成
**分类**，产出「工作树处置矩阵」。本任务**只分类，不修复**。

产物：

1. `git status` 全量快照（分域统计）
2. 处置矩阵：每个路径或路径组 → 唯一处置
3. 分类结论记录（每组的依据）
4. 多个可独立处理的最小后续任务（不是一个大清理提交）

## 处置枚举（每组只能取其一）

```text
KEEP_FOR_REVIEW       保留待审计（既有开发，未验证）
RESTORE               恢复（确认误删/误改）
ARCHIVE               归档（不属于源码但需保留）
DELETE_AS_GENERATED   清除（构建/运行生成物，不应跟踪）
SPLIT_TO_TASK         拆分为独立任务（来源明确但需处理）
BLOCKED_UNKNOWN_ORIGIN 来源不明，标记阻塞待查
```

## 允许修改

```text
tasks/（本任务文件 + 生成的后续任务文件）
docs/audit/（仅新增分类报告）
docs/project-management/BACKLOG.md（PM-001 状态更新）
evidence/current/TASK-002-HYGIENE-S1/**
```

## 禁止修改

```text
git index（禁止 git add/git rm/git restore/checkout 等任何索引或内容操作）
产品源码（不重写、不补测试、不修复）
docs/governance/policies/**
docs/baseline/**
任何"顺手"行为：顺手重写代码、顺手补测试、顺手提交全部修改、
把来源不明的修改标记为有效实现、仅因文件看起来没用就删除
```

## 验收命令

```text
git status --porcelain > evidence/current/TASK-002-HYGIENE-S1/git-status.txt
git diff --name-status HEAD >> evidence/current/TASK-002-HYGIENE-S1/git-status.txt
# 报告必须覆盖 git-status.txt 中每一组路径，无未分类组
# 验收期间禁止任何 git 索引操作
```

## 必须产生的证据

- git-status.txt 全量快照
- 处置矩阵（路径组 / 变更类型 / 来源 / 是否需要 / 处置决定 / 后续任务）
- changed-paths.txt 分组统计
- 后续任务清单（每个 SPLIT_TO_TASK 组至少一个任务文件）

## 提交条件

- 分类覆盖 100% 路径组 → validation_status = VALIDATED
- 有任何未分类路径组 → FAIL，COMMIT = NONE
- 产生任何 git index 变更 → FAIL（直接判定越界）
- 后续任务：生成任务文件即可，不提交（各任务独立提交）

## 审计要求

审计 Agent 核对：git index 未被触碰；每类路径有依据；矩阵与快照计数一致；
无顺手修复。

## 停止条件

max_remediation_rounds = 2。分类不收敛时输出根因报告。
