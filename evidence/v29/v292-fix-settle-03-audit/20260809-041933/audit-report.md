# AegisDrive ISE-R FIX-V292-SETTLE-03 整改复验 安全审计报告

> 日期: 2026-08-09 04:19 (+08:00) | 任务: kanban t_ede5a487 (audit-FIX-V292-SETTLE-03 复验, run 118)
> 角色: auditor(只读复验) | 分支: main @ HEAD ef175e9 | 模式: 只读核对 + real-DB 只读 SELECT + live RPC 只读查询 + checksums 重算
> 结论: FAIL(需人工复核) — GAP-A / GAP-B 经独立复核证已消除(生产真结算闭环达成);
>       但任务卡【第3点】"settlement_outbox 3 个 OTA 结算从 BLOCKED 转为真结算" 未达成 ——
>       3 个旧 OTA operation (1b35390a/2b2fe606/89acaaa3) 在生产库仍 BLOCKED(实现方自认)。
> 审计人不变性: 全程无 git 写操作、无容器启停、无源码/迁移/配置/测试修改、无 hermes-verify-* 脚本。

## 0. 核对起点声明
- 开工先读(rule 6): docs/project-history/implementation/ 目录不存在(本项目整改链以 evidence/v29/ 的 FIX 系列为准)。
  以两个权威起点核对:
  * 反对照基线(上一轮审计 GAP 定义): evidence/v29/v292-fix-settle-02-audit/20260809-034034/audit-report.md
    (FAIL, 缺 GAP-A BLOCKER / GAP-B MAJOR / GAP-C MINOR / GAP-D INFO)
  * 本卡审计对象(七件套证据): evidence/v29/v292-fix-settle-03/20260809-035036/ (final-report 自判 PASS)
- 授权状态: 本卡 body 明示只读复验; TEST COMMANDS = docker inspect 生产 worker env + real-DB 只读 SELECT
  + live RPC 8555 独立回读 + docker ps + checksums 校验。全部只读命令已按卡授权执行; 未执行 go test(去重为
  集成验证官职责, 且集成测试输出已在七件套内可重跑)。未写任何代码/迁移/配置/测试, 未启停容器。
- 卡 BASE COMMIT:「读 FIX-V292-SETTLE-03 卡 result 声明的 HEAD」→ metadata.json base_commit=39851ac7,
  candidate_commit=74598a6; 承载七件套的 evidence 提交为 ef175e9(=74598a6 之子)。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 main; HEAD = ef175e9 (docs(evidence): FIX-V292-SETTLE-03 seven-piece + final-report (PASS: GAP-A/B production-closed))。
- 提交链线性核验(git log --first-parent -6):
  ef175e9 -> 74598a6 -> 1bf1ed6 -> 46bdb1d -> 805490e -> 39851ac7 (全部单亲无 merge, evidence 提交在代码之后)。
  * ef175e9^ = 74598a6 (git rev-parse 验证) → 证据提交紧跟 candidate_commit, 无隔离。
  * metadata candidate_commit=74598a6 与 evidence 提交 ef175e9 差一个提交(与 GAP-C 同类时序问题, MINOR)。
- 提交 scope 干净性(逐提交 git show --stat):
  * 805490e: configs/env/platform.local.env + infra/docker/docker-compose.aegisdrive-final.yml (GAP-A config) — ALLOWED path 内
  * 46bdb1d: worker.go 仅 (GAP-B persist fix)
  * 1bf1ed6 + 74598a6: 测试仅
  * ef175e9: evidence 七件套仅
- 工作区: 大量 TASK-002 只分类删除(.codebuddy/.tmp_research*/_release_snapshot/)— 与本审计对象无关, 留存事实。
  configs/env/platform.qbft.local.env 有未提交修改(仅 AEGIS_BOOTSTRAP_ADMIN_PASSWORD 变更, 与结算链无关, 见 §5 GAP-C)。
  本卡 fix 相关路径(platform.local.env / docker-compose / worker.go / 集成测试)均干净入库, 不依赖未提交状态。

## 2. 证据文档清单(七件套完整性)— PASS
| 文档 | 角色 | 独立核对 |
|---|---|---|
| 20260809-035036/checksums.sha256 | 校验源 | 34 条目全部重算 SHA256 一致(match=34 mismatch=0 missing=0) |
| 20260809-035036/final-report.md | 实现方结论 | 自判 PASS, 但诚实披露"3 旧 OTA op 仍 BLOCKED"(见 §5 GAP-B) |
| 20260809-035036/metadata.json | 元数据 | base/candidate/result(PASS)/started/completed 逐项成立 |
| 20260809-035036/db-settlement-record.txt | DB 快照 | 与 live real-DB settlement_record 逐列一致(见 §3) |
| 20260809-035036/db-settlement-outbox.txt | DB 快照 | 与 live 一致: msg1/2/3=BLOCKED, msg4=SETTLED |
| 20260809-035036/db-state-transition-requirement.txt | DB 快照 | 与 live 一致(3 行 SUSPEND_CAPABILITY/SATISFIED) |
| 20260809-035036/db-domain-capability-epochs.txt | DB 快照 | 与 live 一致(ota/OTA_INSTALL/SUSPENDED) |
| 20260809-035036/db-provenance-verification.txt | DB 快照 | 仅截 1 行(见 §5 GAP-D) |
| 20260809-035036/rpc-*.txt (4) | live RPC | 与独立 8555 回读逐一致 |
| 20260809-035036/worker-env-anchor/settle.txt | env | 与 live docker inspect 一致 |
| 20260809-035036/pre-change-backup/ + pre-settle-insert-backup/ | 备份 | 在时间戳目录内可解析, base=证据目录相对, 重算 hash 全部匹配 |
| git-head.txt / commit-range.txt | 提交 | 记录 实现时点(46bdb1d/1bf1ed6) + 证据提交 ef175e9, 双值已给 |

## 3. 逐项独立复验(卡 6 点)

### GAP-A 消除复核 — 独立确认已消除(production 真结算闭环)
卡准则(逐字): worker CHAIN_RPC_URL→8555 QBFT; registry→真实合约(0xda325e0f); signer→有 ANCHOR_WRITER_ROLE
(0x7e42dee); qbft-net 可达; settlement_record 有真行(真实 receipt+block+finality 跨验证者)。
- 生产 worker env(docker inspect aegisdrive-cloud-settlement-feedback-worker 实况):
  CHAIN_MODE=qbft, CHAIN_RPC_URL/AEGIS_CHAIN_RPC_URL=http://qbft-validator-1:8545,
  AEGIS_GATEWAY_EVIDENCE_ANCHOR_REGISTRY=0xda325e0f, ANCHOR_SIGNER_ADDRESS=0x7e42dee — 与 worker-env-settle.txt 一致。
- qbft-net 可达: 两 chain worker(anchor + settlement)均在 aegisdrive-net + docker_aegisdrive-qbft-net 双网络。
- 生产 settlement_record(live real-DB 只读): 1 行 = 1cab5325 / operation ed152b6f / SETTLED_UNTRUSTED /
  anchor_block_number=8892 / chain_tx_hash=0xc61f5635 — 与证据逐列一致。
- live RPC 8555 独立回读:
  * eth_getTransactionByHash(0xc61f5635) → block 0x22bc(=8892), blockHash 0x4aca8cb9, to=0xda325e0f, from=0x7e42dee
  * eth_getTransactionReceipt → status=0x1, logCount=1 (EvidenceBatchRegistered 事件, data 解出 merkle 86b30329 + "HIGH")
  * eth_getBlockByNumber(8892) → hash 0x4aca8cb9, 1 tx
  * net_peerCount → 0x4 (跨验证者终局)
  * eth_getCode(0xda325e0f) → codeLen=13220 (真实部署合约, 非空)
- 迁移链合规见 §3.5。
→ GAP-A 生产侧消除证立。注: 结算状态为 SETTLED_UNTRUSTED (denied_reason=EVIDENCE_ADVERSE_OR_CONFLICT fail-closed),
  是"权威证据不利→fail-closed 挂起能力"的合法终态, 非伪造。GAP-A 要求"真实 receipt+block+finality"已满足;
  但见 §5 GAP-B —— 卡第3点要求 3 个旧 OTA op 从 BLOCKED 转真结算, 未达。

### GAP-B 消除复核 — 独立确认已消除(production transitionexec 落库)
卡准则: 生产 transitionexec 由部署 daemon 真实驱动落库(settlement_record 真行 + transition 落库)。
- live state_transition_requirement: 3 行 SUSPEND_CAPABILITY/SATISFIED, 含 d7f32d → source_settlement_id=1cab5325 → operation=ed152b6f (新)。
- live domain_capability_epochs: ota / OTA_INSTALL / SUSPENDED / valid_from=1786219078 / valid_until=1817755078。
- live operations: ed152b6f COMPLETED(terminal_at 2026-08-08 20:07:22)。
- 代码修复(46bdb1d worker.go boundedID)真实进入提交链, 解决 Error 1406 (requirement_id 68>64) 生产缺陷。
→ GAP-B 生产侧消除证立: 结算已改变下一 Authorization (OTA_INSTALL SUSPENDED), 满足 D8⑧。

### 三点 卡点1(状态跨表引用) — PASS
见 §3.1/§3.2。

### 四点 七件套完整性 — PASS(见 §2, 34/34 全匹配)

### 五点 卡点回归(up79 约束 / worker 运行 / 迁移链合规)
- 生产 schema_migrations(live): MAX(version)=79 (create_settlement_anchor_finality_constraint), COUNT=75
  (=1..59 ∪ 64..79, 60/61/62/63 RM2 预留槽未被占) → up79 已应用, 迁移链合规, 无 80+。
- 无新迁移号(1406 为代码修复, 未加迁移) → 无需 A1 新登记。
- 生产 worker 容器(live docker ps): aegisdrive-cloud-settlement-feedback-worker Up, aegisdrive-cloud-anchor-worker Up。

### 六点 fail-closed
- GAP-A / GAP-B 未消除即 FAIL: GAP-A、GAP-B 经独立复核均已消除(生产真结算 + transitionexec 落库)。
- 然卡【第3点】"settlement_outbox 3 个 OTA 结算从 BLOCKED 转为真结算" 达成度 = **未达成**:
  live real-DB settlement_outbox: msg1=1b35390a BLOCKED, msg2=2b2fe606 BLOCKED, msg3=89acaaa3 BLOCKED, msg4=ed152b6f SETTLED。
  3 个旧 OTA op 仍 BLOCKED; 实现方以"新 operation ed152b6f"证立闭环, final-report §6 自认"旧 3 op 仍 BLOCKED"。
  因本复验卡第3点是显式验收点且未满足 → 依"不注水 PASS / fail-closed"给 FAIL, 交由人工裁定(是改卡还是补数据)。

## 4. 迁移链记录完整性
- 注册表(源码 migrations.go): 1..59 ∪ 64..79, 无 80+; 60/61/62/63 空槽未被占(合规)。
- 生产 schema_migrations 75 条 = 59+16, FIX-V292-SETTLE-03 未引入迁移, 无新增版本。
- up79 触发器/约束在生产库存在(version=79)。

## 5. 缺口列表(GAP-N, 每条: 现象+影响+消除方式)
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| GAP-A | BLOCKER | 任务卡第3点未达成: 3 个旧 OTA operation (1b35390a/2b2fe606/89acaaa3) 的 settlement_outbox 在生产库仍 BLOCKED(实时确认), 未"从 BLOCKED 转为真结算" | 卡第3点(显式验收点)未满足; 若外部按卡逐点验收会判不合格 | 二选一: (a) 将 3 个旧 op 的 evidence batch 重锚定到生产 QBFT 8555 并经生产 daemon 出真结算(改造既有数据); (b) 卡修正: 将第3点改述为"生产 daemon 对任一真锚批次产出真结算并落库"(本卡已达成), 由批准人显式放行 |
| GAP-B | MAJOR | state_transition_requirement 新增 2 行 (2b2fe606, 1b35390a) 引用 source_settlement_id=ca640dce / 59d530f6, 但 settlement_record 仅 1 行(1cab5325), 后两者不在其中; settlement_provenance_verification 亦含 ca640dce/59d530f6/d978856a (其中 d978856a block=500 与 A-AUDIT-1 假锚相关), 均无对应 settlement_record 行 | 跨表引用破碎: source_settlement_id / settlement_id 指向不存在的结算记录; 外部若做 referential 校验会报不一致 | 补足结算记录或清理孤引用; 说明 59d530f6/ca640dce 的历史来源与处置; 澄清 d978856a(block=500)为何存在 |
| GAP-C | MINOR | metadata candidate_commit=74598a6 与 evidence 提交 ef175e9 差一个提交(证据入库晚于代码); configs/env/platform.qbft.local.env 在工作区有未提交修改(仅 BOOTSTRAP_ADMIN_PASSWORD, 与结算链无关) | 外部若仅读 metadata 可能误判 HEAD; 工作区含无关未提交变更残留 | 下一轮 evidence 记录 实现+证据 双 HEAD; 无关 env 修改按仓库卫生流程分类/清理(不属本卡) |
| GAP-D | INFO | 七件套 db-provenance-verification.txt 仅截 1 行(1cab5325), 而 live 表有 4 行; 其余 3 行(59d530f6/d978856a/ca640dce)未被快照 | 证据对 provenance 表采样本不完整, 外部复验可能与快照不符 | 快照整表或在证据中注明 WHERE 过滤条件; 补充 3 行来源说明 |

## 6. 结论
**FAIL(需人工复核) — 二元**

独立复验确认:
- GAP-A(生产重指向 8555 QBFT + 真结算): **已消除** — worker env live 指向 qbft-validator-1:8545 + 真 registry
  0xda325e0f + role-holder signer; settlement_record 真行(1cab5325/SETTLED_UNTRUSTED/8892/0xc61f5635);
  live RPC 8555 回读 tx/receipt/block/peerCount 全真。
- GAP-B(production transitionexec 落库): **已消除** — state_transition_requirement SUSPEND_CAPABILITY/SATISFIED +
  domain_capability_epochs OTA_INSTALL SUSPENDED + operations COMPLETED; 1406 代码缺陷修复(46bdb1d)。
- 任务卡第3点(3 个旧 OTA op BLOCKED→真结算): **未达成** — 3 op 仍 BLOCKED(实时); 实现方以新 op 证立闭环并诚实披露。
- 七件套完整性 PASS(34/34 checksum 匹配, 备份在目录内)。
- 迁移链合规: schema_migrations max=79 count=75, 60-63 未占, 无 80+; worker 容器运行。
- 证据真实性: 源码/提交/DB/RPC/checksums 五方交叉一致, 无注水 PASS; 实现方对未达点诚实记录。

因任务卡第3点为显式验收点且未满足, 依 fail-closed 不给 PASS → **FAIL(需人工复核)**。
**FINAL-V292-REAUDIT 解锁 = 否**, 待(见 GAP-A 消除方式)批准人裁定: 是要求 3 个旧 op 补真结算, 还是显式修正卡第3点口径。

## 7. 审计不变性声明
- 全程只读核对 + real-DB 只读 SELECT(docker exec mysql -uroot, 仅 SELECT 无 DML)+ live RPC 只读查询
  (eth_getTransactionByHash / eth_getTransactionReceipt / eth_getBlockByNumber / net_peerCount / eth_getCode)+
  checksums 重算 + git rev-parse/log/show/status + docker inspect/logs/ps。
- 唯一新增落盘 = evidence/v29/v292-fix-settle-03-audit/20260809-041933/ (本报告)。
- 未修改任何源码/迁移/配置/测试/合约/DB 对象; 未执行任何 git 写操作(add/commit/push/reset/checkout/stash/clean);
  未 start/stop/restart/reset 任何容器; 未创建 hermes-verify-* 或任何临时脚本。
- 已有事实记录: eth_call 在此 QBFT validator 节点上对所有 selector 返回 "Execution reverted"(latest) 或 "Internal error"(显式块),
  故 ANCHOR_WRITER_ROLE 无法经 hasRole eth_call 独立确认; 角色持有由 registerBatch(onlyRole(ANCHOR_WRITER_ROLE))
  交易 status=0x1 成功 + 合约源码 + worker env 三方交叉推断, 已如实标注为"推断, 非 hasRole 直证"。
- 活体数据(容器/链高)在审计窗口内推进(block 8892→9473), settlement_record/outbox 状态稳定, 未因审计改变。

— auditor, 2026-08-09 04:19
