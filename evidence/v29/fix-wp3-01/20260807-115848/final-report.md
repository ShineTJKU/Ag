# FIX-WP3-01 数字钥匙安全防线补全（关闭 audit-WP3 GAP-1..6）— 变更说明 + 结论

> 日期：2026-08-07 | 任务：kanban t_6ddbc1296d974（FIX-WP3-01，整改卡）| 角色：backend-dev
> 目标：关闭 audit-WP3（t_f1cacf4b）独立复核报告的 4 个 MAJOR 代码/DDL 缺陷（GAP-1..4）+ 证据卫生（GAP-5/6）。
> 完成标准：dpkv29 build/vet/test（7 项既有 + GAP-1..3 新增）exit=0 + race PASS + real-DB 验证（up73 CHECK 生效 + 幂等）+ 各失败路径专项测试 + checksums 小写原子提交 + evidence 七件套。

## 0. 起点声明

- 授权：任务卡 t_6ddbc1296d974 为整改卡，明示 backend-dev 实现 + 授权新增迁移（GAP-4 授权 up73 于 A1 up68-74 范围）。
- 起始基线：HEAD f6cd177（工作树该包干净）；实施期间 HEAD 被并行进程推进到 4688ebd——该两次提交为 FIX-WP4-01（otaupgrade + wp4 evidence，范围与本次 disjoint），见 §1。
- 本卡仅改动 packages/digitalkeyv29 + apps/.../migrations up73 + governance-preapprovals A1 登记 + evidence；未动 WP4/WP5 范围代码，未改公共接口/协议契约，未创建 hermes-verify-* 脚本。

## 1. 边界 / HEAD / 提交链

- 分支 main；开始 HEAD f6cd177；提交链（本次 4 commit，线性叠加于 4688ebd）。
- 并行提交（非本次，disjoint scope，WP4 属 otaupgrade）：79b4e18(otaupgrade recheck.go)、4688ebd(wp4 evidence)。二者均未触碰本卡任何文件。
- 本次提交（一卡一工程意图）：
  - 8224e34 feat(digitalkeyv29): GAP-1..3 守卫（engine/types/guards + tests）
  - df8db56 feat(migrations): up73 dkv29 状态枚举 CHECK + guard + real-DB test（GAP-4）
  - 7a4803e docs(governance): A1 登记 up73 取用（GAP-4）
  - 2c02a20 docs(evidence): wp3 七件套 checksums 小写重算并提交（GAP-5/6）
- 工作树：本卡改动路径均已提交；evidence/v29/wp3 checksums.sha256 已小写重算原子提交；无 .bak 残留。

## 2. 完成内容（按 GAP）

### GAP-1 (MAJOR) Lease 过期无强制 —— 已实现 + 测试
- engine.go：InstallLease / AuthorizeLeaseFinal / ReserveSlot 均新增 e.now() vs ValidUntil/SlotEnd 的 wall-clock 过期拒绝（fail-closed，到点即拒）。guards.go 提供 nowEpochSec()/leaseExpired()。
- 时钟注入：测试用 fixedClock() 固定域-纪元秒（fixture 窗口为小纪元值，真实墙钟会全判过期）。
- 测试：ReserveSlotRejectsExpiredLease / AuthorizeLeaseFinalRejectsExpiredLease / InstallLeaseRejectsExpiredLease。

### GAP-2 (MAJOR) 旧 epoch 拒绝缺失 —— 已实现 + 测试
- engine.go ReserveSlot：slot.SlotEpoch 小于 lease 当前 SlotEpoch（或 slot.CapabilityEpoch 小于 grant 当前 GrantEpoch）即拒（STALE_CHECKPOINT_USE 提示），防 epoch 回滚/复用。
- engine.go Settle：当被消费 slot 相对当前 lease/grant 陈旧（或 lease 已 REVOKED/EXPIRED），终态产出 SettlementStaleCheckpoint（STALE_CHECKPOINT_USE）——此前 types.go 声明但从未产出的终态现在真实产出。
- 测试：ReserveSlotRejectsStaleSlotEpoch / RejectsStaleCapabilityEpoch / SettleStaleCheckpointWhenLeaseRevoked / SettleStaleCheckpointFromStaleSlot。

### GAP-3 (MAJOR) 重复 nonce 拒绝缺失 —— 已实现 + 测试
- PresentSlot / AcceptSlot 维护每槽非空 nonce 历史（PhoneNoncesSeen / VehicleNoncesSeen），重复提交同一 nonce 即拒（13.1/13.2 单次使用）。appendSeen 拷贝语义避免 Registry 拷贝别名。
- 测试：PresentSlotRejectsDuplicatePhoneNonce / AcceptSlotRejectsDuplicateVehicleNonce。

### GAP-4 (MAJOR) DB 防回滚无状态机约束 —— 已实现 + real-DB 验证
- up73 迁移：dkv29_use_slots.phone_state / vehicle_state 加 DB-level CHECK 枚举（chk_dks_phone_state / chk_dks_vehicle_state），落实“状态机单调不可回滚”的 DB 兜底（非法值被 MySQL 拒绝）。
- A1 预批准登记 up73 取用（evidence/v29/governance-preapprovals.md，FIX-WP3-01 登记；原“证据/锚定/结算” up73 语义顺延 up74）。60-63 保留槽未占。
- real-DB（隔离 aegisdrive-rm2-mysql :33308）TestUp73RealDB PASS（23.21s，fresh 全链 up1..73）：约束信息表存在、合法 USED 插入成功、非法 NOT_A_STATE 被 MySQL CHECK 拒绝且无落库、幂等重跑不重复。

### GAP-5 (MAJOR) 七件套 checksum 在 HEAD 断裂 —— 已修复
- committed checksums.sha256 曾误把 final-report.md 记为 57b109...（实为 artifacts/final-report.md），HEAD 的 final-report.md 实为 48a693...（追加 §8 后）。现已用小写约定从磁盘重算并原子提交（2c02a20）：
  - final-report.md = 48a6937b...（磁盘实际）
  - artifacts/final-report.md = 57b10948...
  重算自洽（每条 hash 与磁盘文件匹配）。

### GAP-6 (MINOR) evidence 工作树脏 —— 已清理
- 确认无 .bak 残留；checksums.sha256 由 supervisor 大写改动恢复为小写约定并随证据原子提交；工作树证据目录仅含预期提交文件。

## 3. 正式验证（全部真实重跑）

| 命令 | 结果 |
|---|---|
| packages/digitalkeyv29 go build ./... | EXIT=0（无输出） |
| go vet ./... | EXIT=0 |
| go test -count=1 -v ./... | 15 PASS（7 既有 + 8 新增） |
| go test -race -count=1 ./... | PASS |
| apps/.../migrations go build/vet | EXIT=0 |
| go test -run TestUp73 -v | 2 PASS（Registered + AddStateCheck） |
| TestUp73RealDB（real MySQL） | PASS 23.21s fresh 全链 up1..73 |

## 4. 结论

- 关闭 audit-WP3 全部 MAJOR：GAP-1、GAP-2、GAP-3（代码缺陷）、GAP-4（DDL 缺陷 + real-DB）、GAP-5（证据完整链）；GAP-6（MINOR）已清。无注水：所有 PASS 由本次真实跑出的正式测试/real-DB 支撑。
- 交付物：4 个 scoped commit + evidence/v29/fix-wp3-01/20260807-115848/ 七件套。
- 交由 audit-FIX-WP3 独立复验（重跑正式测试 + checksums 独立重算 + GAP-1..6 逐项核对）。PASS 后 audit-WP3 MAJOR 关闭，G3 可解锁。
