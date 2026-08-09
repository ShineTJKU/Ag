# AegisDrive ISE-R audit-FIX-WP3 复验审计报告（方案 B 独立复核）
> 日期：2026-08-07 | 任务：kanban t_232f34ea2b104（audit-FIX-WP3 复验）| 角色：auditor | 分支：main | HEAD：0dae933 | 模式：只读
> 核对对象：FIX-WP3-01 产物 evidence\v29\fix-wp3-01\20260807-115848\ 七件套 + 整改提交 8224e34/df8db56/7a4803e/2c02a20/0dae933
> 依据：audit-report-wp3.md（audit-WP3 GAP-1..6 原文）、FIX-WP3-01 final-report.md + manifest、SOP aegistrust-v29-remodel §3/§6/§7/§8、质量门禁方案 B
> 权威范围来源：任务卡 body（逐项核对 GAP-1..6）+ 原始审计 GAP 定义

---

## 0. 核对起点声明

- 已读最新 audit-report-wp3.md（f6cd177，20260807-11:42）与 FIX-WP3-01 evidence 七件套（20260807-115848），据此为唯一范围来源。
- 授权状态：本卡仅只读审计 + 独立重跑正式测试 + 连接既有隔离 MySQL 实跑核对；未做任何实现性编码、无 git 写操作、不 clean/checkout、不启停容器、未创建 hermes-verify-* 脚本；不改证据内容（checksums 独立重算比对除外）。
- 审计方法：提交链核对 + 源码逐行核对（engine.go/guards.go/types.go/up73）+ 测试体比对 + 正式命令独立重跑（go build/vet/test -count=1/race/TestUp73/TestUp73RealDB）+ checksums 独立重算 + 工作树/残留核对。

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支 main；HEAD = 0dae93342f1c176291c723c0c84a7e07b16bea31。
- FIX-WP3-01 提交链线性且完整（8224e34~1..HEAD 全 5 提交）：
  - 8224e34 feat(digitalkeyv29) GAP-1..3 守卫（engine.go +41 / guards.go +67 / guards_test.go +294 / types.go +8 / engine_test.go +10）
  - df8db56 feat(migrations) up73 CHECK + guard/test（migrations.go +42 / up73_guard_test.go +54 / up73_integration_test.go +113）
  - 7a4803e docs(governance) A1 登记 up73（governance-preapprovals.md 新增 +28）
  - 2c02a20 docs(evidence) WP3 checksums 小写重算（+5/-5）
  - 0dae933（HEAD）docs(evidence) FIX-WP3-01 七件套证据集（16 文件新增）
- 工作区核对：packages/digitalkeyv29、apps/cloud-api-go/internal/infrastructure/migrations、
  evidence/v29/fix-wp3-01、evidence/v29/wp3/20260807-103454 全部与 HEAD 一致（git status 均空）。
  全仓工作树另有大量无关未提交改动（TASK-002 仓库卫生遗留，非本次范围）。

## 2. 证据文档清单（FIX-WP3-01 七件套 20260807-115848）

| 文件 | 角色 | 独立核对状态 |
|---|---|---|
| final-report.md | 结论声明 | 有效；§2 逐 GAP 声明与源码/测试吻合；见 §6 GAP-F1（计数描述） |
| artifacts/final-report.md | 结论声明副本 | 与根 final-report.md 内容一致（checksum 相同） |
| manifest.json | hash/结构清单 | commits 与真实提交一致；见 §6 GAP-F2 |
| environment.json | 运行环境 | 有效（go1.24.13/隔离 MySQL/head 演进 4 述一致） |
| source.json | 授权来源 | 有效（任务卡+audit-report-wp3+A1+SOP） |
| commands/test-commands.txt | 正式命令 | 与独立复跑命令一致 |
| checksums.sha256 | hash 清单 | 独立重算 15 条全部匹配（见 §4.3） |
| stdout/* , stderr/* | 测试输出 | 真实非伪造（见 §4，与独立复跑交叉印证） |

## 3. 逐项核对（GAP-1..6 对应真实关闭，源码:行号）

### 3.1 GAP-1（MAJOR）Lease 过期无强制 → 已关闭
- guards.go `leaseExpired`（L18-30）：ValidUntil<=now / SlotEnd<=now 判过期（fail-closed<=边界）。
- 接线：engine.go InstallLease(L206-209)、AuthorizeLeaseFinal(L237-240)、ReserveSlot(L263-266) 均调 e.leaseExpired(l) 拒绝。
- 时钟注入：NewEngine(reg,now) nil→time.Now（engine.go L52-56）；测试 newClosedLoopReg 用 fixedClock()（engine_test.go）。
- 测试：TestGap1_ReserveSlot/AuthorizeLeaseFinal/InstallLeaseRejectsExpiredLease 3 项真实断言拒绝路径。
- 独立复跑：3 项 PASS。判定：关闭。

### 3.2 GAP-2（MAJOR）旧 epoch 拒绝缺失 → 已关闭
- guards.go `slotStaleEpoch`（L35-42）：SlotEpoch<lease.SlotEpoch 或 CapabilityEpoch<grant.GrantEpoch → stale。
- 接线：engine.go ReserveSlot(L266-272) 拒绝 stale 槽；Settle(L519-528) 对 stale/REVOKED/EXPIRED 产出 SettlementStaleCheckpoint（终态首次真实产出）。
- 测试：TestGap2_ReserveSlotRejectsStaleSlotEpoch / StaleCapabilityEpoch / SettleStaleCheckpointWhenLeaseRevoked / FromStaleSlot 4 项。
- 独立复跑：4 项 PASS。判定：关闭。

### 3.3 GAP-3（MAJOR）重复 nonce 拒绝缺失 → 已关闭
- guards.go nonceAlreadySeen(L46-49)+appendSeen(L55-61)；types.go UseSlot 增 PhoneNoncesSeen/VehicleNoncesSeen。
- 接线：engine.go PresentSlot(L345-350)/AcceptSlot(L381-386) 重复 nonce 即拒。
- 测试：TestGap3_PresentSlotRejectsDuplicatePhoneNonce / AcceptSlotRejectsDuplicateVehicleNonce 2 项。
- 独立复跑：2 项 PASS。判定：关闭。

### 3.4 GAP-4（MAJOR）DB 防回滚无状态机约束 → 已关闭
- up73（migrations.go L3849-3890）：information_schema 守卫幂等；对 dkv29_use_slots 的 phone_state/vehicle_state
  加 CHECK 枚举 chk_dks_phone_state（FREE,RESERVED,PRESENTED,USED,ABORTED_BURNED）/ chk_dks_vehicle_state（UNSEEN,ACCEPTED,EXECUTED,REJECTED,EXECUTION_FAILED）。
- 注册：registry L92 `{Version:73,...}`，A1 预批准登记（governance-preapprovals.md L25-28）。
- 权限链：独立读取 A1 登记，up68-up72 原分配不变，up73 语义由"证据/锚定/结算"重登记为状态 CHECK，顺延 up74+。
- 独立复跑：TestUp73RealDB PASS（22.52s）fresh 全链 up1..73，信息表约束存在、合法 USED 插入成功、
  非法 NOT_A_STATE 被 MySQL CHECK 拒绝、幂等重跑 schema_migrations version=73 仍=1。
- 判定：关闭（DB 层兜底真实生效，integration 测试非空壳）。

### 3.5 GAP-5（MAJOR）七件套 checksum HEAD 断裂 → 已关闭
- 独立重算 evidence/v29/wp3/20260807-103454/ 全部 18 文件 checksum（Get-FileHash 小写）与 committed checksums.sha256 完全一致。
- final-report.md=48a6937b...（HEAD 实际），artifacts/final-report.md=57b10948...（原始版），两文件不再同 hash，正确反映 §8 追加。
- 判定：关闭。

### 3.6 GAP-6（MINOR）evidence 工作树脏 → 已关闭
- evidence/v29/wp3/20260807-103454 无 .bak 残留；git status 空（checksums.sha256 已小写提交）。
- 判定：关闭。

## 4. 正式测试独立复跑（全部真实，非凭 FIX 自述）

| 命令（本审计独立执行，HEAD 0dae933） | 结果 |
|---|---|
| packages/digitalkeyv29 go build ./... | EXIT=0 |
| go vet ./... | EXIT=0 |
| go test -count=1 -v ./... | 16 PASS，0.935s（7 既有 + 9 新增守卫测试），非 cached |
| go test -race -count=1 ./... | PASS，2.037s |
| apps/.../migrations go build / vet | EXIT=0 |
| go test -run TestUp73 -v | 2 PASS（Registered + AddsDkv29StateCheckConstraints） |
| TestUp73RealDB（real MySQL :33308） | PASS 22.52s，fresh 全链 up1..73，CHECK 生效 + 幂等 |

- 既有 7 项（TestSliceC_ClosedLoop / #34 / #40 / #41 / #43 / #47 / #44）全部 PASS，无回归。
- 上述与 fix-wp3-01 evidence stdout（dkv29_tests.txt 16 PASS / race / guards / realdb）交叉印证一致。

## 5. 无注水判定

- 所有 PASS 均在本审计当前 HEAD 0dae933 独立复跑复现，非缓存。
- 测试名 ↔ 函数体 ↔ evidence stdout 三方对应；guard/integration 测试均为真实断言（拒绝路径/DB CHECK via 独立连接池），非占位非 mock。
- checksums.sha256 独立重算 15 条（FIX）/18 条（WP3）全部匹配，无虚构 hash。
- 未发现以文件存在冒充功能、跳过失败标绿。

## 6. 缺口列表（本复验发现，方案 B 严重度）

- **GAP-F1 (MINOR)**：final-report.md 与 manifest.json 叙述写"15 PASS（7 既有 + 8 新增）"，
  实际独立复跑为 **16 PASS（7 + 9）**（GAP-1=3、GAP-2=4、GAP-3=2 共 9 项新增守卫测试）。
  现象：证据 stdout/dkv29_tests.txt 本身正确记录 16 PASS；仅 narrative 描述低报 1。
  影响：叙述与实际测试计数不一致，属记录卫生，不改变结论（实际>声称，方向有利）。
  消除：后续更新 final-report/manifest 计数为 16（或"7+9"）。
- **GAP-F2 (INFO)**：manifest.json "commits" 仅列 4 个（8224e34..2c02a20），FIX 七件套证据集所在的
  HEAD 提交 0dae933 未列入。现象：evidence 落盘提交与 manifest 自述提交数不一致；已用 git 独立证实 0dae933 存在。
  消除：manifest "commits" 可补记 0dae933（证据落盘）。
- **GAP-F3 (INFO)**：A1 预批准 prose 写"迁移链 1..59 ∪ 63..67"，而实际 registry 跳 59→64（60-63 全部未占），
  up73 guard 测试也强制 60-63 未占。现象：A1 行文 63 在列但实际未用；本 FIX 用 up73 合规（A1 up68-74 范围）。
  消除：后续治理文档将 A1 行文校准为"1..59 ∪ 64..67"以与 registry 一致（非本 FIX 引入，不 block）。

## 7. 结论

**PASS**

audit-WP3 的 5 个 MAJOR（GAP-1 Lease 过期 / GAP-2 旧 epoch / GAP-3 重复 nonce / GAP-4 DB 防回滚状态机约束 /
GAP-5 七件套 checksum）+ GAP-6（MINOR evidence 工作树脏）已真实关闭，且无回归（既有 7 项全绿）。

判定依据（均为本审计独立执行）：
- 源码逐行核对（guards.go/engine.go/types.go/up73）+ 测试体比对：GAP-1..4 实现真实、故障关闭、接线到正确调用点。
- 正式命令独立复跑：digitalkeyv29 build/vet/16-PASS/race 全绿；up73 guard 2/2；TestUp73RealDB（real MySQL）PASS
  确认 DB CHECK 兜底真实生效。
- checksums 独立重算：FIX 15 条 + WP3 18 条全部匹配 committed；工作树证据目录清洁、无 .bak。
- 提交链线性完整 5 commit，全部 scoped；改动路径工作树干净。

结论：**audit-WP3 5 MAJOR + GAP-6 已关闭，audit-WP3/G3 可解锁。**
（GAP-F1/F2/F3 为记录卫生 MINOR/INFO，不构成对 G1..G4 任何 MAJOR 的未决，block 已消除。）

## 8. 审计不变性声明

- 本审计仅只读：无任何 git 写操作、无 commit、未 clean/checkout/reset/rebase，未修改任何源码/迁移/配置。
- 未改动 evidence/archive、docs/baseline、docs/governance/policies、tasks/completed（AGENTS.md 禁止路径）。
- 未启动/停止任何容器；仅连接已运行的隔离测试 MySQL aegisdrive-rm2-mysql（:33308, healthy）执行正式集成测试。
- 正式测试重跑均为当前 HEAD 0dae933 由审计员直接执行；未创建 hermes-verify-* 或任何临时验证脚本。
- checksums 仅做独立重算比对，未改写任何 evidence 文件内容。
