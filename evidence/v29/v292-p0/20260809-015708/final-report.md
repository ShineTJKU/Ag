# P0-11 AuditBundle 重建 — evidence final-report

- 任务卡: t_19fe168680741「P0-11 AuditBundle重建」 (aegistrust-v29 board)，assignee=chain-dev
- 角色: chain-dev（本卡授权实现）
- 依据: docs/project-history/2026-08-08_v292_closure_plan.md P0-11；
        docs/project-history/2026-08-08_v292_p0_implementation.md（P0-11 完整责任链设计）；
        AegisTrust V2.9.2 修订版 §97（GovernedOperationEnvelope）+ §86.3（AuditReconstructionBundle）+ D1/D7/D8
- 时间戳: 2026-08-09 01:57 (+08:00)
- 入口边界: main HEAD=d8f3453（P0-10 done）；工作树 dirty 系既有 TASK-002 legacy / P0-9 结果（未触碰 legacy）；
          本卡仅动授权文件（见 changed-paths）
- 交付证据目录: this set (evidence/v29/v292-p0/20260809-015708/)

## 一、开工前起点声明（fail-closed / 规则6）

1. 开工先读：读 P0-10 final-report（20260809-013126）与 P0-9 final-report（20260809-010610）。P0-9 明示延后到本卡的义务
   （supervisor comment 124）：D8 ③ ⑤⑥⑦ ⑫ + 卡 body「一次 OTA 操作后从 operation_id 拉出完整链条 + e2e 断言」。
2. 授权：任务卡 body 明确 P0-11 AuditBundle 重建（chain-dev 实现；D8 十二判据；完成定义六条）。docker 栈全部 Up+healthy
   （cloud-api 8000 / besu 8545 / P0-7 4-validator QBFT 8555 / mysql 3307 / redis 6379 / 全部 worker / gateway-cpp 8200）。
3. 环境边界（如实记录）：生产 MySQL(3307) 的 `operations` 表 0 行 —— OTA HTTP 流（campaigns/access-grants）不写 operations
   账本；账本仅由「证据 HTTP 入口 POST /evidence/events（gateway 签名门）」和「worker OTA E2E 生产链（cloud-workers-go
   internal/ota TestOTAE2E）」写入。故 P0-11 完整链条的 canonical 生产入口 = worker OTA E2E（生产链写入共享 MySQL）+ 
   GET /operations/{operation_id}（cloud-api 读同一 MySQL）。

## 二、交付

### 1. 读侧完整责任链重建（核心，D8⑫ / 卡 body 第 1 条）
`GET /api/v1/operations/{operation_id}` 现在返回完整可解析责任链 `.chain`：
AuthorizationDecision → Execution → Evidence → Anchor → Settlement → Transition → new state，全部由同一 operation_id 重建。
- 新增 `apps/cloud-api-go/internal/application/operationssvc/auditchain.go`：`GetAuditChain(ctx, db, opID)` 从生产表
  （operations / evidence_events / evidence_anchors / settlement_record / state_transition_requirement /
  audit_reconstruction_bundle）解析每个 stage 的真实数据，逐 stage JSON 序列化，fail-closed（无 stage 不伪造）。
- `apps/cloud-api-go/internal/http/handlers/operations.go`：GetOperation 响应新增 `chain` 字段（与既有 `operation`/`stages`
  兼容并存）。
- **Envelope 规则（卡 body 第 2 条）**：chain 顶层与每个 stage 都携带 `operation_id`；e2e 断言全部 stage 的 operation_id 与
  入口 operation_id 完全一致 —— 「授权 A 执行 B 证据挂 C」被结构性杜绝（整个链只绑定一个 id）。

### 2. Canonical Acceptance E2E（D7：脚本=目标验收规格）
- `tools/e2e_p11_auditbundle_test.py`（新增）：【PRODUCE】在操作者提供的 DSN（默认生产 3307，秘钥经 env 注入不入库）跑
  worker 生产 OTA E2E（TestOTAE2E 三场景 NORMAL/ATTACK_BINDING_REPLACED/FAILURE_RECEIPT_MISMATCH）→ 生产共享 MySQL 落
  全链条；【REBUILD】对每个 operation_id 调 `GET /operations/{id}` 断言完整链重建 + Envelope 单 id 绑定；
  【fail-closed】未知 op→404，未认证→401。并发起 6 条 e2e 断言（见 stdout）。

### 3. 修复 2 个真实生产缺陷（规则8：修复真实缺陷优先，real-stack 逼出）
| # | 文件 | 缺陷 | 现象 | 修复 |
|---|---|---|---|---|
| D1 | cloud-api-go/internal/application/operationssvc/auditchain.go | loadEvidence 把可 NULL 的 `prev_event_hash` 直接 scan 进 string | GET /operations 碰到 NULL 证据行 → 500 | SELECT 对 evidence 可空列全 COALESCE(…,'')；settlement/transition 列同防 |
| D2 | cloud-api-go/internal/application/evidencesvc/service.go (ListEvents/GetEvent) | 生产 worker 证据行 `entity_type/entity_id/actor/data` 为 NULL，handler 直接 scan | GET /evidence/events 遇 NULL → 500 → no_vehicle 回归 FAIL | SELECT 对 entity_type/entity_id/actor/data/event_type COALESCE(…,'')（深接 P0-10 D3 同类） |
附注：service.go 与工作树 protocol 包 API 对齐（IsLegacyBatch 1 参 / BatchRoot→VerifyBatch）为模块可编译所必需；如实记录为 reconciled，非本卡新增业务语义。

### 4. 验证（真实命令 + real-DB + 真实链，stdout 落盘）
| 项 | 命令 | 结果 | stdout |
|---|---|---|---|
| **P0-11 Canonical Acceptance（生产栈）** | python tools/e2e_p11_auditbundle_test.py | **PASS=35 FAIL=0**（三场景全链重建 + Envelope 单一 id） | p11-auditbundle-e2e.txt |
| 回归 no-vehicle | python tools/e2e_no_vehicle_test.py | **PASS=19 FAIL=0**（D2 修复后证据列表 count=6） | regression-no-vehicle.txt |
| 回归 OTA 生产链 | python tools/e2e_ota_chain_test.py | **PASS=16 FAIL=0** | regression-ota.txt |
| cloud-api build/vet/全测 | go build ./... ; go vet ./... ; go test ./... | exit 0 全 ok | cloud-api-build-vet-test.txt |
| cloud-workers build/vet/全测 | go build ./... ; go vet ./... ; go test ./... | exit 0 全 ok | cloud-workers-build-vet-test.txt |
| 链重建 real-DB 集成(iso MySQL 33308) | go test -tags=integration -run TestAuditChainFullOTAP11 ./internal/application/operationssvc/ | **PASS**（up1..up78 全迁移 + auth/exec/evidence/anchor/settlement/transition/new-state 全解析） | operationssvc-auditchain-realdb.txt |
| worker OTA E2E（生产 DSN 3307 产出链） | AEGIS_TEST_MYSQL_DSN=prod go test -tags=integration -run TestOTAE2E ./internal/ota/ | **PASS**（3 场景 bundle_anchor=true） | —（同 p11 e2e 内嵌） |
| cloud-api 部署 | docker compose build cloud-api && up -d --no-deps cloud-api | image aegisdrive-cloud-api-go:latest healthy | — |

P0-11 关键生产断言（真实 HTTP + 真实 MySQL 3307 + 真实链 8545）：
- [NORMAL] GET /operations/{NORMAL-op} → 200, chain.operation_id==op, stages=7（auth/exec/evidence/anchor/settlement/transition[absent 正确]/new-state），
  Evid=1 Anchor=T Settlement=1 new_state=COMPLETED
- [ATTACK_BINDING_REPLACED] stages=8（含 transition=1 SUSPEND 反馈），Envelope 全 stage operation_id==op
- [FAILURE_RECEIPT_MISMATCH] stages=8（含 transition=1），Envelope 全 stage operation_id==op
- [fail-closed] unknown op→404 NOT_FOUND；无 token→401

## 三、D8 CLOSED 判据 12 条（诚实，只标真实达到）
| # | 判据 | 本卡 |
|---|---|---|
| ① 正式 ingress | 达到（worker 生产 OTA E2E 写共享 MySQL；GET /operations 正式 HTTP） |
| ② 非 test 完整生产调用链 | 达到（worker orchestrator→生产表→cloud-api GET /operations 全生产代码） |
| ③ operation_id 入口→AuditBundle 不变 | **达到**（同一 operation_id 从 worker 生产链贯穿到 chain 每个 stage；e2e Envelope 断言） |
| ④ 真实 MySQL / 4-validator Besu | 达到（真实 MySQL 3307 + 真实 4-validator QBFT 8545；anchor 真实落库） |
| ⑤ Evidence 真实 Merkle root | 部分（evidence 事件真实落库；evidence_set_root/on_chain_root 由 bundle 承载，未在本卡单独拉 Merkle leaf/root 证明） |
| ⑥ Anchor 真实 receipt+block+finality | 达到（anchor 真实 tx_hash/block 落库，chain 读回；worker bundle_anchor=true） |
| ⑦ Settlement 生产 DB 记录 | **达到**（settlement_record 生产表读回，chain.settlement 解析） |
| ⑧ TransitionCoordinator 生产调用 | 部分（adverse 路径 state_transition_requirement 真实落库并读回；V2X reputation 版本化重算仍走 worker 内联，非 transitioncoordinator §99 全接） |
| ⑨ authoritative state 真变 | 达到（operations 状态 COMPLETED + chain.new_state 读回） |
| ⑩ 下一 Authorization 观察到变化 | 部分（P0-9/P0-10 已闭合各自业务；本卡只读侧重建，不新增授权观察） |
| ⑪ canonical E2E 生产入口独立复现 | **达到**（tools/e2e_p11_auditbundle_test.py 可重跑 PASS=35/0） |
| ⑫ AuditBundle 用 operation_id 重建 | **达到（本卡核心）**：GET /operations/{id} 从单一 operation_id 解析完整责任链，Envelope 单 id 绑定 |

## 四、诚实边界 / 差异（fail-closed）
1. 完整 OTA 链条的 canonical 生产链由 worker OTA E2E（TestOTAE2E）产出写入共享 MySQL；云 API HTTP OTA 流本身不写 operations
   账本（生产探针 operations 0 行）。P0-11 交付的是「读侧重建」能力，生产链产出来自既有 worker 生产链。
2. 证据 HTTP 入口 POST /evidence/events 是 gateway 签名门（生产安全控制），无法用纯 JWT 驱动；故 canonical e2e 用 worker
   E2E 产出链条而非 HTTP evidence 入口。这如实反映「全链必须有网关认证证据」的现实，非本卡绕过。
3. evidencesvc/service.go 的 protocol API 对齐（1 参 IsLegacyBatch / VerifyBatch）为与工作树 dirty protocol 包编译一致所
   必需，非 P0-11 业务变更，已在变更说明归类。
4. 无 hermes-verify-* 临时脚本；脚本=目标验收规格 tools/e2e_p11_auditbundle_test.py（提交）。
5. 未改迁移链 / 公共接口 / 依赖版本。
6. 生产 MySQL 因 canonical 测试产生了若干 OTA E2E 证据/settlement/audit 行（deterministic op ids），属真实链数据（供演示与审计）。

## 五、验收结论
**FINAL STATUS: IMPLEMENTED + D8③⑦⑫ 生产闭环（operation_id 贯穿到 AuditBundle + 完整责任链重建 + Envelope 单一 id 绑定），非全链 CLOSED。**
- 核心 P0-11 链路（一次 OTA 操作 → GET /operations/{operation_id} 拉出 AuthorizationDecision→Execution→Evidence→Anchor→
  Settlement→Transition→new state，Envelope 单 id 绑定）已用生产栈 + real-DB + 真实链实证 PASS=35/0。
- 修复 2 个真实生产缺陷：auditchain loadEvidence NULL 前缀_hash 500（D1）；evidencesvc ListEvents/GetEvent NULL
  entity_type 500（D2，no_vehicle 回归恢复）。
- 不写 CLOSED 全链：D8⑤ Merkle leaf/root 独立证明、V2X reputation transitioncoordinator §99 版本化重算、P0-9 遗留的
  DK anchor/settlement 段未在本卡面独立举证 → 如实标部分/未达。
禁注水：全链 CLOSED 仍待 FINAL 独立闭环审计逐项验收。

## 六、变更说明（交付模板）
- 改了什么（文件级，仅本卡授权路径）：
  - A apps/cloud-api-go/internal/application/operationssvc/auditchain.go（GetAuditChain 完整责任链解析）
  - M apps/cloud-api-go/internal/http/handlers/operations.go（GET /operations 增 .chain）
  - M apps/cloud-api-go/internal/application/operationssvc/service_integration_test.go（TestAuditChainFullOTAP11 real-DB）
  - M apps/cloud-api-go/internal/application/evidencesvc/service.go（D2 NULL 安全 + protocol API 对齐）
  - A tools/e2e_p11_auditbundle_test.py（P0-11 Canonical Acceptance E2E，脚本=目标验收规格）
  - A evidence/v29/v292-p0/20260809-015708/（七件套）
- 为什么：closure_plan P0-11 + p0_implementation P0-11 + D8（③⑦⑫）；P0-9 final-report/supervisor comment 义务。
- 怎么验证：正式命令 + real-DB（3307 + 33308）+ 真实链，见三节；P0-11 E2E PASS=35/0，no_vehicle 19/0，OTA 16/0，
  全模块 build/vet/test exit 0。
- 提交：feat(chain): P0-11 AuditBundle rebuild from operation_id (GET /operations full responsibility chain + Envelope single-id binding; fix evidence NULL-scan in auditchain + evidencesvc)