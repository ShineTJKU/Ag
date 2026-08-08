# AegisTrust V2.9.2 FIX-P0-1c — P0-1 HTTP wiring 独立提交 实施报告

> 日期 2026-08-08 22:18+0800 | 任务 t_ea54ca95 FIX-P0-1c | 角色 backend-dev | 分支 main (HEAD b81fc32) | 模式 授权范围内落地 + fail-closed

## 0. 核对起点声明
- 起点文档：docs/project-history/2026-08-08_v292_closure_plan.md（P0 六条完成定义、P0-1 范围）、docs/project-history/2026-08-08_v292_p0_implementation.md（P0-1 规格 + D8 十二判据）、evidence/v29/v292-p0-fix-audit/20260808-215251/audit-report.md（GAP-1/GAP-2 BLOCKER 定义）。
- 授权状态：本卡 FIX-P0-1c（t_ea54ca95）body 明确含开发授权字样（将 P0-1 HTTP wiring 作为独立提交落地），ALLOWED PATHS 已扩展 config.go/contracts.go/evidence.go。supervisor 22:12 创建并 RE-POINT 到本卡。
- 任务目标：把工作区未提交的 P0-1 HTTP wiring 落地为独立提交，消除 audit-FIX-P0-1 的 GAP-1（wiring 未提交）与 GAP-2（operations 0 行 / GET /operations 404）。

## 1. 结论（二元，fail-closed）
**BLOCKED — 编译依赖超出 ALLOWED PATHS。**

P0-1 HTTP wiring 的编译依赖闭合需要 4 个『不在 ALLOWED PATHS』的文件；提交压缩闭包无法在『只 add 上述文件』约束下编译通过，因此**不能落地独立 wiring 提交**。遵循任务卡硬边界「若编译依赖超出 ALLOWED 则如实 BLOCKED 并 comment 登记缺失路径（不 sweep 未授权文件）」如实 BLOCKED，**绝不 sweep 未授权文件**。

## 2. 缺失编译依赖路径登记（需 supervisor 扩展 ALLOWED 或另行决策）
| # | 缺失路径 | 状态 | 为什么必须 | 被哪些 ALLOWED 文件引用 |
|---|---|---|---|---|
| M1 | apps/cloud-api-go/internal/http/handlers/handlers.go | M（工作区已改，HEAD 仅 8 字段旧版） | 扩展版 Handlers 结构携带 OperationSvc/OpsService/DigitalKeyOpsSvc/V2XOpsSvc/AudStatusService/AuditUnifiedService/HealthMatrixService/OtaPrecheckService/OtaInstallTaskSvc/ReputationSvc 字段 + 19 参 NewHandlers | main.go(final NewHandlers 19 参)、router.go 全部新 handler 接收者、operations.go(h.OperationSvc/h.DB)、ops.go、ops_aggregation.go、digital_key_ops.go、v2x_ops.go、evidence.go(operation_id 线程化) |
| M2 | apps/cloud-api-go/internal/http/handlers/aud_status.go | ??（未跟踪） | 定义 GetAudStatus | router.go（r.Get("/audit/aud-status", h.GetAudStatus)） |
| M3 | apps/cloud-api-go/internal/http/handlers/audit_unified.go | ??（未跟踪） | 定义 GetUnifiedAudit | router.go（r.Get("/audit/unified", h.GetUnifiedAudit)） |
| M4 | apps/cloud-api-go/internal/http/handlers/governance_reputation.go | ??（未跟踪） | 定义 GetGovernanceReputation / CreateGovernanceReputationCheckpoint / ApplyGovernanceReputationEvent / ListGovernanceReputationEvents / GetGovernanceReputationCheckpoint | router.go（r.Route("/governance/ops", …) 全部 + /governance/trust-events 别名） |

## 3. 编译依赖闭合的实证（probe 复现）
前提：working tree go build ./... EXIT=0（任务卡 TEST COMMAND #1）。但这依赖未提交扩展版 handlers.go + 上述 ?? 文件，掩盖了 wiring 未入库事实（与 audit 复验点 3 结论一致）。

独立闭包实证：在 %TEMP%\p01c-probe 复制 working tree，仅将 handlers.go 回滚为 HEAD 提交版本（8 字段旧版，git show HEAD 字节级写入），运行 go build ./...：
    go : # aegisdrive/cloud-api-go/internal/http/handlers
    internal\http\handlers\aud_status.go:33:7: h.AudStatusService undefined (type *Handlers has no field or method AudStatusService)
    internal\http\handlers\aud_status.go:38:12: h.AudStatusService undefined
    internal\http\handlers\audit_unified.go:51:7: h.AuditUnifiedService undefined
    internal\http\handlers\audit_unified.go:78:17: h.AuditUnifiedService undefined
    internal\http\handlers\digital_key_ops.go:26:7: h.DigitalKeyOpsSvc undefined
    internal\http\handlers\digital_key_ops.go:38:25: h.DigitalKeyOpsSvc undefined
    ... (too many errors, EXIT=1)
即：只要编译闭包仍基于已提交旧版 handlers.go（即不提交 M1-M4），wiring 文件无法编译。M1-M4 是硬依赖而非可选。

备注：M2/M3/M4 是通过 router.go（ALLOWED）注册的 handler 定义文件——router.go 是一个原子文件，其 diff 同时含 P0-1 operations 路由与 P0 控制台层路由（/audit/unified、/audit/aud-status、/governance/ops、/ops/…、/digital-key/ops、/v2x/ops、/ota/campaigns/…、/system/ops/health-matrix）。提交 router.go 即须让这些 handler 可编译，故 aud_status.go/audit_unified.go/governance_reputation.go 不可规避地进入编译闭包。

## 4. 已核实未受影响项（供 auditor 参考，仅只读核实）
- 服务层包已提交：operationssvc（162e003）、opssvc/digitalkeyopssvc/v2xopssvc（832d4c5）、auditunifiedsvc/audstatussvc/healthmatrixsvc/otainstalltaskssvc/otaprechecksvc（9f70260）、reputationsvc。internal/http/response 包已提交（0347eb8）。
- operations 表 up77 已应用、表存在；真实库 SELECT COUNT(*) FROM operations = 0 行（与 audit GAP-2 基线一致，只读确认，未写入）。
- 运行栈完整在跑（aegisdrive-cloud-api:8000 healthy、aegisdrive-mysql:3307 healthy 等，docker ps 确认）。未停止/改动任何容器。
- git log --all -- **/handlers/operations.go 仍为空（wiring 未提交，GAP-1 未消除）——本卡如实 BLOCKED，未注水。

## 5. 为什么不能『缩小提交范围绕过』
逐一检查每个 ALLOWED 文件是否可在没有 M1-M4 的情况下独立编译：
- operations.go：方法引用 h.OperationSvc/h.DB → 需扩展版 handlers.go（M1）。不可独立编译。
- ops.go / ops_aggregation.go / digital_key_ops.go / v2x_ops.go：同上，全部引用扩展结构字段（M1）。不可独立编译。
- evidence.go（operation_id 线程化）：引用 h.OperationSvc/h.DB/h.OtaInstallTaskSvc → 需 M1。不可独立编译。
- main.go：handlers.NewHandlers(db, …, operationsSvc) 19 参 → 需扩展版 NewHandlers（M1）。不可独立编译。
- router.go：注册 h.GetOperation 等 → 需 M1；同时注册 h.GetAudStatus/h.GetUnifiedAudit/h.GetGovernanceReputation* → 需 M2/M3/M4。不可独立编译。
- config.go / contracts.go：可独立编译（新增字段/函数），但单独提交无 wiring 意义，且不解决 M1-M4。

结论：不存在『只 add 上述文件即可编译』的独立 wiring 提交。唯一出路是扩展 ALLOWED 至少包含 M1 扩展版 handlers.go 与 M2/M3/M4，或由 supervisor 决策将这些 handler 定义文件纳入授权。

## 6. 本卡未执行写操作清单（fail-closed 自证）
- 未做任何 git 写操作（无 commit / stage / add / reset / checkout / stash / worktree）。**未提交 wiring**。
- 未修改任何业务代码 / 迁移 / 配置 / 测试参数；未 sweep 未授权文件。
- 未创建 hermes-verify-* 或临时验证脚本（编译闭包实证用一次性 %TEMP% 只读 probe 目录，已清理，非 committed deliverable）。
- 未启动/停止/改动任何容器；DB 仅只读 SELECT COUNT（不写操作）。
- 唯一落盘：本证据目录 evidence/v29/v292-p0-fix/20260808-221843/（任务卡 ALLOWED 范围内）。

## 7. 需要的动作（登记缺失路径）
请 supervisor 扩展 NEXT 卡 ALLOWED PATHS 至少补入：
- apps/cloud-api-go/internal/http/handlers/handlers.go
- apps/cloud-api-go/internal/http/handlers/aud_status.go
- apps/cloud-api-go/internal/http/handlers/audit_unified.go
- apps/cloud-api-go/internal/http/handlers/governance_reputation.go
（注意：这 4 个文件含 P0 控制台层 handler 定义，属纯内部 wiring 闭包，无 PUBLIC CONTRACT / DB 迁移变更；补入后即可在同一 ALLOWED 闭包内复跑本卡落地独立提交。）

## 8. FINAL STATUS
**BLOCKED**（fail-closed 如实；wiring 未提交，无 git 提交产生）