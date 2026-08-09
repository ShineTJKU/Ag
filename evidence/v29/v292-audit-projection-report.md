# AegisTrust V2.9.2 audit-PROJECTION — 安全审计报告

> 日期: 2026-08-07 | 任务: t_19fdca148d726 | 角色: auditor | 分支: main @ c0f6177
> 模式: 只读审计 + 正式测试重跑（未改任何代码 / 无 git 写操作 / 未启动容器）

## 0. 核对起点声明

- 授权门禁: kanban 卡 t_19fdca148d726（team-lead 创建，assignee=auditor）显式授权只读审计
  + 正式测试重跑，报告写 `evidence/v29/v292-audit-projection-report.md`。NEXT DEVELOPMENT AUTHORIZATION=NONE
  （仅审计，不实现）。与 AegisTrust V2.9.2 ROADMAP 一致：WP-PROJECTION done → audit → WP-FEEDBACK（待解锁）。
- 范围来源: 卡 body（audit-PROJECTION 四点）+ 父卡 t_19fdca148d725（WP-PROJECTION 范围）+ commit c0f6177
  diff + evidence/v29/v292-projection/20260807-230707/ 七件套。无凭阶段名猜测。
- 上一轮验收: v29 板 G5 之前的全链路函数级验收 t_19fdb623b4c21. audit-WIRING t_19fdca148d724（v292-audit-wiring-report.md）。
- 状态语义: PASS/FAIL/BLOCKED/NOT_IMPLEMENTED/NOT_VERIFIED/PARTIAL（SOP §3），禁止注水。

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支: main; HEAD: c0f61778dae8731629dfdde4f40fc248863748f6 = WP-PROJECTION G4 commit（与被审计目标一致）。
- 提交链: c0f6177 (WP-PROJECTION) ← c174e81 (WIRING evidence) ← 6ce7b96 (WIRING impl) — 父子连续，scope 干净。
- 提交内容: 24 文件 +2219 行，纯新增（0 外部删除），无回滚/改写历史；与 source.json changed_paths 一致。
- 工作区: 9613 条未提交（含大量 pre-existing 删除/修改，如 .tmp_research_paper_writing_skills、.codebuddy
  及各文件 LF→CRLF）。PROJECTION/chain/migrations 相关路径除 pre-existing `verify_onchain_test.go`
  （mtime 2026-07-04 初始上传，非本卡）外无新增脏改动。审计过程未触碰任何文件。

## 2. 证据文档清单（evidence/v29/v292-projection/20260807-230707/）

| 文件 | 角色 | 置信度 |
|---|---|---|
| final-report.md | 自述完成报告 | 与代码/测试三方印证 |
| manifest.json | 验收裁决汇总 | 测试重跑复现一致 |
| commands.txt | 正式命令（非 hermes-verify-*） | 原样执行 |
| stdout/00/01/03 | 单元/集成/迁移输出 | 重跑可比 |
| stdout/02_api_build.txt | API 构建输出 | ⚠ 空文件(2B)，GAP（见 FIND-4） |
| environment.json/txt | 环境 | Go 1.24.13 + RM2 测试 MySQL |
| source.json / timestamp.txt | 变更清单 | 与提交一致 |
| checksums.sha256 | 完整性 | 11/12 内容文件匹配；自引用行 GAP（见 FIND-3） |
| governance-preapprovals.md | up76 A1 登记 | 存在且语义正确 |

## 3. 逐项核对（audit 卡四点）

### 3.1 读 WP-PROJECTION evidence 七件套 + git diff —— DONE
- 七件套核心完整性文件全读；git diff（commit 范围）与 final-report §1 表逐行一致。
- 七件套中 stderr/、artifacts/ 目录未建（前序 v29 WP 同样未建，属既有门禁口径；非本卡新增偏差）。

### 3.2 重跑正式测试（含 DELETE→replay→reconstruct）—— 全 PASS，fresh 复现
- 单元（无 DB，-count=1）: `go test ./internal/chain/ ./internal/projection/` → ok ×2, exit 0。
  实测与 manifest 的 chain 5 passing + projection unit 6 passing 一致。
- real-DB 集成（-tags=integration -run TestProjection, -count=1, 对 aegisdrive-rm2-mysql）→ 4/4 PASS:
  TestProjection_IngestThenRebuild（projected=9 inbox=9 fp=0xf68ecf…22b2c domainRows=9，
  DELETE→replay row/fingerprint equivalent, business query recovered）
  TestProjection_RejectsNonFinalized / _RejectsIncompleteIdempotencyKey / _UnknownDomainRejected。
- up76 迁移 real-DB（-count=1）→ PASS（全链 1..76 真实 DDL，up76 applied，v 23.93s）。
- 断言真实性（非仅 log）: 集成测试 RunTest 段逐行核对，Phase1-4 均有 t.Fatalf 硬断言
  （inbox 单次收货、游标=11、fpBefore==fpAfter、domainRowsBefore==domainRowsAfter、重建后业务查询恢复 KERI_VERIFIED/HIGH）。

### 3.3 核对点 1：7 个 projector 存在且真实消费
- 通过。event.go `AllDomains` = foundation/legitimacy/digitalkey/ota/v2x/evidence/transition（7 域）。
- projector.go `domainTable` 映射 7 个 `*_chain_events` 读模型表 + `chainEventsByDomain` 7 表。
- `Project()` 是唯一写路径：非终局拒（fail-closed）→ inbox INSERT IGNORE → fold 写 7 域表 + foldDerived
  写 chain_projection_state。真实消费（插行 + 游标推进到域内最高终局块）。
- ⚠ 局限（FIND-1）: “真实消费”仅存在于包内/集成测试；`internal/projection` 无任何生产入口调用
  （全仓库非测试文件无 import），无生产消费方调用 `NewProjector().Project()` 或 `ReadDerivedState()`。

### 3.4 核对点 2：幂等键正确
- 通过。inbox.go `IdempotencyKey` = fmt("%d|%s|%s|%d|%s", ChainID, ContractAddress, TransactionHash,
  LogIndex, EventSignature) —— 五字段与 §96.2/卡一致。DDL up76: PRIMARY KEY(idempotency_key) +
  UNIQUE uq_cei_idemkey(5 字段) 双重复用，INSERT IGNORE 幂等。重建重放同事件为 no-op（测试 Phase2 断言 ok==false）。
- 完整性守卫：缺任一 key 分量拒绝（_RejectsIncompleteIdempotencyKey PASS）；非终局拒绝。

### 3.5 核对点 3：MySQL 未成为权威源（只投影）
- 通过。PROJECTION 之外无对 `chain_projection_state`/`*_chain_events`/`chain_event_inbox` 的表写
  （`resilience/recovery.go` 仅 `StageChainEventInbox`/`StageProjectionRebuild` 常量名，无表写；该文件属
  ISE-R 早期 commit d732fd7 非本卡）。MySQL 每行均由 accepted 终局链事件折叠而来。
- 但（并入 FIND-1）: 因无生产读消费者，这个只投影约束当前只在库/测试语义内成立，未在生产数据面落地。

## 4. 迁移链完整性

- migrations.go 共 72 项: 1..59 ∪ 64..76。预留位 60、61、62 未占用；63 未被复用。up76 追加在末尾，符合
  迁移编号治理（GOV1 / A1 登记存在，语义正确）。fresh up76 real-DB 测试确认 1..76 全链可真实执行、幂等。
- `foundation/legitimacy/v2x_chain_events` 已有 up68/up69/up72，up76 以 IF NOT EXISTS no-op 兼容；本卡新增
  dkv29/ota/evidence/transition 事件表 —— 7 域事件读模型齐全。

## 5. 缺陷清单

- [FIND-1] MAJOR — 生产接线不可复现。`internal/projection` 无任何非测试调用方（无 import、NewProjector
  仅包内+测试引用、ReadDerivedState 仅包内）；final-report 与父卡声称“作为生产替代的接线实现”，但
  ① 所述 4 个内存 Store 文件（identityfoundation store.go / digitalkeyv29 memory.go / legitimacy store.go /
  v2xclosure store.go）在仓库不存在，无法独立验证“替换”；② 无生产入口把终局链事件喂入投影或读取读模型。
  影响: G4“生产替换接线” 主张 > 现有事实；下游 G-V292-E2E 若依赖生产投影查询将接空。
  消除: 后续 WP 提供生产 ingress/query 接线（或在本卡结论中把状态降为库级 REAL-DB + NOT-PRODUCTION-WIRED）。
- [FIND-2] MINOR — G4“byte/row-equivalent”指纹只覆盖 inbox，不覆盖派生状态表与事件表内容。
  `ProjectionFingerprint` 只 hash inbox 行（代码注释声称的 per-domain fold hash 段落不存在）；测试额外用
  domainRowsBefore==domainRowsAfter 覆盖事件表行数、并用 2 个抽样 subject（KERI_VERIFIED/HIGH）覆盖派生恢复，
  但派生状态表无逐行指纹。影响: 重建后派生状态的完整等价仅抽样证明。消除: 探针加入 chain_projection_state 行 hash。
- [FIND-3] MINOR — checksums.sha256 第 1 行自引用 hash 用空文件 e3b0c442…，与实际文件(1073B)不符。
  其余 11 个内容文件全部匹配（重算通过）。影响: 证据完整性校验单行噪声；非内容损坏。
- [FIND-4] INFO — stdout/02_api_build.txt 为空(2B)，而 manifest 声称 API go build exit 0。
  API 包可编译由 up76 集成测试二进制构建成功间接佐证，但缺构建 stdout 原始凭证。
- INFO（诚实已披露）: live Besu eth_getLogs+QBFT 终局路径仅 unit（internal/chain）覆盖，未接真实 Besu——
  final-report 明确标注 UNIT-VERIFIED 非 REAL-CHAIN，非注水，接受。

## 6. 结论

**需人工复核（NOT unconditional PASS）**

- 三个 audit 核对点在“库/测试语义”内全部通过，且 fresh 重跑精确复现 evidence 的 G4-PROJECTION 3 点
  PASS（指纹 0xf68ecf…22b2c 一致，49/49 断言，0 FAIL）。
- 但 FIND-1（MAJOR）使“作为生产替代接线实现”的完成主张不可独立复现：投影是自洽、real-DB-verified 的
  独立包，而非已接线的生产能力。按质量门禁（BLOCKER/MAJOR → 卡 blocked、下游不解锁），
  **t_19fdca148d727 WP-FEEDBACK 不解锁**，留待人工裁定接线范围/状态语义。
- 若 team-lead 接受“库级 REAL-DB + 生产接线留后续 WP”的范围定义，可调整为 PASS-with-recorded-scope；
  否则需在后续 WP 补齐生产 ingress/query 接线后再 Gate。

## 7. 审计不变性声明

- 未修改任何代码/迁移/配置/测试参数；未做任何 git 写操作（无 commit/push/reset/checkout）。
- 未启动/停止任何容器。观测到 aegisdrive-rm2-mysql 已在运行（Up 21h health），复用了既有隔离测试库，
  按命令跑 official 集成/迁移测试（测试自会 drop/recreate 投影表——属该测试预期行为）。
- 工作区相对审计起点无新增脏改动（PROJECTION 相关路径干净）。
- 结论基于: fresh go test 输出 + commit diff + 逐行源码核对 + 证据重算，均可由独立审计员复现。
