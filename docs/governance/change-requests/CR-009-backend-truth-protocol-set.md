# CR-009 Backend Truth Protocol Set v1（后端真实性整改协议冻结）

| 字段 | 值 |
|------|-----|
| 状态 | **AUTHORIZED**（2026-08-15 用户拍板；授权方式 = 拆分子 CR-010..015 + ADR-013 逐项评审） |
| 提交人 | 收敛/规划 Agent（依据审计 + 协议层勘察） |
| 授权日期 | 2026-08-15 |
| 关联能力 | 后端真实性整改：evidence-chain / ota / digital-key / v2x / vehicle / governance / platform |
| 规范附件 | `docs/governance/change-requests/BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md` |

## 1. 变更原因

两轮审计（AEGISDRIVE-BACKEND-PRODUCTION-REALITY-AUDIT-20260815 + BACKEND-TRUTH-PROTOCOL-SURVEY）确认：

- 后端**没有完整的 Backend Truth Protocol Set**：六个核心语义域中 Evidence Anchor Finality 与 Vehicle Lifecycle 只有部分定义，Evidence Ingress、Backend Truth、OTA Campaign Lifecycle、Critical Side-Effect Semantics 没有完整统一协议（FINAL VERDICT = PROTOCOL_LAYER_FRAGMENTED）；
- 79 条审计 finding 中 52 条是纯实现缺陷、10 条接线、7 条部署——它们**不能以"协议不清楚"掩盖**，但修复前必须先把语义/权威/失败语义冻结，否则修复会基于漂移的词汇与多套权威继续产生新不一致；
- 契约间冲突 6+ 处（AEGIS 角色反转、批次词汇、OTA 阶段词汇两套、错误码三套、BOUND 反转、docker_network STALE），双份 internal/protocol 实现被契约认可；
- 不改的代价：52 条代码 bug 修完仍无法验收（无冻结语义可对照），F2-F5 前端继续消费不真实状态。

## 2. 当前问题

- EV-01/02：无合约代码仍可 ANCHORED、/evidence/anchor 零地址（锚定最终性无协议约束）；
- EV-03：evidence_events 11 个写者、>=4 种 hash 基（无写者权威）；
- VEH-F02/F08：vehicles.status 强制 ACTIVE、DDL 默认 ACTIVE（生命周期混义）；
- OTA-F04：campaign 双状态机 STARTED/RUNNING + keygrant 授权死锁（无 campaign 契约）；
- DK-F2/F3、EV-04/05：chain_confirmed/chain_connected/peer ids/total_tx 编造（无 truth 语义）；
- R7：审计/证据/outbox 失败被吞（无副作用语义）；
- 双份 internal/protocol + 三套错误码（无单一实现源）。

## 3. 受影响范围

（公共边界清单，全部命中需 CR 类别）

- 协议契约：docs/protocols/runtime_status_contract.md、evidence_integrity_contract.md、ota_install_response_contract.md、gateway_profile_identity_contract.md、docker_network_contract.md；docs/security/cloud_api_chain_write_boundary.md；docs/architecture/aegisdrive_protocol_contract_v1.md；
- 新建协议：Backend Truth Semantics、Vehicle Lifecycle、OTA Campaign Lifecycle、Critical Side-Effect Semantics；
- 状态机定义：Vehicle/Binding/Campaign/AnchorFinality 词汇；
- 数据模型/迁移：vehicles.status、ota_campaigns.status、evidence anchor_status、错误码 registry、migration provenance（103/104）；
- 公共接口：Vehicle360 字段结构、campaign API 语义、evidence ingress 契约；
- 安全边界：鉴权矩阵、错误码、fail-closed 规则。

## 4. 不受影响范围

- **KERI 工作线**（KEL/Registrar/KeriControlRegistry/EffectiveAuthority/RootControlEpoch/KERI Recovery）——只消费其 frozen output，不重新定义（KERI CHANGES REQUIRED = NO）；
- 合约 Solidity 代码（部署动作在 Wave 1-C 单开）；
- 本 CR 只冻结协议与约束，**不实现任何生产代码**（Wave 0 禁止生产代码修复）。

## 5. 设计决策

1. 六协议分层（规范 §0/§2）：T1 Anchor Finality（AMEND 现有契约）、T2 Evidence Ingress Authority（AMEND evidence_integrity_contract）、T3 Backend Truth（CREATE）、T4 Vehicle Lifecycle（CREATE + 收窄 legacy）、T5 OTA Campaign Lifecycle（CREATE）、T6 Critical Side-Effect（CREATE）+ PIA-01 共享实现架构；
2. 整改三层次分离（协议/语义层 → 工程实现层 → 运行时/部署层），禁止实现 Agent 临场定义业务语义；
3. 全局不变量 GI-01..08：单一权威写者、无权威事实不得补值、外部最终性必须有 proof、CODE != PRODUCTION（六层验收）；
4. 纯实现缺陷（52 条）在协议冻结后直接修，**禁止借机改协议**（规范 §11，DK-F1/EV-02/DK-F8 明确 IMPLEMENTATION_DEFECT_ONLY）；
5. 按 Wave 0（协议冻结）→ Wave 1（P0 安全/真值）→ Wave 2（canonical 路径）→ Wave 3（运行时接线）→ Wave 4（运行时验收）执行；
6. 验收等级模型六列分离（CODE/REAL_DB/REAL_PROCESS/REAL_EXTERNAL/RESTART/FAILURE_INJECTION），禁止合并 PASS。

## 6. 公共接口变化

- 协议冻结后 Vehicle360/API 分字段暴露（inventory_state/binding_state/runtime_availability/identity_state…），禁止 vehicle.status=ACTIVE 全局结论（规范 §14.2）；
- Campaign 状态词汇收敛为 DRAFT/READY/RUNNING/PAUSED/COMPLETED/FAILED/CANCELLED + 正交 OtaAuthorizationState（规范 §8）；
- ANCHORED 判定改为 AnchorFinalityProofV1 驱动（规范 §4）；
- evidence ingress 服务端权威 hash/seq（规范 §5）；
- 具体 API 兼容策略由各子 CR（CR-010..015）细化，本 CR 冻结语义框架。

## 7. 状态机变化

- 新增 Anchor Finality State（NOT_REQUESTED/PENDING/ANCHORED/FAILED/BLOCKED/UNKNOWN），与 Evidence Processing Stage（SEALED/BATCHED）分离（规范 §4.2）；
- VehicleInventoryState / GatewayBindingState / RuntimeAvailability 三轴正交，BOUND 标记 DEPRECATED_AMBIGUOUS（规范 §7）；
- Campaign 单一 transition table + STATE_CONFLICT 防护（规范 §8.4）；
- 迁移规则：No Blind Rewrite + PROVEN/AMBIGUOUS 分类器（规范 §13）。

## 8. 失败语义

- T6 三类副作用（TRANSACTIONAL_MANDATORY / DURABLE_EXTERNAL / BEST_EFFORT_OBSERVABILITY）+ Canonical Business Result（APPLIED/PENDING/BLOCKED/FAILED）（规范 §9）；
- RowsAffected==0 不得 silent success（NOT_FOUND/STATE_CONFLICT/ALREADY_APPLIED/FAILED）；
- T1 failure semantics 表（BLOCKED/FAILED/PENDING 分类，规范 §4.7）；
- 关键副作用禁止静默失败（GI-05）。

## 9. 实现文件范围

**Wave 0（本 CR 覆盖）只允许修改**：

```text
docs/protocols/**（契约修订，经子 CR 授权）
docs/security/cloud_api_chain_write_boundary.md
docs/architecture/aegisdrive_protocol_contract_v1.md
docs/governance/change-requests/BACKEND_TRUTH_PROTOCOL_SET_V1_PROPOSED.md（规范本体）
docs/protocols/registries/error_codes.yaml（新建，PIA-01）
docs/governance/decisions/ADR-013-backend-truth-protocol-architecture.md
```

生产代码路径（cloud-api-go / cloud-workers-go / packages/protocol / console-web）**禁止在本 CR 阶段修改**，由 Wave 1-4 各任务包声明。

## 10. 测试要求

本 CR 为协议冻结，测试要求转移至各协议验收矩阵（规范 §18）：T1 14 项负向、T2 写者/幂等/重启、T3 truth 语义、T4 生命周期分离、T5 transition、T6 副作用。Wave 0 完成时需通过 pre-implementation audit（规范 §15 末尾五项确认）。

## 11. 证据要求

```text
evidence/current/CR-009-BACKEND-TRUTH-PROTOCOL-SET/<timestamp>/
  git_status.txt / git_log.txt / changed_paths.txt
  spec_freeze_record.md          # 规范定稿版本 + 评审意见记录
  sub_cr_map.md                 # CR-010..015 + ADR-013 拆分表与状态
  pre_impl_audit.md             # 独立只读 pre-implementation audit 结果
  manifest.sha256
```

## 12. 回滚方案

- Wave 0 仅改文档：回滚 = git revert 契约修订提交（文档可逆，无数据影响）；
- 若 Wave 1-4 中途发现协议缺陷：暂停任务、出根因报告（需求/设计/测试/工具），按 max_remediation_rounds=2 纪律处理，**不静默改协议**；
- 数据迁移（vehicles/campaign/anchor_status）必须 NO_BLIND_REWRITE + PROVEN/AMBIGUOUS 分类器（规范 §13），AMBIGUOUS 一律 quarantine。

## 13. 授权状态

**AUTHORIZED** — 2026-08-15 用户拍板。

授权方式：拆分为子 CR-010..015（对应 T1..T6 / 规范 §15 CR-A..F）+ ADR-013（PIA-01）**逐项评审**；每个子 CR 独立 RATIFIED 后才进入对应 Wave 0 协议冻结。

授权人（收敛 Agent / 人工）签名与日期：用户拍板 2026-08-15