# P0-4 State 反馈 Authorization — evidence final-report

- 任务: AegisTrust V2.9.2 P0-4 (kanban t_19fe16868073a, assignee chain-dev)
- 角色: chain-dev (联盟链开发工程师)
- base_commit(HEAD): b81fc32 (P0-3 Transition production executor wiring)
- timestamp: 2026-08-08 22:17 (+08:00)
- 依据: docs/project-history/2026-08-08_v292_closure_plan.md P0-4;
        2026-08-08_v292_p0_implementation.md P0-4(reverse influence);
        V2.9.2 修订版 §99 / §101.1 G6-FEEDBACK; decision D8 CLOSED 判据 12 条.

## 交付内容 (读侧: 新状态"被下一次 Authorization 读取")

P0-3 是唯一权威状态的写入口(transitionexec.Executor 落 SUSPENDED CapabilityEpoch /
FROZEN digital-key lease / RETIRED use-key epoch)。P0-4 是它的镜像——**下一次
Authorization 真正重读这些持久化状态并据此改变决策**(D8 ⑩ / §101.1 反向影响,
假闭环 vs 真闭环分界)。本卡交付:

1. `apps/cloud-workers-go/internal/statefeedback/reader.go` (新包, production read port):
   - `CapabilityAllowed(domain, subjectID)` — 读 domain_capability_epochs 最新状态;
     ACTIVE/无限制 => ALLOW, SUSPENDED/RESTRICTED/FROZEN/SUPERSEDED => DENY。
   - `LeaseAllowed(deviceBindingID)` — 读 digital_key_lease 最新状态;
     ACTIVE/RESERVED => ALLOW, FROZEN/REVOKED/EXPIRED/缺失 => DENY。
   - `ReputationAllowed(entityID, threshold)` — 读 v2x_reputation.score;
     >= 阈值 ALLOW, 低于阈值/缺失 => DENY。
   - 全部 fail-closed: nil DB / 查询错误 => DENY(不伪造 Allow);键派生与 P0-3
     executor.digest64("binding"/…, obj) 完全一致,读得到写(D8 ⑩ 非偶然)。
2. `apps/cloud-workers-go/internal/ota/e2e.go` — **生产接线**: production
   `E2EOrchestrator.authorize()`(permit 签发 call-site)在 IssuePermit 前新增
   capability 限制预检,读 statefeedback.Reader.CapabilityAllowed;
   若 SUSPENDED/RESTRICTED => 下一次 OTA Grant 被拒(fail-closed)。
3. `apps/cloud-workers-go/internal/authorityruntime/lease.go` — 实现 ports.go 中
   "reserved for the digital-key wiring" 的 `LeasePort.ValidateLease`(SQL-backed,
   statefeedback.Reader 驱动);FROZEN lease => 下一次 unlock DENY。
4. 测试(statefeedback + ota + authorityruntime,见"验证"节)。

## 验证 (真实命令 + real-DB 隔离 MySQL aegisdrive_rm2_test@33308 + 全栈运行中)

| 项 | 结果 | 证据 stdout |
|---|---|---|
| statefeedback 集成(5 用例,含 3 业务循环 + fail-closed) | PASS | test-statefeedback-integration.txt |
| OTA: ACTIVE => authorize ALLOW; 生产 executor 落 SUSPENDED => 下一 authorize DENY | PASS | test-ota-integration.txt (TestOTAStateFeedbackNextGrantDeny) |
| OTA e2e 回归(3 路径 NORMAL/ATTACK/FAILURE) 不回归 | PASS | 同上 (TestOTAE2E 4/4) |
| authorityruntime 单测(LeaseAdapter nil fail-closed) | PASS | test-authorityruntime-unit.txt |
| go build ./... + go vet(三包) | PASS | build.txt / vet.txt (空=无告警) |
| settlement-feedback-worker 生产 daemon boot(prod MySQL 3307 + live Besu 8545, RUN_ONCE) | PASS (exit 0) | daemon-boot.txt |
| e2e_no_vehicle_test.py 回归(cloud-api 8000 / besu / mysql) | PASS 19/0 | e2e-regression.txt |

## D8 CLOSED 判据逐条 (诚实,只标真实达到)

1. 正式 HTTP/daemon/stream ingress ....... OTA: production call-site(OTAE2E orchestrator
                                            authorize); 完整 HTTP DX user request 属 P0-9。
2. 非测试代码完整 call chain .............. OTA authorize -> statefeedback.Reader -> MySQL YES;
                                            DK LeaseAdapter -> Reader YES; V2X Reader YES。
3. operation_id 入口->AuditBundle 不变 ...... PARTIAL(P0-1 已接线; 本卡未新增)。
4. 真实 Redis/MySQL/4-validator Besu ....... real MySQL 隔离+prod; live Besu 单节点(P0-7 4-validator)。
5. Evidence 真实 Merkle root .............. NOT 本卡(P0-2/P0-8)。
6. Anchor 真实 receipt+block+finality ...... NOT 本卡(P0-2/P0-7)。
7. Settlement 生产 DB 记录 ................ P0-2 已交付(本卡读其产生的状态)。
8. TransitionCoordinator 生产调用 .......... P0-3 已交付。
9. authoritative state 真变 ............... P0-3 已交付(新 SUSPENDED/FROZEN/use-key)。
10. 下一 Authorization 观察到变化 .......... **本卡核心**: OTA=demonstrated(生产 call-site,
                                            ota/e2e.go authorize + real excutor + real DB);
                                            DK=FROZEN->unlock deny(demonstrated);
                                            V2X=reputation 低于阈值->reject(demonstrated)。
11. canonical E2E 自生产入口可复现 .......... PARTIAL(tools/e2e 19/0; 全业务 E2E 属 P0-8/9/10)。
12. AuditBundle 用 operation_id 重建 ........ NOT 本卡(P0-11)。

## 诚实限制 (fail-closed)

- **V2X 读未接到独立生产"下一候选评估"call-site**: 现有 v2x worker 的
  evaluateTrustInTx 已内在读 v2x_reputation 并算出 BANNED/ISOLATED->DENY;本卡把
  该反向影响形式化为可复用 Reader.ReputationAllowed 并用 real-DB 证明
  (恶意提交降分 -> 下一评估拒绝)。把 Reader 显式接到独立候选评估分支由 P0-10
  (V2X 真 E2E) 交付。故 V2X=D:state_read_proven + production loop inherent, 非
  本卡新接生产 call-site。
- **DK LeaseAdapter 未接具体 HTTP unlock handler**: 端口已实现 + real-DB 证明
  (FROZEN->unlock deny);把 ValidateLease 绑定进 cloud-api unlock HTTP 入口属
  P0-9(DK 真 E2E)。本卡不强改 cloud-api 其他角色边界。
- **不写 CLOSED**: 依 D8 ⑪⑫ 及 ⑤⑥ 未达,且 DK/V2X 生产 HTTP call-site 绑定
  未在本卡内完成 => 标 **IMPLEMENTED + STATE_READ_WIRED (OTA production
  call-site; DK/V2X read-proven)**;全链 CLOSED 待 P0-8/9/10/11 + FINAL 审计。

## 变更说明 (链上变更交付模板)

- 改了什么: 新增 statefeedback 包(production 权威状态读取端口,SQL-backed)+
  ota/e2e.go authorize() capability 预检 + authorityruntime/lease.go(LeasePort
  SQL 实现) + 3 测试文件。无新迁移(复用 up59/up68 domain_capability_epochs /
  digital_key_lease / v2x_reputation),无 A1 新登记,无占迁移号。
- 治理依据: closure_plan P0-4 + P0 实施文档 P0-4(用户拍板 2026-08-08) +
  D8 判据;本卡在授权任务 t_19fe16868073a 内(FINITE authorized P0-4)。
- 信任边界/攻击面: statefeedback 是唯一读权威业务状态的端口(与 P0-3 写端口
  对称);fail-closed nil-db/查询错误=>DENY 不伪造 Allow;键派生与写端一致防
  "读不到写" 假闭环。读只反映已结算限制态,不替代边缘认证(DEG-1 / 区块链定位为锚)。
- 怎么验证: 见上表;真实命令在 '验证' 节 + commands/ 目录。

## 结论状态

P0-4 读侧 State feedback: **IMPLEMENTED + real-DB verified (OTA 生产 call-site
反向影响真实闭环; DK LeaseAdapter 实现 + FROZEN->unlock deny; V2X reputation
读 + 拒证)**。依 D8: ⑩ 的核心(下一 Authorization 观察到变化)在 OTA 生产 call-site
demonstrated、DK/V2X read-proven;**不写 CLOSED 全链**(⑤⑥⑪⑫ 与 DK/V2X HTTP
call-site 绑定待 P0-8/9/10/11),标 **IMPLEMENTED + STATE_READ_WIRED(PARTIAL-for-CLOSED)**。
