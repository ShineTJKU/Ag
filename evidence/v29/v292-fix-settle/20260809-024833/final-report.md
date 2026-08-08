# FIX-V292-SETTLE-01 — 结算生产真闭环 BLOCKER 消除 (final-report)

> 日期   : 2026-08-09 02:48 (+08:00)
> 任务卡 : kanban t_d32136d9 (chain-dev 实现, FIX-V292-SETTLE-01)
> 分支   : main @ HEAD fb28c34 (BASE 2d2ff73 + 2 commits)
> 模式   : 授权实现 + real-DB + 真实链 + 部署 daemon 实跑
> 依据   : closed-loop-audit-final.md GAP-1/GAP-2(GAP-4)/GAP-5 + closure_plan D2/D8
> 结论   : PARTIAL（可执行 BLOCKER 消除=已验证；生产真结算 canonical 受外部链读回缺陷阻塞）

---

## 0. 起点声明（rule #6）
开工即读 closed-loop-audit-final.md（FINAL 独立闭环审计）与 closure_plan D2/D8。
授权确认：任务卡 body 明确含实现授权（【DATABASE MIGRATION】up79 +【ALLOWED PATHS】+ "不额外等待人工"）。

## 路径差异如实记录（rule #7）
1. 卡写 ALLOWED `apps/cloud-api-go/cmd/settlement-feedback-worker/**`，实际 worker 在 `apps/cloud-workers-go/cmd/settlement-feedback-worker/`（生产入口）。按真实路径执行。
2. 卡写 ALLOWED `apps/cloud-api-go/internal/settlement*/**`，实际结算 worker 包在 `apps/cloud-workers-go/internal/settlement/`。
3. 卡写 `docker-compose.aegisdrive-final.yml`，实际在 `infra/docker/docker-compose.aegisdrive-final.yml`。
4. Dockerfile 为 `apps/cloud-workers-go/Dockerfile`（卡未单列，属部署必需，随 compose 一并改动）。

## 1. 变更（已提交，共 2 commits）
### commit 1d1d426 — feat(chain): up79 settlement anchor-finality constraint
- `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go`: 注册 up79；新增 up79 函数创建
  `trg_settlement_require_anchor_insert/update`（BEFORE INSERT/UPDATE ON settlement_record）。
  视效：SETTLED_* 行必须关联一条 evidence_batches.status='ANCHORED' AND tx_hash<>'' AND block_number>0，
  否则 SIGNAL SQLSTATE 45000 拒绝。
- `up78_integration_test.go`: 对齐新约束（先建 ANCHORED batch 再插合法 SETTLED；新增 3b 负例证明假锚被拒）。
- `up79_integration_test.go`（新）: TestUp79RealDB（合法 SETTLED 允入 / 假锚 fixture 拒入 / 非 SETTLED 不受限 / 幂等重跑）。

### commit fb28c34 — feat(chain): deploy settlement-feedback-worker
- `apps/cloud-workers-go/Dockerfile`: build+copy settlement-feedback-worker 二进制。
- `infra/docker/docker-compose.aegisdrive-final.yml`: 新增 cloud-settlement-feedback-worker 服务
  (real DB + real chain reader + transitionexec executor, 2.5s poll)；mysql 服务加 --log-bin-trust-function-creators=1
  (up79 前置)。

## 2. 验证（real，可复现）
| 项 | 结果 | 证据 |
|---|---|---|
| TestUp79RealDB | PASS | migration-tests.txt |
| TestUp78RealDB | PASS（日志含 "up79 rejects synthetic-anchor SETTLED"） | migration-tests.txt |
| up79 应用到生产库 | schema_migrations=79, trigger INSERT/UPDATE 存在 | production-db-state.txt |
| settlement-feedback-worker 镜像构建 | 成功 | docker-ps.txt |
| worker 容器运行 | Up (生产 daemon 存在 → GAP-2 容器级闭合) | docker-ps.txt |
| worker 启动日志 | 3 条假锚 handoff 全部 EVIDENCE_ROOT_MISMATCH→BLOCKED（fail-closed 实演） | worker-logs.txt |
| 遗留假锚数据清理 | settlement_record 0 行（备份在 pre-cleanup-backup/） | production-db-state.txt |
| 回归 | PASS=19 FAIL=0 | regression-no-vehicle.txt |
| 8545 Clique / 8555 QBFT | 8545 block 0x308d；8555 block 0x1aa3 peerCount=4 + 4 validators (D3) | chain-verification.txt |

## 3. GAP 对账
- **GAP-1（BLOCKER）部分消除/换态**：
  * DB 侧约束 up79 已生效：SETTLED_* 若无真实 ANCHORED evidence batch 一律拒写（含 1234567 fixture），real-DB + 生产库双验证。
  * 遗留测试注入假锚（settlement_record anchor_block=1234567, chain_tx_hash 不在链）已删除（备份）。
  * 部署的 settlement-feedback-worker 对 3 个假锚 handoff 全部 fail-closed BLOCKED：这条"假 SETTLED_TRUSTED 建立在假锚上"
    的管道被生产 daemon + 存储约束双向阻断。
  * 但**真实链 SETTLED（on_chain_root==local_root 后写 SETTLED）仍无法产出一行** —— 见 §4 缺陷。
- **GAP-2（BLOCKER）已闭合（容器级）**：worker 有 compose 定义 + Dockerfile 构建 + 容器运行；生产 transitionexec executor 接线
  由该 daemon 持有（main.go openExecDB→transitionexec.New）。D8②⑧ 的生产触发点已存在。
- **GAP-4（MAJOR）部分**：删除了"Go 测试写生产库当生产闭环"的假路径（up79 使 TestOTAE2E 假 SETTLED 无法落库）；
  但 canonical 从生产 daemon 产出真实 SETTLED 因 §4 缺陷未打满。
- **GAP-5（MAJOR）部分**：8555 4-validator QBFT 基础设施实证（validators+peerCount）；真实 OTA 结算 canonical 未在 8555 产出（受 §4 根因阻塞，非环境不可用）。

## 4. 诚实限制（失败关闭，不注水）
**发现一处真实生产缺陷（位于任务 ALLOWED PATHS 之外）**：
chain.Client.GetBatchOnChain (apps/cloud-workers-go/internal/chain/client.go) 对真实已锚定 batch 返回 root="" err=nil：
- 生产 batch `BATCH-1786214164271560426-evidence-worker` 与实测新锚 batch 均如此。
- 锚定 tx 真实在链 (status 0x1, to=registry)，但 eth_call getBatch 返回 0x 且锚定 tx 无 EvidenceBatchRegistered 事件。
- 直接后果：RealChainReader.GetOnChainRoot 永远读不到非空 root → RebuildAnchorReceiptFromChain 无法确认
  on_chain_root==local_root → 部署 worker 对一切真实 handoff fail-closed BLOCKED（安全，但无法产出真实 SETTLED 行）。
该缺陷在 cloud-workers-go/internal/chain(+deposition)，超出本卡 ALLOWED PATHS（仅授权 cloud-api-go/internal/...），
未授权修复。已如实记录 (§3.6 realchain-root-readback-defect.txt)，留待独立授权修复卡。

## 5. 合规与边界
- 未用 mock/fallback 掩盖；证据全部 real（real-DB 读回 + 真实链 RPC + 部署容器日志）。
- 未创建 hermes-verify-* 脚本；probe 为临时诊断，已删除未入库。
- 未触碰 docs/baseline|governance|evidence/archive|tasks/completed；未 git add -A（只 add 本任务文件）。
- 清理的假锚数据已备份至 evidence/v29/v292-fix-settle/pre-cleanup-backup/。
- 区块链未进入每次实时通信关键路径（链=跨主体信任锚，非认证替代）的原则未变。

## 6. FINAL STATUS
**PARTIAL（IMPLEMENTED_VERIFIED for GAP-1/2 存储+部署层；生产真结算 canonical NOT_VERIFIED due to §4 external defect）**
- 可执行 BLOCKER 消除（up79 + 部署 worker + 假锚 cleanup + fail-closed 实证）：已验证。
- 真实链 SETTLED 产出一行：阻塞于链读回缺陷（外部路径），未授权修复，不注水 PASS。
