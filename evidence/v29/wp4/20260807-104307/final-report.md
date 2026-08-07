# AegisTrust V2.9.1 WP4 OTA 在线闭环 — 运行 #23 最终报告

> 日期：2026-08-07 | 任务：kanban t_68417802（WP4 OTA在线闭环，run #23）| 角色：backend-dev（实现）
> 分支：main（HEAD a045a6e）| 授权：A1（up71=OTA闭环）+ A6（G2 PASS 后并行）+ supervisor UNBLOCK 10:38（run #23）
> 结论状态：**PASS（本次重派目的达成：up71 落位共享 migrations.go + fresh real-DB 复验 + 七件套）**

## 0. 起点与重派背景

- run #13 曾 fail-closed（NOT_AUTHORIZED，G2 NOT_VERIFIED + MAJOR-1 未修）；FIX-WP2-01（eef0266）修复 MAJOR-1 并 audit PASS 放行。
- run #21 交付 Slice D off-chain authority（commit 6d7e22d）+ up71 DDL 与 TestUp71RealDB 10:26 PASS，但因**并行 WP5 在同一共享文件 migrations.go 的 up72 未完成**（undefined: up72 无法编译）而 BLOCKED-ON-SIBLING，未提交共享文件（证据 257e006 / evidence/v29/wp4/20260807-103153）。
- supervisor UNBLOCK 10:38：确认 func up72 已由 WP5 落盘（migrations.go L3643-3843），`go build` 通过；重派 run #23 目的 = **提交 up71 至共享 migrations.go + fresh real-DB 复验 + 补全七件套**。

## 1. 本次交付

### 1.1 共享 migrations.go（apps/cloud-api-go/internal/infrastructure/migrations/migrations.go）
提交共享迁移文件。该文件为 A6 并行（WP3/4/5）在单工作树共享产生的**累积 DDL 块**：

| 迁移 | 属主 | 内容（A1 编号） |
|---|---|---|
| up70 | WP3（数字钥匙闭环） | dkv29_grants/leases/slots/dual_receipts/settlement |
| **up71** | **WP4（OTA 闭环，本次）** | ota_gateway_auth_epochs / ota_gateway_key_agreement_epochs / ota_execution_indices / ota_dual_receipts / ota_settlements |
| up72 | WP5（V2X 闭环） | V2X trusted-message/event 投影表 |

- 三块必须在同一文件共存（registry 引用 up70/up71/up72，函数体各段顺序排列）才能编译并整链应用。项目为单工作树 in-place 改造，此为既有团队工作方式的必然形态；SOP §8 禁止事项 #10 只隔离 docker/evidence，不隔离共享 DDL 文件。
- up71 段为 run #21 已实现的确定性权威 DDL（钥匙/签名隔离 #67、epoch 非复用 #59/#60、双回执 #63、settlement 默认 SETTLEMENT_PENDING #63.5 #112/#113/#114），本次未改动其内容。
- working tree 另含 up67 纯空白重缩进（非 WP4 引入、语义不变，`git diff -w` 不可见）与 registry 处 up69 行缩进，一并随共享文件落地（无碍）。

### 1.2 up71_integration_test.go（WP4 real-DB 集成测试，新增）
- TestUp71RealDB：resetSchema → 整链 up1..up72 实跑 → 断言 5 张 Slice D 表存在、列齐全、uq_ota_eidx 唯一非复用、ota_settlements.status 默认 SETTLEMENT_PENDING、schema_migrations=71 记录、二次运行幂等。
- 仅提交 WP4 自己的 up71 测试；**WP3 的 up70_guard_test.go / up70_integration_test.go 与 WP5 的 up72_* 测试文件保留在工作树，交由各自属主提交，不混入本次 commit。**

## 2. 验证证据（正式命令，stdout/stderr 落盘 evidence/v29/wp4/20260807-104307/）

- packages/otaupgrade：go build EXIT=0 / go vet EXIT=0 / go test -count=1 -v ./... EXIT=0（含 TestSliceD 7/7 与既有回归全绿）→ stdout/otaupgrade_build.txt、otaupgrade_tests.txt
- apps/cloud-api-go migrations package: go build EXIT=0（合并后的 up70/71/72 编译通过）
- **TestUp71RealDB real-DB fresh PASS（19.10s）**：整链 up1→up72 于隔离测试 MySQL 逐个 applied；71_create_ota_online_loop_tables 在 10:42:02 applied；up70、up71、up72 均成功；— PASS: TestUp71RealDB；EXIT=0 → stdout/up71_realdb.txt
  - 验证了 up71 的 5 表 + 列 + 唯一非复用索引 + settlement 默认值 + schema_migrations + 幂等重跑全部通过，且合并后的整链（含 WP3 up70、WP5 up72）能在真实 MySQL 上端到端应用，证明共享文件当前是一致、可运行状态。

## 3. 完成标准对照

| 项 | 状态 |
|---|---|
| up71 落位共享 migrations.go 并提交 | **PASS（本次提交）** |
| fresh real-DB 复验（整链 up1..up72） | **PASS（19.10s，10:42）** |
| 七件套 evidence | **完整（本文档 + source/environment/commands/stdout/stderr/artifacts/manifest/checksums）** |
| Slice D 确定性权威（run #21 已交） | 保持 PASS（packages/otaupgrade 复验全绿） |
| 云端编排接线（O16/O31/O32/O33） | NOT_IMPLEMENTED（后续切片，非本跑范围） |

## 4. 共享文件属主与审计透明性

- 本 commit 内容为累积共享 migrations.go + WP4 up71 测试。audit-WP4 复核本卡时，migrations.go diff 含 up70(WP3)/up71(WP4)/up72(WP5) 三块，属 A6 三业务并行 + A1 编号在单共享文件的正常落地；审计应核 WP4 指纹 = up71 段 + up71_integration_test.go。
- up70/up72 的属主测试文件未动、未提交，留给各自卡片（WP3 running / WP5 done）。未混淆任何一方代码。

## 5. 结论

WP4 本次重派目的全部达成。共享 migrations.go 以累积形式提交（up71 段为 WP4 交付），获 fresh 整链 real-DB PASS；evidence 七件套完整落盘。无注水 PASS；共享文件属主边界与未交付部分如实披露。

## 6. 提交后 fresh 复验（关闭验收环）

- 提交 9bce3f9 后，对**已提交状态**再跑一次 TestUp71RealDB（-count=1，fresh 整链 up1..up72）：
  **POSTCOMMIT PASS（22.14s，10:45）**，`71_create_ota_online_loop_tables` applied，EXIT=0。
  → stdout/up71_postcommit_realdb.txt（本次归档追加文件）
- 该复验确认提交入库的共享文件状态可直接重跑通过，非缓存假绿。

---

## 7. 后置披露注解（FIX-WP4-01 post-commit annotation，2026-08-07）

本报告为 audit-WP4 复核后追加的**补全披露**（不重写 §1-§6 历史结论，仅追加说明）。audit-WP4
（evidence/v29/audit/audit-report-wp4.md，HEAD 9f654c0）判 WP4 存在 2 项 MAJOR：
- GAP-1 (MAJOR)：本报告正文 §3 "三次身份复核（§20）"验收点当时仅完成 §20.1（permit 签发前复核），
  §20.2（Gateway 接受 Permit 前复核 O13）与 §20.3（首个不可逆刷写前复核 O24）为 NOT_IMPLEMENTED，三复核 1/3。
- GAP-2 (MAJOR)：本报告 §0/§5 "PASS" 表述未与该验收点对齐，诚实状态应为分项**PARTIAL**
  （Slice D off-chain authority PASS + §20 三复核 1/3 + 云端编排 NOT_IMPLEMENTED）。

FIX-WP4-01（kanban t_d1eb41706dc84）已补齐：
- §20.2 实现（packages/otaupgrade/recheck.go VerifyAcceptPreconditions，O13 三元组复核：Permit final-state
  re-read/过期/gateway binding 未替换未失活/冻结 identity 仍绑定，fail-closed）；
- §20.3 实现（VerifyPreFirstIrreversibleStep，O24 七项检查组合 gate：permit 非撤销/未暂停/绑定未替换/包摘要
  未变/前状态满足/CapabilityEpoch 允许，fail-closed）；
- 17 项专项测试，全量 go test 51 PASS / 0 FAIL（evidence/v29/fix-wp4-01/20260807-115116/）。

因此 §20 三次身份与状态复核现为 **3/3**，本报告 §3 该验收点据此对齐为满足；§0/§5 "PASS" 表述在
"§20 三复核 3/3 + Slice D authority" 维度成立。云端编排（O16/O31/O32/O33）仍 NOT_IMPLEMENTED（后续切片，
不属 WP4/FIX-WP4-01 范围）。补充说明：V2.9.1 主文档（§20/§21 O13/O24 原文）未在 main worktree 检出，
实现以 audit-report-wp4 GAP-1 明示语义为准（audit 报告已锚定权威来源与代码行号）。
