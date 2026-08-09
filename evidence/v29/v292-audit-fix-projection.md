# AegisTrust V2.9.2 audit-FIX-PROJECTION — 安全审计报告（FIND-1 复验）

> 日期: 2026-08-08 | 任务: t_19fdce2aefd2d | 角色: auditor | 分支: main @ d9743da
> 模式: 只读审计 + 正式测试重跑（未改任何代码 / 无 git 写操作 / 未启动容器）

## 0. 核对起点声明

- 授权门禁: kanban 卡 t_19fdce2aefd2d（team-lead 指派 auditor）显式授权：读 FIX-PROJECTION-01 七件套
  + git diff、重跑端到端（事件->投影->查询）、rg 核查生产调用方，结论写 `evidence/v29/v292-audit-fix-projection.md`。
  与 AegisTrust V2.9.2 ROADMAP 一致：FIX-PROJECTION-01 done → audit → PASS 后 team-lead 放行 WP-FEEDBACK。
  硬边界: 只读，禁止注水 PASS。
- 范围来源: 卡 body（三点）+ 父卡 t_19fdce2aefa2c（FIX-PROJECTION-01 范围）+ commit a7aeda1/d9743da diff
  + evidence/v29/v292-fix-projection/20260808-070450/ 七件套。无凭阶段名猜测。
- 上一轮验收: audit-PROJECTION t_19fdca148d726（v292-audit-projection-report.md，FIND-1..FIND-4 + INFO）。
- 状态语义: 本卡只复验 FIND-1（MAJOR）关闭；FIND-2/3/4 已在上轮报告记录，不属本卡消除范围。

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支: main; HEAD: d9743da = FIX-PROJECTION-01 evidence commit（含 impl a7aeda1 + evidence d9743da）。
- 提交链: d9743da (FIX evidence) ← a7aeda1 (FIX impl 投影生产接线) ← c0f6177 (WP-PROJECTION) — 父子连续，scope 干净。
- diff c0f6177..d9743da: 12 源文件（cmd/projection-worker/main.go + internal/projectioningest/* 5 生产/测试 +
  internal/config/projection.go + config.go/projector.go/projection_unit_test.go）+ 20 证据文件；纯新增为主（1 处删改
  为 projector.go fold 语句），无回滚/改写历史。
- 工作区: 9617 条未提交（含大量 pre-existing 删除/修改，与审计起点一致）；projection/projectioningest/cmd/
  config 相关路径无新增脏改动（git status --porcelain 该 scope 下为空）。审计过程未修改任何受跟踪文件。

## 2. 证据文档清单（evidence/v29/v292-fix-projection/20260808-070450/）

| 文件 | 角色 | 置信度 | 独立核对 |
|---|---|---|---|
| final-report.md | 自述完成报告 | 与代码/实测三方印证 | checksum 匹配 |
| manifest.json | 验收裁决汇总（status=PASS, PRODUCTION-WIRED） | 与重跑复现一致 | checksum 匹配 |
| commands.txt / source.json / environment.json / timestamp.txt | 命令/变更/环境 | 原样执行 | checksum 匹配 |
| checksums.sha256 | 完整性 | 20/20 内容文件重算匹配，0 mismatch；无 FIND-3 式自引用噪声 | 独立重算 |
| stdout/01..10 | build/vet/unit/integration/migration/daemon 输出 | 与重跑逐字节可比 | 07 展示了缺陷原始复现，09 展示了修复后成功 |
| artifacts/projection-worker.exe | daemon 二进制 | 大小 10379264 与实测重建一致 | checksum 行与磁盘文件一致 |

## 3. 逐项核对（audit 卡三点）

### 3.1 读七件套 + git diff —— DONE
- 七件套核心文件全读；git diff（c0f6177..d9743da）与 source.json changed_paths 逐项一致。
- 20/20 checksum 重算匹配，evidence 完整。

### 3.2 重跑端到端（事件->投影->查询）+ rg 生产调用方 —— 全 PASS，fresh 复现
- rg（本机复跑，非仅读 final-report 声称）:
  - 非测试文件 import internal/projection 恰好 4 个: cmd/projection-worker/main.go:17、
    internal/projectioningest/{ingestor.go,query.go,source.go}（:36/:12/:11）。
  - 生产调用点: main.go:67 `projection.NewProjector(db)`；ingestor.go:163 `i.proj.Project(ctx,e)`；
    query.go:92 `s.proj.ReadDerivedState(...)`。三个声称行号全核对一致。
  - `*projection.Projector` 满足 `projectioningest.Projector` 接口：Project 于 projector.go:56、
    ReadDerivedState 于 domains.go:118，签名完全匹配 → 编译期真实接线（非 stub）。
- 正式命令重跑（对 aegisdrive-rm2-mysql，Go 1.24.13）:
  - `go build ./...` exit 0；`go vet ./...` exit 0。
  - 单元（无 DB，-count=1）: chain 2.34s / projection 0.99s / projectioningest 1.43s 全 ok。
    含 TestEventID_CompactDeterministic（断言 EventID 恰 64 hex、确定性、可重算 sha256(idempotencyKey)）。
  - real-DB 集成（-tags=integration，分包运行避免共享库串扰）:
    - `TestProjection_` 4/4 PASS；TestProjection_IngestThenRebuild projected=9 inbox=9
      fp=0xf68ecf...22b2c、DELETE->replay 等价、业务查询恢复——指纹与审计基线一致。
    - `TestProjectionWire_ProductionIngressAndQuery` PASS: ingress projected=5, pass2 duplicates=5,
      query v2x=HIGH + foundation=KERI_VERIFIED（真实 Ingestor + QueryServer 生产边界，非 stub）。
  - canonical up76 real-DB: `TestUp76RealDB` PASS（全链 1..76 真实 DDL，v27.4s）。
  - 生产 daemon E2E（本审计独立构建 .exe 后 once 模式实跑，对 canonical schema + 归档 fixture）:
    `pass=1 projected=5 duplicates=0 events=5 cursor_block=17` → `projection-worker stopped`（干净退出，无挂起）。
    实测二进制大小 10379264 与证据 artifact 完全一致。
  - 真实 MySQL 投影行（docker exec 直查，非读叙述）:
    inbox=5；foundation=1；legitimacy=1；v2x=2；evidence=1；chain_projection_state=3。
    foundation/legitimacy/v2x 的 event_id LENGTH 全 = 64 — 落在 canonical VARCHAR(64) 列（up68/69/72），
    无 "Data too long"、无截断。

### 3.3 FIND-1 核心判据（生产接线不可复现 → 已消除）
- 上轮 FIND-1 断言 `internal/projection` 无任何非测试调用方（无 import、NewProjector 仅包内+测试、
  ReadDerivedState 仅包内）。现：4 个非测试 import + main.go:67 NewProjector + ingestor.go:163 Project +
  query.go:92 ReadDerivedState，皆真实生产调用（编译期接口匹配）。
- 生产 daemon（cmd/projection-worker）同时拥有 INGRESS（projectioningest.Ingestor 消费权威 finalized 事件
  → 幂等 inbox → 域 projector → MySQL 读模型）与 QUERY（QueryServer HTTP GET /projection/state）。
- 实测证明：归档权威证据 → 真实投影 → 真实 MySQL 落库行（5 事件 7 行跨 5 事件表）→ 可查询。
  FIND-1 的"消除：后续 WP 提供生产 ingress/query 接线"已由本卡交付并 fresh 复现。

## 4. 迁移链完整性

- 无新增迁移（投影 schema 复用已 A1 登记的 up76；grep 确认无新 version 分配、无占用预留位）。
- canonical up76 real-DB 全链 1..76 可执行（含 foundation/legitimacy/v2x event_id=VARCHAR(64) 的
  up68/69/72，与 up76 IF NOT EXISTS no-op 兼容）— fresh 重跑 PASS。

## 5. 缺陷 / 观察清单

- [FIND-1] MAJOR（本卡目标）— 关闭。生产接线不可复现已消除：4 个非测试调用方 + daemon INGRESS/QUERY
  端到端可复现（事件->投影->查询），real-DB 行 + 64 位 event_id 独立核验。判定：CLOSED。
- [PROD-DEFECT] MAJOR（本卡一并修复并复验）— event_id VARCHAR(64) 溢出的真实缺陷：
  证据 stdout/07_daemon_stdout.txt 保留了原始 `Error 1406 Data too long for column 'event_id'` 复现；
  修复后 stdout/09 + 本审计重跑 `projected=5` 成功，事件表 event_id 全 = 64（VARCHAR(64) 适配）。
  EventID=hex(sha256(idempotencyKey)) 可重算（TestEventID_CompactDeterministic + 源码 projector.go:87 双重印证）。
- [OBS-1] INFO（测试硬化缺口，非生产缺陷）— wiring_integration_test.go 的 bootstrapWireSchema 全部事件表用
  `event_id VARCHAR(128)`，与 canonical（foundation/legitimacy/v2x=VARCHAR(64)）不一致；该测试即使回退 EventID
  修复也能通过（128 能装 94 字符键），故它不是 VARCHAR(64) 约束的回归守卫。真正守卫为
  TestEventID_CompactDeterministic（64 hex/hash 断言）+ canonical daemon E2E。final-report §3 已如实承认此
  "VARCHAR(128) 镜像掩盖" 历史不匹配，非隐瞒。建议后续 hardening：wiring 测试 DDL 改 canonical 列宽。
- [OBS-2] INFO（如实披露，非注水）— live Besu eth_getLogs+QBFT 终局路径已接线+编译，但 log router 为
  部署方 stub（main.go 注释+manifest honest_limits 如实注明），本环境无 live Besu，以归档 fixture 验证折叠/查询
  真实落库。与上轮 audit-PROJECTION 接受的口径一致。
- [OBS-3] INFO（构建可复现性）— 本审计 fresh 构建二进制校验和(988a41…) 与证据 artifact(73e8b9…) 不同
  （Go 构建 ID/版本戳随构建变化），但大小 10379264 与 artifact 完全一致；artifact 自身 checksum 行与磁盘文件
  匹配。非证据篡改，Go 二进制 byte 不可复现属预期。
- [OBS-4] INFO — FIND-1 原 ① 子点（4 个 in-memory Store 文件不存在）核实：这些文件仍不存在；本卡未声称新增
  它们，而是以 MySQL 读模型 + QueryServer 作为生产查询路径（quote query.go："the same read the previously
  in-memory stores provided, now in MySQL"）。FIND-1 核心（无生产入口）已消除；① 之"替换 in-memory"表述
  被 MySQL 数据面实现取代，不阻塞关闭。

## 6. 结论

**PASS（FIND-1 CLOSED）**

- 生产接线（ingress + query）在本审计中从零重跑全部复现：rg 调用方齐全、build/vet/unit 绿、
  real-DB 集成（projection 4/4 + wiring 1/1，指纹 0xf68ecf...22b2c 与基线一致）、canonical up76 全链、
  生产 daemon once 模式 `projected=5 → stopped` 干净退出、真实 MySQL 投影行（inbox=5, foundation=1,
  legitimacy=1, v2x=2, evidence=1, cps=3）且 event_id LENGTH=64 适配 VARCHAR(64)。
- FIND-1（MAJOR，生产接线不可复现）判定关闭。OBS-1..4 均为 INFO，不构成解锁阻塞。
- 依卡 body：PASS 后 team-lead/supervisor 可放行 WP-FEEDBACK（t_19fdca148d727）。

## 7. 审计不变性声明

- 未修改任何代码/迁移/配置/测试参数；未做任何 git 写操作（无 commit/push/reset/checkout/branch）。
- 未启动/停止任何容器；复用了已在运行的 aegisdrive-rm2-mysql（Up 29h healthy），按 commands.txt 正式命令
  跑 official 集成/迁移测试（测试自会 drop/recreate 投影表——属预期行为）。
- 审计仅创建 4 个临时文件（.exe/.out/.err/.sql）用于重建 daemon 与库探针，均已删除；
  工作区 9617 条状态与审计起点一致，无新增脏改动。
- 结论基于: 本机 fresh go build/vet/test + daemon 实跑 + docker exec 直查 MySQL + commit diff + 20/20
  checksum 重算 + 逐行源码核对（projector.go:56/domains.go:118/inbox.go:28/ingestor.go:163/query.go:92/
  main.go:67），均可由独立审计员复现。