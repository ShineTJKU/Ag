# AegisTrust V2.9.2 audit-FIX-OTA-E2E — GAP-1 关闭复验（安全审计）

> 日期: 2026-08-08 | 任务: t_4bd15acf | 角色: auditor | 分支: main @ c9bc0c1
> 模式: 只读审计 + 正式测试独立复现（未改代码 / 无 git 写操作 / 未启动或停止容器）
> 审计对象: FIX-OTA-E2E-01 (父卡 t_66f55742, commit adb5e44 + 证据 commit c9bc0c1)
> 审计目标: 独立复验原审计报告 (v292-audit-ota-e2e-report.md §5) GAP-1 (MAJOR) 是否关闭

## 0. 核对起点声明

- 授权门禁: kanban 卡 t_4bd15acf (supervisor 指派 auditor) 显式授权: 读 FIX-OTA-E2E-01
  evidence 七件套 + git diff + 原审计报告、独立复现 (只读, -count=1, real MySQL)、
  独立 SELECT settlement_provenance_verification、核对测试断言覆盖、核对安全终态未回退、
  结论写 v292-audit-ota-e2e-fix-report.md。硬边界: 只读，禁止注水 PASS。
- 范围来源: 卡 body + 父卡 t_66f55742 (FIX-OTA-E2E-01) + commit adb5e44 diff
  + evidence/v29/fix-ota-e2e-01/20260808-084607/ 七件套 + v292-audit-ota-e2e-report.md §5。
- 系统启动状态: aegisdrive-rm2-mysql 容器 Up 30h healthy (127.0.0.1:33308)，隔离测试库
  aegisdrive_rm2_test。Go 1.24.13 windows/amd64，与 evidence environment 一致。

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支: main; HEAD: c9bc0c1 (docs(evidence): FIX-OTA-E2E-01 GAP-1 seven-piece evidence + final-report)。
- 提交链: d638ce2 (WP-FEEDBACK evidence) → d592fd2 (WP-OTA-E2E 实现+证据) → adb5e44
  (fix: denied_reason real failure cause on receipt-mismatch path) → c9bc0c1 (FIX 证据) — 线性，
  父子连续 (adb5e44 parent=d592fd2 ✓, c9bc0c1 parent=adb5e44 ✓)。
- 实现提交 adb5e44: 仅 2 个源文件 (e2e.go +21/-7, e2e_integration_test.go +20/-9)，无迁移号、
  未改数据面、未触碰公共接口。证据 commit c9bc0c1 仅含 evidence 24 文件 — 实现与证据严格分离。
- internal/ota/ 工作区 committed-clean (git status --porcelain 为空)，复现针对已提交状态。
  （仓库存在其既有未提交变更于 internal/anchor/evidence/protocol 等，属 G1 卫生状态，非本 WP 引入，
  且不触及审计路径。）

## 2. 证据文档清单（FIX-OTA-E2E-01 evidence/v29/fix-ota-e2e-01/20260808-084607/）

| 文件 | 角色 | 独立核对 |
|---|---|---|
| final-report.md | 自述完成报告 | 与代码 diff / 实测 / DB SELECT 三方印证 |
| manifest.json | 验收裁决 (result=PASS, head=d592fd2) | 见 §3.7 元数据标注 |
| commands.txt / environment.json / timestamp.txt | 命令/环境/时间 | 原样执行 |
| checksums.sha256 | 完整性 | **21/21 内容文件重算匹配, 0 mismatch**（本审计独立重算） |
| artifacts/e2e.go / e2e_integration_test.go | 源文件快照 | 与 HEAD blob LF 归一化后逐字节一致 |
| stdout/04_e2e_realDB.txt | G7-E2E 三路径 | 与本审计 fresh 复现逐字段一致 |
| stdout/05_unit_full.txt | 全模块单测 | 与本审计复现一致 |
| stdout/06_docker_select.txt | FAILURE/ATTACK SELECT | 与本审计复现一致 |
| stderr/01..06 *_exit.txt | 退出码 | 全部 exit=0 |

## 3. 逐项核对（卡四点 + 安全终态）

### 3.1 GAP-1 根因是否已修复 —— PASS
原审计 §5 GAP-1: buildAndPersist `denied := res.O24Reason` + fallback `if !ReceiptOK && denied==""`
对 FAILURE 路径永不触发 (O24Reason 非空)，persisted denied_reason 被赋 O24 全检查通过文案。
- adb5e44 将 e2e.go buildAndPersist 改为 switch:
  - `case !res.O24Allow` → denied = res.O24Reason（O24 真拒绝，binding-replaced 等）
  - `case !res.O13Allow` → denied = res.O13Reason（O13 真拒绝）
  - `case !res.ReceiptOK`（双门放行但回执失败）→ denied = "OTA_FLASH_RECEIPT_MISMATCH (fail-closed)"
  - `if res.ReceiptOK` → denied = ""（受托路径无拒绝理由）
  → FAILURE 路径 (O24Allow=true, O13Allow=true, ReceiptOK=false) 命中 `!ReceiptOK` 分支，
  写入真实失败原因 OTA_FLASH_RECEIPT_MISMATCH，不再误记 O24 成功文案。根因消除。

### 3.2 测试断言覆盖 FAILURE 路径 denied_reason —— PASS
- e2e_integration_test.go 场景表新增 `wantDenied` 字段:
  NORMAL wantDenied="" / ATTACK wantDenied="binding" / FAILURE wantDenied="OTA_FLASH_RECEIPT_MISMATCH"。
- assertSettlementPersisted 新增双向守卫: 未受托路径 wantDeniedContains 非空时，
  断言 denied 必须含 wantDeniedContains，且**不得含** "all seven checks satisfied"。
  → FAILURE 路径 persisted denied_reason 被显式断言为真实拒因 + 否定 O24 成功文案。

### 3.3 独立复现（本审计 fresh, 全 -count=1 免缓存, real MySQL aegisdrive-rm2-mysql）—— PASS
- `gofmt -l <3 源文件>` → 空 (exit 0, matches evidence stdout/01)
- `go build ./...` → exit 0 (matches stdout/02, 0 字节)
- `go vet -tags=integration ./internal/ota/` → exit 0 (matches stdout/03)
- **`go test -tags=integration -count=1 -run TestOTAE2E ./internal/ota/ -v` → 3/3 PASS**，
  输出与 evidence stdout/04_e2e_realDB.txt **逐字段一致**:
  - NORMAL: op=89acaaa3cf83, o13=true o24=true SETTLED_TRUSTED, feedback=/ , bundle=true
  - ATTACK: op=2b2fe6060dcb, o13=false o24=false SETTLED_UNTRUSTED, SATISFIED/SUSPENDED, bundle=true
  - FAILURE: op=1b35390af021, o13=true o24=true SETTLED_UNTRUSTED, SATISFIED/SUSPENDED, bundle=true
  → 三路径 operation_id/permit 哈希与 evidence 完全一致（确定性，非伪造/非旧缓存）。
- `go test -count=1 ./internal/...` → 全模块 ok, exit 0 (matches stdout/05全部包).

### 3.4 独立 SELECT settlement_provenance_verification —— PASS（GAP-1 关闭实证）
本审计 docker exec 只读 SELECT operation_id 键:
- FAILURE 1b35390af021: verified=0, root_match=0, denied_reason=`OTA_FLASH_RECEIPT_MISMATCH (fail-closed)`
  → **真实拒绝原因，非 O24 全通过文案。GAP-1 关闭（DB 实证）。**
- ATTACK 2b2fe606:    verified=0, root_match=0, denied_reason=`§20.3 check 3/7: gateway binding replaced ...`
- NORMAL 89acaaa3:    verified=1, root_match=1, denied_reason=(空) 受托
与 evidence stdout/06 逐字节一致。

### 3.5 实证 source == evidence artifact —— PASS
HEAD blob vs evidence artifacts e2e.go / e2e_integration_test.go：LF 归一化后逐字节一致
（--no-index 显示的差异仅为 CRLF/LF 行尾，与 FIX 报告 §6 说明一致）。

### 3.6 安全终态未因修复回退 —— PASS
- verified/root_match: FAILURE=0/0, ATTACK=0/0, NORMAL=1/1 —— 与修复前一致，fail-closed 成立。
- 结算终态 SETTLED_UNTRUSTED (FAILURE/ATTACK)、SETTLED_TRUSTED (NORMAL) 不变。
- SUSPEND 反馈: trust_events OTA_SETTLEMENT_UNTRUSTED → RESTRICTED ×2, OTA_SETTLEMENT_TRUSTED → NORMAL ×1；
  测试断言 untrusted 须 SATISFIED + SUSPENDED，全通过。
- 修复仅更改 denied_reason 计算逻辑；verified/root_match 分支 (settlement-state 派生) 未动。

### 3.7 已知标注（不阻塞 GAP-1 关闭，如实记录）
- manifest.json / environment.json 的 `head` 记录为 d592fd2（WP-OTA-E2E 基址），而非本修复证据
  所在 HEAD c9bc0c1。final-report §2 亦写 "HEAD(base): d592fd2"，但 §10 自列 adb5e44 + HEAD。
  元数据基址标签与实际执行 HEAD 不一致（执行环境实为包含 adb5e44 修复的 c9bc0c1，随后逐字复现证明）。
  属 MINOR 元数据口径问题，不影响修复正确性/证据真实性（证据 stdout 均为修复后行为）。
- vendor 完整性 (FIX 报告 §9 BLOCKED 自述): vendor/aegisdrive/{otaupgrade,trust,canonical} 在磁盘存在
  但 git 未跟踪 (git ls-tree HEAD = 0 文件)，仅 evidencev29 被跟踪。fresh checkout 缺包 → go build 报
  "not in std"。该问题在基址 d592fd2 已存在（非本 WP 引入），且当前开发 worktree 可正常构建（本审计全流程通过），
  故不构成 GAP-1 复验阻塞，但属仓库可复现性债，建议归入 G1 卫生/上游治理任务，勿在未跟踪文件上依赖。

## 4. 迁移链记录完整性

- adb5e44 未新增任何迁移文件 (git show --name-only 仅 2 个 internal/ota 源文件)；c9bc0c1 仅 evidence。
  OTA E2E 复用既有表 (evidence_events/anchors up14/15, settlement_provenance_verification up75,
  trust_events up42)，不依赖新迁移。预留槽 up60-62 未被占用。迁移链记录完整性：合规。

## 5. 缺口列表

- 无 BLOCKER / MAJOR。
- GAP-FIX-1 (MINOR, 元数据基址标签): manifest/environment head=d592fd2 标注过早，应为 c9bc0c1。
  影响: 元数据与 HEAD 不一致，审计追溯时需人工辨识。消除: 后续 evidence 生成以实际 HEAD 回填。
- GAP-FIX-2 (INFO, 仓库可复现性债): 未跟踪 vendor 包依赖，fresh checkout 构建不可复现 (§3.7)。
  影响: 独立复现需在当前 worktree 进行（本审计已如此）。消除: G1 卫生/上游治理补跟踪 vendor 包。

## 6. 结论

**PASS — GAP-1 已关闭，可放行 G-V292-E2E**

- 独立复现: PASS（gofmt/build/vet 全绿；TestOTAE2E real-DB 3/3 PASS 与 evidence 逐字段一致；
  全单元 suite 全绿）。
- DB 实证: FAILURE 路径 persisted denied_reason = `OTA_FLASH_RECEIPT_MISMATCH (fail-closed)`，
  真实拒绝原因，**不再是 O24 全通过文案** → GAP-1 (MAJOR) 根因消除。
- 测试断言: assertSettlementPersisted 双向守卫 (须含 OTA_FLASH_RECEIPT_MISMATCH 且不含
  "all seven checks satisfied") 覆盖 FAILURE 路径，防回归。
- 安全终态: verified=0/root_match=0/SETTLED_UNTRUSTED/SUSPEND(RESTRICTED) 反馈与原审计一致，未回退。
- 证据完整性: 21/21 checksums 匹配，source==artifact，退出码全 exit=0。
- 仅存 MINOR/INFO 项 (元数据基址标签、vendor 跟踪债)，均不构成门禁拦截，不阻塞下游解锁。

> 依据审计门禁（BLOCKER/MAJOR → block 卡），本卡无 BLOCKER/MAJOR。审计建议 **放行，
> 下游 P1-1 digital-key E2E 可解锁**。GAP-FIX-1/GAP-FIX-2 作为非门禁项记录待治理跟进。

## 7. 审计不变性声明

- 本审计仅执行只读核对 (git show/log/status/diff/ls-tree、go build/test/vet/gofmt、
  docker exec 只读 SELECT、Get-FileHash) 与审计证据/报告文档写入（审计七件套与 v292-audit-ota-e2e-fix-report.md
  为任务卡明确授权的交付物）。
- **未修改任何代码 / 未做任何 git 写操作 / 未启动或停止任何容器**。internal/ota/ committed-clean。
- 复现中对 real MySQL 仅做测试运行 (隔离测试库 aegisdrive_rm2_test) 与 SELECT 查询，无结构变更。
- 全部测试以 -count=1 免缓存、-tags=integration 真实 MySQL 运行，无 hermes-verify-* 临时脚本。

— auditor, 2026-08-08
