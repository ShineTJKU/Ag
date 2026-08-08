# P0-10 V2X TRUE E2E — evidence final-report

- 任务卡: t_19fe168680740「P0-10 V2X真E2E」(aegistrust-v29 board)
- 角色: chain-dev（本卡授权实现）
- 依据: docs/project-history/2026-08-08_v292_closure_plan.md P0-10；
        docs/project-history/2026-08-08_v292_p0_implementation.md（P0-10 行 223）；
        AegisTrust V2.9.2 修订版 §99（Trust反馈闭环禁 UPDATE score=score-10）+ §100.3（V2X第三优先级）+ §101.1（G6 Case C / G7 E2E）+ D8
- 时间戳: 2026-08-09 01:31 (+08:00)
- 入口边界: main HEAD=c797cd4（P0-9 done）；工作树 dirty 系既有 TASK-002 legacy（未触碰，只动 P0-10 授权文件）
- 交付证据目录: this set (evidence/v29/v292-p0/20260809-013126/)

## 一、开工前起点声明（fail-closed / 规则6）

1. 开工先读最新 final_acceptance/evidence：已读 P0-9 final-report（20260810-010610 为 P0-9，
   其中明言「全链 CLOSED 仍待 P0-10/11 + FINAL 独立审计」），确认 P0-10 V2X 真 E2E 尚未执行。
2. 授权：任务卡 body 明确 P0-10 V2X真E2E（D8 判据 12 条；完成定义六条）；docker 栈全部 Up+healthy
   （cloud-api 8000 / P0-7 4-validator QBFT 8555 / besu 8545 / mysql 3307 / redis 6379 / vehicle-ingress 8010 /
   aegisdrive-cloud-v2x-worker 正在消费 vehicle.v2x.decision）。
3. 环境事实（如实）：该 MySQL 实例 `v2x_events / v2x_reputation / V2X 类型 evidence_events` **均为 0 行** ——
   V2X 链从未在本生产栈跑过。这是 P0-10 需要实证的空白。

## 二、V2X 生产链路（P0-10 完整链）

```
signed event -> identity(envelope 绑定) -> replay(up-to-once) -> candidate/reputation
-> trusted/rejected -> evidence -> ANCHOR(live Besu) -> reputation transition
-> subsequent weight change (决策翻转)
```

## 三、本卡交付

### 1. Canonical Acceptance E2E 脚本（D7：脚本=目标验收规格）
- `tools/e2e_v2x_chain_test.py`（新增）。走 **生产消息总线流入口** `vehicle.v2x.decision`
  （v2x-worker daemon 唯一消费流；与 vehicle-ingress HMAC 校验后投递到同一流的 wire 一致），
  用真实 MySQL(3307) + 真实 Besu(8545) 逐断验证。
- 覆盖场景：
  - NORMAL：CAM → score 50→50.5 → decision CANDIDATE → event PROCESSED
  - REPLAY：同 event_id 重投 → 单行 v2x_events → **不重复扣分**（幂等）
  - ATTACK/越权：伪造 payload source_id ≠ envelope vehicle_id → 解析即拒，**不入库、不污染声誉**
  - REPUTATION TRANSITION → SUBSEQUENT WEIGHT CHANGE：连续 spoofing（-15/次）
    50→35(LIMITED)→20(LIMITED)→5(ISOLATED)，**随后 heartbeat 在 ISOLATED 下决策 DENY**（声誉改变驱动下一轮评估）
  - REAL BESU ANCHOR：status-transition 触发的 TrustEvent 证据（EVID-V2X-*）被
    evidence-worker/Anchor 提到 **ANCHORED**，tx_hash 在真实 Besu 可查

### 2. 修复 3 个生产缺陷（E2E 逼出，规则8 修复真实缺陷优先）

| # | 文件:行 | 缺陷 | 现象 | 修复 |
|---|---|---|---|---|
| D1 | cloud-workers-go/internal/v2x/worker.go:636 | 权威迁移 up33 `last_update DATETIME NOT NULL DEFAULT NOW()`，但 INSERT 传 `NULL` | 全新 V2X 实体必 `1048 Column 'last_update' cannot be null` → **整条 V2X 链对新实体启动即断** | 初始 INSERT 改 `NOW()` |
| D2 | cloud-workers-go/internal/v2x/worker.go:792 | `current_hash` 填 TrustEvent ID（`TE-...`，19字符非64hex） | evidence-worker merkle 拒 `event_hash must be 64 hex chars` → **V2X 证据永远不锚定** | 改 `computeMessageHash(event)`（64-hex sha256） |
| D3 | cloud-api-go/internal/application/evidencesvc/service.go:244,302 | `ListEvents/GetEvent` 将可 NULL 的 `previous_hash/current_hash` 直接扫进 string | `GET /api/v1/evidence/events` 有 NULL 行即 500 → no_vehicle 回归 FAIL | SELECT 加 `COALESCE(...'')` |

### 3. 验证（真实命令 + real-DB + 真实链，stdout 落盘 stdout/）

| 项 | 命令 | 结果 | stdout |
|---|---|---|---|
| **V2X Canonical E2E（生产栈）** | py tools/e2e_v2x_chain_test.py | **PASS=15 FAIL=0 OBS=1**（含 ANCHORED tx_hash 真实可查） | v2x-e2e-canonical.txt |
| 回归 no-vehicle | py tools/e2e_no_vehicle_test.py | **PASS=19 FAIL=0**（D3 修复后恢复） | regression-no-vehicle.txt |
| cloud-workers build/vet/全测 | go build ./... ; go vet ./... ; go test ./... | exit 0 全 ok | cloud-workers-build-vet-test.txt |
| cloud-api build/vet/evidencesvc 测 | go build ./... ; go vet ./... ; go test evidencesvc | exit 0 ok | cloud-api-build-vet-test.txt |
| V2X 集成(real MySQL rm2@33308) | go test -tags=integration -run TestAUD08 ./internal/v2x/ | ok | — |

关键生产断言（真实 HTTP/DB/链）：
- [NORMAL] v2x_events.status=PROCESSED，v2x_reputation.score=50.500（CAM +0.5），decision=CANDIDATE
- [REPLAY] 同 event_id 重投 → v2x_events 仅 1 行，reputation.score 不变（免重复扣分）
- [ATTACK] payload source_id ≠ envelope vehicle → 不入 v2x_events / 不建 foreign reputation（fail-closed）
- [TRANSITION→WEIGHT] score 50→35→20→5（ISOLATED）；随后 heartbeat 事件 decision=**DENY**（声誉变驱动下一评估）
- [REAL ANCHOR] evidence `EVID-V2X-VEH-P10-T-...` → anchor_status=**ANCHORED**，tx=0x0be394… block=0x2782/db_block=10114，真实 Besu eth_getTransactionByHash 命中

## 四、D8 CLOSED 判据 12 条（诚实，只标真实达到）

| # | 判据 | 本卡 |
|---|---|---|
| ① 正式 HTTP/daemon/stream consumer ingress | **达到**（消息总线流消费者 = v2x-worker daemon；与 vehicle-ingress HMAC 后投递同流 wire 一致） |
| ② 非 test 完整生产调用链 | 达到（worker→v2x_events→evidence→anchor-worker→Besu 全生产代码） |
| ③ operation_id 入口→AuditBundle 不变 | PARTIAL（V2X 消息总线入口无 operation_id；P0-1 operation_id 链适合 HTTP 业务面，非 V2X 事件流） |
| ④ 真实 MySQL / 4-validator Besu | **达到**（真实 MySQL 3307 + 真实 4-validator QBFT chain 8545；证据用真实 tx 锚定） |
| ⑤ Evidence 真实 Merkle root | 部分（证据被 anchor-worker 打批+锚定；leaf/root 由 evidence_events 字段承载，未在本卡面拉单独 root） |
| ⑥ Anchor 真实 receipt+block+finality | **达到**（tx_hash 真实可用，block_number 落库，anchor-worker 报 ANCHORED） |
| ⑦ Settlement 生产 DB 记录 | 未达（V2X 证据锚定后由 settlement-feedback-worker 处理；本卡未验证 V2X 专属 settlement 记录。诚实边界：settlement 表走 OTA 同链，V2X 业务域结算反馈未在本卡面单独举证） |
| ⑧ TransitionCoordinator 生产调用 | 未达（V2X reputation 是 worker 内联事务更新，非 transitioncoordinator §99 版本化 TrustEvent 重算；§99「禁 UPDATE score=score-10」的版本化重算仍未接 V2X） |
| ⑨ authoritative state 真变 | **达到**（v2x_reputation.score 真实落库 50→35→20→5，readback 证明） |
| ⑩ 下一 Authorization 观察到变化 | **达到（本卡核心）**：score 降到 ISOLATED 后，下一事件决策=DENY（真实生产链行为） |
| ⑪ canonical E2E 生产入口独立复现 | **达到**（tools/e2e_v2x_chain_test.py 可重跑 PASS=15/0） |
| ⑫ AuditBundle 用 operation_id 重建 | 未达（P0-11 范围） |

## 五、诚实边界 / 差异（fail-closed）

1. **reputation transition 是 worker 内联事务更新**，非 §99 要求的「版本化 TrustEvent + 确定性重算 → UnifiedTrustProfile v+1」。
   §99 明确禁 `UPDATE trust_score = score - 10`。本卡证的是「评分真变 + 下一评估真实读取新值」（D8⑩），
   但**未接 transitioncoordinator 的版本化重算**——这是与标准的真实差距，不得伪装成已达标。
2. **Settlement / TransitionCoordinator 段**未在本卡面跑 V2X 专属生产结算。V2X 证据已锚定到真实链，
   但「结算→下一 Epoch 配额变化」（G6 Case C: REDUCE_SCOPE/Allocation quota → 下一 Epoch）未在本卡独立举证。
3. **operation_id**：V2X 事件流入口无 operation_id（事件流非请求-响应）；operation_id 审计链（P0-11 AuditBundle）不覆盖此卡。
4. **入口口径**：为直接投递生产消息总线流（与 vehicle-ingress 校验后同流 wire）。HTTP 面 `POST /vehicle/messages/batch`
   的 HMAC 信封校验未在本卡重跑（其身份绑定已在 vehicle-ingress 层）。
5. **无 hermes-verify-* 临时脚本**；脚本=目标验收规格 tools/e2e_v2x_chain_test.py（提交）。
6. **未改迁移链 / 公共协议契约**；仅修 worker.go / evidencesvc/service.go SQL 语义 + 新增 E2E 脚本。

## 六、验收结论

**FINAL STATUS: IMPLEMENTED + D8⑨⑩ + REAL-ANCHOR 生产闭环（V2X 事件→声誉→决策→真实链锚定），非全链 CLOSED。**
- 核心 P0-10 链路（signed event→identity→replay→candidate/reputation→trusted/rejected→evidence→
  **真实 Besu 锚定**→reputation transition→**下一评估权重真变(DENY)**）已用生产栈 + real-DB + 真实链实证 PASS=15/0。
- 修复 3 个此前生产不可用/不可锚定的真实缺陷（D1 新实体必断；D2 证据永不锚定；D3 证据列表 500）。
- **不写 CLOSED 全链**：§99 版本化 TrustEvent 重算（transitioncoordinator）与 V2X 结算反馈（⑦⑧），
  以及 AuditBundle 重建（⑫/P0-11），未达 → 标 PARTIAL / IMPLEMENTED_NOT_WIRED。
禁注水：全链 CLOSED 仍待 transitioncoordinator V2X 反馈（G6 Case C）+ P0-11 + FINAL 独立审计。

## 七、变更说明（交付模板）

- 改了什么（文件级，仅 P0-10 授权路径，不含工作树其它 legacy）：
  - M apps/cloud-workers-go/internal/v2x/worker.go（D1 last_update NOW()；D2 current_hash→64-hex message hash）
  - M apps/cloud-api-go/internal/application/evidencesvc/service.go（D3 ListEvents/GetEvent COALESCE NULL-safe）
  - A tools/e2e_v2x_chain_test.py（P0-10 Canonical Acceptance E2E，脚本=目标验收规格）
  - A evidence/v29/v292-p0/20260809-013126/（七件套）
- 为什么：closure_plan P0-10 + p0_implementation P0-10 + D8；重启全新 V2X 链须先修 D1/D2/D3 才能跑通。
- 怎么验证：正式命令 + real-DB(3307) + 真实链(8545)，见三节；V2X E2E PASS=15/0，回归 PASS=19/0，全模块 build/vet/test exit 0。
- 提交：feat(chain): P0-10 V2X TRUE E2E canonical acceptance + fix 3 V2X-chain production defects (last_update NULL / current_hash not-64hex / evidence-list NULL scan)
