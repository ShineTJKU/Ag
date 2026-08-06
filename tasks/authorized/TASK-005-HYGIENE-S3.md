# TASK: TASK-005-HYGIENE-S3 根目录历史文件归档

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | NOT_STARTED |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | NOT_STARTED |
| cr | CR-003 |
| 能力切片 | governance（仓库卫生） |
| base_commit | d732fd7 |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = d732fd7（或当前 HEAD）

## 任务目标

处置矩阵中 SPLIT_TO_TASK 的根目录历史文件归档：

| 组 | 归档目标 |
|----|----------|
| 根一次性脚本/测试（test_*.py、verify_*.py、*_e2e.py、start/stop/status-*.ps1、run_export_*.bat 等） | scripts/deprecated/（有引用价值）或确认删除 |
| 根一次性报告（*_REPORT.md、*_inventory.md、overview.md、DESIGN.md、evidence_mapping.md 等） | docs/reports/root-archive/ |
| 根 misc（1.bin、3DFront.zip、.codebuddy、gw_*.txt、login.json、tmp_*.json 等） | archive/backups/root-archive/ |

原则：**无法判断价值的文件先归档不删除**；每个文件在矩阵中有一行记录。

## 允许修改

```text
docs/reports/root-archive/**、archive/backups/root-archive/**、scripts/deprecated/**
evidence/current/TASK-005-HYGIENE-S3/**
```

## 禁止修改

```text
产品源码
docs/governance/policies/**、docs/baseline/**
```

## 验收命令

```text
# 根目录清单前后对比：归档后根目录不再出现矩阵文件
git status --porcelain | 提取根级路径
# 归档目标文件计数 == 矩阵行数
```

## 必须产生的证据

- 归档清单（每个文件：来源 → 目标）
- 根目录对比快照
- 提交边界：归档 + 删除旧跟踪路径为单一意图提交

## 审计要求

审计 Agent 核对：所有矩阵文件已归档或已说明去向；根目录未残留。
