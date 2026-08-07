# WP2 公共信誉合法性最小闭环 — 最终报告（AegisTrust V2.9.1 62 Slice B / 9）

> 角色：chain-dev（联盟链开发工程师）| 模式：实现
> 任务：t_0bf63c12（WP2，run #9）| 分支：main
> 上游：G1 Gate t_94aee28a（GAP-3/GAP-4 已关闭，team-lead 显式放行 WP2）
> 依据：SOP aegistrust-v29-remodel；权威文档 V2.9.1 62 Slice B + 9.4-9.15 + 69.2 + 63.1
> 治理：迁移号预批准 A1（up69=信誉治理，evidence/v29/governance-preapprovals.md 已登记）

---

## 0. 核对起点声明（范围 + 授权）

- **授权链（本轮已放行）**：
  - G1 Gate（t_94aee28a）先前 NOT_VERIFIED（GAP-3/GAP-4 MAJOR），run#8 判定 BLOCKED。
  - team-lead 处置记录（2026-08-07 09:2x，gate-approval.md 末节）：GAP-4 关闭（governance-preapprovals.md
    已移到 evidence/v29/，登记 A1 up68/up69 + A3 KERI）；GAP-3 登记（WP5 卡 comment 登记 chain→MySQL consumer 义务）；
    **裁决：G1 解锁条件满足，WP2 放行（unblock → dispatcher 重派 chain-dev）**。本卡已被 unblock，run#9 开始。
  - 任务卡 body 含开发授权字样（"实现 Slice B… 合约/迁移按预批准 A1（up69 优先）；docker 实跑自测"）。
- **权威范围来源**：V2.9.1 主文档（264,599B，9,991 行）62 Slice B 验收点 + 9.4/9.5/9.7/9.8/9.10/9.15 数据模型
  + 69.2 确定性更新 + 63.1 验收矩阵第 1-5/7-13/17-19/22/28/30 项。全部为规范原文。
- **前置证据已读**：evidence/v29/wp1/20260807-024211/（WP1 Slice A 实现模式：packages/identityfoundation +
  up68 迁移 + 单元/集成测试）；证据路径按 SOP v7 七件套。

## 1. 交付内容

### 1.1 新 Go 包 packages/legitimacy（纯确定性状态机库，无 DB/链耦合）
按 62 Slice B 补齐 V2.9.1 公共信誉/合法性对象：

| 62 Slice B 对象 | 9 规范 | 文件 | 关键不变量 |
|---|---|---|---|
| Organization/Principal/DeviceBinding/Vehicle/Gateway | 9.3-9.4 trust_subject | types.go | 场景身份载体，不含链密钥；敏感材料只存 hash（63.1 #20） |
| LegitimacyProfile | 9.4 | profile.go | REVOKED/SUSPENDED/CLOSED 为吸收态，HardDenied 不可被信誉翻转（TG-01 / #2）；EligibleForOperation 覆盖 9.12 门槛 |
| UnifiedTrustProfile | 9.5 | profile.go | 8 维独立 integrity，非单一总分（#5/#13）；confidence/tier；UNASSESSED 初始（#3/#17） |
| DomainTrustView | 9.6 | profile.go | 由统一 Profile 派生（非独立分数）的域视图 |
| TrustEvent（Settlement 正常 + CRITICAL Binding Conflict） | 9.7 | event.go | PROVISIONAL 仅临时收紧；FINALIZED 才形成新版本（#7/#8）；反转追加 REVERSED 不删历史（#9/TG-05）；TG-04 溯源 |
| TrustDecisionSnapshot | 9.8 | snapshot.go | 绑定 profile/legitimacy/restriction/risk（#10/#11）；确定性 snapshot_hash + Verify（TG-07/#12）；fail-closed（#30） |
| TrustRestrictionSet | 9.10 | restriction.go | 真实改变授权（#22）；bitmap/额度/回滚%/生效要求 |
| TrustRecoveryCase（Probation→RESTORED 终局） | 9.15 | recovery.go | 补救证据+缓刑才到 RESTORED（#18/TG-11）；禁单管理员直接恢复 |
| 确定性 Trust 更新 | 69.2 | evaluate.go | Profile(n+1)=Evaluate(FINALIZED events 按 effective_block,tx_idx,log_idx,event_id 排序)；整数尺度、去重（69.4）、append-only（#28）；禁止浮点决定信誉终态 |

### 1.2 迁移 up69（apps/cloud-api-go，迁移链 …∪68∪69；60-63 保持预留）
- 注册 `{Version: 69, Name: "create_legitimacy_governance_tables", Up: up69}`（治理预批准 A1：up69=信誉治理）。
- up69 DDL 建 7 张投影表，每张带 chain_tx_hash 链事件来源列（53.3 + Slice B "MySQL 状态来自链事件"）：
  legitimacy_chain_events / legitimacy_subjects / legitimacy_profiles / unified_trust_profiles /
  trust_decision_snapshots / trust_restriction_sets / trust_recovery_cases。
- unified_trust_profiles 声明 8 维 integrity + confidence/tier 默认 UNASSESSED（CURRENT=0，无可伪造积分，63.1 #3/#17）。
- trust_decision_snapshots 唯一键 uq_tds_snapshot_hash（#10/#11 可复现）；trust_recovery_cases 必含
  remediation_evidence_root（#18）。
- 测试：TestUp69Registered（+ 预留槽守卫）+ TestUp69CreatesLegitimacyGovernanceTables（静态 DDL 断言）；
  TestUp69RealDB（真实 MySQL 全链 up1→up69 + 表/列/默认/幂等断言）。

## 2. 验证结果（正式命令，全部 exit=0）

见 stdout/：
- packages/legitimacy `go test -v ./...`：**16/16 PASS**（15 单元 + TestSliceB_EndToEndScenario 端到端场景，
  证明 Profile 只由 FINALIZED 更新 / 负面立即收紧 / 高信誉不能覆盖 REVOKED / 恢复终局 RESTORED）；`go build`、`go vet` exit=0。
- apps/cloud-api-go migrations `go test -run TestUp69 -v`：**2/2 PASS**；全包测试 + build/vet exit=0。
- 真实 DB `go test -tags=integration -run TestUp69RealDB -v`：**PASS（20.15s）**，全链 up1→up69 应用到隔离
  MySQL 容器 aegisdrive-rm2-mysql(:33308)，7 表 + chain_tx_hash + UNASSESSED 默认 + schema_migrations v69 + 幂等重跑。
- docker 实跑自测：docker-realtime-verify.txt（up69 tables present=True、chain_tx_hash 各表 present=True、
  schema_migrations version=69 recorded=(69,)）。

env 注：AEGIS_BOOTSTRAP_ADMIN_PASSWORD 需先设（up22 种子管理员前置），测试用 `bootstrap_admin_test_pw_2026`；
AEGIS_TEST_MYSQL_DSN 默认指向 RM2 隔离测试库（凭据 FIXED TEST-ONLY，非生产）。

## 3. 与 62 Slice B 验收点映射（任务卡 body）

1. **Slice B 场景对象齐备** → types.go/profile.go/event.go/snapshot.go/restriction.go/recovery.go 全对象定义，
   TestSliceB_EndToEndScenario 创建全部 10 类对象。
2. **确定性 Trust 更新（69.2）：Profile 只由 FINALIZED 事件更新** → evaluate.go 仅收 FINALIZED；PROVISIONAL
   不 bump 版本不增计数；TestSliceB_ProfileOnlyUpdatedByFinalizedEvents + TestAcceptance8（PROVISIONAL 仅临时）+ #28 append-only。
3. **负面事件立即收紧** → 任一 CRITICAL 终局负面事件将 tier 降为 HIGH_RISK/FROZEN；TestSliceB_NegativeEventTightensImmediately。
4. **证明：高信誉不能覆盖 REVOKED** → LegitimacyProfile.HardDenied 吸收态 + Snapshot 决策层先判 legitimacy；
   TestSliceB_HighReputationCannotOverrideRevoked + TestAcceptance30（fail-closed）。
5. **恢复流程终局 RESTORED** → TrustRecoveryCase.Next 状态机（补救证据+缓刑）；TestRecovery_* 及场景测试。

## 4. 治理依据 / 差异记录（fail-closed）

- **治理依据（A1 up69）**：evidence/v29/governance-preapprovals.md 由 team-lead 补建并登记（"up69（信誉治理）"），
  本卡按其取用 up69，未占用预留槽 60-63（测试守卫验证）。
- **GAP-3 承接**：本 WP 的 MySQL 投影层按 53.3 契约实现（LegitimacyStore.Apply(LegitChainEvent) + up69 投影表），
  Slice A 遗留的"真实运行 chain→MySQL consumer"由 WP5 显式义务承接（G1 处置已登记），本 WP 未扩展业务服务，避免范围蔓延。
- **真实容器**：本轮仅用隔离 MySQL 容器 aegisdrive-rm2-mysql(:33308)，未触碰 Besu 链/边界其他容器。
  Besu 链上锚定为后续"验证/审计锚"环节，本 WP 库为链无关确定性层（符合"链是锚，判断在端"）。
- **无浮点**：Evaluate 全部整数运算，无 float 参与信誉终态（69.2 红线）。

## 5. 结论

**PASS**：WP2 按 62 Slice B + 9 + 69.2 交付，4 个任务卡验收点全部有正式测试覆盖；
up69 迁移真实 DB 跑通，evidence 七件套齐全。

## 6. 交付物清单
- 代码：packages/legitimacy/*（types/profile/event/snapshot/restriction/recovery/evaluate/store + go.mod + 测试）
- 迁移：apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（up69）、
  migrations_identity_test.go（up69 静态测试）、up69_integration_test.go（真实 DB 测试）
- 证据：本目录七件套（environment/source/manifest/checksums/commands/stdout/stderr/final-report/artifacts）