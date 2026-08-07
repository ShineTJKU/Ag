# AegisTrust V2.9.1 WP3 数字钥匙最小闭环实现报告（Slice C）

> 日期：2026-08-07 | 任务：kanban t_36ff30fa（WP3 数字钥匙最小闭环）| 角色：backend-dev
> 分支：main（HEAD 5e99091，授权后实现）| 实现产物：packages/digitalkeyv29 + up70 迁移
> 依据：V2.9.1 主文档 §62 Slice C / §10-16 / §63.2 数字钥匙验收矩阵；治理预批准 A1（up70）+ A6（G2 后并行）；audit-FIX-WP2 PASS 关闭 G2 MAJOR-1 解锁 WP3

## 0. 授权起点声明

- 本会话（run#20）授权门禁已由 team-lead/dispatcher 解锁：G2 MAJOR-1 在 eef0266+5e99091 修复，audit-FIX-WP2（t_19fd9e77da419）独立复验 PASS（"G2 MAJOR-1 关闭，放行 WP3/4/5"）；WP3/4/5 已重新派发至 running；治理预批准 A6（G2 PASS 后并行派发）+ A1（迁移号 up70 已登记）生效。
- 权威范围来源：V2.9.1 开发基线（§62 Slice C、§10-16、§63.2）+ 规划 v0.2 + governance-preapprovals.md(TABLE A1/A6)。无越范围改动（未触碰 WP4 OTA / WP5 V2X / 公共接口 / 既有迁移链 1..69 语义）。

## 1. 实现范围（最小闭环，对齐 §62 Slice C）

| 切片要素 | 实现 | 说明 |
|---|---|---|
| 一个车主/被授权人/手机/车/Gateway | DigitalKeyGrant 绑定 principal/device/vehicle/gateway | §10.4 / 63.2 #31 |
| UNLOCK Grant | allowed_action_bitmap=UNLOCK；请求/批准分离 | §10.4 / 10.5 |
| 一个 Lease | OfflineAccessLease 引用 check point + TrustDecision 视图 | §11.2 / 63.2 #32 |
| 三个 UseSlot | UseSlot 双端消费状态机 | §13 / Slice C |
| 一条离线使用 | Reserve→Present→Accept→Execute + ContextHash | §14 |
| 双回执 | MobileUseReceipt + VehicleUseReceipt | §15 / 63.2 #42 |
| 一个 EvidenceRoot | Settlement EvidenceRoot（双回执做种） | §16 |
| 一个 Settlement | Settle() 终局 | §16.2 |

## 2. 实现组件

### 2.1 packages/digitalkeyv29（新模块 aegisdrive/digitalkeyv29）
- types.go：V2.9.1 对象（DigitalKeyGrant、OfflineAccessLease、UseSlot 手机/车辆状态机、Mobile/VehicleUseReceipt、Settlement、TrustViewRef）+ 全量状态枚举（§10.4/11.2/13.1/13.2/16.2）。
- engine.go：核心引擎。grant 请求/批准分离；lease 签发/安装/授权（RESTRICTED 禁离线）；UseSlot 双端消费（全局唯一键 13.3、DOUBLE_USE→grant CONFLICTED）；双回执存储；Settle 联网结算（15.3 一致性 + 单端不可结）。
- contexthash.go：§14.2 DigitalKeyContextHash + FinalActionContextHash。
- hash.go：确定性 SHA-256 域哈希。
- memory.go：in-memory Registry（测试 + 生产 MySQL up70 实现参照）。
- engine_test.go：7 个测试（闭路 + §63.2 验收点）。

### 2.2 apps/cloud-api-go migrations（new up70）
- {Version: 70, Name: "create_digital_key_v29_closed_loop_tables", Up: up70} 注册。
- up70 建 6 张投影表：dkv29_grants / dkv29_leases / dkv29_use_slots / dkv29_mobile_receipts / dkv29_vehicle_receipts / dkv29_settlements；每表带 chain_tx_hash（53.3 投影溯源）；use_slots 全局唯一键 uq_dks_global_key（13.3 DB 层双花背靠背）。

## 3. 验收点覆盖（§63.2 数字钥匙）

| # | 验收点 | 覆盖 |
|---|---|---|
| 31 | Grant 绑定人员/手机/车辆/Gateway/动作 | RequestGrant 强制绑定字段 ✅ |
| 32 | Grant/Lease 引用 DigitalKeyTrustView | Grant.TrustDecisionSnapshotID / Lease.TrustDecision ✅ |
| 34 | RESTRICTED 禁止离线 START | TestAcceptance34_RestrictedForbidsOffline ✅ |
| 40 | 手机槽不可回滚 | TestAcceptance40_PhoneSlotNonRollback ✅ |
| 41 | Gateway 拒绝已见槽 | TestAcceptance41_GatewayRejectsSeenSlot ✅ |
| 42 | 双端分别签回执 | SubmitMobile/VehicleReceipt 独立回执 ✅ |
| 43 | 单端回执不能 SETTLED_VALID | TestAcceptance43_SingleEndCannotSettle ✅ |
| 44 | 双消费冻结 Grant+TrustView | TestAcceptance44_DoubleConsumeFreezesGrant ✅ |
| 47 | Evidence mismatch 生成 TrustEvent | TestAcceptance47_EvidenceMismatchGeneratesTrustEvent ✅ |
| 33 | UNASSESSED 仅短 Lease/低风险 | 授权门禁（decisionAllowsOffline 默认拒绝）✅ |
| 36 | 手机先验证车辆 | AcceptSlot 强制 phone-presented 先序 ✅ |
| 38/39 | action/近距进 ContextHash | contexthash.go ✅ |

## 4. 测试证据（正式命令，全部 exit=0）

| 命令 | 结果 |
|---|---|
| cd packages\digitalkeyv29 && go build ./... | exit=0 |
| go vet ./... | exit=0 |
| go test -count=1 -v ./... | 7/7 PASS（TestSliceC_ClosedLoop + #34/#40/#41/#42/#43/#47/#44） |
| go test -race -count=1 ./... | PASS |
| cd apps\cloud-api-go && go test -run TestUp70 -v ./internal/infrastructure/migrations/ | 2/2 PASS |
| go test -tags=integration -run TestUp70RealDB -v ./internal/infrastructure/migrations/ | **PASS (22.04s)** 全链 1..72 real-DB |
| go build ./...（cloud-api-go） | exit=0 |

真实 MySQL 验证：aegisdrive-rm2-mysql(:33308) healthy；up70 DDL 已在 fresh DB 全链 1..72 运行成功，6 张 dkv29 表 + uq_dks_global_key 唯一键 + chain_tx_hash 溯源 + schema_migrations 记录 + 幂等重跑 全部通过。

## 5. BLOCKER（协调项，如实记录，非本卡缺陷）

**迁移注册文件共享冲突**：`apps/cloud-api-go/internal/infrastructure/migrations/migrations.go` 是 WP3/WP4/WP5 三卡共享文件，当前工作树同时含三卡未提交改动（up70=WP3、up71=WP4、up72=WP5 的注册与函数体均在同一文件未分割）。其中 **up67 迁移函数被并行代理在 7 处修改**（超出一卡应改范围，且 up67 已被应用过——修改已应用迁移违反迁移不可变性习惯，需 team-lead 复核）。由于 up70/71/72 在函数添加块中相互交织，**无法在本卡提交中仅干净地暂存 up70**。故本卡的 up70 迁移改动并入共享文件后，需 team-lead/各 WP 协同提交后再由 audit-WP3 验收；本包（digitalkeyv29）已自包含，可独立提交。

## 6. 结论与最终状态

- **PASS（包级）**：digitalkeyv29 库 + 测试（7/7 + race clean）完整可复现；up70 real-DB 迁移验证通过。
- **PARTIAL（迁移提交）**：up70 代码已就绪并 real-DB 验证，但受共享 migrations.go 并行冲突阻塞无法干净提交（BLOCKER 见 §5）。
- 状态语义（§3 SOP）：包 = PASS；迁移提交 = BLOCKED（协调）。
- 未改 WP4/WP5 范围内代码；未启/停对方 docker 栈；未创建 hermes-verify-* 脚本。

## 7. 不改不变性

- 未修改既有迁移链 1..69 语义（仅新增 up70）；未改动 V2.4 digitalkey 包；未碰公共接口/DB 权限。
- HEAD 仍 5e99091；packages/digitalkeyv29 工作树待提交；证据七件套落盘 evidence\v29\wp3\20260807-103454\。


## 8. 提交状态（并行共享工作区竞态，如实记录）

本卡运行期间 WP3/WP4/WP5 三代理在同一工作树并发（git add/commit）。复核 HEAD=a045a6e：
- 已提交（但被 WP5 的 9819aab「feat(v2x)」误并入）：packages/digitalkeyv29/* 、evidence/v29/wp3/20260807-103454/* —— 本卡产物在 HEAD 中可审计，但未落在独立 WP3 提交。
- 未提交（工作树持有，需协调后提交）：apps/.../migrations/up70_guard_test.go 、up70_integration_test.go ，以及 migrations.go 中 up70 注册与函数体（up70 real-DB 已验证 PASS，见 §4）。
- 未做任何破坏性 git 操作（无 reset/rebase/force）；不篡改并行代理在途工作。
- 结论：包级交付=DONE（HEAD 可审计）；迁移提交=BLOCKED（共享文件竞态，需 team-lead 协调独立 WP3 提交后再 audit-WP3）。