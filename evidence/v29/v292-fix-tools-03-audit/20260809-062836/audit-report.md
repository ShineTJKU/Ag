# AegisDrive FIX-V292-TOOLS-03 — 安全审计报告 (audit-FIX-V292-TOOLS-03 复验)

> 日期: 2026-08-09 | 任务: kanban t_0c886e58 (auditor 独立复验, 只读)
> 角色: auditor | 分支 main | 模式: 只读（无代码/配置/DB/容器写操作）

## 0. 核对起点声明
- 已读受控起点: evidence/v29/v292-fix-tools-01-audit/20260809-060500/audit-report.md (FAIL: GAP-AUD-1 BLOCKER + GAP-AUD-2/3/4 MAJOR) 之 FIX 闭环:
  evidence/v29/v292-fix-tools-03/20260809-062213/final-report.md (PARTIAL: GAP-AUD-1/3/4 消除, GAP-AUD-2 BLOCKED)。
- BASE COMMIT: a53775d。DIRECT PARENT: FIX-V292-TOOLS-03 (t_373b00ed, done)。NEXT DEVELOPMENT AUTHORIZATION: 审计只读授权。
- 核对起点 HEAD=75f752c (95f, 已核验), 分支 main。

## 1. 分支/HEAD/提交链/工作区
- HEAD = 75f752c68cd0ad3e9b2efc2a566088b2050b2652, 分支 = main。
- a53775d 是 HEAD 的祖先 (git merge-base --is-ancestor a53775d HEAD => exit 0)。BASE 之后恰好 2 个提交:
    - 4ec9abd fix(infra): FIX-V292-TOOLS-03 persist cloud-api qbft-net topology in compose (GAP-AUD-1)
    - 75f752c docs(evidence): FIX-V292-TOOLS-03 seven-piece + final-report
- FIX 提交相对 BASE 的代码改动 = 仅 infra/docker/docker-compose.aegisdrive-final.yml (+3 networks 行, git diff 证实,
  加在 volumes 段与 depends_on 之间: `networks: [default, aegisdrive-qbft-net]`), 其余文件全部在 evidence/v29/v292-fix-tools-03/**。
  => 严格遵守 ALLOWED PATHS; 无源码/迁移/契约/DB 改动; 无公共契约变更。
- 工作区: git status porcelain 行数 = 9617 (为开工前既有大量未审阅变更, 非本审计产生; HEAD/git-head 与基线一致)。

## 2. 证据文档清单 (FIX 七件套 + 独立复验)
- FIX 七件套: evidence/v29/v292-fix-tools-03/20260809-062213/ (checksums 重算全部一致, 见 §3)
- 本审计独立复验产物: evidence/v29/v292-fix-tools-03-audit/20260809-062836/ (见 report 末尾文件清单)

## 3. 逐项核对 (独立重跑 + 源码 + git 三方交叉)
### GAP-AUD-1 (BLOCKER: cloud-api 脱离 qbft-net) — ✅ 消除 (独立实证)
- docker inspect aegisdrive-cloud-api Networks = aegisdrive-net + docker_aegisdrive-qbft-net 双挂 (cloud-api-networks.json)。
- docker network inspect docker_aegisdrive-qbft-net members 含 aegisdrive-cloud-api / anchor-worker / settlement-feedback-worker / p07-besu-* (qbft-net-members.txt)。
- compose 文件 infra/docker/docker-compose.aegisdrive-final.yml 含 cloud-api networks: [default, aegisdrive-qbft-net] (git diff 4ec9abd 证实)。
- curl http://127.0.0.1:8000/health => {"status":"healthy", chain.status=healthy, rpc_url=http://qbft-validator-1:8545, block=0x3485} (health-audit.txt)。
  chain RPC 主机名 qbft-validator-1 解析正常 => 网络拓扑持久 (+ compose recreate 后不回退)。
- 判定: PASS。

### GAP-AUD-4 (v2x check0 /health FAIL) — ✅ 消除 (独立重跑)
- python tools/e2e_v2x_chain_test.py (默认 8555) => PASS=15 FAIL=0 OBS=1 (v2x-audit.txt)。
  check0 /health PASS; check16 V2X evidence ANCHORED on live Besu, tx 非空 block=0x3479 real receipt + finality。
- 判定: PASS (NEW-GAP-A 开箱全绿达成)。

### GAP-AUD-3 (ota check7 grant 未上链) — ✅ 消除 (独立重跑)
- AEGIS_BESU_RPC/http://127.0.0.1:8555 + AEGIS_OTA_GRANT_RPC=http://127.0.0.1:8555 python tools/e2e_ota_chain_test.py => PASS=16 FAIL=0 OBS=0 (ota-audit.txt)。
  check6 access-grant on_chain_status=anchored; check7 grant anchored on live Besu tx 非空 block=0x3481 (grant_rpc/besu 均 8555)。
- 判定: PASS (NEW-GAP-C 全绿, 且为 8555 生产链真锚, 非 8545 旧链)。

### GAP-AUD-2 (produce 仍自 up79 拒绝; go 测试直写 SETTLED; 真锚 worker 路径未接通) — ❌ 未消除 (独立重跑确认 BLOCKED)
- 独立重跑: AEGIS_P11_MYSQL_DSN=<prod aegisdrive@3307> python tools/e2e_p11_auditbundle_test.py =>
  读侧 0/1/2/3 全 PASS (0 /health, 1 login, 2 401, 3 404); [PRODUCE] NORMAL/ATTACK_BINDING_REPLACED/FAILURE_RECEIPT_MISMATCH
  全部被拒: go test TestOTAE2E E2EOrchestrator.Run => persist settlement_record: Error 1644 (45000): settlement SETTLED
  requires a genuinely ANCHORED evidence batch (D2 anchor hard rule; ref denied) (p11-audit.txt)。
- 源码根因 (读码确认): produce 驱动 tools/e2e_p11_auditbundle_test.py:78 运行 `go test -tags=integration -run TestOTAE2E ./internal/ota/`;
  TestOTAE2E (apps/cloud-workers-go/internal/ota/e2e_integration_test.go, //go:build integration) 驱动生产 E2EOrchestrator,
  用 archivedChainReader (测试内伪造链读器, block=1_234_567+..., txHash=hexID(...)) 而非 live Besu 真锚;
  E2EOrchestrator.buildAndPersist (e2e.go:480, 调用于 e2e.go:268) -> persistSettlementRecord (e2e_opid.go:92, INSERT settlement_record
  四层, e2e_opid.go:126) + advanceOperation("SETTLED") (e2e.go:599) 将 settlement 直写 SETTLED。
  该伪造锚不在 evidence_batches (status=ANCHORED + 真 tx+block) 中 => 生产 up79 触发器 trg_settlement_require_anchor_* 拒绝。
- 即: "go 测试仍直写 SETTLED" 成立 (integration 测试路径直接写 SETTLED, 非真锚 worker 流水线);
  "produce 走部署 settlement-feedback-worker + 真锚路径" 未达成。
- 判定: FAIL (GAP-AUD-2 未消除)。

## 4. 迁移链记录完整性
- 本整改未取用新迁移 (复用既有 evidence_batches/settlement_outbox/evidence_events), 无 schema/迁移变更。
- 迁移链状态沿用 RM2 记录 (1..59 ∪ 63..67; up60-62 预留)。本卡无新增迁移号, 无占用预留。
- 判定: 本轮无迁移链扰动 (N/A 但记录)。

## 5. 缺口列表
- GAP-1 (GAP-AUD-2 未消除, 阻塞性): p11 produce 走 go test TestOTAE2E 直写 SETTLED, 非部署 settlement-feedback-worker 真锚重路由。
  现象: Error 1644 拒绝 (三个 scenario 均败). 影响: NEW-GAP-B 未真锚, P0-11 bundle 未由生产路径产出。
  消除方式: produce 驱动改为逐 op 建 operation + batch-eligible evidence_events + 交部署 worker 异步 batch->anchor->settle->COMPLETED,
       produce await COMPLETED 后 REBUILD; 去掉 go 测试同步 persist SETTLED 直写 (改走真锚)。
- GAP-2 (偶发, 观察级): 工作区仍有 9617 行未审阅变更 (开工前既有, 非本卡)。

## 6. 结论
**FAIL (fail-closed)** — 依据卡 FINAL STATUS: "NEW-GAP-B 未真锚或 /health 未 healthy 即 FAIL, 禁止注水 PASS"。
- ✅ GAP-AUD-1: 消除 (cloud-api 双网持久挂接 + compose 持久化 + /health healthy)
- ✅ GAP-AUD-3: 消除 (ota 16/0, check7 grant block 非 null)
- ✅ GAP-AUD-4: 消除 (v2x 15/0, check0 /health PASS)
- ❌ GAP-AUD-2: 未消除 (produce 被 up79 拒绝, go 测试仍直写 SETTLED, 真锚 worker 路径未接通) => FAIL
下游 REAUDIT2-V292 (t_7c3a3484) 保持 LOCKED, 待 GAP-AUD-2 在后续整改卡中消除后方可解锁。

## 7. 审计不变性声明
- 本审计期间仓库未被本审计修改: git status 9617 行与开工基线一致; HEAD 不变 (75f752c)。
- 无 git 写操作 / 无源码或配置改动 / 未启动或停止任何容器 / 未创建 hermes-verify-*。
- 仅执行只读核对 + 正式集成测试 (tools/e2e_* 卡规定命令) + curl /health + docker inspect/network inspect。
- checksums.sha256 重算与本审计产物一致; 未改写任何受控文档或历史证据。

--- auditor, audit-FIX-V292-TOOLS-03, 2026-08-09
