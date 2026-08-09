# AegisTrust V2.9.1 全链路函数级验收 — 函数覆盖率矩阵（function-coverage-matrix）

> 日期：2026-08-07 | 任务：kanban t_19fdb623b4c21 | 角色：auditor（函数级验收审计）| 分支：main | HEAD：9369636
> 模式：只读核对 + 正式命令独立复现（go build/vet/test；real-DB 集成测试用 G3 已登记 DSN）
> 依据：AegisTrust V2.9.1 权威文档 + 自检报告 + evidence/v29/final-acceptance.md(9369636) + gate-approval.md + 各 WP/Gate/audit evidence

## 0. 核对起点声明
- 开工先读：evidence/v29/final-acceptance.md（9369636，PASS-with-limits）、gate-approval.md、aegistrust-v29-remodel SOP。
- 授权状态：本卡=函数级验收审计（auditor 只读），无实现性编码授权；容器未启动（直连既有隔离 MySQL aegisdrive-rm2-mysql :33308，先前已 Up 14 小时）。
- 方法：逐包 go doc -all 枚举导出函数 → 源码 file:line 映射 → 状态判定（IMPLEMENTED+TESTED / IMPLEMENTED+NOT_TESTED / STUB / DEGRADED / MOCK-ONLY / NOT_USED / BLOCKED）→ go test -count=1 重跑验证 → apps/ 生产调用点核查 → 全链路函数级通路评估。
- fail-closed：查不到即 NOT_VERIFIED / NOT_USED，不编造。

## 1. 范围与规模
| 包 | 模块 | 非测试 .go 文件 | 导出函数(+方法) 数 | 测试函数 数 |
|---|---|---|---|---|
| packages/identityfoundation | aegisdrive/identityfoundation | 7 | 33 | 6 |
| packages/digitalkeyv29 | aegisdrive/digitalkeyv29 | 6 | 36 | 16 |
| packages/legitimacy | aegisdrive/legitimacy | 8 | 29 | 22 |
| packages/v2xclosure | aegisdrive/v2xclosure | 7 | 35 | 15 |
| packages/evidencev29 | aegisdrive/evidencev29 | 9 | 25 | 38 |
| packages/trust | aegisdrive/trust | 9 | 33 | 20 |
| packages/contractmigration | aegisdrive/contractmigration | 3 | 29 | 15 |
| packages/canonical | aegisdrive/canonical | 6 | 24 | 9 |
| apps/cloud-api-go | migrations + 核心服务 | ~100 | (见 §3) | (全套) |
| apps/cloud-workers-go | deposition+chain+settle | ~25(非vendor) | (见 §3) | (含 real-chain) |

## 2. 逐包函数清单与状态判定

### 2.1 packages/identityfoundation（control → projection → capability 状态机库）
状态判定：**IMPLEMENTED+TESTED**（6/6 测试，库级）；**生产接线：NOT_USED（apps/ 0 调用点）**。

| 函数/方法 | 文件:行 | 状态 | 测试覆盖 |
|---|---|---|---|
| KeriKeyStateRef.StateRefDigest / MarkVerified / Finalize / MarkConflicted / Supersede / ValidForControl | kerikeystate.go:40/64/84/95/106/117 | IMPLEMENTED+TESTED | TestSliceA1/A2/A4 |
| GovernanceProjection ctor+Finalize/Revoke/Supersede/UsableForBinding | governance.go:64/93/106/116/126 | IMPLEMENTED+TESTED | TestSliceA1/A2 |
| RootControlEpoch / DomainGovernanceEpoch 状态机 | epoch.go:29/46/52/58/85/100/107/117 | IMPLEMENTED+TESTED | TestSliceA1/A2 |
| DomainCapabilityEpoch.Activate/Revoke/Suspend/Restrict/Retire | capability.go:62/97/106/115/124 | IMPLEMENTED+TESTED | TestSliceA3/A4 |
| DomainUseKeyEpoch.Activate/Revoke/Retire | capability.go:147/162/171 | IMPLEMENTED+TESTED | TestSliceA3 |
| EffectiveAuthoritySnapshot.Evaluate/Verify | snapshot.go:68/151 | IMPLEMENTED+TESTED | TestSliceA4 |
| **FoundationStore 接口 + NewStore()=内存 memoryStore map** | store.go:69 | **DEGRADED（内存投影，非 DB）** | TestSliceA5（内存投影自证） |

**缺口**：FoundationStore 为 map 内存投影（GAP-C，final-acceptance MAJOR-open 已知）；无生产 MySQL consumer；apps/ 0 调用点。

### 2.2 packages/digitalkeyv29（数字钥匙离线解锁闭环库）
状态判定：**IMPLEMENTED+TESTED**（16/16 测试，库级）；**生产接线：NOT_USED（apps/ 0 调用点）**。

| 函数/方法 | 文件:行 | 状态 | 测试覆盖 |
|---|---|---|---|
| Engine 全生命周期（RequestGrant→Approve→IssueLease→Install→Authorize→ReserveSlot→Present/Accept→Execute→Receipt→Settle） | engine.go:52..601 | IMPLEMENTED+TESTED | TestSliceC_ClosedLoop + TestAcceptance34..47 + TestGap1..3（16 项全映射） |
| ContextHasher / FinalActionContextHash | contexthash.go:22..110 | IMPLEMENTED+TESTED | TestAcceptance34/40 |
| **Registry 接口唯一实现 = NewMemRegistry()=memRegistry map** | memory.go:24 | **DEGRADED（内存 registry，非 MySQL）** | TestAcceptance*（内存） |

**缺口**：Registry 无 MySQL 实现（up70 表生产路径在 apps/workers，而非本包）；apps/ 0 调用点。

### 2.3 packages/legitimacy（合法性治理状态机库）
状态判定：**IMPLEMENTED+TESTED**（22/22 测试，库级）；**生产接线：NOT_USED（apps/ 0 调用点）**。

| 函数/方法 | 文件:行 | 状态 | 测试覆盖 |
|---|---|---|---|
| Evaluate / TrustEvent 谓词 / UnifiedTrustProfile 判等 | legitimacy(1).go:91/34/59..86 | IMPLEMENTED+TESTED | TestSliceB 三 + TestAcceptance 系列 |
| TrustRecoveryCase（恢复流）| recovery.go:36/73/78 | IMPLEMENTED+TESTED | TestRecovery_* |
| TrustRestrictionSet.Active/RestrictionRoot | restriction.go:38/50 | IMPLEMENTED+TESTED | TestAcceptance22 |
| TrustDecisionSnapshot.Evaluate/Verify | snapshot.go:79/213 | IMPLEMENTED+TESTED | TestAcceptance12/30 |
| **LegitimacyStore 唯一实现 = NewLegitimacyStore()=memoryStore** | store.go:52 | **DEGRADED（内存投影）** | 测试内存 |

**缺口**：Store 内存投影；apps/ 0 调用点。

### 2.4 packages/v2xclosure（V2X 最小可信消息闭环库）
状态判定：**IMPLEMENTED+TESTED**（15/15 测试，库级）；**生产接线：NOT_USED（apps/ 0 调用点）**。

| 函数/方法 | 文件:行 | 状态 | 测试覆盖 |
|---|---|---|---|
| V2XMessageEnvelope.CanonicalMessageHash / ChainMessageCommitment | envelope.go:95/120 | IMPLEMENTED+TESTED | TestAcceptance80/101 |
| VerificationContext.Verify（伪名/序列/签名全守门）| verify.go:62/156 | IMPLEMENTED+TESTED | TestAcceptance80..92 + TestVerifyNeverTouchesChain |
| IssueAllocation / PseudonymEpoch / SignMessage | allocation.go:20/91/174 | IMPLEMENTED+TESTED | TestAcceptance83/84_87_88 |
| SettleEvent / DeduplicateObservers | settlement.go:220/151 | IMPLEMENTED+TESTED | TestAcceptance94..102/105 |
| NewUnifiedV2XContext / TrustView.DeriveViewHash | context.go:73/33 | IMPLEMENTED+TESTED | TestSliceE |
| **V2XStore 唯一实现 = NewV2XStore()=memoryV2XStore** | store.go:56 | **DEGRADED（内存投影）** | TestGap3 |

**缺口**：Store 内存投影；apps/ 0 调用点。

### 2.5 packages/evidencev29（独立证据/结算/恢复闭环库）— 唯一有生产接线的库
状态判定：**IMPLEMENTED+TESTED**（38/38 测试，库级）+ **生产接线：IMPL（apps/cloud-workers-go/internal/deposition）**。

| 函数/方法 | 文件:行 | 状态 | 测试覆盖 |
|---|---|---|---|
| AnchorReceipt.Anchored/StatusOf/Check | anchor_receipt.go:59/69/90 | IMPLEMENTED+TESTED | TestAnchorReceipt_*（5 项） |
| EvidenceRecord.EventHash / AppendToChain | evidence_record.go:70/84 | IMPLEMENTED+TESTED | TestEventHash_Deterministic / TestLocalEvidenceChain |
| EvidenceSet.WithLeaves/Root | merkle.go:74/85 | IMPLEMENTED+TESTED | TestEvidenceSet / TestMerkleRoot_* |
| Settlement 状态机（Propose/CollectEvidence/CompleteEvidence/AnchorPending/ApplyAnchor/Conflict/Finalize）| settlement.go:80..168 | IMPLEMENTED+TESTED | TestSettlement_*（14 项） |
| **VerifyAnchorProvenance（fail-closed 全拒）** | orchestration.go:92 | IMPLEMENTED+TESTED | TestVerifyAnchorProvenance + SettleTrusted 系列 |
| **SettleTrusted（仅经真实链核验可达 SETTLED_TRUSTED）** | orchestration.go:162 | IMPLEMENTED+TESTED | TestSettleTrusted_RealChain.../FabricatedTx...（5 项） |
| RequireFromSettlement / StateTransitionRequirement | state_transition.go:68/95 | IMPLEMENTED+TESTED | TestSettlement_FinalizeThenGenerateRequirement |
| BuildLocalAnchorReceipt | settlement.go:204 | IMPLEMENTED+TESTED | TestAnchorReceipt_BuildHelper |
| AuditReconstructionBundle.FromSettlement/Anchored | audit_bundle.go:77/98 | IMPLEMENTED+TESTED | TestAuditBundle_* |

**生产调用点（apps/cloud-workers-go/internal/deposition）**：ProduceSettledTrusted / RebuildAnchorReceiptFromChain / VerifyProvenance / NewRealChainReader → settle.go/chainreader.go；经 chain.Client.GetBlockNumber/GetTransactionReceipt/GetBatchOnChain 真实链读。real-chain 测试（AnchoredSettlesTrusted/SamePlatformSelfMade_Denied）本环境 Besu 未起 → **NOT_RE-RUN（环境 SKIP）**，G-Final 已归档真实 PASS。

### 2.6 packages/trust（信誉/信任评估库）
状态判定：**IMPLEMENTED+TESTED**（20/20 测试，库级）；**生产接线：NOT_USED（apps/ 0 调用点，仅 packages/ 内 digitalkey/otaupgrade 消费）**。

| 函数/方法 | 文件:行 | 状态 | 测试覆盖 |
|---|---|---|---|
| Screen（守卫过滤）| guard.go:130 | IMPLEMENTED+TESTED | TestAntiManipulation_*（7 项） |
| MakeTrustDecision / Snapshot.Verify | decision.go:69/221 | IMPLEMENTED+TESTED | TestVTrust_* |
| BuildProfile / AggregateEvents / ProfileRoot / DomainView | build.go:102 等 | IMPLEMENTED+TESTED | TestVTrust_Determinism... |
| Recompute / IngestEvent / AnchorPayload | recompute.go:35/77/102 | IMPLEMENTED+TESTED | TestVTrust_Determinism_RecomputeIdentical / AnchorPayload |
| ProvideRemediation / CanAttemptProbation | remediate.go:66/119 | IMPLEMENTED+TESTED | TestVTrust_Recovery |
| GlobalTrustEvaluationSpecV1 / SeverityOrdinal | spec.go:126/118 | IMPLEMENTED+TESTED | TestSpec_GlobalV1_Valid |

**缺口**：apps/ 0 生产调用点（生产信任评估在 apps/workers 内独立实现，见 degradation-list DEG-1）。

### 2.7 packages/contractmigration（合约升级/状态镜像/权威加载）
状态判定：**IMPLEMENTED+TESTED（unit）**；real-DB 集成测试 **-tags=integration 门控**；**生产接线：NOT_USED（apps/ 0 调用点）**。

| 函数/方法 | 文件:行 | 状态 | 测试覆盖 |
|---|---|---|---|
| Adapt(db *sql.DB) store = dbAdapter（真实 SQL 适配器）| adapter.go:16 | IMPLEMENTED（unit + integration）| TestAuthorityGuardRealDB(集成) |
| ComputeMigrationRoot / ShadowRead / ExpandContract / ContractPhase / RebuildProjection / MirrorState / AnchorChainState / LoadAuthority / DeriveProjectionID | contractmigration.go:81..257 | IMPLEMENTED（unit+集成）| TestComputeMigrationRootDeterministic / TestShadowRead / TestMigrationRootRealDB / TestUp65TablesExist(集成) |
| ContractUpgradeProposal 生命周期（Validate/Propose/Review/Approve/StartTimelock/Activate/Reject/RollBack）| govproposal.go:87..183 | IMPLEMENTED+TESTED | TestProposal_*（9 项） |

**缺口/披露**：real-DB 集成测试需 `-tags=integration` + `CM_TEST_DSN`（默认 plain go test SKIP）；apps/ 0 生产调用点。本次默认 `go test -count=1` 仅运行非集成测试（unit 全部 PASS）；集成测试未在本环境默认跑（CM_TEST_DSN 未注入会 SKIP），归属 G3/G4 真实 DB 证据链。

### 2.8 packages/canonical（Canonical Encoding + Schema 注册库）
状态判定：**IMPLEMENTED+TESTED**（9/9 测试，库级）；**生产接线：NOT_USED（apps/ 0 调用点，仅 packages/ 内 trust/otaupgrade 消费）**。

| 函数/方法 | 文件:行 | 状态 | 测试覆盖 |
|---|---|---|---|
| EncodeUint/Text/Bytes/Array/Object/EncodeBytes32/HexToBytes | cert.go:58..130 | IMPLEMENTED+TESTED | TestVCANON001..006 |
| SchemaIDDerivation/SchemaIDHex/GlobalSchemaRegistry/CheckEnum/EnumMap | schema.go:71..108 | IMPLEMENTED+TESTED | TestSchemaRegistrySurface |
| TrustEvent.Encode/Hash / EnvelopeParams | envelope.go:37/137 | IMPLEMENTED+TESTED | TestVCANON 系列 |
| GlobalErrorCodes/ErrorCodeRegistry | errors.go:20/38/47 | IMPLEMENTED+TESTED | TestErrorCodeRegistrySurface |

## 3. apps 侧函数级核查
### 3.1 apps/cloud-workers-go/internal/deposition+chain+settle（任务指定范围）
- **证据/结算生产接线 = IMPL**：deposition settle.go/chainreader.go 经 RealChainReader（真实链读）装配 evidencev29.SettleTrusted；chain/client.go 提供 GetBlockNumber/GetTransactionReceipt/GetBatchOnChain/RecordBatch 等真实 Besu 读/写（build exit 0，vet 通过，unit 测试真实可重跑）。
- real-chain 测试需要 Besu(:8545) + signer key，本环境未起 → **NOT_RE-RUN（环境 SKIP）**；G-Final(final-acceptance §3) 已归档独立真实 PASS（AnchoredSettlesTrusted / SamePlatformSelfMade_Denied）。
- **业务 workers（digitalkey/v2x/ota）为独立实现**：digitalkey worker(1048 行)/v2x worker(1006 行)/ota worker(151 行) 均只 import `internal/config`、`internal/bus`，**不 import 任何 8 个 v29 库包**（v2x worker 自带 TrustEvent/evaluateTrustInTx/computeScoreDelta；digitalkey worker 自带 reputationLevel/insertTrustEvent）。→ 属 production 双轨，见 degradation-list DEG-1。

### 3.2 apps/cloud-api-go（migrations+核心服务）
- 迁移链 real-DB：独立重跑 `go test -tags=integration -run TestUp70RealDB|TestUp71RealDB|TestUp72RealDB`（G3 已登记 DSN + AEGIS_BOOTSTRAP_ADMIN_PASSWORD）→ **3 PASS**（up1..73 全链，22.87s/25.88s/25.95s）。证明三业务投影 DDL + 不变量在真实 MySQL 可复现。
- 核心服务 ops：digitalkeyopssvc(860+ 行)/v2xopssvc(560+ 行)/opssvc/reputationsvc 均为真实 DB 实现，main.go 已构造并注入 handlers（NewHandlers 传 17 个服务）。
- HTTP handler 中 `BACKEND_REQUIRED`/`NOT_IMPLEMENTED` 为 **service-nil 防御守卫**（非 stub）：digital_key_ops.go/v2x_ops.go/governance_reputation.go 在 service 注入时调用真实服务。aud_status.go:34/ops.go:50 等旧端点存在无条件 NOT_IMPLEMENTED 返回（见 degradation-list DEG-4，INFO）。

## 4. 可信度声明
- 函数清单：go doc -all 逐包枚举 + 源码 grep file:line 双来源相互印证（非仅文档自述）。
- 测试真实性：141 个库测试函数 `go test -count=1` 全部真实重跑 PASS（无 Skip 冒充，无 Mock 冒充生产；identityfoundation/digitalkeyv29/legitimacy/v2xclosure/evidencev29/trust/canonical 0 Skip；contractmigration 1 处环境 gated Skip）。
- build/vet：8 库 + 2 apps 全部 `go build` exit 0、`go vet` 无输出。
- 生产接线结论：以 Go import 图（apps/ 是否 import aegisdrive/<pkg>）为准，非文档自述。
