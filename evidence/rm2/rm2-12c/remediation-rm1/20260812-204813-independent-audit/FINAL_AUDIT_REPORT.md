# RM2-12C RM1-R2 真实性判定链 — 独立终审报告（FINAL INDEPENDENT AUDIT）

**审计类型**：完全只读独立终审（不信任任何先前 PASS 报告，全部独立重放）
**审计时间**：2026-08-12 20:48:13 – 20:53（本地）
**审计 Agent**：独立审计 Agent（与实现/修复/验证执行链完全分离）
**审计候选 HEAD**：`dc47ef1586f8854e3717a522f8c50deb3c88bbbe`
**分支**：`feature/rm2-12c-v2x-diversity-settlement`
**worktree**：`C:\Users\29170\Desktop\AegisDrive-RM2-12C-CANONICAL-WT`

## 环境

- Windows 11 / PowerShell 7；Go 1.24.13 windows/amd64；Python 3（pymysql）
- MySQL 8.4.9 @ 127.0.0.1:33308（aegis_rm2_test / aegisdrive_rm2_test）
- Redis 127.0.0.1:6379 ✅；Besu rpc-proxy 127.0.0.1:8556（canonical QBFT，起始 block 0x247e3，E9 锚定 block 0x24943，finality_depth=1）
- 8555 端口（落后 validator-1）全程未使用

## A. 入口边界核验

| 项 | 结果 | 证据 |
|---|---|---|
| A1 HEAD = dc47ef1 | **PASS** | `git rev-parse HEAD` = dc47ef1586f8854e3717a522f8c50deb3c88bbbe（HEAD.txt） |
| A2 worktree clean | **PASS** | 审计开始前 `git status --short` 无输出（git-status-before.txt）；审计后仅新增审计证据目录本身（git-status-after.txt） |
| A3 RM1-R2 提交 changed-paths | **PASS** | cd5bcdb(fix) 仅改 `apps/cloud-workers-go/internal/v2x/root_governance.go`；52450f1(evidence) 与 dc47ef1(evidence) 仅改 `evidence/rm2/rm2-12c/remediation-rm1/20260812-200101/` 下文件（含 manifest.sha256 更新） |
| A4 main 分支不触碰 | **PASS** | 审计全程未在 `C:\Users\29170\Desktop\AegisDrive` 主工作树执行任何写操作/命令 |

提交链完整性：9ad5fd0 → 91b753a → d6c3a41 → 201e374 → 50bbafc → 2c2e276（RM1 原始链）→ cd5bcdb（RM1-R2 fix）→ 52450f1（RM1-R2 evidence）→ dc47ef1（RM1-R2 anchor-eligibility evidence）✅

## B. 构建与静态

| 项 | 结果 | 证据 |
|---|---|---|
| B1 cloud-workers-go `go build ./... && go vet ./...` | **PASS**（exit 0 / exit 0） | build-workers.txt, vet-workers.txt |
| B2 cloud-api-go `go build ./... && go vet ./...` | **PASS**（exit 0 / exit 0） | build-api.txt, vet-api.txt |

## C. Root Governance Evidence Schema 硬门（逐项独立取证）

| 项 | 结果 | 证据 |
|---|---|---|
| C1 不生产写 legacy-only 字段 | **PASS** | root_governance.go 全文件唯一 INSERT（L207-213）无 `event_hash`/`payload_json`/`status='CREATED'`；grep `event_hash|payload_json|CREATED` 仅 1 命中 = canonical 列名 `created_at`（子串），精确模式 `event_hash|payload_json|'CREATED'|"CREATED"|status='CREATED'` = 0 命中（c1-legacy-grep.txt, c1-c2-insert-evidence.txt） |
| C2 生产写 canonical 字段 | **PASS** | INSERT 列含 `current_hash, data, anchor_status`（+ evidence_id/event_id/event_type/entity_type/entity_id/vehicle_id/gateway_id/previous_hash/timestamp/seq/subject_id/risk_level/actor/batch_id/batching_at/created_at）；VALUES 显式 `'UPLOADED'`（c1-c2-insert-evidence.txt） |
| C3 current_hash = 合法 64-hex | **PASS** | 代码：`current_hash` 参数 = `evID` = `rootEvidenceID(settlementID, rootID)` = `hex.EncodeToString(sha256.Sum256(...))`（64-hex）；DB 实测：`CHAR_LENGTH(current_hash)=64` 且 evidence_id 匹配 `[0-9a-f]{64}`（db-c5-assert.txt: rows=2 全 64-hex） |
| C4 anchor_status 可被真实 consumer 选中 | **PASS** | `internal/evidence/worker.go` ClaimBatch SELECT：`WHERE anchor_status IN ('UPLOADED','PENDING','LOCAL_ONLY') AND (batch_id IS NULL OR batch_id='')`，且 hash 取 `COALESCE(NULLIF(current_hash,''), NULLIF(event_hash,''), evidence_id)` —— 'UPLOADED' 命中且优先 current_hash（c4-batching-select.txt） |
| C5 fresh DB-level replay | **PASS** | 单独 `go test -tags integration ./internal/v2x/ -run "TestRootGovernance_MaliciousThenRepeated_StateMachine$" -count=1` = PASS（0.68s）；随后 pymysql 查询 `evidence_events WHERE event_type='v2x_root_state_transition'`：rows=2、hash_len 全 64、anchor 全 UPLOADED、data JSON 正确（MONITORED←S-MAL-1 / SUSPENDED←S-MAL-2）（integration-c5-testroot.txt, db-c5-assert.txt） |
| C6 顺序无关性 | **PASS** | 先跑宽套件 `go test -tags integration ./internal/v2x/ -run "TestClosure\|TestRM1\|TestRoot\|TestLocation\|TestWitness\|TestDiversity" -count=1` = **29/29 PASS**（含 TestClosure_CASE10 调 ensureV2XSchema DROP+CREATE evidence_events）；套件后实测 evidence_events **纯 canonical schema**（event_hash/prev_event_hash/payload_json/status 四 legacy 列全部消失，db-schema-after-c6.txt）；随后单独重跑 TestRootGovernance = **PASS**（0.69s）——旧 bug（Unknown column 'event_hash'）在无 legacy 列的库上不复现（integration-c6-wide.txt, integration-c6-testroot-after-wide.txt） |
| C7 旧证据不可变 + 漂移解释 + manifest | **PASS** | FIX_REPORT.md L50-52 明确解释「旧 12B 证据 PASS 9/0 未捕获：e2e 驱动在隔离状态下跑 TestRootGovernance，DB 仍残留 legacy 列 → canonical-schema 集成路径从未被行使」；anchor-eligibility.txt 解释 legacy INSERT 写 status='CREATED' 且无 anchor_status → batching 谓词永不命中 → 证据从未上链（silent gap）；manifest.sha256 独立重算：15 个非自身文件 SHA256 全部一致（manifest-recomputed.txt vs manifest-committed.txt）；20260812-1846 与 20260812-200101 目录 git 状态无任何改动 |

## D. Q19 / Q20 回答

### Q19：root-governance evidence 是否已经完全脱离 legacy evidence_events schema 偶然存在这一环境前提？

**YES**。依据：
- C1/C2/C3（代码层）：`transition()` 的 INSERT 只引用 canonical 列（current_hash/data/anchor_status…），不引用任何 legacy 列，current_hash 为确定性 64-hex rootEvidenceID —— 代码不再依赖 legacy 列存在。
- C5（DB 层）：在真实 MySQL 上 fresh replay 后实测落库行 hash_len=64、anchor_status='UPLOADED'、evidence_id 64-hex。
- C6（最强证据）：宽套件先跑使 ensureV2XSchema 将 evidence_events **DROP+CREATE 为纯 canonical schema**（四个 legacy 列实测全部不存在），随后单独重跑 TestRootGovernance 仍 PASS —— 即测试在「legacy 列完全不存在」的库上依然通过，legacy schema 的偶然存在不再是 PASS 前提。

### Q20：TestRootGovernance 的 PASS 是否已与测试执行顺序 / ensureV2XSchema 是否先运行无关？

**YES**。依据 C6 两腿独立重放：
1. 宽套件先运行（含 ensureV2XSchema DROP+CREATE evidence_events，DB 变为纯 canonical schema）→ 套件内 TestRootGovernance_MaliciousThenRepeated_StateMachine PASS。
2. 宽套件结束后（DB 已无 legacy 列）→ **单独**重跑 `-run "TestRootGovernance_MaliciousThenRepeated_StateMachine$"` 仍 PASS。
两种顺序（先 ensureV2XSchema / 后 ensureV2XSchema，以及无 legacy 列库）下均 PASS；且 C5 的单独首跑（DB 当时仍带 legacy 列的超集 schema）也 PASS —— PASS 与 ensureV2XSchema 是否先运行、与 legacy 列是否存在均无关。

## E. 回归矩阵（全部独立重跑）

| # | 脚本 | 期望 | 实测 | 结果 |
|---|---|---|---|---|
| E1 | e2e_v2x_location_integrity_test.py（12A） | 9/0 | PASS=9 FAIL=0 | **PASS** |
| E2 | e2e_v2x_physical_root_test.py（12B） | 9/0 | PASS=9 FAIL=0 | **PASS** |
| E3 | e2e_v2x_diversity_settlement_test.py（12C） | 12/0 | PASS=12 FAIL=0 | **PASS** |
| E4 | e2e_v2x_production_binary_test.py | 9/0 | PASS=9 FAIL=0 | **PASS** |
| E5 | e2e_v2x_pseudonym_test.py | 12/0 | PASS=12 FAIL=0 | **PASS** |
| E6 | e2e_v2x_feedback_test.py | 5/0 | PASS=5 FAIL=0 | **PASS** |
| E7 | e2e_propagation_test.py | 7/0 | PASS=7 FAIL=0 | **PASS** |
| E8 | e2e_api_v2_projection_test.py | 9/0 | PASS=9 FAIL=0 | **PASS** |
| E9 | e2e_v2x_chain_test.py（Besu 8556 默认） | 15/0 | PASS=15 FAIL=0 OBS=1 | **PASS** |

- 合计：**87 PASS / 0 FAIL**（OBS=1 为观察项：实时链锚定 receipt+finality 验证，tx=0x6f9e… block=0x24943 db_block=149827 finality_depth=1）
- 无失败用例明细需记录（FAIL=0）。
- 全程仅用 8556 canonical RPC；共享测试库顺序执行无并发。

## F. 结论

- 全部硬门（A/B/C/E 共 5 大项 22 子项）通过，无任何 FAIL；未发现任何问题。
- 审计全程只读：未修改任何代码、未提交、未移动分支、未创建 hermes-verify-* 脚本；证据仅新增于本审计目录。

---

**FINAL VERDICT = PASS**

---

### 审计证据目录

`C:\Users\29170\Desktop\AegisDrive-RM2-12C-CANONICAL-WT\evidence\rm2\rm2-12c\remediation-rm1\20260812-204813-independent-audit\`

（29 个证据文件：HEAD.txt / git-status-before|after.txt / build+vet ×4 / c1-c2-insert-evidence.txt / c1-legacy-grep.txt / c4-batching-select.txt / db-schema-before-c5.txt / integration-c5-testroot.txt / db-c5-assert.txt / integration-c6-wide.txt / db-schema-after-c6.txt / integration-c6-testroot-after-wide.txt / manifest-recomputed.txt / manifest-committed.txt / e2e-01..09 / timestamp.txt / timestamp-end.txt）
