# FIX-V292-TOOLS-01 — 验收工具与生产拓扑同步 (NEW-GAP-A/B/C 消除) final-report

> 日期: 2026-08-09 | 任务: kanban t_54e8e0dc (chain-dev 实现整改卡)
> 起点声明(rule 6): 开工先读 evidence/v29/v292-reaudit/20260809-045416/audit-report.md (FINAL-V292-REAUDIT, NOT clean PASS; NEW-GAP-A/B/C/D)
> BASE COMMIT: f006b1a (HEAD = 本卡 BASE COMMIT, 无改动基线)
> **结论: PARTIAL (fail-closed)** — NEW-GAP-A ✅ 消除并实跑绿、NEW-GAP-C ✅ 消除并实跑绿、
>   NEW-GAP-B 🔴 未消除（produce 实跑仍被 up79 阻断，根因在 FORBIDDEN 权限外的 internal/ go 源路径与 DB 数据，
>   本卡不允许修改）。按任务完成标准"任一 NEW-GAP 未消除即不判 PASS"，FINAL STATUS 记 PARTIAL。

## 0. 授权确认与范围
任务卡 body 明示 chain-dev 实现（整改卡）授权；ALLOWED PATHS = tools/e2e_v2x_chain_test.py,
tools/e2e_p11_auditbundle_test.py, tools/e2e_ota_chain_test.py（仅这三个脚本）。
FORBIDDEN = apps/, packages/, contracts/, internal/, migrations/, docs/；不改 DB/容器/合约/源文件；不创建 hermes-verify-*。
本卡仅改动 2 个脚本（tools/e2e_v2x_chain_test.py, tools/e2e_ota_chain_test.py）；未碰 p11 脚本（其本体无需改，
问题是 produce 所驱动的 go 测试内直写结算表，属 FORBIDDEN 路径）。

## 1. NEW-GAP-A (MAJOR 工具) — ✅ 消除并实跑绿
- 改动: tools/e2e_v2x_chain_test.py 第 22 行默认 `AEGIS_V2X_BESU` 由 `http://127.0.0.1:8545`(Clique) 改为
  `http://127.0.0.1:8555`(QBFT)；docstring 同步"besu QBFT 8555"。理由：V2X evidence 锚定到 4-validator QBFT
  8555（v2x-worker 用 qbft-validator-1:8545），默认指 8545(Clique) 读不到 → check16 block=null FAIL。
- 实跑（无 env 覆盖，默认即 8555）: `python tools/e2e_v2x_chain_test.py`
  -> **PASS=15 FAIL=0 OBS=1**, check16 `ANCHORED on live Besu tx=0x6847... block=0x2c6d head=0x2c6e finality_depth=1`。
  stdout 落盘 stdout/v2x-e2e-canonical-default8555.txt。审计目标（默认开箱绿 15/0）达成。
- 该脚本仍可用 `AEGIS_V2X_BESU` 显式覆盖（文档声明），不破坏可复现性。

## 2. NEW-GAP-C (MINOR 工具) — ✅ 消除并实跑绿
- 现象（审计/实测）: ota canonical check7 "grant 锚定回读" 返回 block=null（DB on_chain_status=anchored）。
- 根因（本卡链路探针实锤，非时序，是"错链"）: cloud-api 的 ChainRegistry 把 OTA access-grant 锚定到它自己所在的
  链——本生产栈里是 `aegisdrive-besu-rpc`(Clique, host 8545)（cloud-api 只在 aegisdrive-net，只有那一个 besu 可见）。
  V2X evidence 与 settlement 则锚到 QBFT 8555。故在 AEGIS_BESU_RPC=8555 下回读 grant tx -> eth_getTransactionByHash
  永为 null。探针: grant tx=0xa32ed1... 在 8545 稳定 FOUND(block=0x427e)，在 8555 永远 null（6 轮 x 3s）。
- 改动: tools/e2e_ota_chain_test.py
  - 新增 `GRANT_RPC = AEGIS_OTA_GRANT_RPC` 默认 `http://127.0.0.1:8545`（cloud-api 锚 grant 的链；可显式覆盖）。
  - 拆出 `rpc_host(endpoint,method,params)` 支持任意链；原 `rpc()` 保留为 BESU 薄封装（兼容）。
  - check7 改为对 `[GRANT_RPC, BESU]` 有界等待读回（默认 60s，`AEGIS_OTA_GRANT_WAIT_SEC` 可调）；
    仅当 on_chain_status=anchored 且 tx 解析出 block>0 才 PASS（正确链/正确回读）。
- 实跑（env: AEGIS_BESU_RPC=http://127.0.0.1:8555）: `python tools/e2e_ota_chain_test.py`
  -> **PASS=16 FAIL=0 OBS=0**, check7 `on_chain_status=anchored tx=0xbb51... block=0x42b1 grant_rpc=8545 besu=8555`。
  stdout 落盘 stdout/ota-e2e-canonical-qbft8555.txt。审计目标（AEGIS_BESU_RPC=8555 下 check7 通过）达成。
- 说明: 若未来 cloud-api 改接到 QBFT，可设 `AEGIS_OTA_GRANT_RPC=http://127.0.0.1:8555` 保持正确（脚本留有覆盖口）。

## 3. NEW-GAP-B (MAJOR 工具) — 🔴 未消除（BLOCKED，fail-closed 记录，不注水）
- 实跑（fresh, cache-cleared）: `python tools/e2e_p11_auditbundle_test.py` 设 AEGIS_P11_MYSQL_DSN=生产 DSN
  -> `[FAIL] produce chain: worker OTA E2E failed rc=1`；三个场景全部
  `Error 1644 (45000): settlement SETTLED requires a genuinely ANCHORED evidence batch (D2 anchor hard rule; ref denied)`。
  stdout 落盘 stdout/p11-produce-BLOCKED.txt；go 侧 -count=1 复现同错误（commands.txt #3b）。
- 根因（三层，均在 FORBIDDEN 权限之外）:
  1) **produce 被 up79 阻断**：produce 阶段 `go test TestOTAE2E` 内 `E2EOrchestrator` 直接 `persistSettlementRecord`
     (internal/ota/e2e_opid.go) 写 settlement_record SETTLED，用的是 archived/fake chain reader（无真实 ANCHORED
     evidence_batches）→ up79 硬规则正确拒绝。要消除必须：让 settle 由部署的 settlement-feedback-worker 走真锚路径
     （GAP-4 消除方式），即**改 internal/ota 生产 produce 路径/或不由 go 测试直写结算表** —— 属 FORBIDDEN internal/。
  2) **audit_reconstruction_bundle 仅 e2e.go orchestrator 可写**（repo 内非测试代码 grep 证实；生产 HTTP OTA 不产
     bundle）。纯 HTTP produce 无法满足 p11 的 authorization+execution（bundle）重建。
  3) **REBUILD 500（次级，B 的 produce 修好后会出现）**：这些确定性 op 的 evidence_anchors 留有历史脏数据
     （3 行 NULL tx_hash + 3 行 fake tx=9dac3120../blk=500），GET /operations loadAnchors 把 NULLable tx_hash 扫进
     string -> `converting NULL to string is unsupported` 500 —— 这是 internal/application/operationssvc/auditchain.go
     读路径缺陷，且脏数据清理需"改 DB"，均 FORBIDDEN。
- 判定: NEW-GAP-B 无法在本卡 ALLOWED PATHS（仅 3 个 tools/*.py）内闭环；其正解要求：(a) 授权修改
  internal/ota 生产 produce 路径（或新增"由部署 worker 真锚后结算"的 produce 方式，禁止 go 测试直写 SETTLED），
  (b) 处理 dirty evidence_anchors（数据治理/迁移），(c) 视需要修复 operationssvc auditchain loadAnchors 的 NULL 容错。
  —— 请 supervisor 决策（新卡/扩权）。

## 4. 变更明细（仅 ALLOWED 脚本）
- tools/e2e_v2x_chain_test.py: AEGIS_V2X_BESU 默认 8545->8555；docstring QBFT 8555。（+2/-2 净改）
- tools/e2e_ota_chain_test.py: 新增 GRANT_RPC(默认8545) + rpc_host + check7 正确链有界回读。（+46 左右）
- tools/e2e_p11_auditbundle_test.py: **未改动**（其 produce 问题在 FORBIDDEN go 源路径）。

## 5. 测试（formal, 可重跑；全部对 live 生产栈实跑）
| 命令 | 结果 | 判定 |
|---|---|---|
| python tools/e2e_v2x_chain_test.py（默认 8555）| PASS=15 FAIL=0 | NEW-GAP-A 绿 |
| AEGIS_BESU_RPC=8555 python tools/e2e_ota_chain_test.py | PASS=16 FAIL=0 | NEW-GAP-C 绿 |
| AEGIS_P11_MYSQL_DSN=<prod> python tools/e2e_p11_auditbundle_test.py | produce FAIL (up79 1644) | NEW-GAP-B 未消除 |
| go test -tags=integration -run TestOTAE2E ./internal/ota/ -count=1 | FAIL (up79 1644) | NEW-GAP-B 根因实锤 |
| 跨链探针 eth_getTransactionByHash | 8545 FOUND / 8555 null | NEW-GAP-C 错链证实 |
| DB 回读 3 op 阶段行 + up79 triggers | bundle=0, 脏 anchor 存在 | NEW-GAP-B 3 层根因证实 |

## 6. 合规与边界
- 迁移链: 未新增迁移号（本卡无需 DB 迁移；up80 未触发）。证据路径 evidence/v29/v292-fix-tools-01/20260809-052607/。
- 未触碰 docs/baseline|governance|evidence/archive|tasks/completed；未 git add -A；未改 DB/容器/合约/源文件（仅 2 脚本）。
- 未创建 hermes-verify-*；临时探针脚本在 %TEMP%（非仓库，已即时使用，不留仓库）。
- 工作区既有 ~9600 未提交（TASK-002 已知 backlog）未触碰。
- 诚实类目: NEW-GAP-B 未消除未注水；变更只有 2/3 绿灯；p11 produce 三次实跑均为 up79 真实拒绝（含 -count=1 去缓存）。

## 7. FINAL STATUS
**PARTIAL**（2/3 消除；NEW-GAP-B 因 FORBIDDEN 边界真实堵死未闭环）
- NEW-GAP-A: 消除（默认开箱绿 15/0）
- NEW-GAP-C: 消除（AEGIS_BESU_RPC=8555 下 check7 通过，16/0）
- NEW-GAP-B: 未消除（produce 被 up79 正确阻断；根因在 FORBIDDEN 的 internal/ go 源路径 produce 方式、bundle 只由
  go orchestrator 产、以及 dirty evidence_anchors + operationssvc NULL 容错读缺陷，需 supervisor 授权新卡/扩权）
- 复验指引: 审计卡 t_6528408d 可按 commands.txt #1/#2 独立重跑 A/C 绿；B 的绿灯取决于 supervisor 对 FORBIDDEN 路径的授权。