# AegisDrive ISE-R / V2.9.2 audit-FIX-V292-SETTLE 独立复验 安全审计报告
> 日期: 2026-08-09 03:03 (+08:00)
> 任务: kanban t_f385130c (audit-FIX-V292-SETTLE 复验, run 112) | 角色: auditor(只读复验)
> 分支: main @ HEAD f79f617 | 模式: 只读核对 + real-DB 只读 SELECT + live RPC 只读查询
> 结论: 需人工复核
> 审计人不变性: 全程无 git 写操作、无容器启停、无源码/迁移/配置/测试修改、无 hermes-verify-* 脚本

## 0. 核对起点声明
- 开工先读(rule 6): closed-loop-audit-final.md (evidence/v29/v292-final-closedloop/, HEAD 2d2ff73 引用),
  对账 GAP-1(BLOCKER)/GAP-2(BLOCKER)/GAP-4(MAJOR)/GAP-5(MAJOR);
  FIX-V292-SETTLE-01 七件套 (evidence/v29/v292-fix-settle/20260809-024833/);
  FIX-V292-SETTLE-01 final-report.md 结论 PARTIAL(可执行 BLOCKER 消除已验证; 生产真结算 canonical 受外部链读回缺陷阻塞)。
- 授权状态(本卡 body 明示): 只读核对; real-DB 只读 SELECT + live RPC 只读查询 + checksums 校验合法;
  不启停容器; 写 evidence/v29/v292-fix-settle-audit/; 不写 git; 禁 hermes-verify-*。
- 卡 BASE COMMIT 明示「读其 evidence 的 BASE COMMIT 字段」→ FIX final-report 自报 BASE=2d2ff73,
  HEAD(实现终态)=fb28c34; 后续 f79f617=evidence 提交。本审计本次提交链核对该三值。

## 1. 分支 / HEAD / 提交链 / 边界
- 分支 main; HEAD = f79f617 (docs(evidence): FIX-V292-SETTLE-01 seven-piece evidence + final-report)。
- 提交链线性核验:
  * BASE 2d2ff73 存在且为 fb28c34 祖先 (git merge-base --is-ancestor 2d2ff73 fb28c34 = exit 0)。
  * 2d2ff73..fb28c34 段含: 7233c70(V2X-01 evidence)/e4b8f69(V2X-01)/cca23e9(V2X-01 GAP-3) 为并行线已汇入,
    + fx 1d1d426(up79) + fb28c34(deploy worker)。链线性无 merge。
  * parent 链: 1d1d426→7233c70; fb28c34→1d1d426; f79f617→fb28c34 (命中断言)。
- 提交边界(scope 干净):
  * 1d1d426 (up79): 仅 migrations.go(58+)+up78_integration_test.go(36±)+up79_integration_test.go(106+)
    且全部在 apps/cloud-api-go/internal/infrastructure/migrations/ 内(卡 ALLOWED)。
  * fb28c34 (deploy worker): cloud-workers-go/Dockerfile + infra/docker/docker-compose.aegisdrive-final.yml
    (final-report §0 已如实记录卡 ALLOWED 路径与实际路径差异, 未掩盖)。
- 迁移链治理: migrations.go 注册表 = 1..59 ∪ 64..79; **60/61/62/63 不含**(RM2 预留槽未占, 合规)。
  与 FIX + 前闭环审计声明一致。

## 2. 证据文档清单
| 文档 | 角色 | 独立核对 |
|---|---|---|
| closed-loop-audit-final.md | BLOCKER 缺口源 | 全读 GAP-1/2/4/5 |
| FIX-V292-SETTLE-01 seven-piece (20260809-024833/) | 实现方证据 | checksums 重算全部 12 个主件匹配 + 逐文件读 |
| pre-cleanup-backup/ (settlement_record/outbox_fake_backup.txt) | 备份 | 文件在级联目录, 重算 hash 与 checksums.sha256 记录一致 |
| 生产 MySQL 3307: schema_migrations/settlement_record/settlement_outbox/audit_reconstruction_bundle/evidence_anchors/operations | 事实源 | §3 只读直查非转引 |
| live RPC 8545 Clique / 8555 QBFT | 事实源 | eth_getTransactionByHash/getValidators/net_peerCount/eth_blockNumber |
| 源码(repo) | 事实源 | migrations.go up79 / up79_integration_test.go / worker main.go / Dockerfile / compose |

## 3. 逐项独立复验(卡 6 点 + 证据真实性)
### 3.1 checksums 可重算性
- checksums.sha256 内 12 个主件(chain-verification/commands/docker-ps/environment/final-report/
  git-commits/migration-tests/production-db-state/realchain-root-readback-defect/regression-no-vehicle/
  timestamp/worker-logs) 重算 SHA256 **全部与记录一致** → 无注水(主件)。
- 两备份文件记录在 checksums.sha256 为 `pre-cleanup-backup/settlement_*backup.txt` (相对时间戳目录), 但实际文件
  位于级联目录 evidence/v29/v292-fix-settle/pre-cleanup-backup/。**(MINOR) 文件真实存在且内容哈希与记录一致
  (已独立重算 settlement_record_fake_backup=F8762034..., outbox_fake=DC3DBB0A...), 仅 checksums.sha256 相对路径
  在 evidence 时间戳目录内不可解析 → 七件套完整性满足但路径引用有隐患。**

### 3.2 卡点 四: up79 DB 约束生效 — **PASS(独立确认)**
- 生产库 schema_migrations: version=79 create_settlement_anchor_finality_constraint 已应用 (id=75, 2026-08-08 18:38:00)。
- information_schema.TRIGGERS: settlement_record 上 trg_settlement_require_anchor_insert/update 均存在 (BEFORE INSERT/UPDATE)。
- 源码 up79 (migrations.go:4449): 对 state LIKE 'SETTLED%' 要求 evidence_batches 关联行 status='ANCHORED' AND
  tx_hash<>'' AND block_number>0, 否则 SIGNAL 45000。逻辑与卡点"无真实 anchor 禁 SETTLED"逐字吻合。
- 负面路径实证: migration-tests.txt L152 = `up79 rejects synthetic-anchor SETTLED as expected: Error 1644 (45000):
  settlement SETTLED requires a genuinely ANCHORED evidence batch (D2 anchor hard rule; ref denied)`(up78_integration_test.go:144),
  且 TestUp79RealDB PASS(25.45s)。up79_integration_test.go 源码含合法锚/假锚fixture(1234567)/非SETTLED不受限/幂等 4 分支。
- 生产 daemon fail-closed 实证: settlement_outbox 3 行 BLOCKED, last_error=EVIDENCE_ROOT_MISMATCH...BLOCKED(D2 hard rule),
  worker_id=settlement-feedback-worker, processed_at=2026-08-08 18:40:50, 与 worker-logs.txt 3 条 BLOCKED 一一对应。

### 3.3 卡点 二: settlement-feedback-worker 已部署 + 生产 daemon 消费 handoff — **PASS(容器级)**
- compose 定义: infra/.../docker-compose.aegisdrive-final.yml:264 cloud-settlement-feedback-worker;
  entrypoint=["settlement-feedback-worker"](L282); depends_on mysql(healthy)+besu; 2.5s poll。
- Dockerfile: cloud-workers-go/Dockerfile L14 build + L26 COPY settlement-feedback-worker。
- 容器实况: docker ps 含 aegisdrive-cloud-settlement-feedback-worker (Up 19 min);
  docker inspect image=aegisdrive-cloud-settlement-feedback-worker:latest entry=[settlement-feedback-worker]。
- 生产消费: worker 启动 recovered_handoffs=3, 对 3 个 ANCHOR_FINALIZED handoff 均 fail-closed BLOCKED →
  **由部署 daemon 消费 outbox 的 ANCHOR_FINALIZED handoff, 非 Go 测试写库**(GAP-2 容器级闭合成立)。

### 3.4 卡点 三: 生产 transitionexec 由部署 daemon 驱动(非 fake) — **PARTIAL(接线真, 未实际执行)**
- worker main.go: import transitionexec(L19); `executor := transitionexec.New(execDB)`(L72);
  文档注明"PRODUCTION TransitionExecutor" (L40/L63)。**无 Fake/fake 引用** → 非 fakeTransitionExecutor。
- 限制: 因真实链根读回缺陷, 无任何真 SETTLED 产出, **transitionexec 尚未被生产 daemon 实际触发一次**;
  接线存在、执行未达。如实记录为"接线真/执行未证"。

### 3.5 卡点 一: settlement_record 无假锚 — **NOT 完全消除(GAP-1 未完全闭合)**
- settlement_record 生产库 = **0 行**(只读 SELECT count=0)→ 清洗面为 settlement_record 已清空。✓
- **但被 GAP-1 点名的假锚数据仍存活于两张投影表(只读直查):**
  * audit_reconstruction_bundle (3 行 = 89acaaa3/2b2fe606/1b35390a 三个 OTA operation):
    anchor_block_number=**1234567**, anchor_tx_hash=9dac3120/8c40cd1c/95a53f2b(null on_chain_root/chain_tx_hash)。
  * evidence_anchors(该三 OTA 证据行): anchor_status=**PENDING**, block_number=**500**, tx_hash=9dac3120/8c40cd1c/95a53f2b。
- live eth_getTransactionByHash: 0x9dac3120b5fce659f677dd78d1a2f8a7f3ad178839548331ea2d073cffc8ae85 在 8545 与 8555
  **均返回 null**(独立复跑)→ 该 hash 仍非任何链真实交易。
- audit_reconstruction_bundle.anchor_block_number 与 evidence_anchors.block_number **500 vs 1234567 矛盾仍结构存在**。
- settlement_record 清洗未覆盖 audit_reconstruction_bundle/evidence_anchors(pre-cleanup-backup 只有
  settlement_record + settlement_outbox 两个文件)。→ **GAP-1 的"审计链结算/锚定段不可信"未被完全消除。**

### 3.6 卡点 五: 结算 canonical 打到 QBFT 8555 — **NOT MET(GAP-5 未闭合)**
- CHAIN_RPC_URL=http://besu:8545 (configs/env); worker-logs.txt 首行 chain_rpc=http://besu:8545 → **worker 指向 8545 Clique 单链, 非 QBFT 8555**。
- 真实结算 canonical 未在 8555 产出(settlement_record=0 无真 SETTLED; 受 §3.7 链读回缺陷阻塞, 非 QBFT 环境不可得)。
- 8555 QBFT 终局设施: live net_peerCount=0x4, eth_blockNumber=0x1c53 (独立复跑; 与 chain-verification 一致), D3 4-验证者存在;
  但结算 canonical 未实际打到 8555 → receipt+finality 跨验证者证据**不存在**。

### 3.7 卡点 六: GET /operations 无矛盾 block 号 — **NOT 证(数据矛盾源仍在, live API 401 未得响应)**
- 生产 operations 3 行(89acaaa3/2b2fe606/1b35390a)均为 COMPLETED; settlement_record 清空。
- 但 GET /operations/AuditBundle 重建读 audit_reconstruction_bundle, 该表 anchor_block=1234567 + 假 tx 仍在(§3.5),
  与 evidence_anchors(PENDING block=500)矛盾源未除。
- live GET /api/v1/operations/{id}(8000) 返回 **401**(需登录 JWT; 无凭据非授权), 未能直接读响应。
  → fail-closed: 该点记为 NOT_VERIFIED(反向: DB 投影矛盾源仍在, 不能证明矛盾已消除)。

### 3.8 卡点 二回归 + 其余
- regression-no-vehicle.txt: PASS=19 FAIL=0(独立读; Docker 完整栈)。
- up78 结算 outbox 存储 + evidence 真实锚定管道(evidence_anchors 33 ANCHORED / 9 PENDING)存在。

## 4. 迁移链记录完整性
- 源码注册表 1..59∪64..79, 60/61/62/63 空(合规)。
- 生产 schema_migrations 最新=79; 测试迁移日志 1..79 连续应用(1..59 后接 64..79, 跳过 RM2 预留槽)。
- up79 trigger 幂等(重跑 RunMigrations 通过, up79_integration_test 分支 4)。

## 5. 缺口列表(GAP-N)
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| A-AUDIT-1 | BLOCKER | GAP-1 假锚数据未完全消除: audit_reconstruction_bundle(3 行 anchor_block=1234567 + 假 tx 9dac3120 等)与 evidence_anchors(OTA PENDING block=500,tx=9dac3120)仍未清洗; 9dac3120 在 8545/8555 均查无交易({3.5}) | 审计链结算/锚定段仍对这三 operation 显示假锚与 500-vs-1234567 矛盾; D8⑥⑦ 未达; "生产真闭环"仍不可信 | 对 3 个 OTA operation 的 audit_reconstruction_bundle + evidence_anchors 假锚行做同行清洗(备份), 或由部署 daemon 用真实 receipt 回填 ANCHORED; 补齐七件套清洗面 |
| A-AUDIT-2 | BLOCKER | 结算 canonical 未打到 QBFT 8555: worker CHAIN_RPC_URL=8545, 无真 SETTLED({3.6}) | GAP-5 receipt+finality 跨验证者证据不存在; 联盟链终局结算未实证 | 修外部链读回缺陷(cloud-workers-go/internal/chain GetBatchOnChain root 读回), 指向 8555 重跑 OTA 结算 canonical, 出示 receipt+finality |
| A-AUDIT-3 | MAJOR | 生产 transitionexec 接线真但从未被 daemon 实际执行(无真 SETTLED)({3.4}) | D8⑧ 生产触发点存在但"结算改变下一 Authorization"无实证落库 | 在修链读回后由部署 daemon 真实驱动一次 transitionexec 落库并出示 evidence |
| A-AUDIT-4 | MINOR | checksums.sha256 中两备份文件相对路径在 evidence 时间戳目录内不可解析(实际在级联目录)({3.1}) | 七件套完整性依"跨目录手动定位"满足, 自动重验脚本可能报缺 | 修正 checksums.sha256 相对路径或复制备份至时间戳目录内 |
| A-AUDIT-5 | INFO | GET /operations live 401 未授权, 未取得 API 回复直接证据({3.7}) | 卡点六无法按 HTTP 层直接判定 | 由带 JWT 的正式 e2e 脚本验证 /operations 对三 operation 无矛盾块号 |

## 6. 结论
**需人工复核(二元: 非 PASS; fail-closed)**

尽管 FIX-V292-SETTLE-01 交付: up79 约束真实生效(PASS)、worker 容器级部署与生产 daemon 消费
ANCHOR_FINALIZED handoff 均独立证实(卡点二/四 PASS)、迁移链合规、提交边界干净、partially 诚实声明(
最终 PARTIAL 未注水), **但卡六个 BLOCKER 中两个未闭合**:
- **GAP-1(BLOCKER) 未完全消除**: 假锚投影数据(audit_reconstruction_bundle block=1234567 + 假 tx 9dac3120,
  evidence_anchors PENDING block=500)仍存活, 且 9dac3120 经 8545/8555 独立 live 回读均为 null。
  卡点六"无矛盾 block 号"的数据源仍在 → 不满足"任一 BLOCKER 未消除即 FAIL"。
- **GAP-5(MAJOR) 未闭合**: 结算 canonical 未打到 QBFT 8555(worker 指向 8545), 无真 SETTLED(receipt+finality 缺失)。
- 卡点三生产 transitionexec 接线为真但从未被实际执行(受 GAP-1 假根读回缺陷阻塞)。

对六点的二元判定: #1=NOT(NOT 完全), #2=PASS, #3=PARTIAL, #4=PASS, #5=NOT, #6=NOT_VERIFIED。
→ 不能给 PASS; 依 fail-closed 判 **需人工复核**, 并建议:
过渡阶段可对"GAP-1 已执行存储/部署层消除"给予 PARTIAL 认可, 但"生产真结算闭环"必须修
cloud-workers-go/internal/chain GetBatchOnChain 根读回缺陷 + 指向 8555 重跑后方可显示为已消除。
下游(IFINAL-V292-REAUDIT / 任一 CLOSED 声明)不解锁, 直到 A-AUDIT-1/A-AUDIT-2 关闭。

## 7. 审计不变性声明
- 全程只读核对 + real-DB 只读 SELECT + live RPC 只读查询 + checksums 重算 + git rev-parse/log/show/merge-base/status。
- 唯一新增落盘 = evidence/v29/v292-fix-settle-audit/20260809-030337/ (本报告 + checksums.sha256)。
- 未修改任何源码/迁移/配置/测试/合约/DB 对象; 未执行 git 写操作(无 add/commit/push/reset/checkout/stash/clean);
  未 start/stop/reset 任何容器; 未创建任何 hermes-verify-* 或临时脚本常驻仓库。
- DB 连接仅用 env 中既有 MYSQL_USER/DB 只读查询, 未改动数据; 所有"文件:行"/DB 值/链上值均来自本审计现场直接读取。

— auditor, 2026-08-09
