# WP-WIRING — AuthorityRuntime 生产接线 final-report

任务卡 : t_19fdca148d223 (backend-dev)
角色   : backend-dev (实现)
依据   : V2.9.2 spec §96.1/§100.1/§101.1 G3-WIRING + 规范 #11 + 2026-08-07_v292_workbreakdown_plan.md
状态   : PRODUCTION-WIRED（G3-WIRING gate 三项全 PASS）

## 1. 做了什么 (文件级)
1) 新建 apps/cloud-workers-go/internal/authorityruntime/ 包：
   - ports.go : 6 个 Port 接口（Identity/Trust/Lease/Upgrade/V2X/Evidence）——权威边界声明
   - ota.go   : UpgradePort adapter → packages/otaupgrade.VerifyAcceptPreconditions(§20.2 O13)
                + VerifyPreFirstIrreversibleStep(§20.3 O24)，fail-closed（nil/noclk → error，绝不伪 ALLOW）
   - v2x.go   : V2XPort adapter 承载 canonical 评分→status→decision 语义
   - trust.go : TrustPort adapter 承载 canonical 信誉 band 语义
2) 关键 worker 去复刻（DEG-1 消除）：
   - v2x/worker.go      computeScoreDelta / ServiceStatusForScore / LevelForScore /
                        decisionForStatus / clampScore → 全部委托 v2xAuthority.*
   - digitalkey/worker.go reputationLevel → 委托 dkAuthority.Evaluate(score)
3) OTA 生产接线（§100.1 优先）：ota/worker.go 持有 UpgradePort（默认 otaupgrade-backed），
   新增 WithUpgradeAuthority + RecheckOnAccept(§20.2) 生产调用点。

## 2. 为什么 (设计依据)
- V2.9.2 规范 #11：生产代码必须经 Port/Adapter 调规范库，禁止复制决策语义。
- §96.1 真值所有权：MySQL 仅是投影；决策语义归规范库/权威层。
- §100.1：OTA 第一优先级；§20.2/§20.3 门禁是首批闭合的 OTA 生产闭环。
- G3-WIRING gate：每个 P0 规范包有生产调用点；关键 worker 不再复制评估语义；shadow compare 迁移。

## 3. 怎么验证 (正式命令 + 摘要)
- go build ./...           exit 0
- go vet ./...             exit 0
- go test ./...            ALL OK exit 0（含 authorityruntime 包）
- internal/authorityruntime/ -count=1 -v  11/11 PASS
- v2x golden（TestGoldenScoreDeltas）仍 PASS —— shadow compare 关键证据
- digitalkey TestReputationLevel 仍 PASS —— 去复刻后行为不变
- ota TestWorker_RecheckOnAccept_*  3/3 PASS —— §20.2 wiring + fail-closed
- gofmt -l <changed> != 空？  空（干净）

完整 stdout/日志见本目录 stdout/ 与 commands/commands.txt。

## 4. G3-WIRING gate 验收
- [x] P0 规范包生产调用点   : otaupgrade 经 authorityruntime UpgradeAdapter + OTA RecheckOnAccept；
                             v2x/trust canonical adapter 成为 worker 委托目标
- [x] worker 不再复制评估语义 : v2x worker 5 个评估函数 + digitalkey reputationLevel 全委托；
                             rg 复核 inline band 仅存注释，活动代码仅 v2xAuthority./dkAuthority. 调用
- [x] shadow compare 迁移    : golden 测试仍绿（worker 行为 == 规范输出）

## 5. 状态语义
- AuthorityRuntime 接线         : PRODUCTION-WIRED
- OTA §20 gate 接线             : PRODUCTION-WIRED（RecheckOnAccept；permit/binding/identity 重读数据
                                   在 cloud-api 授权阶段持有 → 该数据源接线归 WP-OTA-E2E）
- 数字钥匙/V2X 评估去复刻       : PRODUCTION-WIRED

## 6. 诚实未覆盖 / 移交
- cloud-api 授权阶段 §20 门禁真实数据接线（permit/identity 重读）→ WP-OTA-E2E
- TransitionCoordinator（§98）/ 结算反馈（G6）
- V2X 模拟生产接线（P1-2）
- 本 WP 未触 real-DB / real-chain（纯 Go 接线 + unit test；不回滚、不新增 DB 迁移）

## 7. 合规
- 无 hermes-verify-* 临时脚本
- 未重写既有数据面（AES-GCM/ECDH 保留在外层不触）
- 无新增数据库迁移（模块内取值，不占 up60-62 预留位）