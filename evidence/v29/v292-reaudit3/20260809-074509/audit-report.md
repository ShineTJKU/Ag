# AegisDrive ISE-R V2.9.2 收官复验（第三轮 · 权威 PASS 复判）· 安全审计报告

> 日期: 2026-08-09 07:5x (+08:00) | 任务: kanban t_5d2ee1cc (REAUDIT3-V292, run 137)
> 角色: auditor（integrator 独立复现，只读全量真闭环复判） | 分支: main @ HEAD 6f85e1f (FIX-V292-DK01)
> 模式: 只读核对 + 正式命令独立重跑（canonical e2e + real-DB 只读 + live RPC + live security probe + checksums）
> 依据(唯一范围来源): docs/project-history/2026-08-08_v292_closure_plan.md 完成定义六条 + D8(判据12条)
>   + evidence/v29/v292-reaudit2/20260809-070410/audit-report.md（07:0x，NOT clean PASS，NEW-GAP-DK 承接）
>   + evidence/v29/v292-fix-dk01/{final-report,七个件} + audit-FIX-V292-DK01/20260809-074219/audit-report.md（PASS + GAP-1 如实标注义务）
> 父卡解锁: audit-FIX-V292-DK01 (run 136) done PASS 07:43:18 → dispatcher 已 promote 本卡（supervisor 义务登记 GAP-1/GAP-2 计入本判）
> 结论: **PASS（权威 PASS，收官完成）** — dk canonical e2e 独立重跑全绿（NEW-GAP-DK 闭合，完成定义#6 / D8⑪ 达标），
>       回归五项全绿，产品认证面未回退，生产真闭环保持；GAP-1（认证面含未提交工作树代码）如实标注并以记录限制计入（非功能 FAIL）。

---

## 0. 核对起点声明
- 开工先读：REAUDIT2 audit-report.md（NEW-GAP-DK 定义与处置）、audit-FIX-V292-DK01 audit-report.md（PASS，含 GAP-1[MAJOR 证据分类不实]/GAP-2[MINOR 路径笔误] 两缺口与如实标注义务）、FIX-V292-DK01 final-report + 七件套。
- 整改链权威 = evidence/v29/ FIX 系列（docs/project-history/implementation/ 不存在，与 05:0x / REAUDIT2 判定一致）。
- 授权状态（本卡 body 明示）：正式命令 = 全链 canonical e2e 独立重跑（dk/no_vehicle/v2x(默认8555)/ota(8555)/p11）+ real-DB 只读核对 + live RPC(8545/8555) + 未认证 profile probe + checksums；只读，不改代码/DB/容器，不写 git，不创建 hermes-verify-*。NEXT DEVELOPMENT AUTHORIZATION=NONE（本卡为验收审计，无编码授权）。
- 本卡对 FIX-V292-DK01 后的全链重新独立判定，替代 REAUDIT2 的 NOT-clean-PASS；完成为权威 PASS（收官完成）或 FAIL（列缺口），禁止模糊。
- fail-closed：凡独立复现失败/工具回归即记缺口，不掩盖不注水；GAP-1 义务显式核载。

## 1. 分支 / HEAD / 提交链 / 工作区
- 分支 main；HEAD=6f85e1f（fix(tools): FIX-V292-DK01 ...）。git rev-parse HEAD 与 commit-record/environment 一致；HEAD 父=104f92c（FIX-V292-TOOLS-04）✅。链连续：6f85e1f→104f92c→75f752c→… 无断链。
- **FIX-V292-DK01 提交范围干净（产品面未回退）**：git show --name-only HEAD = 仅 `tools/e2e_dk_chain_test.py`（1 文件），**无任何 apps/cloud-api-go/internal/http/** 修改、无迁移、无协议、无其他 test。→ 验证点 3 提交维度通过。
- 工作区：大量既有未审阅变更（9623 行 dirty，基线 9622；G1 积压 TASK-002，REAUDIT2 已判定既有，非本卡引入）。本审计只读，唯一新增仓库内文件 = evidence/v29/v292-reaudit3/20260809-074509/（本报告 + 14 内容文件）。
- 迁移链：见 §4。

## 2. 证据文档清单（角色 + 置信度）
| 文档 | 角色 | 独立核对 |
|---|---|---|
| REAUDIT2/20260809-070410/audit-report.md | 07:0x FINAL 基线 (NOT clean PASS) | 全读；NEW-GAP-DK 定义逐条承接 |
| audit-FIX-V292-DK01/20260809-074219/audit-report.md | 亲卡复验 (PASS + GAP-1/2) | 全读；GAP-1 义务核载 |
| FIX-V292-DK01/20260809-073326/{final-report,七件套,stdout} | FIX 实现 | 全读；独立重跑逐项复现 |
| 生产 MySQL aegisdrive@3307（aegisdrive_app，部署容器 runtime creds） | 事实源 | 只读 SELECT |
| live QBFT 8555 / Clique 8545 | 事实源 | RPC 直读 |
| live cloud-api :8000（部署容器） | 事实源 | 未认证/部分头 profile probe |
| tools/e2e_{dk,no_vehicle,v2x,ota,p11}_*_test.py | 正式验收脚本 | 全部实跑 + stdout 落盘 |

## 3. 逐项独立复验（本卡现场执行，BASE/HEAD=6f85e1f）

### 3.1 NEW-GAP-DK 闭合（完成定义#6 / D8⑪）— 独立重跑 dk canonical e2e
- 命令（正式）：`python tools/e2e_dk_chain_test.py`（工作树 HEAD=6f85e1f 同步 SEC-01 PoP 模型后的脚本）。
- 结果：**PASS=14 FAIL=0 OBS=0 exit 0**（dk-canonical-e2e.txt）。独立复现 FIX 证据 14/0/0 与亲卡 audit PASS 完全一致。
- 断言真实性（源码级，非关闭/非新脚本替代）逐项确认：
  - #3 NORMAL via PoP `authorization_status=ACTIVE dk_grants=1 via_path=pop`（REAUDIT2 的 FAIL3 现为绿）；
  - #3a grant body `{"actions":["unlock","start"]...chain_confirmed:true}`；
  - #5 ACTIVE lease 不抑制 grant（via PoP `via_path=pop`，对应 FAIL5 面闭合）；
  - #6/#7 REVERSE-GOVERNANCE：lease FROZEN → grant 抑制（dk_grants=0 → next unlock DENY）；
  - #8 非 PoP（admin JWT 无签名）→ authorization_status=AUTH_REQUIRED dk_grants=0（SEC-01 边界）；
  - #9 部分 X-Aegis 头 → 强制 GatewaySignature 401（无降级）；#10 未认证创建 401；#11 GET /operations 404(正常)。
- **NEW-GAP-DK 已闭合**：dk 链 canonical 全绿，完成定义#6 / D8⑪ 对 DK 链开箱即绿。
- 脚本语法：`python -m py_compile tools/e2e_dk_chain_test.py` exit 0。

### 3.2 回归抽查（防整改波回退）— 五项 FAIL=0
| 脚本 | 独立重跑 | FIX 证据 | 判定 |
|---|---|---|---|
| python tools/e2e_dk_chain_test.py | PASS=14 FAIL=0 OBS=0 | 14/0/0 | ✅（§3.1）|
| python tools/e2e_no_vehicle_test.py（真实路径；body 写 e2e_no_vehicle_chain_test.py 为笔误→GAP-2 已纠错） | PASS=19 FAIL=0 | 19/0 | ✅ |
| python tools/e2e_v2x_chain_test.py（默认 8555 QBFT） | PASS=15 FAIL=0 OBS=1 | 15/0/OBS=1 | ✅ OBS=单一 CAM ACTIVE_WITH_MONITORING 良性（emitTrustEvent=false 正确行为）|
| AEGIS_BESU_RPC/OTA_GRANT_RPC=8555 python tools/e2e_ota_chain_test.py | PASS=16 FAIL=0 OBS=0 | 16/0 | ✅ check7 grant anchored on live Besu tx=0x2e560c57.. block=0x3d85(=15749) 非 null |
| AEGIS_P11_MYSQL_DSN=<prod> python tools/e2e_p11_auditbundle_test.py | PASS=35 FAIL=0 OBS=0 | 35/0 | ✅ 3 fresh op（NORMAL/ATTACK/FAILURE）经部署 worker 真锚路径→COMPLETED；REBUILD 全链同 operation_id |

### 3.3 产品认证面未回退（验证点 3）
- 提交维度（权威）：FIX-V292-DK01 commit 仅 tools 脚本，无 apps/cloud-api-go/internal/http/** 修改（git show --name-only，§1/§build-and-scope）。
- 已提交 PoP 基线保持：router.go 对 `/gateways/{id}/profile` 用 OptionalGatewaySignature、其后续用 GatewaySignature（HEAD 读取）；vehicle.go `profileAuthorized := verified.GatewayID != "" && verified.GatewayID == gatewayID` + `!profileAuthorized → AUTH_REQUIRED` + binding/key_identity_status 收进 `if profileAuthorized{}`（HEAD 读取，SEC-01/02 已提交）。
- live security probe（部署 cloud-api）：
  - unauth GET /gateways/P08-GW1/profile → status=200 authorization_status=AUTH_REQUIRED active_grants=0，**binding_status/key_identity_status 字段不存在**（SEC-01/02 剥离，不泄漏生命周期状态）；
  - 部分 X-Aegis 头 → **HTTP 401**（强制 GatewaySignature，无降级）。
- => SEC-01 / SEC-02 PoP 模型保持，与 dk e2e #8/#9 断言一致。产品面未回退。

### 3.4 生产真闭环保持（验证点 4）— real-DB + live RPC
- **settlement_record 真锚 0 假锚**：46 行；fake anchor（anchor_block=1234567/null/0）=0；坏 tx_hash（null 或长度≠66）=0；distinct chain_tx_hash=18；state/result 全部 SETTLED_TRUSTED(17)/SETTLED_UNTRUSTED(29)（fail-closed 语义）。future_finalized=46（settled_at 字段为 finalized_at，2029 前=全部在本窗口，属正常）。db-readback.txt。
- **先 ANCHORED 后 SETTLED**：`settlement_record` 中无前置 ANCHORED evidence_events 的行数 = **0**（即全部 settlement 行均有先序 evidence ANCHORED）。evidence_events ANCHORED=131；evidence_anchors ANCHORED=170 / PENDING=24；distinct 真锚 block=116。
- **QBFT 8555 receipt REAL**：live RPC net_version=20261209 peerCount=4 block≈15795；eth_getTransactionReceipt 全哈希采样 **6/6 REAL**（status=0x1，block==DB anchor_block，logs=1）：0x93333c34..=15753 / 0xcc9b6532..=15583 / 0xfc774e4d..=15405 / 0x08a6bb2f..=15349 / 0x0affc722..=14606 / 0x19a875ff..=15745。rpc-verification 记录于 db-readback-2.txt。
- **SUSPENDED capability epoch → 下一 Authorization DENY**：domain_capability_epochs OTA_INSTALL SUSPENDED = **29 条**（valid_until 未来 +1y 但 status=SUSPENDED → CapabilityAllowed 读 SUSPENDED 即 DENY）；state_transition_requirement SUSPEND_CAPABILITY/SATISFIED 6+ 行（含本场 p11 的 adverse op 3cf0dbdd/3bf49bf2 → SATISFIED）。db-readback-3-capability.txt。
- **transitionexec 生产驱动**：p11 3 fresh op（NORMAL=aa5194ae/ATTACK=3bf49bf2/FAILURE=3cf0dbdd）→ operations COMPLETED，settlement 分别为 SETTLED_TRUSTED / SETTLED_UNTRUSTED / SETTLED_UNTRUSTED（fail-closed），evidence_events ANCHORED（block=15753 tx=0x93333c34..），由部署 worker（evidence→anchor→settlement-feedback）驱动，非 go 测试直写。
- worker daemon（docker ps 本场）：settlement-feedback-worker Up 4h / anchor-worker Up 4h / evidence-worker Up 5h / v2x-worker Up 6h。

## 4. 逐链核对（完成定义六条 + D8 判据）— REAUDIT2 已证项 + 本轮 DK 闭合
| 完成定义 | 裁定 |
|---|---|
| #1 正式 HTTP/daemon/stream 生产入口 | YES |
| #2 非 test 真实调用链 | YES（deployed worker 真锚，非 go test）|
| #3 真实 MySQL/Besu（非 fake） | YES（REAL QBFT receipt 6/6 + real MySQL 8.4.9）|
| #4 operation_id 贯穿到终局 | YES（3 op COMPLETED + REBUILD 同 operation_id）|
| #5 Settlement 改变下一 Authorization | YES（29 SUSPENDED epoch → CapabilityAllowed DENY）|
| #6 独立 E2E evidence 可复现 | **YES（dk 14/0 全绿 + 回归五项 FAIL=0）** ← REAUDIT2 唯一条目现闭合 |

| D8 判据 | 裁定 |
|---|---|
| ①正式 ingress / ②生产调用链 / ③op 入口→AuditBundle | YES（p11 35/0 REBUILD）|
| ④真实 MySQL/4-validator Besu | YES（net_peerCount=4）|
| ⑤真实 Merkle evidence | YES（evidence 131 ANCHORED + batch/merkle ）|
| ⑥Anchor real receipt+block+finality | YES（6/6 REAL receipt）|
| ⑦Settlement 生产 DB 记录 | YES（46 行真锚，假锚=0）|
| ⑧TransitionCoordinator 生产调用 | YES（SUSPEND_CAPABILITY SATISFIED）|
| ⑨authoritative state 真变 | YES（29 SUSPENDED epoch 落库）|
| ⑩下一 Authorization 变化 | YES（CapabilityAllowed 读 SUSPENDED→DENY）|
| ⑪canonical E2E 生产入口独立复现 | **YES（dk 14/0 + 回归五项）** ← REAUDIT2 唯一条目现闭合 |
| ⑫AuditBundle 用 operation_id 重建 | YES |

## 5. 迁移链记录完整性
- 生产 DB schema_migrations：75 applied，min=1 max=79，**缺失仅 [60,61,62,63]**（60/61/62=RM2 worktree 预留槽本线未占；63 亦未占）。序列 1..59 ∪ 64..79。与 REAUDIT2/GOV1 迁移治理一致，无新增迁移号未登记。
- FIX-V292-DK01 及本轮不触 migrations/（tools/evidence only），迁移链未被占/未改。migration-chain.txt。

## 6. 缺口列表（GAP-N；每条：现象+影响+消除方式+严重度）
| # | 严重度 | 现象 | 影响 | 消除方式 |
|---|---|---|---|---|
| (REAUDIT2) NEW-GAP-DK | MAJOR(工具) | 08:0x dk e2e FAIL3/FAIL5 未同步 SEC-01 PoP | 完成定义#6/D8⑪ 对 DK 非绿 | **本轮闭合**：FIX-V292-DK01 同步脚本，独立重跑 14/0/0 ✅ |
| (亲卡) GAP-1 | MAJOR(证据分类/再现性) | 认证面 middleware/gateway_signature.go 工作树 +113 行（身份/绑定/信任 ACTIVE、revoked/expired、指纹一致性门禁）**从未提交**（git log=0347eb8 初始 upload）；deployed cloud-api 由工作树构建 | 干净 checkout 重建的容器其 GatewaySignature 门禁严格度与观察行为不同；证据再现性/完整性缺陷 | **如实标注（本轮义务）**：以下 §7 GAP-1 复载。非功能 FAIL 不翻转 dk PASS（见 §7）。消除：作为独立治理整改波提交 gateway_signature.go 等 6 文件并复跑 dk e2e；或干净 checkout 复现时声明门禁差异 |
| (亲卡) GAP-2 | MINOR(路径笔误) | 卡 body 回归命令 e2e_no_vehicle_chain_test.py 不存在 | 笔误 | 已按真实路径 e2e_no_vehicle_test.py 重跑并如实记录；本轮复跑 19/0 ✅ |
| (既有) GAP-7 | INFO | 工作树大量既有未审阅变更（G1 卫生 TASK-002，9623 dirty） | 仓库卫生 | 既有项，非本卡引入 |

- [INFO] 产品/安全面本身未回退：认证（PoP）路径 live probe grants=0/AUTH_REQUIRED/敏感字段剥离；dk #8/#9 断言与 live 行为一致。未发现新 BLOCKER/MAJOR 功能性缺口。

## 7. GAP-1 如实标注义务（supervisor 登记 + 亲卡显式要求，权威 PASS 时计入）
- **认证面含未提交工作树代码**：apps/cloud-api-go/internal/http/ 下 6 个文件（handlers/{evidence_extra,evidence_merkle,ota,ota_extra,system}.go + middleware/gateway_signature.go）相对 HEAD 有 +418/-61 未提交变更；其中 gateway_signature.go 生命周期/指纹门禁（身份/绑定/信任 ACTIVE、revoked/expired、指纹一致性）为 0347eb8 初始 upload 之后**从未提交**的工作树新增代码。
- **证据完整性声明**：本判观察到的生产闭环行为（dk 14/0、reg 五项、settlement 真锚、QBFT receipt REAL、SUSPENDED epoch）来自**部署容器（由含未提交 gateway_signature.go 的工作树构建）**。因此：
  1. **权威 PASS 是对当前工作树+部署栈的判定**；干净 checkout（仅 HEAD/已提交 GatewaySignature 基线）重建的容器，其 GatewaySignature 门禁不含未提交的生命周期/指纹强化层。
  2. **为何不构成功能 FAIL**：dk 测试断言在已提交 GatewaySignature 基线即可满足（已提交版已含必需头/算法/时间戳/随机数/密钥/ECDSA-low-S/部分头→401 门禁；enroll_test_gateway 注册的测试网关满足全部已提交门禁）。未提交的生命周期/指纹门禁对测试网关是**额外严格**且测试网关均满足，故不翻转任何 PASS→FAIL。同时 6 文件为本卡 base(104f92c) 时既有状态，非 FIX-V292-DK01 引入。
  3. **干净 checkout 复现路径（必须声明）**：git clone/clean-checkout 至 6f85e1f → docker compose up（cloud-api 从已提交源码构建）→ 运行 §3 全部正式命令。此路径下 dk 14/0、reg 五项、闭环各项仍应复现（已提交基线段），但 GatewaySignature 的强化生命周期/指纹门禁**不可复现**（属工作树产物）；如需完整复现当前行为，须先提交 gateway_signature.go 等 6 文件（独立治理波次）。

## 8. 结论（二元）
**PASS（权威 PASS，收官完成）** —— 判定依据：
1. **NEW-GAP-DK 闭合**：dk canonical e2e 独立重跑 **PASS=14 FAIL=0 OBS=0**，与 FIX 证据及亲卡 audit 完全一致；#3/#3a/#5 PoP 读绿（REAUDIT2 FAIL3/FAIL5 面），#7/#8/#9 FAILCLOSED/SEC-01 边界绿。完成定义#6 / D8⑪ 对 DK 链开箱即绿。
2. **回归抽查全绿（防整改波回退）**：no_vehicle 19/0、v2x(默认8555) 15/0/OBS=1（良性观察）、ota(8555) 16/0 check7 block 非 null、p11 35/0 走部署 worker 真锚；FAIL=0 全数。
3. **产品认证面未回退**：FIX commit 仅 tools 脚本（git show 证实）；SEC-01/02 PoP 模型已提交（router/vehicle.go HEAD 读核）；live probe 未认证剥离授权材料 + 非 PoP 401。
4. **生产真闭环保持**：settlement_record 46 行全真锚（0 假锚、0 坏 tx）、先 ANCHORED 后 SETTLED（0 例外）、QBFT 8555 receipt 6/6 REAL、SUSPENDED capability epoch 29 条 → 下一 Authorization DENY、transitionexec 生产驱动。完成定义#1-#6 达标；D8 ①②③④⑤⑥⑦⑧⑨⑩⑪⑫ 全绿。
5. 与 REAUDIT2 NOT-clean-PASS 相比：**唯一遗留缺口 NEW-GAP-DK 已消除**，无新增功能缺口。GAP-1（evidence 分类/再现性）为记录限制（如实标注于 §7），不构成功能 FAIL；GAP-2 已纠错。
6. fail-closed 未触发：无任何独立复现失败/工具回归。

**下一步（建议 supervisor）**：宣告 V2.9.2 收官（权威 PASS）。可选后置（非阻断）：将 middleware/gateway_signature.go 等 6 个认证面工作树代码作为独立治理波次提交（闭合 GAP-1 完整复现路径），并申报 G1 卫生清账（TASK-002）。

## 9. 审计不变性声明
- 全程只读核对 + 正式命令独立重跑（git read-only / pymysql 只读 SELECT / live RPC / live profile probe / 仓库 e2e 脚本按脚本设计语义写测试链数据）。未修改任何源码/迁移/配置/测试/合约/DB 对象；未执行任何 git 写操作（无 add/commit/checkout/reset/stash）。
- 唯一新建仓库内文件 = evidence/v29/v292-reaudit3/20260809-074509/（本报告 + 14 内容文件）。工作树 dirty 由 9622→9623（+1 行 = 本证据目录 untracked 项），证明无其他树改动。临时 DB/RPC 探针脚本写入 %TEMP% 后已删除，未落盘仓库。
- 未启动/停止任何容器（生产栈为 REAUDIT2 遗留已运行；docker ps 前后一致）；所有 e2e 运行于既有运行中生产栈。
- 未创建 hermes-verify-* 及任何常驻临时脚本。
- checksums.sha256 自校验 14/14 MATCH；FIX-V292-DK01 七件套独立重放已由亲卡 audit §3 全读核对。
- 本报告 DB 值/链上值/脚本输出均来自本卡现场直接读取，可由独立审计员按 commands.txt 复现（GAP-1 的干净 checkout 复现差异已显式声明）。

— auditor, REAUDIT3-V292, 2026-08-09
