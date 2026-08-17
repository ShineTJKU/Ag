# AegisDrive 后端真实业务链全景审计（Phase 1 最终报告）

- 日期: 2026-08-14
- 性质: 只读调查（不设计 CPDL、不新增 API、不修改代码；HEAD=a277159a 未变）
- 方法: 16 条业务链 × 24 字段统一模板；3 个并行子代理 + 主代理独立取证
- 判定: CLOSED_LOOP / PARTIAL_LOOP / BROKEN_LOOP / NOT_IMPLEMENTED
- 子报告: `outputs/业务链审计_子代理_A_B_P_2026-08-14.md`（A/B/P）、`业务链审计_子代理_H_I_K_L_2026-08-14.md`（H/I/K/L）、`业务链审计_子代理_C_D_E_M_N_O_2026-08-14.md`（C/D/E/M/N/O）、`业务链审计_主代理_OTA_Reputation_2026-08-14.md`（F/G/J）

---

# 1. 16 条业务链闭环判定矩阵（总览）

| 链 | 名称 | 判定 | 关键断点 |
|---|---|---|---|
| A | Vehicle Registration / Gateway Binding | **CLOSED_LOOP** | 成功路径无审计、无 evidence、revoke 回执不落库 |
| B | KERI Identity / Control State | **BROKEN_LOOP** 🔴 | ingress 无认证+伪造 verified=1；control_states 生产无写者；投影 30s 覆盖 |
| C | Digital Key Online Authorization | **PARTIAL_LOOP** | evidence 直插未入 hash 链；无 operations 台账行；无 RequirePermission |
| D | Digital Key Offline Lease | **PARTIAL_LOOP** | reconcile 侧闭环完整；issue 无 evidence/audit；无独立读回 API |
| E | Digital Key Revoke | **PARTIAL_LOOP** | grant 有 evidence+audit；authorization 无 evidence；双路径无授权门 |
| F | OTA Release Upload | **PARTIAL_LOOP** | 上传有 audit 无 evidence；证据链在 publish/anchor 才建立 |
| G | OTA Campaign / Install | **CLOSED_LOOP** | 无（6 环节全通，tasks 带 evidence+anchor） |
| H | V2X Candidate / Decision | **PARTIAL_LOOP** | 🔴 evidence/anchor 从不回写 v2x_candidates（EXPORT_EVIDENCE 空转） |
| I | V2X Reputation Update | **CLOSED_LOOP** | 无（位置源 SIMULATED 诚实标注） |
| J | Reputation / Governance Change | **CLOSED_LOOP** | 无（reputation_events 不可变链 + 分页 API） |
| K | Evidence Ingest | **CLOSED_LOOP** | 无（双入口签名验证 + dedup） |
| L | Evidence Batch / Merkle / Anchor | **CLOSED_LOOP** | HTTP verify-integrity 未注入链视图（OnChainChecked=false） |
| M | Settlement | **CLOSED_LOOP** | 无 operator audit；无独立读回 API；canAdvance 9 态 vs 16 态双轨 |
| N | Operations Ledger | **PARTIAL_LOOP** | DK 在线不建行；**/api/v2 全组无认证**；audit_reconstruction_bundle 无生产写入 |
| O | Operator Audit | **PARTIAL_LOOP** | 🔴 actor 列恒 NULL（无操作人可审计性）；DK 离线双路径零审计 |
| P | Blockchain Governance / Registry | **PARTIAL_LOOP** | Authorize* 零持久化（伪造 grant_id）；tx_hash 不落库 |

**统计**：CLOSED_LOOP = 7（A/G/I/J/K/L/M）｜ PARTIAL_LOOP = 8（C/D/E/F/H/N/O/P）｜ BROKEN_LOOP = 1（B）

---

# 2. 关键发现（按严重度排序）

## 🔴 2.1 链 B（KERI）BROKEN_LOOP——身份权威链是断裂的

- `POST /api/v2/control/events`（router.go:350）ingress **无任何认证中间件**（/api/v2 组在 Auth 组外，router.go:348）
- handler 写 control_events **无条件 verified=1**（api_v2_projection.go:73-85），**不调用 keri-verifier、不做任何密码学验证**
- 权威表 control_states **生产无写者**：SQLControlStateStore 仅经 Adapter 可达，Adapter 仅测试接线（adapter_integration_test.go:70）
- projection-worker 每 30s MaterializeAll **用 PENDING 覆盖** ingress 直写的投影（projection/governance.go:157-166）
- 全链无 evidence/anchor/settlement/audit
- **结论**：当前"KERI 状态"前端看到的是**不可信投影**——不能作为 Vehicle Detail 的 KERI 面板真值

## 🔴 2.2 /api/v2 全组无认证（router.go:342-367）

- 含 `GET /api/v2/operations/{id}/audit-bundle`、`/api/v2/subjects/{id}/governance`、`/api/v2/authorizations/{id}`、`/api/v2/control/events`
- **任何匿名者可读操作审计链 + 投递 KERI 控制事件**——安全边界缺口（B 链 BROKEN 的直接原因）

## 🔴 2.3 链 H（V2X Candidate）证据闭环断裂

- v2x_candidates 有 evidence_id/anchor_status/tx_hash/block_number 列（up48），**但无任何生产代码回写**（全仓 UPDATE v2x_candidates 仅 3 处：support_count/status/expire）
- EXPORT_EVIDENCE 返回 `cd.EvidenceID` 空串（v2x_ops.go:161-164）→ 无法喂给证据锚定管线
- 证据写了 evidence_events 但**关联不回候选行**——读回 API 看不到候选自己的证据/锚定状态

## 🟠 2.4 链 O（Operator Audit）actor 列恒 NULL

- writeOperatorAudit（digital_key_ops.go:377-386）只写 action/status/target_type/target_id/reason/request_path/created_at，**不写 actor_id/actor_username** → 审计行 actor 恒 NULL（migrations.go:1694-1707）
- **"谁执行了"不可审计**——违反治理基本要求

## 🟠 2.5 链 C/E（DK 在线/撤销）evidence 直插绕过 hash 链

- writeEvidence 直插 evidence_events（payload_hash=''），**未计算 event_hash/prev_hash 链**（dk-svc:864-876）——对比 reconcile 路径经 PostEvent（digital_key_offline_reconcile.go:335-342）入链
- 同一业务域两种证据路径不一致

## 🟠 2.6 链 P（Governance）Authorize* 零持久化

- AuthorizePublisher/AuthorizeVehicle 返回伪造 grant_id（GRANT-PUB-/GRANT-VEH-<unix>）+ status:PENDING_CHAIN，**无任何表写入**（governance_extra.go:567-574, 640-647）
- tx_hash 只在 HTTP 响应中，不落任何 DB 列

## 🟠 2.7 链 M（Settlement）是唯一强闭环

- up79 触发器（migrations.go:4482-4501）拒绝无真实 ANCHORED 批次的 SETTLED 写入（SQLSTATE 45000）
- 真实链终局验证（verifier.go:115-148）+ outbox 幂等（UNIQUE(operation_id,evidence_batch_id)）
- 但 canAdvance 9 态（store.go:261-274）vs DB 16 态 CHECK（up83.go:117-121）双轨，RECEIVED 起始态依赖 handler 预推进

## 🟡 2.8 其他

- `/digital-key/status` 读寄生表 ota_key_grants（runtime.go:757-761），不反映 digital_key_grants 权威状态
- 状态机双轨：up83 16 态 vs worker 9 态
- audit_reconstruction_bundle 无生产写入方（仅 GetAuditChain 读取）
- chain_anchors/evidence_anchors 双账本（锚定落三处表）
- **`/governance/trusted-nodes` 语义不符**：实为 gateways 表查询（trust_status=TRUSTED，governance_extra.go:183-213），**不是链上验证者节点**——Globe 网络页若用它当 validator 数据会误导

---

# 3. 跨链关系图（Phase 2，每条线均有代码证据）

```text
                    AegisDrive Backend

Vehicle ───── Binding ───── Gateway
   │        (up8 表)          │
   │         │                │
   ├──── Digital Key ─────────┤
   │       │  ops requests    │
   │       └─ Evidence ───────┼── Anchor
   │          (writeEvidence  │   (evidence_anchors
   │           dk-svc:864)    │    anchor-worker)
   │                          │
   ├──── OTA ─────────────────┤
   │       │  install tasks   │
   │       └─ Evidence ───────┤
   │          (gateway 上报    │
   │           evidence.go    │
   │           :138-199)      │
   │                          │
Subject ─ KERI (B 链 BROKEN)  │
   │   (control_events 无认证  │
   │    写，投影不可信)         │
   │                          │
   ├──── V2X ── Reputation ───┤
   │       │   (reputation_   │
   │       │    events +      │
   │       │    evidence)     │
   │       │                  │
   └──────── Governance ──────┘
            (governance ops)

Operation ─ Evidence ─ Batch ─ Anchor ─ Settlement
 (up77       (operation_    (evidence_   (evidence_    (settlement_
  operations  id 线程化)      batches      anchors)      record up74)
  table)      evidence_                  up79 触发器
              events)
```

## 3.1 跨链关系检查（真链 vs 文档概念）

| 关系 | 判定 | 证据 |
|---|---|---|
| DK → Reputation | ✅ 真链 | dk-svc:836-861 applyReputationImpact |
| V2X → Reputation | ✅ 真链 | v2x worker evaluateTrustInTx + trust_events |
| OTA → Evidence | ✅ 真链 | gateway 上报 evidence.go:138-199 → task.evidence_id |
| KERI → Governance projection | 🔴 **不可信链** | B 链 BROKEN（无认证写+投影覆盖） |
| Binding → Chain | ✅ 真链 | outbox 锚定 registerEntity + ACTIVE 仅真实回执 |
| Case → Action | ❌ 文档概念 | incident_cases 无生产 API |
| V2X Candidate → Evidence | 🔴 **断裂** | 证据不回写 candidates（H 链） |
| DK Online → Settlement | ❌ 断裂 | 在线路径无 operations/settlement |
| Reputation → trust_events | ❌ 断裂 | reputationsvc 写 reputation_events 不写 trust_events |
| OTA → trust_events | ❌ 断裂 | OTA 生产不写 trust_events |

## 3.2 关联键矩阵（CLOSED 链共同键 = CPDL 候选键）

| 键 | CLOSED 链使用 | 证据 |
|---|---|---|
| operation_id | M/N/K/L（evidence/settlement/audit 线程化） | up77 |
| evidence_id | K/L/I/J（事件↔证据关联） | up14 |
| batch_id | L/K（merkle 根） | up28/up44 |
| vehicle_id | A/G/I/K（车队维度） | 各表 |
| subject_id | I/J/N（治理/声誉/操作主体） | up49/up42/up77 |
| tx_hash | L/M（链上锚定） | up15/up74 |

---

# 4. CPDL 约束提炼（Phase 4 前置——从业务链事实反推，不设计表）

**基于 16 链审计，CPDL Canonical Model 必须满足的约束**：

| # | 约束 | 来源 |
|---|------|------|
| C1 | **不能以 trust_events 为统一事件基座**——生产只有 2/5 域写入（V2X/DK-REVOKE），OTA/Reputation/KERI/Governance 不写 | 链 I/J/G/B |
| C2 | **subject_id ≠ vehicle_id**——V2X 源可为 peer；Vehicle 中心聚合需显式映射（opssvc.identifyEntity 5 级解析是"识别"非"关联"） | 链 H/I + opssvc |
| C3 | **KERI 状态不可作真值**——B 链 BROKEN，控制投影被 30s 覆盖且无认证写；CPDL 若含 KERI 面板须等 B 链修复 | 链 B |
| C4 | **Risk/severity 无统一来源**——五种 risk_level 语义；CPDL risk 投影需后端统一（reason_code 4 注册表合并） | 上轮 + 链 I |
| C5 | **Evidence 关联键 operation_id 是唯一跨链强键**——CLOSED 链（K/L/M/N）全部以它为线；CPDL 应以 operation_id 为 Activity 主线 | 链 K/L/M/N |
| C6 | **V2X Candidate 证据断裂**——EXPORT_EVIDENCE 空转；CPDL 若展示候选证据须先修 H 链回写 | 链 H |
| C7 | **authorization revoke/binding revoke 无 evidence**——处置动作不完全闭环；CPDL Security Ops 动作矩阵须标注 PARTIAL | 链 E/A |
| C8 | **/api/v2 无认证**——CPDL API 设计必须把 v2 组纳入认证，不能直接暴露 | 链 N/B |

---

# 5. Product Query Requirements（Phase 3 结论，从业务链反推）

## 5.1 可直接构建（对应 CLOSED 链）

| 产品查询 | 业务链 | 现有 API |
|---|---|---|
| Operation 全链（decision→evidence→anchor→settlement） | N/M/K/L | GET /operations/{id} + v2 audit-bundle |
| Evidence Merkle 验证 | L | verify-integrity / merkle-proof / verify-proof |
| OTA 运营（campaign/tasks/actions） | G | /ota/campaigns/{id}/tasks + actions |
| Reputation 变化链（88→72） | J | /governance/ops/reputation-events |
| V2X 声誉详情 | I | /v2x/ops/reputation/{id} |
| 统一审计时间线 | O | /audit/unified（四源，缺 settlement 源） |
| Vehicle360（panorama 增强） | A-G（除 B） | /ops/entities/{id}/panorama + v2（B 修复后） |

## 5.2 必须等后端 CR

| 产品查询 | 依赖 |
|---|---|
| KERI 状态面板 | B 链修复（CR-B1 认证+真验证+回写） |
| Risk/Monitor 风险流 | CR-B4 risk_events 投影（先补 trust_events 写入 + reason_code 统一） |
| Case 生命周期 | CR-B2（incident_cases 接线） |
| V2X 候选证据 | H 链回写修复 |
| 处置动作的 evidence 完备 | E/A 链增强 |

---

# 6. 对 Phase 2-6 的正式建议（基于审计事实）

1. **Phase 2 先行修复 B 链**（KERI 无认证写+投影覆盖）——它同时是安全漏洞（匿名投递控制事件）和真值缺口（前端 KERI 面板无真值）
2. **CPDL 的 Activity 主线用 operation_id**（CLOSED 链共同键），Risk 用后端统一投影，Case 等 CR-B2
3. **Vehicle360 允许"5 链 + 声誉"但明确标注 KERI=不可信**（B 修复前）
4. **不冻结任何表结构**——本报告只给约束（§4），Phase 4 在 B/M 链修复后重新评估

---

*Phase 1 完成。16 条链全部按 24 字段模板盘清（子报告 4 份 + 本主报告），证据全部 FILE:LINE。*
