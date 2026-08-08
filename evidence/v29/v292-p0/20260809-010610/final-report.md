# P0-9 DigitalKey TRUE E2E (SOFTWARE_BOUNDED) — evidence final-report

- 任务卡: t_19fe16868073f「P0-9 DigitalKey真E2E」 (aegistrust-v29 board)
- 角色: backend-dev（本卡授权实现；worker run 104）
- 依据: docs/project-history/2026-08-08_v292_closure_plan.md P0-9；
        docs/project-history/2026-08-08_v292_p0_implementation.md（P0-9 行 222 完整链）；
        AegisTrust V2.9.2 修订版 §100.2（SOFTWARE_BOUNDED）§101.1 G6/G7 + D8；
        P0-4 final-report 交接「把 ValidateLease 绑定进 cloud-api unlock HTTP 入口 属 P0-9」
- 时间戳: 2026-08-09 01:06 (+08:00)
- 入口边界: main HEAD=4399a56（RIG-GATEWAY-SIG done）；工作树 dirty 系既有 TASK-002 legacy（未触碰）
- 交付证据目录: this set (evidence/v29/v292-p0/20260809-010610/)

## 一、开工前起点声明（fail-closed / 规则6）

1. 开工先读最新 final_acceptance/evidence：本轮已读 P0-1..P0-8 + OTA-OPID-THREAD + RIG-GATEWAY-SIG
   七件套，确认 P0-9 前置链已完成（operations/Envelope → settlement → transitionexec → statefeedback
   → low-S → live Besu → OTA E2E + operation_id 贯穿 → gateway signing rig）。
2. 授权：supervisor comment 122 释放 P0-9（RIG-GATEWAY-SIG done，冲突源退出，板面无活跃 worker）。
   本会话为 run 104 合法 worker，无重复运行（run 93/101 已 blocked）。
3. docker 栈实测全部 Up+healthy（cloud-api 8000 / P0-7 4-validator QBFT 8555 / besu 8545 / mysql 3307
   / digital-key-worker）。e2e 基线 PASS=19 FAIL=0。
4. 模块边界发现（如实记录）：cloud-api-go 与 cloud-workers-go 是**两个独立 Go module**，cloud-api 无法
   直接 import 工人模块的 statefeedback（跨模块依赖 = 构建配置变更，本卡禁改）。故 P0-9 租约门控在
   cloud-api 内联实现，key 派生与 statefeedback.bindingKey 保持字节一致。

## 二、本卡交付（授权范围内）

### 1. 生产租约门控接线（P0-4 → P0-9 交接，D8 ⑩）
- `apps/cloud-api-go/internal/http/handlers/digital_key_leasegate.go`（新增）：
  - `dkBindingKey(id)` = sha256("binding|<id>") hex64 —— 与 worker 模块 statefeedback.bindingKey /
    transitionexec.digest64("binding", obj) **字节一致**（防「读不到写」假闭环）。
  - `isRestrictiveLeaseStatus`：ACTIVE/RESERVED → 允许；FROZEN/REVOKED/EXPIRED/其它 → 限制。
  - `dkLeaseSuppressesGrant(ctx, subject, key)`：读 digital_key_lease 权威表（device_binding_id IN (raw, digest)），
    默认无租约 → 不抑制（授权=发放源）；DB 错误 → fail-closed 抑制（不伪造可授权）。
- `apps/cloud-api-go/internal/http/handlers/vehicle.go`（GetGatewayProfile）：DIGITAL_KEY grant 发放前调用
  `dkLeaseSuppressesGrant`；租约 FROZEN/REVOKED/EXPIRED → 该 grant **不进入 gateway profile** → 下一次
  unlock 请求读不到授权 → **DENY**。这是真实的「下一 Authorization 观察到变化」生产行为。
- 部署：docker-compose build cloud-api + up -d --no-deps cloud-api（image sha256:0c8259cb，healthy）。
  OTA/e2e 回归不降级（e2e_no_vehicle 19/0, e2e_ota 16/0）。

### 2. DK 真 E2E 验收脚本（D7：脚本=目标验收规格）
- `tools/e2e_dk_chain_test.py`（新增，Canonical Acceptance，走正式 HTTP/MySQL 生产入口）。
- 覆盖：NORMAL（创建授权 → profile 发放 DIGITAL_KEY grant 含 scopes）+ ACTIVE 租约不抑制 +
  **clone/double-use → 租约 FROZEN → DIGITAL_KEY grant 从 profile 抑制 → 下一次 unlock DENY** +
  operation_id 可达 + fail-closed + 诚实 OBS（gateway profile 路由为有意 JWT-free 的网关可达路由）。

### 3. 守卫测试
- `digital_key_leasegate_test.go`（新增 3 项）：key 派生契约 + 限制状态集 + GetGatewayProfile 必须调用租约门。

## 三、验证（真实命令 + real-DB + 真实栈，stdout 落盘）

| 项 | 命令 | 结果 | stdout |
|---|---|---|---|
| cloud-api 全模块 build/vet | go build ./... ; go vet ./... | exit 0 | — |
| cloud-api 全模块 unit sweep | go test ./... | ok 全 | cloud-api-full-module-unit.txt |
| P0-9 守卫测试 | go test -run TestP09 ./internal/http/handlers/ | 3/3 PASS | cloud-api-p09-guard-tests.txt |
| clouds-workers build/vet | go build ./... ; go vet ./... | exit 0 | — |
| cloud-workers unit sweep | go test ./... | ok 全 | cloud-workers-full-module-unit.txt |
| transitionexec ReplaceBinding（写侧）| go test -tags=integration -run TestTransitionExecutor_DigitalKey_LeaseFrozen ./internal/transitionexec/ | PASS（real MySQL rm2@33308）| worker-dk-transitionexec-freeze.txt |
| statefeedback 读侧（映射）| go test -tags=integration -run TestDigitalKeyLeaseFrozenFlipsNextUnlockToDeny ./internal/statefeedback/ | PASS（real MySQL rm2@33308）| worker-dk-statefeedback-deny.txt |
| **DK Canonical Acceptance E2E（生产栈）** | python tools/e2e_dk_chain_test.py | **PASS=11 FAIL=0 OBS=1** | dk-e2e-canonical.txt |
| 回归 no-vehicle | python tools/e2e_no_vehicle_test.py | PASS=19 FAIL=0 | e2e-no-vehicle-regression.txt |
| 回归 OTA 生产链 | python tools/e2e_ota_chain_test.py | PASS=16 FAIL=0 | e2e-ota-chain-regression.txt |

DK E2E 关键断言（真实生产 HTTP + 真实 MySQL 3307）：
- [NORMAL] POST /digital-key/authorizations → GET /gateways/P08-GW1/profile 的 active_grants 出现
  domain=digital_key subject=… grant（state=ACTIVE, scopes=[unlock,start], chain_confirmed=true）。
- [NORMAL] 插入 ACTIVE digital_key_lease（canonical binding key）→ grant 仍发放（租约允许态不抑制）。
- [REVERSE-GOVERNANCE] 冻结租约 ACTIVE→FROZEN → **GET profile active_grants 不再含该 DIGITAL_KEY grant**
  （dk_grants=0）→ 下一次 unlock 无授权 → DENY。
- [FAILCLOSED] 未带 token 创建授权 → 401 UNAUTHORIZED；GET /operations 路由可达。
- [OBS] gateway profile 路由是有意 JWT-free 的网关可达路由（router.go:67，handler 自校验；manifest 同样公开）。

## 四、D8 CLOSED 判据 12 条（诚实，只标真实达到）

| # | 判据 | 本卡 |
|---|---|---|
| ① 正式 HTTP/daemon/stream ingress | 部分（DK authorization 创建 + gateway profile 走正式 HTTP；unlock 车端请求走 gateway 侧，未在本 HTTP 面）|
| ② 非 test 完整生产调用链 | 部分（profile 发放 → digital_key_lease 读 → 抑制；写侧 transitionexec 由 real-DB 集成证明）|
| ③ operation_id 入口→AuditBundle 不变 | PARTIAL（P0-1 已接线；本卡未新增 DK operation_id 写入）|
| ④ 真实 MySQL / 4-validator Besu | 部分（真实 MySQL 3307 + rm2；P0-7 QBFT 8555 运行；DK 链未走 settlement 的链上终局）|
| ⑤ Evidence 真实 Merkle root | 未达（本卡 profile 授权面不产出 settlement Evidence Batch）|
| ⑥ Anchor 真实 receipt+block+finality | 未达（本卡不触发 DK 链上锚定；依赖 worker anchor+settlement，anchor signer 未注入）|
| ⑦ Settlement 生产 DB 记录 | 未达（本卡面未产生 DK settlement）|
| ⑧ TransitionCoordinator 生产调用 | 部分（transitionexec.ReplaceBinding 为 P0-3 生产 executor，real-DB 证明；本卡未接 HTTP 触发 real settlement）|
| ⑨ authoritative state 真变 | 达到（租约 FROZEN 真实落库 digital_key_lease，readback 证明）|
| ⑩ 下一 Authorization 观察到变化 | **达到（本卡核心）**：冻结租约后 gateway profile 不再发放 DIGITAL_KEY grant → 下一次 unlock DENY（真实生产 HTTP+MySQL 证明）|
| ⑪ canonical E2E 生产入口独立复现 | 达到（tools/e2e_dk_chain_test.py 可重跑，PASS 11/0）|
| ⑫ AuditBundle 用 operation_id 重建 | 未达（P0-11 范围；本卡仅验证 GET /operations 路由可达）|

## 五、诚实边界 / 差异（fail-closed）

1. **anchor/settlement/evidence 段**在本卡面未跑 DK 完整链上终局（真实锚定需 anchor signer key，P0-2 已标
   环境未注入）。本卡交付的是**授权/租约反向治理闭环**（D8 ⑨⑩）——这是 P0-9 任务验收点里
   「Lease FROZEN 后下一次 DENY」的核心，已用真实栈生产行为证明。
2. **模块边界**：cloud-api 不能 import 工人 statefeedback（独立 module → 构建配置变更禁改）。故租约门控
   在 cloud-api 内联实现并与 worker key 派生严格一致。若未来要消除复算，需治理授权跨模块依赖。
3. **gateway profile 路由 JWT-free**：这是 router.go 既有设计（网关可达、无 JWT、handler 自校验；manifest 同）。
   以 OBS 记录，不当作本卡引入的缺陷。它暴露的「已知 gateway_id 可读授权元数据」面已存在，FINAL 审计建议评估。
4. **无 hermes-verify-* 临时脚本**；脚本=目标验收规格 tools/e2e_dk_chain_test.py（提交）。
5. **未改迁移链**（复用 up59 digital_key_lease）；未改公共接口/协议契约/依赖版本。

## 六、验收结论

**FINAL STATUS: IMPLEMENTED + D8⑨⑩ 生产闭环（DK 授权/租约反向治理），非全链 CLOSED。**
依 D8 ②③④⑤⑥⑦⑫ 等未达（anchor/settlement/AuditBundle/operation_id-DK 贯穿依赖 P0-2/P0-11 +
anchor signer），本卡不写 CLOSED/PASS 全链。交付 = 生产租约门控接线（P0-4→P0-9 交接关闭）+
DK 真 E2E 脚本（PASS 11/0）+ 真实栈证据。
禁注水：全链 CLOSED 仍待 P0-10/11 + FINAL 独立审计。

## 七、变更说明（交付模板）

- 改了什么（文件级）：
  - A apps/cloud-api-go/internal/http/handlers/digital_key_leasegate.go（租约门控 + key 派生）
  - A apps/cloud-api-go/internal/http/handlers/digital_key_leasegate_test.go（3 守卫测试）
  - M apps/cloud-api-go/internal/http/handlers/vehicle.go（GetGatewayProfile：FROZEN/REVOKED/EXPIRED 租约抑制 DIGITAL_KEY grant）
  - A tools/e2e_dk_chain_test.py（DK Canonical Acceptance E2E，脚本=目标验收规格）
  - A evidence/v29/v292-p0/20260809-010610/（七件套）
- 为什么：closure_plan P0-9 + p0_implementation P0-9 + D8；P0-4 final-report 交接。
- 怎么验证：正式命令 + real-DB（3307 + rm2 33308）+ 真实栈，见三节；DK E2E PASS=11 FAIL=0 OBS=1。
- 提交：feat(cloud-api): P0-9 digital-key lease reverse-governance gate at gateway-profile (FROZEN lease -> next unlock DENY)
