# WP-OTA-E2E 最终报告（G7-E2E: OTA 生产端到端闭环, real-DB）

> 任务: t_19fdca148d729 | 角色: backend-dev | 分支: main | HEAD 起点: d638ce2
> 依据: V2.9.2 修订版 §100.1（OTA 第一优先级生产接线）+ §101.1 G7-E2E + §97 GovernedOperationEnvelope（operation_id 贯穿）+ 规范优先级 #14/15
> 父任务链: P0-1 G3-WIRING → P0-2 G4-PROJECTION → P0-3 G6-FEEDBACK（WP-FEEDBACK）→ **P0-4 OTA apps 端到端闭环（本任务）**
> 完成标准: evidence/v29/v292-ota-e2e/<ts>/ 七件套 + final-report.md（E2E 拓扑 + 路径输出 + AuditBundle 重建）

## 1. 交付内容（生产接线，非库内复刻）

新增 3 个文件（全部 New Line，未改任何既有权威对象 / 数据面 / 迁移号）：

- **apps/cloud-workers-go/internal/ota/e2e.go（新增，核心生产接线）** — `E2EOrchestrator`：
  把"已授权"的 OTA 操作串起完整 §100.1 闭环，并把**所有权威判定委托给规范库**（DEG-1 §96.1）：
  `authorize(IssuePermit::trust.MakeTrustDecision→BuildOtaTrustView) → §20.2 O13 接受复核
   → 数据面(Manifest/Chunk/KeyGrant/AES-GCM 保留) → §20.3 O24 刷写前复核 → Gateway/ECU 回执
   → evidencev29 Evidence(§43/§43.1) → deposition 链读锚定 → evidencev29 Settlement(§90.3)
   → TransitionCoordinator 反馈(§98/G6-FEEDBACK Case A) → TrustEvent"下一版本"(§99) → AuditBundle 重建(§97/§86.3)`。
  生产调用边界：`authorityruntime.UpgradePort`（O13/O24）、`authorityruntime.FeedbackPort`（反馈）。
- **apps/cloud-workers-go/internal/ota/e2e_store.go（新增）** — real-DB 持久化，
  复用既有迁移表（evidence_events/evidence_anchors up14/15、settlement_provenance_verification up75、
  trust_events up42），**未新增迁移号**（迁移编号治理门禁，up60-62 预留不可占用）。以 operation_id 为键贯穿。
- **apps/cloud-workers-go/internal/ota/e2e_integration_test.go（新增）** — G7-E2E real-DB 集成测试，
  驱动**同一生产编排器**跑 1 正常 + 2 攻击/失败路径，逐项断言 gate 行为、结算终态、反馈、DB 重读、AuditBundle 重建。

### 授权依据
kanban 卡 t_19fdca148d729（team-lead 指派 backend-dev），body 显式"G7-E2E 先行 / OTA 生产端到端"。
硬边界：不重写数据面 / 不创建 hermes-verify-* / 未验证项不显示 PASS / real-DB（迁移 up71/up75 全链）。

## 2. E2E 拓扑与 path 输出（stdout/02_e2e_realDB.txt）

| path | operation_id (前12) | o13 | o24 | 结算终态 | 反馈(TR->执行) | bundle_anchor | 语义 |
|---|---|---|---|---|---|---|---|
| NORMAL | 89acaaa3cf83 | ALLOW | ALLOW | **SETTLED_TRUSTED** | 无（不伪造需求） | true | 正常升级闭环 |
| ATTACK_BINDING_REPLACED | 2b2fe6060dcb | DENY | DENY | **SETTLED_UNTRUSTED** | SATISFIED / SUSPENDED | true | §100.1 首攻闭环：binding 被替换→O24 DENY→拒绝结算→SUSPEND_CAPABILITY→旧能力受限 |
| FAILURE_RECEIPT_MISMATCH | 1b35390af021 | ALLOW | ALLOW | **SETTLED_UNTRUSTED** | SATISFIED / SUSPENDED | true | 刷写后回执 post-state 不一致→fail-closed→不受信结算→能力受限 |

- **NORMAL**：permit→双 gate ALLOW→回执一致→证据锚定→SETTLED_TRUSTED。不产生伪 transition requirement（§101.1"SATISFIED 必须有 TransitionEvidence"只在真实新状态形成后才判定；正常路径受托终态无需反向治理）。
- **ATTACK**（§100.1 第一条完整攻击闭环）：Gateway Binding 在 Permit 签发后被替换
  → O24 check 3/7 DENY → fail-closed 拒绝回执/受托 → 生成 Evidence → Settlement 记录未执行/拒绝
  → TransitionCoordinator SUSPEND_CAPABILITY → 新 DomainCapabilityEpoch SUSPENDED 形成+复验 → Requirement SATISFIED
  → TrustEvent RESTRICTED（旧 Binding 受限，新 Binding 须治理后重申请）。
- **FAILURE**：O13/O24 全 ALLOW（数据面按预期）但 ECU 回执 post-state 与预期不符 → fail-closed
  → 不受信结算 → SUSPEND 反馈 → TrustEvent RESTRICTED。

## 3. real-DB 证据
- 这些表（settlement_provenance_verification 以 operation_id 为键、trust_events、evidence_events/evidence_anchors）在隔离 MySQL
  （aegisdrive-rm2-mysql:33308/aegisdrive_rm2_test）真实写入并被测试重读断言（root_match/verified/denied_reason/trust service_status 方向）。
- 迁移链依据：`TestUp75RealDB` 全链 up1..up76 在真实 MySQL 重跑 PASS（stdout/07）。**未新增迁移号**。

## 4. 链终局：**明确归档证据**（诚实口径）
- 本环境 **Besu 未运行**，遵循 V2.9.2 §101.1"需要链终局的流程使用真实 Besu 或明确归档证据"——
  本项目采用 **明确归档链读（archivedChainReader）**：以已提交的、已 finalize 的链上状态归档作为锚定确认，
  与 WP-PROJECTION 的 ArchivedEventSource 同款诚实口径。on-chain root 与结算 evidence root 严格相等才可受托结算。
- **live-Besu 端到端保持 BLOCKED**（环境限制，不伪装成"本轮重跑通过"）。归档链读证明的是生产编排+数据结构链的正确性，非实时 RPC。

## 5. 诚实的限制（NOT 注水）
- live Besu 链终局为 BLOCKED（归档证据取代）。
- TransitionExecutor 由宿主绑定（fake，模拟 AuthorityRuntime 形成 SUSPENDED 能力 epoch 并复验），
  与 WP-FEEDBACK G6-FEEDBACK 一致：编排器/适配器语义真实验证，真实 DB 权威层持久化新 epoch 属后续 P1-1 生产接线。
- 数据面（AES-GCM/ECDH）未重写，仅做回执 post-state 比较（§100.1 明示保留成熟数据面）。

## 6. 验证命令与输出
见 commands/commands.txt 与 stdout/（01 build=0、02 E2E 全 PASS、03 短 PASS、04 全单元 PASS、05 gofmt 空、06 vet 空、07 up75 real-DB PASS）。

## 7. 变更提交
feat(ota): WP-OTA-E2E G7-E2E OTA production closed loop (authorize->O13->O24->receipt->evidence->settlement->TransitionCoordinator->Trust) + real-DB persistence + AuditBundle rebuild from operation_id

