# Supervisor 巡检报告 — aegistrust-v29

**时间**：2026-08-09 03:02（UTC+8）
**巡检员**：supervisor cron（aegistrust-v29-supervisor-watch）
**依据**：SOP §6 Gate 验收 / blocker-resolution.md 阻塞分类表 / hermes-desktop-ops 基础设施核验 / §3 状态语义

---

## 1. 板面全量

| 状态 | 数量 | 明细 |
|------|------|------|
| done | 82 | 含 FIX-V292-SETTLE-01（t_d32136d9，**PARTIAL**，02:50:14）、FIX-V292-V2X-01（t_487f1835）、audit-FIX-V292-V2X（t_9a8225f4，**PASS**，02:48:35） |
| running | 1 | **audit-FIX-V292-SETTLE**（t_f385130c，auditor，run 112，PID 6688，02:58:53 由本 supervisor 修复后重派） |
| todo | 1 | FINAL-V292-REAUDIT（t_38860a4c，双父卡 audit-FIX-V292-SETTLE + audit-FIX-V292-V2X，正确等待） |
| blocked / triage / ready | 0 / 0 / 0 | — |

**状态变化（vs 上轮 02:44 报告）**：done 79→82（两 FIX + audit-FIX-V292-V2X 完成）；ready 0→1（audit-FIX-V292-SETTLE 在 FIX 完成后 promote）→0（本 supervisor 修复后 running）；todo 3→1（audit-FIX-V292-V2X 完成并解锁 FINAL 第二父卡）。

## 2. 本轮处置（关键：stale claim 楔死解除）

**发现**：audit-FIX-V292-SETTLE（t_f385130c）在 FIX-V292-SETTLE-01 完成（02:50:14）后被 promote 为 `ready`，但 **10+ 分钟无 dispatcher spawn**（gateway.log 最后 dispatcher 行 02:44:45，DB 最后写 02:50:14 仅 promote 无 spawn）。

**根因**（对照 hermes-desktop-ops 竞态楔死坑位）：上一轮 batch-wave 竞态修正（run 109 supervisor kill，02:28:35 premature claim）只清除了 `worker_pid/started_at/last_heartbeat_at/current_run_id/consecutive_failures`，**未清除 `claim_lock/claim_expires`**——任务行残留 `claim_lock=Setaria:30212`、`claim_expires=2026-08-09 02:43:42`（已过期）。dispatcher 看到 claim_lock 匹配自身 PID（Setaria:30212），认为该卡已被认领/或过期 claim 不触发重派 → 永久跳过，ready 卡僵死。

**处置**（blocker-resolution.md 文件/状态类 + hermes-desktop-ops FULL-ROW RESET 纪律）：
1. 备份：`kanban.db.bak-staleclaim-0302xx`（Copy-Item）
2. 单事务 SQL：`BEGIN IMMEDIATE; UPDATE tasks SET claim_lock=NULL, claim_expires=NULL WHERE id='t_f385130c' AND status='ready'; COMMIT;`（exit=0）
3. 验证：80s 后 dispatcher `spawned=1`（02:58:53）；任务 `running`，worker PID 6688（Parent=gateway 30212），run 112，心跳 03:00:00 新鲜；CPU delta +0.62s/12s 正增量；task log 73036B @ 03:01:54 增长中 → **修复生效，worker 健康**

**验证命令输出**：
```
gateway.log: 2026-08-09 02:58:53,792 kanban dispatcher [aegistrust-v29]: spawned=1 reclaimed=0 crashed=0 timed_out=0 promoted=0 auto_blocked=0
tasks: t_f385130c|running|6688|112|2026-08-09 03:00:00|2026-08-09 02:58:53|Setaria:30212
```

## 3. 其他卡状态（无需处置）

- **FIX-V292-SETTLE-01**（done PARTIAL）：up79 约束 LIVE + settlement-feedback-worker 部署 + 假锚清理 + 8555 QBFT 确认；真实链 SETTLED canonical 因 chain-client 根读回缺陷（apps/cloud-workers-go/internal/chain，超 ALLOWED PATHS）受阻，已在 final-report 声明 NEXT 步骤。→ audit-FIX-V292-SETTLE（running）按 body 六点独立复验，其 fail-closed 结论决定是否需下一张 FIX 卡（不在 audit 在飞期间预建）。
- **audit-FIX-V292-V2X**（done PASS，02:48:35）："auditor 独立复验 PASS，已解锁 FINAL-V292-REAUDIT"（第二父卡条件已满足）。
- **FINAL-V292-REAUDIT**（todo）：双父卡链接完好（t_f385130c + t_9a8225f4），待 audit-FIX-V292-SETTLE done 后自动 promote。body 第 7 项 P0-9 OBS（JWT-free 面）义务已登记（02:29 上一轮 comment）。

## 4. 基础设施核验

| 项 | 状态 |
|----|------|
| gateway | ✓ PID 30212 运行中，CPU 732s（10s 采样 +0.03s 空闲正常） |
| cron ticker | ✓ 心跳 2s 前，1 active job，next 03:00 |
| watchdog 任务 | ✓ LastTaskResult=0，LastRunTime 02:58:16（每分钟刷新），watchdog.log 02:57:19 心跳（30min 节流内） |
| dispatcher | ✓ 修复后 02:58:53 spawned=1 实测活跃 |

## 5. 仓库卫生

- `git status --porcelain`：TOTAL=9615（D=9337/M=139/??=139，与上轮一致）——无新污染；本轮处置仅 SQL 状态字段修改 + 1 个 DB 备份文件（kanban.db.bak-*，HERMES_HOME 下非仓库）。
- HEAD：f79f617（FIX-V292-SETTLE-01 evidence 提交，02:50 前落地，符合其卡 scope）。
- 历史卫生 backlog（D=9337，TASK-002）长期已知，supervisor 不代清理。
- 未创建 hermes-verify-* 脚本；未改代码/文档。

## 6. 观察与 watch 项

1. **audit-FIX-V292-SETTLE**（run 112，running）：按 body 六点独立复验 FIX PARTIAL 结论——尤其"真实链 SETTLED canonical 是否仍受 chain-client 根读回缺陷阻断"。watch：其 done 后结论 PASS/FAIL/NOT_VERIFIED；FAIL → 按 escalation+gap 建下一张 FIX（ALLOWED PATHS 需含 apps/cloud-workers-go/internal/chain）。
2. **FINAL-V292-REAUDIT**：audit-FIX-V292-SETTLE done 后自动 promote——下轮核对 spawned，并确认其执行 P0-9 JWT-free 面评估义务（body 第 7 项）。
3. **stale claim 教训**：竞态修正 SQL 必须同时清 `claim_lock/claim_expires`（本报告已演示）。watch：后续任一 ready 卡 >2 tick 无 spawn 即查 claim_lock。

## 7. 结论

**处置轮**（非 SILENT）：解除 1 个 stale-claim 楔死（分类：文件/状态类 → 单事务 SQL 修复 + 备份 + 验证 spawned），audit-FIX-V292-SETTLE 已健康运行，链条恢复自动推进。基础设施全绿（gateway/cron/watchdog）。FIX-V292-SETTLE PARTIAL 的剩余风险（chain-client 根读回）由在飞 audit 的 fail-closed 结论承接，未注水 PASS。**deliver=正常报告**（本轮有实质处置）。
