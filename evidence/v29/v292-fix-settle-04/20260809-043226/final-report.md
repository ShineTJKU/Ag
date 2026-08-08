# FIX-V292-SETTLE-04 — 旧 3 OTA 结算补齐 + 引用完整性修复 (final-report)

> 日期: 2026-08-09 | 任务: kanban t_06010d48 (chain-dev 部署/数据整改)
> 起点声明(rule 6): 开工先读 evidence/v29/v292-fix-settle-03-audit/20260809-041933/audit-report.md (FAIL, GAP-A/B/C/D)
> 结论: **PASS** — GAP-A/B/C/D 全部消除。BASE COMMIT: ef175e9d（当前 HEAD=本卡 BASE COMMIT）。

## 0. 授权确认与范围
任务卡 body 明示 chain-dev 部署/数据整改授权；ALLOWED 含 evidence/v29/v292-fix-settle-04/&lt;ts&gt;/。
采用审计消除方式 **选项 (a)：改造既有数据**（非改卡口径）——将 3 个旧 OTA op 的 evidence batch
重锚定到生产 QBFT 8555 并经生产 daemon（resident anchor-worker + settlement-feedback-worker）出真结算；
非以新 op 代替旧 3 op；未 mock/fallback；DB 改动前完整备份（pre-change-backup/）。
未创建 hermes-verify-* 临时脚本。

## 1. GAP-A (BLOCKER) — 3 个旧 OTA op 真结算消除
卡准则: settlement_outbox 3 个 BLOCKED (1b35390a/2b2fe606/89acaaa3) 转为真 SETTLED；
settlement_record 落真行（真实 receipt + block_number + finality 跨验证者）；up79 约束生效（先 ANCHORED 后 SETTLED）。

### 1.1 根因
旧 3 op 共享批 BATCH-1786214164271560426-evidence-worker，原锚定在旧假 8545 链
（block=12046, tx=0x0942c0e4）；settlement-feedback-worker 重验证时 on-chain root 与 local root 不符
（旧假锚在 QBFT 链上不存在）→ 依 D2 hard rule 正确 fail-closed 为 BLOCKED。
另：outbox 行在重锚定后仍携带旧假 tx_hash/block_number（Phase 1 重锚定只更新 evidence_batches/evidence_events，
publishSettlementHandoffs 的 ON DUPLICATE 不覆盖既有 BLOCKED 行），故首次重试被执行为
"transaction 0x0942c0e4 not found on chain — fabricated anchor DENIED"，再次正确 BLOCKED。
整改将其 outbox 行的 tx_hash/block_number/contract_address 校正为真实重锚值（见 §1.2）。

### 1.2 数据整改 + 生产 daemon 驱动
- Phase 1（重锚定）: evidence_batches 批 -> BATCHED 并清 tx/block/anchor 域；清 evidence_anchors 6 行、
  chain_anchors 1 行（旧假锚残留）；clear evidence_events 旧锚域。resident anchor-worker 重新提交：
  **批次 ANCHORED，tx=0x5b11dc4e443f80fc1cd619d8e1378183b8a971aa91b48f6804ea2e4e508e4622，block=9966**，
  registry=0xda325e0f, signer=0x7e42dee。on-chain root=e5366b87（=local merkle_root，从事件 data 解出）。live RPC 8555 独立回读:
  eth_getTransactionByHash=ok(block 0x26ee/to 0xda325e0f/from 0x7e42dee), eth_getTransactionReceipt status=0x1(1 log
  EvidenceBatchRegistered), eth_getBlockByNumber(0x26ee) hash=0x309e7257, net_peerCount=0x4 (跨4验证者终局),
  eth_getCode(0xda325e0f)=len13220(真合约)。
- Phase 2（重结算）: operations 3 op COMPLETED->ANCHORED, settlement_outbox 3 行 BLOCKED->PENDING
  (并校正 tx/block/registry)。resident settlement worker 产出 **3 个真结算**（日志 20:36:12）:
    fcdf9149  <- 1b35390a  SETTLED_TRUSTED  block9966  tx0x5b11dc4e
    4986ab15  <- 2b2fe606  SETTLED_TRUSTED  block9966  tx0x5b11dc4e
    549745da  <- 89acaaa3  SETTLED_TRUSTED  block9966  tx0x5b11dc4e
  settlement_outbox msg1/2/3 -> SETTLED；operations 3 op -> COMPLETED（terminal_at 20:36:12）。
- up79 真锚约束: trg_settlement_require_anchor_insert/update 生效；3 个新 SETTLED 行 anchor
  (evidence_set/anchor batch) 状态=ANCHORED + 真 tx + block>0 -> 约束通过（先 ANCHORED 后 SETTLED）。
- **诚实说明（分类真实）**: 3 op 现为 SETTLED_TRUSTED(transition=NONE)，因 operation 作用域的
  evidence_events 无 adverse 信号（risk_level=NULL, event_type=OTA_EVENT）；同批内 HIGH 的
  V2X_TRUST_EVENT 行 operation_id=NULL 不归属任何 op，故不计为 adverse。这是 worker 依当前行证据的
  真实判定，非伪造。旧假锚时代的 adverse denied_reason（OTA_FLASH_RECEIPT_MISMATCH / gateway binding replaced）
  是旧假结算路径产出，已随孤引用清理（见 §2）；重新结算如实反映这些结算依据已失效。

## 2. GAP-B (MAJOR) — 引用完整性消除
消除方式: **清理孤引用**（补行会重建假数据，被 禁止 mock/fallback 约束否决）。
- 数据事实: ca640dce(2b2fe606)/59d530f6(1b35390a)/d978856a(89acaaa3) 均见于
  evidence/v29/v292-fix-settle/pre-cleanup-backup/settlement_record_fake_backup.txt —— 属 AUDIT-1 假锚清理
  已从 settlement_record 删除的 **Fake 结算**（fake anchor block=1234567 / tx=8c40cd1c..9dac3120..）。
  它们残留的 provenance/requirement 行引用已不存在的 settlement_record -> 孤引用。
- d978856a 澄清: 是 op 89acaaa3 的旧 Fake 结算（SETTLED_TRUSTED, fake anchor block=1234567,
  chain_tx_hash=9dac3120…），AUDIT-1 已清 settlement_record；其 provenance 行 (b09094c2, block=500)
  为假锚残留 -> 孤引用，清理。
- 清理: DELETE settlement_provenance_verification 3 行（59d530f6/d978856a/ca640dce 对应或引用行）+
  DELETE state_transition_requirement 2 行（source_settlement_id=59d530f6/ca640dce）。删除前已备份到
  db-orphan-provenance-rows.txt / db-orphan-requirement-rows.txt（并含于 pre-change-backup）。
- 复验（无孤儿）: LEFT JOIN settlement_record 检全部 state_transition_requirement 与
  settlement_provenance_verification -> **0 行**。全库无 source_settlement_id/settlement_id 指向不存在结算记录。

## 3. GAP-C (MINOR) — 双 HEAD
- 实现时点 HEAD = ef175e9d（数据重置/重锚/重结算发生时的当前 HEAD；无源码改动）。
- 证据提交 HEAD = 见 git-head.txt（提交后回填）；evidence 提交仅含 evidence/v29/v292-fix-settle-04/。

## 4. GAP-D (INFO) — provenance 整表快照
db-provenance-verification-full.txt 快照 **整表（WHERE 过滤条件 = 无，4 行）**，含全列；
注明过滤条件。快照显示 4 行均 root_match=1/finalized=1/verified=1，platform 独立
(chain-anchor-plane vs evidence-settlement-plane, G4 GAP-1 自锚禁止满足)。

## 5. 测试 (formal, 可重跑)
- go build + go vet (settlement/anchor/deposition/transitionexec/chain) exit 0——源码未变，树健全。
- real-DB SELECT + docker inspect 生产 worker env（CHAIN_MODE=qbft, AEGIS_CHAIN_RPC_URL=
  http://qbft-validator-1:8545, AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY=0xda325e0f,
  ANCHOR_SIGNER_ADDRESS=0x7e42dee; PK 已 redact）。
- live RPC 8555 独立回读 0x5b11dc4e（见 §1.2）+ net_peerCount=0x4。
- worker 容器运行: aegisdrive-cloud-anchor-worker / aegisdrive-cloud-settlement-feedback-worker Up，无错误循环。

## 6. 合规与边界
- 迁移链: schema_migrations max=79, COUNT=75（=1..59 ∪ 64..79），60/61/62/63 预留未占，无 80+；
  源码注册表同（max=79,count=75,无80+,60-63未注册）。**未新增迁移号**（纯数据整改）。无需 A1 新登记。
- 未触碰 docs/baseline|governance|evidence/archive|tasks/completed；未 git add -A。
- DB 改动前备份: pre-change-backup/settle04_pre_backup_root_<ts>.sql（mysqldump --single-transaction
  --no-tablespaces, 105354B, --no-tablespaces 规避 PROCESS 告警）。
- 区块链未进入实时控制关键路径（仅证据/状态锚定）。
- 工作区其余 ~9613 个未提交变更（TASK-002 已知 backlog）未触碰；本卡仅新增 evidence 目录。

## 7. FINAL STATUS
**PASS**（旧 3 OTA op 真结算 + 引用完整性闭合 + GAP-C/D 记录，非注水）
- GAP-A BLOCKER: 3 旧 op settlement_outbox BLOCKED->SETTLED（真），settlement_record 3 真行
  (receipt 0x5b11dc4e + block9966 + net_peerCount 0x4), up79 生效 -> 消除。
- GAP-B MAJOR: 全库无孤引用（5 孤儿行清理 + LEFT JOIN 复验 0 行）+ d978856a 假锚残留澄清 -> 消除。
- GAP-C MINOR: git-head.txt 双 HEAD 记录。
- GAP-D INFO: provenance 整表快照 + WHERE 说明。
- 诚实类目: 结算分类 SETTLED_TRUSTED(transition=NONE) 依据当前 operation evidence（无 adverse 信号），
  与高性能 V2X 证据不归属 op 之事实；非伪造。旧假锚 adverse 依据随孤引用清理一并失效并被如实记录。

— chain-dev (部署/数据整改), 2026-08-09
