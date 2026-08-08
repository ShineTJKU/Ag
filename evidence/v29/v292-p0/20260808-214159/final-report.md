# P0-2 Settlement Worker — 证据 final-report

- 任务: AegisTrust V2.9.2 P0-2 (kanban t_19fe168680738, assignee chain-dev)
- 角色: chain-dev (联盟链开发工程师)
- base_commit: 8c352c7a1d9f0eb7459cda56aa4f72aacccdd4a9
- timestamp: 2026-08-08 21:41~21:44 (+08:00)
- 依据: docs/project-history/2026-08-08_v292_closure_plan.md P0-2; 2026-08-08_v292_p0_implementation.md P0-2; V2.9.2 修订版 §46 Settlement; decision D2/D8

## 交付内容

公共 `settlement-feedback-worker` 生产组件（apps/cloud-workers-go 内 daemon），OTO / DigitalKey / V2X 共用治理终局：

1. **迁移 up78**（cloud-api-go migrations.go + up78_integration_test.go）
   - `settlement_outbox`：D2 DB transactional outbox（Anchor Worker 终局事务内写 ANCHOR_FINALIZED 交接；settlement worker at-least-once 消费；唯一键 (operation_id,evidence_batch_id) 幂等）
   - `settlement_record` 延展 P0-2 §46 正式对象字段：subject_id/decision/reason_code/previous_state_digest/resulting_transition_type/authority_version
   - A1 治理登记（evidence/v29/governance-preapprovals.md 增登 up78）
   - 已实际应用到生产库 aegisdrive@3307（schema_migrations 头 = 78）
2. **Anchor Worker 出站**（internal/anchor/worker.go `publishSettlementHandoffs`）：batch 达 ANCHORED 时，在**同一 DB 事务**内为该 batch 下每个带 operation_id 的 evidence 写 settlement_outbox PENDING（崩溃安全）。
3. **internal/settlement 包**：
   - store.go：outbox claim(原子)/mark SETTLED|BLOCKED、ReconcileAnchoredHandoffs（D2 recovery 路径）、AdvanceOperation（REQUESTED..COMPLETED 单调）、LoadOperationMeta
   - verifier.go：`CollectAndDecide`（按 operation_id 收集 evidence + 派生 trusted/untrusted）+ `VerifyAndSettleTrusted`（经 deposition.RebuildAnchorReceiptFromChain + evidencev29.SettleTrusted 真实链重验 → §46 Settlement）
   - worker.go：daemon orchestrator（reconcile+consume 循环，BLOCKED-on-no-real-anchor，operation 终局 COMPLETED）
4. **daemon** cmd/settlement-feedback-worker/main.go：生产入口，真实 DB + 真实链 reader（deposition.RealChainReader），feedback adapter 接入 §98 TransitionCoordinator。

## 验证（真实命令 + 真实 DB + 真实链）

| 验收项 | 结果 | 证据文件 |
|---|---|---|
| up78 real-DB 迁移 | PASS (28.2s) | test-up78-*.txt |
| settlement worker 集成（real MySQL）：无真实 anchor → BLOCKED，未写 settlement_record，operation 停留 ANCHORED | PASS | test-settlement-*.txt (NoRealAnchor_Blocks) |
| settlement worker 集成：已确认 anchor → SETTLED_TRUSTED，settlement_record+provenance 写入，operation→COMPLETED | PASS | test-settlement-*.txt (Trusted_Persists) |
| 单元/build/vet（cloud-workers 受影响包 + cloud-api） | PASS | test-unit-*.txt, build-*.txt |
| daemon 生产入口 boot（生产库 + live Besu, WORKER_RUN_ONCE） | PASS (exit 0) | daemon-run-*.txt |
| up78 应用生产库（cmd/migrate） | PASS (exit 0) | migrate-production-*.txt |
| e2e 回归（tools/e2e_no_vehicle_test.py, live docker） | PASS 19/0 | e2e-*.txt |

## 诚实限制（fail-closed 记录，D8）

- **真实链锚定=trusted SETTLED_TRUSTED 的 end-to-end**：worker 集成测试用注入的 `confirmedReader`（与 deposition.RealChainReader 的真实链读取响应形状一致）证明 §46 settlement + provenance + operation 终局真实写库；真实链 finality 检测本身由既有 `deposition/chainreader_realchain_test.go`（真实 Besu 真锚定）覆盖——该测试在无 `AEGIS_BESU_ANCHOR_SIGNER_KEY` 时 SKIP，本轮环境未注入 signer，故真实锚定的 trusted 结算单测在该环境未升级运行（诚实标注）。
- **authoritative state 真变 + 下一 Authorization 观察到变化**（D8 ⑨⑩）属 **P0-3**（TransitionCoordinator 生产接线 / transition executor 写 CapabilityEpoch/Lease/reputation）。P0-2 只把 §98 TransitionCoordinator 调用点接线（untrusted 由 feedback adapter 调用，nil executor → fail-closed BLOCK，不伪造 SATISFIED）。未越界声称。
- **发现既有缺陷（非本轮引入）**：`internal/anchor/worker_integration_test.go` 与 production `worker.go` 均定义 `ensureAnchorSchema` → `-tags integration` 下 anchor 测试报 redeclaration 编译错。该冲突在 P0-2 改动前即存在（production 函数未改），未在本轮修复（属独立清理，不在 P0-2 范围）。已诚实记录。
- **生产 DB 数据**：无既有 operation 贯穿证据（evidence_events.operation_id 为 0 行、无 ANCHORED batch），故真实生产"已锚定操作→结算"数据驱动留待 P0-8/9/10 业务 E2E。

## 结论状态

P0-2 settlement-feedback-worker 生产组件：**IMPLEMENTED + real-DB/real-schema verified**。
依 D8 判据诚实定为：settlement 生产路径 ②③④ 满足；Transition 修改权威业务状态 ⑨⑩ 依赖 P0-3。
不写 CLOSED/PASS 全链（权威状态反向治理未完成），标 **IMPLEMENTED_NOT_WIRED_FOR_TRANSITION（P0-3 接线）**。
