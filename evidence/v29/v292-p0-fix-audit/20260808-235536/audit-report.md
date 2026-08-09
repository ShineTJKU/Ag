# AegisDrive ISE-R audit-FIX-P0-1c 复验安全审计报告 — P0-1 wiring 独立提交核验
> 日期 2026-08-08 23:56+0800 | 任务 t_4f56a07f" audit-FIX-P0-1c 复验（FIX-P0-1c 的独立复验，父卡 t_e414cff3 FIX-P0-1e） | 角色 auditor | 分支 main (HEAD 06dc98f) | 模式 只读核对 + 卡 body 授权正式命令重跑

## 0. 核对起点声明
- 起点文档（受控）：docs/project-history/2026-08-08_v292_closure_plan.md（P0 六条完成定义）、docs/project-history/2026-08-08_v292_p0_implementation.md（P0-1 规格 + D8）、evidence/v29/v292-p0-fix-audit/20260808-215251/audit-report.md（上轮 GAP-1/GAP-2/GAP-3/GAP-4）。
- 上轮结论：FAIL（GAP-1 BLOCKER=wiring 全量未提交；GAP-2 BLOCKER=operations 表 0 行、GET /operations 404；GAP-3 MAJOR=六条完成定义 ②④ FAIL）。
- 授权状态：NEXT DEVELOPMENT AUTHORIZATION 由 supervisor 于父卡 t_e414cff3 批准落地 wiring 提交（FIX-P0-1e）；本审计只读核对 + 卡 body 明示授权的正式命令重跑。
- 复验目标：GAP-1/GAP-2 是否消除（wiring 独立提交存在 + operations 真实落行 + GET 200 状态机）。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 main = origin/main +87 以上（并行多 P0 卡在推进，HEAD 在本审计期间从 f0a795a → 9fb4808 → 06dc98f 持续前移，属并行工作，非本文档变更）。
- P0-1 wiring 独立提交：**9fc30bf** feat(cloud-api): P0-1 HTTP wiring commit (GET /operations + operation_id threading)。
  - 提交作者 2026-08-08 22:43 +0800；父提交 0bfea60（P0-5 docs）；单父、线性。
  - 9fc30bf 是当前 HEAD 的祖先（git merge-base --is-ancestor → exit 0）。
  - 9fc30bf 之后至今：**没有任何后续提交改动** operations.go/ops.go/ops_aggregation.go/digital_key_ops.go/v2x_ops.go/router.go/evidence.go/config.go/models.go/evidencesvc/service.go/main.go（git log 9fc30bf..HEAD -- 11 文件 → 空）。
- 工作区（目标文件核对）：operations.go/ops.go/ops_aggregation.go/digital_key_ops.go/v2x_ops.go/main.go/router.go/evidence.go/config.go/models.go **均 clean（已提交，不再 ??）**。evidence/…/models.go 无 M。
- **异常**：apps/cloud-api-go/internal/application/evidencesvc/service.go 工作树为 M（未提交）。diff 内容 = 该文件的 **Merkle-only 重构**（移除 batch_root / is_legacy_merkle / BatchRoot / IsLegacyBatch，对应 up45 语义）。**该 M 不在 9fc30bf 内**（9fc30bf 对 service.go 仅加 operation_id 列，M2 拆分干净）；此 M 是其他 WP（Merkle-only/up45）的存量工作树遗留，不属于 P0-1 wiring，本审计不判定其归属，仅记录。

## 2. 证据文档清单
| 证据 | 角色 | 置信度 |
|---|---|---|
| docs/project-history/2026-08-08_v292_closure_plan.md / _p0_implementation.md | P0 范围/完成定义权威源 | 高（受控） |
| evidence/v29/v292-p0-fix-audit/20260808-215251/audit-report.md | 上轮基线（GAP-1/2/3/4） | 高（已复核） |
| git log/show/status/merge-base 输出 | 提交链原始证据 | 高（命令输出） |
| 本审计独立重跑：git archive HEAD + go build ./...、python tools/e2e_no_vehicle_test.py、真实 HTTP GET /operations、docker exec 只读 SELECT、Get-FileHash | 本审计标注 | 高 |
| evidence/v29/v292-p0-fix/20260808-222958/checksums.sha256 | FIX-P0-1d 七件套校验 | 中（本审计独立重算） |

## 3. 逐项核对（任务卡 9 复验点）
| # | 复验点 | 判定 | 证据 |
|---|---|---|---|
| 1 | git log --all -- handlers/operations.go 非空（独立 wiring 提交存在） | **PASS** | git log --all → 9fc30bf（唯一）；9fc30bf 是 HEAD 祖先 |
| 2 | git show 提交范围清洁：仅 ALLOWED，无 sweep | **PASS** | git show 9fc30bf --name-status：16 文件全部在 apps/cloud-api-go 内（main/config/besu-contracts/models/evidencesvc/handlers/router），无迁移/无公共契约/无无关重构带入。M2 evidencesvc 仅 operation_id 列（diff 核对）；Merkle-only 重构（batch_root 移除）**未进入**提交 |
| 3 | git status 目标文件不再 ??；main/router/evidence/config diff 已入库 | **PASS** | 9 个目标文件（ops 五件套 + main/router/evidence/config）+ models.go 均 clean；仅 evidencesvc/service.go 为 M（Merkle-only 存量 WIP，非 wiring） |
| 4 | go build ./... exit=0（HEAD 快照，git archive 非工作区） | **PASS** | %TEMP% 隔离：git archive --format=zip HEAD apps/cloud-api-go → Expand-Archive → go build ./... **EXIT=0**（编译闭包完整，不依赖工作树 WIP） |
| 5 | 真实 HTTP GET /operations/{id}: 认证后 200 完整状态机 | **FAIL** | 运行栈直连（aegisdrive-cloud-api 8000, image 15:51 UTC/23:51+0800 已含 9fc30bf）：认证后对合法 64-hex id → **404**（NOT_FOUND / operation_id not found）；无 token → **401**。操作表空 → 任何合法 id 均 404，**200 全状态机未出现** |
| 6 | operations 表 COUNT > 0（真实业务请求产生） | **FAIL** | docker exec aegisdrive-mysql（aegisdrive_app）：**op_count=0**；evidence_events 中 operation_id IS NOT NULL = 0。无任何真实业务请求落 operations 行 |
| 7 | tools/e2e_no_vehicle_test.py 独立重跑 PASS=19/0 | **PASS** | 本审计重跑（python 3.14.0）→ **PASS=19 FAIL=0 EXIT=0**，连真实运行栈 |
| 8 | evidence 七件套 + checksums.sha256 可验证（Get-FileHash） | **PASS(部分)** | 20260808-222958（FIX-P0-1d BLOCKED 七件套）checksums **7/7 校验 PASS（0 mismatch/0 missing）**。**但 wiring 落地卡 FIX-P0-1e（commit 9fc30bf）未归档独立七件套**（见 GAP-5） |
| 9 | P0-1 完成定义六条逐条判定 | **FAIL(①④⑤)** | 见下 |

## 4. P0-1 完成定义六条判定（closure_plan.md）
| # | 六条 | 判定 | 证据 |
|---|---|---|---|
| ① 正式生产入口 | **PASS(committed)** | 9fc30bf 已提交：router.go GET /operations/{operation_id} + main.go operationsSvc 接线 + operations.go 处理器，HEAD 快照编译通过 |
| ② 非 test 完整 production call chain | **PASS(committed)** | evidence.go: PostEvidenceEvent 调 OperationSvc.Create/Transition 线程化 operation_id（已提交）；evidencesvc.PostEvent 持久化 operation_id 列（已提交） |
| ③ 真实 MySQL/Besu/Redis | PASS | operations 表真实建表已迁（up77）；e2e/HTTP 走真实运行栈 |
| ④ operation_id 从入口贯穿到**终局** | **FAIL** | operations 表 **0 行**；evidence_events.operation_id 非空=0。无真实业务请求走完 REQUESTED→EVIDENCED 全程，operation_id 贯穿无生产印证 |
| ⑤ Settlement 改变下一次 Authorization 实际读取的状态 | **NOT_IN_P0-1_SCOPE**（P0-2..P0-4 承接） | 本卡零生产 settlement 反馈；未判定 |
| ⑥ 独立 E2E evidence 可复现 | PASS | 本审计独立重跑 PASS=19/0 |

## 5. 缺口列表
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| GAP-1(原始) | BLOCKER→**已消除** | wiring 全量未提交 | P0-1 判据①/②在 commit 历史缺失 | 9fc30bf 独立提交落地；HEAD 快照编译 EXIT=0；11 目标文件 clean。**消除确认** |
| GAP-2(原始) | BLOCKER→**部分消除** | operations 表 0 行、GET 404 | operation_id 贯穿无生产效果，AuditBundle 重建前置缺失 | wiring 已提交；**但仍无真实业务 HTTP 请求落 operations 行**（op_count=0），GET 仍 404。运行时效果未达 |
| GAP-5(新) | MAJOR | wiring 落地卡 FIX-P0-1e 未归档独立七件套 evidence（无 checksums.sha256/final-report 记录 9fc30bf 的运行验证） | 9fc30bf 的验证证据缺失，独立重放只能靠审计补跑 | supervisor 补 FIX-P0-1e 七件套，或由后续审计移交证据 |
| GAP-6(新) | MINOR | evidencesvc/service.go 工作树 M（Merkle-only 重构，up45 语义）与 P0-1 wiring 文件同路径 | 工作树不洁；若被误 clean/checkout 会牵连服务层 | 归口给 Merkle-only/up45 相关 WP 自行提交；与本卡无关 |

## 6. 结论（二元，fail-closed）
**FAIL（需人工复核）——P0-1 六条中 ① ② 已由 wiring 独立提交转 PASS；③ ⑥ PASS；但 ④（operation_id 生产贯穿）仍 FAIL，GAP-2 仅部分消除。**

依据：
- wiring 独立提交 9fc30bf 已落地并通过 HEAD 快照编译（复验点 1/2/3/4 PASS），GAP-1（BLOCKER）消除。
- 但运行时核心判据 ④ 未达成：operations 表 **0 行**、evidence_events.operation_id 非空 0（复验点 6 FAIL）；因此 GET /operations 对任何合法 id 均 **404**，认证后 200 完整状态机**从未出现**（复验点 5 FAIL）。
- e2e 19/0 独立可复现（复验点 7 PASS）；checksums 对既有 222958 七件套校验 PASS，但 wiring 卡自身无七件套归档（GAP-5）。
- fail-closed：不能宣称 P0-1 六条全闭环。wiring 已不再阻塞，但"一个真实 HTTP 业务请求产生 operation 并全程可见 + GET 200"仍未达成 → P0-1 **NOT CLOSED**，需 supervisor 让一条真实业务链路（如 evidence POST 走 Create→EVIDENCED）落 operations 行后复测，或明确判定交给 P0-9/P0-10/P0-11。

## 7. 审计不变性声明
- 本审计仅执行只读核对 + 卡 body 明示授权的正式命令重跑（git rev-parse/log/show/status/merge-base、git archive、go build、python e2e、Invoke-WebRequest/Invoke-RestMethod vs 运行栈、docker exec 只读 SELECT/SHOW、Get-FileHash）。
- 未修改任何业务代码 / 迁移文件 / 配置 / 测试参数；未执行任何 git 写操作（无 commit/stage/reset/checkout/stash/worktree add）。
- 未启动/停止/改动任何 docker 容器（仅直连已在运行的栈 + 只读 SELECT）。运行栈 image（aegisdrive-cloud-api-go:latest, 15:51 UTC）本审计未重建，仅观察。
- 唯一落盘：evidence/v29/v292-p0-fix-audit/20260808-235536/audit-report.md（证据文档整理）。未改写 evidence/archive/**、未改写既有 final-report/checksums。
- 未创建 hermes-verify-* 或任何临时验证脚本；e2e 用正式 tools/e2e_no_vehicle_test.py；HEAD 快照用 git archive 隔离（%TEMP% 一次性目录，未入库）。
- 只读 DB 查询仅 aegisdrive（运行栈主库）SELECT/SHOW，未做任何写/改。临时快照目录（%TEMP%\audit-p01c-*）为审计隔离使用，未入库。
- 本报告不构成对并行 P0-7/P0-8/P0-9 各卡的判定。
