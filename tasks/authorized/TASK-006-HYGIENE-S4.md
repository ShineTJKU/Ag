# TASK: TASK-006-HYGIENE-S4 生成物隔离与忽略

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

处置矩阵中 DELETE_AS_GENERATED 组的生成物隔离：

| 组 | 处置 |
|----|------|
| contracts/artifacts/**（dbg.json 等 18 项修改 + build-info 新增） | 移出跟踪（git rm --cached）+ 视需要 .gitignore |
| contracts/cache/** | 同上 |
| src/aegisdrive.egg-info/SOURCES.txt | 移出跟踪 |
| wp9_migrate_run*.txt、soc_wp9_integration*.txt（apps/cloud-workers-go、apps/cloud-api-go 下） | 删除 + 加入忽略规则 |
| reports/screenshots 新增 qt-cockpit png | 移入 artifacts/reports/screenshots/ |
| 评估是否将整个 build/产物目录纳入忽略规则 | 在矩阵中记录决策 |

## 允许修改

```text
.gitignore
contracts/artifacts/**、contracts/cache/**（仅移出跟踪，不修改内容）
src/aegisdrive.egg-info/**
apps/cloud-api-go/*.txt、apps/cloud-workers-go/*.txt（一次性日志）
reports/screenshots/**（移动）
evidence/current/TASK-006-HYGIENE-S4/**
```

## 禁止修改

```text
contracts/contracts/**（源码）、contracts/test/**、contracts/scripts/**
产品源码
docs/governance/policies/**、docs/baseline/**
```

## 验收命令

```text
git status --porcelain | 确认 artifacts/cache/egg-info 前缀不再出现
git check-ignore contracts/artifacts/test 2>/dev/null 或 .gitignore 规则验证
```

## 必须产生的证据

- .gitignore 变更 diff
- git rm --cached 清单与输出
- 删除后 git status 快照
- 截图移动记录

## 审计要求

审计 Agent 核对：无源码被修改；生成物全部移出跟踪或忽略；规则可复现。
