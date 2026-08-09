# Supervisor 巡检报告 — aegistrust-v29

**时间**：2026-08-08 22:37（UTC+8）
**巡检员**：supervisor cron（aegistrust-v29-supervisor-watch）
**依据**：SOP §6 Gate 验收 / blocker-resolution.md 阻塞分类表（文件/路径类 + 治理边界类）/ hermes-desktop-ops 基础设施核验

---

## 1. 板面全量

| 状态 | 数量 | 明细 |
|------|------|------|
| done | 65 | 较 22:28 报告（63）+2：**P0-5**（t_19fe16868073b，run 83 done/completed 22:34，commits a78bafb+0bfea60）+ **FIX-P0-1d**（t_3ffbc151，**本轮 PARTIAL 终态**） |
| running | 2 | **P0-6**（t_19fe16868073c，backend-dev，run 86，PID 25128，spawned 22:35:08，P0-5 完成后自动 promote）、**FIX-P0-1e**（t_e414cff3，backend-dev，run 88，PID 47992，spawned 22:36:09，**本轮新建**） |
| todo | 7 | audit-FIX-P0-1c（t_4f56a07f，**re-point 后正确等待 FIX-P0-1e**）+ P0-7..P0-11 + FINAL |
| blocked | 0 | — |
| ready | 0 | — |
| triage | 0 | — |

**SQL 交叉核对**：`SELECT status, COUNT(*) GROUP BY status` → done=65 / running=2 / todo=7，总计 74 卡（含本轮新建 FIX-P0-1e），与 CLI 一致。

**22:28 后新事件**（task_runs 自 22:28）：
- run 83：P0-5 `done/completed` 22:34（commits a78bafb + 0bfea60 已在 git log 核实）→ 触发 P0-6 promote
- run 86：P0-6 `running` 22:35:08（dispatcher tick 22:35:08 spawned=1 吻合）
- run 84→blocked：FIX-P0-1d `BLOCKED` 22:31:49（编译闭包实证 fail-closed）→ **本轮处置（见 §3）**
- run 88：FIX-P0-1e `running` 22:36:09（dispatcher tick 22:36:09 spawned=1 吻合；**本轮新建卡被认领**）

## 2. 运行卡健康

| 卡 | PID | PPID=gw(30212) | CPU delta(6s) | last_heartbeat | 判定 |
|----|-----|----------------|----------------|----------------|------|
| P0-6（t_19fe16868073c） | 25128 | ✓ | +0.5625 | 22:36:15 | 健康 |
| FIX-P0-1e（t_e414cff3） | 47992 | ✓ | +0.5 | 22:36:15 | 健康（刚启动 ~1 分钟） |

**结论：无 zombie。** 两张 running 卡均为 dispatcher 正常认领（tick 时间戳与 run 起点吻合），PPID=gateway、CPU 正增量。FIX-P0-1e 的 spawn 即本轮处置的直接验证。

## 3. 本轮处置（核心）

**FIX-P0-1d（t_3ffbc151）fail-closed BLOCKED → 按「文件/路径类 + 治理边界类」当场解决：扩展 ALLOWED PATHS（M1+M2）→ 新建 FIX-P0-1e → re-point 审计链 → PARTIAL 终态**

- **阻塞事实**（worker fail-closed，证据完整）：P0-1 HTTP wiring 编译闭包**仍**超出 FIX-P0-1d 的 ALLOWED PATHS——`%TEMP%` 隔离 probe（git archive HEAD + 仅覆盖 ALLOWED 14 文件）`go build ./...` EXIT=1：`internal/http/handlers/evidence.go:109:5: ev.OperationID undefined (type evidence.EvidenceEvent has no field or method OperationID)`；追加 `internal/domain/evidence/models.go`（工作区已改未提交）后 EXIT=0。缺 2 路径：
  - **M1** `apps/cloud-api-go/internal/domain/evidence/models.go`（编译硬依赖：EvidenceEvent.OperationID 字段）
  - **M2** `apps/cloud-api-go/internal/application/evidencesvc/service.go`（运行时语义依赖：PostEvent INSERT 补 operation_id 列；**其 diff 内含无关 Merkle-only 重构（batch_root/is_legacy_merkle/protocol.BatchRoot/IsLegacyBatch 改签名，对应 up45 语义）——M2 拆分属 supervisor 决策点**）
- **证据核验**：`evidence/v29/v292-p0-fix/20260808-222958/` 七件套存在，`verify-checksums.ps1` 重算 **7/7 OK**（hash-first 序），final-report.md 完整（含 probe 输出 + 未执行写操作清单 + 完成标准逐条 FAIL 核对）——证据真实，非注水
- **分类**：非技术 FAIL（代码无缺陷——M1/M2 代码已写好且工作区 probe 证明加 M1 即 EXIT=0，缺口仅是边界白名单不足）→ 归「文件/路径类 + 治理边界类」，supervisor 有权直接扩展（22:28 先例：FIX-P0-1c → FIX-P0-1d 已扩展一次；本次第三次边界扩展，符合 SOP §10「ALLOWED PATHS 边界可连咬」链 + skill §10「FIX 卡二次 PARTIAL 是合法终态」）
- **处置动作（本 supervisor 直接执行）**：
  1. 创建 **FIX-P0-1e**（t_e414cff3，backend-dev）：ALLOWED PATHS 在 FIX-P0-1d 基础上**补入 M1（models.go）+ M2（evidencesvc/service.go）**；body 明确「**M2 拆分硬边界**」：仅允许 operation_id 相关行入提交，diff 内含的无关 Merkle-only 重构**禁止**带入，若补丁粒度不允许干净拆分则如实 BLOCKED 并 comment 登记（不 sweep、不整体纳入）；完成标准同前（wiring 独立提交 + go build exit=0 + operations 表 >0 + GET /operations 200 + e2e 19/0 + M2 提交不含无关重构 git show --stat 核对 + 七件套）；body 保留「禁止 git add -A」「不得停 P0-5/P0-6 并行容器」fail-closed 硬边界。**M2 决策：按 supervisor 决策点拍板——只取 operation_id 相关变更，无关 Merkle-only 重构禁止入提交**（写进卡 body，worker 无需再等人工）
  2. **SQL 原子 re-point** audit-FIX-P0-1c（t_4f56a07f）父链：`DELETE task_links (t_3ffbc151→t_4f56a07f); INSERT (t_e414cff3→t_4f56a07f)`，一次事务完成（防 60s tick 提前 promote）——复验卡现在正确等待 FIX-P0-1e 的 wiring 独立提交
  3. **complete FIX-P0-1d 为 PARTIAL**（边界实证完成、M1/M2 登记齐全、使命移交 FIX-P0-1e；result 记录 M1+M2 + 222958 证据 + 移交对象）
  4. dispatcher 下个 tick（22:36:09 spawned=1）自动认领 FIX-P0-1e，worker 健康运行中；audit-FIX-P0-1c 保持 todo 等待
- **并行纪律**：FIX-P0-1e 与 P0-6 并行运行同一 worktree——两卡 body 均已声明「只 add 自己文件，禁止 git add -A」+「不停止/改动任何 docker 容器」；文件域不重叠（P0-6=ECDSA low-S 验签路径，FIX-P0-1e=cloud-api HTTP wiring + evidence domain/application）
- **未注水 PASS**：FIX-P0-1d 未声称 CLOSED——以 PARTIAL 终态如实记录边界缺口；P0-1 整体 CLOSED 仍需 FIX-P0-1e 提交 wiring + audit-FIX-P0-1c 复验 PASS

**P0-5 完成质量核实**：result=IMPLEMENTED + PRODUCTION_ACCEPT_WIRED（PASS for P0-5 scope, NOT CLOSED per D8）。RecheckOnAccept 生产非测试调用点（Worker.CheckGatewayAccept → RecheckOnAccept → otaupgrade.VerifyAcceptPreconditions，acceptgate.go:107/152 + cmd/ota-worker/main.go:43），真实 MySQL 权威状态重读，状态变更 real-DB 测试 TestGatewayAcceptRecheck_P0_5 PASS（grant→revoke→DENY/gateway-revoked/binding-removed/no-authority deny），build+vet clean、ota 单元 + 模块 sweep PASS、daemon boot exit 0、e2e 19/0，commits a78bafb(feat)+0bfea60(docs) 已核实，evidence `v29/v292-p0/20260808-223232/` checksums 21/21（worker 自报）。LIMITATION 诚实：cloud-api KeyGrant（network accept edge）O13 wiring 延后 P0-8。合规完成，无注水。

## 4. 基础设施核验

| 项 | 状态 |
|----|------|
| gateway | ✓ PID 30212 运行中 |
| watchdog 任务 | ✓ LastTaskResult=0，LastRun 22:33:17（每分钟刷新） |
| watchdog log | ✓ 22:24:19 `WATCHDOG: gateway OK`（30 分钟节流窗口内，下一期望 ~22:54） |
| dispatcher | ✓ gateway.log tick 22:35:08 / 22:36:09 spawned=1 正常（分别对应 P0-6 / FIX-P0-1e） |

## 5. 仓库卫生

- HEAD=`0bfea60`（P0-5 evidence 提交；较 22:28 的 c50ebe7 前进，P0-5 的 a78bafb+0bfea60 合法提交链）
- porcelain 计数 9632（9337 D / 149 M / 144 ??），与 22:28 报告（9629）差异为 P0-5 提交 + FIX-P0-1e 工作区变化，属正常波动；wiring 文件（M1 models.go / M2 evidencesvc M + handlers ?? 等）仍是 FIX-P0-1e 待办范围，非污染
- 本轮 supervisor 未做任何 git 写操作；未创建 hermes-verify-* 脚本；未改代码/文档（仅创建 FIX-P0-1e 卡 + SQL re-point + complete + 本报告）

## 6. 观察与 watch 项

1. **FIX-P0-1e**（新）：运行中 ~1 分钟，健康；完成 → audit-FIX-P0-1c 自动 promote（re-point 已生效）；若 M2 拆分不可行则预期 fail-closed BLOCKED（不 sweep 无关重构）
2. **audit-FIX-P0-1c**（re-point）：todo 等待 FIX-P0-1e；PASS 后 P0-1 wiring GAP-1/GAP-2 关闭，FINAL 审计可依此判定 P0-1 ①/②/④
3. **P0-6 low-S 修复**（新 promote）：运行 ~2 分钟，健康；完成 → P0-7 自动 promote
4. **FIX-P0-1d 终态复核**（watch 项）：PARTIAL 记录已落（result + evidence 222958）；若 FIX-P0-1e 再遇编译闭包缺口，按 escalation+gap 建 FIX-P0-1f（不预建，等 gap 清单）
5. **M2 拆分决策**（本轮已拍板）：仅 operation_id 行入提交；无关 Merkle-only 重构不得带入——若 worker 判定不可拆则按 body 硬边界 BLOCKED，届时需评估是否单独发卡处理 Merkle-only 重构（记录，暂不阻断）
6. **watchdog 心跳**：下一期望值 ~22:54
7. **预存控制台层归属**（watch 延续）：P0-8/9/10 真 E2E 若与 V2.9.2 规范冲突需架构裁决（记录，暂不阻断）

## 7. 结论

板面自 22:28 有实质进展：**P0-5 PASS（done，a78bafb+0bfea60）+ P0-6 自动 promote + FIX-P0-1d 边界阻塞当场解决（扩展 ALLOWED M1+M2 → FIX-P0-1e 新建并已认领运行）+ 审计链 re-point 正确 + M2 拆分决策拍板**。FIX-P0-1d 以 PARTIAL 如实记录边界缺口，未注水 PASS。基础设施全绿，仓库无新增污染。deliver 正常（非 SILENT——本轮有实质处置：解决 1 张 blocked 卡 + 新建 1 卡 + re-point + PARTIAL 终态 + M2 决策）。
