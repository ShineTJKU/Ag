# AegisTrust V2.9.2 OTA-OPID-THREAD — operation_id 贯穿 OTA 生产链到 settlement/AuditBundle（P0-11 前置）实施报告

> 日期 2026-08-09 00:04+0800 | 任务 t_19fe20dcb164c | 角色 chain-dev | 分支 main (HEAD e4df4b0) | 模式 授权范围内生产接线 + fail-closed

## 0. 起点声明（规则6）
- 起点任务卡：t_19fe20dcb164c（team-lead 创建，因 P0-8 阻断依赖项③，卡内明确 task + 完成标准）。
- 依据：docs/project-history/2026-08-08_v292_p0_implementation.md D1（operation_id 唯一生成、禁止 deposition- 硬编码派生）+ D8 CLOSED 判据 + P0-11（AuditBundle 重建）；P0-8 授权动作③（operation_id 贯穿）。
- 栈核对（实测）：cloud-api 8000 / besu 8545 / mysql 3307 / rm2-test 33308(aegisdrive_rm2_test) / workers 全 Up；e2e 基线 PASS=19 FAIL=0（本卡未降级）。
- 范围来源唯一：closure_plan P0-11 + p0_implementation P0-1 operationssvc / D1。无 PROPOSED/NOT_CANONICAL 臆测。

## 1. 审计缺口（本卡要关闭的）
P0-8 实测（PARTIAL/IMPLEMENTED_NOT_WIRED）D8 ④ operation_id 入口到 AuditBundle 未达：
- OTA 生产链（E2EOrchestrator, internal/ota）per-settlement 只写 evidence_events/evidence_anchors/settlement_provenance_verification/trust_events；
  未写 canonical settlement_record / state_transition_requirement / audit_reconstruction_bundle —— GET /operations 无法按 operation_id 重建完整 OTA 链（P0-11 缺达）。
- evidence_events 未落 operation_id 列（GET /operations 的 evidence stage 查不到）。

## 2. 交付物（生产接线）
1. **operations 台账贯穿**：OTA 链入口 createOperation(REQUESTED) + 逐阶段 advanceOperation(EVIDENCED->ANCHORED->SETTLED->TRANSITIONED->COMPLETED)。
2. **evidence_events.operation_id**：persistEvidence 落相同 operation_id（GET /operations evidence stage 可查）。
3. **settlement_record.operation_id**：buildAndPersist 落 canonical §46 settlement_record（decision/reason_code/subject_id=vehicle）。
4. **state_transition_requirement.operation_id**：adverse/untrusted 路径 feedback 后落 §90.4 transition（SUSPEND_CAPABILITY, SATISFIED）——trusted 不伪造。
5. **audit_reconstruction_bundle.operation_id**：rebuildBundle 后落 §86.3 bundle（从 operation_id 重建整链）。
6. **单元/集成测试**：assertOperationChainRebuilt（5 阶段 operation_id 一致可重建）+ cleanupOTAE2EStageOps（immutable opid 可重跑）+ TestOperationsRebuildFullOTAP11（operationssvc.GetByID 读回全 4 阶段 refs）。

## 3. 验证结果（formal，真实栈/真库）
| 检查 | 命令 | 结果 |
|---|---|---|
| OTA E2E 三路径（NORMAL/ATTACK/FAILURE） | go test -tags=integration -run TestOTAE2E ./internal/ota/ -v | PASS 3/3 exit=0 |
| GET /operations P0-11 重建 | go test -tags=integration -run TestOperationsRebuildFullOTAP11 ./internal/application/operationssvc/ -v | PASS evidence=1 settlement=1 transition=1 audit=1 |
| workers build | go build ./... (internal/ota) | exit=0 |
| workers vet | go vet ./... | exit=0 |
| workers unit | go test ./internal/ota/ ./internal/settlement/ ./internal/authorityruntime/ ./internal/deposition/ | ok 全 |
| workers integration (ota/settlement/authority/transition/deposition) | go test -tags=integration -count=1 ... | ok 全 |
| operationssvc integration | go test -tags=integration ./internal/application/operationssvc/ | ok（含原测试） |
| cloud-api build | go build ./... | exit=0 |
| 主 e2e 回归 | python tools/e2e_no_vehicle_test.py | PASS=19 FAIL=0 |
| DB operation_id 链 | docker exec mysql ... | OPERATION(COMPLETED)/EVIDENCE/SETTLEMENT/BUNDLE 全部同 operation_id |

> 归一化证据：stdout/ota-e2e-canonical.txt（PASS 3/3）、stdout/p011-rebuild.txt（PASS）、stdout/e2e-regression.txt（PASS=19 FAIL=0）、stdout/db-opid-chain.txt、stdout/integration-workers.txt、stdout/p011-operationssvc-integration.txt。

## 4. 变更说明
- 改了什么：apps/cloud-workers-go/internal/ota/{e2e.go, e2e_store.go, e2e_integration_test.go} + 新增 e2e_opid.go；
  apps/cloud-api-go/internal/application/operationssvc/service_integration_test.go 增加 P0-11 读回测试。
- 治理依据：任务卡 t_19fe20dcb164c（team-lead）+ D1 + P0-11；无新迁移号（目标列 up77/up78 已存在）。
- 信任边界/攻击面：operations 台账 advanceOperation 单调仅前推（拒绝回退/跳序，fail-closed）；settlement_record 仅 trusted/untrusted 终态由 settlement 对象派生（Finalize 唯一入口，不伪造）；audit bundle 由 rebuildBundle 从真实 settlement 对象组装，禁止从 tx 单独声称锚定；transition 仅 adverse 触发、自证 SATISFIED（coordinator 重读已形成状态）。根列按 VARCHAR(64) 截界（同一 verifiable-root 派生，跨阶段可重建一致）。
- 怎么验证：见上表命令 + stdout/*.txt。

## 5. D8 CLOSED 判据诚实核对（本卡相关条目）
| # | 判据 | 本卡 |
|---|---|---|
| ③ operation_id 从入口到 AuditBundle 不变 | 达成（OTA 链每阶段写同一 canonical operation_id，P0-11 读回 4 阶段一致） |
| ⑫ AuditBundle operation_id 重建 | 达成（audit_reconstruction_bundle 落 operation_id，operationssvc.GetByID 读回 audit bundle ref） |
| ④ 真实 MySQL/Besu | 部分（本卡在隔离真库+真 Besu 终局环境验证 OTA 链；车端 accept/decrypt/install 仍走 gateway 侧，受 RIG-GATEWAY-SIG 依赖） |
| ⑥ Anchor 真 receipt+block+finality | 部分（本卡复用 archived/real chain anchor；settlement 终局由 settlement worker 真锚定路径佐证） |

> 结论：本卡（OTA-OPID-THREAD operation_id 贯穿到 settlement/AuditBundle）**实现完成并证据可复现**（production 写入 + P0-11 读回）。整链 CLOSED 仍需 P0-9/10（DigitalKey/V2X）与 RIG-GATEWAY-SIG（车端签名）联动，本卡不据此伪造 CLOSED。FINAL STATUS = IMPLEMENTED_VERIFIED（本卡范围）；未写全链 CLOSED。
