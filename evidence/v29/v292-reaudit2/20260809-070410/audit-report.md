# AegisDrive ISE-R V2.9.2 收官复验（第二轮）· 安全审计报告 — 整改波后全量真闭环复判

> 日期: 2026-08-09 07:0x (+08:00) | 任务: kanban t_7c3a3484 (REAUDIT2-V292, run 134)
> 角色: auditor（integrator 独立复现） | 分支: main @ HEAD 104f92c | 模式: 只读核对 + 正式命令独立重跑
> 依据(唯一范围来源): docs/project-history/2026-08-08_v292_closure_plan.md 完成定义六条 + D8(判据12条)
>   + evidence/v29/v292-reaudit/20260809-045416/audit-report.md（05:0x FINAL，NOT clean PASS，NEW-GAP-A/B/C/D 承接）
>   + 本轮整改波各 audit 复验（audit-FIX-V292-TOOLS-04 t_3444bdae=PASS、audit-FIX-V292-SEC-02 t_b9fff926=PASS）
> 双亲解锁: audit-FIX-V292-TOOLS-04 (done PASS) + audit-FIX-V292-SEC-02 (done PASS) → dispatcher 已 promote 本卡
> 结论: **需人工复核（NOT clean PASS）** — 四个 NEW-GAP(A/B/C/D) 与 GAP-AUD-2 均已独立实证消除，生产真闭环与
>       JWT-free 面闭合成立；但整改波引入 dk_chain canonical e2e 回归（FAIL×2），完成定义#6/D8⑪对 DK 链
>       不可独立复现绿，fail-closed 不注水，不判 clean PASS。

---

## 0. 核对起点声明
- 开工先读：audit-report.md（05:0x FINAL，NEW-GAP-A/B/C/D 定义与处置）、closure_plan（完成定义六条 + D8 判据）、
  audit-FIX-V292-TOOLS-04（t_3444bdae）/ audit-FIX-V292-SEC-02（t_b9fff926）两亲卡 audit-report（均 PASS）。
- 整改链权威 = evidence/v29/ FIX 系列（docs/project-history/implementation/ 不存在，与 05:0x 判定一致）。
- 授权状态（本卡 body 明示）：正式命令 = 全链 canonical e2e 独立重跑（no_vehicle/p11/dk/v2x(默认8555)/ota(8555)）
  + real-DB 只读核对 + live RPC（8545/8555）+ 未认证 profile probe + checksums；只读，不改代码/DB/容器，不写 git，
  不创建 hermes-verify-*。
- 本卡对整改后全链（含 V2X/OTA/DK 闭环 + JWT-free 面）重新独立判定，替代 05:0x 的 NOT clean PASS。
- fail-closed：凡独立复现失败/工具回归即记缺口，不掩盖不注水。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 main；HEAD=104f92c（FIX-V292-TOOLS-04）。本轮整改波提交链（自 05:0x FINAL HEAD f006b1a 起）：
  8b87548(TOOLS-01)→672717b/53474dc(SEC-01)→b6ade6c(TOOLS-02)→96404c5/a53775d(SEC-02)→4ec9abd/75f752c(TOOLS-03)
  →104f92c(TOOLS-04)。父子连续，HEAD=104f92c 即最后整改提交。
- 修复提交范围核对（git show --name-only）：
  - SEC-01 672717b：cloud-api-go vehicle.go + security gate/middleware/router + 测试（http auth 层），无迁移/协议/DB。
  - SEC-02 96404c5：vehicle.go + 守卫测试，无越界。
  - TOOLS-04 104f92c：internal/ota/{e2e.go,e2e_opid.go,e2e_integration_test.go} + tools/e2e_p11 + evidence，无迁移/协议。
- 工作区：既有大量未审阅变更（G1 卫生积压 TASK-002，非本卡引入）；本审计只读未触碰文件树。
- 迁移链：见 §5。

## 2. 证据文档清单（角色 + 置信度）
| 文档 | 角色 | 独立核对 |
|---|---|---|
| v292-reaudit/20260809-045416/audit-report.md | 05:0x FINAL 基线 | 全读，NEW-GAP-A/B/C/D 逐条承接 |
| v292-fix-tools-04/20260809-064954/final-report.md + 七件套 | FIX-04 实现 | 全读；checksums 独立重算 10/10 MATCH |
| v292-fix-tools-04-audit/20260809-065654/audit-report.md | 亲卡复验(PASS) | 全读 |
| v292-fix-sec-02/{final-report,audit-report} + 七件套 | FIX/audit SEC-02 | 全读；checksums 独立重算 26/26 MATCH |
| v292-fix-sec-01/artifacts/{live-un(auth,signed)-body}.json | SEC-01 安全门 | 读；unauth=AUTH_REQUIRED/grants剥离、signed=grants 2 |
| 生产 MySQL aegisdrive@3307 各表 | 事实源 | §3 只读 SELECT |
| live QBFT 8555 / Clique 8545 | 事实源 | §3 RPC 直读 |
| cloud-api:8000 live probe | 事实源 | §3 未认证 profile probe |
| tools/e2e_{no_vehicle,dk,v2x,ota,p11}_chain_test.py | 正式验收脚本 | §3 全部实跑 + stdout 落盘 |

## 3. 逐项独立复验（本卡现场执行，BASE/HEAD=104f92c）

### 3.1 NEW-GAP-A（v2x 默认 BESU→8555）— 已消除
- 源码：tools/e2e_v2x_chain_test.py:22 `AEGIS_V2X_BESU` 默认 = http://127.0.0.1:8555（QBFT）。
- 独立重跑 `python tools/e2e_v2x_chain_test.py`（默认无 env 覆盖）=> **PASS=15 FAIL=0 OBS=1** exit 0
  （v2x-canonical-e2e-8555.txt）。check16 V2X evidence ANCHORED on live Besu tx=0x61cfbb49.. block=0x3901
  db_block=14593 head=0x3902 finality_depth=1。OBS=1 为良性单 CAM 保持 ACTIVE_WITH_MONITORING（正确，非失败）。

### 3.2 NEW-GAP-B / GAP-AUD-2（produce 走生产 worker 真锚路径，无 go 测试直写 SETTLED）— 已消除
- 源码：git grep persistSettlementRecord apps/cloud-workers-go/internal/ota/ => **0 hits**（全仓 18 hits 均为
  evidence 归档/旧 P0 artifact 副本，无活动源码）。e2e_opid.go 已无 persistSettlementRecord/allowsEmpty/transitionTypeFor；
  e2e.go:590 buildAndPersist 终止于 advanceOperation(EVIDENCED)，不再直写 settlement_record，settlement 交给部署 worker。
- 脚本：tools/e2e_p11_auditbundle_test.py 不再运行任何 go test；逐 op 建 operation+UPLOADED 证据，await 部署 worker
  （evidence-worker→anchor-worker 真锚→settlement-feedback-worker 真链 finality→SETTLED→COMPLETED）。
- 独立重跑 `AEGIS_P11_MYSQL_DSN=<prod> python tools/e2e_p11_auditbundle_test.py` =>
  **PASS=35 FAIL=0 OBS=0** exit 0（p11-canonical-e2e.txt）。3 fresh op（NORMAL=9fb10f81/ATTACK=88e523cd/FAILURE=f4236627）
  均经部署 worker 真锚路径驱动到 COMPLETED；REBUILD 全链证据→锚→结算→授权→执行→新状态→transition 全解析、
  Envelope rule 全部 stage→同一 operation_id。
- DB 交叉（db-readback.txt）：3 fresh op settlement_record NORMAL=SETTLED_TRUSTED / ATTACK,FAILURE=SETTLED_UNTRUSTED
  (fail-closed)，block=14606 tx=0x0affc7226b48ae..；operations=COMPLETED；evidence_events 锚 ANCHORED block=14606
  payload.produce="deployed-worker-real-anchor"；evidence_anchors 3 行 ANCHORED block=14606 tx 同；adverse op →
  state_transition_requirement SUSPEND_CAPABILITY/SATISFIED。

### 3.3 NEW-GAP-C（ota canonical check7 锚定回读 block 非 null）— 已消除
- 源码：e2e_ota_chain_test.py:146-176 check7 现为 bounded-wait（AEGIS_OTA_GRANT_WAIT_SEC）+ 候选端点 [GRANT_RPC,BESU]
  探真 block（ONLY on_chain_status=anchored AND tx resolves with real block）。
- 独立重跑 `AEGIS_BESU_RPC=http://127.0.0.1:8555 AEGIS_OTA_GRANT_RPC=http://127.0.0.1:8555 python tools/e2e_ota_chain_test.py`
  => **PASS=16 FAIL=0 OBS=0** exit 0（ota-canonical-e2e-8555.txt）。check7 grant anchored on live Besu
  tx=0x7fec908ae77a.. block=0x390a(=14602) 非 null。

### 3.4 NEW-GAP-D + GAP-1（JWT-free profile 不返回活动数字钥匙/OTA 授权材料）— 已消除
- 源码读核：vehicle.go:742 `profileAuthorized := verified.GatewayID != "" && verified.GatewayID == gatewayID`
  （verified 来自 OptionalGatewaySignature middleware，即网关 X-Aegis 签名，非 admin JWT）；SEC-02 将 5 个敏感
  生命周期字段（binding/identity/key_identity_status + bind hash/block）收入 `if profileAuthorized{}`（vehicle.go:958-964）。
- 独立 live probe（security-probe.txt）：unauth GET /api/v1/gateways/P08-GW1/profile =>
  authorization_status=AUTH_REQUIRED、active_grants count=0、binding_status/key_identity_status key **不存在**。
  => 未认证不再返回活动 DIGITAL_KEY/OTA 授权材料亦不泄漏 binding/key 生命周期状态。NEW-GAP-D + GAP-1 双双闭合。
- 认证路径：SEC-01 live-signed-body.json 显示 signed 调用 authorization_status=ACTIVE grants=2；SEC-02 审计已
  独立实证认证路径返回完整 profile（5 敏感字段 + 活动 grants）。认证框架不降级（部分签名头→401）。

### 3.5 生产真闭环（完成定义#1-#5 续接 05:0x 已证 + 本轮重跑关键点）— 独立实证成立
- no_vehicle regression: **PASS=19 FAIL=0** exit 0。
- settlement_record：31 行，假锚（block=1234567/finalized/created≥2e9）=0；全部真 anchor_block_number + 66-char
  chain_tx_hash；13 distinct tx；先 ANCHORED 后 SETTLED 语义（evidence_anchors/evidence_events ANCHORED 先于
  settlement_record SETTLED）；up79 触发 trg_settlement_require_anchor_insert/update 存在（D2 锚定硬规则）。
- live RPC（rpc-verification.txt）：QBFT 8555 net_version=20261209 net_peerCount=4 head=14586；
  settlement tx 4 抽样 = 4/4 REAL（block 8892/13773/13936/14299 均 status 0x1 logs 1）。
- worker daemon：settlement-feedback-worker Up 3h / anchor-worker Up 3h / evidence-worker Up 4h（docker ps 本场）。
- SUSPENDED capability epoch：domain_capability_epochs 多行 ota/OTA_INSTALL SUSPENDED（valid_until +1y）；
  state_transition_requirement adverse→SUSPEND_CAPABILITY/SATISFIED → 下一 OTA Authorization CapabilityAllowed DENY 语义。

## 4. 逐链核对（完成定义六条 + D8 判据）
| 完成定义 | 裁定 |
|---|---|
| #1 正式 HTTP/daemon/stream 生产入口 | YES（cloud-api + deployed settlement/anchor/evidence/v2x worker）|
| #2 非 test 真实调用链 | YES（produce→deployed worker 真锚→settle→COMPLETED，非 go test）|
| #3 真实 MySQL/Besu（非 fake） | YES（real QBFT 8555 receipt + real MySQL，无 archivedChainReader 伪造锚）|
| #4 operation_id 贯穿到终局 | YES（produce 3 op 全 COMPLETED，REBUILD 全链同 operation_id）|
| #5 Settlement 改变下一 Authorization | YES（SUSPENDED capability epoch，CapabilityAllowed→DENY 语义）|
| #6 独立 E2E evidence 可复现 | **部分**（no_vehicle/v2x/ota/p11 可复现绿；dk_chain 因整改引入 FAIL×2，见 §6）|

| D8 判据 | 裁定 |
|---|---|
| ① 正式 ingress | YES |
| ② 非 test 完整生产调用链 | YES（生产 worker 驱动）|
| ③ operation_id 入口→AuditBundle | YES（p11 produce PASS=35/0 REBUILD 全链）|
| ④ 真实 MySQL/4-validator Besu | YES（net_peerCount=4；real MySQL 8.4）|
| ⑤ Evidence 真实 Merkle root | YES（evidence_batches ANCHORED + merkle）|
| ⑥ Anchor 真实 receipt+block+finality | YES（settlement 锚点 4/4 REAL：block/status0x1/logs1）|
| ⑦ Settlement 生产 DB 记录 | YES（31 行真锚，假锚=0）|
| ⑧ TransitionCoordinator 生产调用 | YES（adverse→SUSPEND_CAPABILITY SATISFIED→SUSPENDED epoch）|
| ⑨ authoritative state 真变 | YES（domain_capability_epochs SUSPENDED 落库）|
| ⑩ 下一 Authorization 观察变化 | YES（CapabilityAllowed 读 SUSPENDED→DENY 语义）|
| ⑪ canonical E2E 生产入口独立复现 | **部分**（no_vehicle/v2x/ota/p11 绿；dk_chain FAIL 见 §6）|
| ⑫ AuditBundle 用 operation_id 重建 | YES（p11 REBUILD 全解析）|

## 5. 迁移链记录完整性
- DB schema_migrations：75 applied，min=1 max=79，**缺失仅 [60,61,62,63]**（ISE-R RM2 worktree 预留槽，本线未占）。
  序列覆盖 1..59 ∪ 64..79（last20 = 56..59,64..79）。与 05:0x 一致，无新增迁移号未登记。
- 本轮整改 commit（SEC-01/02、TOOLS-01..04）均不触 migrations/（code/tools/evidence only），迁移链未被占/被改。

## 6. 缺口列表（GAP-N；每条：现象+影响+消除方式）
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| (05:0x) NEW-GAP-A/B/C/D | MAJOR/MINOR | §3.1-3.4 逐条独立复现**已消除** | 已闭合 | 由本轮整改波消除 |
| (05:0x) GAP-AUD-2 | BLOCKER | §3.2 独立复现**已消除**（produce 走生产 worker 真锚，无 go 测试直写 SETTLED）| 已闭合 | 由 FIX-TOOLS-04 消除 |
| **NEW-GAP-DK** | MAJOR(工具/验收) | dk_chain canonical e2e **PASS=8 FAIL=2**（FAIL3/FAIL5：NORMAL profile read 用 admin JWT（无网关 X-Aegis 签名）期望 active DK grant，但 SEC-01 证明持钥门现要求 X-Aegis 签名才暴露 grants → authorization_status=AUTH_REQUIRED dk_grants=0）；dk e2e 最后修改于 20ad293（早于 SEC-01），未同步到新 PoP 认证模型 | 完成定义#6 / D8⑪ 对 DK 链 "独立 E2E 可复现" 非开箱即绿；整改波未将 dk 验收脚本同步到 SEC-01 安全模型 | dk e2e NORMAL profile read 改为带网关 X-Aegis 签名（proof-of-possession）断言 active DK grant；或脚本将 admin-JWT 视为非 PoP 并改走 signed 路径 |
| (既有) GAP-7 | INFO | 工作树大量既有未审阅变更（G1 卫生 TASK-002）| 仓库卫生 | 既有项，非本卡引入 |

- [INFO] 产品/安全面本身未回退：认证（signed/PoP）路径实测 grants=2 ACTIVE 正常返回（SEC-01 live-signed）；
  未认证/非 PoP 剥离 grants 为 SEC-01 既定正确行为（非 bug）。**本缺口属验收规格脚本未同步，非产品缺陷。**

## 7. 结论（二元）
**需人工复核（NOT clean PASS，fail-closed）** —— 判定依据：
1. **四个 NEW-GAP(A/B/C/D) + GAP-AUD-2 全部独立实证消除**：v2x(默认8555) 15/0、ota(8555) 16/0 check7 block 非 null、
   p11 produce 35/0 走部署 worker 真锚（无 go 测试直写 SETTLED、git grep 0 hits）、未认证 profile 剥离授权材料
   （AUTH_REQUIRED + active_grants=0 + 5 生命周期字段不泄漏）。JWT-free 面已闭合。
2. **生产真闭环独立成立**：settlement_record 31 行全真锚（0 假锚）、先 ANCHORED 后 SETTLED、up79 触发就位、
   QBFT 8555 4 验证者 receipt 4/4 REAL、SUSPENDED capability epoch → 下一 Authorization DENY、
   transitionexec 生产驱动。完成定义#1-#5 达标；D8 ①②③④⑤⑥⑦⑧⑨⑩⑫ 达标。
3. **但不判 clean PASS**：整改波引入 dk_chain canonical e2e **回归**（FAIL3/FAIL5），由 SEC-01 证明持钥门改变
   profile 读取认证语义而 dk 验收脚本未同步所致。完成定义#6 / D8⑪ 对 DK 链不可独立复现绿。
   → 参照 05:0x 的判定原则（"须 canonical 全绿 + JWT-free 面整改确认 才判权威 PASS"），DK 链验收脚本
   未同步 = 完成定义#6 未全绿，故需人工复核（非产品 fail-closed 阻断，而是"整改波遗漏一处 DK 验收脚本同步"）。
4. 与 05:0x NOT-clean-PASS 相比：四 NEW-GAP + GAP-AUD-2 已实质消除、生产闭环+JWT-free 面成立，**仅存** DK
   验收脚本同步一处 MAJOR 工具缺口（不再有安全/闭环缺口）。

**下一步（建议 supervisor）**：
- 建小整改波：FIX-V292-DK01（将 tools/e2e_dk_chain_test.py NORMAL profile read 改走网关 X-Aegis 签名/
  proof-of-possession 路径断言 active DK grant，或显式区分 PoP 与非 PoP 断言）→ audit 复验 dk 15/0 →
  REAUDIT3 复跑 dk 全绿后即达权威 PASS。

## 8. 审计不变性声明
- 全程只读核对 + 正式命令独立重跑（git read-only / pymysql 只读 SELECT / live RPC / live profile probe /
  仓库 e2e 脚本，含对共享生产栈的 canonical e2e 按脚本设计语义写测试链数据）。
- 唯一新增落盘 = evidence/v29/v292-reaudit2/20260809-070410/（本报告 + 7 个 e2e/探针 stdout + db/rpc 核对 +
  checksums 11/11）。
- 未修改任何源码/迁移/配置/测试/合约/DB 对象；未执行任何 git 写操作（无 add/commit/push/checkout/reset）。
- 未启动/停止任何容器（仅 inspect + live HTTP/RPC 只读探测）；生产栈容器为 05:0x 遗留已运行。
- 未创建 hermes-verify-* 及任何常驻临时脚本；只读 DB/RPC 探针用 %TEMP% 临时脚本即时删除，未留仓库。
- checksums.sha256 独立重算：fix-tools-04 = 10/10 MATCH，fix-sec-02 = 26/26 MATCH；本卡证据自校验 11/11。
- 本报告 DB 值/链上值/脚本输出均来自本卡现场直接读取，可由独立审计员按 commands.txt 复现。

— auditor, REAUDIT2-V292, 2026-08-09
