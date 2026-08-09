# RM2-06E final-report — V2X Feedback E2E（V2X Settlement→LOWER_TRUST→Next Eval 变权重）
> run-id: evidence/rm2/rm2-06e/20260809-193738 | chain-dev | 2026-08-09T19:37 (+08)

## 起点声明
- 权威范围来源: tasks/active/RM2-06E-V2X-FEEDBACK.md (decision=RATIFIED, impl=NOT_STARTED) +
  docs/project-history/RM2_D2_* (RM2 D2 §73/§72/§47/§119, E2E-04) + RM2-ADR-001 + RM2-ROADMAP。
- 治理授权: 任务卡 decision=RATIFIED 且带生产 wiring 授权路径（internal/v2x, settlement,
  transitionexec, authorityruntime, tools/e2e_v2x_feedback_test.py 新增）。
- 分支: main @ HEAD 3d8d03f (工作树含 RM2-06 committed + 并行 RM2-06C/D 未提交工, 均不属本卡)。
- 环境: aegisdrive-rm2-mysql (127.0.0.1:33308, aegisdrive_rm2_test, 迁移到 up85) + BeSu QBFT
  8545/8555 + cloud-api 8000。集成测试用 REAL MySQL; 链复验按主仓既有 confirmedReader 法。

## 交付物（按任务卡四验收目标）
1. V2X settlement 生产产生（真锚）
   - settlement_type=V2X_EVENT, state=SETTLED_UNTRUSTED, anchor_block=42, tx=0xtx-v2x,
     provenance verified=1/found=1/finalized=1（db-before-after.txt）。
2. LOWER_TRUST 由 settlement 驱动（Epoch N->N+1）
   - requirementFor(V2X+UNTRUSTED)=ReqLowerTrust; transitionexec.LowerTrust 把 v2x_reputation
     score 80->65, status ACTIVE->ACTIVE_WITH_MONITORING（UPDATE 唯一权威写者, 非直接分）。
   - transition_requirements: LOWER_TRUST SATISFIED keyed 到 V2X 实体（#48 幂等）。
3. 下一次评估读取新 trust（权重/置信度变化, 单源 MONITORING 不伪造 CONFIRMED）
   - CanBeSupportNode(ACTIVE,80)=true -> CanBeSupportNode(ACTIVE_WITH_MONITORING,65)=false;
     TrustPolicy.Evaluate 单源低信任 => CANDIDATE/MONITORING, 绝不 ALLOW/CONFIRMED。
4. 无手工 SQL 直写 v2x_reputation / trust_states
   - 集成测试/验收脚本无 UPDATE v2x_reputation/trust_states; 降级只经 executor.LowerTrust
     （no-manual-sql.txt）。

## 验证（正式命令 + real MySQL, 真实输出在 evidence）
| 文件 | 内容 | 结果 |
|---|---|---|
| build.txt | cloud-workers-go + cloud-api-go go build ./... | EXIT=0 x2 |
| tests-unit.txt | go test ./internal/v2x/... ./internal/settlement/... -count=1 | PASS exit=0 |
| tests-integration.txt | go test -tags=integration -v TestSettlementWorker_V2X_Feedback_LowerTrustNextEval (+DK) | PASS |
| e2e.txt | tools/e2e_v2x_feedback_test.py | PASS=5 FAIL=0 ALL PASS |
| db-before-after.txt | settlement/v2x_reputation/transition_requirements/provenance 快照 | 降级实证 |
| chain.txt | 锚定 + 回归 | 见 doc |
| no-manual-sql.txt | 无手工 SQL 审计 | 见 doc |
| production-callers.md | 生产调用点 + 诚实 scope | 见 doc |

回归: e2e_capability_feedback_test.py (RM2-06 CAS/up85/no-vehicle) 10/0 PASS — 未破坏 OTA 能力反馈。
e2e_v2x_chain_test.py (P0-10 生产流) 因 Redis 127.0.0.1:6379 未运行 -> 环境 BLOCKED（不编造 15/0）。

## 诚实 scope 披露 (fail-closed)
- LOWER_TRUST 过渡类型路由: 协调器/枚举原仅 capability/binding/usekey。按既有反馈流水线先例
  （commit 32aa442 在 vendor evidencev29 添加 coordinator.go）扩展 ReqLowerTrust/ReqRestoreTrust
  + TrustLoweringPlan/Result + executeLowerTrust/executeRestoreTrust + formedState V2X 带。
  packages/evidencev29 本就不含 coordinator.go（32aa442 遗留不对称），本卡未在 packages/ 复刻。
- 未新建 migration：复用既有权威表 v2x_reputation 作 D2 "等价权威状态"；未消耗 RM2 reserved
  迁移号（80..82 84..89），不违背 RM2_MIGRATION_LINE_DECISION。
- settlement_record.subject_id 透传给过渡（Settlement 增 SubjectID 字段），使 LOWER_TRUST 绑定到
  恶意发送者实体而非仅 operation id；OTA/DK 分支不回退（仍用 operation id）。
- 生产 HTTP/stream host 接线 (Redis vehicle.v2x.decision) 非本卡；本卡证明 production worker
  反馈管线闭环（settlement worker + transitionexec + feedback adapter, 真实 DB + 链复验）。

## 停止条件
max_remediation_rounds = 2 (未触发)。

## VERDICT
- FINAL STATUS = IMPLEMENTED_TESTED（自报候选; 独立最终验收由 RM2-G3 auditor / RM2-FINAL 复验）
- 授权边界内实现完成; 若 auditor 确认上述证据与诚实 scope 披露, 卡可进入 VALIDATED->COMMITTED。
