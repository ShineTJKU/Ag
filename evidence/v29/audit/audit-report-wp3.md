# AegisTrust V2.9.1 audit-WP3 安全审计报告（方案 B, 独立复核）

> 日期：2026-08-07 | 任务：t_f1cacf4b（audit-WP3 WP3审计）| 角色：auditor
> 分支：main | HEAD：f6cd177315cceb0709a83e0126d7e8fb2a568690 | 模式：只读 + 正式测试重跑（任务卡明示授权含 docker 实跑核对）
> 核对对象：WP3 产物 evidence\v29\wp3\20260807-103454\（父卡 t_36ff30fa 已 done）
> 依据：SOP aegistrust-v29-remodel（§3 状态语义、§6 Gate、§7 七件套、§8 禁止）；质量门禁 方案 B；任务卡 t_f1cacf4b body
> 权威范围来源：V2.9.1 主文档 §62 Slice C / §10-16 / §63.2 数字钥匙验收矩阵；治理预批准 A1/A6

---

## 0. 核对起点声明

- 加载技能 aegistrust-v29-remodel + milestone-gated-delivery + hermes-headless-automation。
- 授权状态：本卡仅只读审计 + 任务卡 body 明示“重跑正式测试命令核对真实性”；未做任何实现性编码、
  未改任何源码/迁移/配置，无 git 写操作，不 commit。仅连接已运行的隔离测试 MySQL（aegisdrive-rm2-mysql
  :33308）执行正式集成测试，未启/停任何容器。
- 权威范围来源：任务卡 body 六项核对点（①Lease 过期 ②作用域错误 ③旧 epoch ④重复 nonce
  ⑤UseSlot 二次消费 ⑥数据库回滚后仍拒绝（防回滚））+ WP3 实现 §62 Slice C 最小闭环。
- 审计方法：branch/HEAD/提交链核对 + checksums 独立重算（Get-FileHash）+ digitalkeyv29 源码逐行核对 +
  up70 DDL 逐表/逐约束核对 + engine_test.go / up70 测试体比对 + go build/vet/test/race/TestUp70RealDB
  正式命令独立复跑。

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支：main；HEAD：f6cd177315cceb0709a83e0126d7e8fb2a568690。
- WP3 提交链（A6 并行下 WP3/WP4/WP5 交错落库，WP3 实体代码经兄弟提交 9819aab 并入）：
  - 9819aab（feat(v2x)，但含 packages/digitalkeyv29/* 实体代码，WP3 指纹混入 WP5 提交——scope 不干净，见 GAP）
  - 9bce3f9（feat(ota)，含共享 migrations.go 中 up70 注册与 up70 函数体，混入 WP4 提交——scope 不干净）
  - f6cd177（HEAD：feat(wp3)，含 up70_guard_test.go + up70_integration_test.go + evidence 七件套；WP3 唯一独立提交）
- 工作区核对：packages/digitalkeyv29 相关路径与 HEAD 一致（git status 无该包改动）；
  但 evidence/v29/wp3/20260807-103454/ 有未提交改动（见 §6 GAP-6）。

## 2. 证据文档清单（WP3 七件套 20260807-103454）

| 文件 | 角色 | 状态 |
|---|---|---|
| environment.json | 运行环境 | 有效（git_head=5e99091，早于落库提交，解释合理） |
| source.json | 授权来源 | 有效（A1/A6 + §62 Slice C 范围） |
| commands/test-commands.txt | 正式命令 | 与独立复跑命令一致 |
| final-report.md (+artifacts) | 结论声明 | 见 §6 GAP-5/GAP-6（checksum 不一致） |
| manifest.json / checksums.sha256 | hash 清单 | 见 §6 GAP-5（final-report.md 不符） |
| stdout/* , stderr/* | 测试输出 | 真实非伪造（见 §3） |

## 3. 独立验证（正式命令重跑，非仅凭 evidence）

### 3.1 测试真实性（独立复跑，HEAD f6cd177 工作树该包干净）
packages/digitalkeyv29：
- go build ./... EXIT=0；go vet ./... EXIT=0（均无输出属正常）。
- go test -count=1 -v ./... EXIT=0，7/7 PASS（0.799s，非 cached）：
  TestSliceC_ClosedLoop / #34_RestrictedForbidsOffline / #40_PhoneSlotNonRollback /
  #41_GatewayRejectsSeenSlot / #43_SingleEndCannotSettle / #47_EvidenceMismatchGeneratesTrustEvent /
  #44_DoubleConsumeFreezesGrant。与 evidence stdout/dkv29_tests_count1.txt（0.740s uncached）一致。
- go test -race -count=1 ./... EXIT=0（1.951s）。与 evidence stdout/dkv29_race.txt（1.946s）一致。
  evidence dkv29_tests.txt 显示 (cached)（首跑缓存命中），count1 版为 uncached——两者交叉印证真实性。

apps/cloud-api-go：
- go build ./internal/infrastructure/migrations/ EXIT=0；go vet EXIT=0。
- go test -run TestUp70 -v 2/2 PASS（TestUp70Registered + TestUp70CreatesDigitalKeyV29Tables）。

### 3.2 up70 real-DB 迁移（独立复跑，docker 实跑）
隔离容器 aegisdrive-rm2-mysql (127.0.0.1:33308) healthy（Up 9 hours）。
go test -tags=integration -count=1 -run TestUp70RealDB → **PASS（19.64s，全链 1..72 fresh 应用）**。
与 evidence stdout/migrations_up70_realdb.txt（22.04s）交叉印证，均为真实 uncached。
断言为真实：6 张 dkv29 表 information_schema 存在 + chain_tx_hash 列 + uq_dks_global_key 非唯一=0 +
schema_migrations version=70 + 幂等重跑，非空壳。

### 3.3 up70 DDL 逐约束核对（migrations.go L3377-3531）
dkv29_grants / dkv29_leases / dkv29_use_slots / dkv29_mobile_receipts / dkv29_vehicle_receipts /
dkv29_settlements 六表齐备；每表 chain_tx_hash；uq_dks_global_key (grant_id,capability_epoch,slot_epoch,
slot_index)；uq_dkmr_slot / uq_dkvr_slot 回执每槽唯一；uq_dksettl_slot 结算每槽唯一。
迁移编号治理：本线 1-59 ∪ 64-72；60-63 保留未占（registry L82 起为 64，无 60/61/62/63，guard 测试断言通过）。
up70 注册 L88 {Version:70,Name:"create_digital_key_v29_closed_loop_tables",Up:up70} 合规（A1 预批准 up70=数字钥匙）。

## 4. 任务卡六项核对点逐项判定

### 4.1 Lease 过期 → ❌ NOT_IMPLEMENTED（无 time-based 过期强制）
engine.go 全库 `e.now()` 仅用于 CreatedAt（L118/190/289）/SettledAt（L486/519），无一处将 e.now()
与 l.ValidUntil / l.SlotEnd / g.ValidUntil 做 wall-clock 比较。ReserveSlot（L259）只校验槽窗口
落在 lease 窗口内（s.StartAt/s.EndAt 与 l.SlotStart/l.SlotEnd 比较），不校验“当前时间是否已过
lease/槽窗口”，故一个已过期 lease 仍可保留槽。无测试覆盖。判定：NOT IMPLEMENTED。

### 4.2 作用域错误 → ⚠️ PARTIAL
ReserveSlot（L271）校验 s.DeviceBindingID == l.DeviceBindingID（设备作用域）✅；AcceptSlot（L333）
校验 s.VehicleID == vehicleID（仅槽自身车辆）✅；Settle 在双回执间校验 grant/lease/slot/device/
vehicle 一致性（L464-477）✅。但 ReserveSlot **未将 s.VehicleID 与 l.VehicleID、s.GrantID 与 l.GrantID
交叉校验**；一个槽持有错误车辆/错误 grant 相对其父 lease 时不会被 reserve 拒。无跨对象作用域测试。
判定：PARTIAL（设备作用域有，车辆/授予作用域缺校验）。

### 4.3 旧 epoch → ❌ NOT_IMPLEMENTED
无任何“槽的 CapabilityEpoch/SlotEpoch 相对 lease/grant 当前 epoch 是否陈旧”的拒绝逻辑。GrantEpoch/
CheckpointEpoch/SlotEpoch 仅作为全局唯一键组成（GetSlotByKey），从不做陈旧性判定。types.go 声明的
终态 SettlementStaleCheckpoint（STALE_CHECKPOINT_USE）从未被产出。无测试。判定：NOT IMPLEMENTED。

### 4.4 重复 nonce → ❌ NOT_IMPLEMENTED
PresentSlot（L299-305）直接 s.PhoneNonce=phoneNonce、s.PhoneEphemeral=phoneEphemeral 覆写，无“该 nonce
已被用过/重复提交”拒绝；AcceptSlot 同类。无 nonce 唯一性注册表/校验。无测试。判定：NOT IMPLEMENTED。

### 4.5 UseSlot 二次消费（双端消费状态机）→ ✅ IMPLEMENTED & TESTED
ReserveSlot 双花冲突：GetSlotByKey + existing.PhoneState != FREE => DOUBLE_USE_CONFLICT + SuspendGrant
（L266-270，#44）；PresentSlot 要求 RESERVED（L302）；AcceptSlot 要求 UNSEEN（#41，已见槽拒绝 L339）；
ExecuteSlot 要求 ACCEPTED（#40 单向不可回滚 L361）。DB 层 uq_dks_global_key 唯一键背靠背（13.3）。
TestAcceptance40/41/44 独立复跑 PASS。判定：IMPLEMENTED 且被测试证明。

### 4.6 数据库回滚后仍拒绝（防回滚）→ ⚠️ PARTIAL（DB 层无状态机约束）
uq_dks_global_key 唯一键确实阻止同 (grant,epoch,slot_epoch,index) 二次消费（DB 层双花背靠背，real-DB
验证通过）✅。但 dkv29_use_slots.phone_state/vehicle_state 为 VARCHAR（L3430-3431），**up70 DDL 无任何
CHECK 约束限制状态取值/禁止状态回退**；DDL 注释“state machines are monotonic and cannot roll back”是
**无法由 DB 强制执行的主张**——状态单调性仅由调用正确 engine 方法在应用层保障，直接写库把 phone_state
RESERVED→FREE 不会被拒绝。memRegistry.SaveSlot 也是无校验直写覆盖。无 DB 层状态机/MCHECK。判定：
PARTIAL（双花唯一键有，状态回滚防线无 DB 强制）。

## 5. 无注水判定

- 所有 PASS 均在本审计员当前 HEAD f6cd177 上独立复跑复现（go build/vet/test -count=1/race/TestUp70RealDB）。
- 测试名 ↔ 函数体 ↔ evidence 输出三方对应，无复制粘贴占位、无 mock 冒充生产、无伪造 stdout。
- 未发现以“文件存在”冒充功能、跳过失败标绿的情形。WP3 已实现部分均真实。

## 6. 缺口列表（GAP-N，方案 B 严重度）

- **GAP-1 (MAJOR)**：Lease 过期无强制（4.1）。engine.go 用 e.now() 仅写 CreatedAt/SettledAt，未做
  wall-clock 过期判定；已过期 lease 仍可保留槽。影响：§63.2 LATE_SETTLEMENT / 短期 lease 窗口语义未落实，
  任何依赖“过期 lease 不得离线 START”的下游不得据此判满足。消除：ReserveSlot/AuthorizeLeaseFinal 增加
  e.now() vs l.SlotEnd/l.ValidUntil 过期拒绝 + 专项测试；或 team-lead 划出 WP3 范围并在报告标注。
- **GAP-2 (MAJOR)**：旧 epoch 拒绝缺失（4.3）。SettlementStaleCheckpoint 声明而未产出；无陈旧 epoch 判定。
  影响：epoch 回滚/复用的防线缺失。消除：新增槽-lease/grant 当前 epoch 陈旧性校验 + 测试。
- **GAP-3 (MAJOR)**：重复 nonce 拒绝缺失（4.4）。PresentSlot/AcceptSlot 可重复覆写 nonce。影响：nonce
  重放防线缺失。消除：nonce 唯一性检验或计数单调校验 + 测试。
- **GAP-4 (MAJOR)**：DB 防回滚无状态机约束（4.6）。phone_state/vehicle_state 为 VARCHAR 无 CHECK，DDL
  注释“cannot roll back”无法由 DB 强制。影响：§63.2 #40/#41 的“不可回滚/不可重放”在 DB 层无兜底。
  消除：up70 加 CHECK 约束枚举取值 +（如需）状态迁移约束；或 team-lead 确认为应用层防线并按应用层验收。
- **GAP-5 (MAJOR)**：七件套 checksum 在 HEAD 不一致。committed checksums.sha256 记 final-report.md=
  57b10948...，但 HEAD 的 final-report.md 实际=48a6937b...（被追加 §8 提交状态）。57b10948 实为
  artifacts/final-report.md（未含 §8 的原始版）。即在 HEAD 上按 checksums 复算 final-report.md 得 MISMATCH。
  影响：证据完整链断裂，七个文件“hash 一致”主张 (方案 B quality gate) 无法对 final-report.md 成立。
  消除：重算 checksums 并原子地随 final-report.md 一起提交（消除方式为流程，不虚构 hash）。
- **GAP-6 (MINOR)**：evidence 工作树脏。checksums.sha256 有未提交修改（supervisor 于 11:40 改动，
  将 hash 大写规范化并同步 final-report 行），另有未跟踪 checksums.sha256.bak-supervisor-1140。该改动
  未经提交且破坏小写 hash 约定。影响：工作树证据目录不清洁，独立性受污染。消除：git 提交或还原该
  改动统一规范后重提。
- **GAP-7 (MINOR)**：WP3 提交 scope 不干净。digitalkeyv29 实体代码经 9819aab（feat(v2x)）、migrations.go
  up70 经 9bce3f9（feat(ota)）并入，f6cd177 仅 test+evidence。一卡一工程意图（AGENTS.md §6）未完整达成
  （并行 worktree 竞态所致，final-report §8 已如实记录）。影响：WP3 提交链无法独立回滚/孤立审计到单一提交。
  消除：team-lead 接受并行落库的既定事实并记录，或后续择机整理。
- **GAP-8 (INFO)**：evidence stdout 中 build（cloudapi_build.txt / dkv29_build.txt）为空文件且 stderr 空，
  evidence 自身无法证明 build 执行过——已用独立 go build EXIT=0 补证。消除：后续 build 落盘保留 echo 回显。

## 7. 结论

**需人工复核（NOT clean PASS）**

已实现且独立复验 PASS（真实）：
- packages/digitalkeyv29 库：build/vet/7-PASS/race 全通过；closed-loop Slice C 主路径（grant→lease→
  三 UseSlot→双回执→EvidenceRoot→Settlement）真实可复现。
- UseSlot 二次消费（#40/41/44）在应用层 + uq_dks_global_key DB 唯一键双层实现且被测试证明（4.5）。
- up70 real-DB 迁移（六表 + 唯一键 + chain_tx_hash + 幂等）在真容器 fresh 复跑 PASS（19.64s）。

未满足（任务卡六项核对点 4/6 NOT/低实现，MAJOR）：
- Lease 过期（GAP-1）、旧 epoch（GAP-2）、重复 nonce（GAP-3）、DB 防回滚状态机约束（GAP-4）
  —— 除 UseSlot 双消费 + 设备作用域部分外，任务卡所列安全核对点大多未落地。
- 七件套 checksum 在 HEAD 断裂（GAP-5）+ evidence 工作树未提交改动（GAP-6）。

按方案 B：MAJOR ⇒ 本卡 BLOCK，下游（依赖“WP3 数字钥匙安全六项全验收”的移交/竞赛验收）不得据此全量解锁。
需 team-lead 决策：
 (a) 判定 GAP-1..4 属 WP3 最小闭环范围外（§63.2 仅 31/32/33/34/36/38/39/40/41/42/43/44/47），
     显式划出并更新报告范围标注后方可按上表结论放行；或
 (b) 实现方补实现过期/epoch/nonce/DB 状态机防线 + 补齐测试后复审。
GAP-5/GAP-6 为无争议流程 MAJOR/MINOR，需重算并原子提交 checksums、清理工作树。

## 8. 审计不变性声明

- 本审计仅只读：无任何 git 写操作、无 commit、未 clean/checkout/reset/rebase，未修改任何源码/迁移/配置。
- 未改动 evidence/archive、docs/baseline、docs/governance/policies、tasks/completed（AGENTS.md 禁止路径）。
- 未启动/停止任何容器；仅连接已运行的隔离测试 MySQL aegisdrive-rm2-mysql 执行正式集成测试（任务卡授权）。
- 正式测试重跑均为当前 HEAD f6cd177 上由审计员直接执行；未创建 hermes-verify-* 或任何临时验证脚本。
- 工作树基准：HEAD f6cd177；packages/digitalkeyv29 与 HEAD 一致；evidence/v29/wp3 目录的未提交改动
  （checksums.sha256 + .bak-supervisor-1140）为 supervisor 遗留，非本审计改动。

---

## 9. 终局复核（run #31，2026-08-07 12:15，FIX 落地后）

> 本卡 t_f1cacf4b 由 team-lead 在 FIX-WP3-01 (8224e34/df8db56/7a4803e/2c02a20/0dae933) 落地后解锁重跑，审计员对 GAP-1..6 进行终局独立复核。

独立重跑（HEAD 0dae933，全部本次直接执行，非缓存）：
| 命令 | 结果 |
|---|---|
| digitalkeyv29 go build ./... | EXIT=0 |
| go vet ./... | EXIT=0 |
| go test -count=1 -v ./... | 16 PASS（7 既有 + 9 新增守卫），0.825s |
| go test -race -count=1 ./... | PASS，1.943s |
| migrations go build / vet | EXIT=0 |
| go test -run TestUp73 -v | 2 PASS（Registered + AddsDkv29StateCheckConstraints） |
| TestUp73RealDB（real MySQL :33308 aegisdrive-rm2-mysql healthy） | PASS 22.76s，fresh 全链 up1..73，60-63 未占，CHECK 生效 + 幂等 |

行号级核验：
- GAP-1：guards.go leaseExpired()（ValidUntil<=now / SlotEnd<=now，fail-closed）；engine.go 接线 L207/238/264。
- GAP-2：guards.go slotStaleEpoch()；engine.go L273 ReserveSlot 拒 stale，L523 Settle 产出 SettlementStaleCheckpoint。
- GAP-3：guards.go nonceAlreadySeen/appendSeen；engine.go L345/348（PresentSlot phone nonce）、L381/384（AcceptSlot vehicle nonce）。
- GAP-4：migrations.go up73（L3865-3866 CHECK chk_dks_phone_state/chk_dks_vehicle_state），registry L92 Version:73，A1 登记 governance-preapprovals.md L25-28。
- GAP-5/6：WP3 18 + FIX 15 文件 checksum 独立重算全部匹配 committed；证据目录无 .bak。

结论：**audit-WP3 5 MAJOR + GAP-6 全部关闭，终局 PASS，G3 可解锁。**
（残留记录卫生：GAP-F1 FIX 叙述 15 PASS 实为 16（7+9），叙述低报 1；GAP-F2 manifest commits 未列证据 HEAD；GAP-F3 A1 行文 63 vs 实际 59→64。均为 MINOR/INFO，不构成未决。）

不变性声明：本复核仅只读核对 + 正式测试重跑；无 git 写操作/未 commit/未 clean/未 checkout；未启停容器（仅连接既有隔离 MySQL）；未创建 hermes-verify-* 脚本。
