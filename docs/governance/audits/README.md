# 审计记录（Audits）

Last updated: 2026-08-06

本目录存放独立审计 Agent 的输出。审计与实现分离，审计 Agent 只读+重放，不修代码。

## 记录

| ID | 主题 | 日期 | 结论 | 文件 |
|----|------|------|------|------|
| AUD-20260806-001 | 治理框架差距审计（现状 vs 六层体系） | 2026-08-06 | GAP 存在，见报告 | `docs/audit/2026-08-06_governance_framework_audit.md` |
| AUD-20260806-002 | CR-002 提交后只读审计（POST-INTEGRATION） | 2026-08-06 | PASS（8/8） | `docs/audit/2026-08-06_CR-002-post-integration-audit.md` |

## 审计规范

- 审计结论只能引用可重放证据，禁止引用记忆或口头描述。
- 每个结论标注：命令 / 文件 / 时间戳。
- 审计输出使用统一的 `GAP-XXX` 编号，可被 BACKLOG 引用。
- 审计 Agent 禁止修改任何文件（本记录表由治理流程维护）。
