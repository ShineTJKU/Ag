# Gateway V2 RACI

R=执行，A=最终负责/批准，C=咨询，I=知会。

| 活动 | Product Owner | Planner | Implementer | Auditor | Converger | Security/UI/Ops SME |
|------|---------------|---------|-------------|---------|-----------|---------------------|
| 产品目标与范围 | A | R | I | I | C | C |
| CR-004 授权 | A | R | I | C | C | C |
| 架构/协议设计 | A | R | C | C | C | C |
| 任务包生成 | I | A/R | C | C | C | I |
| 生产实现 | I | I | A/R | I | I | C |
| 测试编写 | I | I | A/R | C | I | C |
| 验收重放 | I | I | I | A/R | C | C |
| 根因分类/修复任务 | I | C | C | C | A/R | C |
| 能力/项目状态更新 | I | C | I | C | A/R | I |
| AAOS 体验评审 | A | C | R | C | I | R/C |
| Cutover 决策 | A | C | C | R | R | C |
| 旧 Gateway 删除/归档 | A | R | C | C | C | C |

## 审批点

1. G0：Product Owner 批准 CR。
2. 每任务提交：Implementer 提交，Auditor 独立验收。
3. 状态提升：Converger 依据证据更新。
4. G6：Product Owner 基于独立审计决定切换；Agent 不得自行删除旧实现。

## 当前角色缺口

- Product Owner：用户，待 CR-004 明确授权。
- Planner：当前 Codex 规划 Agent。
- Implementer/Auditor/Converger：尚未分配到具体任务。
- AAOS、KERI、车端安全 SME：尚未指派，记录为资源依赖而非默认已具备。
