# CR-001 Evidence Merkle 全量迁移

| 字段 | 值 |
|------|-----|
| 状态 | CLOSED（追溯登记） |
| 授权日期 | 未知（框架建立前） |
| 关联能力 | evidence-chain |

> 本 CR 为治理框架建立后的**追溯登记**，不重新审计历史实现；工程事实以
> `docs/reports/evidence_merkle_full_migration_report.md` 为准。

## 1. 变更原因

证据锚定从链上逐条事件写入迁移为 Merkle 根锚定，降低链上负载并保证证据批量
可验证性。

## 2. 当前问题

证据逐条上链成本高；批量证据缺少统一可验证摘要。

## 3. 受影响范围

- 证据格式（锚定结构）
- cloud-workers-go 锚定工作流
- 链上 GatewayEvidenceAnchorRegistry 交互

## 4. 不受影响范围

- 证据策略（gateway-cpp evidence_policy）
- 验收门禁定义

## 5. 设计决策

采用 Merkle 根 + 链上锚点 + 离链证明存储。

## 6. 公共接口变化

见迁移报告中的契约变化章节。

## 7-8. 状态机 / 失败语义

见迁移报告。

## 9. 实现文件范围

apps/cloud-workers-go/internal/evidence/ 及相关 worker。

## 10-11. 测试与证据要求

见迁移报告的验证章节。

## 12. 回滚方案

见迁移报告回滚章节。

## 13. 授权状态

CLOSED（追溯登记，2026-08-06）
