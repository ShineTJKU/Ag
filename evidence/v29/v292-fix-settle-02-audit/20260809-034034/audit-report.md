# AegisDrive ISE-R FIX-V292-SETTLE-02 整改复验 安全审计报告

> 日期: 2026-08-09 03:40 (+08:00) | 任务: kanban t_38be1f80 (audit-FIX-V292-SETTLE-02 复验, run 115)
> 角色: auditor(只读复验) | 分支: main @ HEAD 39851ac7 | 模式: 只读核对 + real-DB 只读 SELECT + live RPC 只读查询 + checksums 重算
> 结论: FAIL(需人工复核) — A-AUDIT-1 已消除; A-AUDIT-2 / A-AUDIT-3 未消除(生产闭环仍 BLOCKED)
> 审计人不变性: 全程无 git 写操作、无容器启停、无源码/迁移/配置/测试修改、无 hermes-verify-* 脚本

## 0. 核对起点声明
- 开工先读(rule 6): docs/project-history/implementation/ 最新 final_acceptance 与 evidence —— 本项目整改链为
  evidence/v29/ 下 FIX 系列。本次以两个权威起点为准:
  * 反对照基线: evidence/v29/v292-fix-settle-audit/20260809-030337/audit-report.md(A-AUDIT-1/2/3 定义,
    FAIL / 需人工复核)
  * 本卡审计对象: evidence/v29/v292-fix-settle-02/20260809-032615/ (FIX-V292-SETTLE-02 七件套, final-report 自判 PARTIAL)
- 授权状态: 本卡 body 明示只读复验; TEST COMMANDS = live RPC 8545/8555 独立回读 + real-DB 只读 SELECT
  + docker ps + checksums 重算。GO TEST 未在卡 TEST COMMANDS 内, 依审计员硬边界"未经卡明确要求不执行测试", 本轮未重跑 go test,
  仅做文件/提交/证据真实性核对(integration-validator 重跑职责)。
- 卡 BASE COMMIT 声明「读 FIX-V292-SETTLE-02 卡 result 声明的 HEAD」→ 实现方 final-report §HEAD 自报 f79f617;
  实际证据被 39851ac7 提交承载(见 §1)。对账三值: 2d2ff73(BASE)/f79f617(git-head.txt)/39851ac7(evidence 承载提交)。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 main; HEAD = 39851ac7 (docs(evidence): FIX-V292-SETTLE-02 seven-piece + final-report (PARTIAL))。
- 提交链线性核验(git log --oneline --all):
  39851ac7 -> c3f4a4b -> f79f617 -> fb28c34 -> 1d1d426 -> 7233c70 (全部单亲, 无 merge)。
  * 39851ac7^ = c3f4a4b (git rev-parse 39851ac7^) → evidence 提交在链式上紧跟代码修复。
  * f79f617(START-01 evidence) -> c3f4a4b(deploy worker) 为 FIX-SETTLE-01 终端; c3f4a4b 仅含
    internal/chain/client.go(+9/-1, GetBatchOnChain fail-loud) + getbatch_readback_test.go(新) — 任务 ALLOWED 路径内, scope 干净。
  * BASE 2d2ff73 为 39851ac7 祖先 (git merge-base --is-ancestor 2d2ff73 39851ac7 = exit 0)。
- 工作区卫生: `git status --short` 显示大量无关删除(.codebuddy/.tmp_research... 等 TASK-002 只分类遗留),
  与本审计对象无关; evidence/v29/v292-fix-settle-02/ 无未提交变更(七件套已干净入库)。命令路径无错误, 用真实路径重跑。

## 2. 证据文档清单(七件套完整性)
| 文档 | 角色 | 独立核对 |
|---|---|---|
| 20260809-032615/checksums.sha256 | 校验源 | 15 条目全部重算 SHA256 一致(match=15 mismatch=0 missing=0) |
| 20260809-032615/final-report.md | 实现方结论 | 自判 PARTIAL(诚实, 非注水 PASS) |
| 20260809-032615/commands.txt | 操作记录 | 逐条与 DB/RPC 现场一致 |
| 20260809-032615/realchain-wiring-test-transcript.txt | 8555 真锚测试 | PASS(4.11s) |
| 20260809-032615/realchain-finality-cross-validator.txt | 跨验证者 | 4 验证者 + net_peerCount=0x4 |
| 20260809-032615/root-cause-readback-and-config.md | 根因 | 与 live probe + env 现场一致 |
| 20260809-032615/pre-cleanup-backup/*.sql (2 个) | 备份 | 重算 hash 与 checksums.sha256 记录一致(0fad7ab1/66e50df2) |
| 20260809-032615/docker-ps.txt | 容器 | 与 live docker ps 一致(worker Up 58 min) |
| 20260809-032615/git-head.txt | 提交 | 记录 f79f617(实现时点), 证据随后 39851ac7 入库(MINOR, 见 §5) |
| 源码(repo) | 事实源 | client.go / getbatch_readback_test.go / chainreader_realchain_test.go |

## 3. 逐项独立复验(卡 6 点 + 证据真实性)

### A-AUDIT-1 消除复核 — PASS(独立确认已消除)
- audit_reconstruction_bundle 3 行(89acaaa3/2b2fe606/1b35390a, 完整 operation_id): anchor_block_number=0,
  anchor_tx_hash(清为 '' → IS NULL 判 0), settlement_result=''。live 独立 SELECT COUNT:
  arb_total=3, arb_block1234567=0, arb_settled=0。→ 1234567 假块与 SETTLED_* 假结算不存在。
- evidence_anchors 9 行(FAKE_ANCHOR_CLEANED): tx_hash=NULL, block_number=NULL, block_hash=NULL,
  failure_reason='FAKE_ANCHOR_CLEANED: tx not on any live chain (8545/8555)...'。
- live eth_getTransactionByHash(0x9dac3120...) 8545 与 8555 均返回 result:null(独立 Invoke-WebRequest 回读)。
  → 假 tx 无存活链会话。500-vs-1234567 结构矛盾随证据_anchors block_number=NULL 消除。

### A-AUDIT-2 消除复核 — NOT MET(生产闭环未消除)
卡准则(逐字): worker CHAIN_RPC_URL 指向 8555 QBFT; 结算 canonical 在 8555 有真 SETTLED(receipt+block_number+finality 跨验证者)。
- 生产 worker env(docker inspect 实况): CHAIN_RPC_URL=http://besu:8545, AEGIS_CHAIN_RPC_URL=http://besu:8545,
  AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY=0x7Bc7615F(no-code bogus), ANCHOR_SIGNER_ADDRESS=0xB415fAf4(无 ANCHOR_WRITER_ROLE)。
- 生产配置 configs/env/platform.local.env: 同上 8545 + bogus registry + wrong signer。→ 未重指向 8555。
- 生产 settlement_record: COUNT=0 行; 匹配 SETTLED% = 0。settlement_outbox 3 op 全 BLOCKED(EVIDENCE_ROOT_MISMATCH, D2 hard rule)。
- worker 日志: 3 handoff 均 BLOCKED "on_chain_root != local_root ... tx_hash alone is never anchoring SOP §8.5"。
- 8555 真 SETTLED_TRUSTED 存在, 但为 Go 测试 TestRealChainWiring_AnchoredSettlesTrusted 锚定测试批次
  (wire-<时间戳>), 非生产 settlement_record 行, 非生产 daemon 驱动, 亦非 3 个 OTA 结算。
→ 卡准则(a) worker 未指向 8555(b) 生产 canonical SETTLED 无。A-AUDIT-2 生产消除证伪。

### A-AUDIT-3 消除复核 — NOT MET
卡准则: 生产 transitionexec 由部署 daemon 真实驱动落库(settlement_record 真行 + transition 落库)。
- 生产 settlement_record=0 → 无真行; 无任何 SETTLED 产出 → daemon transitionexec 从未触发(worker 全 BLOCKED)。
→ A-AUDIT-3 未消除。

### 四点 七件套完整性 — PASS
- checksums.sha256 15 条全重算匹配; pre-cleanup-backup/ 在时间戳目录内, 相对路径可解析(无 A-AUDIT-4 复发)。
- 备份含 arb 3 INSERT + eva 9 INSERT 原值; 与现场清洗方向一致。

### 五点 卡点回归(up79 约束 / worker 运行 / 迁移链合规)
- 生产 schema_migrations: MAX(version)=79(create_settlement_anchor_finality_constraint), count=75
  (= 1..59∪64..79, 60/61/62/63 RM2 预留槽未被占) → up79 约束已应用, 迁移链合规。
- 无新迁移号(未含 80+), FIX-V292-SETTLE-02 为 DB 数据清洗 + Go 代码修复, 未加迁移 → 无需 A1 新登记。
- 生产 worker 容器 aegisdrive-cloud-settlement-feedback-worker Up 58 min, entry=[settlement-feedback-worker], 运行中。
- code-tests(card 主张): chain/deposition 双 ok(未重跑, 仅记录)。

### 六点 fail-closed
- A-AUDIT-1 已消除; A-AUDIT-2(BLOCKER) 生产未消除 → 依卡规则"任一 BLOCKER 未消除即 FAIL, 不注水 PASS"。
- 8555 真锚/真结算 capability 已实证(代码读回修复 + 真链测试), 但生产重指向/生产结算 canonical 未达。

## 4. 迁移链记录完整性
- 注册表(源码 migrations.go): 1..59 ∪ 64..79, 无 80+; 60/61/62/63 空槽未被占用(合规)。
- 生产 schema_migrations 75 条 = 59+16, 无新增; FIX-V292-SETTLE-02 未引入迁移。
- up79 触发器/约束在生产库存在(version=79)。

## 5. 缺口列表(GAP-N, 每条: 现象+影响+消除方式)
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| GAP-A | BLOCKER | A-AUDIT-2 生产未消除: 生产 worker 仍 CHAIN_RPC_URL=8545 + bogus registry 0x7Bc7615F + 无角色 signer; 生产 settlement_record=0; 3 op 全 BLOCKED | GAP-5 联盟链终局结算 canonical 未在 8555 产出 receipt+finality; "生产真结算闭环"不可证 | 需将生产栈重部署至 QBFT topology(worker RPC→8555, registry→0xda325e0f, signer→0x7e42dee role-holder, qbft-net 可达), 由生产 daemon 对真锚批次产出真 SETTLED 并落库 settlement_record 真行 + 出示 receipt+block+finality 跨验证者证据 |
| GAP-B | MAJOR | A-AUDIT-3 未消除: 无生产真 SETTLED → 生产 transitionexec 从未被 daemon 驱动; settlement_record 真行缺失 | D8⑧"结算改变下一 Authorization"无实证落库 | 在 GAP-A 重部署后由生产 deployment daemon 真实驱动一次 transitionexec 落库(settlement_record 真行 + transition 证据) |
| GAP-C | MINOR | git-head.txt 记录 f79f617, 而承载七件套的提交为 39851ac7(实现时点 vs 证据提交时点) | 外部自动重验若仅读 git-head.txt 可能误判 HEAD | 审计/集成证据在迭代中可注明"实现时点 HEAD + 证据提交 HEAD"双值; next-round 记录当前 39851ac7 |
| GAP-D | INFO | 验收卡定义 A-AUDIT-2 消除 = "worker 指向 8555 + 生产 canonical SETTLED", 而实现卡按"读回修复 + 8555 capability 实证"自判 PARTIAL——两卡对"消除"口径不同 | 消除判定歧义 | 明确以本复验卡口径为准(生产闭环); 或调整卡定义并在 FIX 卡 result 中声明 |

## 6. 结论
**FAIL(需人工复核) — 二元, 非 PASS**

独立复验确认:
- A-AUDIT-1(BLOCKER): **已消除** — 假锚清洗完整(arb=0/1234567=0/SETTLED=0, eva=9 CLEANED), 假 tx live 双链回读 null。
- A-AUDIT-2(BLOCKER): **未消除(生产)** — 生产 worker 仍指向 8545 bogus registry + 无角色 signer, settlement_record=0,
  3 OTA 全 BLOCKED; 8555 真锚能力仅测试证明, 非生产 canonical 落库。
- A-AUDIT-3(MAJOR): **未消除** — 无生产真 SETTLED → 生产 transitionexec 未驱动落库。
- 七件套完整性 PASS(checksums 全匹配, 备份在目录内可解析, 证据诚实非注水)。
- 迁移链合规(1..59∪64..79, 无 60-63, 无 80+); up79 生效; worker 容器运行。
- 代码修复(c3f4a4b GetBatchOnChain fail-loud)真实且进入提交链, chainreader_realchain_test.go 为真链测试(锚定真批次→SETTLED_TRUSTED)。

因 A-AUDIT-2(BLOCKER) 生产闭环未消除, 依本卡 fail-closed 规则不给 PASS。
**FINAL-V292-REAUDIT 不解锁**, 直到生产栈重部署至 QBFT 8555 后由部署 daemon 出具生产 canonical SETTLED + transitionexec 落库证据。

## 7. 审计不变性声明
- 全程只读核对 + real-DB 只读 SELECT(docker exec mysql, 仅读)+ live RPC 只读回读(Invoke-WebRequest eth_getTransactionByHash)
  + checksums 重算 + git rev-parse/log/merge-base/ls-tree/status/show + docker inspect/logs + docker ps。
- 唯一新增落盘 = evidence/v29/v292-fix-settle-02-audit/20260809-034034/ (本报告)。
- 未修改任何源码/迁移/配置/测试/合约/DB 对象; 未执行 git 写操作(无 add/commit/push/reset/checkout/stash/clean);
  未 start/stop/reset 任何容器; 未创建任何 hermes-verify-* 或临时脚本; 全凭 live 命令输出与文件实读。

— auditor, 2026-08-09 03:40
