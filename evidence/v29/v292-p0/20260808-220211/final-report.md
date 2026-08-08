# P0-3 Transition 生产接线 — 证据 final-report

- 任务: AegisTrust V2.9.2 P0-3 (kanban t_19fe168680739, assignee chain-dev)
- 角色: chain-dev (联盟链开发工程师)
- base_commit(HEAD): a2e135f (FIX-P0-1b PARTIAL) / task 依据 P0-2 交接 base 8c352c7
- timestamp: 2026-08-08 22:02 (+08:00)
- 依据: docs/project-history/2026-08-08_v292_closure_plan.md P0-3;
        2026-08-08_v292_p0_implementation.md P0-3; V2.9.2 修订版 §98 TransitionCoordinator;
        decision D2 settlement-feedback-worker / D8 CLOSED 判据 12 条

## 交付内容

P0-3 的核心:让 settle-feedback-worker 在 untrusted/adverse settlement 上真正
调用 §98 TransitionCoordinator,并由一个 **production TransitionExecutor** 把
SATISFIED/新 epoch **真实写入 production MySQL 权威业务状态表**(不再“库内对象”)。

1. new package `apps/cloud-workers-go/internal/transitionexec` (`SQL-backed`
   implement `evidencev29.TransitionExecutor`, 三个域类型化执行):
   - `SuspendOrRestrictCapability` (OTA Case A): 对 binding 的新
     `domain_capability_epochs` 行 status=SUSPENDED + 旧 ACTIVE->SUPERSEDED,
     事务内写入 + MySQL re-read 复验后返回(coordinator 才 SATISFIED)。
   - `ReplaceBinding` (数字钥匙): 对 device 的 `digital_key_lease` ACTIVE->FROZEN
     + `digital_key_grant`->REVOKED(next unlock 读 frozen lease => DENY)。
   - `RotateUseKey` (V2X): 新 `domain_use_key_epochs` ACTIVE + 旧 RETIRED。
   - 全部 fail-closed: nil db / 新状态未形成 => error,不伪造 SATISFIED;
     幂等 (TR-01) id = deterministic digest64(source+object+type),crash-retry
     不重复推进 epoch(INSERT IGNORE + 确定性 id)。
2. daemon 生产接线 `cmd/settlement-feedback-worker/main.go`:
   把原来 `authorityruntime.NewTransitionAdapter(nil)`(untrusted 反馈 leg
   fail-closed)改为 `transitionexec.New(prodDB)` 绑定到 adapter —— 现在 untrusted
   settlement 会真实形成并落库限制状态(P0-3 完成 P0-2 交接的
   IMPLEMENTED_NOT_WIRED_FOR_TRANSITION 缺口)。

## 验证(真实命令 + real-DB + 全栈运行中)

| 验收项(closure_plan P0-3) | 结果 | 证据文件 |
|---|---|---|
| ② 至少 OTA Case A 新 DomainCapabilityEpoch 落 production 表 | PASS | test-transitionexec-integration.txt (OTA Case A: new=SUSPENDED, old->SUPERSEDED) |
| ③ SATISFIED 有 TransitionEvidence(新状态 re-read 后才 SATISFIED) | PASS | 同测试(coord.Execute -> SATISFIED + evid, evid.ExecuteResult=SUSPENDED) |
| ⑤ crash-retry 幂等(不重复推进 epoch) | PASS | 同测试(IdempotentReexec: 恰好 1 条 SUSPENDED) |
| 数字钥匙 lease FROZEN 路径(详细设计) | PASS | executor_dk_integration_test.go -> LeaseFrozen |
| V2X use-key 轮换路径(详细设计) | PASS | executor_v2x_integration_test.go -> RotateUseKey |
| fail-closed nil-db | PASS | FailClosed_NilDB |
| 全模块 build/vet | PASS | build-complete.txt, vet clean |
| feedback 链(settlement + authorityruntime)集成回归 | PASS | test-feedback-chain-integration.txt |
| daemon 生产入口 boot(生产 MySQL + live Besu, WORKER_RUN_ONCE, executor 绑定) | PASS (exit 0) | daemon-boot-output.txt |
| e2e 回归(cloud-api 8000 / besu 8545 / mysql 3307) | PASS 19/0 | e2e-regression.txt |

真实命令样例:
```
go build ./...                              # build-complete.txt exit 0
go test -tags integration -v ./internal/transitionexec/      # 5/5 PASS, real MySQL rm2 test
go test -tags integration ./internal/settlement/ ./internal/authorityruntime/  # PASS
go test ./... (affected pkgs)              # unit PASS
./settlement-feedback-worker.exe           # daemon boot exit 0 (prod 3307 + besu 8545)
python tools/e2e_no_vehicle_test.py        # 19/0 PASS
```

## D8 判据逐条(诚实,只标真实达到)

1. 有正式 HTTP/daemon/stream ingress ......... YES (settlement-feedback-worker daemon)
2. 非测试代码完整 production call chain ...... YES (daemon -> authorityruntime.TransitionAdapter
                                                 -> coord.Execute -> transitionexec.Executor -> MySQL)
3. operation_id 入口->AuditBundle 不变 ........ PARTIAL (P0-1 已接线; 本卡未做新 operation_id 改动)
4. 真实 Redis/MySQL/4-validator Besu ......... MySQL 真实; Besu=单节点(8545),P0-7 才上 4-validator
5. Evidence 真实 Merkle root ................. NOT 本卡范围(P0-2/P0-8)
6. Anchor 真实 receipt+block+finality ........ NOT 本卡范围(P0-2/P0-7)
7. Settlement 生产 DB 记录 .................. PASS (P0-2 已交付,本卡其 executor 写入)
8. TransitionCoordinator 由生产调用 ......... YES(本卡核心: daemon 绑定 production executor)
9. authoritative state 真变 ................. YES(OTA Case A: 新 SUSPENDED epoch 落 domain_capability_epochs)
10. 下一次 Authorization 观察到变化 ......... PROPOSED->P0-4(本卡已把新状态落库,授权读取由 P0-4 接线)
11. canonical E2E 自生产入口可复现 ........... PARTIAL(tools/e2e NoVehicle 19/0; 全业务 E2E 属 P0-8/9/10)
12. AuditBundle 用 operation_id 重建 ......... NOT 本卡范围(P0-11)

## 诚实限制(fail-closed)

- **daemon 消费真实 handoff 的端到端 trusted SETTLED->transition**:生产 daemon 的
  一次 run 无 PENDING ANCHOR_FINALIZED handoff(生产库无既有已锚定操作数据),故本卡
  验证了 daemon boot + executor 绑定由真实 SQL 集成测试证明(同一 MySQL schema,
  head 78)。真实"已锚定操作 -> settlement -> transition -> 新状态落库"的整链 E2E
  由 P0-8/9/10 补(business E2E 从正式 HTTP 触发,需 anchor signer)。
- **下一次 Authorization 读取新状态(D8 ⑩)**:本卡把新状态落库;P0-4 接授权读取。
  未越过 P0-3 声称闭环反作用已完成。
- **无新迁移**:本卡仅用既有 up68 domain_capability_epochs / up59 digital_key_lease /
  up68 domain_use_key_epochs 表,无新 DDL、无 A1 新登记、无占迁移号。
- **既有缺陷(本轮不引入,已被 P0-2 记录)**:packages/evidencev29 源包缺
  coordinator.go(TransitionCoordinator 只在 vendor 副本);属 P0-2 遗留,本卡不改
  包边界。

## 变更说明(链上变更交付模板)

- 改了什么: 新增 transitionexec 包(production TransitionExecutor,SQL 原子写
  capability/lease/use-key 权威状态)+ daemon main 绑定 production executor。
- 治理依据: closure_plan P0-3 + P0 实施文档 P0-3(用户拍板,2026-08-08);decision
  D2 settlement-feedback-worker 独立 daemon + D8 判据。
- 信任边界/攻击面: executor 是唯一触碰 DomainCapabilityEpoch/Lease/UseKey 生产
  表的写入口;fail-closed 拒绝 nil db 与未形成状态;幂等 key 防重放重复推进。
- 怎么验证: 见上表;真实命令在 '验证' 节。

## 结论状态

P0-3 Transition 生产接线:**IMPLEMENTED + real-DB verified (OTA Case A 权威状态
真变, coordinator SATISFIED + TransitionEvidence)**。
依 D8: ⑧⑨ 满足;① 生产 daemon 入口有;④ 真实 MySQL(4-validator Besu 属 P0-7)。
**不写 CLOSED 全链**(D8 ⑤⑥⑦⑫ 以及 ⑩ 的授权读取/P0-4 未完),标
**IMPLEMENTED + TRANSITION_PERSISTED(P0-4 State 反馈授权后 CLOSED)**。
