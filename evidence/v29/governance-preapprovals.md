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

> **A1 登记（FIX-V292-SETTLE-01 @ 2026-08-09, FINAL 审计 BLOCKER GAP-1 消除）**：up79 由
> FIX-V292-SETTLE-01（FINAL 独立闭环审计 closed-loop-audit-final.md BLOCKER GAP-1 消除）
> 取用为 `create_settlement_anchor_finality_constraint` —— DB 侧约束：settlement_record
> 仅允许在证据链 ANCHORED 后写入 SETTLED（禁测试注入假锚），并记录真实 anchor receipt
> （anchor_block_number=真实链 block、chain_tx_hash 可回读）。依据 A1 语义顺延（up78 之后
> 按需登记），up79 归本次 FIX-V292-SETTLE-01 取用；实际迁移名以 worker 实现为准，若超出
> 一个迁移需继续登记 up80+。

> **A8 登记（supervisor @ 2026-08-09, FINAL-V292-REAUDIT 审计 NEW-GAP-D 整改授权）**：
> NEW-GAP-D（MAJOR 安全）—— `GET /api/v1/gateways/{id}/profile`（router.go:60-73 注册，
> handlers/vehicle.go:727-940 GetGatewayProfile）无 JWT、无 GatewaySignature、无
> proof-of-possession，仅凭 URL gateway_id 即返回完整 profile（含活动 OTA_INSTALL grants
> 与活动 DIGITAL_KEY authorizations：key_id/subject_id/vehicle_id/scopes/valid_until/
> chain_confirmed），构成认证边界缺口（IDOR 式未认证枚举读授权面）。审计结论 = 整改
> （rectify）。依据 blocker-resolution.md「架构级真决策」排除条款（本项非架构选择，是
> 安全正项整改，审计已给出明确缓解方向）+ 全授权模式，supervisor 当场批准整改：对读路由
> 施加 GatewaySignature/proof-of-possession 绑定，或对未认证调用返回最小非敏感元数据
> （剥离 active_grants / digital_key authorizations）。整改卡 = FIX-V292-SEC-01
> （ALLOWED PATHS: apps/cloud-api-go/internal/http/**）。PUBLIC CONTRACT CHANGE = 是，
> 本登记即治理批准。若整改需新迁移，登记 up80（A1 语义顺延，up80 预留给本项）。
>
> **A9 登记（supervisor @ 2026-08-09, FIX-V292-TOOLS-01 PARTIAL → FIX-V292-TOOLS-02 NEW-GAP-B 整改授权）**：
> NEW-GAP-B（MAJOR 工具）—— p11 canonical produce 被 up79 D2 锚定硬规则正确阻断
> （Error 1644），根因在 FIX-V292-TOOLS-01 FORBIDDEN 权限外的 internal/ota produce 路径
> + 生产 bundle 产出 + operationssvc loadAnchors NULL 容错 + evidence_anchors 脏数据。
> 依据 blocker-resolution.md「技术 FAIL → 建整改卡」+ §10b ALLOWED 边界扩展模式，
> supervisor 批准 FIX-V292-TOOLS-02 扩权：ALLOWED PATHS 扩展至 internal/ota/**、
> apps/cloud-workers-go/internal/settlement/**、apps/cloud-workers-go/cmd/settlement-feedback-worker/**、
> internal/application/operationssvc/auditchain.go（NULL 容错）、migrations/（仅 up81）。
> PUBLIC CONTRACT CHANGE = 否（除非新增生产 HTTP endpoint 产 bundle → 须另行登记治理）。
> up81 预留给本项（A1 语义顺延，up80 已归 FIX-V292-SEC-01）。

> **A10 登记（supervisor @ 2026-08-09, audit-FIX-V292-SEC-01 GAP-1 MAJOR 整改授权）**：
> audit-FIX-V292-SEC-01（t_1feff114）以 NEEDS_HUMAN_REVIEW 终态（NOT clean PASS），
> 报告 GAP-1（MAJOR·证据/安全边界准确性）：final-report §2 声称未认证响应「不暴露
> binding/keys 是否 ACTIVE」，但代码与独立 probe 均显示未认证响应仍返回
> binding_status/identity_status/key_identity_status=ACTIVE + bind_tx_hash/
> bind_block_number（public_key/fingerprint/vehicle_id 为公开元数据可保留）。
> supervisor 安全架构裁决采用审计消除方式 (b)：GetGatewayProfile 对 !profileAuthorized
> 遮蔽 binding_status/identity_status/key_identity_status/bind_tx_hash/bind_block_number，
> 令代码与「不暴露」声明一致（纵深防御最强，保持 NEW-GAP-D active_grants 剥离不回退）。
> 整改卡 = FIX-V292-SEC-02（t_97412f74，ALLOWED PATHS: apps/cloud-api-go/internal/http/
> handlers/vehicle.go + 新增测试文件；router.go 与 middleware 认证框架禁止回退）。
> PUBLIC CONTRACT CHANGE = 是（未认证 profile 响应体进一步遮蔽，响应字段减少），
> 本登记即治理批准。DATABASE MIGRATION = 无。复验卡 = audit-FIX-V292-SEC-02
> （t_b9fff926，auditor 只读，二元 PASS/FAIL）。

> **A11 登记（supervisor @ 2026-08-09 06:1x, audit-FIX-V292-TOOLS-01 AUDIT FAIL → FIX-V292-TOOLS-03 整改授权）**：
> audit-FIX-V292-TOOLS-01（t_6528408d, run 128）fail-closed AUDIT FAIL（evidence/v29/
> v292-fix-tools-01-audit/20260809-060500/audit-report.md）：GAP-AUD-1（BLOCKER）cloud-api
> 脱离 docker_aegisdrive-qbft-net → /health degraded → v2x/ota/p11 check0 全 FAIL + OTA
> grant 无法上链（check7 on_chain_status=failed）；GAP-AUD-2（MAJOR）NEW-GAP-B produce
> 仍被 up79 拒绝（go 测试仍直写 SETTLED，真锚 worker 路径未接通）；GAP-AUD-3（MAJOR）
> ota check7 grant 锚定不可复现；GAP-AUD-4（MAJOR）v2x 全绿 15/0 被 /health 阻断。
> 依据 blocker-resolution.md「技术 FAIL → 建整改卡」+ §10b ALLOWED 边界扩展模式，
> supervisor 批准 FIX-V292-TOOLS-03 扩权：ALLOWED PATHS 扩展至 infra/docker/
> docker-compose.aegisdrive-final.yml（cloud-api 网络拓扑持久化，防 recreate 丢
> net connect）、apps/cloud-api-go/internal/http/handlers/ota_extra.go（GrantAccess
> 链配置诊断，若 GAP-AUD-1 消除后 check7 仍失败）、internal/ota/**（produce/结算路径，
> 禁 go 测试直写 SETTLED）、apps/cloud-workers-go/internal/settlement/**、
> apps/cloud-workers-go/cmd/settlement-feedback-worker/**、tools/e2e_{p11,v2x,ota} 三脚本。
> PUBLIC CONTRACT CHANGE = 否（除非新增生产 HTTP endpoint 产 bundle → 须另行登记治理）。
> DATABASE MIGRATION = 无（up79 已登记；GAP-AUD-2 为路径接通，非 schema 变更）。
> 复验卡 = audit-FIX-V292-TOOLS-03（auditor 只读，二元 PASS/FAIL，PASS 解锁 REAUDIT2）。

> **A12 登记（supervisor @ 2026-08-09 06:3x, audit-FIX-V292-TOOLS-03 AUDIT FAIL → FIX-V292-TOOLS-04 整改授权）**：
> audit-FIX-V292-TOOLS-03（t_0c886e58, run 131）fail-closed AUDIT FAIL（evidence/v29/
> v292-fix-tools-03-audit/20260809-062836/audit-report.md）：GAP-AUD-1/3/4 已独立实证
> 消除（cloud-api 双网持久、v2x 15/0、ota 16/0 check7 block 非 null）；GAP-AUD-2
> （阻塞性）produce 真锚路径仍未接通 —— 独立重跑 p11 produce 三 scenario 全被 up79
> 拒绝（Error 1644）；源码根因：produce 驱动 tools/e2e_p11_auditbundle_test.py:78 运行
> go test -tags=integration -run TestOTAE2E ./internal/ota/；TestOTAE2E
> （apps/cloud-workers-go/internal/ota/e2e_integration_test.go, //go:build integration）
> 用 archivedChainReader（测试内伪造链读器, block=1_234_567+…, txHash=hexID(…)）而非
> live Besu 真锚；E2EOrchestrator.buildAndPersist（e2e.go:480, 调用于 e2e.go:268）
> → persistSettlementRecord（e2e_opid.go:92, INSERT settlement_record 四层, e2e_opid.go:126）
> + advanceOperation(SETTLED)（e2e.go:599）将 settlement 直写 SETTLED；该伪造锚不在
> evidence_batches（status=ANCHORED + 真 tx+block）中 => 生产 up79 触发器
> trg_settlement_require_anchor_* 拒绝。
> 依据 blocker-resolution.md「技术 FAIL → 建整改卡」+ §10b ALLOWED 边界扩展模式，
> supervisor 批准 FIX-V292-TOOLS-04 整改授权：ALLOWED PATHS 限定
> tools/e2e_p11_auditbundle_test.py（produce 驱动改为逐 op 建 operation +
> batch-eligible evidence_events + 交部署 worker 异步 batch→anchor→settle→COMPLETED，
> produce await COMPLETED 后 REBUILD；去掉 go 测试同步 persist SETTLED 直写）、
> apps/cloud-workers-go/internal/ota/**（produce/结算路径，禁直写 SETTLED）、
> apps/cloud-workers-go/internal/settlement/**（settlement worker 路径）、
> apps/cloud-workers-go/cmd/settlement-feedback-worker/**（worker 部署与运行确认）、
> tools/e2e_v2x_chain_test.py + tools/e2e_ota_chain_test.py（回归只读运行）。
> PUBLIC CONTRACT CHANGE = 否（除非新增生产 HTTP endpoint 产 bundle → 须另行登记治理）。
> DATABASE MIGRATION = 无（up79 已登记；本项为路径接通，非 schema 变更）。
> 复验卡 = audit-FIX-V292-TOOLS-04（auditor 只读，二元 PASS/FAIL，PASS 解锁 REAUDIT2）。

> **A13 登记（supervisor @ 2026-08-09 07:2x, REAUDIT2-V292 NOT clean PASS → FIX-V292-DK01 整改授权）**：
> REAUDIT2-V292 收官复验Gate（t_7c3a3484, run 134）done FAIL（NOT clean PASS，fail-closed），
> 证据 evidence/v29/v292-reaudit2/20260809-070410/audit-report.md。全量真闭环独立验证绿
> （NEW-GAP-A/B/C/D + GAP-AUD-2 全消除；生产结算 31 行真锚 0 假锚；QBFT 8555 receipt 4/4 REAL；
> SUSPENDED capability epoch → 下一 Authorization DENY；D8 ①②③④⑤⑥⑦⑧⑨⑩⑫ 达标）。
> 唯一遗留 **NEW-GAP-DK（MAJOR·工具/验收）**：tools/e2e_dk_chain_test.py canonical e2e
> PASS=8 FAIL=2（FAIL3/FAIL5）。根因 = SEC-01（672717b）将 gateway profile 读改为
> proof-of-possession 认证模型（OptionalGatewaySignature 验证网关 X-Aegis 签名才暴露
> active grants），而 dk 脚本 profile_has_dk_grant()（tools/e2e_dk_chain_test.py:127-133）
> 仍用 admin JWT 读 /api/v1/gateways/{id}/profile → authorization_status=AUTH_REQUIRED
> dk_grants=0。脚本最后修改 20ad293（早于 SEC-01）未同步新 PoP 认证模型。产品面正确
> （认证/PoP 路径实测 grants=2 ACTIVE），本缺口是验收脚本同步问题，非产品缺陷。
> 依据 blocker-resolution.md「技术 FAIL → 建整改卡」+ §8 新对象替代陷阱禁止条款，
> supervisor 批准 FIX-V292-DK01 整改授权：ALLOWED PATHS 限定
> tools/e2e_dk_chain_test.py（主；NORMAL profile read 改走网关 X-Aegis 签名/
> proof-of-possession 路径断言 active DK grant，或显式区分 PoP 与非 PoP 断言）、
> apps/cloud-api-go/cmd/gateway-sign-rig/** 与 internal/gatewaysigrig/**（只读使用既有
> 网关签名 rig 生成 X-Aegis 签名头，禁止修改）、回归只读运行
> tools/e2e_{no_vehicle,p11,v2x,ota}_chain_test.py。
> FORBIDDEN：apps/cloud-api-go/internal/http/**（产品认证面，SEC-01/02 模型禁止回退）、
> migrations/**、docs/protocols/**、docs/baseline/**、evidence/archive/**。
> PUBLIC CONTRACT CHANGE = 否（仅验收脚本）。DATABASE MIGRATION = 无。
> 完成标准：dk canonical e2e 独立重跑 PASS>=11 FAIL=0 + 回归 v2x/ota/p11/no_vehicle 仍绿
> + git show --name-only 提交范围仅脚本。禁止新建替代脚本/关闭断言/改卡口径绕过。
> 复验卡 = audit-FIX-V292-DK01（auditor 只读，二元 PASS/FAIL，PASS 解锁 REAUDIT3-V292）。


