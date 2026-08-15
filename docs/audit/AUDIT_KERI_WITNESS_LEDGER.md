# AUDIT_KERI_WITNESS_LEDGER — KB-00 Baseline Re-Audit Ledger

| 字段 | 值 |
|------|-----|
| 状态 | DRAFTED |
| 日期 | 2026-08-15 |
| 项目 | AegisDrive |
| 分支 | feature/rm2-01b-keri-go |
| HEAD | 17264f885c343d0b73ab6f065db6cc3e189036d5 |
| HEAD subject | `docs(evidence): TASK-05 inventory/canonical/matrix/implementation/acceptance` |
| 工作包 | KB-00（AD-KB-PLAN-001） |
| 关联 CR | CR-008（docs/governance/change-requests/CR-008-aegisdrive-keri-besu-dual-finality.md，SUBMITTED） |
| 关联 ADR | ADR-012（docs/governance/decisions/ADR-012-keri-besu-dual-finality-control-plane.md，PROPOSED） |
| 角色 | 审计 Agent（KB-00 round-1，read-only）+ 治理集成 Agent（本 ledger 落盘） |

> 注：round 简报指定 HEAD=217e784c；实际 `git rev-parse HEAD` = 17264f88（其后三个提交
> fab19fa8 / 912c3b24 / 17264f88 为 TASK-05 operationstate 工作）。本 ledger 记录实际
> 验证到的 HEAD。本文件为 KB-00 基线重审计台账，**不修改任何代码、证据或策略**。

---

## 一、CURRENT FACTS（当前事实，每条附证据路径）

下列事实为本次 KB-00 审计（read-only）与并行审计已核实的事实。事实与目标严格分离：
未列为事实的内容一律视为 TARGET/PROPOSED（见第三节）。

### F-1. Go KERI verifier 生产路径已接线

- `apps/cloud-workers-go/cmd/keri-verifier-go/main.go:34-59`：`KERI_GO_DSN`（必填，
  行 35-38）、`sql.Open("mysql", ...)`（行 44）、`NewVerifierAPIWithSink(db, sinkFor(db))`
  （行 50）、`http.ListenAndServe(addr, ...)`（行 56，:8600）。
- `apps/cloud-workers-go/cmd/keri-verifier-go/main.go:67-68`：`sinkFor` 返回
  `controlstate.NewSQLControlStateStore(db)` —— 生产 `VerifiedControlStateSink`。
- `apps/cloud-workers-go/internal/keri/api.go:176-181`：路由
  `POST /v1/events/verify`、`GET /v1/aids/{aid}/state`、`POST /v1/aids/{aid}/recover`。
- 并行审计已核实：Go 核心语义（SAID、qb64/CESR、Ed25519 indexed sig、threshold、
  icp/rot/ixn、next commitment、sequence/prior、fork、recovery、replay no-op、
  fail-closed UNSUPPORTED_*）均已提交于 HEAD。

### F-2. DurableKELStore：MySQL kel_* 权威表已实现

- `apps/cloud-workers-go/internal/keri/durable.go:14-18`（表清单注释）与
  `:31-62`（DDL）：`kel_events(aid,digest,sn,ilk,raw)`、
  `kel_slot_versions(aid,sn,fn,digest)`、`kel_first_seen(fn,aid,digest)`、
  `kel_current_state(aid,current_digest,current_sn,state_json,revision)`、
  `schema_metadata(schema_version,applied_at)`。
- 原子单事务提交：`durable.go:124-187`；schema-version 防护：`durable.go:89-116`。
- 并行审计（Wave-1 已提交证据）确认：kel_* 为 KERI 唯一权威（
  `evidence/current/PRE-CPDL-WAVE1-16CHAIN-AUDIT/20260815-031150/Wave1_Authority_Map.md:8`）。

### F-3. control_states：派生读模型；无生产授权门直接消费

- 表存在：`apps/cloud-api-go/internal/infrastructure/migrations/up80.go:33-81`
  （control_states + control_events，已注册 migrations.go:99）。
- 生产写者唯一：keri-verifier-go sink（F-1）→ `controlstate/sql_store.go:112-169`
  `RecordVerified`（INSERT :151）；仅成功 KEL Apply 后调用
  （`internal/keri/api.go:374/431/556`）；写失败 → 500 DERIVED_STATE_WRITE_FAILED
  （api.go:467-476）。
- 生产读取方：`apps/cloud-workers-go/internal/projection/governance.go:157-166`
  `GovernanceMaterializer.control()` SELECT control_states，任一行缺失/错误 → 返回
  `('PENDING',0,'')`（fail-closed）；该 materializer 只读 control_states，从不写它
  （governance.go:40-88 只写 governance_subject_projection/operations）。
- **并行审计 FIND-3**：当前生产授权门（cloud-api-go AuthorizeTyped step-2）读的是
  `gateway_identities.key_status`（`prod.go:28`、`control_adapter.go:28-42`，注释
  control_adapter.go:10-19 明确 "Full KERI continuous-control … upgrades this adapter
  later"），**没有生产授权门直接读 control_states**；网关侧读 verifier 实时
  `/state` HTTP 端点（aegistrust-gateway-go/internal/authority/authority.go:198-232）。
  因此「授权运行时读取 control_states」仅见之于未跟踪的
  `docs/keri-besu/01_AEGISDRIVE_KERI_BESU_ARCHITECTURE.md:1085-1090`（§23）的表述，
  与代码审计事实存在出入（见 F-6 与 GAP-3）。

### F-4. Besu QBFT 联盟链真实运行（live RPC 只读探测）

- `127.0.0.1:8545`（开放）：`eth_chainId`=20261209、`eth_blockNumber`=30663、
  `net_peerCount`=4、`web3_clientVersion`=besu/v24.5.2、
  `qbft_getValidatorsByBlockNumber('latest')` = 4 个 genesis 验证者
  （0x068b…/0x2545…/0x9a35…/0xba94…）；latest block extraData 含 QBFT commit seals；
  `eth_gasPrice`=0x0。
- 拓扑文件：`deploy/besu/docker-compose.yml:15-127`、`infra/docker/docker-compose.qbft-final.yml:5-165`。
- genesis/consensus：`infra/besu/qbft-final/genesis.json`（chainId 20261209，QBFT，
  blockperiodseconds 2，extraData 4 验证者）。
- 注意：`infra/besu/genesis.json` 为同 chainId 的 CLIQUE dev genesis，被
  `docker-compose.aegisdrive-final.yml:508-529` 引用 —— 与 8545 上真实运行的 QBFT
  链存在配置并存冲突（并行审计 FINDING-2），live 链是 QBFT 而非 Clique。

### F-5. Evidence → Merkle → Besu → Settlement 生产路径已接线

- evidence-worker `internal/evidence/worker.go:170-378`：ClaimBatch →
  `protocol.BuildMerkleTree`（RFC6962 域分离 sha256，`internal/protocol/merkle.go:29-32,67-90`）。
- anchor-worker `internal/anchor/worker.go:275-584`：submitBatch →
  `chain.RecordBatch`（`internal/chain/client.go:87-97`）→
  GatewayEvidenceAnchorRegistry.registerBatch；仅 receipt.status!=0x0 && block>0 才
  ANCHORED（worker.go:488-499）；`publishSettlementHandoffs` 写 ANCHOR_FINALIZED 入
  settlement_outbox（worker.go:905-952）。
- settlement-feedback-worker `cmd/settlement-feedback-worker/main.go:56-92` →
  `internal/settlement/worker.go:162-234` → `deposition.RebuildAnchorReceiptFromChain`
  （verifier.go:120-190）→ SETTLED_TRUSTED/UNTRUSTED，否则 BLOCKED（fail-closed）。
- 生产接线：`infra/docker/docker-compose.aegisdrive-final.yml` 的
  cloud-evidence-worker / cloud-anchor-worker / cloud-settlement-feedback-worker；
  `configs/env/platform.local.env`：CHAIN_MODE=qbft、CHAIN_RPC_URL=http://qbft-rpc:8545、
  AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY=0xda325e…（与 live 链一致）。
- live 链只读证据：GatewayEvidenceAnchorRegistry `batchCount()=3`，
  3 个 EvidenceBatchRegistered 事件（block 19468/19473/19521，sender=anchor signer，
  status 0x1）。
- 边界：DB 侧终态行（evidence_batches=ANCHORED、settlement_outbox=SETTLED、
  operations=COMPLETED）本轮只读未直接核实（无 DB 写权限），代码路径 + 链上活动已核实。

### F-6. control_states=15 vs live kel_current_state=2 —— **UNVERIFIED**

- 该计数仅出现于**未跟踪**的 `docs/keri-besu/01_AEGISDRIVE_KERI_BESU_ARCHITECTURE.md:1085-1090`
  （"当前审计已经发现 control_states = 15，live KEL states = 2"）。
- 全仓**已提交**证据中未找到引用该计数的审计记录；本轮为 read-only，未执行
  MySQL SELECT，无法核实 → 标记 **UNVERIFIED**。
- 已提交近似证据：`evidence/rm2/rm2-01b/20260813-G9-CUTOVER/G9-CUTOVER-GATE.md:14-19`
  （2026-08-13 control_states 仅有 2 条 RM2-11 测试占位行：AIDX seq=7 ROTATING、
  AID-RM2-11 seq=5 '0xdeadbeef'，均为占位）；E1-R3b db-before-after（K3 replay
  测试 AID 每测试 KelEvents=2 / ControlEvents=2）。
- 结论：该行数对比不是已核实事实；KB-01 前需 quiescent-DB 只读 SELECT 产生 dated
  证据后才能作为事实引用。

---

## 二、GAPS（当前缺口，均无生产实现）

### GAP-1. 无分布式 KERI Witness 网络

当前 KERI Witness 只是：

```text
receipt data structure
+
local receipt verification
```

不存在独立 Witness 服务/节点/容器/failure domain。证据：
- `evidence/rm2/rm2-01b/20260813-G4-WITNESS/G4-EVIDENCE.md:78-79`（"本阶段未实现：
  persistence / HTTP … G4 只做 witness receipt + toad 验证（内存）+ keripy 对照"）
  与 `:100-103`（受限 profile ≠ keripy 完整 escrow 子系统）。
- `evidence/rm2/rm2-01b/20260813-G8-PARITY-POLICY/G8R1-PROFILE.md:56-72`（witness
  receipts 接入单一 verifier 的 POST /v1/events/verify，fail-closed 400
  WITNESS_RECEIPT_INVALID）。
- `docs/keri-besu/01_AEGISDRIVE_KERI_BESU_ARCHITECTURE.md:115-123`（PROPOSED 基线
  复述：无独立 witness 节点）。

### GAP-2. KERI → KeyStateCheckpoint → Besu 仅有 smoke/e2e 工具级实现，无生产调用者

- 合约客户端实例化仅出现在 `apps/cloud-api-go/cmd/e2e_checkpoint_chain/main.go:171`
  （`NewKeyStateCheckpointRegistryContract`；Propose :197 / Finalize :225 / Supersede
  :301）与 `apps/cloud-api-go/cmd/smoke_governance/main.go:67` —— 均为 cmd 工具。
- 生产代码无任何 worker/service 实例化 checkpoint 合约；`key_state_checkpoints`
  行（migration up81，`apps/cloud-api-go/internal/infrastructure/migrations/up81.go:28-56`）
  仅由测试 helper 与 e2e 工具写入；生产**读**该表作硬门（
  `apps/cloud-api-go/internal/authorityruntime/ota_permit_gate.go:154`、
  `apps/cloud-workers-go/internal/ota/acceptgate.go:418`、
  `apps/cloud-api-go/internal/http/handlers/digital_key_offline_lease.go:310`）。
- 已提交证据明确接线留待后续：`evidence/rm2/rm2-02/20260810-002655/final-report.md:82`
  （"checkpoint 生产接线进 AuthorizeTyped step-2 不在本卡范围（接线属后续）"）、
  `production-callers.md:50-54`。
- 链上活动全部来自工具 key（0x7e42…）：53 Propose / 42 Finalize / 13 Supersede，
  无生产 daemon 写入。

### GAP-3. GovernanceProjection 持久化目标组件仅内存 test double；生产 MySQL 读模型缺 provenance

- `packages/identityfoundation/store.go:10-12`（"The in-memory store is the test
  double; a later WP replaces it with a MySQL projector"）、`:58-77`（memoryStore），
  无任何非测试调用者（并行审计 grep 全仓核实）。
- 已实现的**生产 MySQL 派生读模型**是 `governance_subject_projection`，由
  `apps/cloud-workers-go/cmd/projection-worker/main.go:68,101-118`（NewGovernanceMaterializer +
  30s MaterializeAll）物化，经 `internal/projection/governance.go:40-88` 从
  control_states/eligibility/capability/operations 折叠；API v2 读
  `projectionquery.Service.Governance`（service.go:79-122）。该读模型**无
  provenance 字段**（无 kel_event_said / chain_transition_id / chain_control_epoch 等）。
- 注：未跟踪的 `docs/keri-besu/01_AEGISDRIVE_KERI_BESU_ARCHITECTURE.md:135`
  （"GovernanceProjection 当前也只是内存 test double"）与已提交 Wave-1 证据冲突
  （`evidence/current/PRE-CPDL-WAVE1-16CHAIN-AUDIT/20260815-031150/Wave1_16Chain_ReAudit_Final.md:32`
  ：生产 MySQL 读模型已实证）。该表述差异作为**声明冲突**在 KB-00 记录，需裁决；
  保守读法指代 §24 的 provenance 化 durable projection（尚未存在）。

### GAP-4. 注册表/文档漂移（治理层事实，需后续收敛，非实现缺口）

- ADR-011-KERI-GO-REPLACEMENT.md 物理存在但未登记入
  `docs/governance/decisions/README.md`（README 仅 ADR-001..009，Last updated
  2026-08-06 早于 ADR-011 的 2026-08-13）；ADR-010 被 RM2-12 系列任务卡引用
  （tasks/active/RM2-12*.md，RATIFIED 2026-08-12）但 decisions/ 无物理文件。
- ADR-001..009 注册为 ACCEPTED 但仓库无对应物理 ADR 文件。
- CR-003 注册于 change-requests/README.md 但无物理文件；
  CR-FE-TRUTH-前端真值契约.md 未登记且不遵循 CR-XXX 编号。
- capabilities.yaml 摘要块（27 全 CLAIMED_IMPLEMENTED）与叶子数据
  （26 CLAIMED_IMPLEMENTED + 1 DISCOVERED）不一致。
- 任务卡重复：TASK-026/TASK-027 同时存在于 tasks/authorized/ 与 tasks/blocked/。
- 证据路径文档不一致：tasks/README.md:47 写 evidence/archive/<TASK-ID>/，
  AGENTS.md §5 与 policies/acceptance-evidence.md 写 evidence/current/<TASK-ID>/。
- AUDIT_KERI_WITNESS_LEDGER.md 在本次创建前不存在（全仓 glob + grep 均为 0 命中）。

---

## 三、TARGET（目标基线 — 明确 NOT IMPLEMENTED）

以下四份文档构成 KB-00..KB-10 的目标基线，全部为 **PROPOSED**，其中任何内容
**均未实现**：

| AD-KB ID | 文档 | 状态 |
|----------|------|------|
| AD-KB-ARCH-001 | docs/keri-besu/01_AEGISDRIVE_KERI_BESU_ARCHITECTURE.md | PROPOSED BASELINE — NOT IMPLEMENTED |
| AD-KB-SEC-001 | docs/keri-besu/02_AEGISDRIVE_KERI_BESU_SECURITY_SPEC.md | PROPOSED NORMATIVE SPECIFICATION |
| AD-KB-PLAN-001 | docs/keri-besu/03_AEGISDRIVE_KERI_BESU_TASK_PLAN.md | PROPOSED EXECUTION PLAN |
| AD-KB-VVP-001 | docs/keri-besu/04_AEGISDRIVE_KERI_BESU_VVP.md | PROPOSED VERIFICATION BASELINE |

TARGET 中的关键主张（均 NOT IMPLEMENTED，实施前须经独立 pre-audit gate）：
- 分布式 KERI Witness 网络（Arch §1.2/§35；Sec §6；Plan KB-09）—— 不存在。
- KERI → KeyStateCheckpoint → Besu 生产桥（Arch §17；Plan KB-05）—— 无生产调用者。
- KeriControlRegistry 链上控制治理状态机（Arch §12-16；Sec §15-17；Plan KB-02）——
  合约不存在（现仅有 KeyStateCheckpointRegistry）。
- 双最终性授权门 CRYPTO_VERIFIED + GOVERNANCE_FINALIZED = ACTIVE（Arch §4/§22；
  Sec §27；Plan KB-06）—— 当前授权门读 gateway_identities.key_status。
- control_states 降级为带 provenance 的 derived cache（Arch §23-24；Sec §29；
  Plan KB-01 任务 2）—— 当前表无 provenance 字段。
- Besu → KERI finality receipt + seal（Arch §18；Sec §23-26；Plan KB-07）—— 无实现。
- Settlement → ControlRemediationRequirement → KERI 演化（Arch §28-30；Sec §33-34；
  Plan KB-08）—— 无实现。
- Multi-failure-domain 部署（Arch §35；Plan KB-09）—— 当前仅
  LAB_SINGLE_HOST_MULTI_NODE（单机 4 容器）。

**声明：上述 TARGET 无一 IMPLEMENTED。** 本 ledger 不宣称任何 TARGET 内容已实现；
KB-01..KB-10 全部依赖独立 pre-audit PASS 后才允许实现（见
`docs/keri-besu/03_AEGISDRIVE_KERI_BESU_TASK_PLAN.md` §2/§3 Stage B 与
`docs/project-management/DECISION_LOG.md` D-011）。

---

## 四、审计方法（可重放）

- 只读操作：git log/status/show/rev-parse、read/grep/glob、只读 pwsh、
  SELECT-only SQL（本轮未做 DB 访问）。
- live 链探测（并行审计）：127.0.0.1:8545 只读 JSON-RPC。
- 本 ledger 创建过程未修改：docs/baseline/**、docs/governance/policies/**、
  evidence/archive/**、tasks/completed/**；未 commit/stage/push；未启动/停止
  docker 或进程；未写任何数据库。
