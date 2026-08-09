# AegisDrive ISE-R FIX-V292-TOOLS-01/02 复验 — 安全审计报告

> 日期: 2026-08-09 06:05 (+08:00) | 任务: kanban t_6528408d (audit-FIX-V292-TOOLS-01 复验, run 128)
> 角色: auditor（独立复验，只读） | 分支: main @ HEAD b6ade6c | 模式: 只读核对 + 正式命令独立重跑 + checksums 重算
> 依据（card body + supervisor A9 RE-POINT）: 读 FIX 卡 final-report + 七件套；独立重跑 3 条 e2e；重算 checksums（先读首行定 base）；二元结论；PASS 解锁 REAUDIT2-V292

## 0. 核对起点声明
- 开工先读（rule 6）: evidence/v29/v292-fix-tools-01/20260809-052607/final-report.md（PARTIAL: A/C 消除、B 未消除）
  + evidence/v29/v292-fix-tools-02/20260809-054804/final-report.md（PARTIAL: B#3 消除、B#1 BLOCKED）
  + evidence/v29/v292-reaudit/20260809-045416/audit-report.md（NOT clean PASS; NEW-GAP-A/B/C/D 定义源，§6 逐条对照）
- DIRECT PARENT（A9 重指向）= FIX-V292-TOOLS-02 (t_f32c1d68)；FIX-V292-TOOLS-01 (t_54e8e0dc) done PARTIAL 为其前身。
- 授权: card body 明示正式命令 = 三 条 e2e 独立重跑 + checksums 重算（独立执行，可与 FIX 命令相同）；只读；不创建 hermes-verify-*。
- 硬边界自证: 本卡未改任何源文件/配置/DB 对象/容器；未执行 git 写操作；未 create/stop/start 容器（docker 仅 inspect + 生产需求 Docker daemon 已在跑）。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 main; HEAD=b6ade6c（FIX-V292-TOOLS-02 loadAnchors NULL容错 commit）。
- 提交链（整改波）: f006b1a(SETTLE-04)→…→8b87548(FIX-TOOLS-01)→672717b/53474dc(FIX-SEC-01)→b6ade6c(FIX-TOOLS-02)。
- FIX-TOOLS-02 evidence 记 git-head=53474dc；本审计 HEAD=b6ade6c 为 FIX-TOOLS-02 的代码落地 commit，二者一致链。
- 工作区既有 ~9617 行未提交（TASK-002 G1 卫生 backlog，非本卡引入）；本审计只读未触碰文件树。

## 2. 证据文档清单（各角色置信度）
| 文档 | 角色 | 独立核对 |
|---|---|---|
| v292-fix-tools-01/…/final-report.md | FIX-01(final-report) | 全读；A/C 消除、B 未消除 |
| v292-fix-tools-02/…/final-report.md | FIX-02(final-report) | 全读；B#3 消除、B#1 BLOCKED |
| v292-reaudit/…/audit-report.md | 唯一范围来源(NEW-GAP 定义) | 全读；§6 NEW-GAP-A/B/C 逐条对照 |
| checksums.sha256 (tools-01/02) | FIX 证据完整性 | Get-FileHash SHA256 重算，13/13 + 15/15 match |
| 生产 MySQL 3307 aegisdrive / QBFT 8555 / Clique 8545 | 事实源 | 只读 SELECT + live RPC + docker inspect |
| tools/e2e_{v2x,ota,p11} 三脚本 | 正式验收脚本 | 本卡全部独立重跑 + stdout 落盘 |

## 3. 逐项独立复验（本卡现场执行，全对 live 生产栈）

### 3.1 checksums 重算（先读首行定 base）
- FIX-01 checksums 首行 `stdout/ota...`（相对证据目录）→ base=evidence/v29/v292-fix-tools-01/20260809-052607；重算 match=13/13 mismatch=0。
- FIX-02 checksums 首行 `evidence/v29/v292-fix-tools-02/...`（相对仓库根）→ base=repo root；重算 match=15/15 mismatch=0。
=> 两份 FIX 七件套 sha256 全部与记录一致，无篡改/注水迹象。

### 3.2 三方交叉（源码/脚本/提交）
- git diff 53474dc..HEAD -- apps/ contractors/ packages/ internal/ tools/ = 仅 apps/cloud-api-go/internal/application/operationssvc/auditchain.go（+13/-3），
  即 FIX-V292-TOOLS-02 唯一代码改动 = loadAnchors NULL 容错（sql.NullString tx_hash → 空串；sql.NullInt64 block → 0），与 final-report §1.2 逐字一致；工作树 auditchain.go 与 HEAD 无差异。
- tools/e2e_v2x_chain_test.py 默认 AEGIS_V2X_BESU=8555（line 22）；tools 三脚本工作树与 HEAD 无差异（脚本已与提交一致）。NEW-GAP-A/C 的代码修复确已在库。
- 提交信息 b6ade6c 内容 = loadAnchors NULL容错 + A/C回归 + env drift修复，与 diff 一致。

### 3.3 NEW-GAP-A（v2x 默认 8555 → 开箱绿 15/0）— ⛔ 实时复验未达绿（FAIL=1，原因=env drift 回归）
- 独立重跑（默认, 无 env 覆盖）`python tools/e2e_v2x_chain_test.py` => **PASS=14 FAIL=1 OBS=1**（check0 /health FAIL）。
- check16（V2X evidence 真实锚定）**PASS**: tx=0xb2d50ba… block=0x3159 db_block=12633 head=0x315a finality_depth=1 ——默认 8555 修复本身生效。
- **check0 /health FAIL**（根因见 §3.6 env drift）: 默认端点修复达成，但全绿 15/0 被 /health 网关退化阻断。FIX-02 声称"env drift 修复 /health healthy"，当前实证 /health=degraded。

### 3.4 NEW-GAP-C（ota check7 grant 锚定回读非空）— ⛔ 实时复验未达绿（check7 FAIL）
- 独立重跑（AEGIS_BESU_RPC=8555）`python tools/e2e_ota_chain_test.py` => **PASS=14 FAIL=2 OBS=0**（check0 /health + check7）。
- check7 FAIL: grant 创建响应 `on_chain_status=failed`、无 tx_hash（api_v1/ota/access-grants POST, ota_extra.go:215-295 ScopeType=vehicle 时执行 ChainRegistry.GrantAccess）。
- 源码 ota_extra.go ~L264: 当 `scopeType=="vehicle"` 且 `h.ChainRegistry!=nil` 时调 GrantAccess；chainErr!=nil => onChainStatus="failed"。
- 归因: 当前 cloud-api 无法到达其链 RPC qbft-validator-1:8545（dns 解析失败，见 §3.6），GrantAccess 链调用失败 => on_chain_status=failed => check7 无 tx_hash 可回读。
  => NEW-GAP-C 的"正确链回读"修复已就位（GRANT_RPC/bounded wait/正确链），但 grant 根本未上链（write fail），check7 无法绿。

### 3.5 NEW-GAP-B（p11 produce 走生产 worker 真锚路径；禁 go 测试直写 SETTLED）— ⛔ 未消除（BLOCKED 复现）
- 独立重跑（AEGIS_P11_MYSQL_DSN=生产 DSN）`python tools/e2e_p11_auditbundle_test.py` => read 侧 1-3 全 PASS（check0 /health FAIL）；**PRODUCE FAIL rc=1**。
- go trace（本卡现场）: TestOTAE2E NORMAL/ATTACK_BINDING_REPLACED/FAILURE_RECEIPT_MISMATCH 全部
  `Error 1644 (45000): settlement SETTLED requires a genuinely ANCHORED evidence batch (D2 anchor hard rule; ref denied)`。
- 归因: internal/ota/e2e_integration_test.go 内 E2EOrchestrator 仍**直接 persistSettlementRecord(SETTLED)**（无真实 ANCHORED evidence_batches）→ up79 正确拒绝。
- **判定**: NEW-GAP-B 消除标准（produce 改用部署 settlement-feedback-worker + 真锚路径、禁 go 测试直写 SETTLED）**未达成**。
  FIX-TOOLS-01 与 FIX-TOOLS-02 两份 final-report 均自认 PARTIAL：FIX-02 §3 明确 produce 真锚路径 BLOCKED（需真实链锚定+异步 worker 时序，本会话未走通）。
  本审计独立重跑与其一致：produce 现仍被 up79 拦截，go 测试仍直写 SETTLED。

### 3.6 关联 env drift（FIX-02 声称已修，当前已回归）— 🔴 live 实证
- curl http://127.0.0.1:8000/health => `{"status":"degraded","chain":{"error":"rpc call: Post \"http://qbft-validator-1:8545\": dial tcp: lookup qbft-validator-1 on 127.0.0.11:53: no such host"}}`（存 health-check-degraded.txt）。
- docker inspect aegisdrive-cloud-api Networks => **仅 aegisdrive-net**（未附着 docker_aegisdrive-qbft-net），cloud-api 无法解析 qbft-validator-1。
- FIX-02 记录 `docker network connect docker_aegisdrive-qbft-net aegisdrive-cloud-api` 已恢复 /health healthy；当前该连接已不在（cloud-api container recreate 会 detach 手动 net connect），/health 回归 degraded。
- 该 drift 直接导致 v2x check0、ota check0、p11 check0 全 FAIL，并阻断 OTA grant 上链（check7）。

## 4. 迁移链记录完整性
- 本审计不涉及迁移/DB schema 变更；FIX-02 未取用 up81（未新增迁移），与 reaudit 记录（1..59∪64..79, 60-63 预留）一致。本卡无迁移登记问题。

## 5. 缺口列表（GAP-N；每条: 现象+影响+消除方式）
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| GAP-AUD-1 | **BLOCKER** | cloud-api 未附着 qbft-net，/health chain=degraded（no such host qbft-validator-1）| v2x/ota/p11 三条 e2e 的 check0 /health 全 FAIL；OTA grant 无法上链（检查7 失败）| 恢复 `docker network connect docker_aegisdrive-qbft-net aegisdrive-cloud-api`（FIX-02 已做过，regressed；需持久化到 compose 防 recreate 丢）|
| GAP-AUD-2 | **MAJOR** | NEW-GAP-B produce 仍被 up79 拒绝（go 测试仍直写 SETTLED；真锚 worker 路径未接通）| 完成定义#6/D8⑪⑫ OTA AuditBundle produce 链不可开箱复现 | 落实 A9 正解: produce 改用部署 settlement-feedback-worker + 真实 QBFT 锚定 + 异步结算，禁止 go 测试直写结算表（FIX-02 未完成）|
| GAP-AUD-3 | **MAJOR** | ota check7 grant on_chain_status=failed（grant 未上链）→ NEW-GAP-C 复验未绿 | grant 锚定不可复现 | 消除 GAP-AUD-1（cloud-api 恢复链可达）后重验 check7；若仍失败需查 GrantAccess 链配置 |
| GAP-AUD-4 | **MAJOR** | v2x canonical check0 /health FAIL（其余 14 PASS 含 evidence 锚定）→ NEW-GAP-A 全绿 15/0 未达成 | 开箱绿被网关退化阻断 | 消除 GAP-AUD-1 后重跑应 15/0；默认 8555 修复本身已确认生效 |

## 6. 逐条对照 reaudit §6 NEW-GAP 判定消除
| NEW-GAP | 定义缺口的消除方式 | 本审计独立判定 |
|---|---|---|
| NEW-GAP-A | e2e_v2x 默认改 8555 | ✅ 代码已落地（line22=8555, 实证默认 run 锚定 PASS）；但全绿 15/0 被 /health 退化（GAP-AUD-1）阻断 → **未达开箱全绿** |
| NEW-GAP-B | produce 改用真锚 worker 路径、禁 go 直写 SETTLED | ⛔ **未消除**：独立重跑 produce 仍 up79 1644；go 测试仍直写 SETTLED（GAP-AUD-2） |
| NEW-GAP-C | ota check7 正确链/正确表回读 | ⛔ 代码修复就位（GRANT_RPC/有界等待/正确链）但 grant 未上链（on_chain_status=failed, GAP-AUD-3）→ check7 未绿 |
| (NEW-GAP-D, FIX-SEC-01) | 非本卡范围 | FIX-V292-SEC-01 已 done（HEAD 672717b/53474dc），不在本审计重验范围 |

## 7. 结论（二元）
**FAIL（fail-closed）—— 不下钻、不解锁下游 REAUDIT2-V292**

判定依据:
1. **NEW-GAP-B 未消除**（GAP-AUD-2）: 三 e2e 中唯一"MAJOR 工具"级别的消除目标，独立重跑 produce 仍被 up79 拒绝，
   且 FIX-TOOLS-01/02 两份 final-report 均自认 PARTIAL/BLOCKED。完成定义#6/D8⑪⑫ 的 OTA AuditBundle produce 链仍不可开箱复现。
2. **两条修正测试均未全绿**: v2x=14/1、ota=14/2、p11 produce fail（read 侧 0-3 仅 1/2/3 PASS）。
3. **FAIL 根因包含一处必须人工处置的环境回归**（GAP-AUD-1）: cloud-api 自 qbft-net 脱离，/health degraded 使三条 canonical 同挂 check0，且阻断 OTA grant 上链。
4. checksums 12/12、文件提交、代码 diff 均"账实相符"——即 FIX 卡本身无注水；**失败是真实功能/环境未合拢**，不是证据造假。

说明（防止误读）: FIX-02 对 NEW-GAP-B#3（loadAnchors NULL容错消除 REBUILD500）确已代码+实跑消除且我核验代码正确、提交干净；
NEW-GAP-A/C 的"脚本默认端点/正确链回读"代码修复也确已在库。但按 card 完成标准（PASS 只在一个都不剩时给），
NEW-GAP-B 的实跑绿（produce 走真锚 worker 路径）在 FIX-02 未完成、本审计独立重跑也未达成——故二元结论 FAIL。

## 8. 审计不变性声明
- 全程只读核对 + 正式命令独立重跑（git read-only / pymysql-ish 只读 SELECT / live RPC / docker inspect / 仓库 e2e 脚本）。
- 唯一新增落盘 = evidence/v29/v292-fix-tools-01-audit/20260809-060500/（本报告 + 七件套 + 三 e2e stdout + /health + docker inspect）。
- 未修改任何源码/迁移/配置/测试/合约/DB 对象；未执行任何 git 写操作（无 add/commit/push/reset/checkout/stash/clean）。
- 未启动/停止任何容器（docker exec 仅对既有 aegisdrive-mysql 只读 SELECT / inspect）；未新增/删除 DB 数据（e2e 按脚本自身语义写测试链数据，非 hermes-verify-*）。
- 未创建 hermes-verify-* 及任何常驻临时脚本。
- 本报告所有 DB 值/链上值/脚本输出均来自本卡现场直接读取，可由独立审计员按 commands.txt 复现。
