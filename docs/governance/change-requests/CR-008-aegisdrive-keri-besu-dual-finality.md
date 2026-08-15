# CR-008 AegisDrive KERI-Besu 双最终性控制平面

| 字段 | 值 |
|------|-----|
| 状态 | **AUTHORIZED**（2026-08-15，KB-00 治理冻结提交批准） |
| 提交人 | KB-00 round-1 治理集成 Agent（GOVERNANCE INTEGRATION） |
| 提交日期 | 2026-08-15 |
| 授权日期 | 2026-08-15 |
| 关联能力 | control-plane/keri、chain-governance、control-state 治理、授权边界（capabilities.yaml 相关切片） |
| 关联任务 | KB-00（tasks/active/KB-00-GOVERNANCE-BASELINE.md）；KB-01..KB-10（AD-KB-PLAN-001，本 CR 授权后逐包释放） |
| 关联 ADR | ADR-012（PROPOSED） |
| 关联审计 | docs/audit/AUDIT_KERI_WITNESS_LEDGER.md（KB-00，DRAFTED） |
| 关联文档 | docs/keri-besu/01..04（AD-KB-ARCH-001 / AD-KB-SEC-001 / AD-KB-PLAN-001 / AD-KB-VVP-001，全部 PROPOSED） |

> 本 CR 依据 `docs/governance/templates/CR-template.md` 填写。状态经 KB-00 治理冻结
> 提交（`docs(governance): approve KERI-Besu dual-finality architecture baseline`，
> 2026-08-15）批准为 AUTHORIZED。实现仍按任务卡逐包释放（KB-01..KB-10），每个工作包
> 须经 Stage B 独立 pre-audit 后才进入实现（operating-policies.md §二：公共边界变化
> 必须先 CR，编码前必须 AUTHORIZED）。

## 1. 变更原因

当前系统存在两条平行可信链，它们在「控制状态生效」这一关键点上**从未汇合**：

```text
┌─ KERI → KEL → control_states → Authorization
└─ Evidence → Merkle → Besu → Settlement
```

结果：**区块链对 KERI 而言仍然可以被拿掉，而不影响**
`KERI → control_states → Authorization`（AD-KB-ARCH-001 §2）。区块链尚未成为车辆
身份控制体系中真正必要的安全组件。具体缺口（KB-00 审计核实）：

1. **无分布式 KERI Witness 网络** —— 当前仅 receipt data structure + local
   verification（G4-EVIDENCE.md:78-79；AD-KB-ARCH-001 §1.2）。
2. **KERI → KeyStateCheckpoint → Besu 无生产调用者** —— 仅 smoke/e2e 工具
   （cmd/e2e_checkpoint_chain/main.go:171、cmd/smoke_governance/main.go:67）；
   生产硬门（ota_permit_gate.go:154、acceptgate.go:418、digital_key_offline_lease.go:310）
   依赖只有工具能创建的行（RM2-02 final-report.md:82 明确接线属后续）。
3. **control_states 无 provenance 且被投影折叠读取** —— 授权门实际读
   gateway_identities.key_status（control_adapter.go:28-42），KERI 连续控制尚未成为
   授权硬门；目标模型要求 control_states 降级为带 provenance 的 derived cache
   （AD-KB-ARCH-001 §23-24）。

不改变更的代价：区块链对 KERI 控制平面始终是「可拆卸的装饰」，车辆关键控制状态
激活缺少跨治理主体最终性约束，且无法安全支持多机构（OEM/Supplier/Operator/
Regulator）共管的身份控制体系。

## 2. 当前问题

依据 `docs/audit/AUDIT_KERI_WITNESS_LEDGER.md`（KB-00，2026-08-15，DRAFTED）核实：

- **F-3**：无生产授权门直接消费 control_states；授权门读 gateway_identities.key_status
  （prod.go:28、control_adapter.go:28-42），control_states 仅被 GovernanceMaterializer
  只读折叠（internal/projection/governance.go:157-166，缺行→PENDING fail-closed）。
- **F-6**：「control_states=15 vs live kel_current_state=2」**UNVERIFIED** —— 仅见于
  未跟踪文档 AD-KB-ARCH-001:1085-1090；已提交证据仅有 G9-CUTOVER-GATE.md:14-19
  （2 条 RM2-11 测试占位行）。计数需 quiescent-DB 只读 SELECT 产出 dated 证据。
- **GAP-1**：无分布式 Witness 网络（receipt 数据结构 + 本地验证）。
- **GAP-2**：KERI→KeyStateCheckpoint→Besu 仅工具级，无生产调用者。
- **GAP-3**：identityfoundation FoundationStore 为内存 test double（store.go:10-12），
  生产 MySQL 读模型 governance_subject_projection 缺 provenance 字段。
- **GAP-4**：治理注册表漂移（ADR-010/011 未登记 decisions/README；CR-003 无物理文件；
  capabilities.yaml 摘要与叶子不一致等）—— 属治理收敛项，不阻塞本 CR 决策，但在
  KB-00 记录。

另：并行审计发现 `docker-compose.aegisdrive-final.yml:324-331` 设置
PROJECTION_SOURCE_MODE=besu 但 compose/env 未设置 PROJECTION_CONTRACT →
cmd/projection-worker/main.go:158-163 启动错误路径（需 env 覆盖）—— 待 adjudication。

## 3. 受影响范围

（越界清单对照 operating-policies.md §二）

- **控制状态权威模型**：control_states 由「读模型」降级为「带 provenance 的 derived
  cache」；新增 KEL↔链状态一致性语义。
- **链上治理状态机**：KeyStateCheckpointRegistry（Anchor 型）升级为
  KeriControlRegistry（分布式控制治理状态机，AD-KB-ARCH-001 §12-16）。
- **授权门**：AuthorizeTyped 控制门由 gateway_identities.key_status 升级为双状态门
  （local KEL + chain governance state，AD-KB-ARCH-001 §21-22）。
- **离线策略**：链不可达时新控制状态不得 ACTIVE（PENDING_GOVERNANCE，§33）；
  已有能力按 TTL policy 继续。
- **数据库角色**：引入 keri_verifier_writer / authority_runtime_reader /
  governance_projector / migration_admin 分权（§25）。
- **网络拓扑模型 / 部署拓扑**：multi-failure-domain（§35）。
- **证据格式**：control_states provenance 字段、LedgerFinalityReceiptV1 确定性编码。
- **验收条件**：AD-KB-VVP-001 全量（V-KB01 / V-CHAIN / V-FIN / V-AUTH / V-ACK /
  V-RB / V-REM / V-FD 等）。

## 4. 不受影响范围

- **KERI 密码学内核语义**：SAID 算法、canonical serialization、qb64、Ed25519、
  sequence/prior/next-commitment、pre-rotation、fork、recovery 语义一律不改
  （AD-KB-ARCH-001 §5；禁止 KERI SAID = keccak256）。
- **KERI wire 契约**（aid/event/signatures/receipts 形状）与既有 verifier 端点
  （/v1/events/verify、/v1/aids/{aid}/state、/v1/aids/{aid}/recover）语义。
- **Evidence Merkle 路径**（RFC6962、evidence_batches.merkle_root、anchor 锚定、
  settlement 反馈）不重构，只在其末端叠加 remediation 语义（AD-KB-ARCH-001 §28-30）。
- **docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**。
- keripy 1.3.6 测试/科研 oracle 保留（ADR-011 D-8）。

## 5. 设计决策

依据 AD-KB-ARCH-001（§4、§6、§12-16、§19-22）与 AD-KB-SEC-001（§5-6、§15-17）：

| 决策 | 内容 | 理由 |
|------|------|------|
| D-1 双最终性 | CRYPTO_VERIFIED（KERI）+ GOVERNANCE_FINALIZED（Besu）= ACTIVE_CONTROL_STATE | KERI 决定密码学有效性；Besu 决定联盟治理与业务效力；任一缺失不得进入业务 ACTIVE（§4） |
| D-2 Registrar-backed profile | 关键 AID 采用 PROFILE_RB_V1；Registrar 独立重验事件并提交 endorsement | 消除「central verifier says PASS」单点信任（§6、§9；SEC §9-10） |
| D-3 KeriControlRegistry | 链上分布式控制治理状态机（非 hash-anchor）：propose/endorse/finalize/ack/reportFork/suspend/recovery/supersede/remediation | 当前 KeyStateCheckpointRegistry 过于偏向 Anchor（§12-14） |
| D-4 ControlEpoch | 每次有效 root control transition 递增；能力绑定 rootControlEpoch，旧 epoch 能力自动 STALE | 单调防回滚；能力生命周期与治理最终性绑定（§20；SEC §16） |
| D-5 L1/L2 激活 | L1 普通 rotation：KERI_VALID→Besu_FINALIZED→ACTIVE；L2（root transfer/recovery/backer-set change）：加 KERI ixn seal ack → ACTIVE | L2 关键操作需要双向密码学约束（§19；SEC §26） |
| D-6 Witness/Registrar 严格分离 | Besu Validator ≠ KERI Witness；四类密钥隔离（controller/registrar/tx/validator） | 协议角色、密钥材料、进程、安全边界必须不同（§7-8；SEC §3） |
| D-7 链离线安全 | 链不可达：新控制状态 PENDING_GOVERNANCE，不得 optimistic ACTIVE；已有能力按 TTL 继续 | SP-09：chain outage creates no new authority（§33；SEC §32） |

备选方案与否决：
- 否决「把 KEL 全量复制进 Besu」（存储与 gas 不可行，违反 §10 链上不存完整 KEL）。
- 否决「Besu Validator = KERI Witness」（§7 明令禁止）。
- 否决「以 control_states 为权威」继续演进（§23 必须降级为 derived cache）。

## 6. 公共接口变化

（均为 **proposed**，未实现；实现前须本 CR AUTHORIZED + 对应任务卡释放）

- 链上：`KeyStateCheckpointRegistry` → `KeriControlRegistry`（新增合约，函数
  proposeTransition/endorseTransition/finalizeTransition/acknowledgeKeriSeal/
  reportFork/suspendControl/proposeRecovery/finalizeRecovery/supersedeControl/
  registerRemediationRequirement/satisfyRemediationRequirement，AD-KB-ARCH-001 §14）。
- 链上数据：`KeriControlTransitionV1`（紧凑密码学承诺：aidHash/sequence/
  eventSaidRef/priorSaidRef/keyStateDigest/nextCommitmentRef/registrarSetDigest/
  policyDigest/previousControlEpoch/proposedControlEpoch/verificationBundleDigest/
  remediationRequirementId；eventSaidRef = keccak256(bytes(KERI_event_SAID_qb64))，
  §11；SEC §12-13）。
- 链下：`LedgerFinalityReceiptV1`（chainId/registryAddress/transitionId/aidHash/
  eventSaidRef/controlEpoch/txHash/blockNumber/blockHash/logIndex/finalStatus；
  deterministic canonical encoding，§18；SEC §23-24）→ 进入 KERI ixn seal。
- 授权 API（proposed）：`ResolveCryptographicControl()` + `ResolveGovernanceControl()`
  （AD-KB-PLAN-001 KB-06）；既有 AuthorizeTyped 兼容过渡（控制门内部替换，外部
  契约保持直到 KB-06 gate）。
- DB（proposed）：control_states 增加 provenance 列（kel_sequence/kel_event_said/
  kel_event_said_ref/kel_head_digest/verification_bundle_digest/source_verifier_instance/
  projection_version，AD-KB-PLAN-001 KB-01 任务 2）；DB 角色分权（§25）。

兼容策略：先加列/加合约、后切换；所有新接口 fail-closed 默认拒绝。

## 7. 状态机变化

（proposed，未实现）

KeriControlRegistry 状态（AD-KB-ARCH-001 §13；SEC §15-17）：

```text
NONE
→ PROPOSED
→ BACKER_QUORUM
→ FINALIZED_PENDING_ACK   （L2）
→ ACTIVE
→ SUSPENDED
→ FORKED
→ RECOVERY_PENDING
→ REVOKED
→ SUPERSEDED
```

允许迁移（SEC §15）：NONE→PROPOSED；PROPOSED→BACKER_QUORUM；
BACKER_QUORUM→ACTIVE；BACKER_QUORUM→FINALIZED_PENDING_ACK；
FINALIZED_PENDING_ACK→ACTIVE；ACTIVE→SUSPENDED/FORKED；SUSPENDED/FORKED→
RECOVERY_PENDING；RECOVERY_PENDING→FINALIZED_PENDING_ACK。

禁止迁移（SEC §16）：epoch 回滚（ACTIVE e20→ACTIVE e18）；FORKED→普通
finalize→ACTIVE；below quorum→ACTIVE。核心不变量：
`proposedControlEpoch = currentControlEpoch + 1`；同 (aidHash, sequence) 不得存在
两个 ACTIVE SAID（同 slot 冲突 → FORKED，禁止 last-write-wins，§15）。

Quorum（§16）：normal rotation 2-of-3、recovery 3-of-4、backer-set change
supermajority 可实验，最终数值由 versioned GovernancePolicy 配置，不得硬编码；
`recoveryThreshold >= normalThreshold`；suspendThreshold <= restoreThreshold。

## 8. 失败语义

- **链不可达**：新控制状态 → PENDING_GOVERNANCE（不得 optimistic ACTIVE）；已有
  finalized 能力按 TTL policy 继续（SEC §32）。
- **最终性验证失败**：txHash 空 / receipt.status!=success / blockNumber==0 / 无预期
  event / transitionId 不匹配 / contract readback 不匹配 → 任一失败即
  NOT FINALIZED / FAIL / BLOCKED（SEC §19-20；VVP V-FIN-01..08），可重试幂等。
- **KERI 验证失败**：fail-closed REJECT（沿用现有 UNSUPPORTED_* 语义，ADR-011 D-6）。
- **Fork**：persist both branches + ForkEvidence → reportFork() → 链 FORKED →
  RootControlEpoch frozen → DK/OTA/V2X suspended（§26；SEC §21），不得删分支。
- **Registrar 异常**：below quorum → PENDING；恶意 registrar 单票不可激活
  （SEC §17；VVP V-FORK-03/V-AVL-01）。
- 可观测性：安全日志含 repo commit / input digest / pre/post-state digest / policy
  digest / registrar identity / transitionId / tx hash / receipt / readback /
  authorization provenance / failure reason；严禁含私钥/seed/secret（SEC §36）。
- 回滚路径见 §12。

## 9. 实现文件范围

按 AD-KB-PLAN-001（KB-01..KB-10）逐包释放；每包单独任务卡 + pre-audit gate。
允许路径（proposed 示意，最终以各任务卡「允许修改」为准）：

```text
KB-01  Authority Bypass Remediation
       - apps/cloud-api-go/internal/infrastructure/migrations/（control_states provenance 迁移）
       - apps/cloud-workers-go/internal/controlstate/**（writer 收口）
       - 授权解析层（control_adapter / runtime 调用点）
KB-02  KeriControlRegistry
       - contracts/contracts/KeriControlRegistry.sol（新增）+ 测试
       - apps/cloud-api-go/internal/infrastructure/besu/**（合约客户端）
KB-03  Registrar Backer Service
       - 新增 registrar 服务目录（apps/cloud-workers-go/cmd/keri-registrar-backer/** 或等价）
KB-04  KERI RB Profile Integration
       - apps/cloud-workers-go/internal/keri/**（profile 语义，不改密码学内核）
KB-05  Production KERI → Besu Bridge
       - transition builder / proposal worker / receipt verifier / readback verifier
KB-06  Governance Projection + Dual Authorization
       - projection 物化层（provenance 字段）+ 授权双状态门
KB-07  Besu → KERI Finality Seal
       - LedgerFinalityReceiptV1 编码 + KERI ixn seal 接线
KB-08  Settlement → KERI Remediation
       - ControlRemediationRequirement 对象 + settlement 末端语义
KB-09  Multi-Failure-Domain Deployment
       - infra/docker/**、部署拓扑与密钥分离
KB-10  Full E2E + Final Audit（evidence/keri-besu/**）
```

禁止修改（所有 KB 包通用）：docs/baseline/**、docs/governance/policies/**、
evidence/archive/**、tasks/completed/**、KERI 密码学内核语义、KERI wire 契约、
既有证据格式（除非本 CR 明确变更）。

## 10. 测试要求

依据 AD-KB-VVP-001（docs/keri-besu/ACCEPTANCE_MAPPING.md 全表），最低要求：

- KERI 回归：golden vectors 逐条保持（V-KERI-01..09），与 keripy 1.3.6 oracle 差分。
- 负向测试（E4 Adversarial）：fake DB ACTIVE row、stale projection、cross-AID、
  replay、epoch rollback、below quorum、fork、恶意 registrar、chain outage、wrong
  chain/registry、block_number=0、L2 无 ack（V-KB01-03..05、V-CHAIN-04/09/10、
  V-FIN-01..08、V-ACK-01..09、V-AUTH-02..10、V-FD-01..05）。
- 合约测试：access control / replay / state transition / reentrancy / endorsement
  bitmap / duplicate registrar / registrar set rotation / emergency suspend /
  recovery authorization（VVP §22）。
- E2E（E3）：real process + real Docker + real MySQL + real Besu RPC。
- 验收命令以各任务卡为准（可复现原文，含退出码判定）；`max_remediation_rounds = 2`。

## 11. 证据要求

依据 `docs/governance/policies/acceptance-evidence.md` 与 VVP §24-25：

- 每包验收运行归档 `evidence/keri-besu/<work-package>/<YYYYMMDDTHHMMSSZ>/`：
  MANIFEST.json（commit/branch/dirty state/tool version/Go/Besu version/chainId/
  registry address/DB schema/policy digest/commands/status）、git-status.txt、
  changed-paths.txt、build/test 命令与输出、residue-check、manifest.sha256、
  FINAL_REPORT.md。
- 链上证据必须满足 acceptance-evidence.md §七：receipt.status==success、
  block_number>0、tx_hash 匹配、chain_id 匹配、contract_address 匹配、event/log
  可查询、本地摘要==链上摘要。
- 失败运行同样归档（result 六取值，禁止自由文本）。
- 审计 Agent 独立重放全部验收命令并核对路径范围/证据真实性。

## 12. 回滚方案

- **代码回滚**：按包粒度 revert 对应提交（每包一个工程意图，提交边界见
  boundary-contract.md §四）。
- **DB 回滚**：provenance 列/新表先于切换落地（加列不删列）；回滚 = 停止写入新
  字段并回到既有读路径（gateway_identities.key_status / governance_subject_projection），
  不做破坏性 DROP；迁移可逆性在实现时明确。
- **链上回滚**：KeriControlRegistry 作为新合约地址部署，与 KeyStateCheckpointRegistry
  并行；回滚 = 授权/投影切回旧合约地址（不重写链历史，不执行破坏性操作）。
- **数据/状态处置**：control_states 为 derived cache，回滚后按权威（KEL +
  registry）重建；orphan/seed 行按 KB-01 任务 4 snapshot→classify→quarantine 流程，
  禁止直接 DELETE 后宣称解决。
- **观察窗口**：切换后保留旧路径可观测性（日志/指标）一个验收周期。

## 13. 授权状态

```text
AUTHORIZED = YES（2026-08-15，KB-00 治理冻结提交批准）
```

授权人（收敛 Agent / 人工）签名与日期：KB-00 治理冻结（三笔提交：docs(governance) /
docs(keri-besu) / task(keri-besu)，2026-08-15）——产品负责人已按既定治理路径委托本
冻结为授权动作。

> 授权范围 = 本 CR 定义的设计方向与 KB-00..KB-10 工作包分解。KB-01..KB-10 每个工作包
> 仍需独立 pre-audit gate（AD-KB-PLAN-001 §3 Stage B）后才进入实现；任何实现不得
> 因本 CR AUTHORIZED 而自动跳过任务卡验收。KB-01 的授权随
> `task(keri-besu): authorize KB-01 authority-bypass remediation` 提交落地。
