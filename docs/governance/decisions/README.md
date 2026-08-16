# 决策记录（ADR）注册表

Last updated: 2026-08-16

架构与管理决策的权威记录。与 `docs/project-management/DECISION_LOG.md` 保持
同步：DECISION_LOG 是快速索引，本目录存放完整决策文档。

## ADR 列表

| ID | 标题 | 日期 | 状态 | 关联 |
|----|------|------|------|------|
| ADR-001 | 以 docs/project-management/ 为项目控制源 | 2026-07-13 | ACCEPTED | D-001 |
| ADR-002 | 根目录精简原则 | 2026-07-13 | ACCEPTED | D-002 |
| ADR-003 | 容量状态 READY_FOR_LOADTEST 语义 | 2026-07-13 | ACCEPTED | D-003 |
| ADR-004 | Command worker 保持 PLANNED | 2026-07-13 | ACCEPTED | D-004 |
| ADR-005 | Git 大差异分类后再处理 | 2026-07-13 | ACCEPTED | D-005 |
| ADR-006 | 基线层采用受控索引而非文档复制 | 2026-08-06 | ACCEPTED | CR-002 |
| ADR-007 | 状态层采用 PROJECT.yaml + capabilities.yaml 双文件 | 2026-08-06 | ACCEPTED | CR-002 |
| ADR-008 | 任务与证据目录置于仓库根 | 2026-08-06 | ACCEPTED | CR-002 |
| ADR-009 | 四角色（规划/实现/审计/收敛）分工模型 | 2026-08-06 | ACCEPTED | CR-002 |
| ADR-010 | V2X 物理观测根与位置完整性（RM2-12A/B/C 授权基线 v0.3） | 2026-08-12 | RATIFIED（注册表补录；物理文档文件缺失，见下方备注） | RM2-12A/B/C |
| ADR-011 | RM2-01B KERI 验证核心 Go 替换（消除生产 Python 运行时） | 2026-08-13 | ACCEPTED | RM2-01B |
| ADR-012 | KERI-Besu 双最终性控制平面（PROPOSED 基线，KB-00..KB-10） | 2026-08-15 | PROPOSED | CR-008 |
| ADR-013 | Backend Truth Protocol Architecture（六协议分层，Wave 0 冻结） | 2026-08-15 | PROPOSED | CR-009..015 |
| ADR-014 | Vehicle-Cloud Messaging Architecture V1（HTTP/MQTT 双通道 + 十条铁律） | 2026-08-16 | RATIFIED | CR-16 |
| ADR-015 | SignedMessageEnvelope V1 + Canonical Hash（车云消息信封） | 2026-08-16 | RATIFIED | CR-16 |
| ADR-016 | HTTP/MQTT 协议边界与 Topic Namespace V1 | 2026-08-16 | RATIFIED | CR-16 |
| ADR-017 | 统一 Authority Engine（HTTP/MQTT 共享授权入口） | 2026-08-16 | RATIFIED | CR-16 |

> 补录备注（2026-08-15，KB-00 独立 pre-audit C3 项修复）：ADR-010/011 此前已在
> 任务卡与代码/证据中生效（ADR-010：RM2-12A/B/C 卡 decision_status=RATIFIED，
> up95/96/97 迁移与 v2x/root.go；ADR-011：`ADR-011-KERI-GO-REPLACEMENT.md`
> 物理文件 ACCEPTED，G9 cutover 已提交），但未登记于本注册表，形成编号断层。
> 本次补录仅为登记事实，不重新审计历史；ADR-010 物理文档文件缺失列为治理后续项
> （见 CR-008 GAP-4 / docs/audit/AUDIT_KERI_WITNESS_LEDGER.md GAP-4）。
>
> 补录备注（2026-08-16，M0 车云消息架构登记）：ADR-013（Backend Truth Protocol
> Architecture）此前物理文件存在（`ADR-013-backend-truth-protocol-architecture.md`）
> 但未登记，同批补录为登记事实；ADR-014..017 为 CR-16 决策附件，2026-08-16 用户
> 授权 CR-16 后状态升级为 RATIFIED（实现未开始，M1 起按任务包推进）。

## CR 列表（治理授权）

| ID | 标题 | 日期 | 状态 | 关联 |
|----|------|------|------|------|
| CR-2026-0814-RM2-GOVERNANCE-CLOSURE | RM2 Governance Closure Policy 授权 | 2026-08-14 | APPROVED | RM2_GOVERNANCE_CLOSURE_POLICY.md |
| CR-16 | Vehicle-Cloud Messaging Architecture V1（车云消息通信架构授权） | 2026-08-16 | **AUTHORIZED** | ADR-014..017（RATIFIED）· VEHICLE_CLOUD_PROTOCOL_BOUNDARY.md |

## 模板

```markdown
# ADR-XXX <标题>

状态: PROPOSED / ACCEPTED / SUPERSEDED
日期: YYYY-MM-DD

## 背景

## 决策

## 理由

## 后果（正面 / 负面）
```
