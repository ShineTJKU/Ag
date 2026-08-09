# AegisDrive ISE-R audit-FIX-P0-1 复验安全审计报告
> 日期 2026-08-08 21:52+0800 | 任务 t_2316a361 audit-FIX-P0-1 复验 | 角色 auditor | 分支 main (HEAD a2e135f) | 模式 只读核对 + 任务卡授权正式命令重跑

## 0. 核对起点声明
- 起点文档：docs/project-history/2026-08-08_v292_closure_plan.md（P0 六条完成定义，第 32-39 行）、docs/project-history/2026-08-08_v292_p0_implementation.md（P0-1 规格 + D8 十二判据）、FIX-P0-1b 最新 final-report（evidence/v29/v292-p0-fix/20260808-214527/final-report.md）。
- 授权状态：NEXT DEVELOPMENT AUTHORIZATION 由 supervisor 于 2026-08-08 21:38 RE-POINT 本卡重指向 FIX-P0-1b（t_852e8c9b）。本审计只读核对 + 任务卡 body 明确授权的正式命令重跑（go build / e2e / HTTP / Get-FileHash / docker ps 只读观察）。
- RE-POINT 语义：FIX-P0-1（t_4bea8541）PARTIAL，审计须核验后续卡 FIX-P0-1b 的 wiring，而非那个 PARTIAL。fail-closed。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支：main = origin/main +76（本地领先 76 提交，未 push）。另有 RM2 worktree feature/ise-r-rm2-core（HEAD 590b640，与本卡无关）。
- HEAD：a2e135f78e8924e5fa4337f8c3670631a2040398 "docs(evidence): FIX-P0-1b PARTIAL — 6 svc pkg commit + wiring BLOCKED by ALLOWED-PATHS boundary"。
- P0 相关提交链（自旧至新）：162e003(feat P0-1 operations ledger+Envelope) → 0637e0b(handoff note) → 832d4c5(chore commit opssvc layer) → 8c352c7(docs PARTIAL) → 9f70260(chore 6 svc pkgs) → 2f0ab64/ e606317(P0-2) → a2e135f(docs PARTIAL)。
- 工作区：**大量未提交删除/修改 + 未跟踪文件**（历史遗留 G1 卫生问题，TASK-002 范畴）。与 P0-1 直接相关：`apps/cloud-api-go/cmd/cloud-api/main.go`、`internal/http/router.go`、`handlers/evidence.go` 均为 **working-tree 未提交修改（M）**；`handlers/operations.go`、`ops.go`、`ops_aggregation.go`、`digital_key_ops.go`、`v2x_ops.go` 等为**未跟踪（??）**，**全历史（--all）从未被任何提交收录**（`git log --all -- **/operations.go` 为空）。
- 结论：**P0-1 的 HTTP wiring（路由、handler、main 接线、operation_id 线程化）全部只存在于未提交工作区**，commit 历史中不存在任何独立 wiring 提交。

## 2. 证据文档清单
| 证据 | 角色 | 置信度 |
|---|---|---|
| docs/project-history/2026-08-08_v292_closure_plan.md | P0 范围/完成定义权威源 | 高（受控文档） |
| docs/project-history/2026-08-08_v292_p0_implementation.md | P0-1 实现规格 + D8 判据 | 高 |
| evidence/v29/v292-p0-fix/20260808-214527/* | FIX-P0-1b 七件套 | 中（已核验 checksums + 独立重跑印证）|
| git log / git show / git status | 提交链原始证据 | 高（命令输出）|
| 本审计独立重跑输出（go build / e2e / HTTP / checksums / DB 只读查询） | 本审计标注 | 高 |

## 3. 逐项核对（任务卡 7 复验点）
### 复验点 1：opssvc/digitalkeyopssvc/v2xopssvc 独立提交
- 命令：`git show 832d4c5 --stat` → 6 文件 +3013，唯一作用域 opssvc/digitalkeyopssvc/v2xopssvc（各含 service.go+service_test.go）。
- 结论：**PASS**。独立提交、不混入其他变更。但该提交属 FIX-P0-1（t_4bea8541）交付，非 FIX-P0-1b 新增。

### 复验点 2：HTTP wiring 独立提交（GET /operations 路由 + operation_id threading）
- `git log --all -- **/handlers/operations.go`：**空**（从未提交）。
- `git status`：main.go / router.go / evidence.go = `M`（未提交）；operations.go/ops.go/ops_aggregation.go/digital_key_ops.go/v2x_ops.go = `??`（未跟踪）。
- router.go 工作区 diff 显示 GET /operations/{operation_id} 路由 + P0 控制台层路由仅在工作树；main.go diff 显示 operationsSvc 接线仅在工作树；evidence.go diff 显示 operation_id Create/Transition 线程化仅在工作树。
- 结论：**FAIL**。不存在任何独立 HTTP wiring 提交；wiring 全部活在未提交工作区，可被任意 clean/checkout 冲掉。与本卡 final-report 自述一致（wiring BLOCKED by ALLOWED-PATHS）。

### 复验点 3：cloud-api-go go build
- 命令：`go build ./...`（working tree as-is）→ **EXIT=0**。
- HEAD 快照（git archive + go build）→ **EXIT=0**。
- 说明：working-tree build 成功依赖未提交的 config.go(ContractAddressesPath)/besu-contracts.go(LoadContractAddresses)/handlers/main 接线；committed HEAD build 成功因 HEAD 不含这些 wiring。
- 结论：**PASS**（当前磁盘状态 build 通过），但**仅对未提交工作区成立**——它掩盖了 wiring 未提交这一事实。对"已完成能落地的版本"无意义。

### 复验点 4：真实 HTTP GET /api/v1/operations/{operation_id} 认证后 200
- 运行栈（docker ps 确认 aegisdrive-cloud-api:8000 healthy）直连：
  - auth'd + 合法 64-hex id → `404 {"code":"NOT_FOUND","message":"operation_id not found: aaaa...}"`
  - 无 token → `401 {"code":"UNAUTHORIZED","message":"missing authorization header"}`
- DB 只读查询（docker exec aegisdrive-mysql，aegisdrive 库）：
  - `SHOW TABLES LIKE 'operations'` → 表存在（up77 迁移已应用）
  - `SELECT COUNT(*) FROM operations` → **0 行**
- 结论：**FAIL**。P0-1 判据"一个真实 HTTP 请求产生 operation 并全程可见"、"GET /operations/{id} 返回状态机"未达成：operations 表 Empty，真实生产请求未曾产生 operation 行。认证门禁/路由存在是 fail-closed 正确，但 200 全状态机未出现。

### 复验点 5：e2e 回归 PASS=19 FAIL=0（独立重跑）
- 命令：`python tools/e2e_no_vehicle_test.py`（python 3.14.0 解释器，注 python3 指向损坏 msys 解释器已改 python）→ **结果 PASS=19 FAIL=0 EXIT=0**。
- 与 evidence/v29/v292-p0-fix/20260808-214527/e2e-regression-output.txt 一致。
- 结论：**PASS**（独立可复现）。

### 复验点 6：evidence 七件套 + checksums.sha256 可验证
- 命令：Get-FileHash vs checksums.sha256（LATEST 目录 214527）→ **checksum-fail=0**（无缺失、无错配）。
- 七件套齐全（commit-range/commit-flp0b-svconly/build-committed-6svc/build-blocker/test-6svc/e2e-regression/http-get-operations-live/metadata/checksums/final-report）。
- 结论：**PASS**。注：该七件套诚实记录了 PARTIAL 状态（build blocker exit=1、404、wiring 未提交）。

### 复验点 7：P0-1 完成定义六条逐条核对（closure_plan.md 第 32-39 行）
| # | P0 六条 | 判定 | 证据 |
|---|---|---|---|
| ① 正式 HTTP/daemon/stream consumer 有生产入口 | FAIL(committed) | 路由/接线仅未提交工作区；commit 历史无入口 |
| ② 非 test 代码完整 production call chain | FAIL | operationssvc.Create/Transition 在 committed 代码 0 调用点；仅未提交 evidence.go 引用 |
| ③ 真实 MySQL/Besu/Redis | PASS | operations 表真实建表+已迁（up77）；e2e 走真实栈 |
| ④ operation_id 从入口贯穿到终局 | FAIL | operations 表 0 行；线程化仅未提交 evidence.go |
| ⑤ Settlement 改变下一次 Authorization 实际读取的状态 | NOT_IN_P0-1_SCOPE / FAIL-combined | P0-1 范围外（P0-2/P0-3/P0-4 承接）；本卡无 production settlement 反馈 |
| ⑥ 独立 E2E evidence 可复现 | PASS | 独立重跑 PASS=19/0 |

- D8 十二判据（implementation doc）：#1/#2/#4/#7/#8/#9/#10/#11 未满足（#1 入口未提交、#2 调用链无生产调用方、#4 operation_id 无真实贯穿、#7 settlement 无生产记录、#8 Transition 无生产调用、#9 authoritative 状态无变化、#10 下一次 Authorization 观察不到、#11 canonical E2E 从生产入口不可复现）。
- 结论：P0-1 **NOT CLOSED**；六条中 ②④ 决定性 FAIL，① FAIL(committed)，仅 ③⑥ PASS。

## 4. 迁移链记录完整性
- P0-1 新增 up77（operations 表 + operation_id 唯一约束），提交 162e003（含 up77_integration_test）。operations 表在真实 DB 存在 + 0 行，up77 已应用。
- 未占用 up60-62 预留槽位；未修改已执行旧迁移。
- 结论：**PASS**（迁移链治理清洁）。注：本审计不重放 up77/其他迁移（运行栈已上线，避免扰动），仅只读确认表结构。

## 5. 缺口列表
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| GAP-1 | BLOCKER | P0-1 HTTP wiring **全量未提交**：main.go/router.go/evidence.go 为 M，operations.go/ops.go/ops_aggregation.go/digital_key_ops.go/v2x_ops.go 为 ??，`git log --all -- operations.go` 为空 | P0-1 判据①生产入口/②真实调用链/④operation_id 贯穿在 commit 历史中不存在；一次 clean/checkout 即全失；验收以"未提交工作区"为据不可独立重放 | supervisor 为 wiring 卡再放行 ALLOWED-PATHS（最小编译闭包：config.go/besu-contracts.go/evidence.go 等），或由持有者先落地 config/contracts/evidence，再让 wiring 独立提交；**提交后**才能谈 P0-1 CLOSED |
| GAP-2 | BLOCKER | operation_id 线程化无生产效果：operations 表实测 **0 行**；GET /operations/{id} 对任意合法 id 返回 404，认证后 200 全状态机未出现 | P0-1 "一个真实 HTTP 请求产生 operation 并全程可见"未达成；AuditBundle 重建（P0-11）前置缺失 | wiring 提交 + 一个真实业务 HTTP 请求真正落 operations 行 + 回放验证 200 |
| GAP-3 | MAJOR | 六条完成定义 ②④ FAIL、① FAIL(committed)、⑤ 超范围 | P0-1 不能标 CLOSED，只能保持 PARTIAL/IMPLEMENTED_NOT_WIRED | 按 P0-1→P0-2→…→P0-11 串行链继续；wiring 落地后独立审计复验 |
| GAP-4 | INFO | python3 指向损坏 msys 解释器（_hashlib init error），e2e 须用 python 3.14 解释器 | 仅运行环境噪音，不影响结论（已记录真实重跑命令） | 不动 |

## 6. 结论（二元，fail-closed）
**FAIL —— P0-1 未 CLOSED；FIX-P0-1b 的 wiring 核验不通过。**

依据：
- 审计被 RE-POINT 到 FIX-P0-1b 的 **wiring**，而 wiring（路由/handler/main/operation_id 线程化）**全量只在未提交工作区**，commit 历史与任何分支（含 --all）中都不存在独立 wiring 提交（复验点 2 FAIL）。
- 真实 HTTP 认证后 200 未出现（404），operations 表 0 行（复验点 4 FAIL）；P0-1 六条完成定义 ①(committed)/②/④ FAIL（复验点 7）。
- 通过的项（复验点 1/3/5/6）均为前置或基础能力（svc 包提交、build、e2e 回归、七件套/checksums），不构成 P0-1 CLOSED。
- fail-closed：不能以"未提交工作区"作为验收依据；无独立 wiring 提交 → 无 P0-1 CLOSED → 下游据此不解锁 P0-1 相关的生产性 wiring 声明。

## 7. 审计不变性声明
- 本审计仅执行只读核对 + 任务卡 body 明示授权的正式命令独立重跑（git rev-parse/log/show/status、go build、python e2e、Invoke-WebRequest vs 运行栈、Get-FileHash、docker ps 只读观察、docker exec 只读 SELECT/SHOW）。
- 未修改任何业务代码 / 迁移文件 / 配置 / 测试参数；未执行任何 git 写操作（无 commit/stage/reset/checkout/stash/worktree add）；未启动/停止/改动任何容器（仅直连已在运行的栈与只读 DB 查询）。
- 唯一落盘：新建 evidence/v29/v292-p0-fix-audit/20260808-215251/audit-report.md（证据文档整理）。未改写 evidence/archive/**，未改写历史 final-report。
- 未创建 hermes-verify-* 或任何临时验证脚本；e2e 用正式 tools/e2e_no_vehicle_test.py。
- 只读 DB 查询只连 aegisdrive（运行栈主库）的 SELECT/SHOW，未做任何写/改。临时 build 快照目录（%TEMP%\audit-cab、audit-head-build-*）已清理。
