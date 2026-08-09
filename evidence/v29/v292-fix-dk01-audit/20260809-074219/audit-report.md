# AegisDrive ISE-R FIX-V292-DK01 安全审计报告（独立复验）
> 日期：2026-08-09 | 任务卡：t_567e40d9 (audit-FIX-V292-DK01) | 角色：auditor | 分支：main | 模式：只读 + 卡内授权的正式测试重跑

## 0. 核对起点声明
- 开工先读：FIX 卡证据 evidence/v29/v292-fix-dk01/20260809-073326/（final-report + 七件套）；范围来源
  evidence/v29/v292-reaudit2/20260809-070410/audit-report.md（NEW-GAP-DK 定义，MAJOR(tooling)：dk_chain FAIL3/FAIL5
  = admin JWT 无 X-Aegis 签名读 profile → AUTH_REQUIRED/dk_grants=0）+ FIX-V292-SEC-01 final-report（PoP 模型）。
- 授权状态：NEXT DEVELOPMENT AUTHORIZATION=NONE（本卡为 audit 只读卡，无编码授权）。测试重跑由卡 body 明确授权
  （复验点 2/3 列出正式命令），故执行正式命令独立重跑，未创建任何 hermes-verify-* 或临时脚本（DB 只读核对脚本写入
  $env:TEMP 后即删，未落盘到仓库）。
- 核对基准 HEAD：6f85e1fdc376888d7f1f5188b82f03f90929ca33（fix(tools): FIX-V292-DK01 ...），父提交 104f92c（FIX-V292-TOOLS-04）。

## 1. 分支/HEAD/提交链/工作区
- 分支：main；HEAD=6f85e1f，提交信息与 commit-record/environment.json 记载一致。HEAD 父=104f92c（env 声明 base）✓。
- git show --name-only HEAD = 仅 tools/e2e_dk_chain_test.py；git show --stat = 177+/28-（与 commit-record 一致）✓。
- 提交链连续：6f85e1f → 104f92c → 75f752c → ... 无断链。提交范围干净，未夹带 app 代码/迁移/证据。
- 工作区：存在大量未提交变更（~9471 文件，G1 积压，TASK-002，已知既有条件）。与 REAUDIT2 §1 判定一致。

## 2. 证据文档清单（FIX 七件套 + 独立核对）
| 件 | 路径 | 核对结果 |
|---|---|---|
| final-report.md | v292-fix-dk01/<ts>/final-report.md | 内容与独立重跑一致 |
| manifest.txt | 同目录 | 14 内容文件清单 |
| checksums.sha256 | 同目录 | 全部 14 文件独立重算一致 |
| source.json | 同目录 | 声明 dk 测试 sha256=281EB6...；工作树实算=281EB6... ✓ |
| environment.json | 同目录 | base=104f92c / commit=6f85e1f ✓ |
| commands.txt | 同目录 | 记录真实命令，含 e2e_no_vehicle_test.py 路径纠错 |
| stdout/* 5 个 | 同目录 | 与独立重跑逐项一致 |
| artifacts/* 5 个 | 同目录 | changed-paths/commit-record/db-readback/diff patch/product-auth-diff |
独立证据：evidence/v29/v292-reaudit2/20260809-070410/audit-report.md（NEW-GAP-DK 定义）。

## 3. 逐项核对（复验点）
### 复验点 1 — Seven-piece checksums 独立重算
Get-FileHash 对 manifest 所列 14 个文件逐行重算，全部与 checksums.sha256 中记录一致（source/commit-record/commands/
environment/final-report/dk-canonical/reg-*/artifacts-* 共 14 项）。未篡改、未注水。

### 复验点 2 — dk canonical e2e 独立重跑
命令（正式，无临时脚本）：
  cd C:\Users\29170\Desktop\AegisDrive; python tools\e2e_dk_chain_test.py
结果：**PASS=14 FAIL=0 OBS=0 exit 0**（复现 FIX 证据 dk-canonical.txt: PASS=14 FAIL=0 OBS=0）
断言真实性逐行核对（非关闭/非新脚本替代）：
- #3 NORMAL 走 PoP（_signed_profile_req + X-Aegis 签名）断言 active DK grant；#3a 断言 scopes==["unlock","start"]；
- #5 ACTIVE lease 不抑制 grant（via PoP）；
- #7 FROZEN → dk_grants=0，suppressed=True（REVERSE-GOVERNANCE DENY）；
- #8 非 PoP（admin JWT 无签名）→ authorization_status=AUTH_REQUIRED + 0 grants（SEC-01 边界）；
- #9 部分 X-Aegis 头 → 强制 GatewaySignature 401；
- #10 未认证创建 DK authorization 401；#11 GET /operations 可达（404 正常）。
以上为源码级真断言，PASS 次数=14 与 FAIL=0 与证据一致。

### 复验点 3 — 回归四项独立重跑（FAIL=0 全绿）
| 命令 | 独立重跑 | FIX 证据 | 判定 |
|---|---|---|---|
| python tools/e2e_no_vehicle_test.py（真实路径；卡 body 写 e2e_no_vehicle_chain_test.py 为笔误） | PASS=19 FAIL=0 | 19/0 | ✓ |
| python tools/e2e_v2x_chain_test.py（默认 8555） | PASS=15 FAIL=0 OBS=1 | 15/0 OBS=1 | ✓ OBS=单一CAM 良性（证据已注明 emitTrustEvent=false 正确） |
| AEGIS_BESU_RPC/OTA_GRANT_RPC=8555 python tools/e2e_ota_chain_test.py | PASS=16 FAIL=0 OBS=0 | 16/0 | ✓ |
| AEGIS_P11_MYSQL_DSN=<prod> python tools/e2e_p11_auditbundle_test.py | PASS=35 FAIL=0 OBS=0 | 35/0 | ✓ |
路径纠错：任务 body 的 e2e_no_vehicle_chain_test.py 不存在，真实文件 e2e_no_vehicle_test.py；按真实路径重跑并如实记录。

### 复验点 4 — 产品认证面未回退
- 提交维度（权威）：git show --name-only HEAD = 仅 tools/e2e_dk_chain_test.py，**无任何 apps/cloud-api-go/internal/http/** 修改** ✓。
- SEC-01/02 PoP 认证面提交基线：GetGatewayProfile profileAuthorized/AUTH_REQUIRED/active_grants 逻辑在 HEAD 的
  handlers/vehicle.go（SEC-01 672717b 已提交）；OptionalGatewaySignature 中间件已提交；/gateways/{id}/profile 走
  OptionalGatewaySignature（router.go 已提交）。
- 工作树差异：git diff --name-only HEAD -- apps/cloud-api-go/internal/http/ 列出 6 个未提交文件（+418/-61）：
  handlers/evidence_extra.go, evidence_merkle.go, ota.go, ota_extra.go, system.go, middleware/gateway_signature.go。
  这些均为**既有未提交**（FIX 提交仅动 tools/，故 base 104f92c 时已存在；git log 显示 gateway_signature.go 仅在初始
  upload 0347eb8 提交过 → 其生命周期/指纹门禁为**从未提交**的工作树代码）。已核对不属于本卡引入。

### 复验点 5 — REVERSE-GOVERNANCE / FAILCLOSED / OBS
- #6 freeze→FROZEN，#7 FROZEN→grant 抑制（next unlock DENY）：独立重跑 PASS ✓
- #8 AUTH_REQUIRED + 0 grants、#9 部分头 401、#10/11 admin 保护：独立重跑 PASS ✓
- OBS=1 [PROFILE_ROUTE_AUTH_MODEL] 保持观察记录：v2x OBS=1 为良性 CAM，非 OBS 记录项；FIX 报告无新增 OBS。
- DB 只读核对（独立）：gateway_identities P08-GW1 = ACTIVE/ACTIVE/VERIFIED/ACTIVE + ECDSA_P256 + key len 104；
  gateways P08-GW1 = VERIFIED/ACTIVE/ONLINE/P08-V1；residual P09DK leases = 0（闭环可复现，与 db-readback 一致）✓

## 4. 迁移链记录完整性
- 本卡 FIX 证明无数据库迁移：environment.json database_migration=none；提交仅工具脚本；未改 migrations/、未改 DB schema、
  未改协议契约。迁移链 1..59∪63..67 不受影响（本卡未引入新迁移）。与 REAUDIT2/GOV1 迁移治理一致。

## 5. 缺口列表（GAP-N）
- **GAP-1 [MAJOR · 证据分类不实]**：FIX final-report §6 声称 6 个未提交文件"均非...SEC-01/02 认证边界"。该声称对
  middleware/gateway_signature.go 不成立 —— 该文件恰是 SEC-01 OptionalGatewaySignature 委托执行的强制 PoP 验证中间件
  （router 对 /gateways/{id}/profile 用 OptionalGatewaySignature；有任一签名头即走 GatewaySignature），dk e2e 的 PoP 读
  （#3/#3a/#5/#7/#9）即穿越它。且该文件工作树 +125 行（身份/绑定/信任 ACTIVE、revoked/expired、指纹一致性门禁）**从未
  提交**（git log=初始 upload 0347eb8 之后无提交）。因此：①分类声明失实；②deployed cloud-api 容器（观察到的 PASS 行为）
  由**工作树**构建 → 审计观察到的认证面含未审阅未提交的产物认证代码。
  - 影响：非功能性；不影响 dk e2e PASS 结论（见下）。但是证据完整性/再现性缺陷 —— 干净 checkout 重建的容器其
    GatewaySignature 门禁严格度与观察行为不同。
  - 为何不阻断 PASS：dk 测试断言在**已提交** GatewaySignature 基线即可满足（提交版已含 必需头/算法/时间戳/随机数/密钥/
    ECDSA-low-S/部分头→401 门禁；enroll_test_gateway 注册的测试网关满足全部提交版门禁）。未提交的生命周期/指纹门禁对测试
    网关是**额外严格**且测试网关均满足，故不翻转任何 PASS→FAIL。同时 6 文件为本卡 base(104f92c) 时的既有状态，非本卡引入。
  - 消除方式：将 gateway_signature.go（及 6 文件中需入账者）作为独立治理整改波提交并复跑 dk e2e；或至少在后续权威 PASS
    （REAUDIT3）的 evidence 中如实标注"认证面含未提交工作树代码"并明确干净 checkout 复现路径。
- **GAP-2 [MINOR · 卡 body 路径笔误]**：任务 body 复验回归命令写 e2e_no_vehicle_chain_test.py，真实文件为
  e2e_no_vehicle_test.py。已按真实路径重跑并如实记录（FIX commands.txt 亦已纠错）。不阻断。

## 6. 结论（二元）
**PASS**（独立复现全部绿：dk 14/0、回归四项全绿 FAIL=0、提交范围干净、SEC-01 PoP 断言真实、DB 状态与证据一致）。
显式声明：**下游 REAUDIT3-V292（t_5d2ee1cc）可解锁**，其在权威 PASS 复判时应计入 GAP-1 的如实标注要求。
注：GAP-1 为 MAJOR（证据分类/再现性），随卡记录，但不构成功能 FAIL，故二元结论为 PASS（带记录限制）。

## 7. 审计不变性声明
- 本审计未修改任何源代码、未执行 git 写操作（无 commit/checkout/reset/stash/add）、未启动/停止任何容器（全部测试运行于
  既有运行中的生产栈 aegisdrive-cloud-api:8000 / mysql 3307 / Besu QBFT 8555 / Clique 8545，docker ps 前后一致）。
- 唯一新建仓库内文件：evidence/v29/v292-fix-dk01-audit/20260809-074219/audit-report.md（本报告，属审计证据交付）。
  DB 只读核对脚本写入 $env:TEMP 后已删除，未落盘仓库，未污染工作树。工作树 G1 积压（~9471）为本审计不触碰的既有状态。
- 独立重跑测试无副作用残留：dk 测试自清理 lease，DB 核对显示 residual P09DK=0。