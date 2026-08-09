# AegisDrive ISE-R V2X-POLICY OBS 策略形式化 — 交付与验证报告

> 日期: 2026-08-09 11:31-11:44 (+08:00) | 任务: kanban t_19fe3f953c56f | 角色: chain-dev
> 分支: main @ HEAD 17594dc | 模式: 形式化 + 测试（不改行为）
> 依据(唯一范围来源): docs/project-history/2026-08-09_trustbase_plan.md 第6步 "V2X OBS policy formalization"
>    + 任务卡 body 四类测试 + OBS=1 设计语义（不改行为，只形式化+测试）
> 结论: **PASS** — 四类 OBS 场景 + 行为奇偶校验全部锁定；零运行时行为变更（纯新增文件，无迁移/DDL/被跟踪文件改动）

---

## 0. 核对起点声明（团队守则 6）
- 开工先读: docs/project-history/2026-08-09_trustbase_plan.md 全篇（第6步为范围源）；
  evidence/v29/trustbase/20260809-112757/（前一步 DEMO-RUNNER final-report，HEAD adc2723）。
- 授权: 本卡由 team-lead 创建，assignee=chain-dev，body 明示实现+测试+证据七件套；当前 run 由 kanban dispatcher 认领派活（run 146）。
- 分支/HEAD: main @ 17594dc；工作树仅新增本卡 3 个 Go 文件 + 证据；未改任何被跟踪文件（g1 卫生验收后无脏改动）。

## 1. 交付物（trustbase 第6步范围）
| # | 交付物 | 路径 | 说明 |
|---|--------|------|------|
| 1 | 形式化 OBS 策略模块 | apps/cloud-workers-go/internal/v2x/obs_policy.go | 显式状态机(OBSERVED/ACTIVE_WITH_MONITORING/TRUST_DECISION)+命名阈值(MinSourceCount/MinWeightConfidence/MinConfidenceScore/MinObservationWindowSeconds)+emitTrustEvent 命名谓词+EvaluateOBS 决策门 |
| 2 | 四类测试(1/2/4 + 奇偶) | apps/cloud-workers-go/internal/v2x/obs_policy_test.go | 单源监控/多源一致确认/冲突不确认/持续恶意降级 + ShouldEmitTrustEvent≡inline 奇偶校验 |
| 3 | 结算侧测试(3/4) | packages/v2xclosure/obs_settlement_test.go | 冲突→SETTLED_EVENT_CONFLICTED(DISPUTED)；持续恶意→FROZEN 配额归零、新分配拒绝 |
| 4 | 证据七件套 | evidence/v29/trustbase/20260809-114351/ | 本目录 |

## 2. 形式化内容（不改行为，只命名+锁定既有语义）
- 状态机: OBSERVED → ACTIVE_WITH_MONITORING →（足够多源/时间/一致性证据）→ TRUST_DECISION → emitTrustEvent=true。
  实体初始 score 50 → ACTIVE_WITH_MONITORING（OBS=1：单一信号只监控，不给全信任）。
- 阈值（均取自既有 authorityruntime/v2x.go + CandidatePool 默认值，仅命名）:
  - MinSourceCount = 3（CandidatePool.Threshold）
  - MinWeightConfidence = 150.0（CandidatePool.WeightThreshold，映射"confidence"为加权 quorum）
  - MinConfidenceScore = 70.0（CanBeSupportNode 门槛 = ACTIVE 域，即 score>=70 才能作为 support 节点）
  - MinObservationWindowSeconds = 60（CandidatePool.TTLSeconds，观测窗口）
- emitTrustEvent 显式谓词 = 生产 inline（worker.go evaluateTrustInTx: statusBefore!=statusAfter || IsSevereEvent || delta<-5）。
  奇偶测试穷举 {status 迁移 × severe × delta 边界} 断言形式化 ≡ inline。
- EvaluateOBS(pool, hash, identity, valid): sources>=MinSourceCount AND weight>=MinWeightConfidence AND identity valid → Confirmed/TRUST_DECISION；
  不足→ACTIVE_WITH_MONITORING；identity 吊销/隔离→OBSERVED（fail-closed）。

## 3. 四类测试验证结果（全部 PASS）
| 类 | 场景 | 断言要点 | 结果 |
|----|------|----------|------|
| 1 | 单源正常→MONITORING 无 rep transition | 初始50→ACTIVE_WITH_MONITORING；单 BSM(+0.5)→状态不变、CandidatePool PENDING(<3)、emitTrustEvent=false；EvaluateOBS=监控 | PASS |
| 2 | 多源一致→CONFIRMED | 3 个 ACTIVE(80) 投票→CONFIRMED；ACTIVE 实体+quorum→ALLOW；EvaluateOBS 身份有效→TRUST_DECISION、身份吊销→OBSERVED | PASS |
| 3 | 多源冲突→(内部)不确认+(结算)DISPUTED | (v2x) 低置信/不足/到窗口永不确认；(v2xclosure) 1 SUPPORT+1 CONTRADICT→SETTLED_EVENT_CONFLICTED | PASS |
| 4 | 合法身份持续恶意→settlement 后 rep 降低 | (v2x) 3×misbehavior(-15)→score 50→5→ISOLATED、emit>=1；(v2xclosure) FROZEN→quota 0、新分配拒绝 | PASS |
| 奇偶 | 行为不变 | ShouldEmitTrustEvent ≡ inline，2×5×11 组合穷举 | PASS |

验证命令全部正式: `go test -count=1 -run "TestOBS_" -v ./internal/v2x/` + `go test -count=1 -run "TestOBS_Class3|TestOBS_Class4" -v ./packages/v2xclosure/`。

## 4. 真实验证输出（详见本目录）
| 验证 | 结果 | 证据文件 |
|------|------|----------|
| OBS 四类+奇偶单测 (internal/v2x) | PASS 5/5 | obs_policy_test.txt |
| v2xclosure 结算侧 (3/4) | PASS 2/2 | obs_settlement_test.txt |
| cloud-workers-go 全模块回归 | PASS 0 FAIL | cloud_workers_full_test.txt |
| v2xclosure 全模块回归 | PASS | v2xclosure_full_test.txt |
| real-DB 集成 (aegisdrive-rm2-mysql 127.0.0.1:33308, AUD-08) | PASS | obs_real_db_integration_test.txt |
| gofmt / go vet | 干净 | （见命令与环境） |

real-DB 说明: 本卡为纯逻辑形式化，无新迁移/DDL（未新增 upNN）。DB 侧无回归用既有 AUD-08 集成套件在真实 MySQL(aegisdrive-rm2-mysql) 上独立重跑为证：
并发事件无 lost update(10→score 0)、7 条 TrustEvent(仅状态迁移/delta<-5/严重事件 emit——正是 OBS emitTrustEvent 语义)、回滚幂等无重复证据。

## 5. D8 判据（12 条）不回归
- 本卡仅新增纯函数 + 测试，零改动被跟踪生产文件（无协议/迁移/合约/状态机语义变更）；全模块 go test 0 FAIL。
- emitTrustEvent 行为被奇偶测试+real-DB AUD-08 双重锁定，语义与既有生产路径一致（OBS=1 是设计语义，非遗留瑕疵）。
- 未创建 hermes-verify-*；未制造演示专用假闭环；fail-closed。=> D8 不回归。

## 6. 缺项 / 限制记录（fail-closed，不掩盖）
| # | 严重度 | 现象 | 说明/消除 |
|---|--------|------|-----------|
| 1 | INFO | CandidatePool 为内存级，跨进程/跨实例 BFT 冲突结算语义由 v2xclosure.SettleEvent 承载（本卡类3在 v2xclosure 断言 SETTLED_EVENT_CONFLICTED） | 设计语义：内存候选池只做本工作节点内确认；链上/结算冲突由 v2xclosure 结算层判定。文档已标注 |
| 2 | INFO | EvaluateOBS 为形式化封装(读 CandidatePool CONFIRMED 状态+身份门)，生产 worker 仍走 evaluateTrustInTx 原路径，未经 EvaluateOBS 接线 | 刻意为之：不改行为。EvaluateOBS 作为决策契约文档+测试锚点，后续如需统一走它须单独治理变更 |


## 7. 结论
**PASS（诚实交付）** - V2X OBS 策略状态机形式化完成：
- OBSERVED→ACTIVE_WITH_MONITORING→TRUST_DECISION→emitTrustEvent 状态机 + 四项命名阈值 + emitTrustEvent 谓词从隐式变成显式、可测试、可引用。
- 四类 OBS 场景（单源/多源一致/多源冲突/持续恶意）在 internal/v2x + packages/v2xclosure 两侧全部锁定为 PASS。
- 行为零变更：奇偶校验穷举断言形式化≡inline；real-DB AUD-08 无回归。OBS=1 确认为设计语义，未当作瑕疵修改。
- 证据七件套完整落盘本目录；未创建 hermes-verify-*；无迁移/DDL。
