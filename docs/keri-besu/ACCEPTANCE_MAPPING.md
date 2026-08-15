# AegisDrive KERI–Besu 验收映射（KB 工作包 → VVP 验收标准）

| 字段 | 值 |
|------|-----|
| 创建日期 | 2026-08-15 |
| 来源 | AD-KB-VVP-001（docs/keri-besu/04_AEGISDRIVE_KERI_BESU_VVP.md，PROPOSED） |
| 工作包 | AD-KB-PLAN-001（docs/keri-besu/03_AEGISDRIVE_KERI_BESU_TASK_PLAN.md，PROPOSED） |
| 状态 | **HISTORICAL KB-00 SNAPSHOT（PROPOSED 基线）** — 实际执行状态见 `evidence/current/KERI-BESU/` 与 `05_AEGISDRIVE_KERI_BESU_COMPLETION_REPORT.md`（2026-08-15 终审整改后） |

本映射从 AD-KB-VVP-001 的验收标准 ID 派生。每条映射仅表示「该工作包完成时必须
满足哪些 VVP 标准」，不代表已实现。Evidence Levels（E0..E5，VVP §2）与
Final Acceptance Matrix（VVP §26）为每项标准的最低证据等级约束。

## 基线 Gate（KB-00 及每个工作包开工前）

| KB | VVP 标准 | 说明 |
|----|----------|------|
| KB-00（+每个 WP 前置） | V-BASE-01 | branch / HEAD / worktree 确认 |
| KB-00（+每个 WP 前置） | V-BASE-02 | 运行态：docker ps、verifier image、MySQL、Besu chainId/blockNumber/contract address |
| KB-00（+每个 WP 前置） | V-BASE-03 | 记录：KEL event/AID count、control_states count、orphan count、checkpoint count、witness receipt count（KB-00 中 control_states=15 / kel=2 计数 UNVERIFIED，见 AUDIT_KERI_WITNESS_LEDGER F-6） |

## KB-01 Authority Bypass Remediation

| VVP 标准 | 说明 |
|----------|------|
| V-KB01-01 | production writer 唯一且权限正确（对应任务 1 Writer Inventory + 任务 3 DB Role Split） |
| V-KB01-02 | orphan 分类/隔离，cannot authorize（任务 4） |
| V-KB01-03 | Fake DB State（subject valid + status ACTIVE + KEL absent）→ DENY/BLOCKED |
| V-KB01-04 | Stale Projection（projection sequence < KEL）→ REJECT |
| V-KB01-05 | Cross-AID（A 状态复制给 B）→ REJECT |
| V-KB01-06 | Restart：MySQL + verifier 重启后 same authoritative KEL |
| V-KERI-01..09（回归） | 不得破坏 KERI 回归（qb64/SAID/Ed25519/threshold/sequence/prior/next-commitment/fork/recovery） |
| V-FORK-02 | DB 强行标 ACTIVE 一条 branch → 不得授权（负向） |
| V-AUTH-02 | KERI valid 但无 chain finality → 新 authority NOT ACTIVE |
| VVP §23 Database Review | least privilege / migration reproducibility / append-only KEL / projection provenance / seed isolation / no unsafe upsert / no orphan authority / authorization query filters |

## KB-02 KeriControlRegistry

| VVP 标准 | 说明 |
|----------|------|
| V-CHAIN-01..03 | transition digest：Go=Solidity 同输入同 transitionId；任意字段变化 → ID 变化；chainId/registry 域隔离 |
| V-CHAIN-04 | replay：同 transition 重复 → REJECT 或 IDEMPOTENT，epoch 不得双增 |
| V-CHAIN-05..06 | 访问控制：非 registrar endorse → REVERT；同 registrar 两次 endorsement 只计一次 |
| V-CHAIN-07 | below quorum → cannot finalize |
| V-CHAIN-08 | wrong previous head → REJECT |
| V-CHAIN-09 | proposedEpoch <= currentEpoch → REJECT |
| V-CHAIN-10 | same aid+sequence 不同 SAID → FORK |
| V-FIN-01..08 | finality：sendTx 成功≠FINALIZED；receipt failure FAIL；block=0 NOT FINALIZED；无预期 event FAIL；transitionId 不匹配 FAIL；readback mismatch BLOCKED/FAIL；wrong chain/registry REJECT |
| V-FORK-01..03 | equivocation both stored + chain FORKED + capability frozen；DB 强制 ACTIVE 不得授权；恶意 registrar below quorum 不激活 |
| V-REC-01..03 | 合法 recovery PASS；旧 recovery replay REJECT；仅链治理无 KERI recovery 不能恢复 |
| VVP §22 Smart Contract Review | access control / replay / state transition / reentrancy / integer / proxy upgrade / storage collision / unbounded arrays / endorsement bitmap / duplicate registrar / registrar set rotation / emergency suspend / recovery authorization |

## KB-03 Registrar Backer Service

| VVP 标准 | 说明 |
|----------|------|
| V-RB-01..07 | 合法 RB PASS；缺 Seal FAIL；metadata 绑定 chainId/registry/submitter；Registrar≠Witness；未授权 RB→no-backend FAIL；backer rotation 旧 set 批准前 NOT ACTIVE；独立验证 trace 证明（非 centralVerifierPass=true） |
| V-KEY-01..04 | 四类密钥（Controller/Registrar/Tx/Validator）分离；registrar 进程读不到 controller 私钥；validator 失陷不能 endorse；单 registrar 不能 below-quorum 激活 |
| V-AVL-01 | registrar down → below quorum → PENDING（不能 ACTIVE） |
| V-AVL-06 | registrar retry 不得重复计票 |

## KB-04 KERI RB Profile Integration

| VVP 标准 | 说明 |
|----------|------|
| V-RB-01..07 | RB profile 语义（seal / metadata SAD / backer set / rotation / RB↔NRB） |
| V-KERI-01..09 | KERI 回归不变量保持（RB 是 profile 叠加，不改 KERI 内核） |
| V-KEY-01..02 | 关键 AID 的 registrar/controller 密钥分离 |
| V-AUTH-02 | RB AID 未获治理最终性 → 新 authority NOT ACTIVE |

## KB-05 Production KERI → Besu Bridge

| VVP 标准 | 说明 |
|----------|------|
| V-CHAIN-01..03 | transition builder 与链上 ID 一致、域隔离 |
| V-CHAIN-04 | proposal worker retry 幂等（epoch 不双增） |
| V-CHAIN-05..07 | endorsement 访问控制与 quorum |
| V-FIN-01..08 | 真实最终性链：txHash→receipt success→block>0→event→transitionId→readback（VVP §19） |
| V-AVL-03 | Besu RPC down → new transition pending |
| V-AVL-07 | worker retry 同 transition 幂等 |
| V-AUTH-02 | 桥未 finalize 前不得产生新 authority |

## KB-06 Governance Projection + Dual Authorization

| VVP 标准 | 说明 |
|----------|------|
| V-AUTH-01..10 | 双状态授权：happy path ALLOW；local-only NOT ACTIVE；chain-only REJECT；SAID/sequence/epoch mismatch REJECT；suspended DENY；forked DENY/FREEZE；offline expired DENY；offline valid 按 TTL policy ALLOW |
| V-KB01-03..05 | fake DB state / stale projection / cross-AID 负向保持 |
| V-KB01-02 | orphan 状态 cannot authorize |
| VVP §29 Projection Integrity | control_states MUST 带 provenance（kel_event_said/kel_sequence/kel_head_digest/verification_bundle_digest/chain_transition_id/chain_control_epoch/chain_status/projection_version） |

## KB-07 Besu → KERI Finality Seal

| VVP 标准 | 说明 |
|----------|------|
| V-ACK-01..09 | receipt 全 normative fields；确定性编码（同输入同 digest）；合法 ixn seal ACK ACCEPTED；wrong chain/transition/AID REJECT；旧 seal 重放到新 epoch REJECT；finalize 前 ack REJECT；L2 无 ack NOT ACTIVE |
| V-FIN-01..08 | receipt 来源必须是真实最终化（非 tx 发送成功） |
| V-KERI-01..09 | seal ixn 不破坏 KERI 语义回归 |
| V-AVL-05 | verifier restart 后 sequence 不重置（seal 状态持久） |

## KB-08 Settlement → KERI Remediation

| VVP 标准 | 说明 |
|----------|------|
| V-REM-01..05 | 恶意 OTA → Evidence → Settlement → REQUIRE_ROTATION；旧 capability SUSPENDED；无 Settlement→modify KERI current key 代码；合法 remediation（new rot + quorum + finality）SATISFIED；要求 RECOVER 只做 ROTATE → NOT SATISFIED |
| V-FORK-02 | 结算结果不得通过 DB 伪造 authority |
| V-AUTH-07 | 被 suspension 的能力 → DENY |
| VVP §33 | Settlement 权限边界：可 REQUIRE_ROTATION/RECOVERY/SUSPEND_CONTROL/REVOKE_CAPABILITY；MUST NOT edit KEL / generate replacement event / overwrite KERI current key |

## KB-09 Multi-Failure-Domain Deployment

| VVP 标准 | 说明 |
|----------|------|
| V-FD-01..05 | ≥多个独立 host/VM；独立 keystore；network partition 少数方 cannot activate；单 domain malicious below quorum 不能激活坏状态；validator role 不蕴含 registrar role |
| V-AVL-01..03 | registrar down→PENDING；一节点 down 仍 quorum 正常继续；Besu RPC down→pending |
| V-KEY-01..04 | 跨 failure domain 密钥分离 |
| VVP §35 | 只有证明 different host/VM、credentials、registrar AID、validator identity、independent process 才能声称 multi-failure-domain（否则仅 LAB_SINGLE_HOST_MULTI_NODE） |

## KB-10 Full E2E + Final Audit

| VVP 标准 | 说明 |
|----------|------|
| VVP §27 Final Gate（1-12 全项） | No CRITICAL/HIGH unresolved；No DB-only authority；No fake FINALIZED；Registrar quorum enforced；Existing KERI vectors unchanged；Fork freezes capabilities；Recovery stricter path；Besu receipt+readback proven；Authorization consumes dual state；L2 KERI acknowledgment proven；Settlement cannot forge KERI；Evidence complete |
| V-FORK-01..03 / V-REC-01..03 | 最终负向回归（fork/recovery 全场景） |
| V-REM-01..05 | settlement remediation E2E |
| V-AVL-04..07 | MySQL restart KEL 不丢；verifier restart sequence 不重置；registrar/worker retry 幂等 |
| VVP §28 Safe Claim Gate | 仅 KB-10 PASS 后才能对外宣称 Registrar-backed KERI / dual finality 已实现；仅 E5 PASS 后才能宣称多治理主体多 failure-domain 实验验证 |
| VVP §24-25 Evidence Bundle | evidence/keri-besu/<work-package>/<timestamp>/ + MANIFEST（commit/branch/dirty state/工具版本/Go/Besu/chainId/registry address/DB schema/policy digest/commands/status）+ hashes.sha256 |

## 证据等级矩阵（VVP §26 Final Acceptance Matrix）

| 能力 | 证据等级 |
|------|----------|
| KERI Crypto | E1/E2 |
| Durable KEL | E2/E3 |
| Authority bypass | E3/E4 |
| Registrar | E2/E3/E4 |
| KeriControlRegistry | E2/E3/E4 |
| Fork/Recovery | E4 |
| KERI→Besu | E3 |
| Dual Authorization | E3/E4 |
| Besu→KERI | E3/E4 |
| Settlement Remediation | E3/E4 |
| Multi-domain claim | E5 |

> 映射状态：PROPOSED。任何 KB 工作包实现开始前，须由独立 pre-audit 复核本映射
> 与 VVP 的一致性；映射变更走 AD-KB-PLAN-001 §7 变更控制。

