# RM2-02 KeyStateCheckpoint 生产读写调用链（production-callers.md）

> evidence/rm2/rm2-02/<ts> | 角色: chain-dev | 卡: tasks/active/RM2-02-CHECKPOINT.md (decision RATIFIED)

## 结论上限
KEY STATE CHECKPOINT = QBFT FINALIZED（真实上链，非仅 MySQL）。

## 完整生产链（RM2_P2_SCOPE_DECISIONS D/E）
```text
Gateway/controller -> KERI event -> verify(keripy) -> VerifiedControlState
  -> KeyStateCheckpoint (key_state_checkpoints DB, up81)
  -> KeyStateCheckpointRegistry.propose()  [QBFT tx]
  -> QBFT Finalized (on-chain CheckpointFinalized)
索引: control_states/control_events (RM2-01 up80) -> key_state_checkpoints (RM2-02 up81)
```

## 真实验证链（本卡 E2E，apps/cloud-api-go/cmd/e2e_checkpoint_chain）
```text
MySQL key_state_checkpoints:   InsertProposed(PROPOSED)
   -> KeyStateCheckpointRegistry.propose(...)   [chain tx, block=B]
   -> GetCheckpoint() 存在 && status=PROPOSED && stateDigest==computed
   -> DB MarkVerified (VERIFIED, verified_at, anchor tx/block/chain)
   -> KeyStateCheckpointRegistry.finalize(...)  [chain tx, block=B+1]
   -> IsFinalized()==true
   -> DB MarkFinalized (FINALIZED, finalized_at)
   -> DB.block_number == chain finalize block   (DB==chain 一致性)
   -> GetCheckpointEvents(eth_getLogs) 读回 CheckpointProposed (id/seq 匹配)
DISPUTED / SUPERSEDED 路径同链上状态机验证。
```

## 生产代码位置（调用入口）
| 层 | 文件 | 职责 |
|----|------|------|
| DB 迁移 | apps/cloud-api-go/internal/infrastructure/migrations/up81.go | key_state_checkpoints 表 |
| DB 写/读 | apps/cloud-workers-go/internal/controlstate/checkpoint_store.go | InsertProposed / MarkVerified / MarkFinalized / MarkDisputed / MarkSuperseded / Get / LatestForSubject |
| canonical 摘要 | apps/cloud-workers-go/internal/controlstate/key_state_checkpoint.go | ComputeStateDigest / EnsureCheckpointID / ValidateStateDigest |
| 合约 | contracts/contracts/KeyStateCheckpointRegistry.sol | propose / finalize / dispute / supersede / getCheckpoint / isFinalized |
| 合约 client | apps/cloud-api-go/internal/infrastructure/besu/checkpoint_registry.go | PackCall ABI + tx 签名 + eth_getLogs 事件读回 |
| Besu 客户端增强 | apps/cloud-api-go/internal/infrastructure/besu/client.go | GetSyncing / WaitForNodeSync（交易池同步门） |
| 部署工具 | tools/deploy_checkpoint_contract.py + contracts/scripts/deploy_checkpoint.js | 部署到真实 QBFT + 授 CHECKPOINT_WRITER_ROLE |
| 链写驱动 | contracts/scripts/checkpoint_ops.js | propose/finalize/dispute/supersede 单步驱动 |
| E2E | apps/cloud-api-go/cmd/e2e_checkpoint_chain + tools/e2e_checkpoint_chain_test.py | 全链路真实验证 |

## 信任边界（对抗性设计）
- 链上只锚定 checkpointId/subjectHash/seq/stateDigest/evidenceRoot/policyVersionHash/status —— 完整 KEL 不上链（§13）。
- 仅 CHECKPOINT_WRITER_ROLE 可写；propose 幂等（同 checkpointId 拒绝重复）。
- state_digest 由链下独立重算（Go canonical 或 Python 第二实现），链上不校验——它不是认证，只是锚定的摘要事实。
- DB FINALIZED 仅来自链上 CheckpointFinalized 锚定（finalized_at + tx_hash + block_number），绝不伪造。

## 诚实限制
- 本卡 endpoint 实测为 aegisdrive-besu-rpc:8545（RM2 开发栈健康链，block≈50417）。任务卡标注的 p07-besu-validator-1:8555 节点出现 Besu 已知同步器缺陷
  (IllegalStateException: Attempt to start an already started synchronizer) 导致其 txpool 禁用、区块卡在 0xb1b3，无法接受交易。
  部署与 E2E 因此改用 8545 实链完成（规则 #7：真实路径重跑 + 记录差异，不掩盖）。chainId=20261209 与 8555 相同。
- checkpoint 生产接线进 AuthorizeTyped step-2（连续控制硬门禁）不在本卡范围（RM2-02 交付 checkpoint 本身；接线属后续）。

— chain-dev | 2026-08-09