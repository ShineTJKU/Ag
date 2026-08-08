# FIX-P0-1 HTTP wiring 提交落地 — Final Report (backend-dev)

- Task: t_4bea8541 (FIX-P0-1 HTTP wiring 提交落地)
- Worker: backend-dev
- FINAL STATUS: **PARTIAL**
- Date: 2026-08-08 21:31+0800
- Workspace: dir @ C:\Users\29170\Desktop\AegisDrive (branch main)
- Base commit: 0637e0b (P0-1 handoff/blocker note)

## 一句话结论

按任务卡 ALLOWED PATHS（仅 opssvc/digitalkeyopssvc/v2xopssvc 三个目录 + 三个 wiring
文件），**无法达成 P0-1 HTTP wiring 提交并让 go build ./... 通过** — wiring 文件对
6 个不在允许路径内的预存服务包（auditunifiedsvc/audstatussvc/healthmatrixsvc/
reputationsvc/otainstalltaskssvc/otaprechecksvc）及多个未跟踪 handler 文件存在
**确定性的编译期耦合**。已用隔离 scratch worktree 实证（go build ./... exit=1）。

任务卡范围定义存在真实缺陷：把"预存 P0 控制台聚合层"收窄成 3 个目录，但该层的真实
编译边界（按 0637e0b 阻塞说明与 162e003 commit 的 NOTE）是 **9 个服务目录 + 全部
ops/aggregation handler 文件**。在此范围内只能交付完成标准第 1 条；其余条款 BLOCKED。

## 已完成（完成标准逐条核对）

| # | 完成标准 | 结果 |
|---|---------|------|
| 1 | opssvc/digitalkeyopssvc/v2xopssvc 三目录独立提交（service.go+service_test.go） | **PASS** commit `832d4c5`；隔离 HEAD 下 go build ./... exit=0，三包单测全 PASS |
| 2 | HTTP wiring 独立提交；cloud-api-go go build ./... 通过 | **BLOCKED**（见下）——wiring 编译需 6 个非允许服务包 + 未跟踪 handler |
| 3 | 真实 HTTP GET /api/v1/operations/{operation_id} 认证后 200 全状态机 + stage refs | **BLOCKED**（wiring 无法提交→无法进入生产 HTTP 复验） |
| 4 | e2e 回归 tools/e2e_no_vehicle_test.py PASS=19 FAIL=0 exit=0 | **BLOCKED**（需全量 running docker stack + wiring in tree；上轮 162e003 已验 19/0，本轮 wiring 未落地故不复验） |
| 5 | evidence/v29/v292-p0-fix/<ts>/ 七件套 + final-report + checksums.sha256 | **PASS**（本目录） |
| 6 | P0-1 达成 CLOSED | **BLOCKED** — 完成定义六条不满足，禁写 CLOSED |

## Commit

`832d4c5 chore(cloud-api): commit pre-existing P0-console opssvc layer (opssvc/digitalkeyopssvc/v2xopssvc)`

- +6 files, +3013 insertions（仅 3 个服务目录的 service.go + service_test.go）
- 自包含、隔离 HEAD 下编译通过、单测全 PASS（无回归，纯增量）
- commit 信息已如实声明：这是完整预存 P0-console 层的一个**片段**，并不解锁 wiring

## 阻塞证明（grep 实证 + 构建实证）

### 依赖第 1 层 — wiring 文件 import 非允许服务包
- handlers/handlers.go 的 NewHandlers 签名新增 10 个服务字段，其中 6 个不在允许路径：
  auditunifiedsvc / audstatussvc / healthmatrixsvc / otainstalltaskssvc /
  otaprechecksvc / reputationsvc
- cmd/cloud-api/main.go 同样 import 并 new 这 6 个包；且
  digitalkeyopssvc.NewService(reputationAdapter) / v2xopssvc.NewService(reputationAdapter)
  依赖 reputationsvc（ReputationClient 接口）。

### 依赖第 2 层 — router.go 调用的 handler 方法定义在未跟踪文件
git-grep `func (h *Handlers) <M>(` 在 working-tree vs HEAD：
- GetEntityPanorama/GetHealthMatrix/GetUnifiedAudit/GetAudStatus/GetDigitalKeyOpsRequest/
  ListV2XOpsCandidates/GetGovernanceReputation/PrecheckCampaign/GetCampaignOpsDetail/
  GetOperation → 全部 **working-tree=1, HEAD=0**（仅存在于未跟踪的
  ops.go / ops_aggregation.go / audit_unified.go / aud_status.go / digital_key_ops.go /
  v2x_ops.go / governance_reputation.go / operations.go，均不在允许路径）

### 构建实证（隔离 scratch worktree，832d4c5 + 仅覆盖允许的 wiring 3 文件）
go build ./... → **exit=1**，首屏缺失包：
```
cmd/cloud-api/main.go:14:2: package .../auditunifiedsvc is not in std
cmd/cloud-api/main.go:15:2: package .../audstatussvc is not in std
cmd/cloud-api/main.go:19:2: package .../healthmatrixsvc is not in std
cmd/cloud-api/main.go:22:2: package .../otainstalltaskssvc is not in std
cmd/cloud-api/main.go:23:2: package .../otaprechecksvc is not in std
cmd/cloud-api/main.go:26:2: package .../reputationsvc is not in std
```
（注：cmd/cloud-api/main.go 只 import 6 个非允许包即先断第一个包层；handler 文件层的
依赖在补齐 6 服务包后才会暴露。）

## 为什么不能强行推进（fail-closed）
- 任务卡硬边界："不注水：若 opssvc 层本身无法独立编译/存在缺陷，如实记录
  PARTIAL/BLOCKED，不强行提交；禁止 sweep 他人未提交文件；不 git add -A"
- 补齐 6 个服务包 + handler 文件 = **sweep 他人（其他 P0 卡）的未提交文件** → 越出
  ALLOWED PATHS / 违反 FORBIDDEN PATHS。
- 只提交 3 目录 + wiring（不提交 6 服务 + handler）= 强制拉出**不可编译树**，违反
  完成标准第 2 条与"禁写 CLOSED"。
- 故只能交付完成标准第 1 条（唯一在允许路径内且自洽的增量），并如实 PARTIAL。

## 建议（给 supervisor / chain-dev）
1. **扩展 ALLOWED PATHS** 至完整预存 P0-console 层：追加
   internal/application/auditunifiedsvc / audstatussvc / healthmatrixsvc /
   reputationsvc / otainstalltaskssvc / otaprechecksvc + internal/http/handlers/
   ops.go / ops_aggregation.go / audit_unified.go / aud_status.go / digital_key_ops.go /
   v2x_ops.go / governance_reputation.go / operations.go（若非其他卡已认领）。
2. 或由持有这些未提交文件的 supervisor/对应卡先落地该层，再重派本卡做 wiring 提交。
3. 本卡的 832d4c5 是该目标的必要前提片段，可保留。

## Evidence 清单（本目录）
- commit-range.txt / changed-paths.txt / commit-flwp0-opssvc.txt
- build-full-output.txt + build-full-exit.txt      (HEAD+3目录 全量 build exit=0)
- build-opssvc-output.txt + build-opssvc-exit.txt  (三包 build exit=0)
- test-opssvc-output.txt + test-opssvc-exit.txt    (三包单测全 PASS exit=0)
- blocker-wiring-build-output.txt + blocker-wiring-build-exit.txt  (wiring build exit=1)
- metadata.json / checksums.sha256 / final-report.md
