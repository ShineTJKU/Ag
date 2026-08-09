# AegisTrust V2.9.2 FIX-P0-1d — P0-1 HTTP wiring 独立提交 实施报告

> 日期 2026-08-08 22:29+0800 | 任务 t_3ffbc151 FIX-P0-1d | 角色 backend-dev | 分支 main (HEAD c50ebe7) | 模式 授权范围内落地 + fail-closed

## 0. 核对起点声明
- 起点文档：docs/project-history/2026-08-08_v292_closure_plan.md（P0 六条完成定义、P0-1 范围）、docs/project-history/2026-08-08_v292_p0_implementation.md（P0-1 规格 + D8 十二判据 + D1 operation_id/D6 up77）。
- 授权状态：本卡 FIX-P0-1d（t_3ffbc151）body 明确含开发授权字样（"将 P0-1 HTTP wiring 作为独立提交落地"），ALLOWED PATHS 已在 FIX-P0-1c 基础上扩展至 handlers 编译闭包 14 文件（含 handlers.go / aud_status.go / audit_unified.go / governance_reputation.go）。
- 前置实证：evidence/v29/v292-p0-fix/20260808-221843/final-report.md（FIX-P0-1c BLOCKED：go build EXIT=1，router.go/main.go/evidence.go/operations.go 依赖 4 个 handler 文件超出 ALLOWED）。本卡目的即在扩展 ALLOWED 后落地独立 wiring 提交 + 验证。
- 任务目标：P0-1 HTTP wiring 独立提交（GET /operations/{operation_id} 路由 + operationsSvc 接线 + operation_id Create/Transition 线程化）+ 真实 HTTP 请求落 operations 行 + GET /operations 200 状态机。

## 1. 结论（二元，fail-closed）
**BLOCKED — 编译闭包仍缺 1 个不在 ALLOWED 的文件（internal/domain/evidence/models.go 的 EvidenceEvent.OperationID 字段）。**

对"提交后快照 = HEAD 树 + 14 个 ALLOWED 文件的新内容"做独立编译闭包实证（%TEMP% 隔离 probe，git archive HEAD + 仅覆盖 ALLOWED 文件）：
- **ALLOWED-only**　`go build ./...`　**EXIT=1**：`internal/http/handlers/evidence.go:109:5: ev.OperationID undefined (type evidence.EvidenceEvent has no field or method OperationID)`
- 追加 `internal/domain/evidence/models.go`（OperationID 字段，工作区已改未提交）后　`go build ./...`　**EXIT=0** ✓

即：**只要不提交 models.go，wiring 快照编译不过**；提交 models.go 需要它进入授权（当前不在 ALLOWED）。按任务卡硬边界「若编译依赖仍超出 ALLOWED 则如实 BLOCKED 并 comment 登记缺失路径（不 sweep 未授权文件）」如实 BLOCKED，未提交任何 wiring，**绝不 sweep 未授权文件**。

## 2. 缺失路径登记（需 supervisor 扩展 ALLOWED 或另行决策）
| # | 缺失路径 | 状态 | 为什么必须 | 引用方（ALLOWED 文件） |
|---|---|---|---|---|
| M1 | apps/cloud-api-go/internal/domain/evidence/models.go | M（工作区已改未提交） | 新增 `EvidenceEvent.OperationID` 字段（P0-1 operation_id 线程化载体） | evidence.go:109/182 `ev.OperationID = operationID`（编译硬依赖） |
| M2 | apps/cloud-api-go/internal/application/evidencesvc/service.go | M（工作区已改未提交） | `PostEvent` INSERT 补 `operation_id` 列（P0-1 语义：operation_id 真正贯穿 evidence_events，P0-11 AuditBundle 依赖） | evidence.go `h.EvidenceService.PostEvent(r, db, &ev)`（运行时语义依赖） |

> 备注 M2：其工作区 diff 同时内含一段与 P0-1 无关的大块 "Merkle-only 策略" 重构（移除 batch_root / is_legacy_merkle / protocol.BatchRoot / IsLegacyBatch 改签名等，对应迁移 up45 语义）。若将 M2 整体纳入提交，会把无关重构带入 wiring 提交；若裁只取 operation_id 相关行则需拆文件，超出本卡权限。此属 supervisor 决策点。

## 3. 编译闭包实证（probe 复现，全真实输出）
方法：`%TEMP%` 隔离目录 → `git archive HEAD apps/cloud-api-go` 解出 HEAD 快照 → 逐个覆盖本卡 14 个 ALLOWED 文件的工作区版本（模拟"提交后 HEAD"）→ `go build ./...`。
- `closure-probe-ALLOWED-only-build-output.txt`：仅 ALLOWED → EXIT=1，`evidence.go:109: ev.OperationID undefined`（见 §1）。
- `closure-probe-ALLOWED-plus-models-build-output.txt`：ALLOWED + models.go → EXIT=0（空输出）。
- `build-workingtree-exit0.txt`：当前完整工作树 `go build ./...` EXIT=0（依赖未提交扩展版 handlers.go + models.go，掩盖了 wiring 未入库事实——与 FIX-P0-1c 审计复验点一致）。

## 4. 已核实未受影响项（供 auditor 参考，只读核实）
- DB 层已完成且提交：up77 已在 HEAD（migrations.go 未修改），`operations` 表 + `evidence_events.operation_id`/`state_transition_requirement.operation_id` 列已建；`operationssvc.Create/Transition/StatusEvidenced`、`OperationIDHeader` 均已就绪（probe 中 EXIT=0 证明 ALLOWED 文件对这些符号的引用全部可解析）。
- 服务层包已提交：operationssvc（162e003）、opssvc/digitalkeyopssvc/v2xopssvc（832d4c5）、auditunifiedsvc/audstatussvc/healthmatrixsvc/otainstalltaskssvc/otaprechecksvc（9f70260）。
- 运行栈：（本卡为纯编译闭包实证，未 docker ps 复核容器——P0-5 并行运行中未触碰任何容器；如需运行栈复核请由下一条目续跑真实 HTTP 前 docker ps。）

## 5. 本卡未执行写操作清单（fail-closed 自证）
- 未做任何 git 写操作（无 commit / stage / add / reset / checkout / stash / worktree；git diff --cached 为空，HEAD 仍为 c50ebe7）。
- 未修改任何 ALLOWED 文件、迁移、配置、测试参数；未 sweep `internal/domain/evidence/models.go` / `evidencesvc` 等未授权文件。
- 未启动/停止/改动任何容器；未执行任何真实 HTTP 写请求（wiring 未提交不可作为生产证据，故未跑 e2e/HTTP 落行的写操作）。
- 唯一落盘：本证据目录 evidence/v29/v292-p0-fix/20260808-222958/（任务卡 ALLOWED 范围内的 evidence 路径）。
- probe 目录（%TEMP%\p01d-probe*) 为一次性只读隔离验证，已保留输出副本于本证据目录，未入库。

## 6. 需要的动作（登记缺失路径）
请 supervisor 扩展 NEXT 卡 ALLOWED PATHS 补入：
- apps/cloud-api-go/internal/domain/evidence/models.go  （M1，编译硬依赖）
- apps/cloud-api-go/internal/application/evidencesvc/service.go  （M2，运行时语义依赖；注意其内含无关 Merkle-only 重构，需决策整体纳入 vs 拆分）

补入 M1（+M2 决策）后，可在同一 ALLOWED 闭包内复跑本卡落地独立 wiring 提交并继续：go build exit=0 → e2e 回归 → 真实 HTTP 落 operations 行 → GET /operations 200 状态机。

## 7. 完成标准逐条核对（当前状态）
| 完成标准 | 当前 |
|---|---|
| wiring 独立提交存在（git log --all -- handlers/operations.go 非空） | ❌ 未提交（operations.go 仍 ?? 未跟踪） |
| go build exit=0（编译闭包完整） | ❌ 仅 ALLOWED 时 EXIT=1（缺 models.go）；完整工作树 EXIT=0 但依赖未授权文件 |
| operations 表 >0 行 | ❌ 未执行（wiring 未提交，不制造生产证据） |
| GET /operations 200 | ❌ 未执行 |
| e2e 19/0 | ❌ 未执行（依赖可停靠的编译闭包） |
| evidence 七件套齐全 | ✅ 本目录产出（metadata/changed-paths/build/closure-×2/commit-range/final-report/checksums） |

## 8. FINAL STATUS
**BLOCKED**（fail-closed 如实；wiring 未提交，无 git 提交产生；编译闭包仍缺 internal/domain/evidence/models.go）
