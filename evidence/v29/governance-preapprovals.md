# AegisTrust V2.9.1 改造 — 治理预批准记录（team-lead 预执行，全授权模式）

> 日期：2026-08-07 | 记录人：team-lead（用户已授权"所有权限都给你不要让我确认"）
> 目的：v24 经验——CR 预批准防 Gate 阻塞；全授权模式下 team-lead 预执行治理决策，不等待人工确认
> 依据：v29 规划文档 v0.2 §治理预批准 + V2.9.1 主文档 §71/§72/§75/附录 M

## 已批准决策

| # | 决策点 | 批准内容 | 依据 |
|---|---|---|---|
| A1 | 迁移号治理 | 延续 ISE-R 迁移链 1..59 ∪ 63..67；本改造新迁移分配 **up68（公共身份底座）、up69（信誉治理）、up70（数字钥匙闭环）、up71（OTA 闭环）、up72（V2X 闭环）、up73（证据/锚定/结算）、up74（横向工程）**，按 WP 实际需要取用；新号一律登记本表，禁止跳过登记 | ISE-R 治理约定 + §72.5 |
| A2 | Canonical 冻结流程 | 首版冻结由 team-lead 批准；冻结项进入 §75 HashEnvelope 与附录 M 流程；WP1 完成后评审冻结清单 | §75 / 附录 M |
| A3 | KERI 适配策略 | KeriKeyStateRef 按 §5.8 实现为**状态引用对象**（控制版本摘要/序号/见证状态），不引入完整 KEL 重放进运行时；KEL 全量验证标 BLOCKED（真实 KERI 参考实现未接入） | §5.5/§5.8 |
| A4 | 硬件依赖边界 | HSM/SE/NFC-UWB 为 BLOCKED/PROFILE-DEPENDENT（§67.2）；实现用软件密钥存储降级方案并在 evidence 标注降级边界，禁止声称生产级硬件安全 | §67.2 |
| A5 | 合约升级治理 | 本改造新增合约/接口走 §72 ContractUpgradeProposal 治理记录；首轮合约变更由 team-lead 记录批准（文档已定义流程，实现按流程走） | §72 |
| A6 | 三业务闭环并行授权 | WP3/WP4/WP5 在 G2 PASS 后并行派发（依赖链 G2→各 WP）；审计卡 audit-WP3/4/5 并行独立执行 | 规划 v0.2 |
| A7 | 状态语义 | 全改造结论状态语义固定：PASS/FAIL/BLOCKED/NOT_IMPLEMENTED/NOT_VERIFIED/PARTIAL；禁止使用未定义状态 | SOP §3 |

## 使用方式

- 各 WP/Gate 卡引用本文件编号（如"治理预批准 A3"）
- worker 遇到治理类阻塞（迁移号/CANONICAL 冻结/硬件边界）时先查本表，命中即视为已批准，不卡 needs_input
- 未命中且属架构级决策 → fail-closed 记录 BLOCKED 并交回 team-lead，不自行裁决

> **A1 登记（FIX-WP3-01 @ 2026-08-07）**：up73 现由 FIX-WP3-01（audit-WP3 GAP-4）取用为
> `create_digital_key_v29_state_check_constraints`（为 dkv29_use_slots 的 phone_state /
> vehicle_state 加 DB-level 枚举 CHECK，落实“状态机不可回滚”的 DB 强制）。原 A1 预分配的
> “证据/锚定/结算” up73 语义顺延到 up74 及之后按需分配；本登记不改变 up68-up72 原分配。

> **A1 登记（WP6 @ 2026-08-07）**：up74 现由 WP6（证据锚定结算公共化）取用为
> `create_evidence_settlement_common_tables`（Evidence/Merkle/AnchorReceipt/Settlement/
> StateTransitionRequirement/AuditReconstructionBundle 公共化，对应 §L.4 ≈ 「evidence_record /
> evidence_set / evidence_anchor_receipt / settlement_record / state_transition_requirement /
> audit_reconstruction_bundle」）。依据上一登记「证据/锚定/结算 up73 语义顺延到 up74 及之后
> 按需分配」，up74 归 WP6 优先取用；原 A1 预分配的 WP7（横向工程）语义顺延到 up75 及之后
> 按实际需要登记。

> **A1 登记（WP7 @ 2026-08-07）**：up75 由 WP7（横向工程补全）取用为
> `create_wp7_horizontal_governance_tables`（trust_evaluation_spec §69.1 / trust_profile_
> computation_receipt §69.6 / settlement_provenance_verification(§90 G4 GAP-1 出处台账) /
> contract_upgrade_proposal §72.2）。依据上一登记「WP7 横向工程语义顺延到 up75 及之后按
> 实际需要登记」。

> **A1 登记（WP-PROJECTION @ 2026-08-07）**：up76 由 WP-PROJECTION（链事件投影，
> G4-PROJECTION，解 GAP-B/DEG-2）取用为 `create_chain_event_inbox_and_cursor_tables`
> —— 创建设计 §96.2 Projector 链的三种查询投影表：`chain_event_inbox`（幂等事件
> 收件箱，唯一键 chain_id+contract_address+tx_hash+log_index+event_signature）、
> `projection_cursor`（各域投影器消费位置）、`chain_projection_state`（替代内存
> Store 的派生读模型）；并补建 dkv29/ota/evidence/transition 四个域的
> `*_chain_events` 事件读模型（foundation/legitimacy/v2x 已有于 up68/up69/up72，
> 幂等 no-op）。依据上一登记「up75 语义归 WP7」，up76 归本次 WP-PROJECTION 取用。

> **A1 登记（P0-2 Settlement Worker @ 2026-08-08, task t_19fe168680738）**：up78 由
> P0-2（公共 settlement-feedback-worker 生产组件，用户 P0-2 / decision D2）取用为
> `create_settlement_outbox_and_thread_settlement_fields` —— 新建 `settlement_outbox`
> DB transaction outbox（Anchor Worker 在终局事务内写 ANCHOR_FINALIZED 交接，settlement
> worker at-least-once 消费），并延展 `settlement_record`（up74）P0-2 §46 正式对象字段：
> subject_id / decision / reason_code / previous_state_digest / resulting_transition_type /
> authority_version。依据 closure plan D6「可顺序 up77/78/79」（up77 已由 P0-1 占用），
> up78 归本次 P0-2 取用。
