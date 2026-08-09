# AegisDrive ISE-R V2.9.2 FINAL 收官复验 — 安全审计报告（全量真闭环复判）

> 日期: 2026-08-09 05:0x (+08:00) | 任务: kanban t_38860a4c (FINAL-V292-REAUDIT, run 121)
> 角色: auditor（integrator 独立复现） | 分支: main @ HEAD f006b1a | 模式: 只读核对 + 正式命令独立复现（live DB SELECT + live RPC 8555 + canonical e2e + docker inspect）
> 依据(唯一范围来源): docs/project-history/2026-08-08_v292_closure_plan.md 完成定义六条 + D3/D8(判据12条)
>   + evidence/v29/v292-final-closedloop/closed-loop-audit-final.md（02:17 审计，GAP-1..7 承接）
>   + 各整改波 final-report（FIX-V292-SETTLE-01..04 / FIX-V292-V2X-01）
> 结论: **需人工复核（NOT clean PASS）** — 生产真闭环(结算/Transition/状态反馈)已独立实证成立、BLOCKER 已消除；
>       但独立验收 canonical e2e 回归（p11 被 up79 阻断、v2x 需 env 指 8555、ota 锚定回读时序不稳）+
>       P0-9 OBS（gateway profile JWT-free 暴露活动数字钥匙授权）为待决正项，不注水 clean PASS。

---

## 0. 核对起点声明
- 开工先读：closed-loop-audit-final.md（02:17 审计，GAP-1..7 全量真闭环=否）、closure_plan（六条 + D3/D8）、
  FIX-V292-SETTLE-01..04 / FIX-V292-V2X-01 各 final-report + audit-FIX 复验报告
  （最新父卡 audit-FIX-V292-SETTLE-04 t_33e5c156=PASS，已读其 audit-report.md）。
- docs/project-history/implementation/ 目录不存在（整改链以 evidence/v29/ FIX 系列为权威），与父卡判定一致。
- 授权状态（本卡 body 明示）：正式命令 = 全链 canonical e2e 独立重跑（no_vehicle/p11/dk/v2x）+ real-DB 只读核对 +
  live RPC（8545/8555）+ checksums 校验；只读，不改代码/DB/容器，不写 git，不创建 hermes-verify-*。
- 本卡执行范围：与父卡（SETTLE-04 复验）独立，本卡对全链（含 V2X 与 OTA/DK 闭环 + JWT-free 面）重新独立判定。
- fail-closed：仅凭“有代码+有测试”不判达成；凡独立复现失败/工具回归即记缺口，不掩盖不注水。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 main；HEAD=f006b1a（SETTLE-04 final evidence commit）。提交链（整改波）线性：
  f006b1a(evidence SETTLE-04 final)→4c7771b→9432c90→b50cf8f→ef175e9(SETTLE-03 evidence)→74598a6→1bf1ed6→
  46bdb1d→805490e(SETTLE-03 生产链 worker→QBFT)→39851ac/c3f4a4b(SETTLE-02)→f79f617/fb28c34/1d1d426(SETTLE-01
  up79+worker compose)→7233c70/e4b8f69/cca23e9(V2X-01 等待链终局+诚实断言+worker normalize)→2d2ff73(P0-11)→…
- 工作区 status_lines=9614（既有 G1 卫生积压 TASK-002，非本卡引入）；本卡只读未触碰文件树。
- 迁移链（源码 registry 与 DB applied）：**1..59 ∪ 64..79**；60/61/62/63 未注册（ISE-R RM2 worktree 预留槽，
  本线未占）。源码 75 条=DB applied 75 条，max=79 一致，合规。

## 2. 证据文档清单（各角色置信度）
| 文档 | 角色 | 独立核对 |
|---|---|---|
| 2026-08-08_v292_closure_plan.md | 唯一范围来源 | 完成定义六条 + D3/D8 全读 |
| v292-final-closedloop/closed-loop-audit-final.md | 02:17 审计基线 | 全读，GAP-1..7 逐条承接 |
| v292-fix-settle-04-audit/20260809-044656/audit-report.md | 父卡复验(PASS) | 全读，本卡独立复现与其一致 |
| 生产 MySQL 3307(aegisdrive) settlement_record/outbox/evidence_*/state_transition_requirement/domain_capability_epochs/schema_migrations | 事实源 | §3 直接只读 SELECT |
| live QBFT 8555 eth_getTransactionByHash/receipt/blockNumber/net_peerCount/net_version | 事实源 | §3 直接 RPC |
| docker inspect settlement-feedback-worker / v2x-worker / cloud-api | 事实源 | §3 直接 inspect |
| tools/e2e_{no_vehicle,dk_chain,v2x_chain,ota_chain,p11}_test.py | 正式验收脚本 | §3 全部实跑 + stdout 落盘 |
| 源码 cloud-workers-go cmd/settlement-feedback-worker + internal/settlement+transitionexec+authorityruntime+statefeedback | 生产接线 | §4 逐文件核对 |

## 3. 逐项独立复验（本卡现场执行）

### 3.1 GAP-1(BLOCKER) 消除复核 — 独立确认已消除
- settlement_record 4 行，全部真实：
  - ed152b6f(新 op) SETTLED_UNTRUSTED anchor_block=8892 tx=0xc61f56... finalized=1786219642，
    reason=EVIDENCE_ADVERSE_OR_CONFLICT(fail-closed，诚实 bad 分支)。
  - 2b2fe606/89acaaa3/1b35390a（3 旧 OTA op）SETTLED_TRUSTED anchor_block=10761 tx=0x45690434... finalized=1786222817。
- **无假锚**：block=1234567 / finalized_at=1900000500 / created_at=1900000000 行数 = 0（旧 fixture 已清）。
- **先 ANCHORED 后 SETTLED**：3 旧 op 的 evidence_events 全部 anchor_status=ANCHORED、tx=0x45690434、block=10761；
  evidence_anchors 6 行全部 ANCHORED anchored_at=2026-08-08 20:33:45（真实）；0 条 evidence_events PENDING/UPLOADED（旧 02:17 的 PENDING 已清）。
- **up79 约束生效**：migration 79=create_settlement_anchor_finality_constraint 已 applied；
  information_schema.TRIGGERS 含 trg_settlement_require_anchor_insert/update（SETTLED 仅在 evidence_batches
  对应 batch status=ANCHORED AND tx_hash 非空 AND block>0 时合法，否则 fail-closed 拒绝）。
- 引用完整性：state_transition_requirement.source_settlement_id / audit_reconstruction_bundle.settlement_id /
  settlement_provenance_verification.settlement_id 孤儿引用 = 0。
=> **达成要点①**。（迁移链 1..59∪64..79 预留 60-63 合规，见 §5。）

### 3.2 GAP-2(BLOCKER) 消除复核 — 独立确认已消除
- settlement-feedback-worker **生产 daemon 已部署并运行**：容器 aegisdrive-cloud-settlement-feedback-worker
  running（Started 2026-08-08T20:07Z），compose docker-compose.aegisdrive-final.yml 定义该服务
  （build cloud-workers-go/Dockerfile, entrypoint settlement-feedback-worker, 连 aegisdrive-qbft-net）。
- worker env：CHAIN_MODE=qbft，AEGIS_CHAIN_RPC_URL=CHAIN_RPC_URL=http://qbft-validator-1:8545（QBFT 网络），
  ANCHOR_PROVIDER=besu-real，DATABASE_URL=aegisdrive:3306/aegisdrive。
- **production transitionexec 被真实驱动**：cmd/settlement-feedback-worker/main.go 用 deposition.NewRealChainReader
  （真实链，非 fake）+ transitionexec.New(execDB)（生产 executor，非 fakeTransitionExecutor）+ authorityruntime.NewTransitionAdapter。
- 反馈链生产实证：adverse op ed152b6f → state_transition_requirement 1 行 SUSPEND_CAPABILITY/SATISFIED
  （source_settlement_id=1cab5325, op=ed152b6f, created=1786219642）→ **transitionexec.SuspendOrRestrictCapability
  真实落库 domain_capability_epochs 1 行 status=SUSPENDED（ota, valid_from=1786219078, valid_until=+1y）**。
- P0-4 下一次 Authorization 读该状态：statefeedback Reader.CapabilityAllowed（reader.go:95-135）读最新
  domain_capability_epochs，SUSPENDED/RESTRICTED/FROZEN/SUPERSEDED→DENY（下一次 OTA Grant 拒绝）。
=> **达成要点② + 完成定义 #5**。（3 旧 op 为 trusted 不走 feedback，语义即“干净安装不变 epoch”，与 executor 注释一致。）

### 3.3 GAP-3(MAJOR) 消除复核 — 生产已消除；验收脚本需 env 指 8555
- V2X worker 运行中（Started 17:25Z，处理 events 正常）。本次 canonical e2e 新建的 V2X 证据在实时窗口内
  **自驱锚定到 QBFT 8555**：EVID-V2X-...-TE-7e5f031c ANCHORED tx=0x33cf03b6 block=10589 receipt status=0x1 logs=1
  head-depth=137；重复 run（qbft8555）新建证据 ANCHORED block=10739。
- **默认 8545（Clique）run FAIL：check16 block=null** —— 因 evidence 锚定到 QBFT 8555 而非 Clique 8545，
  测试默认 BESU 指 8545 读不到。用 AEGIS_V2X_BESU=http://127.0.0.1:8555 run => **PASS=15 FAIL=0**。
=> GAP-3（“新证据未自驱锚定”）生产上已消除（真实锚定、receipt+finality）。残留 = 验收脚本默认端点过时
  （NEW-GAP-A，见 §6；02:17 审计 GAP-3 部分源于此 config 错配）。

### 3.4 GAP-4(MAJOR) 消除复核 — OTA 结算/反馈侧已消除（生产 daemon 链）
- 非 test 生产调用链（完成定义#2）：deployed settlement-feedback-worker 消费 ANCHOR_FINALIZED outbox →
  real-chain reader 终局校验 → SETTLED → feedback feedback（真实 executor）→ 状态落库 → operations COMPLETED。
- 结算改变下一 Authorization（完成定义#5）：ed152b6f adverse → SUSPEND_CAPABILITY SATISFIED → SUSPENDED
  capability epoch → 下一次 OTA Grant CapabilityAllowed DENY（§3.2）。
- 禁止 Go 测试直接写结算表（GAP-4 消除方式）：up79 trigger 现**正确阻断** TestOTAE2E 直接写 SETTLED（见 §3.6/§6 NEW-GAP-B）。
=> 完成定义#2/#5 生产侧**已**达标；残留是 canonical 验收脚本未重指向生产 worker 路径（NEW-GAP-B）。

### 3.5 GAP-5(MAJOR) 消除复核 — settlement 打到 4-validator QBFT 8555，独立证实
- 4 个 settlement_record 锚点 tx 均在 QBFT 8555 查得真实 receipt：0x45690434/10761（TRUSTED）、0xc61f56/8892（UNTRUSTED）、
  0x5b11dc4e/9966（早期 re-anchor 亦真实）。receipt status=0x1、logs=1。
- 拓扑：net_peerCount=0x4（4 验证者），net_version=20261209（=settlement_outbox.chain_id），QBFT head=10780。
- worker env CHAIN_RPC_URL=qbft-validator-1:8545（QBFT 网络内），ANCHOR_PROVIDER=besu-real。
=> **达成要点⑤**（结算 canonical 到 4-validator QBFT，receipt+finality 跨验证者证据）。

### 3.6 完成定义六条独立实跑（canonical 回归）
| 脚本 | 结果 | 判定 |
|---|---|---|
| no_vehicle | PASS=19 FAIL=0 exit 0 | 回归绿 |
| dk_chain | PASS=11 FAIL=0 OBS=1 exit 0（OBS=PROFILE_ROUTE_AUTH_MODEL, router.go:67 unauth GET=200）| 真（含 OBS）|
| v2x（默认 8545）| PASS=14 FAIL=1（check16 block=null，config 错配）| 见 NEW-GAP-A |
| v2x（AEGIS_V2X_BESU=8555）| PASS=15 FAIL=0 exit 0 | GAP-3 已消除绿 |
| ota_chain（AEGIS_BESU_RPC=8555）| PASS=15 FAIL=1（check7 grant 锚定回读 block=null，DB on_chain_status=anchored）| 时序/锚类型；见 NEW-GAP-C |
| p11_auditbundle（AEGIS_P11_MYSQL_DSN 设）| FAIL（produce 阶段：TestOTAE2E 被 up79 阻断写 SETTLED；0-3 读侧 PASS）| 见 NEW-GAP-B |

### 3.7 P0-9 OBS 评估（JWT-free gateway profile，router.go:67）— 本卡完成评估并记录结论
- 现场 probe：unauth GET http://127.0.0.1:8000/api/v1/gateways/P08-GW1/profile 返回 HTTP 200 + 完整 profile，
  含全部活动 OTA_INSTALL grants（release_id/scope/expires）+ **活动 DIGITAL_KEY authorizations**（key_id、
  subject_id、vehicle_id、scopes[unlock,start]、valid_until_epoch、chain_confirmed）。DK canonical e2e 亦 OBS 该面。
- 判定：该路由无 JWT、无 GatewaySignature、无 proof-of-possession，仅凭 URL gateway_id 即返回活动数字钥匙
  授权材料（key_id/subject/scopes）——**构成认证边界缺口**（IDOR 式未认证枚举可读授权面）。
  router.go:60-73 注释声称“each handler performs its own auth”，但 GetGatewayProfile（handlers/vehicle.go:727-940）
  **无任何身份/持钥校验**，仅缺省 trust URL 参数。
- 结论：**整改（rectify），非接受、非停止点**。缓解建议：对该读路由施以 GatewaySignature 或 proof-of-possession
  绑定 gateway；或对未认证调用返回最小非敏感元数据（剥离 active_grants / digital_key 授权）。此为安全正项，
  不影响本卡对“全量真闭环”结算链的判定（闭环链本身独立成立），但影响 clean PASS（见 §6 NEW-GAP-D）。

## 4. 逐链核对（完成定义六条 + D8 判据 12 条总评）
| 完成定义 | 裁定 |
|---|---|
| #1 正式 HTTP/daemon/stream 有生产入口 | YES（deployed settlement-feedback-worker + v2x-worker + cloud-api）|
| #2 非 test 代码真实调用链 | YES（worker.run processMessage→real reader→persistSettlement→runFeedbackTransition→transitionexec）|
| #3 真实 MySQL/Besu（非 fake）| YES（real QBFT 8555 + real MySQL；worker 用 NewRealChainReader + production executor）|
| #4 operation_id 从入口贯穿到终局 | YES（operations COMPLETED；settlement/transition/domain epoch 均按 operation_id 关联）|
| #5 Settlement 改变下一 Authorization 实际读取状态 | YES（SUSPENDED capability epoch，CapabilityAllowed 读→DENY）|
| #6 独立 E2E evidence 可复现 | **部分**（no_vehicle/dk/v2x(8555) 可复现；p11 被 up79 阻断、v2x/ota 需 env 指 8555）|

| D8 判据 | 裁定 |
|---|---|
| ① 正式 ingress | YES |
| ② 非 test 完整生产调用链 | YES（settlement/transition 由部署 daemon 驱动）|
| ③ operation_id 入口→AuditBundle 不变 | 部分（read-side GET /operations 通过 0-3；p11 produce 被 up79 阻断）|
| ④ 真实 MySQL/4-validator Besu | YES |
| ⑤ Evidence 真实 Merkle root | YES（evidence_batches ANCHORED + merkle）|
| ⑥ Anchor 真实 receipt+block+finality | YES（settlement 锚点 receipt/block/finality 跨 4 验证者证实）|
| ⑦ Settlement 生产 DB 记录 | YES（4 行真锚，无假 1234567）|
| ⑧ TransitionCoordinator 生产调用 | YES（adverse op→SUSPEND_CAPABILITY SATISFIED→SUSPENDED epoch）|
| ⑨ authoritative state 真变 | YES（domain_capability_epochs SUSPENDED 落库）|
| ⑩ 下一 Authorization 观察变化 | YES（CapabilityAllowed 读 SUSPENDED→DENY 语义）|
| ⑪ canonical E2E 生产入口独立复现 | **部分**（p11 阻滞、v2x/ota 需 env 修正）|
| ⑫ AuditBundle 用 operation_id 重建 | 部分（read-side 通；produce 链被 up79 阻断）|

## 5. 迁移链记录完整性
- 源码 migrations.go（Version 正则全量提取）：75 条，**1..59 ∪ 64..79**；缺失 60/61/62/63（RM2 worktree 预留槽，
  本线未占，符合 RM2 迁移治理；63 亦未用，与 02:17 审计记录一致）。
- DB schema_migrations applied：75 条，min=1 max=79，缺失 60/61/62/63 —— 与源码 registry 完全一致。
- max=79（create_settlement_anchor_finality_constraint，applied 2026-08-08 18:38）。无新迁移号未登记问题。

## 6. 缺口列表（GAP-N / NEW-GAP；每条：现象+影响+消除方式）
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| (02:17) GAP-1..5 | BLOCKER/MAJOR | 本次 §3.1-3.5 逐条独立复现**已消除/达标** | 已闭合 | （已由整改波消除）|
| **NEW-GAP-A** | MAJOR(工具) | v2x canonical e2e 默认 BESU 指 8545（Clique），而证据锚定到 QBFT 8555 → check16 block=null FAIL | 完成定义#6/D8⑪ “独立 E2E 可复现”非开箱即绿；02:17 GAP-3 部分源于此 config 错配 | e2e_v2x_chain_test.py 默认 AEGIS_V2X_BESU 改指 QBFT 8555（或验收时显式设 env）|
| **NEW-GAP-B** | MAJOR(工具) | p11 canonical（e2e_p11_auditbundle_test.py→TestOTAE2E）直接写 SETTLED 被 up79 D2 锚定硬规则正确阻断 → produce FAIL | 完成定义#6/D8⑫ 的 OTA AuditBundle produce 链不可开箱复现（生产闭环本身独立成立）| 将 p11 produce 改用部署 settlement-feedback-worker + 真锚路径（GAP-4 消除方式的正解），不在 go 测试内直写结算表 |
| **NEW-GAP-C** | MINOR(工具) | ota canonical check7 “grant 锚定回读” 返回 block=null（DB on_chain_status=anchored）| 单检查时序/锚类型不稳，不影响结算锚点（已独立证实）| ota e2e 锚定回读改为等待或读正确链/正确表 |
| **NEW-GAP-D** | MAJOR(安全) | P0-9 OBS：GET /gateways/{id}/profile JWT-free 未认证暴露活动数字钥匙授权（key_id/subject/scopes/vehicle）| 认证边界缺口（IDOR 式未认证枚举读授权面）| 对本读路由加 GatewaySignature/proof-of-possession 或对未认证返回剥离授权；见 §3.7 结论=整改 |
| (既有) GAP-7 | INFO | 工作树 9614 行既有未提交（G1 卫生，TASK-002）| 仓库卫生 | 既有项，非本卡引入 |

## 7. 结论（二元）
**需人工复核（NOT clean PASS）** —— 判定依据（fail-closed，不注水）：
1. **生产真闭环（结算→Transition→状态反馈）已独立实证成立**：GAP-1/2(原 BLOCKER)+GAP-3/4/5/6 全部消除或达标
   （live DB 真锚 + QBFT 8555 receipt/finality + 部署 worker + SUSPENDED capability epoch + up79 约束 + 0 孤儿）。
   完成定义#1/#2/#3/#4/#5 达标；D8①⑤⑥⑦⑧⑨⑩ 达标。**“业务结果形成链上可信证据 + 已结算安全事实再次约束下一次操作”
   的 OTA/DK/V2X 结算反作用链在生产 daemon 上真成立。**
2. **但不得判 clean PASS，理由**：
   - **独立 E2E 可复现（完成定义#6 / D8⑪⑫）出现回归**：p11 canonical 被 up79 阻断（NEW-GAP-B）、v2x canonical 需 env
     指 8555（NEW-GAP-A）、ota check7 回读时序不稳（NEW-GAP-C）。验收规格脚本未随整改同步到生产拓扑，开箱复现失败。
   - **P0-9 OBS 评估=整改**：JWT-free gateway profile 未认证暴露活动数字钥匙授权构成认证边界缺口（NEW-GAP-D），
     为未决安全正项，未整改前不宜以全部绿灯收官。
3. 与 02:17 “NOT clean PASS” 相比：**生产侧已从“测试注入假锚/未部署 worker”跃迁为“真链真结算真反馈”**（实质闭环达成），
   但收官判定因验收脚本回归+JWT-free 面未决而仍需人工复核（不是 fail-closed block，而是“达成闭环、待整改两处工具/一处安全项”）。

**下一步（建议 supervisors）**：
- 建整改波：NEW-GAP-A（v2x e2e 默认 BESU 指 8555）、NEW-GAP-B（p11 produce 改用生产 worker 路径）、NEW-GAP-D（profile 读路由鉴权/剥离）。
- 完成 3 项后，FINAL-V292 可复跑 canonical 全绿（p11/v2x/ota）+ JWT-free 面整改确认 → 判权威 PASS。

## 8. 审计不变性声明
- 全程只读核对 + 正式命令独立复现（git read-only / pymysql 只读 SELECT / live RPC / docker inspect / 仓库 e2e 脚本）。
- 唯一新增落盘 = evidence/v29/v292-reaudit/20260809-045416/（本报告 + 七件套 + canonical stdout + checksums）。
- 未修改任何源码/迁移/配置/测试/合约/DB 对象；未执行任何 git 写操作（无 add/commit/push/reset/checkout/stash/clean）。
- 未启动/停止任何容器；未修改 DB 数据（canonical e2e 按既有语义向共享栈写测试链数据，系脚本自身设计，
  非 hermes-verify-*，为仓库目标验收规格）。
- 未创建 hermes-verify-* 及任何常驻临时脚本；只读 DB/RPC 探针用临时脚本即时删除未留仓库。
- checksums.sha256 重算 match=9/9 mismatch=0。
- 本报告所有 DB 值/链上值/脚本输出均来自本卡现场直接读取，可由独立审计员按 commands.txt 复现。

— auditor, FINAL-V292-REAUDIT, 2026-08-09
