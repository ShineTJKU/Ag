# AegisTrust V2.9.1 全链路函数级验收 — 降级/假实现/未接线清单（degradation-list）

> 日期：2026-08-07 | 任务：kanban t_19fdb623b4c21 | 角色：auditor | 分支：main | HEAD：9369636 | 模式：只读 + 正式命令复现
> 按严重度排序：MAJOR / MINOR / INFO。fail-closed：查不到 = NOT_VERIFIED，不写成降级之外的 PASS。

## 严重度定义
- **MAJOR**：真实缺陷/未接线，影响功能闭环真实性声明或生产可达性，须在验收结论中如实披露，下游不可当作已闭环。
- **MINOR**：缺口/边界，不影响核心闭环但影响完整性或披露完整性。
- **INFO**：观察/待确认，非缺陷，仅记录。

---

## DEG-1（MAJOR）库层 v29 包 ↔ apps 生产调用点 双轨未闭合（7/8 包 0 生产调用点）

**现象**：本审计用 Go import 图独立核查，8 个 in-scope 库包中仅 `evidencev29` 有 apps/ 生产调用点
（apps/cloud-workers-go/internal/deposition）。其余 7 个包 `identityfoundation / digitalkeyv29 /
legitimacy / v2xclosure / trust / contractmigration / canonical` **在 apps/cloud-api-go、
apps/cloud-workers-go、apps/vehicle-ingress-go 中均 0 import**。且应用内部业务 worker 为**独立实现**：
- `apps/cloud-workers-go/internal/v2x/worker.go`（1006 行）自带 `TrustEvent`(L74)、`evaluateTrustInTx`(L619)、
  `computeScoreDelta`(L923)、`decisionForStatus`(L1005)——**复刻**了 trust/legitimacy/v2xclosure 的评估语义，
  未调用这三个库。
- `apps/cloud-workers-go/internal/digitalkey/worker.go`（1048 行）自带 `reputationLevel`(L981)、
  `insertTrustEvent`(L882)——未调用 trust/legitimacy/identityfoundation/digitalkeyv29。
- ops 服务 `apps/cloud-api-go/internal/application/digitalkeyopssvc`、`v2xopssvc` 同样为独立 DB 实现，
  未调用上述库包。

**影响**：V2.9.1「库层闭环」与「生产闭环」是**两条并行实现**，共用同构语义但**非同一代码路径**。
库层 141 项测试证明的是库自身状态机正确，**不证明**生产 worker/服务调用了这些库。若对外主张
「identityfoundation/legitimacy/v2xclosure/trust 库构成全链路闭环」，该主张**无生产调用证据支撑**（fail-closed = NOT_VERIFIED）。
这呼应 final-acceptance 已披露的 GAP-C（运行时 MySQL 投影 consumer 缺失）并扩展到：除 evidencev29 外的库均无生产接线。

**消除方式**：① 如实披露为「库层实现 + 生产独立双轨」，不宣称库构成生产闭环；② 或后续切片将
trust/legitimacy/v2xclosure 库接入生产 worker 的评估路径（消除重复实现）；③ 或至少对库↔生产语义做
一致性 golden-vector 交叉验证（如 canonical 已在做的向量测试）证明语义等值。

---

## DEG-2（MAJOR，已知 GAP-C）Persistence 为内存 map，无生产 MySQL 投影 consumer

**现象**（源码核查，均为 map 字段的测试替身）：
- `packages/identityfoundation/store.go:24` `memoryStore`（map 字段）+ `NewStore()`(L69) 注释明言
  「in-memory projection(test double)」「a later WP replaces it with a MySQL projector」→ **未实现**。
- `packages/digitalkeyv29/memory.go:24-36` `NewMemRegistry()` 返回 `memRegistry`（map），注释明言
  「used by tests and as a reference for the production MySQL-backed registry (up70 tables)」→ MySQL 实现**不在本包**。
- `packages/legitimacy/store.go:52` `NewLegitimacyStore()` 返回 `memoryStore`（map）。
- `packages/v2xclosure/store.go:56` `NewV2XStore()` 返回 `memoryV2XStore`（map）。

**影响**：identityfoundation/digitalkeyv29/legitimacy/v2xclosure 的「仓库层」全部退化为内存 map，
无运行中 Go consumer 写入 MySQL 投影表。「MySQL 状态来自链事件」(53.3 / Slice A 验收点5) 仅成立为
契约(接口)+DDL(up68/70/71/72)+内存自证，**运行时落地未达成**。这是 final-acceptance GAP-C(MAJOR, open) 的
函数级定位——四个包的 Store/Registry 构造器即持久化降级点。

**消除方式**：实现并接线真实 MySQL projector/registry（消费链事件 → 写投影表），用真实 DB 集成测试替换内存自证。

---

## DEG-3（MINOR）contractmigration real-DB 集成测试 Environment-gated（默认 SKIP）

**现象**：`packages/contractmigration/contractmigration_integration_test.go:5` 有 `//go:build integration`；
`realDSN()` 依赖 `CM_TEST_DSN` 环境变量，未设置即 `t.Skip`(L22)。
本次 `go test -count=1 ./...`（无 -tags）只运行了 unit 测试（TestComputeMigrationRootDeterministic、
TestShadowRead、TestRebuildProjection、TestProposal_*、TestEmptyPlanRejected 等），**TestUp65TablesExist /
TestAuthorityGuardRealDB / TestMigrationRootRealDB 未执行**（环境门控跳过）。

**影响**：contractmigration 的「真实 DB 表存在性 / 权威守卫拒绝 / 迁移根」这三项 real-DB 证据
在默认命令下不可复现，需显式 `-tags=integration` + DSN。非缺陷（G3/G4 已用 real-DB 跑过），
但属「环境缺失 SKIP」类，须在矩阵中如实标注（本审计已标注）。

**消除方式**：在 evidence 中登记含 DSN 的完整集成命令（G3 已做）；默认 CI 如需强制，可注入 CM_TEST_DSN。

---

## DEG-4（INFO）cloud-api-go 旧端点存在无条件 NOT_IMPLEMENTED 返回

**现象**：`apps/cloud-api-go/internal/http/handlers/` 中：
- `digital_key_ops.go`/`v2x_ops.go`/`governance_reputation.go` 的 `BACKEND_REQUIRED`(501) 为 **service-nil 防御守卫**
  ——service 注入时走真实逻辑（main.go 已注入 digitalKeyOpsSvc/v2xOpsSvc/reputationSvc），**非 stub**。
- 但 `aud_status.go:34`、`ops.go:50`、`ops_aggregation.go:21/39/89/113/142/160/180`、`audit_unified.go:52`
  存在返回 `NOT_IMPLEMENTED`(501) 的分支，其中 aud_status.go:34 与 ops.go:50 需人工确认是否为无条件 stub。

**影响**：部分审计/运行状态聚合端点可能在前端显示为「未实现」。因 service 已注入，多数守卫不触发；
但 `aud_status` 等相关端点若 service 恒 nil 或分支恒走 501，则该功能不可用。需逐个确认（本次未逐一验证所有 501 分支是否可达）。

**消除方式**：逐端点确认 501 分支的真实可达性；对不可达功能在 README/API 文档如实标注 NOT_IMPLEMENTED，不宣称可用。

---

## DEG-5（INFO）real-chain evidencev29 链路测试本环境 Besu 未起 → NOT_RE-RUN

**现象**：`apps/cloud-workers-go/internal/deposition/chainreader_realchain_test.go:36` `liveChainOrSkip`
依赖 `AEGIS_BESU_RPC_URL`(默认 :8545) + `AEGIS_BESU_ANCHOR_SIGNER_KEY`；本环境 Besu 未监听 8545（探活失败）、signer key 未提供 → 测试 SKIP。

**影响**：本轮无法独立重放「AnchoredSettlesTrusted PASS / SamePlatformSelfMade_Denied PASS」两项
真实链证据。它们已被 G-Final(final-acceptance §3) 归档为真实 PASS（当时 Besu 起、signer 注入）。
属环境 SKIP，非代码缺陷。

**消除方式**：在 Besu 栈 + signer key 就绪环境下重跑；或引用 G-Final 已归档证据。

---

## 附：非降级确认项（避免误报 PASS）
- 库层 build/vet/test：8 包 `go build` exit 0、`go vet` 无输出、`go test -count=1` 141 项真实 PASS（0 注水）。
- 三业务投影 real-DB：`go test -tags=integration -run TestUp70RealDB|TestUp71RealDB|TestUp72RealDB` 独立重跑 **3 PASS**。
- ops 服务：digitalkeyopssvc/v2xopssvc 为真实 DB 实现且 main.go 已注入（非 Mock、非 stub）。
