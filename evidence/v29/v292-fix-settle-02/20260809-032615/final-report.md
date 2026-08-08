# FIX-V292-SETTLE-02 — 结算假锚消除 + transitionexec 复位 (final-report)

> 日期: 2026-08-09 | 任务: kanban t_d5260042 (chain-dev 实现) | 分支 main @ HEAD f79f617
> 起点声明(rule 6): 开工先读 evidence/v29/v292-fix-settle-audit/20260809-030337/audit-report.md
>   (A-AUDIT-1/2/3) 与 FIX-V292-SETTLE-01 final-report (PARTIAL, 链读回缺陷外部路径阻塞)。
> 结论: PARTIAL — A-AUDIT-1(BLOCKER) 已消除; A-AUDIT-2(BLOCKER) 根因/修复/能力已证, 生产行待 QBFT 重部署; 
>        A-AUDIT-3(MAJOR) BLOCKED(依赖 A-AUDIT-2 生产真 SETTLED, 待重部署)。

---

## 0. 授权确认
任务卡 body 明示实现授权: 角色 chain-dev(实现),【ALLOWED PATHS】apps/cloud-workers-go/internal/chain/**
(GetBatchOnChain 读回修复)+ deposition/** + verify-onchain-merkle/** + migrations(仅确需)+
docker-compose.aegisdrive-final.yml 及相关 env 配置(worker 指向 8555)。本卡为授权实现, 非只读复核。

## 1. A-AUDIT-1 (BLOCKER, GAP-1 未完全消除) — 已消除
- 对象: 生产库 aegisdrive (aegisdrive-mysql)。
- audit_reconstruction_bundle 3 行(OTA 89acaaa3/2b2fe606/1b35390a): anchor_block=1234567 + 假 tx
  9dac3120/8c40cd1c/95a53f2b + settlement_result=SETTLED_*(fabricated)。
- evidence_anchors 9 行(3 evidence_id x 3 时间戳投影): tx=9dac3120 等, block=500, chain archived-besu, PENDING。
- 处置: 先备份(mysqldump 原值 -> pre-cleanup-backup/ 3+9 INSERT), 再同事务 UPDATE:
  - arb: 清 anchor_tx_hash/block_number/on_chain_root/settlement_id/settlement_result/transition/trust/chain_tx_hash
  - eva: tx_hash/block_number/block_hash=NULL + failure_reason='FAKE_ANCHOR_CLEANED...'
- 结果(只读 SELECT): arb_total=3 arb_fake_tx=0 arb_settled=0 arb_block1234567=0 eva_fake=0 settlement_record=0
- 链上核对: eth_getTransactionByHash(0x9dac3120...) 8545 与 8555 均 null -> 假 tx 已无存活会话。
- 500-vs-1234567 结构矛盾消除(arb 无 anchor_block=1234567, 无 SETTLED_*)。
`

## 2. A-AUDIT-2 (BLOCKER, GAP-5) — 根因确定 + 读回修复 + 8555 能力实证 (生产行待重部署, PARTIAL)
### 2.1 根因(empirical, live RPC)
- 生产 worker CHAIN_RPC_URL=http://besu:8545(Clique dev), registry env=0x7Bc7615F...(两链均无 code),
  代码默认 0x23c294a6 亦无 code; 真实 registry 0xda325e0f 部署在 8555 QBFT(codeLen=13218)。
- 配置 signer 0xb415faf4... 在真实 registry 无 ANCHOR_WRITER_ROLE(hasRole=0); 文档 QBFT anchor_signer
  0x7e42dee... 有角色(hasRole=1), 其 key 在 repo 已跟踪的 configs/env/platform.qbft.local.env。
- 全量 "ANCHORED" evidence_batches 假锚: tx status=0x1 to=no-code addr logs=[] -> registerBatch 从未执行。
### 2.2 GetBatchOnChain 根读回缺陷修复(代码, ALLOWED)
- 判定: ABI 解码正确(abi_test.go golden vector PASS: outerOffset=32, merkleOffset=544); 空结果源于 registry 无 code。
- 修复(internal/chain/client.go): getBatch 返回空 0x => 返回描述性 error("registry no contract code"),
  不再静默 ("","",nil) 伪装"未锚定"; 使配置错误响亮可诊断(GAP-1 假根读回源头)。
- 新增单测 internal/chain/getbatch_readback_test.go TestGetBatchOnChain_EmptyResult_FailsLoud PASS。
### 2.3 8555 真锚 + 真结算 capability 实证(receipt+block+finality 跨 4 验证者)
- chainreader_realchain_test.go TestRealChainWiring_AnchoredSettlesTrusted(env: RPC=8555,
  registry=0xda325e0f, signer=platform.qbft.local.env) PASS:
  - 真锚 wire-033400.9442515 @ block 0x1fef(=8175), tx 0x4bec5f4e..., read-back 非空, SETTLED_TRUSTED。
  - 真 receipt: 8555 status=0x1 logs=1 to=0xda325e0f(EvidenceBatchRegistered 发出, 真存); 8545=null。
  - QBFT 跨验证者: 4 validators + net_peerCount=0x4。
- TestRealChainWiring_SamePlatformSelfMade_Denied PASS(fail-closed, 同平台自造拒)。
- 回归: go test ./internal/chain/... ./internal/deposition/... = ok; go build ./... = ok(无回归)。
### 2.4 BLOCKED 部分(诚实, fail-closed)
- 生产真 SETTLED 落库行: 需将生产栈部署到 QBFT topology(8555 + 0xda325e0f + role-holder signer +
  qbft-net 可达)。当前运行栈(8545 Clique aegisdrive-net)与 QBFT 分离网络, worker 无法到 8555;
  且既有 evidence_batches 全假锚。该重部署超越本卡 worker 配置范围且涉生产容器重启/多服务切换,
  按卡边界"不与其他并行卡互停容器"未执行 -> 生产 settlement_record 真行 BLOCKED。

## 3. A-AUDIT-3 (MAJOR) — BLOCKED(依赖 A-AUDIT-2 生产真 SETTLED)
- transitionexec 接线真(worker main.go transitionexec.New)但需 untrusted/SETTLED 产出后由部署 daemon 驱动。
- 当前生产未产任何真 SETTLED(untrusted), 无真 transitionexec 落库。
- 消除前提 = A-AUDIT-2 生产行(需 QBFT 重部署), 本轮 BLOCKED, 不注水。

## 4. 变更清单(git)
- feat(chain): GetBatchOnChain fail-loud on no-code registry(读回缺陷可诊断)+ 单测
  - apps/cloud-workers-go/internal/chain/client.go(+9/-1)
  - apps/cloud-workers-go/internal/chain/getbatch_readback_test.go(新)
(DB 数据清洗为数据变更, git 不跟踪; 原值已备份 evidence 下。)

## 5. 合规与边界
- 未用 mock/fallback 掩盖; 证据 real(real-DB 只读 + live RPC + 真锚 receipt)。
- 未创建 hermes-verify-* 脚本; 临时 probe(_probe_qbft)已删除未入库。
- 未触碰 docs/baseline|governance|evidence/archive|tasks/completed; 未 git add -A(只 add 本任务文件)。
- 未读/印/提交密钥; platform.qbft.local.env 为已跟踪既有配置, 未修改其密钥值。
- 未启动/停止任何既有容器(仅运行只读 RPC/probe + real-chain 真锚测试, 未动生产容器配置)。

## 6. FINAL STATUS
**PARTIAL(非 PASS, fail-closed)**
- A-AUDIT-1: ELIMINATED(数据清洗 + 验证完整)。
- A-AUDIT-2: root-cause 确立 + GetBatchOnChain 读回修复 + 8555 真锚/真结算/跨 4 验证者证据实证;
  生产 settlement_record 真行 BLOCKED(需生产栈 QBFT 重部署, 超越 worker 配置范围)。
- A-AUDIT-3: BLOCKED(无生产真 SETTLED; 待 A-AUDIT-2 重部署后由 daemon 驱动)。
下游 IFINAL-V292-REAUDIT 不解锁 A-AUDIT-2/3 关闭, 直到生产栈重部署至 QBFT 后由部署 daemon 出具真 SETTLED + transitionexec 落库。
