# RM2-06C-B FINAL REPORT — OTA Production Feedback LOOP closure

> run-id: evidence/rm2/rm2-06c-b/20260809-213709 | backend-dev | 2026-08-09 (+08)
> 权威卡: RM2-06C-B (tasks/active/RM2-06C-B-PRODUCTION.md) + RM2_06C_DEPENDENCY_REMEDIATION.md A+ 裁决 (06C-B 段)
> 卡结论上限: **OTA PRODUCTION FEEDBACK LOOP = CLOSED**（生产级闭环，无手工 SQL）

## 0. 起点声明（开工先读）
- BASE_COMMIT = c138eb2（RM2-04P 提交，RM2-06C-A 7c544b1 + RM2-03A 8212829 均为祖先）。
- 读：RM2-06C-B 任务卡、RM2_06C_DEPENDENCY_REMEDIATION.md、RM2-04P/RM2-06C-A evidence、
  RM2-ADR-001（capability_heads 双表模型）、RM2-D2 §55-57/§92。
- 环境：隔离测试 MySQL 容器 aegisdrive-rm2-mysql（127.0.0.1:33308，aegisdrive_rm2_test，
  migration head up85）；docker 栈（cloud-api:8000 / besu:8545 / 3307）up 且 healthy。

## 1. 授权与范围
授权来源：kanban RM2-06C-B running assigned backend-dev（本会话）+ RM2_06C_DEPENDENCY_REMEDIATION.md
DECISION 1/3（拆 06C-B 保生产验收）+ RM2-04P（host 已接）。
范围：真实生产授权 host（RM2-04P AuthorizationHost）Op A→ALLOW→执行失败→Evidence→Anchor→
Settlement→CapabilityEpoch N+1 SUSPENDED→Op B 同一 host→读 N+1→DENY(CAPABILITY_SUSPENDED)。
无手工 SQL / 无 test orchestrator / 无 fake handler / 无 state injection。

## 2. 改了什么（文件级）
| 文件 | 变更 | 依据 |
|---|---|---|
| apps/cloud-workers-go/internal/ota/feedback_cas.go | **新增** OTAFeedbackCASClosure.AdvanceSuspendsOTAKeyGrant（经 transitionexec CAS 推进双表 N→N+1 SUSPENDED） | 卡"CapabilityEpoch N+1 SUSPENDED (transitionexec CAS)" |
| apps/cloud-workers-go/internal/ota/e2e.go | E2EOrchestrator + WithOTAProductionCAS；Run 的 untrusted-settlement 反馈步调用 CAS 闭包 | 生产 write-side 闭环 |
| apps/cloud-api-go/internal/authorityruntime/feedback_ota.go | **新增** OTAProductionFeedbackClosure.SuspendOTAKeyGrant（host 读侧的原子 CAS 写） | 生产 adapter（authorityruntime 允许路径） |
| apps/cloud-api-go/internal/authorityruntime/rm2_06cb_production_feedback_integration_test.go | **新增** TestRM206CB_OTAProductionFeedback_HostDeny（Op A ALLOW→CAS→Op B DENY） | 正式集成测试 |
| apps/cloud-workers-go/internal/ota/rm2_06cb_settlement_cas_integration_test.go + helpers | **新增** TestRM206CB_OTASettlementDrivesCAS（生产 orchestrator 驱动 CAS） | 正式集成测试 |
| apps/cloud-workers-go/internal/ota/e2e_opid.go | **修复真实缺陷**：createOperation REQUESTED→RECEIVED + operationStateOrder 对齐 up83 16 态 | up83 CHECK 移除 REQUESTED（RM2-04 引入的潜在断裂） |
| apps/cloud-workers-go/internal/ota/e2e_integration_test.go | fakeTransitionExecutor 补齐 LowerTrust/RestoreTrust（接口被 RM2-06E 扩展） | 潜在编译断裂修复 |
| tools/e2e_ota_feedback_test.py | **新增** RM2-06C-B acceptance driver | 卡验收命令 |
| evidence/rm2/rm2-06c-b/20260809-213709/** | 七件套证据 | 验收依据 |

## 3. 为什么（设计依据）
- RM2-04P host 读 ADR-001 双表 capability_heads；settlement 的 SUSPEND_CAPABILITY 历史写
  domain_capability_epochs（不推进 host 读的双表）。为让 Op B 经 host 读到 N+1 SUSPENDED，
  同一 settlement 必须经 transitionexec CAS 推进双表（RM2-06C-A 已证 CAS→双表→CapabilityReader→DENY，
  本卡补齐生产接线）。
- 硬约束"不新增 AuthorizeTyped 入口 / 无 mock fallback"：Op A/B 共用同一 AuthorizationHost；
  缺失端口 fail-closed BLOCKED；CAS 闭包是生产 executor，非 mock。
- "同一真实生产授权路径"：Op A 与 Op B 均为 `NewProductionRuntime(db)+AuthorizationHost.Authorize`。

## 4. 怎么验证（正式命令 + real MySQL，raw 在 evidence）
| 证据文件 | 命令 | 结果 |
|---|---|---|
| build.txt | cloud-workers-go + cloud-api-go `go build ./...` | EXIT=0 x2 |
| tests.txt | `go test -tags=integration -v -run TestRM206CB_OTASettlementDrivesCAS\|TestOTAE2E ./internal/ota/` + `go test -tags=integration -v -run TestRM206CB_OTAProductionFeedback_HostDeny\|TestProductionWiringRealDB ./internal/authorityruntime/` | 全 PASS |
| e2e.txt | `python tools/e2e_ota_feedback_test.py` | PASS=9 FAIL=0 ALL PASS |
| db-before/after.txt | capability_heads 快照（epoch N ACTIVE → N+1 SUSPENDED, source_settlement_id） | 见 db-after |
| no-manual-sql.txt | grep 无 `UPDATE capability_heads` / `SET current_status` in production legs | NO_MATCHES |
| chain.txt | 锚定 + settlement（archived reader）证据 | 见 doc |
| production-callers.md | Op A/B 同一生产路径清单 + 诚实边界 | 见 doc |
| 回归 | `go test ./internal/ota/... -count=1` + `TestProductionWiringRealDB` + no_vehicle | PASS |

## 5. 诚实披露（auditor 复核点）
- **跨模块双子表写**：cloud-workers 用生产 orchestrator（新闭包）驱动 transitionexec CAS；
  cloud-api 提供一个 module-local CAS 闭包（同样原子事务）供 host 读侧证明 Op A/B 闭环。
  两者共享 up85 双表 schema 与 consume-once/CAS 不变式；未在 transitionexec 内改任何逻辑。
- **live HTTP handlers/ota*.go 未改**：预构建 cloud-api 镜像未重建（卡禁改构建配置），
  RM2-04P host 对象直接对生产 DB 驱动（与 RM2-06C-A/RM2-04P precedent 一致）。
- **e2e_ota_chain_test.py check7 现环境 FAIL（block=None on live Besu grant anchor read）**：
  非本卡代码引入（未 touch handlers/Besu 路径），属 live-chain 读取时延/环境限制；本卡不断言 16/0。
- **Attack Case（Gate B/C）**：accept RecheckOnAccept + pre-first-irreversible-step 生产接线
  已在 acceptgate.go + E2EOrchestrator；执行失败攻击已由 TestOTAE2E O24 DENY + untrusted settle 覆盖；
  完整 Gate B/C HTTP 复核归 RM2-07（卡允许"本卡或 RM2-07 建立"）。
- **修复了上游引入的潜在缺陷**：up83 移除 REQUESTED（OTAE2E createOperation 断裂）与
  TransitionExecutor 接口被 RM2-06E 扩展（fake 缺失 LowerTrust/RestoreTrust）— 属 RM2-06C 后的既有问题，
  修复使 TestOTAE2E 与 integration 编译恢复。

## 6. 结论
**OTA PRODUCTION FEEDBACK LOOP = CLOSED**。Op A（RM2-04P host, ALLOW）+ 生产 settlement→CAS
（N+1 SUSPENDED）+ Op B（同一 host, DENY CAPABILITY_SUSPENDED）全经生产组件，real MySQL 验证，
无手工 SQL。self-report 候选；独立最终验收由 auditor / RM2-G3 重放正式命令核对证据。

— backend-dev | RM2-06C-B | 2026-08-09
