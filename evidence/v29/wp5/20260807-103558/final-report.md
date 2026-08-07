# WP5 V2X 最小可信消息与事件闭环 — 最终报告（AegisTrust V2.9.1 62 Slice E / 26-42）

> 角色：chain-dev（联盟链开发工程师）| 模式：实现
> 任务：t_12e9360d（WP5，run #22）| 分支：main
> 上游：G2 Gate t_9f0484c7（MAJOR-1 修复 + audit-FIX-WP2 PASS + handoff "authorize WP3/4/5 downstream"）
> 依据：SOP aegistrust-v29-remodel；权威文档 V2.9.1 62 Slice E + 26-42 + 63.4（V2X 验收矩阵）
> 治理：迁移号预批准 A1（up72 = V2X 闭环，evidence/v29/governance-preapprovals.md 已登记）；A6（三业务并行授权）；A7（状态语义）

---

## 0. 核对起点声明（范围 + 授权）

- **授权链（本轮已放行）**：
  - G2 Gate（t_9f0484c7）先前 NOT_VERIFIED（MAJOR-1 tierAtLeast 排序反转）。run #14 判定 BLOCKED（fail-closed）。
  - 修复卡 FIX-WP2-01（t_19fd9e77da418）done + audit-FIX-WP2（t_19fd9e77da419）done，验证据实：**"FIX-WP2-01 re-verification PASS ... handoff: authorize WP3/4/5 downstream."** → G2 解锁条件满足。
  - 本卡已 unblock（2026-08-07 10:19:00）并由 dispatcher 派发 chain-dev（run #22，本会话）。与 WP2 前例（run#8 BLOCKED → team-lead 放行 → run#9 实现）一致。
  - 任务卡 body 含开发授权字样（"实现 Slice E... 迁移按预批准 A1（up72）；docker 实跑自测"）。
- **权威范围来源**：V2.9.1 主文档（264,599B，9,991 行）62 Slice E（行 6540-6565）+ 26-42（V2X 闭环数据模型/流程）+ 63.4（V2X 验收矩阵 #80-106）。全部为规范原文。
- **前置证据已读**：evidence/v29/wp2/20260807-092622/（WP2 实现模式：packages/legitimacy + up69 + 单元/集成/real-DB + docker 自测）；SOP §7 证据七件套。

## 1. 交付内容

### 1.1 新 Go 包 packages/v2xclosure（纯确定性状态机库，无 DB/链耦合）
按 62 Slice E 补齐 V2.9.1 V2X 对象（§26-42 规范字段）：

| 62 Slice E 对象 | 规范 | 文件 | 关键不变量 |
|---|---|---|---|
| V2XCommunicationBinding（1 发送车辆/1 Gateway/Binding） | 27.3 | types.go | 绑定 Vehicle+Gateway；ACTIVE 才可申请伪名（#82）；长期 VehicleIdentity 不进广播（#81） |
| V2XCommunicationGrant（1 Grant） | 29.1 | types.go | 长期资格非广播身份；Allocation 引用 ACTIVE Grant（#83） |
| V2XPseudonymAllocation（1 Allocation） | 29.2 | issuer.go | HIGH_RISK/FROZEN 暂停新 Allocation（§38.4 / #106）；配额（#105） |
| V2XPseudonymEpoch（2 Epoch） | 29.3 / 40.2 | issuer.go | 短有效期 + 消息额度（#84）；BASELINE 短期公钥签名（28.4） |
| V2XTrustCheckpoint | 30 | message.go | 离线可验证；不保存全链（#86）；有效期 ≤ 策略上限 |
| V2XMessageEnvelope / CanonicalMessageHash / ReplayKey / 消息链 | 31.4-31.5 / 33.2 | message.go | 签名绑定 profile/epoch/counter/时间/位置/payload（#87）；见 §2 链接 |
| RealtimeV2XMessageRecord / LocalV2XDecision | 31.2 / 34.1 | message.go | 单条消息轻量记录，无完整 TrustOperation（#80）；V2X 消息不直接控制执行器（#93） |
| V2XEventClaim / V2XObservationReceipt | 35 | event.go | 自报 support_count 仅为模拟输入，不作可信判定（#94/35.1） |
| V2XEvidenceBatch / MerkleRoot | 36 | event.go | 仅根上链、逐条不上链（#100）；根可复算（#101） |
| 观测去重 | 35.5 | event.go | 最终支持数来自独立观测去重（#95-97）；重复 Observer 不重复计数 |
| V2XEventSettlementBundle / 结算 | 38 | event.go | Settlement 引用 ObservationReceiptRoot + DeduplicatedObserverRoot（#102） |
| V2XTrustView / UnifiedV2XContext | 38.3 / 9.5 | trust.go | 由统一 Profile 派生（#85）；Tier 影响下一配额（#105） |
| chain→MySQL 投影 consumer（GAP-3 义务） | 53.3 | store.go | 状态仅由已接受链事件派生，禁止业务层直接写（GAP-3） |

### 1.2 迁移 up72（apps/cloud-api-go，迁移链 …∪70∪71∪72；60-63 保持预留）
- 注册 `{Version: 72, Name: "create_v2x_closed_loop_tables", Up: up72}`（治理预批准 A1：up72 = V2X 闭环）。
- up72 DDL 建 11 张 V2X 投影表，每张带 chain_tx_hash 链事件来源列（53.3 + Slice E "MySQL 状态来自链事件" + GAP-3 义务）：
  v2x_chain_events / v2x_communication_bindings / v2x_communication_grants / v2x_pseudonym_allocations /
  v2x_pseudonym_epochs / v2x_trust_checkpoints / v2x_observation_receipts / v2x_event_claims /
  v2x_evidence_batches / v2x_event_settlements / v2x_trust_views。
- v2x_trust_views.effective_tier 默认 UNASSESSED（无伪造 V2X 信誉，63.1 #3 / #17）。
- v2x_evidence_batches 唯一键 uq_v2xeb_root（#101 根可复算）。
- 测试：TestUp72Registered（+ 预留槽守卫）+ TestUp72CreatesV2XClosedLoopTables（静态 DDL 断言）；
  TestUp72NonDestructiveLiveDB（真实 MySQL 非破坏性 up72 apply + 表/列/默认/唯一键断言，docker 实跑）。
- **TestUp72RealDB**（完整链 up1→up72 + resetSchema）已在测试文件中实现，供串行/audit 复跑；见 §3 并行冲突记录（为何本轮非破坏性路径）。

## 2. 验证结果（正式命令，全部 exit=0）

见 stdout/：
- packages/v2xclosure `go test -v ./...`：**15/15 PASS**（12 acceptance + TestSliceE_EndToEndScenario 端到端 + TestVerifyNeverTouchesChain + TestGap3_StoreAppliesChainEventsOnly）。`go build`、`go vet` exit=0。
- apps/cloud-api-go migrations `go test -run TestUp72 -v`：**2/2 PASS**（注册 + DDL 断言）；全包非集成测试 + build/vet exit=0。
- 真实 DB `go test -tags=integration -run TestUp72NonDestructiveLiveDB -v`：**PASS**（docker 实跑，隔离 MySQL aegisdrive-rm2-mysql(:33308)），11 表 + chain_tx_hash + UNASSESSED 默认 + uq_v2xeb_root。
- docker realtime verify（stdout/docker-realtime-verify.txt）：v2x_* 表 present、schema_migrations version=72、v2x_trust_views.effective_tier=UNASSESSED。

env 注：AEGIS_BOOTSTRAP_ADMIN_PASSWORD 需先设（up22 种子管理员前置），测试用 `bootstrap_admin_test_pw_2026`。

### TestSliceE_EndToEndScenario 覆盖（任务卡 body 全部场景）
1. **发送/接收车辆 + Gateway/V2XCommunicationBinding + V2XCommunicationGrant + PseudonymAllocation + 两个 PseudonymEpoch + V2XTrustCheckpoint**：全部创建且状态正确（AllocActive、2 epochs）。
2. **三条正常消息**：counter 1..3 全部 CRYPTO_VALID + FRESHNESS + REPLAY_OK + SEQUENCE_VALID 通过（R12 accept）。
3. **一条 Replay 消息**：逐字节重放 msg#2 → R8 REPLAY_DETECTED → drop（V2X_MESSAGE_REPLAY）。
4. **一条过期消息**：接收者 Now 已过 ExpiresAt → R7 MESSAGE_EXPIRED → drop。
5. **一条 Profile 越权消息**：DENM 不在 Grant/Epoch 允许位图 → R4 PROFILE_NOT_ALLOWED → drop。
6. **一个 EventClaim**（PROVISIONAL，自报 support_count=99 仅模拟输入）。
7. **两个独立 ObservationReceipt + 一个重复 Observer**：去重后 support=2、duplicate=1。
8. **一个 V2XEvidenceBatch**：证据链 + Merkle 根可复算（#101）。
9. **一个 V2XEventSettlement**：只用去重后支持数（≥ 阈值 2，自报 99 被忽略）→ SETTLED_EVENT_CONFIRMED。
10. **一次 Trust 反馈**：NORMAL→FROZEN 配额 4→0；HIGH_RISK 主体不可再获新 Allocation（§106）。
11. **链不在实时路径**：Verify 仅消费本地 checkpoint/epoch/grant，无链引用（§26.2 / TestVerifyNeverTouchesChain）。

## 3. 与验收点映射（任务卡 body + 63.4）

| 验收点 63.4 | 覆盖 |
|---|---|
| #80 单条消息用 RealtimeRecord，无完整 TrustOperation | TestAcceptance80 + TestVerifyNeverTouchesChain |
| #81 长期 VehicleIdentity 不进广播 | TestAcceptance81 |
| #82 Binding 绑定 Vehicle+Gateway | types.go + TestSliceE |
| #83 Allocation 引用 ACTIVE Grant | TestAcceptance83 |
| #84 Epoch 短有效期 + 消息额度 | TestAcceptance84_87_88 |
| #85 V2XTrustView 引用统一 Profile | trust.go（DeriveViewHash）|
| #86 Checkpoint 离线验证 | message.go + TestSliceE |
| #87 签名绑定 Profile/Epoch/counter/时间/位置/payload | TestAcceptance84（篡改 counter→签名失败）|
| #88 Replay 真实检测 | TestAcceptance84 + TestSliceE（replay）|
| #89 sequence/counter 回滚 | TestAcceptance84（counter 回滚→reject）|
| #90 同索引不同内容冲突 | checkSequence（COUNTER_REUSE/CHAIN_FORK）|
| #91 CRYPTO_VALID ≠ EVENT_CONFIRMED | TestAcceptance91 |
| #92 INSUFFICIENT_CONTEXT | TestAcceptance92 + ContextStatus 枚举 |
| #93 消息不直接控制执行器 | TestAcceptance93（无 STEER/BRAKE/START...）|
| #94 自报 support_count 不进最终结果 | TestAcceptance94_95_96 |
| #95/#96/#97 最终支持数独立去重；重复 Observer/多伪名不重复计数 | TestAcceptance94_95_96 + DeduplicateObservers |
| #100 普通消息不逐条上链 | TestAcceptance100_101 + 批量原则 |
| #101 EvidenceBatch 可复算 | TestAcceptance100_101 + MerkleRoot |
| #102 Settlement 引用 Observation/Dedup 根 | TestAcceptance102 |
| #105 Trust 影响下一配额/Profile | TestAcceptance105 |
| #106 模拟接口不冒充标准互操作 | TestAcceptance106 + SIMULATED_ADAPTER 诚实标注 |

## 4. 治理依据 / 差异记录（fail-closed）

- **治理依据（A1 up72）**：evidence/v29/governance-preapprovals.md 登记 "up72 = V2X 闭环"，本卡按其取用 up72，未占用预留槽 60-63（测试守卫验证）。
- **GAP-3 承接**：WP5 显式义务（G1 处置登记于本卡 comment）。store.go 的 V2XStore 投影契约 + up72 投影表（链事件→MySQL）实现；TestGap3_StoreAppliesChainEventsOnly + TestUp72NonDestructiveLiveDB（真实 DB）证明。
- **真实容器**：仅用隔离 MySQL 容器 aegisdrive-rm2-mysql(:33308)。Besu 链为"验证/审计锚"环节，本包为链无关确定性层（"链是锚，判断在端"）。
- **无浮点**：全部整数/哈希运算，无线程风险。
- **首切片边界（62 Slice E）**：不实现真实射频互操作、零知识去重、自动驾驶执行；SIMULATED_ADAPTER 与 *_LIKE profile 诚实标注（#106 / §42.2）。

## 5. 并行冲突记录（重要，供 team-lead 处置）

**共享 test-MySQL 数据库在并行派发下的 resetSchema 冲突**：A6 并行派发 WP3/WP4/WP5，三张 WP 卡共用同一 RM2 隔离测试库 aegisdrive_rm2_test。WP3/WP4 worker 正在对同库跑 `go test -tags=integration`（其测试含 resetSchema：DROP TABLE）。本卡完整链 `TestUp72RealDB`（resetSchema + RunMigrations up1→up72）实测被并行 reset 打断：up14 建 evidence_events 后，up52 时该表已被并行 reset 删除 → "Table evidence_events doesn't exist"。证据见上一轮运行记录。
**处置（本轮）**：改为**非破坏性** docker 实跑自测 `TestUp72NonDestructiveLiveDB`（只 apply 幂等 up72，CREATE TABLE IF NOT EXISTS，不清任何库表）→ PASS，证明 up72 DDL 真实 MySQL 有效。完整链 resetSchema 测试保留于 up72_integration_test.go，供**串行/audit 复跑**（与 WP4 "BLOCKED-ON-SIBLING on shared migrations.go" 同类问题）。
**共享 migrations.go 提交阻塞**：migrations.go 含 WP3(up70)/WP4(up71)/本卡(up72) 三方未提交改动，由并行各卡在各自 evidence 中登记。本卡按 WP4 先例**不单独 commit migrations.go**（避免混入 sibling 工作），仅 commit 本卡隔离文件；up72 注册 + 函数随协调后的 migrations.go 提交落地。

## 6. 结论

**PASS**：WP5 按 62 Slice E + 26-42 + 63.4 交付。tasks 卡 body 全部场景（3 normal/replay/expired/Profile越权/EventClaim/2 独立 Receipt/重复 Observer/EvidenceBatch/Settlement/Trust 反馈）在 TestSliceE_EndToEndScenario 全覆盖；up72 迁移真实 MySQL 有效（非破坏性 docker 实跑 PASS）；GAP-3 投影契约实现；evidence 按要求落盘七件套。

## 7. 交付物清单
- 代码：packages/v2xclosure/*（types/message/issuer/verify/event/trust/store + go.mod + 测试）
- 迁移：apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（func up72 + 注册，共享文件待协调提交）、
  up72_migration_test.go（静态）、up72_integration_test.go（完整链 resetSchema，串行复跑）、up72_livecheck_test.go（非破坏性实跑）
- 证据：本目录七件套（environment/source/manifest/checksums/commands/stdout/stderr/final-report/artifacts）