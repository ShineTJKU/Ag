# RM2-02 PROPOSED 范围分析 — ControlState DB + KeyStateCheckpoint + 合约 + live QBFT E2E
> PROPOSED / NOT_CANONICAL —— 非受控基线，不据此编码。仅作待冻结草案。
> run-id: evidence/rm2/rm2-02/20260809-225304 @2026-08-09T22:53 (+08:00)
> 依据（受控文档）: 2026-08-09_RM2_D2_baseline §9-13（control_states/control_events/KeyStateCheckpoint/合约）、
> §110 G1；RM2-ADR-001 DECISION-02；RM2-00B_migration_plan M1=80/M2=81（PROPOSED）；RM2-ROADMAP P2。
> 本草案在 RM2-G3 PASS（证据 20260809-214759）后起草细化，**仍需各自授权卡 + 治理批准**（G3 final-report 明示）。

## 1. 定位
RM2-02 = Control Plane **落库与锚定层**（D2 Layer A）。RM2-01（keripy verifier）产 VerifierControlState 语义，RM2-02 落 control_states/control_events 并生成 KeyStateCheckpoint 上链（KeyStateCheckpointRegistry.sol）。两者共同成立 G1（D2 §110）。链上=锚（checkpoint digest/evidenceRoot/policyVersionHash），**不是认证替代**（ISE-R 主线：认证在端/云，链上锚定可验证状态与证据）。

## 2. 数据模型（D2 §9-11 冻结口径，实现期不得改）
control_states（§9）: subject_id PK / aid / sequence_number / latest_event_digest / previous_event_digest /
current_key_digest / next_key_commitment / witness_state_digest / status / verified_at / verification_source / version / timestamps
- status: ACTIVE / ROTATING / DISPUTED / FORKED / RECOVERY_REQUIRED / REVOKED / CLOSED
- 索引: UNIQUE(aid) / INDEX(status) / INDEX(sequence_number)

control_events（§10，append-only）: UNIQUE(aid, sequence_number, event_digest)；same aid+seq 不同 digest → CONTROL_FORK + status=FORKED

key_state_checkpoints（§11）: checkpoint_id BINARY(32) / subject_id / aid / sequence_number / event_digest /
previous_event_digest / current_control_key_hash / next_control_key_commitment / identity_epoch /
approval_evidence_root / policy_version / state_digest / status / chain_id / tx_hash / block_number / timestamps
- status: PROPOSED / VERIFIED / FINALIZED / DISPUTED / SUPERSEDED

## 3. state_digest canonical（D2 §12）
Canonical SHA256，统一 canonical encoding（实现期须给出确定性序列化次序，防跨实现分歧；参考 ISE-R golden-vector 纪律）。

## 4. KeyStateCheckpointRegistry.sol（D2 §13）
链上只保存 checkpointId / subjectHash / sequenceNumber / stateDigest / evidenceRoot / policyVersionHash / status。
事件: CheckpointProposed / CheckpointFinalized / CheckpointDisputed / CheckpointSuperseded。完整 KEL 不上链。
对齐 4-validator QBFT（Besu），与既有锚定 Settlement 链路同栈。合约须过独立审计（本角色交付纪律：不自己给自己盖章）。

## 5. 迁移规划（PROPOSED，卡片冻结时复核）
- M1=**80** control_states/control_events（RM2-02A）
- M2=**81** key_state_checkpoints + KeyStateCheckpointRegistry.sol 部署（RM2-02B/02C，合约侧单独部署）
- 主仓库当前最大 up85（up82-85 已存在），**up80/up81 空缺**。60/61/62 预留不可占。
- 需治理批准编号；实现沿用现网模式（/go:build + 真实 MySQL 集成测试 + upN_integration_test.go）+ 合约 test（攻击场景：重入/越权/重放）。

## 6. 与 RM2-01 的分工边界（写入卡以防误解）
- RM2-01: keri-verifier service（Python）+ Go ControlState adapter（消费 VerifiedControlState）+ E2E-01 前半段。不重复建表。
- RM2-02: control_states/control_events/KSC 落库 + KSC 合约 + checkpoint 上链 + live QBFT E2E 后半段。
- 本卡实现前提问题留给治理（见 verification-report 结论 3）: 是否等 RM2-01 PASS 联动，或允许 RM2-02A 并行（需显式授权）。

## 7. 验收草案（卡片冻结时的起点，需 team-lead/auditor 复核）
- control_states/control_events: 真实 verifier 输出写入 + CONSTRAINT_FORK 检测；/go:build 集成测试对 REAL MySQL（aegisdrive_rm2_test@33308）。
- KeyStateCheckpoint: PROPOSED→VERIFIED→FINALIZED 状态机 + SUPERSEDED；state_digest canonical 重算等价。
- 合约: 部署到 Besu；CheckpointProposed/Finalized 事件上链；攻击测试（越权改状态被拒 / 重放被拒 / checkpointId 冲突被拒）。
- live QBFT E2E: 4-validator 终局后 checkpoint 上链 → 读取 digest 与 DB 一致；回归既有 RM2-04/06 不破坏。

## 8. BLOCKED 记录（本 run 未编码）
- 无 tasks/active/RM2-02-*.md、无授权字样、迁移 PROPOSED、RM2-01 上游 BLOCKED —— fail-closed，不编码。
- 本文件是 PROPOSED 草案；是否回收由 team-lead 决定。RM2-02 授权卡 + 治理批准后本草案可作细则底稿。

— chain-dev | 2026-08-09
