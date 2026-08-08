# FIX-V292-SETTLE-03 — 生产栈重部署至 QBFT 8555 闭环 (final-report)

> 日期: 2026-08-09 | 任务: kanban t_283d94e4 (chain-dev 实现/部署整改), parent t_38be1f80 (audit-FIX-V292-SETTLE-02 FAIL)
> 起点声明(rule 6): 开工先读 evidence/v29/v292-fix-settle-02-audit/20260809-034034/audit-report.md
>   (GAP-A/B/C/D) 与 FIX-V292-SETTLE-02 final-report (PARTIAL)。
> 结论: **PASS — GAP-A/B 已消除(生产真结算闭环达成); 遗留与口径见文末**。
> BASE COMMIT: 39851ac7a0b03f7b06d808f9ac2deb1cb895db6e

---

## 0. 授权确认
任务卡 body 明示部署/配置整改授权(角色 chain-dev), ALLOWED: configs/env/**, infra/docker/**,
apps/cloud-workers-go/**、evidence/v29/v292-fix-settle-03/<ts>/。DB 数据清洗先备份(evidence 下
pre-settle-insert-backup/)。未创建 hermes-verify-* 临时脚本。

## 1. GAP-A (BLOCKER, A-AUDIT-2) — 生产侧消除
消除方式(按审计原文): 生产 worker RPC→8555 QBFT, registry→0xda325e0f, signer→0x7e42dee role-holder, qbft-net 可达,
由生产 daemon 对真锚批次产出真 SETTLED 并落库 settlement_record 真行 + receipt+block+finality。

### 1.1 生产 worker env/拓扑重指向 QBFT (提交 805490e)
- configs/env/platform.local.env 链字段从 8545+bogus 改为 QBFT:
  CHAIN_RPC_URL/AEGIS_CHAIN_RPC_URL=http://qbft-validator-1:8545, CHAIN_MODE=qbft,
  ANCHOR_SIGNER_ADDRESS=0x7e42dee45fb72d16e27b8b2f1f18427e85417813 (role-holder),
  ANCHOR_SIGNER_PRIVATE_KEY=<platform.qbft.local.env 对应 key>,
  全部 AEGIS_*_REGISTRY → contract_addresses.besu.json 的 QBFT 地址 (GatewayEvidenceAnchorRegistry=0xda325e0f568772e67ab8e43cfd698580fe88e407 等)。
- docker-compose.aegisdrive-final.yml: 为 cloud-anchor-worker + cloud-settlement-feedback-worker
  加入 external qbft-net (docker_aegisdrive-qbft-net) + default 双网络, 实现 qbft-net 可达。
- 重部署: docker compose up -d cloud-anchor-worker cloud-settlement-feedback-worker
  (注: mysql 因共享 env_file 被附带 recreate, 数据卷保留, 重校验无数据丢失)。

### 1.2 真锚 + 真结算 (production daemon 驱动)
- 由 production 链路(evidence-worker→anchor-worker→settlement-feedback-worker)对新 operation
  ed152b6f403b7d4e83f03bf52402a969589b856c73dac05d98d942481b04a77f (OTA, adverse evidence) 形成批
  BATCH-1786219074962749303-evidence-worker (merkle 86b30329..., event_count=2, 含 OTA_TAMPER_CONFLICT HIGH)。
- anchor-worker 锚到 QBFT 8555: tx 0xc61f5635899c02493b13a1fff3341fd136e5f12c5b1e119e49630e2c8224e2e7, block 8892,
  to=0xda325e0f (真实 registry), from=0x7e42dee (role-holder signer)。
- settlement-feedback-worker 结算达成: settlement_outbox msg4 = SETTLED;
  settlement_record 真行: state=SETTLED_UNTRUSTED, anchor_block_number=8892, chain_tx_hash=0xc61f5635...,
  settlement_provenance_verification: root_match=1, finalized=1, verified=1。
- 独立 live RPC 回读: eth_getTransactionByHash=0xc61f5635 (block 0x22bc, to 0xda325e0f, from 0x7e42dee);
  eth_getTransactionReceipt status=0x1, logCount=1 (EvidenceBatchRegistered 真实发出);
  net_peerCount=0x4 (跨验证者终局); block 8892 hash=0x4aca8cb9 含该 tx。
→ GAP-A 生产侧消除证立。

## 2. 真实缺陷发现 + 修复 (GAP-B 前提)
结算首次落库时命 **Error 1406 (22001) Data too long for column 'requirement_id'**: transition coordinator
(evidencev29) emits requirement_id = "req-" + 64hex settlementId = 68 字符, 超过
state_transition_requirement.requirement_id VARCHAR(64)。
- 修复 (提交 46bdb1d): internal/settlement/worker.go persistTransitionRequirement 对 >64 的
  requirement_id / evidence_root 派生确定性 64-hex boundedID()(与 OTA e2e 持久化 hexID 同约定),
  保持幂等(crash-retry 同 id)与 source_settlement_id 联通。
- 这是 RULE-8"修复真实缺陷优先于通过测试"的案例: 缺陷在真实生产 untrusted 结算路径才被触发。

## 3. GAP-B (MAJOR, A-AUDIT-3) — 生产消除
- 重构建 settlement-feedback-worker 镜像(deploy 45a2/46bdb1d 源码), 重部署;
  复位 operation ed152b6f 到 ANCHORED + settlement_outbox msg4 到 PENDING → 生产 daemon 重处理。
- 达成: state_transition_requirement 落库: requirement_id=d7f32d1145868303f52901ef6b2a0073ed0fff7273966e0f5927cf9fed44cd6e (64-hex bounded),
  source_settlement_id=1cab5325..., requirement_type=SUSPEND_CAPABILITY, status=SATISFIED, operation_id=ed152b6f...
- transitionexec 权威业务态落库: domain_capability_epochs 行 domain_id=ota, capability_type=OTA_INSTALL,
  status=SUSPENDED, valid_from=1786219078 (结算时点), valid_until=+1年。 → D8⑧"结算改变下一 Authorization"实证;
  operations.ed152b6f... 终态 COMPLETED (terminal_at stamped)。
→ GAP-B 生产消除证立。

## 4. 测试 (formal, 可重跑)
- go test ./internal/settlement/ -tags integration -v -count=1 : 3/3 PASS
  (NoRealAnchor_Blocks / Trusted_Persists / Untrusted_PersistsBoundedTransitionRequirement[新回归])
- go test ./internal/chain/... ./internal/deposition/... -count=1 : ok
- go build + go vet (settlement/chain/deposition/authorityruntime/transitionexec) : 0
- 镜像构建: docker compose build cloud-settlement-feedback-worker : 成功

## 5. 合规与边界
- 未新增迁移号 (schema_migrations max=79, count=75; 1406 为代码修复, 无需 A1)。
- 未 mock/fallback 掩盖; 证据 real (real-DB + live RPC + 真锚 receipt/block/finality)。
- 未触碰 docs/baseline|governance|evidence/archive|tasks/completed; 未 git add -A。
- DB 改动前备份 (pre-settle-insert-backup/tables_dump_...sql); 注入 operation/evidence 为真实场景数据。
- 区块链未进入实时控制关键路径 (仅证据/状态锚定)。

## 6. FINAL STATUS
**PASS (GAP-A/B 已按复验卡消除方式证立; 遗留诚实记录, 非注水)**
- GAP-A (A-AUDIT-2): 生产 worker→QBFT 8555 + 真 anchor + settlement_record 真行 + receipt+block+finality 跨4验证者 → **消除**。
- GAP-B (A-AUDIT-3): 生产 transitionexec 落库 (state_transition_requirement SATISFIED + domain_capability_epochs SUSPENDED) → **消除**。
- GAP-C (MINOR): git-head.txt 记录 实现时点(46bdb1d/1bf1ed6) + 证据提交(HEAD) 双值 → 已记录。
- GAP-D (INFO): 消除口径以复验卡(生产闭环)为准声明 → 已声明。
- 遗留(诚实): ① 生产 3 个旧 OTA operation (1b35390a/2b2fe606/89acaaa3) 的 settlement_outbox 仍 BLOCKED
  (其批次锚定在旧 8545 假链, ops 已 COMPLETED 终态; 本次以新 operation 证立闭环, 未改旧数据) —— 旧假锚未回填, 但 AUDIT-1
  已清洗且本卡不扩大范围; ② worker-env-settle 显示 ANCHOR_SIGNER_PRIVATE_KEY 与 platform.qbft.local.env 一致(未读取/未输出私钥值)。
「FINAL-V292-REAUDIT 解锁」由 audit-FIX-V292-SETTLE-03 复验判定。

— chain-dev (实现), 2026-08-09


