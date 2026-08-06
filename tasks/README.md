# AegisDrive 任务层（Tasks）

Last updated: 2026-08-06

本目录存放「封闭任务包」：每个任务有唯一基础提交、允许/禁止修改范围、
验收命令与证据要求。实现 Agent 只执行任务包，不自行创造需求。

## 生命周期

```text
authorized/  →  active/  →  completed/
   （已授权待开工）  （实现中/待审计）   （终态：含 result 与证据路径）
                  ↘ blocked/（被命名阻塞项卡住）
```

## 命名规范

```text
TASK-XXX-<CR或能力>-<阶段>-<序号>
例：TASK-002-HYGIENE-S1（WS1 仓库卫生第 1 阶段）
```

## 任务文件内容要求

每个任务文件必须包含（模板见 `templates/TASK-template.md`）：

1. 基础提交（base_commit，完整 sha）
2. 任务目标（可验收，禁止模糊描述）
3. 允许修改（精确路径）
4. 禁止修改（精确路径）
5. 验收命令（可复现原文）
6. 必须产生的证据
7. 提交条件（全 PASS 才提交；失败则 RESULT=FAIL、COMMIT=NONE，保留工作区）

## 任务状态字段（YAML front matter 或表格）

| 字段 | 取值 |
|------|------|
| status | AUTHORIZED / ACTIVE / COMPLETED / FAILED / BLOCKED |
| result | PASS / FAIL / ERROR / BLOCKED / SKIPPED / DISABLED |
| base_commit | 完整 sha |
| candidate_commit | 完整 sha 或 null |
| evidence_path | evidence/current 或 evidence/archive 下的目录 |

## 完成时的动作

1. 证据归档到 `evidence/archive/<任务ID>/<时间戳>/`
2. 任务文件移入 `tasks/completed/`，写入 result 与 next_task（如适用）
3. 更新 `docs/project-management/capabilities.yaml` 与 `PROJECT.yaml`
4. 更新 `docs/project-management/EVIDENCE_INDEX.md`
