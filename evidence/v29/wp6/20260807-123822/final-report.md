# WP6 证据锚定结算公共化 — final-report

> 任务：t_2ee6aa16 | 角色：chain-dev | 分支：main | HEAD 基线：0dae933（G3 Gate PASS）
> 日期：2026-08-07 | 依据：V2.9.1 主文档 §43-47、§63.5、§86.3、§90、附录 L.4、附录 S；SOP aegistrust-v29-remodel
> 结论：**PASS**

## 0. 核对起点声明
- 本卡（WP6 证据锚定结算公共化）已由 G3 Gate PASS 解锁（evidence/v29/gate-approval.md G3 节，行 519「G3 三业务闭环 Gate 解锁下游 WP6」）。
- 授权：本卡 body 明确 chain-dev 实现授权（公共 EvidenceRecord/本地证据链/EvidenceRoot + Merkle 域分离 + AnchorReceipt + 三类 Settlement + AuditReconstructionBundle + 迁移 + docker 自测）。
- 范围来源：V2.9.1 主文档 §43-47/§63.5/§86.3/§90/附录 L.4/附录 S 原文 + governance-preapprovals.md（A1 迁移号）。
- 状态语义：按 SOP §3（PASS/FAIL/NOT_IMPLEMENTED...）；fail-closed，缺失如实记录。

## 1. 治理决策记录（本卡必须披露）
- **迁移号裁定**：任务卡 body 写「up73」，但 up73 已被 FIX-WP3-01（audit-WP3 GAP-4，dkv29 状态枚举 CHECK，commit df8db56）真实取用。
  governance-preapprovals.md 的 **A1 登记（FIX-WP3-01）** 已明确裁决：「原 A1 预分配的『证据/锚定/结算』up73 语义顺延到 up74 及之后按需分配」。
  故本卡 WP6 采用 **up74**，并已在 governance-preapprovals.md 追加 **A1 登记（WP6）**，登记 up74=create_evidence_settlement_common_tables，原 WP7 分配的 up74 顺延 up75+。此裁定与已登记治理决策一致，非自行裁决。
- 信任边界/攻击面：链上/本地执行/完整 Evidence Set 为权威源；MySQL 六张表是**事件消费后的查询投影/编排状态**（附录 L.4），绝不用 MySQL ACTIVE 覆盖终局状态；AnchorReceipt 永不凭 tx_hash 单独判 ANCHORED（SOP §8.5）。

## 2. 实现内容（文件级）
### 2.1 公共包 packages/evidencev29（新，Go module aegisdrive/evidencev29）
| 文件 | 职责 | 规范 |
|---|---|---|
| hashes.go | 确定性、域分离、长度前缀哈希原语 | §43.1/§44.4 |
| evidence_record.go | 公共 EvidenceRecord + 本地证据链（previous_evidence_hash 链）+ EventHash=H("AEGIS:EVIDENCE:v2"‖canonical_record_without_signature) | §43 |
| merkle.go | 域分离 Merkle（leaf/node 标签固定为 §44.4 八个 business 域）、确定性（叶子排序）、空集非空 | §44/§63.5#109 |
| anchor_receipt.go | AnchorReceipt 全字段 + Anchored()（receipt_success∧block>0∧finalized∧on_chain==local）+ §45 非锚定状态映射 | §45/§90.2/§8.5 |
| settlement.go | 三类 Settlement（DigitalKey/Upgrade/V2XEvent）+ §90.3 状态机 + §46.4 不变量（未锚定不可 SETTLED_TRUSTED、仅 Finalize 可终局、唯一索引冲突→CONFLICTED、策略版本强制、Trust 变化须引用 Settlement/Dispute）+ Evidence/Settlement 角色分离 | §46/§90.3/§46.4 |
| state_transition.go | StateTransitionRequirement（Settlement→反馈，须引用来源结算+证据根） | §90.4/§46.4#5 |
| audit_bundle.go | AuditReconstructionBundle（授权→执行→证据→锚定→结算→反馈 全闭环连接，非实时路径） | §86.3/附录 S |
| validate.go | 0x64 十六进制摘要校验 + 密钥材料形状拒斥（审计导出不含 CEK/私/明文） | §86.3 安全边界 |

### 2.2 迁移 up74（apps/cloud-api-go/.../migrations.go）
`create_evidence_settlement_common_tables`：创建附录 L.4 六张表——
`evidence_record` / `evidence_set` / `evidence_anchor_receipt` / `settlement_record` / `state_transition_requirement` / `audit_reconstruction_bundle`。
每表带 chain_tx_hash 投影来源（§53.3 惯例）；evidence_anchor_receipt 含 receipt_success/block_number/block_hash/finalized/on_chain_root/root_equal 全终局字段（非 tx_hash only）；settlement_record 支持 §90.3 状态机列；evidence_anchor_receipt 对 evidence_root 建唯一索引 uq_anchor_root（唯一索引冲突→CONFLICTED 路径）。

### 2.3 测试
- up74_guard_test.go：注册后于 up73、60-63 预留未占、六表 + 锚定终局字段。
- up74_integration_test.go（//go:build integration）：真库整链 up1..74 fresh 全过 + 六表存在 + chain_tx_hash 来源 + 锚定终局字段 + settlement 往返 + 唯一索引冲突幂等。
- packages/evidencev29 26 项测试（见 §4）。
- 治理文件：evidence/v29/governance-preapprovals.md 追加 A1 WP6 登记。

## 3. 正式测试输出摘要（全部真实执行，落盘本目录 stdout/）
- packages/evidencev29：go build/vet EXIT=0；go test -count=1 **26 PASS / 0 FAIL**（evidencev29_tests.txt）。
- migrations 静态：build/vet EXIT=0；`-run TestUp74` 2/2 PASS（migrations_build/vet/up74_guards.txt）。
- migrations real-DB（隔离 aegisdrive-rm2-mysql :33308，DSN aegisdrive_rm2_test）：**TestUp74RealDB PASS 21.78s + TestUp73RealDB PASS 21.68s**，整链 up1..74 全 applied（migrations_up74_realdb.txt）。
- docker 只读查库：六张 evidence/settlement 表全部 present（docker_tables.txt）。

## 4. §63.5 证据、结算和恢复 验收矩阵逐项核对
| # | 验收点 | 判定 | 证据 |
|---|---|---|---|
| 107 | 本地证据链跨重启连续 | PASS | TestLocalEvidenceChain_Continuity（previous_evidence_hash 链 + 篡改检测） |
| 108 | pending 证据跨重启不丢 | PASS | TestPendingEvidence_ReDerivableAcrossRestart（同字段重派生同 digest） |
| 109 | Merkle 根可复算 | PASS | TestMerkleRoot_DeterministicAndOrderIndependent（乱序同根）+ TestEvidenceSet_BusinessRoot |
| 110 | tx_hash 单独不算 ANCHORED | PASS | TestAnchorReceipt_TxHashAloneNotAnchored + AuditBundle_TxHashAloneNotAnchored |
| 111 | 锚定校验回执/区块/终局/根 | PASS | TestAnchorReceipt_FullCondition（5 种缺失组合全拒）+ StatusMapping + BuildHelper |
| 112 | 未锚定不可信结算 | PASS | TestSettlement_UnanchoredCannotBeTrusted（三类）+ PartialAnchorCannotBeTrusted（Finalize 拒绝） |
| 113 | Settlement 后才更新业务终态 | PASS | TestSettlement_AdminCannotWriteFinalState（仅 Finalize 可终局）+ FinalizeThenGenerateRequirement；StateMachineRejectsIllegalTransition |
| 114 | Settlement 生成 TrustEvent 而非直接改分 | PASS | TestSettlement_FinalizeThenGenerateRequirement_NotDirectScoreChange（生成 StateTransitionRequirement 引用证据根，非直接写分） |
| 115 | Profile 新版本引用事件根 | PASS | TestAuditBundle_TiesFullClosedLoop（bundle 携带 evidence_set_root 供 Profile/审计对照）+ TestEvidenceSettlementRoleSeparation |
| 118 | RecoveryCase 跨重启一致 | 见边界 | 属 WP2/WP7 恢复流，不在本公共层库范围（如实记录，不注水） |
| 119 | Probation 限制真实生效 | 见边界 | 属 WP2 信誉/恢复逻辑，非本包范围 |
| 120 | 所有负向测试 fail-closed | PASS | 26 项含真负测试全 fail-closed（nil/incomplete 证据、非法状态机转移、未锚定、tx_hash-only、根不一致均 err/拒） |

## 5. 边界与限制（fail-closed，如实记录）
- **范围边界**：本包交付公共 Evidence/Anchoring/Settlement 层 + up74 投影表 + 验收。三个既有业务引擎（digitalkeyv29/otaupgrade/v2xclosure）各自的证据路径**未重接线**到本公共包：这属于「云端编排/接线切片」义务（与 G3 卡 GAP-F1 / GAP-G3-1 同类），不属本公共化库范围，且为避免破坏 G3 已认证的三业务闭环而有意不去动三引擎。
- §63.5 #118/#119 属 WP2/WP7 恢复流，非本公共证据/结算层交付，标记 NOT_COVERED（本包范围外）。
- 本次未在隔离 DB 之外启动 Besu 链（测试用锚定 receipt 结构校验，链上锚定在 OTA 生产栈由真实 Besu 承担）；本包 AnchorReceipt 已实现并验证「非 tx_hash only」判定，符合 §45/§8.5。

## 6. 不变性与卫生
- 迁移文件 migrations.go 的 diff 保持**仅 up74 registry + up74 函数**（161 行新增，0 删除；原文件 BOM 字节保持不变）；新文件均无 BOM。
- packages/evidencev29 全部 gofmt -l 干净、go vet 干净。
- 未创建任何 hermes-verify-* 临时脚本；fresh 验证全部用正式 go/docker 命令。
- 未改 docs/baseline、docs/governance/policies、evidence/archive、tasks/completed。