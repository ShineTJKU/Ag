# RM2-06 final-report — CapabilityEpoch 生产化 + Settlement→Transition 引擎
> run-id: evidence/rm2/rm2-06/20260809-191144 | backend-dev | 2026-08-09T19:11 (+08)

## 起点声明
- 权威范围来源: tasks/active/RM2-06-CAPABILITY-SETTLEMENT.md (decision=RATIFIED, impl=NOT_STARTED) +
  docs/project-history/RM2-ADR-001 + RM2_D2 + RM2_MIGRATION_LINE_DECISION + RM2-ROADMAP。
- 治理授权: RM2_MIGRATION_LINE_DECISION A+ (commit 6d73386) 拍板 RM2-06 UNBLOCKED, 授权迁移号 85,
  canonical registry = main 1..59∪64..79∪83, RM2 reserved 80..82∪84..89; 提交时 85 未被占用。
- base 冻结在 RM2-04 accepted commit (a0a2bd5/6004002/2af04f3 + evidence 7bd6341)。
- 工作分支: main @ HEAD d9cea45 (含 RM2-04 committed + 最新 63..67 reconciliation governance doc)。
- 环境: aegisdrive-rm2-mysql (127.0.0.1:33308, aegisdrive_rm2_test), docker 栈 up 且健康。

## 交付物 (按任务卡四块)
1. migration up85 (RM2-ADR-001 DECISION-01 冻结模型落地) — done, real-DB verified
   - capability_epoch_records: UNIQUE(uq_cap_epoch_hist) + 不可变 UNIQUE(source_settlement_id,
     subject_id, domain, capability_type) (uq_cap_epoch_consume_once)
   - capability_heads: UNIQUE(uq_cap_head) (subject_id, domain, capability_type)
   - transition_requirements: UNIQUE(uq_transition_requirement_idem) (settlement_id,
     target_domain, transition_type) —— §48 Transition 幂等
   - 现网 domain_capability_epochs → records+heads 对齐/backfill (幂等 INSERT IGNORE, 历史行保留)
2. transitionexec 原子 CAS 引擎 (executor_cas.go ApplyCapabilityEpochCAS)
   BEGIN→SELECT heads FOR UPDATE→expected_epoch CAS(§92)→INSERT records(epoch+1)→UPDATE heads→COMMIT(§91)
   —— 重复 settlement = ALREADY_APPLIED (不得 epoch 18→19), stale expected = CONFLICT, crash 重放不二次推进(§93)
3. CapabilityPort.Resolve() 生产读
   - cloud-workers statefeedback.NewCapabilityReader (capabilityport.go): heads→records(status) 读侧
   - cloud-api authorityruntime.SQLCapabilityAdapter (capability_adapter.go): 实现 AuthorizeTyped Step6
     CAPABILITY 硬门禁所用的 CapabilityPort (runtime.go:104), 读 capability_heads 当前 epoch
4. Settlement 表对齐 + TransitionRequirement 幂等 (§46-48)
   - settlement/worker.go persistTransitionRequirement 额外写入 canonical transition_requirements
     (带 uq_transition_requirement_idem 幂等), 保留 legacy state_transition_requirement 向后兼容

## 验证 (全部正式命令 + real MySQL, 真实输出在 evidence)
| 证据文件 | 内容 | 结果 |
|---|---|---|
| build.txt | cloud-workers-go + cloud-api-go `go build ./...` | EXIT=0 x2 |
| tests-workers.txt | `go test -tags=integration ./internal/transitionexec/ ./internal/settlement/ ./internal/statefeedback/` | PASS exit=0 |
| tests-api-auth.txt | `-run TestSQLCapabilityAdapter ./internal/authorityruntime/` | 2/2 PASS |
| tests-migration.txt | `-run TestUp85RealDB ./internal/infrastructure/migrations/` | PASS (全链 up1..up85, 37.86s) |
| db.txt + db-counts.txt | capability_epoch_records/heads 真实快照 | 数据存在 (legacy 对齐 + CAS 写入) |
| idempotency.txt | ALREADY_APPLIED / CONFLICT 证据 | 见 doc |
| crash.txt | §93 replay-不改二次 | 见 doc |
| production-callers.md | CapabilityPort 生产调用点 + 诚实 scope | 见 doc |
| e2e.txt | tools/e2e_capability_feedback_test.py | PASS=10 FAIL=0 ALL PASS |

## 闭环比对（D2 §1 核心闭环, CAS 集成测试真实执行）
baseline open → Resolve=ACTIVE/NONE(Allow) → Settlement 驱动 SUSPEND_CAPABILITY CAS (epoch0→1)
→ Resolve=SUSPENDED(Deny) → duplicate ALREADY_APPLIED → 新 settlement epoch1→2 ACTIVE → Resolve=ACTIVE

## 诚实 scope 披露 (fail-closed, 禁止伪完成)
- 生产 HTTP/worker host 将 SQLCapabilityAdapter 绑定进 Ports{} 属 RM2-11 API-v2 接线
  (RM2-04 evidence 一致注明 production HTTP wiring lands in RM2-11); 本卡交付的是 migration +
  CAS 引擎 + CapabilityPort 生产读适配器 (real-DB proven), 不是未存在的 live HTTP 端点。
- OTA KeyGrant / DK lease / V2X 授权入口的生产接线属于 RM2-06C/D/E 卡 (kanban todo, 独立 tracking),
  不在本卡范围内声称完成。
- 迁移包整包跑时 up68..75/77 RealDB 测试失败 = 既有 harness 缺口 (up22 需 AEGIS_BOOTSTRAP_ADMIN_PASSWORD,
  旧测试未 setenv; up77 断言被 RM2-04 up83 的 CHECK 改名 chk_operations_status_16 影响的旧名)。
  两者均为 RM2-06 之前即存在, 与 up85 无关; up83/up85 均显式 setenv 且 PASS。

## 停止条件
max_remediation_rounds = 2 (未触发)。

## VERDICT
- FINAL STATUS = IMPLEMENTED_TESTED (自报候选; 独立最终验收由 RM2-FINAL auditor / RM2-G3 复验)
- 治理: RM2-06 卡可进入 VALIDATED→COMMITTED, 若 auditor 确认以上证据与诚实 scope 披露。
