# AegisTrust V2.9.2 P0-8 — OTA 生产链 Canonical Acceptance E2E 实施报告

> 日期 2026-08-08 23:29+0800 | 任务 t_19fe16868073e | 角色 backend-dev | 分支 main (HEAD 0a7a461) | 模式 授权范围内 E2E 验收 + fail-closed

## 0. 起点声明（规则6）
- 起点文档：docs/project-history/2026-08-08_v292_closure_plan.md P0-8；
  docs/project-history/2026-08-08_v292_p0_implementation.md P0-8（D7 Canonical Acceptance E2E + D8 CLOSED 12 判据）；
  任务卡 t_19fe16868073e body 含开发授权。
- 栈核对（实测）：cloud-api 8000 / besu 8545(chain_id 20261209) / mysql 3307 / redis 6379 / minio 9000 /
  ota+evidence+anchor+ingest+digital-key+v2x+telemetry workers 全部 Up。
- e2e 基线：tools/e2e_no_vehicle_test.py PASS=19 FAIL=0（本卡未降级，stdout/e2e-baseline-regression.txt）。

## 1. 交付物
新增 `tools/e2e_ota_chain_test.py` —— P0-8 OTA 生产链 Canonical Acceptance E2E（无车端）。
按 D7：只走正式 HTTP/Redis/MySQL/Besu 生产入口，不绕 wiring 直调 internal library。
脚本=目标验收规格。驱动真实链路 release→publish→campaign→start(自动 grant)→
access-grant(真实链锚定)→manifest→install tasks→chunk→fail-closed 攻击路径。

## 2. NORMAL 路径（生产 HTTP，全部真实）
| 步 | 结果 | stdout |
|---|---|---|
| upload release | PASS (200 OK) | ota-e2e-canonical.txt |
| publish release | PASS (200) | 同 |
| create campaign (安装任务) | PASS (CAMP-…, tasks_created=1) | 同 |
| start campaign (自动 grant) | PASS (grant_created_count=1, STARTED) | 同 |
| access-grant 授权 | PASS (grant granted) | 同 |
| **access-grant 真实链锚定** | **PASS** — on_chain_status=anchored, tx=0x8d9b1966…, **live Besu block=0x192f** | 同 |
| get release | PASS (PUBLISHED) | 同 |
| manifest (public, 真实 merkle_root) | PASS | 同 |
| install tasks 存在 | PASS (pending=1) | 同 |

## 3. 攻击/失败路径 fail-closed（生产入口，全部真实）
| 检查 | 结果 |
|---|---|
| unauth publish | PASS 401 UNAUTHORIZED |
| unauth key-grant（无设备签名） | PASS 401 GATEWAY_SIGNATURE_MISSING（fail-closed 拒绝） |
| unknown-vehicle access-grant | PASS 404 NOT_FOUND |
| GET /operations 路由可达 | PASS 404（状态机路由存在） |

## 4. 阻塞缺陷（真实记录，chunk 步失败 → 本卡不写 CLOSED）
**[FAIL] release chunks list → HTTP 500：Error 1054 Unknown column 'size'**
- 位置：apps/cloud-api-go/internal/http/handlers/ota_extra.go `ListReleaseChunks`
  `SELECT chunk_index, chunk_hash, size FROM firmware_chunks`
- 实际 schema：firmware_chunks.chunk_size（列名是 chunk_size，不是 size）=> 查询失败。
- 修复建议（需 supervisor 授权并入 ALLOWED）：`size` → `chunk_size`。
- 影响：OTA 链的 chunk 读取步被 500 阻断，后续 key-grant/decrypt/install 无法从
  标准 chunk 读取推进。这是真实生产缺陷，按"修真实缺陷优先于过测试"在此如实登记，
  未在未授权路径上改造生产代码（遵循 boundary-contract 越界判定，与 FIX-P0-1d 先例一致）。

## 5. D8 CLOSED 判据诚实核对（12 条）
| # | 判据 | 本卡 |
|---|---|---|
| ① 正式 HTTP ingress | 部分（upload/publish/campaign/start/grant/manifest/tasks 走 HTTP；chunk 步 500；车端 accept/decrypt/install 走 gateway 侧未在此 HTTP 面） |
| ② 非 test 全真调用链 | 部分（release→grant→锚定→manifest 真实；decrypt→install→evidence→settlement→transition 未达） |
| ③ 真实 MySQL/Besu | 部分（真实 MySQL 3307 + 真实 QBFT Besu 锚定 YES；车端/结算段未达） |
| ④ operation_id 入口到 AuditBundle | 未达（本卡 OTA 链未生成/贯穿 operation_id 到 settlement/AuditBundle；GET /operations 路由可达但不含本链操作） |
| ⑤ Evidence 真 Merkle root | 未达（manifest merkle 是 release 完整性，非 settlement Evidence Batch） |
| ⑥ Anchor 真 receipt+block+finality | 部分（access-grant 真实链锚定 tx+block=0x192f YES；settlement anchor 未达） |
| ⑦ Settlement 生产 DB 记录 | 未达 |
| ⑧ TransitionCoordinator 生产调用 | 未达 |
| ⑨ authoritative state 真变 | 部分（grant DB 行已写；capability transition 未达） |
| ⑩ 下一 Authorization 观察到变化 | 未达 |
| ⑪ canonical E2E 生产入口独立复现 | 部分（本脚本可复现到 chunk 前；chunk 步被缺陷阻断） |
| ⑫ AuditBundle operation_id 重建 | 未达 |

## 6. 诚实边界 / 后续依赖（需 supervisor 决策）
1. **PROD-DEFECT ListReleaseChunks `size`**：chunk 步 500 阻断，是 OTA 链首个硬缺口。
   修复 = 1 行（`size`→`chunk_size`），需授权 apps/cloud-api-go ALLOWED。
2. **车端 accept/decrypt/install/receipt**：走 gateway 签名 + cloud-worker CheckGatewayAccept(O13)。
   P0-5 已交付 O13 生产接线于 ota-worker；cloud-api KeyGrant HTTP 接 O13 的跨模块依赖
   P0-5 明确属 P0-8 范围，但需网关真实身份/签名 rig（gateway_identities + ES256 low-S），
   以及把 chunk 缺陷修复后链才可推进到 key-grant/decrypt/install。
3. **settlement/transition/AuditBundle**：需 evidence→anchor→settlement 段接线 + operation_id
   在整个 OTA 链贯穿（P0-1/P0-2/P0-11 依赖），本卡 OTA HTTP 面未显示已接线。
4. 全链 CLOSED 待：chunk 缺陷授权修复 + 车端签名 rig + operation_id 贯穿 + settlement/transition
   接线 + FINAL 独立审计，与既有 D8 判据一致。

## 7. 变更说明
- 改了什么：tools/e2e_ota_chain_test.py（新，Canonical Acceptance OTA E2E，只读/驱动生产链，
  fail-closed 攻击路径，真实链锚定核对）+ evidence/v29/v292-p0/20260808-232940/（七件套）。
- 为什么：closure_plan P0-8 + p0_implementation P0-8；脚本=目标验收规格；不写未授权生产代码。
- 未做任何生产代码写操作、未改迁移、未改既有 e2e 回归、无 hermes-verify-*。
- 怎么验证：stdout/ota-e2e-canonical.txt（PASS=15 FAIL=1 OBS=1）+ stdout/e2e-baseline-regression.txt（PASS=19 FAIL=0）。

## 8. FINAL STATUS
**PARTIAL / IMPLEMENTED_NOT_WIRED**（fail-closed 如实；chunk 步被生产缺陷阻断，
车端/结算/AuditBundle 段未在 OTA HTTP 面接线齐全；任一 D8 判据缺达即禁写 CLOSED）。
