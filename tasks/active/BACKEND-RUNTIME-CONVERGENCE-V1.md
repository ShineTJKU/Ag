# BACKEND-RUNTIME-CONVERGENCE-V1 — 运行优先收敛主计划（Owner 2026-08-15 指令）

```text
STATUS          = ACTIVE（Owner Runtime-first Convergence 指令）
AUTHORITY       = Owner 2026-08-15 指令（覆盖波次式框架的编排；冻结规则仍以
                  AEGISDRIVE_BACKEND_GOVERNANCE_MATRIX_V1 为准，冲突处以本指令为准）
BASE_COMMIT     = 05a8563f（RM3-01..04 已合入：CARD-01/02/06/12/05/18 实现）
GENERATED       = 2026-08-15
```

> 总任务（Owner 原文）：停止新增治理调查。以「真实后端全功能跑通」为唯一目标建立
> `BACKEND-RUNTIME-CONVERGENCE-V1` 集成线：历史 migration 不重写，使用 **110+ forward-only
> reconciliation** 收敛 schema；保留 109；合入已审计 Wave-A；Evidence 收敛到 **PostEvent 单写 +
> Anchor Worker 单 finality**；部署真实 Besu contracts；KERI 仅消费稳定 authority output；
> Vehicle/Binding/Availability 分离；OTA 收敛 DRAFT→READY→RUNNING→PAUSED→COMPLETED/FAILED/CANCELLED；
> 移除全部 fake chain truth；统一 T6 failure semantics；部署全部 required workers；最后必须通过
> Fresh DB、Existing DB upgrade、REAL_KERI、REAL_BESU、REAL_MINIO、restart、failure injection、
> DK/OTA/V2X/Evidence/Settlement 全链路 E2E。除非发现数据损坏或安全 fail-open，不再开启新的架构讨论。

## 0. 治理裁定（本指令对既有治理资产的处置）

```text
026add29（CG-V1-RATIFICATION，D1-D7） = HISTORICAL_GOVERNANCE_RECORD / PARTIALLY_SUPERSEDED
  - 与最新 19 张 Owner 决策一致的部分：继续有效（如 D6 部署身份、D7 event-hash 命名空间化）
  - 冲突部分：以最新 Owner 决策为准；D3（宣布 KB 103/104=9dfbb708 为唯一 canonical）= SUPERSEDED
  - 不 revert、不再争论（Owner 明令）

Migration 历史（55-67 / 98-104 / 103-104 撞号）：
  - 不 rename、不删除、不改历史 checksum、不重写 Git 历史
  - 登记 Legacy Provenance → 比较目标 schema vs live schema → 不一致部分用新增 110+ forward-only
    reconciliation migration 收敛
  - 109 revoked_tokens 保留
  - 110 起进入中央 migration registry（version/owner/checksum/commit/dependencies），新号绝不自抢
```

## 1. 施工顺序（P0-P4，Owner 制定）

### P0 — 集成线与 schema 收敛
```text
1. 建立 integration branch（feature/backend-runtime-convergence-v1）
2. 建立中央 migration registry（110+ 规则）
3. 生成 110+ forward-only reconciliation migration（fresh+existing DB 收敛）
4. 合入已审计 Wave-A（DK schema 查询修复、RowsAffected 404/409、JWT revoke 持久化、RBAC、OTA auth、
   零地址 fail-closed —— 全部为已审计候选 REMEDIATED_CANDIDATE_NOT_INTEGRATED）
5. 部署真实 Besu registry contracts（ChainInstance：chain_id/genesis/contract 地址+bytecode hash+
   deployment tx/block+manifest digest）
```

### P1 — Evidence 单链 + Anchor finality + 假真值清除
```text
1. EvidenceWriter.PostEvent = 唯一语义写口（RM3-02 已完成 ✓；ingest 写者迁移 = 本波完成）
2. Anchor Worker = 唯一 ANCHORED 提升者（RM3-01 已完成 ✓；补齐 event/log 存在性校验）
3. 删除全部 fake chain truth（RM3-03 已完成 ✓）：chain_confirmed:true / chain_connected:true /
   peer-N / now()+30d
4. event_hash 命名空间化：EvidenceEventHashV1 / TrustEventHashV1 / SettlementEventHashV1
   （AEGIS-EVIDENCE-V1 算法不改；不同公式不强行统一，只改命名）
```

### P2 — 生命周期收敛
```text
1. Vehicle：RegistrationState(REGISTERED/SUSPENDED/DECOMMISSIONED) +
   BindingState(UNBOUND/PENDING/BOUND/FAILED/REVOKED/UNKNOWN) +
   Availability(AVAILABLE/UNAVAILABLE/UNKNOWN)；REGISTERED != BOUND != AVAILABLE != AUTHORIZED
2. OTA：单一状态机 DRAFT/READY/RUNNING/PAUSED/COMPLETED/FAILED/CANCELLED + 正交 Authorization
   (UNKNOWN/PENDING/GRANTED/DENIED/BLOCKED)；/start、/actions START、worker → 同一 OtaCampaignService
3. DK 真值：chain_confirmed 从真实 chain/evidence proof 派生；valid_until 缺失 → UNKNOWN/null；
   不复制 Evidence anchor_status 为第二真值
4. T6 failure semantics：ATOMIC_MANDATORY / DURABLE_EXTERNAL / BEST_EFFORT_OBSERVABILITY；
   结果 APPLIED/PENDING/BLOCKED/FAILED；链上操作 → HTTP 202 + PENDING；禁止 Besu 失败仍 200
```

### P3 — 单源与投影收敛
```text
1. packages/protocol 单 Go 实现源（CARD-19）；双 internal/protocol/states.go 收敛
   ✅ DONE（TASK-P3-01，2026-08-15：packages/protocol 单源；24 处 import 重写；
   双 internal/protocol 已删；影子权威残留 = 0）
2. trust_events 单写 TrustEventWriter.Post；trust_event(up57) DEPRECATION
   ✅ DONE（TASK-P3-05，2026-08-15：trusteventsvc.Post 唯一语义写者；V2X 决策接线；
   up57 无写者守卫 PASS。跨模块：worker e2e_store.go:145 直写 = CARD-19 模式 P4+ 待办）
3. control_states 投影收敛（RM3-04 已完成 ✓）；KERI 仅消费 ControlAuthoritySnapshot/verifier verdict
   ✅ DONE（TASK-P3-04，2026-08-15：authorityruntime 生产接线核验；up68 = LEGACY 死表登记）
```

P3 done criteria 核验（2026-08-15，证据 evidence/current/TASK-P3-DONE-CRITERIA/）：
CANONICAL WRITER CONFLICT = 0 / PROTOCOL SHADOW AUTHORITY = 0 /
KNOWN STATE-MACHINE BYPASS = 0 / KNOWN FAKE TRUTH PATH = 0 / OWNER DECISION PENDING = 0。
P3 完成 → 停止代码治理 → P4 real-env 验收。

### P4 — 全 worker 部署 + 验收门禁
```text
正式 compose 至少运行：MySQL、Redis、MinIO、Besu validators、KERI verifier、cloud-api、gateway-v2、
anchor-worker、settlement-worker、projection-worker、ota-worker、dk-worker、v2x-worker、
telemetry-worker、command-worker。SIMULATED 必须诚实标注；禁止 SIMULATED → EXECUTED。
```

P4 real-env 验收（2026-08-15，证据 evidence/current/P4-RUNTIME-ACCEPTANCE/）：
真实 MySQL/MinIO/KERI/Besu（4-validator QBFT 20261209）+ 15/15 真实 contracts
（deploy_all_15，blocks 6689-6719）+ cloud-api/evidence-worker/anchor-worker 原生运行。
门禁 1-12 全部 PASS（Fresh DB 0→114 / Existing DB 102→113 / Restart / REAL_KERI /
REAL_BESU / Evidence create→batch→anchor→verify（blocks 7620-7623 + merkle proof）/
DK create→list→revoke（signed RM2 全 authority 链）/ OTA release→campaign→RUNNING +
TestOTAE2E NORMAL/ATTACK/FAILURE 闭环 / V2X ingest→decision→trust_events→anchored evidence /
Settlement 4/4 → SETTLED / RBAC negative 401 matrix / Failure injection（Besu down →
503 + degraded + 410 ANCHORING_MOVED_TO_WORKER，无 false ANCHORED））。
P4 修复已提交：P4-01 multiStatements DSN / P4-02 DEC-07 writer+read-adapter+verifier 缺口 /
P4-03 up114 ota_campaigns.updated_at / P4-04 v2xopssvc scan mismatch + 4 个 E2E 驱动工具。
VERDICT：AEGISDRIVE_BACKEND_RUNTIME_V1 = ACCEPTED（runtime baseline，待独立审计）。
已知待办（诚实记录）：gateway-v2 完整执行面（SIMULATED provider→install task COMPLETED）
需 compose 全栈；worker e2e_store.go:145 跨模块 trust_events 收敛（CARD-19）待办。

## 2. 最终验收门禁（唯一接受标准）

```text
Fresh DB      → migrations from zero PASS
Existing DB   → forward reconciliation PASS
Restart       → PASS
KERI          → real verifier PASS
Besu          → real contracts PASS
Evidence      → create → batch → anchor → verify PASS
Digital Key   → request → authorize → revoke → evidence PASS
OTA           → create → authorize → run → complete/fail PASS
V2X           → candidate → decision → trust/evidence PASS
Settlement    → terminal settlement PASS
RBAC          → negative matrix PASS
Failure injection → 无 false 200 / ACTIVE / ANCHORED PASS
```

全部通过 → `AEGISDRIVE BACKEND V1 = ACCEPTED RUNTIME BASELINE`（前端/Platform/CPDL 以该 baseline 接入）。

## 3. 与既有 RM3 任务映射

| 收敛项 | 状态 |
|---|---|
| RM3-01 Anchor fail-closed（CARD-01） | ✅ INTEGRATED_NOT_VALIDATED（P1 补 event/log 校验） |
| RM3-02 Evidence 单写口（CARD-02） | ✅ INTEGRATED_NOT_VALIDATED（P1 ingest 迁移） |
| RM3-03 假真值清除（CARD-06/12） | ✅ INTEGRATED_NOT_VALIDATED |
| RM3-04 control_states 投影（CARD-05/18） | ✅ INTEGRATED_NOT_VALIDATED |
| migration registry + 110+ reconciliation | ⏭ P0（本轮启动） |
| Wave-A 合入 | ⏭ P0 |
| Besu contracts 部署 | ⏭ P0（需真实环境） |
| Vehicle/OTA/DK/T6/workers/E2E | ⏭ P2-P4 |

---

## P5 — API Full-Contract Acceptance（2026-08-16，Owner 指令）

AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1 已完成并 ACCEPTED：

- 176 条生产路由清单 + 契约卡 + 831/831×2 矩阵 + 独立审计重放 881/881 PASS（OPEN P0=0，P1=0）
- 16 个验收修复提交（F-001..F-049；P0×1 / P1×15 全部修复闭环）：
  F-001 up115 迁移｜F-003 OTA start BLOCKED｜F-004 revoke→CANCELLED｜F-005 pause 收敛｜
  F-006 actions 404/409｜F-008/009 governance grant 读/撤｜F-010 JWT jti 撤销（P0）｜
  F-011 DISABLED 403｜F-012 DK dup 409｜F-013 RFC3339 400｜F-014 grant_id 唯一｜
  F-015 DRAFT 响应｜F-018 batch-anchor 规范行过滤｜F-039 KEY_DECRYPT scope｜F-048 enroll BOUND 门禁
- 新增资产：docs/api-contract/API_CONTRACT_SNAPSHOT_V1.json（CI contract diff 基线）、
  FRONTEND_API_COMPAT_REPORT（22 条前端漂移路径，供 console-web WIP）
- 诚实记录：gateway-v2 GATEWAY_REAL_EXECUTION=NOT_ACCEPTED（离线构建阻塞）；P2 观察 F-020..F-049 留档
- 证据：evidence/current/AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1/20260816-024500/

RUNTIME 状态更新：AEGISDRIVE_BACKEND_RUNTIME_V1 补充能力 API_CONTRACT_ACCEPTANCE = ACCEPTED。
