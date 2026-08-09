# Gateway V2 Weekly Review

## 会前输入

- 当前 `STATUS.md`、WBS、RTM 缺口。
- CR/ADR/任务状态变化。
- 新 evidence/current 路径与验收结果。
- Critical/High RAID 项。
- changed-paths 与 base commit。

## 固定议程

1. 状态真实性：计划、实现、验证、集成、接受是否分离。
2. Gate：当前 Gate 的进入/退出条件与缺口。
3. RTM：新增需求是否有任务、测试、证据目标。
4. 任务：允许路径、前置、修复轮次、下一 base commit。
5. 风险：Critical/High 风险、owner、触发器、缓解是否有效。
6. 决策：新公共边界是否进入 CR/ADR。
7. 展示：本周 demo 能展示什么，明确不能宣称什么。
8. 下周：最多三个可验证结果，不使用模糊“继续开发”。

## 周报模板

```markdown
# Gateway V2 Weekly Review — YYYY-MM-DD

## Outcome
- Gate: Gx — PASS/FAIL/ERROR/BLOCKED
- Active task: TASK-xxx
- Accepted this week: none / IDs + evidence

## Evidence added
- path / command / result

## Blockers
- ID / owner / next action / due trigger

## Risks changed
- ID / old→new / reason

## Decisions required
- question / options / recommendation / decision owner

## Demo truth
- Can show:
- Cannot claim:

## Next three verifiable outcomes
1.
2.
3.
```

## 会后动作

- 更新 STATUS、RAID、DECISIONS、WBS/RTM。
- 只在证据存在时关闭任务/风险。
- 任何 Gate 失败都生成明确修复任务或根因报告。
