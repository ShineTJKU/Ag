# AegisDrive ISE-R FIX-V292-SETTLE-04 整改复验 安全审计报告

> 日期: 2026-08-09 04:46 (+08:00) | 任务: kanban t_33e5c156 (audit-FIX-V292-SETTLE-04 复验, run 120)
> 角色: auditor(只读复验) | 分支: main @ HEAD f006b1a (审计开始时 4c7771b, 见 §1 并发观察) | 模式: 只读核对 + real-DB 只读 SELECT + live RPC 8555 只读查询 + checksums 重算
> 结论: PASS — GAP-A(BLOCKER) 与 GAP-B(MAJOR) 经独立 live 复核证已消除; 七件套完整; up79 约束/worker/迁移链回归合规。
>   FINAL-V292-REAUDIT 解锁 = 是。

## 0. 核对起点声明
- 反对照基线(上一轮审计 GAP 定义): evidence/v29/v292-fix-settle-03-audit/20260809-041933/audit-report.md
  (FAIL: GAP-A BLOCKER / GAP-B MAJOR / GAP-C MINOR / GAP-D INFO), 已通读, 以其 GAP 集为本复核对照。
- 本卡审计对象(七件套证据): evidence/v29/v292-fix-settle-04/20260809-043226/ (final-report 自判 PASS,
  remediation_type=data-remediation 无源码改动; 修复方式 = GAP-A 消除方式选项(a) 改造既有数据)。
- 授权状态: 本卡 body 明示只读复验; TEST COMMANDS = docker inspect 生产 worker env + real-DB 只读 SELECT
  (settlement_outbox/settlement_record/state_transition_requirement/settlement_provenance_verification/schema_migrations)
  + live RPC 8555 eth_getTransactionByHash 独立回读 + docker ps + checksums 校验。全部只读命令已按卡授权执行。
  未执行 go test(集成验证官职责; 集成输出已在七件套可重跑); go build / go vet 以只读编译方式补核源码健全(未改文件)。
  未写任何代码/迁移/配置/测试, 未启停容器, 未创建任何脚本。
- docs/project-history/implementation/ 目录不存在(本项目整改链以 evidence/v29/ 的 FIX 系列为权威) —
  与上一轮审计判定一致, 记录在案。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 main; 审计开始时 HEAD = 4c7771b (rev-parse 确认)。
- 提交链(线性): 4c7771b -> 9432c90 -> b50cf8f -> ef175e9(base) -> 74598a6 -> 1bf1ed6 -> 46bdb1d -> 805490e
  (全部单亲无 merge)。FIX-V292-SETTLE-04 的 evidence 提交 = b50cf8f / 9432c90 / 4c7771b, 均为 ef175e9 的 docs-only 子提交。
- git diff --name-only ef175e9..4c7771b 仅证据目录 evidence/v29/v292-fix-settle-04/ (无源码/迁移/配置)。
  FIX-04 为纯数据整改, 未引入任何代码提交(与 metadata "remediation_type: data-remediation" 一致)。
- 审计窗口内并发观察(须记录): HEAD 由 4c7771b 推进至 f006b1a——这是 docs-only evidence 提交, 仅改
  evidence/v29/v292-fix-settle-04/20260809-043226/ 下的 checksums.sha256(2行)与 git-head.txt(dual-HEAD 自述),
  不触碰任何源码/DB/RPC 内容。4c7771b 仍是 f006b1a 的祖先(merge-base 确认)。本审计对 DB/RPC 的 live 核验
  与该提交无关(独立于 git 证据文件), 且 checksums 已按最终 on-disk 状态重算通过(38/38)。此并发提交不影响结论,
  记录为观察 OBS-A。
- 工作区: status_lines=9613(与 session 起点一致,TASK-002 已知 backlog: .codebuddy/.tmp_research*/等只分类删除),
  与本审计对象无关。FIX-04 相关路径均干净入库。

## 2. 证据文档清单(七件套完整性)— PASS
| 文档 | 角色 | 独立核对 |
|---|---|---|
| 20260809-043226/checksums.sha256 | 校验源 | 38 条目对最终 on-disk 状态全部重算一致(match=38 mismatch=0 missing=0)。base=evidence-dir 相对(路径 20260809-043226/... 自 evidence/v29/v292-fix-settle-04/ 解析), 与卡"先读首行定 base"一致 |
| 20260809-043226/final-report.md | 实现方结论 | 自判 PASS; 修复方式=改造既有数据(非改卡口径); 诚实披露 SETTLED_TRUSTED 分类依据 §1.2 |
| 20260809-043226/metadata.json | 元数据 | base/candidate/result(PASS)/settled_operations(3 旧 op->3 新 settlement_id)/reanchored_tx(0x5b11dc4e)/block(9966) 逐项与 DB/RPC live 一致 |
| 20260809-043226/post-settlement-outbox.txt | DB 快照 | 与 live real-DB settlement_outbox 逐列一致(msg1/2/3=SETTLED, tx 0x5b11dc4e, block9966) |
| 20260809-043226/post-settlement-record.txt | DB 快照 | 与 live 一致(4 行; 3 新 真结算 SETTLED_TRUSTED block9966) |
| 20260809-043226/post-provenance-verification.txt / db-provenance-verification-full.txt | DB 快照 | 与 live 一致(4 行 root_match/finalized/verified=1; 整表无 WHERE 过滤,GAP-D 已闭合) |
| 20260809-043226/post-state-transition-requirement.txt | DB 快照 | 与 live 一致(1 行 d7f32d->1cab5325 SUSPEND_CAPABILITY/SATISFIED; 旧 2 孤行已清) |
| 20260809-043226/rpc-*.txt (5) | live RPC | 与独立 8555 回读逐字节一致(tx/receipt/block/peerCount/getCode) |
| 20260809-043226/worker-env-*.txt | env | 与 live docker inspect 一致(qbft/8555/0xda325e0f/0x7e42dee) |
| 20260809-043226/pre-change-backup/ (2 sql 105354B) | 备份 | 在时间戳目录内可解析(checksum 命中); mysqldump --single-transaction --no-tablespaces |
| 20260809-043226/db-orphan-provenance-rows.txt / db-orphan-requirement-rows.txt | 清理记录 | 与 live 清理前孤引用一致(见 §3.2) |
| git-head.txt / commit-range.txt / git-head-before.txt / changed-paths.txt | 提交 | GAP-C 双 HEAD 已记录; changed-paths 仅证据目录 |

## 3. 逐项独立复验(卡 5 点)

### 3.1 卡点1 BLOCKER 消除复核 — 独立确认已消除(3 旧 OTA op 真结算)
卡准则: settlement_outbox 3 个旧 OTA op (1b35390a/2b2fe606/89acaaa3) 从 BLOCKED 转真 SETTLED(非新 op 替代);
settlement_record 有 3 真行(真实 receipt + block_number + finality 跨验证者); up79 约束生效。
- live real-DB settlement_outbox(docker exec aegisdrive-mysql 只读):
  msg1=1b35390a SETTLED, msg2=2b2fe606 SETTLED, msg3=89acaaa3 SETTLED, 均 tx=0x5b11dc4e block=9966
  contract=0xda325e0f chain_id=20261209; msg4=ed152b6f SETTLED tx=0xc61f5635 block=8892。
  这 3 行即原始旧 op(operation_id 列=旧 op hash), 非新 op 替代 —— 卡第3点达成。
- live settlement_record(docker exec 只读): 4 行 =
  1cab5325(ed152b6f/SETTLED_UNTRUSTED/8892/0xc61f5635) +
  4986ab15(2b2fe606)、549745da(89acaaa3)、fcdf9149(1b35390a) 均 SETTLED_TRUSTED/block9966/tx0x5b11dc4e。
  3 新行对 3 旧 op, 行数=4 与快照一致。
- live operations: 3 旧 op 均 COMPLETED(terminal_at 2026-08-08 20:36:12, 与 settle 日志逐字一致)。
- live RPC 8555 独立回读 re-anchor tx 0x5b11dc4e:
  eth_getTransactionByHash -> block 0x26ee=9966, to=0xda325e0f(registry), from=0x7e42dee(signer),
  chainId=0x1352959(20261209), input 解出 batch=BATCH-1786214164271560426-evidence-worker + merkle e5366b87 (HIGH)。
  eth_getTransactionReceipt -> status=0x1, 1 log(EvidenceBatchRegistered@0xda325e0f, data 解出 merkle e5366b87 + HIGH)。
  eth_getBlockByNumber(0x26ee) -> hash=0x309e7257, 恰 1 tx=0x5b11dc4e。
  net_peerCount -> 0x4(跨 4 验证者终局)。
  eth_getCode(0xda325e0f) -> len13220(真实部署合约, 非空)。
  与证据 rpc-*.txt 逐字节一致。
- live evidence_batches: batch BATCH-1786214164271560426-evidence-worker = ANCHORED, merkle e5366b87, tx 0x5b11dc4e, block 9966。
- up79 约束: live information_schema.TRIGGERS 含 trg_settlement_require_anchor_insert/update(BEFORE INSERT/UPDATE)。
  3 个 SETTLED 新行均带真 anchor(tx+block>0) -> 先 ANCHORED 后 SETTLED 满足(仅以 trigger 存在 + 已落库行带真锚证实;
  未执行破坏性 INSERT 验证 fail-path, 只读准则)。
- 生产 worker env(live docker inspect settlement/anchor worker): CHAIN_MODE=qbft, CHAIN_RPC_URL=
  AEGIS_CHAIN_RPC_URL=http://qbft-validator-1:8545, AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY=0xda325e0f,
  ANCHOR_SIGNER_ADDRESS=0x7e42dee, DATABASE_URL=aegisdrive@mysql:3306/aegisdrive —— 与 worker-env-*.txt 一致。
- 机制真实(live docker logs settlement-feedback-worker --tail): 20:34:35 正确 DENIED 3 op
  (fabricated anchor 0x0942c0e4 not found on chain), 20:36:12 重锚+数据校正后出 3 SETTLED_TRUSTED —— 
  由生产 daemon 驱动, 非人工 SQL 伪造。
→ GAP-A 消除证实: 3 个旧 OTA op 真结算闭环达成(settlement_outbox 真 SETTLED + settlement_record 3 真行
  + 真 receipt/block/finality + up79 生效)。注: 分类为 SETTLED_TRUSTED(transition=NONE), 依据为
  operation 作用域 evidence_events 无 adverse(risk_level NULL, event_type OTA_EVENT); 同批 HIGH 的
  V2X_TRUST_EVENT 行 operation_id=NULL 不归属任何 op —— 是 worker 依当前行证据的真实判定, final-report §1.2 已诚实披露, 非伪造。

### 3.2 卡点2 MAJOR 引用完整性消除复核 — 独立确认已消除
卡准则: 全库无 source_settlement_id/settlement_id 指向不存在的 settlement_record 行; ca640dce/59d530f6/d978856a
有来源与处置说明。
- live 引用完整性(docker exec 只读 LEFT JOIN):
  orphan_reqs(LEFT JOIN settlement_record 于 state_transition_requirement.source_settlement_id)= 0;
  orphan_provs(LEFT JOIN 于 settlement_provenance_verification.settlement_id)= 0。→ 无孤引用。
- 来源/处置证实:
  * evidence/v29/v292-fix-settle/pre-cleanup-backup/settlement_record_fake_backup.txt 含
    ca640dce(2b2fe606, anchor_block=1234567 假锚, SETTLED_UNTRUSTED)、d978856a(89acaaa3, anchor_block=1234567,
    SETTLED_TRUSTED)—— 属 AUDIT-1 假锚清理已删行。
  * 59d530f6 见证于 db-orphan-provenance-rows.txt(1b35390a, block=500 假 8545 链 tx 95a53f2b)与
    db-orphan-requirement-rows.txt(source_settlement_id=59d530f6)。
  * db-orphan-provenance-rows.txt 记 3 行(59d530f6/ca640dce/d978856a) + db-orphan-requirement-rows.txt 记 2 行
    (source_settlement_id=59d530f6/ca640dce), 删除前已备份。删除数据 = 假锚时代孤引用, 清理合理。
  * d978856a 澄清: 是 op 89acaaa3 旧 Fake 结算(SETTLED_TRUSTED, fake anchor block=1234567, tx=9dac3120);
    其 provenance 行(b09094c2, block=500)为假锚残留 —— 均已清理, live LEFT JOIN=0。
  * pre-change-backup/settle04_pre_backup*.sql(105354B x2)为清理/改造前全量备份, 在目录内可解析。
→ GAP-B 消除证实: 全库引用完整, 5 孤行清理有备份可追溯, 3 假 id 来源与处置已说明。

### 3.3 卡点3 七件套完整性 — PASS
见 §2。备份(pre-change-backup)+ 清洗/部署记录(db-orphan-*.txt + commands.txt DML 全程记录)+ checksums
对最终状态 38/38 重算一致。grep 确认 pre-cleanup-backup 含 3 假 id(来源底座)。

### 3.4 卡点4 回归(up79 / worker 容器 / 迁移链合规) — PASS
- up79 约束仍生效(live information_schema trigger 存在, 见 §3.1)。
- worker 容器运行(live docker ps): aegisdrive-cloud-settlement-feedback-worker Up 36mn,
  aegisdrive-cloud-anchor-worker Up 48mn; p07-besu-validator-1..4 + p07-besu-rpc Up(4 验证者)。
- 迁移链合规: live schema_migrations max=79, count=75, min=1(=1..59 ∪ 64..79; 60/61/62/63 RM2 预留未占;
  无 80+)。FIX-04 未引入新迁移号(纯数据整改), 无需 A1 新登记。
- 源码健全核对: go build + go vet(settlement/anchor/deposition/transitionexec/chain) exit 0。

### 3.5 卡点5 fail-closed
- GAP-A / GAP-B 本卡显式验收点均达成(live 独立复核)。
- 无残余 BLOCKER/MAJOR。GAP-C(MINOR) 双 HEAD 已由 git-head.txt/commit-range.txt 记录; GAP-D(INFO)
  provenance 整表快照 + WHERE=NONE 已记录。
- 证据真实性: 源码/提交/DB/RPC/checksums/worker-logs 六方交叉一致, 无注水 PASS; 实现方对
  SETTLED_TRUSTED 分类与假锚清理均诚实披露。
→ 无 fail-closed 阻断项, 二元结论 PASS。

## 4. 迁移链记录完整性
- 注册表: FIX-04 未新增迁移号(pure data remediation), schema_migrations live max=79 count=75 min=1;
  60-63 RM2 预留槽未被占; 无 80+。与上一轮审计一致, 无 A1 新登记需求。
- up79 触发器(id 约束): live information_schema 存在, 未因 FIX-04 改动。

## 5. 观察项(非阻断)/ 缺口列表
| # | 严重度 | 现象 | 影响/处置 |
|---|---|---|---|
| GAP-NONE | — | 未发现未关闭的 BLOCKER/MAJOR 缺口 | — |
| OBS-A | INFO(观察) | 审计窗口内 HEAD 由 4c7771b -> f006b1a(并发 docs-only evidence 提交, 仅改 FIX-04 证据目录 checksums 与 git-head.txt, 自述为 final evidence commit) | 不影响任何 live DB/RPC/源码结论; 4c7771b 为 f006b1a 祖先; checksums 已按最终状态 38/38 重算通过。记录以备外部核对 |
| OBS-B | INFO | 分类 SETTLED_TRUSTED 依据当前 operation 作用域证据(无 adverse); 同批 HIGH V2X 证据不归属 op | 已由 final-report §1.2/§7 诚实披露; 属数据事实, 如需更严格 adverse 归并可作后续增强, 非本卡缺陷 |

## 6. 结论
**PASS** — 二元
- GAP-A(BLOCKER) 1b35390a/2b2fe606/89acaaa3 3 个旧 OTA op: live settlement_outbox=SETTLED(非新 op 替代),
  settlement_record 3 真行(SETTLED_TRUSTED/block9966/tx0x5b11dc4e), live RPC 8555 回读 tx/receipt/block/
  peerCount(0x4)/getCode 全真, up79 trigger 生效 -> **已消除**。
- GAP-B(MAJOR) 引用完整性: live LEFT JOIN orphan_reqs=0 orphan_provs=0; ca640dce/59d530f6/d978856a
  来源(假锚明文)与处置(孤儿清理 + 备份)证实 -> **已消除**。
- 七件套完整(38/38 checksum 对最终状态匹配; 备份 + 清洗/部署记录在案)。
- 回归合规(up79 / worker 运行 / 迁移链 max79 count75 无新号)。
- **FINAL-V292-REAUDIT 解锁 = 是**(本卡 PASS, 下游可继续)。

## 7. 审计不变性声明
- 全程只读核对 + real-DB 只读 SELECT(docker exec aegisdrive-mysql, 仅 SELECT/SHOW COLUMNS/SHOW 元数据, 无任何 DML)
  + live RPC 只读查询(eth_getTransactionByHash/getTransactionReceipt/getBlockByNumber/net_peerCount/getCode)+
  checksums 重算 + git rev-parse/log/show/diff/merge-base/status + docker inspect/logs/ps + go build/vet(只读编译)。
- 唯一新增落盘 = evidence/v29/v292-fix-settle-04-audit/20260809-044656/ (本报告)。
- 未修改任何源码/迁移/配置/测试/合约/DB 对象; 未执行任何 git 写操作(add/commit/push/reset/checkout/stash/clean);
  未 start/stop/restart/reset 任何容器; 未创建 hermes-verify-* 或任何临时脚本。
- 活体推进记录: settlement worker 容器已运行 36+ mn 无重启崩溃(最新日志 20:36:12 结算后稳定), 链高已推进
  至 9966+(block 0x26ee 已确认), 结算状态稳定未因审计改变。
- 一处需外部知悉: 审计窗口内 HEAD 由 one 进程推进(见 OBS-A), 非本角色所为, 已如实记录。

— auditor, 2026-08-09 04:46
