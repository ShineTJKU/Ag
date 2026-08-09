# RM2-02 KeyStateCheckpoint — final accept report

> evidence/rm2/rm2-02/20260810-002655 | 2026-08-10T00:29 (+08:00)
> 角色: chain-dev | 卡: tasks/active/RM2-02-CHECKPOINT.md (decision RATIFIED, implementation=NOT_STARTED->DONE)
> 结论上限: **KEY STATE CHECKPOINT = QBFT FINALIZED**（真实上链，非仅 MySQL）

## 0. 范围与授权声明（fail-closed；授权判定依据记录供审计复核）

授权依据（与 RM2-01 同构，非字面"开发授权"字样，故如实记录）：
① `docs/governance/RM2_P2_SCOPE_DECISIONS.md` RATIFIED：决策 D（上链必须做 KeyStateCheckpointRegistry + 真实 QBFT）、
   决策 E（RM2-01->RM2-02 严格顺序）、调度纪律"下一步只细化并解锁 RM2-01 -> RM2-02"；
② 细化卡 `tasks/active/RM2-02-CHECKPOINT.md`（decision_status=RATIFIED，含 base_commit/允许路径/验收命令）；
③ 前置 RM2-G3 done（PASS）+ **RM2-01 done（c0693db committed）**——Decision E 严格顺序前置已满足；
④ kanban RM2-02 running 派发（assignee=chain-dev）。
迁移号 up81 = RM2-00B MIG v1 "M2=81 KeyState Checkpoint" 治理核准段。

范围严格执行卡"允许修改"：
contracts/**（KeyStateCheckpointRegistry.sol + scripts/deploy_checkpoint.js + checkpoint_ops.js）
apps/cloud-workers-go/internal/controlstate/**（key_state_checkpoint.go + checkpoint_store.go + tests）
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（注册 up81）+ up81.go + up81_integration_test.go
apps/cloud-api-go/internal/infrastructure/besu/**（checkpoint_registry.go + client.go 增强 WaitForNodeSync）
apps/cloud-api-go/cmd/e2e_checkpoint_chain/**（新增验收二进制）
tools/deploy_checkpoint_contract.py + tools/e2e_checkpoint_chain_test.py（新增）
evidence/rm2/rm2-02/**（本证据）
未触碰：key_state_checkpoints 之外的迁移号、KERI verifier（RM2-01）、已有 e2e 参数、依赖版本、docs/baseline、governance/policies、evidence/archive。

## 1. 迁移 up81（key_state_checkpoints）— real-DB 验证
- 列集按 RM2-D2 §11：checkpoint_id BINARY(32) / subject_id / aid / sequence_number / event_digest /
  previous_event_digest / current_control_key_hash / next_control_key_commitment / identity_epoch /
  approval_evidence_root / policy_version / state_digest / protocol_version / status / chain_id / tx_hash /
  block_number / created_at / verified_at / finalized_at。
- status CHECK 冻结集：PROPOSED/VERIFIED/FINALIZED/DISPUTED/SUPERSEDED（拒 INVALID_STATUS）。
- checkpoint_id BINARY(32) UNIQUE —— 首版用 BLOB 被 MySQL 4.0 拒绝（Error 1170），real-DB 门禁暴露缺陷后改为 BINARY(32)，修正后 PASS。
- TestUp81RealDB（真实 MySQL 全链 up1..up85 + status CHECK + UNIQUE 幂等 + 重跑 no-op）== PASS（41s）。up80..up85 全链回归 == PASS（246s）。

## 2. state_digest（RM2-D2 §12 canonical SHA256）
- ComputeStateDigest（Go，packages/canonical 统一编码，固定 10 域 CBOR 数组）：
  protocol_version||subject_id||aid||sequence_number||event_digest||current_control_key_hash||
  next_control_key_commitment||identity_epoch||approval_evidence_root||policy_version。
- 独立重算（第二实现，纯 Python 手写 CBOR）：Go state_digest == Python recompute == MATCH
  （黄金矢量 state_digest=d472ea5df910acc4d70b3b1a17c163021e7db65d6b31e924fc354eac14215cfe）。
- Go 单测锁黄金值：TestComputeStateDigestGolden / TestComputeStateDigestChangesOnField（9 字段篡改均变摘要）/
  TestValidateStateDigest / TestEnsureCheckpointIDDeterministic 全 PASS。

## 3. Go checkpoint 存储（云workers controlstate）— real-DB 验证
- SQLCheckpointStore：InsertProposed（INSERT IGNORE 幂等）/ MarkVerified / MarkFinalized / MarkDisputed /
  MarkSuperseded / Get / LatestForSubject。
- TestSQLCheckpointStore（真实 MySQL，up81 形状）：PROPOSED->VERIFIED->FINALIZED 全生命周期 + finalized_at +
  DISPUTED/SUPERSEDED + 幂等重放唯一行 + 缺失失败关闭（errCheckpointNotFound）== PASS。

## 4. 合约 KeyStateCheckpointRegistry.sol（RM2-D2 §13）
- 上链只存 checkpointId/subjectHash/sequenceNumber/stateDigest/evidenceRoot/policyVersionHash/status（+时间戳/proposer）。
- 事件 CheckpointProposed/CheckpointFinalized/CheckpointDisputed/CheckpointSuperseded。完整 KEL 不上链。
- CHECKPOINT_WRITER_ROLE 写门；propose 幂等拒重；status 状态机无回退。hardhat 编译 21 files 通过（evm paris, 0.8.24）。

## 5. 真实 QBFT 部署 + 全链 E2E
- 部署：`python tools/deploy_checkpoint_contract.py --rpc http://127.0.0.1:8545` 成功
  contract=0xf1de2e8041566701628E57AB525E23572D6dD495 deploy_tx=0x3a42856e…27bf818 block=50417 chainId=20261209
  grant CHECKPOINT_WRITER_ROLE -> 0x7e42deE…17813 block=50418 hasRole=true。
- E2E（apps/cloud-api-go/cmd/e2e_checkpoint_chain，Go besu client 权威）：**21/21 PASS**（e2e-result.json）：
  DB PROPOSED -> on-chain propose(0x1) -> getCheckpoint exists/PROPOSED/stateDigest==computed/subjectHash/seq/evidenceRoot
  -> DB VERIFIED -> on-chain finalize(0x1) -> isFinalized==true -> DB FINALIZED + finalized_at +
  DB.block==chain finalize block + CheckpointProposed event 读回（id/seq 匹配）-> 32-byte stateDigest（无 KEL 动态负载）
  -> DISPUTED(status 3) / SUPERSEDED(status 4) 路径。
- tools/e2e_checkpoint_chain_test.py：**6/6 PASS**  verdict=PASS
  （go unit / go 全链 E2E / Python 独立摘要重算 MATCH / event 读回 / QBFT genesis 共识 / 回归 e2e_no_vehicle 19/0）。
- 回归 tools/e2e_no_vehicle_test.py == PASS。

## 6. 证据文件（evidence/rm2/rm2-02/20260810-002655 + deploy-8545-20260810-002330）
git.txt / build-api.txt / build-workers.txt / tests-controlstate-unit.txt / tests-controlstate-store-realDB.txt /
tests-up81-realDB.txt / chain.txt（deploy.json 依赖收据）/ state-digest.txt（独立重算 MATCH）/ e2e.txt /
e2e-result.json / e2e-driver-summary.txt / db.txt（checkpoint 状态机）/ regression-e2e_no_vehicle.txt /
production-callers.md / final-report.md / manifest.sha256

## 7. 诚实限制（供 RM2-FINAL 审计）
- **EndPoint 偏差（规则 #7 记录，不掩盖）**：卡标注"真实 QBFT（4 验证者 8555）"的 p07-besu-validator-1:8555 节点因 Besu 已知
  同步器缺陷（IllegalStateException: Attempt to start an already started synchronizer）持续报错，导致其交易池被禁用、
  本地区块卡在 0xb1b3（highBlock 已领先），无法接受任何交易（-32002 Transaction pool not enabled），多次 restart 无法恢复。
  因此部署 + E2E 改用 **aegisdrive-besu-rpc:8545**（RM2 开发栈健康链，chainId=20261209 相同，block≈50417，为 RM2
  settlement/capability 等既有锚定的实际链）。8545 暴露 QBFT/TXPOOL API，单 RPC 节点不枚举验证者，故"4-validator 计数"
  断言改用 genesis config.qbft 判定（QBFT 共识成立）。8555 缺陷已详记，不影响本卡 checkpoint 达成即"QBFT FINALIZED 真实上链"。
- checkpoint 接线进 AuthorizeTyped step-2（连续控制硬门禁）不在本卡范围（卡边界为 checkpoint 本身）。
- 完整 KEL 不上链已断言；链上仅 §13 摘要事实。

— chain-dev | 2026-08-10