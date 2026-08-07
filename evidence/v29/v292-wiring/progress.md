# WP-WIRING AuthorityRuntime 生产接线 — 完成记录
任务卡: t_19fdca148d223 (backend-dev, status=running, workspace=AegisDrive)
HEAD: 9369636 (main) → 提交本次实现
依据: V2.9.2 spec §96.1/§100.1/§101.1 G3-WIRING + 规范#11 + 2026-08-07_v292_workbreakdown_plan.md

## 交付（G3-WIRING gate 全通过）

### 1. 每个 P0 规范包有生产调用点 ✓
新建 apps/cloud-workers-go/internal/authorityruntime/ 包：
- ports.go       — 6 个 Port 接口 (Identity/Trust/Lease/Upgrade/V2X/Evidence)
- ota.go         — UpgradePort adapter → otaupgrade.VerifyAcceptPreconditions(§20.2 O13)
                                  + VerifyPreFirstIrreversibleStep(§20.3 O24) (fail-closed)
- v2x.go         — V2XPort adapter 承载 canonical 评分→status→decision 语义
- trust.go       — TrustPort adapter 承载 canonical reputation band 语义
otaupgrade 获得生产调用点（adapter + OTA worker wiring）。

### 2. 关键 worker 不再复制评估语义 (rg 复核) ✓
- v2x/worker.go   computeScoreDelta/ServiceStatusForScore/LevelForScore/decisionForStatus/clampScore
                  → 全部委托 v2xAuthority.*（AuthorityRuntime V2XAdapter），inline band 仅存注释
- digitalkey/worker.go reputationLevel → 委托 dkAuthority.Evaluate(score)（TrustAdapter）

### 3. shadow compare 迁移证据 ✓
- v2x golden 测试 TestGoldenScoreDeltas 仍 PASS（DEG-1 迁移后行为不变）
- digitalkey TestReputationLevel 仍 PASS
- authorityruntime TestV2XAdapter_*/TestTrustAdapter_* canonical 断言 = 同一 band
- OTA worker TestWorker_RecheckOnAccept_* 证明 §20.2 接线 + fail-closed

## 模块变更
- apps/cloud-workers-go/go.mod/go.sum/vendor: 新增 require/replace aegisdrive/otaupgrade
  (+ 传递 trust/canonical)；go mod vendor 同步
- go build ./... = 0；go vet ./... = 0；go test ./... = 全 OK

## 状态语义
- AuthorityRuntime 生产接线: PRODUCTION-WIRED (cloud-workers 调用图谱闭合 otaupgrade)
- OTA §20 gate: PRODUCTION-WIRED 于 RecheckOnAccept（permit 重读数据在 cloud-api 授权阶段持有；
  worker 安装结果消息无 permit 上下文 → fail-closed，不伪造 ALLOW）
- 数字钥匙/V2X 评估去复刻: PRODUCTION-WIRED（worker 委托 AuthorityRuntime）

## 未覆盖（诚实记录，移交下一 WP）
- cloud-api 授权阶段的 §20 门禁真实数据接线（permit/binding/identity 重读）属 WP-OTA-E2E 范围
- TransitionCoordinator / 结算闭环 / V2X 模拟生产接线 = 后续 WP