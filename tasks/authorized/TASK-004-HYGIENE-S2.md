# TASK: TASK-004-HYGIENE-S2 已迁移组确认与清理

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

BASE_COMMIT = d732fd7（或 TASK-002 分类确认后的当前 HEAD）

## 任务目标

TASK-002 处置矩阵中标记 ARCHIVE / DELETE_AS_GENERATED 的已迁移/生成组执行
**确认删除**，前提是迁移目标已核验一致：

| 组 | 迁移目标 | 前置核验 |
|----|----------|----------|
| _release_snapshot/** | archive/release-snapshots/ | 目录存在 ✓ |
| AegisDrive_UI_References/** | references/ui/ | 目录存在 ✓ |
| apps/gateway-cpp、apps/qt-cockpit、apps/vehicle-simulator | cockpit-runtime/ | 抽样文件哈希比对一致后执行 |
| outputs/**、deliverables/** | artifacts/outputs/、docs/deliverables/ | 目录存在 ✓ |
| .trae/**、.tmp_research_paper_writing_skills/**、.workbuddy/** | 本地/临时 | 磁盘已不存在，直接确认 |
| scripts/ 一次性脚本 | scripts/deprecated/ | 按 INDEX.md 记录 |

## 允许修改

```text
git index（仅限执行本任务列出的 git rm 确认删除，且每步先 `git status` 快照）
scripts/deprecated/**（如需补归档）
evidence/current/TASK-004-HYGIENE-S2/**
```

## 禁止修改

```text
产品源码内容（不重写、不修改）
docs/governance/policies/**
docs/baseline/**
contracts/artifacts/**（留给 TASK-006）
未列入本任务矩阵的任何路径
```

## 验收命令

```text
# 删除前：迁移目标抽样哈希比对（如 apps/gateway-cpp/src/main.cpp vs cockpit-runtime/gateway-cpp/src/main.cpp）
git rm -r --cached --dry-run _release_snapshot AegisDrive_UI_References apps/gateway-cpp apps/qt-cockpit apps/vehicle-simulator outputs deliverables
# 删除后：git status 中上述前缀不再出现
```

## 必须产生的证据

- 抽样哈希比对输出（迁移组）
- 每步 git rm 命令与输出
- 删除后 git status 快照
- changed-paths.txt

## 提交条件

- 全部核验通过且目标前缀清零 → VALIDATED，允许提交
- 任一迁移组无法核验 → 该组回退为 BLOCKED_UNKNOWN_ORIGIN，不删除

## 审计要求

审计 Agent 核对：只删矩阵列出的路径；迁移目标存在；无源码内容修改。
