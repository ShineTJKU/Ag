# AegisTrust V2.9.1 FIX-WP4-01 三次复核补全 — 最终报告

> 日期：2026-08-07 | 任务：kanban t_d1eb41706dc84（FIX-WP4-01 三次复核补全）| 角色：backend-dev（实现）
> 分支：main | 起点 HEAD：f6cd177（ahead of audit baseline 9f654c0；packages/otaupgrade 起点 clean，git diff HEAD 为空）
> 授权：任务卡本卡明示开发授权；整改卡（v24 模式：整改卡 → 复验卡 audit-FIX-WP4）
> 结论状态：**PARTIAL→PASS（本卡目的达成：§20 三复核 3/3 实现 + 测试覆盖 + GAP-2 报告披露对齐）**

## 0. 起点声明

- 已读 docs/project-history/ 最新 final_acceptance 与 evidence；本卡为 audit-WP4 2 MAJOR 整改链第一个整改卡。
- 权威范围来源：audit-report-wp4.md（auditor 独立复核，HEAD 9f654c0）GAP-1/GAP-2；supervisor-report-20260807-1144（FIX 链派发）。
- packages/otaupgrade 起点 clean（`git status --porcelain packages/otaupgrade/` 为空），仅有文档层未提交文件在仓库其他地方（按边界不触碰）。
- 未启动/停止任何容器（仅 `docker ps` 只读确认 aegisdrive-rm2-mysql healthy）；本卡为包级改动，无 DB/链/迁移变更。

## 1. 交付物

### 1.1 代码（单 commit：fix(ota:)，与 evidence 分开）
- **packages/otaupgrade/recheck.go**（新增）：落地 V2.9.1 §20 两个未实现复核门，纯确定性 fail-closed authority：
  - `VerifyAcceptPreconditions`（§20.2 / O13 三元组复核）：Gateway 接受 Permit 前"再次读取最新终局状态"，防 gateway/服务被撤销/替换后旧任务仍执行。检查组合 = (1) Permit final state re-read = ISSUED（防持旧 ISSUED 副本执行已被撤销/消费/结算的旧任务）(2) 未过期 (3) gateway binding 当前未替换且 ACTIVE (4) 冻结 identity snapshot 仍然绑定。
  - `VerifyPreFirstIrreversibleStep`（§20.3 / O24 七项检查组合 gate）：首个不可逆刷写前七项 = check1 Permit 非撤销/终态 / check2 Campaign 未暂停、release 未变 / check3 GatewayBinding 未替换 / check4 ECUDeviceBinding 确认未替换 / check5 包摘要（manifest commitment）未变 / check6 前状态满足 / check7 CapabilityEpoch 允许。任一不满足 DENY，全满足才 ALLOW；额外 §20.1 冻结 identity 仍绑定。缺省 fail-closed（bool 默认 false → DENY）。
- **packages/otaupgrade/recheck_test.go**（新增）：17 项测试 = §20.2 7 项（撤销/消费/过期/替换/失活/缺 identity/全过）+ §20.3 10 项（check1-7 各自 DENY、缺 identity DENY、全满足 ALLOW、nil 输入报错）。

### 1.2 GAP-2 披露对齐（docs 追加，不重写历史证据）
对 WP4 run23 evidence `evidence/v29/wp4/20260807-104307/final-report.md` 追加后置披露（post-commit annotation）：
§20 三次复核已由 FIX-WP4-01 补齐 3/3，使 run23 "PASS" 表述与卡 body 验收点"三次身份复核（§20）"对齐
（本次为分项 PARTIAL→PASS 的补全注解，保留历史证据原样，仅附加说明）。

## 2. 验证证据（正式命令，stdout/stderr 落盘 evidence/v29/fix-wp4-01/20260807-115116/）

- packages/otaupgrade：`go build ./...` EXIT=0 / `go vet ./...` EXIT=0 / `go test -v -count=1 ./...` EXIT=0，**51 PASS / 0 FAIL**（34 baseline + 17 新增 §20 专项）。
  - build/vet stdout 落盘并追加 `BUILD_EXIT=0` / `VET_EXIT=0`（修复 audit GAP-3：空文件无法自证 build 执行过）。
- 新增专项测试全覆盖：§20.2 撤销/替换后旧任务拒绝执行路径 = PASS；§20.3 七项各自失败路径 DENY + 全满足 ALLOW = PASS。
- 回归全量 go test 保持全绿（起点 baseline 绿 → 改动后 51 PASS 绿，无回归）。

## 3. 完成标准对照

| 项 | 状态 |
|---|---|
| go build / vet / test（packages/otaupgrade 全量）exit=0 | **PASS（51/51）** |
| §20 三复核 3/3 实现（§20.1 既有 + §20.2 新增 + §20.3 新增） | **PASS（3/3）** |
| §20.2 撤销/替换后旧任务拒绝路径测试 | **PASS（4 条拒绝路径 + 过期 + 缺 identity）** |
| §20.3 七项失败路径 DENY + 全满足 ALLOW 测试 | **PASS（check1-7 各 DENY + ALLOW）** |
| 单独 commit（fix(ota)，与 evidence 分开） | **PASS（见 §5）** |
| evidence/v29/fix-wp4-01/<ts>/ 七件套 + final-report.md | **完整（本目录）** |
| GAP-2 后置披露（不重写历史证据） | **PASS（§1.2）** |

## 4. 边界遵守

- 不注水 PASS：51 PASS 真实可重跑（自测用正式 go 命令，docker 只读确认，无 mock/fallback 掩盖）。
- 不改 WP3（digitalkeyv29）/WP5（v2xclosure）范围代码（仅 packages/otaupgrade 新增两个文件）。
- 不启停对方 docker 容器（仅 `docker ps` 只读确认）。
- 未创建 hermes-verify-* 临时脚本。
- 未改公共接口/协议/数据模型/迁移编号（新增纯包级 gate 函数，不触碰既有函数签名/字段；迁移链未动）。
- 未触碰 docs/baseline、docs/governance/policies、evidence/archive、tasks/completed。

## 5. 提交链与本卡交付

- 起点 HEAD f6cd177 → 本卡 commit 后 HEAD 推进（见 git log）。
- Commit 1（fix）：`fix(ota): implement §20.2/§20.3 triple re-verification gates (FIX-WP4-01 GAP-1)` — 仅 staging packages/otaupgrade/recheck.go + recheck_test.go。
- Commit 2（docs）：FIX-WP4-01 evidence seven-piece + WP4 run23 GAP-2 post-commit 披露注解。
- 注：仓库整体工作树有大量其他未提交变更（仓库卫生 G1 未过，历史遗留）；本卡仅精确 staging 自己的两个代码文件 + evidence 目录，绝不 git add -A 或混入无关文件。

## 6. 后续

- 本卡完成后由 audit-FIX-WP4（t_3c580a6411cd4）独立复验（重跑正式测试 + checksums 独立重算 + 无回归）判 PASS/FAIL。
- PASS 后 audit-WP4 2 MAJOR（GAP-1 §20 三复核 + GAP-2 报告对齐）关闭，G3 三父卡（audit-WP3∥audit-WP4∥audit-WP5）全部可正常解锁。
- 说明：V2.9.1 主文档（§20/§21 O13/O24 原文）未在 main worktree 检出；实现以 audit-report-wp4 GAP-1 明示语义为准（audit 报告已锚定权威来源与代码行号），并在 source.json 记 difference。
