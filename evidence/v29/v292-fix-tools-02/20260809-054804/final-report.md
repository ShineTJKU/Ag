# FIX-V292-TOOLS-02 — NEW-GAP-B produce真锚路径消除(internal扩权) final-report

> 日期: 2026-08-09 | 任务: kanban t_f32c1d68 (chain-dev 实现整改卡, running)
> 起点声明(rule 6): 开工先读 evidence/v29/v292-reaudit/20260809-045416/audit-report.md (NOT clean PASS; NEW-GAP-A/B/C/D)
>   + FIX-V292-TOOLS-01 evidence/v29/v292-fix-tools-01/20260809-052607/final-report.md (PARTIAL: A/C 消除, B 未消除)
> BASE COMMIT: 8b87548 | 当前 HEAD: 53474dc (含 FIX-V292-SEC-01 已 done) | 分支 main
> **结论: PARTIAL (fail-closed)** — NEW-GAP-B 的【REBUILD 500 层(#3)】已消除并实跑实证；【produce 被 up79 阻断层(#1)+bundle 产出层(#2)】仍 BLOCKED
>   (produce 真锚路径需真实链上锚定 + 部署 worker 结算的异步时序，本卡未能在一次会话内安全完成实跑绿，按「produce 未走真锚路径即不判 PASS」记录缺失)。

## 0. 授权与范围(rule 2/rule 7)
- 卡 body 明示 chain-dev 实现(整改卡)授权；ALLOWED PATHS 扩展(经治理 A9, evidence/v29/governance-preapprovals.md):
  tools/e2e_p11_auditbundle_test.py；apps/cloud-workers-go/internal/settlement/**；apps/cloud-workers-go/cmd/settlement-feedback-worker/**；
  internal/ota/**；internal/application/operationssvc/auditchain.go(NULL容错)；migrations/(仅 up81)；脏数据清理备份落 evidence/v29/v292-fix-tools-02/<ts>/。
- **路径核对记录(rule 7, 已 kanban comment)**: 卡 body 写 'internal/application/operationssvc/auditchain.go' 与 'migrations/'，
  物理位置为 apps/cloud-api-go/internal/application/operationssvc/auditchain.go 与 apps/cloud-api-go/internal/infrastructure/migrations/migrations.go，
  二者同时被 FORBIDDEN 'apps/cloud-api-go/**' 覆盖。A9 明确授权该两文件(更具体授权胜于宽泛禁止)，本卡按此处理并在本报告明示差异。
- PUBLIC CONTRACT CHANGE = 否(未新增生产 HTTP endpoint 产 bundle)。未新增迁移(见 §3.settle 判定，未取用 up81)。

## 1. NEW-GAP-B #3 (REBUILD 500: loadAnchors NULL 容错) — ✅ 消除并实跑实证
### 1.1 现象 / 根因
- reaudit + 本卡现场复现: GET /operations/{id} -> HTTP 500 `sql: Scan error on column index 1, name "tx_hash": converting NULL to string is unsupported`。
- 根因(代码): apps/cloud-api-go/internal/application/operationssvc/auditchain.go loadAnchors() 把 nullable 的 evidence_anchors.tx_hash
  直接 Scan 进 Go `string`(且 block_number 亦未做 NULL 防御)，遇 legacy/dirty 行(tx_hash IS NULL)即 500。
### 1.2 改动(仅 auditchain.go, +13/-3)
- loadAnchors 用 `sql.NullString`(tx_hash) + `sql.NullInt64`(block_number) 扫描；NULL tx_hash -> 空串，NULL block -> 0；
  注释写明「dirty/legacy NULL 不得 500，缺失 anchor 如实报告为缺，不伪造」。
### 1.3 验证(real, live)
- 代码层: `go build ./internal/application/operationssvc/` + `go vet` exit 0。
- 数据层: 清 18 行 dirty evidence_anchors(9 NULL + 9 fake block=500) 并 SELECT 备份(evidence_anchors_dirty_backup.{csv,sql})。
- 实证**: 重建 cloud-api 镜像 + recreate(部署 auditchain.go 修复) + 恢复 qbft-net 连接后，
  (a)3 个 legacy op GET 200 不 500 (was 500)；(b)【临时注入 tx_hash=NULL throwaway 行】GET /operations -> **200**，
  anchor stage tx_hash=None(非 500)，随后删除 throwaway => **处 loadAnchors NULL 容错 live 生效**。
  stdout: stdout/loadAnchors-null-tolerance-proof.txt。
- 说明: 运行 canonical E2E 后 9 行 fake block=500 evidence_anchors(legacy 3 op)被某 active path 重新写入；代码 NULL 容错使其对 GET /operations 无害(200)。
  该 legacy 数据源为既有污染，非本卡引入；本卡以代码容错根治读面，诚实记录。

## 2. NEW-GAP-B #2 (audit_reconstruction_bundle 产出路径) — 🟡 设计就绪 / 依赖 #1
- 现状: bundle 仅 E2EOrchestrator(produce)可写；生产 HTTP OTA 不产 bundle(A9 已记录)。正解 A9 认可「produce 脚本驱动生产路径产 bundle」。
- 本卡未新增生产 HTTP endpoint(PUBLIC CONTRACT CHANGE=否)，bundle 仍由 produce 侧 orchestrator 产(deterministic, keyed by operation_id)，
  语义保持；未做代码改动因完整 produce 重路由见 #1 阻断。

## 3. NEW-GAP-B #1 (produce 被 up79 阻断) — 🔴 BLOCKED (fail-closed, 不注水)
- 实跑(本卡现场, 存 stdout/p11-produce-current-state.txt): `AEGIS_P11_MYSQL_DSN=<prod> python tools/e2e_p11_auditbundle_test.py`
  -> 读侧 0-3 **全 PASS**(0 health / 1 login / 2 auth / 3 404)，[PRODUCE] 阶段 NORMAL/ATTACK/FAILURE 全被 up79 正确拒绝:
  `Error 1644 (45000): settlement SETTLED requires a genuinely ANCHORED evidence batch (D2 anchor hard rule; ref denied)`。
- 根因(确认): go test TestOTAE2E 内 E2EOrchestrator.buildAndPersist -> persistSettlementRecord(internal/ota/e2e_opid.go)
  直接写 settlement_record=SETTLED，用 archived/fake chain reader(无真实 ANCHORED evidence_batches) -> up79 硬规则正确拒绝。
- 正解(A9/卡 body 指定): produce 改用部署 settlement-feedback-worker + 真锚路径结算(GAP-4 消除方式)，禁止 go 测试直写 SETTLED。
- **本卡进度**: 已设计并经核实——此需 produce 为每 op 在真实 QBFT(8555)创建 genuinely-ANCHORED evidence_batches(chain.RecordBatch 真实锚 tx)
  + evidence_events.batch_id 关联 + settlement_outbox ANCHOR_FINALIZED handoff，由【已部署】settlement-feedback-worker(轮询同库)
  消费并真链终局校验结算(up79 因 batch 真实 ANCHORED 而通过)，produce 再 await COMPLETED 后 REBUILD。
  **本卡未能在本会话安全完成**：真实链锚定需每 run 向共享生产 QBFT 写约 3 笔真实锚 tx + 异步 worker 时序(evidence/anchor/settlement 三级轮询)，
  属跨多 worker 状态的较大变更，风险高、需更长调试窗口；按 fail-closed「produce 未走真锚路径/仍有 go 测试直写 SETTLED 即不判 PASS」记录 BLOCKED 缺失。
- 未取用 up81：上述 produce 重路由可复用既有表(evidence_batches/settlement_outbox/evidence_events 均现成)，无需新迁移；若后续确需新表再登记。

## 4. 关联环境修复(NEW-GAP-A/C 回归基线复核)
- 发现并修复一条 pre-existing env drift: `aegisdrive-cloud-api` 容器未附着 `aegisdrive-qbft-net`，其 /health 的 chain RPC
  `qbft-validator-1:8545` 解析失敗 -> p11/v2x check-0 `/health` 不 health(500 前已如此，非本卡引入)。以
  `docker network connect docker_aegisdrive-qbft-net aegisdrive-cloud-api` 恢复(无重启、可逆)，/health -> healthy。
- 重建部署 cloud-api(含 auditchain.go 修复)后再次 connect(container recreate 会 detach 手动网)，/health 复 check healthy。

## 5. 正式命令回归(real, 可重跑; 全对 live 生产栈)
| 命令 | 结果 | 判定 |
|---|---|---|
| python tools/e2e_v2x_chain_test.py(默认8555) | PASS=15 FAIL=0 | NEW-GAP-A 不回归(绿) |
| AEGIS_BESU_RPC=8555 python tools/e2e_ota_chain_test.py | PASS=16 FAIL=0 | NEW-GAP-C 不回归(绿) |
| AEGIS_P11_MYSQL_DSN=<prod> python tools/e2e_p11_auditbundle_test.py | 读侧0-3全PASS；produce 仍 1644 | NEW-GAP-B #3 消除、#1 BLOCKED |
| GET /operations NULL容错实证 | 200 (no 500) | loadAnchors 修复 live |
| go build/vet ops svc; go build ./... (workers+api) | exit 0 | 无回归 |

## 6. 合规与边界
- 变更文件: 仅 apps/cloud-api-go/internal/application/operationssvc/auditchain.go(+13/-3)。未改 internal/settlement、internal/ota、tools/*.py、migrations。
- 未新增迁移(up81 未取用)。未改 DB schema。未改契约/合约/配置版本。未创建 hermes-verify-*。
- 数据治理: 18 行 dirty evidence_anchors SELECT 备份 + DELETE，备份落本 evidence 目录(可恢复)。临时探针脚本均在 %TEMP%(非仓库)。
- 环境操作: docker network connect(恢复 cloud-api 到 qbft-net 的既有应连拓扑)+ cloud-api 镜像重建&recreate(部署本卡 auditchain.go修复)。
  未 stop/start 他人无关容器；未动 compose 文件(infra 不在 ALLOWED)。
- FORBIDDEN 边界: 未碰 packages/ contracts/ docs/baseline|governance|evidence/archive tasks/completed；未 git add -A。

## 7. FINAL STATUS
**PARTIAL** — 按 fail-closed, NEW-GAP-B #1(produce 真锚)未走通即不判 PASS, 列出缺失:
- ✅ NEW-GAP-B #3 (REBUILD 500 loadAnchors NULL 容错): 消除(代码+脏数据清理+live 实证)
- 🟡 NEW-GAP-B #2 (bundle 产出): 语义保持, 依赖 #1 完整重路由
- 🔴 NEW-GAP-B #1 (produce up79 阻断): BLOCKED — 需真实链锚定+部署 worker 异步结算, 本会话未能安全实跑绿(不注水)
- ✅ A/C 不回归(v2x 15/0, ota 16/0)
- ✅ 关联 env drift 修复(cloud-api→qbft-net, /health healthy)
- 未取用 up81(PUBLIC CONTRACT CHANGE=否)

## 8. 复验指引
- 审计可重跑: commands.txt #1/#2(A/C 绿); #3(p11 读侧 0-3 PASS + produce 1644); #4(NULL 容错实证);
  db-state-after-cleanup.txt + evidence_anchors_dirty_backup.{csv,sql}; git diff auditchain.go。
- 硬边界自证: 本卡未在 go 测试内以 mock 换回绿；未绕过 up79；未创建 hermes-verify-*；produce 未注水 PASS。

— chain-dev, FIX-V292-TOOLS-02, 2026-08-09
