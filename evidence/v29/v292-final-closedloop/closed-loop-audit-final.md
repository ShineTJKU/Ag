# AegisTrust V2.9.2 FINAL 独立闭环审计 — closed-loop-audit-final

> 日期   : 2026-08-09 02:1X (+08:00)
> 任务卡 : kanban t_19fe168680742 「FINAL 独立闭环审计」(aegistrust-v29 board)
> 角色   : auditor（联合 integrator 独立复现；正式命令实跑 authorized by 任务卡）
> 分支   : main @ HEAD 2d2ff73
> 模式   : 只读核对 + 正式命令独立复现（HTTP 调用 + real-DB + 真实链 + e2e 脚本）
> 依据（唯一范围来源）: docs/project-history/2026-08-08_v292_closure_plan.md 完成定义六条
>        + 决策 D3(live Besu 须 4-validator QBFT) / D8(CLOSED 判据 12 条)
>        + 上一轮审计 evidence/v29/v292-closedloop-audit/closed-loop-audit.md
>        + P0-1..P0-11 各 final-report（evidence/v29/v292-p0/*/）
> 结论   : 需人工复核（全量真闭环 = 否；OT 侧结算/反馈段为测试注入的假锚定，非生产真闭环）

---

## 0. 核对起点声明

- 开工先读：closure_plan（完成定义六条 + D3/D8）、上一轮 closed-loop-audit.md（GAP-A..H 全量真闭环=否，
  主缺口 结算+Transition 段无生产调用点）、P0-1..P0-11 全部 final-report、v292 全部 P0-7 件套。
- 授权状态（本卡 body 明示）：「docker 栈运行中可实跑」「正式命令实跑（HTTP+real-DB+真实链）」
  「综合 integrator 复现」→ 本卡获授权执行正式验收命令并落盘 evidence 七件套到
  evidence/v29/v292-final-closedloop/。未授权:修改代码/git 写操作/启停容器。
- fail-closed 原则：仅凭「有代码+有测试」不得判 CLOSED；凡生产接线断 / 数据被 fake 注入即记 NOT_CLOSED/PARTIAL。
- 不允许把 TARGET 当 CURRENT：以下每条结论均按我刚独立实跑 + real-DB 读回为准，不转引报告声称。

---

## 1. 分支 / HEAD / 提交链 / 工作区

- 分支 main；HEAD=`2d2ff73`（feat(chain): P0-11 AuditBundle rebuild from operation_id）。
- 提交链线性（无 merge），P0-1..P0-11 自底向上 child-parent 逐一核对全命中：
  `9fc30bf→c1282c4→330a69e→0a7a461→27de5e9→f0a795a→9fb4808→06dc98f→2505d6d→4fe6003→e4df4b0→
   3328767→6fe823f→4399a56→20ad293→c797cd4→d8f3453→2d2ff73`
  （P0-1 HTTP wiring → P0-6 low-S → P0-7 live Besu → P0-8 OTA E2E → OTA-OPID-THREAD →
    RIG-GATEWAY-SIG → P0-9 DK → P0-10 V2X → P0-11 AuditBundle）。
- 工作区：git status --porcelain 共 9610 行（9337 D / 137 M / 136 ??）——既有 G1 卫生积压（TASK-002 legacy），
  非本卡引入；本卡全程只读核对该文件树，未触碰。HEAD 已提交代码在独立复现中可编译/可实跑（见 §3）。

---

## 2. 证据文档清单（各角色置信度）

| 文档 | 角色 | 独立核对 |
|---|---|---|
| 2026-08-08_v292_closure_plan.md | 唯一范围来源 | 完成定义六条 + D3/D8 全读 |
| v292-closedloop-audit/closed-loop-audit.md（上轮） | 上轮审计 | 全读；GAP-A..H 承接 |
| v292-p0/*/ 各 P0-1..P0-11 final-report | 实现方自报 | P0-1..P0-8 全读 + P0-9/10/11 全读 |
| git 提交链（P0-1..P0-11 提交） | 事实源 | §1 逐一对齐 parent |
| 生产 MySQL 3307：schema_migrations / operations / settlement_record / evidence_events / evidence_anchors / chain_anchors / v2x_reputation | 事实源（real-DB 读回） | §3 直接查询，非转引 |
| live Besu 8545(Clique)/8555(QBFT 4v): eth_blockNumber/eth_getTransactionByHash/qbft_getValidators | 事实源（真实链） | §3 直接 RPC |
| tools/e2e_{no_vehicle,p11_auditbundle,v2x_chain,dk_chain}_test.py | 正式验收脚本（目标验收规格） | §3 全部实跑 + stdout 落盘 |

---

## 3. 独立复现（正式命令 + real-DB + 真实链，全部本卡现场执行）

### 3.1 迁移链完整性（HEAD 源码 + 生产库一致）
- 源码 `apps/cloud-api-go/internal/infrastructure/migrations/migrations.go:22` `var migrations`：
  版本 = **1..59 ∪ 64..78**，60/61/62/63 不在注册表（ISE-R RM2 worktree 预留槽，本线未占）。up77=operations、
  up78=settlement_outbox。**与 P0-1..P0-11 各报告声明的 1..up78 一致，预留合规。**
- 生产库 schema_migrations 头 = **78**，已应用 74 个版本（78-4 预留），与源码表一致。

### 3.2 正式回归（live 全栈 8000/8545/3307）
| 命令 | 结果 | 落盘 stdout |
|---|---|---|
| python tools/e2e_no_vehicle_test.py | **PASS=19 FAIL=0 exit=0** | regression-no-vehicle.txt |
| python tools/e2e_p11_auditbundle_test.py（含跑 worker TestOTAE2E → 共享 MySQL） | **PASS=35 FAIL=0 exit=0** | p11-canonical-e2e.txt |
| python tools/e2e_dk_chain_test.py | **PASS=11 FAIL=0 OBS=1 exit=0** | dk-canonical-e2e.txt |
| python tools/e2e_v2x_chain_test.py | **PASS=14 FAIL=1 OBS=1 exit=1** | v2x-canonical-e2e.txt |

### 3.3 real-DB 读回（operation_id 贯穿真实性核对）
生产 MySQL(3307)：
- `operations`: 3 行，全部 COMPLETED，OTA 域，operation_id = 89acaaa3…/2b2fe606…/1b35390a…
- `settlement_record`: 恰好 3 行，**全部 anchor_block_number=1234567（fixture）、created_at=0、finalized_at=1900000500**；
  NORMAL=SETTLED_TRUSTED，ATTACK/FAILURE=SETTLED_UNTRUSTED。
- `evidence_events`（3 条 OTA 操作绑定行）: **anchor_status='PENDING'，tx_hash=NULL，block_number=NULL**。
- `audit_reconstruction_bundle`（3 行）: anchor_tx_hash / anchor_block_number=**1234567** / on_chain_root=evidence_set_root（自洽但非链上回读）。
- `evidence_anchors`: OTA 三条 evidence_id 对应行 anchor_status=**PENDING**、block_number=500。
- live GET /api/v1/operations/89acaaa3… → chain.anchor.block_number=**500**、chain.settlement[0].anchor_block_number=**1234567**、
  chain_tx_hash=9dac3120…；**两处 block 号互相矛盾（500 vs 1234567）**。

### 3.4 真实链核对（eth_getTransactionByHash）
- **证据批锚定是真链**：chain_anchors 里 evidence_batch 的 tx（a33ea67…/0be394…/78bd64…/f8f48e…）
  在 8545 全部查到真实 block（0x26f6..0x2785）。
- **V2X trust event 证据锚定是真链**：TE-0f65b0f…(b10117)、TE-56258c…(b10115)、TE-716877…(b10114) 真实 tx 可查回。
- **OTA 结算 chain_tx_hash=9dac3120… 在 8545 与 8555 均查不到交易（返回 null）** → 该 hash 非真实链上交易，
  是测试注入的伪锚定参考。
- live Besu：8545 Clique eth_blockNumber = 11282；8555 QBFT 4 validator 确认（4 验证者 + net_peerCount=4），D3 满足。

### 3.5 V2X 真 E2E 复现异常（P0-10 声称 PASS=15/0，本卡复现 FAIL）
- P0-10 复现: **PASS=14 FAIL=1 OBS=1**。FAIL 步 = [16] 「V2X evidence ANCHORED on live Besu」——
  新建 EVID-V2X-…-TE-1d84d6b… 在等待窗口内 anchor_status 停在 **UPLOADED**，未达 ANCHORED。
  等 45s 后再读：三条新 TE 证据仍 UPLOADED，未自驱锚定。→ 证据→锚定链的**实时消费不可靠复现**（时序依赖）。
  （注：旧 P0-10 运行产生的 TE-* 证据确已真实 ANCHORED；但新 run 不保证自驱锚定。）

---

## 4. 逐链 / 逐项核对（完成定义六条 + D8 CLOSED 判据 12 条）

### 4.1 P0-1 operation_id + Envelope — IMPLEMENTED（基座真；贯穿到结算段被 P0-11 假锚定污染）
- ① 生产入口 YES（POST /evidence/events + GET /operations HTTP）
- ② 非 test 调用链 YES（operationssvc + operations handler + envelope 验签）
- ③ 真实 MySQL YES
- ④ operation_id 贯穿到 evidence/settlement/AuditBundle：**部分（GET /operations 可重建名 stage，但 settlement 的
  anchor_block=1234567 为 fixture，非真实链回读）**
- ⑤ 结算→下一 Authorization：OT 段 NO（见 4.8）
- ⑥ 独立 E2E：GET /operations 重建可复现 PASS；但 `chain.anchor`/`chain.settlement` 依赖测试注入假锚，非真实链证。

### 4.2 P0-2 Settlement Worker — **NOT_DEPLOYED / IMPLEMENTED_NOT_WIRED_FOR_PRODUCTION**
- settlement-feedback-worker 为 `cmd/settlement-feedback-worker/main.go`，但**生产 compose
  docker-compose.aegisdrive-final.yml 未定义该服务、无该容器运行**（docker ps 实测）。
- `settlement_record` 生产表数据由 worker 集成测试/TestOTAE2E 写入（created_at=0、anchor=1234567），
  **非部署 daemon 真实消费 ANCHOR_FINALIZED handoff 产出**。
- → ② 非 test 生产链路 NO（无部署 daemon）；⑤ 结算改变下一 Authorization NO。

### 4.3 P0-3 Transition 生产接线 — **IMPLIED BY fixture（production executor 未在部署 daemon 上驱动）**
- transitionexec.Executor（SQL 写 capability/lease/use-key）real-DB 集成测试证明存在；**但生产 daemon
  （settlement-feedback-worker）未部署**，故这条「生产接线」未被任何运行中进程调用，仅测试驱动。
- TestOTAE2E 用的是 `fakeTransitionExecutor`（ReadBackBlock=88/91/95 硬编码），**非生产 executor**。

### 4.4 P0-4 State 反馈 Authorization — **PARTIAL**
- statefeedback 读侧 + ota/e2e.go authorize 生产 call-site 存在（real-DB 测试证明）；但依赖 P0-3 的
  transition 真实落库（未在部署 daemon 上被驱动）。
- DK reverse-governance（P0-9 独立闭环）真实可复现（见 4.6）。

### 4.5 P0-5 OTA RecheckOnAccept — IMPLEMENTED（生产 daemon + real-DB）
- ota-worker 生产绑定 CheckGatewayAccept→RecheckOnAccept(O13)，real-DB 集成测试 PASS；行为属实（P0-5 验收 ①②③ 独立口径可通过）。

### 4.6 P0-6 low-S 修复 — PASS（签名校验完整性，独立可复现）
- 生产网关签名验签 low-S 强制 + 9 项测试；本卡未发现回归（e2e 19/0 通过）。该项为签名完整性，不依赖闭环。

### 4.7 P0-7 live Besu 终局 — **D3 满足（4-validator QBFT 真实）**，但事件→投影→DENY 为「grant/revoke 演示」非本结算链
- 4-validator QBFT 8555 真实跑（4 验证者 + peer 4）。P0-7 的 chain→projection→MySQL→READ→DENY 演示可复现。
- 该项证明的是**独立 chain-event→投影**，与 OTA 结算链互不系，不写 OTA closure。

### 4.8 P0-8/9/10/11 （结算/反馈/AuditBundle 收尾三链）——**结算语义为测试注入假锚，非生产真闭环**
- P0-8 OTA: chunk_size 缺陷已修（2505d6d/9fb4808）；但 OTA HTTP 面到 settlement/transition 段此前未达，
  后续被 TestOTAE2E + archivedChainReader 填上假结算。
- P0-9 DK: **独立可复现 PASS=11/0**——租约 FROZEN→grant 抑制→下一次 unlock DENY 用真实 HTTP+MySQL 实证，
  该项 D8⑨⑩ 达成（但 DK 不走 settlement/链上终局）。
- P0-10 V2X: **reputation 真实变化 + 下一评估 DENY 实证（PASS 14/1）**，但新证据**未自驱锚定（FAIL:16）**
  且无 V2X 专属 settlement。
- P0-11 AuditBundle: read-side 重建 + Envelope 单 id PASS=35/0（仅读，来自同一 operation_id 各表），
  **但 `chain.anchor`/`chain.settlement` 中 block=500/1234567 互相矛盾且 chain_tx_hash 不在任何链** →
  该「anchor resolved」是假锚定阶段，直接违反 D8⑥ + closure_plan fail-closed 结算契约。

### 4.9 D8 CLOSED 判据 12 条（本卡独立裁定）
| # | 判据 | 裁定 |
|---|---|---|
| ① 正式 ingress | 部分（DK/OTA HTTP/worker 真；结算 worker 无部署 daemon） |
| ② 非 test 完整生产调用链 | **NO**（settlement/transition 段由 Go 测试 + fixture 驱动，非运行 daemon） |
| ③ operation_id 入口→AuditBundle 不变 | 部分（读侧重建可复现，但结算 anchor 为 fixture） |
| ④ 真实 MySQL/4-validator Besu | MySQL **YES**；Besu QBFT **YES**（4v 8555） |
| ⑤ Evidence 真实 Merkle root | 部分（OT 证据事件落库；锚定未达 / leaf root 未独立举） |
| ⑥ Anchor 真实 receipt+block+finality | **NO（OT 结算）**——chain_tx_hash=9dac3120 非任何链交易；settlement anchor_block=1234567 不可能；证据 anchor_status=PENDING |
| ⑦ Settlement 生产 DB 记录 | 记录确有，但由 **Go 测试假锚注入**写库（created_at=0 / block=1234567），非部署 daemon 真实结算 |
| ⑧ TransitionCoordinator 生产调用 | **NO**（production executor 无部署 daemon 驱动；TestOTAE2E 用 fakeTransitionExecutor） |
| ⑨ authoritative state 真变 | 部分（V2X reputation 真变；OTA 新状态=fixture 路径） |
| ⑩ 下一 Authorization 观察到变化 | **部分**：DK=真（11/0 复现）；V2X=真（reputation→DENY）；OTA=假锚路径 |
| ⑪ canonical E2E 生产入口独立复现 | 部分（DK/p19/regression 可复现；**V2X 锚定不可靠复现 FAIL**） |
| ⑫ AuditBundle 用 operation_id 重建 | **部分**（read-side PASS=35/0，但锚定/结算 stage 含 fixture 值） |

---

## 5. 对应「业务结果形成链上可信证据 + 已结算安全事实重新进入状态机约束下一次操作」的逐句核对

任务要求对照用户完成态描述句逐条验证：
1. 「业务结果形成链上可信证据」：
   - **部分真实**：V2X trust-event 证据 + evidence_batch 均真实锚定到链（chain_anchors 真实 tx，block 可查）。
   - **OT 结算段不真实**：`settlement_record` 的 ANCHOR 引用（1234567 / 9dac3120）非真实链上证据，
     evidence_events 自身仍是 PENDING——「可信证据」的锚定收尾未达成，结算建立在假锚上。
2. 「已结算安全事实重新进入状态机约束下一次操作」：
   - **DK 达成**（FROZEN lease→grant 抑制→next unlock DENY，真实 HTTP+MySQL，11/0 复现）。
   - **V2X 部分达成**（reputation 变化→下一评估 DENY 真实，但 new evidence 未自驱锚定）。
   - **OTA 决策进入状态机**：依赖 settlement-feedback-worker + transitionexec 的生产接线，因为
     worker 未部署 + TestOTAE2E 用 fake executor，**该反作用在产线无部署触发点** → 未达成。

→ 用户完成态描述句：**整体不完全成立**。DK 的反向治理闭环真实成立；V2X 证据真锚定但结算/锚定时序不稳；
OT 的「业务结果→链上可信证据→结算→状态机反作用」在产线上为测试注入假锚，未形成生产真闭环。

---

## 6. 缺口列表（GAP-N；每条：现象+影响+消除方式）

| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| GAP-1 | **BLOCKER** | P0-11 canonical 链的 OTA settlement_record/anchor 是 Go 测试（TestOTAE2E + archivedChainReader）注入的假锚：settlement.anchor_block_number=1234567、chain_tx_hash=9dac3120 在 8545/8555 均查无该交易、evidence 行 anchor_status=PENDING；GET /operations 呈现相互矛盾的 anchor.block=500 与 settlement.block=1234567 | 「SETTLED_TRUSTED」结算无真实链上证据支撑，违反 closure_plan fail-closed 结算契约与 D8⑥⑦；审计链在结算/锚定段不可信 | 由**部署的 settlement-feedback-worker + 真实 anchor signer** 消费真实 ANCHOR_FINALIZED handoff，用真实链 receipt 校验后再写 SETTLED；删除/替换测试注入假锚；证据链必须先 ANCHORED 才允许出现 SETTLED（DB 侧加约束） |
| GAP-2 | **BLOCKER** | settlement-feedback-worker 生产组件未部署/无容器运行（compose 无定义）；production transitionexec 未被任何运行 daemon 驱动，TestOTAE2E 用 fakeTransitionExecutor | 结算→Transition 生产接线不存在——D8②⑧ 不满足，「结算改变下一 Authorization」无产线触发点 | 在 final compose 定义并部署 settlement-feedback-worker（真实 DB + real chain reader + transitionexec executor），并接回生产 handoff |
| GAP-3 | MAJOR | V2X canonical E2E 本卡复现 FAIL（PASS14/1）：新建 V2X 证据在等待窗口/45s 内**未自驱 ANCHORED**（停在 UPLOADED） | 证据→链锚定的实时消费不可靠复现（时序依赖）——D8⑥/完成定义⑥ 不满足「独立 E2E 可复现」 | 定位证据-worker→anchor-worker 消费节奏/失败重试，使新证据 UPLOADED→ANCHORED 可靠；验收脚本改进为等待链终局而非固定窗口 |
| GAP-4 | MAJOR | closure_plan 完成定义 #2/#5/#6 在 OTA 结算/反馈侧整体未达（见 4.2/4.3/4.8）；全链 CLOSED 依赖部署 daemon 而非 Go 测试写库 | 不能把「测试驱动写生产库」当作「生产真闭环」 | 重跑 P0-2/P0-3/P0-11 canonical 验收时改为「从生产 daemon + 真实链入口」产出，禁止 Go 测试直接写结算表 |
| GAP-5 | MAJOR | live Besu 结算段：即便 4-validator QBFT 齐全（D3 满足），OTA 结算链并未实际打到 QBFT——文档声称用 8545(Clique，单链) 锚定，而 QBFT 8555 仅承载 P0-7 chain-event 演示 | 结算终局是否为「联盟链终局」（跨验证者 finality）证据不足 | 用 RPC 指向 4-validator QBFT（8555）重跑 OTA 结算 canonical，出示 receipt+finality 跨验证者证据 |
| GAP-6 | MINOR | P0-10 复现 stdout 中既有 PASS 名与状态自相矛盾（「(UPLOADED->BATCHED->ANCHORED) anchor_status=UPLOADED」），名含 ANCHORED 而值 UPLOADED | 证据可读性/轨迹误导 | 修正断言输出措辞，使检查名反映实际断言值 |
| GAP-7 | INFO | 工作树 9610 行既有未提交变更（G1 卫生积压，9337 D / 137 M / 136 ??） | 仓库卫生 G1 未过；fresh checkout 不可复现 | 既有项，非本卡引入；照 TASK-002 分类推进 |

---

## 7. 结论（二元）

**需人工复核（fail-closed：AegisTrust V2.9.2「全量真闭环」= 否，任一关键链不满足即不注水 PASS）**

判定依据：按任务 body 完成定义六条 + D8 判据逐项独立核对：
1. **已成真闭环的真实部分（如实记为真，不因整体未闭环而否定）**：
   - 证据→链真实锚定管道（evidence_batch + V2X trust-event 证据）：真实 tx、真实 block，eth_getTransactionByHash 可回（§3.4）。**D8④⑥(证据侧) 局部成立。**
   - 数字钥匙反向治理（FROZEN→grant 抑制→next unlock DENY）：真实 HTTP+MySQL，本卡 11/0 可复现。**D8⑨⑩(DK) 成立。**
   - V2X 声誉→下一评估权重(DENY)：真实，reputation 落库读回。**D8⑨⑩(V2X) 成立（但锚定时序不稳，GAP-3）。**
   - operation_id 贯穿 + AuditBundle 读侧重建 + Envelope 单 id：GET /operations 完整责任链重建 PASS=35/0（仅读）。**D8③⑫(读侧) 成立，但结算/锚定 stage 含 fixture 值。**
2. **生产真闭环缺失（BLOCKER）**：
   - **OT 结算段是测试注入假锚**：settlement_record 的 SETTLED_TRUSTED 建立在 anchor=1234567 / chain_tx_hash 不在任何链上之上，而证据自身 PENDING（GAP-1）。这直接违反 closure_plan「无真实 anchor receipt → 禁 SETTLED → BLOCKED，不 fallback」与 D8⑥⑦。正是任务要抓的「假闭环」。
   - **settlement-feedback-worker / production transitionexec 未部署**（无容器、无 compose 定义），结算→Transition 生产接线不存在（GAP-2），D8②⑧ 不满足，**完成定义 #5「结算改变下一 Authorization 实际读取状态」在产线无部署触发点**。
3. **不可复现项标 PARTIAL/IMPLEMENTED_NOT_WIRED**：V2X 新证据自驱锚定 FAIL（GAP-3）、live-Besu 结算未打到 QBFT（GAP-5）。
4. 禁止把「Go 集成测试写生产库」当作「生产 daemon 真闭环」：P0-11 canonical 链的数据由 TestOTAE2E 写共享 MySQL，其 `archivedChainReader(fake anchor)` + `fakeTransitionExecutor` 使 D8②⑤⑥⑦⑧ 不能判已达。

**因此**：AegisTrust V2.9.2 **不满足「业务结果形成链上可信证据 + 已结算安全事实重新进入状态机约束下一次操作」的全量生产真闭环**。
数字钥匙反向治理闭环真实成立；证据真实锚定管道真实；但 **OTA 的业务结算语义由测试注入假锚伪造、生产结算/Transition daemon 未部署**——
凡依赖「SETTLED_TRUSTED + 状态反馈」的演示，必须先消除 GAP-1/GAP-2 才能显示为生产可用。任何把 OTA 结算视为已完成证据的声明，在未部署真实结算/反馈段前禁止显示为 PASS/CLOSED。

- 对完成定义六条逐条总评：① 生产入口 部分（结算无入口）；② 非 test 完整调用链 NO（结算段测试驱动）；③ 真实 MySQL/Besu 局部 YES（假锚污染 OT 结算）；④ operation_id 贯穿 部分（读侧真，结算锚 fixture）；⑤ 结算改变下一 Authorization NO（OT）；⑥ 独立 E2E 可复现 部分（DK/回归可复现；V2X 锚定 FAIL）。**缺②⑤⑥ ⇒ 不得 CLOSED。**

---

## 8. 审计不变性声明

- 本审计全程**只读核对 + 正式命令独立复现**（git rev-parse/log/show/status；pymysql 只读 SELECT；live RPC
  eth_blockNumber/eth_getTransactionByHash/getValidators；正式 e2e 脚本执行）。
- **唯一新增落盘** = 本 evidence/v29/v292-final-closedloop/（closed-loop-audit-final.md + 20260809-021037/ 七件套），
  均为任务卡明示交付物。
- **未修改任何源码/迁移/配置/测试/合约/DB 对象；未执行任何 git 写操作（无 add/commit/push/reset/checkout/stash/clean）。**
- **未启动/停止任何容器；未修改 DB 数据**（e2e 脚本按既有语义向生产库写测试链数据，系脚本自身设计；脚本非 hermes-verify-*，为仓库提交的目标验收规格）。
- 未创建 hermes-verify-* 或任何临时验证脚本常驻；现场命令均为正式命令 / 仓库脚本 / 只读查询（临时脚本均在读取 DB 后即时删除，未留在仓库）。
- 工作区相对审计起点无由本卡引入的新增脏文件（除 evidence 七件套）；9610 行既有未提交为 G1 卫生积压，非本卡引入。
- 所有「文件:行」/ DB 值 / 链上值均来自本卡现场直接读取，可由独立审计员按 §3 命令复现。

— auditor, 2026-08-09
