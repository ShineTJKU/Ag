# AegisDrive PRE-CPDL → Cloud Console Resume 长任务流 — 最终报告

- 日期: 2026-08-15 20260815-034115
- 冻结起点: 95b853f9（用户指定）
- 终点: 0c80f877（本报告提交前 head）
- 分支: feature/rm2-01b-keri-go

---

# 一、我具体怎么做的（执行流水）

## A1 — PRE-CPDL-KERI-02-E1-R2 真实密码学验收（硬门）✅ PASS

1. **E1-R2 首跑**（HEAD verifier + 真实 MySQL :33308）：K1/K2/K5-K11 + 失败注入 3/3 PASS；
   K3 FAIL、K4 FAIL。
2. **K4 = harness 字段 bug**（验收 Agent 允许修 harness）：共享测试助手 itoa() 只支持
   0-3，seq=5 事件变成 s:"?" → 解析层拒绝。修复：strconv.FormatInt(seq,10)。K4 → PASS。
3. **K3 = 生产缺陷（durable KEL replay）**：修复 harness 后复跑确认唯一失败项。
   Reproduction（evidence/current/PRE-CPDL-KERI-02-E1/R2-*/reproduction-k3-durable-replay.md）：
   - applyAndPersist 在内存幂等早退后仍无条件 durableCommit（durable.go:297）
   - kel_first_seen 唯一键是 (aid,fn)（fn 自增）→ INSERT IGNORE 每次都插新行 → 新 fn
   - kel_slot_versions 每次 replay 追加同 digest 重复版本行 → 违反 K3 幂等不变量
4. **按规则开 KERI-02-RM2**（验收 Agent 不修生产代码）→ 修复：applyAndPersist 在
   apply 前捕获 pre-apply state，精确 replay 跳过 durableCommit（零持久化副作用）。
   首版修复踩了坑（apply 后读 byAID 拿到新状态→误判所有事件为 replay）→ 修正后 K1 回归。
5. **E1-R3b 独立验收：11/11 + 失败注入 3/3 + RELAY-WIRE-CONTRACT 全 PASS**。
6. **回归**：cloud-workers 全 KERI 套件 ok（G9C 遗留 oracle 守卫修复为探测容器内 python，
   TEST-INFRA）；cloud-api TestV2KeriAuthority 5/5 + TestRM1RealE2E 4/4 + TestV2SecurityBoundary
   5/5 + TestRBACPermission 4/4 + TestAuditActor 4/4 + TestAPIV2Projection PASS。
7. **重建 keri-verifier 容器到当前 HEAD**（Linux 交叉编译 + docker run 挂 docker_default 网络）。

## A2 — Wave-1 16 链独立只读复审 ✅ PASS（BROKEN_LOOP=0）

- Phase-1（a277159a）：7 CLOSED / 8 PARTIAL / 1 BROKEN(B KERI)
- Wave-1 后：**BROKEN=0**；CLOSED=8（A/B/G/I/J/K/L/M）+ O 接近 CLOSED；PARTIAL=8 但安全门全修
- B 链 CLOSED 实证：Trigger→Auth→envelope→真 verifier→durable KEL→sink→control→projection→读回→restart/rebuild（E1-R3b 全部实测）
- /api/v2 认证（router.go:363-381）+ RBAC 全路由 + Operator actor（up100）均有 FILE:LINE 证据
- 输出: Wave1_16Chain_ReAudit_Final.md / Wave1_CrossChain_Gaps.md / Wave1_Authority_Map.md / Wave1_Final_Verdict.md

## A3 — Wave-1 FREEZE ✅

- canonical commit = ec406362（含 E1/RM2 证据）；FREEZE-RECORD.md 记录 accepted tasks /
  evidence / PARTIAL 链 / 非阻塞债

## B1 — TASK-05 Operation Lifecycle ✅ PASS

- **盘点发现三套状态机断裂**：DB 16 态（up83，起始 RECEIVED）vs operationssvc 9 态
  （REQUESTED 起，Create 会违反 DB CHECK，evidence.go:118 的 RECEIVED→EVIDENCED 被旧
  canAdvance 拒绝）vs settlement worker 独立 9 态
- **packages/canonical/operationstate**（双模块 replace 共享）：16 态词汇 + 单调前移图 +
  IsTerminal + ValidateTransition；operationssvc + settlement store 全部委托；DB CHECK 词汇断言一致
- 验收：state×state 256 组合矩阵 + 集成（幂等/乱序/未知/终态/restart/生产跳）
- 发现并修复遗留测试（up77 还在断言旧 9 态 CHECK）

## B2 — TASK-06 Operation Threading ✅ PASS

- DK Online: Create→operation(RECEIVED)→digital_key_requests.operation_id 持久化→
  Decide(→AUTHORIZING→AUTHORIZED/DENIED)→Grant(→EXECUTING→EXECUTED) 同一条 operation
- V2X final decision（MARK_TRUSTED/REJECTED）：绑定/创建 operation + 持久化到 candidate
  （support vote 不建）
- Governance Authorize/Revoke：进 operation 主线（grant 持久化归 TASK-09）
- KERI admin Recovery：无 Cloud API 门面 → 记债务（诚实）
- 验收：TestOpThread_DKOnline（含 restart）+ TestOpThread_V2X 全 PASS + 回归全 PASS

## C1 — TASK-07 DK Evidence Normalization ✅ PASS

- **关键发现**：evidence_events 表根本没有 payload_hash/payload 列——旧 DK 直插路径
  INSERT IGNORE 每次 1054 静默吞掉、**一行都没写**（"DK evidence"从未存在）
- 修复：EvidenceWriter 接口（窄接口，不依赖 evidence application）→ 生产 adapter →
  evidencesvc.PostEvent → 真实 payload hash + prev/current 链 + operation_id + batch 资格；
  写失败即业务失败（fail-closed）
- 验收：REQEUST_CREATED/APPROVED/GRANT_CREATED 证据 current_hash 有效 + operation_id 一致 + 零空哈希行

## C2 — TASK-08 V2X Candidate Evidence ✅ PASS

- v2xopssvc 同样 1054 静默失败根因 → EvidenceWriter 归一
- EvaluateCandidate 把 final-decision 证据的**真实 evidence_id 回写 v2x_candidates**
- EXPORT_EVIDENCE 返回真实 id（handler 无需改，服务层修复生效）
- 验收：candidate.evidence_id 非空 + 证据行真实链哈希 + 读回一致

## C3 — TASK-09 Governance Auth Persistence ❌ **NOT IMPLEMENTED（诚实记录）**

- 未实施（会话时间预算内未能完成 Besu outbox 全链）；P 链保持 PARTIAL
- E4 gate 第 7 项（grant 重启读回）因此 FAIL
- 任务书保留为后续最高优先级

## C4 — TASK-10 DK Status Truth ✅ PASS

- /digital-key/status 从 ota_key_grants（寄生）改为 digital_key_grants + offline_dk_leases 真值聚合
- 验收：真实 DK grant 出现在响应；OTA grant 不再冒充 DK 状态

## D1/D2/D3 — 最终复审 + 跨域图 + 产品查询需求 ✅（文档）

- D1: BROKEN=0 维持；C/E/H/N 从"断裂"→"真值完整仅缺锚定终局"
- D2: 跨域边 FILE:LINE；operation_id 冻结为 Activity 主线；Governance→grant 边 NOT_IMPLEMENTED
- D3: 查询组定义 + 现状对照（Vehicle list 分页/Vehicle360/Activity 未建）

## E1/E4 — CPDL-0 契约 + 前端放行门

- E1: CPDL-0-BOUNDARY / AUTHORITY-MATRIX / ERROR-CONTRACT / PAGINATION-CONTRACT / API-CONVENTIONS
- E2/E3: **NOT_STARTED**（/console 分页 + Vehicle360 + Activity 聚合是后续实现）
- E4: **NOT_RELEASED**（4 PASS / 3 FAIL / 3 待建）——放行前提 TASK-09 + E2/E3 + F1

---

# 二、每门验收结果汇总

| 门 | 判定 | 关键证据 |
|---|---|---|
| A1 KERI-02-E1-R2 | **PASS**（E1-R3b 11/11 + FI 3/3 + 回归） | evidence/current/PRE-CPDL-KERI-02-E1/R3b-*/ |
| A2 Wave-1 16 链复审 | **PASS**（BROKEN=0） | evidence/current/PRE-CPDL-WAVE1-16CHAIN-AUDIT/ |
| A3 Wave-1 Freeze | **ACCEPTED** | evidence/current/WAVE-1-FREEZE/ |
| B1 TASK-05 Lifecycle | **PASS**（16 态唯一状态机） | evidence/current/TASK-05-OPERATION-LIFECYCLE/ |
| B2 TASK-06 Threading | **PASS**（DK/V2X/Gov operation 线程化） | evidence/current/TASK-06-OPERATION-THREADING/ |
| C1 TASK-07 DK Evidence | **PASS**（证据入链，发现并修复 1054 静默失败） | evidence/current/TASK-07-DK-EVIDENCE/ |
| C2 TASK-08 V2X Evidence | **PASS**（candidate evidence 回写） | evidence/current/TASK-08-V2X-EVIDENCE/ |
| C3 TASK-09 Gov 持久化 | **NOT IMPLEMENTED**（诚实） | tasks/active/（保留） |
| C4 TASK-10 DK Status | **PASS**（去 ota_key_grants 寄生） | evidence/current/TASK-10-DK-STATUS/ |
| D1-D3 复审/图/需求 | **COMPLETE**（文档） | evidence/current/PRE-CPDL-FINAL-AUDIT/ |
| E1 CPDL-0 契约 | **DESIGNED**（实现未开始） | evidence/current/CPDL-0-CONTRACT/ |
| E2/E3 CPDL 实现 | **NOT_STARTED** | — |
| E4 前端放行门 | **NOT_RELEASED**（诚实：4P/3F/3待建） | evidence/current/CPDL-0-CONTRACT/E4_*.md |

---

# 三、链是不是通的？——最终判定

## 真值链（已通 ✅）

```
KERI(kel_*) → control_state(sink) → projection(materializer)     [E1-R3b 11/11]
Operation(operationssvc canonical) → Decision → Mutation → Audit → Evidence
   [TASK-05/06 线程化；evidence.go:118 EVIDENCED]
DK/V2X Evidence(PostEvent 链) → Batch → Anchor → Settlement     [TASK-07/08 + CLOSED 链 L/M]
```

**逐跳验证**：
- KERI → Entity：真实 AID/事件 → durable KEL → control state（sink）→ projection（E1 全实测）
- Entity → Operation：DK online/V2X final decision/Governance 从入口带稳定 operation_id（TASK-06 实测）
- Operation → Evidence：operation_id 线程化 + 证据入链（TASK-07/08 实测，payload 哈希链 + batch 资格）
- Evidence → Anchor：evidence → batch → anchor（CLOSED 链 L，up79 硬锚保护 SETTLED）
- CPDL：**未实现**（E2/E3）——所以"C P D L 链"最后一跳是**设计就绪、代码未建**，不是断裂

## 尚未连通（诚实）

1. **Governance Authorize → 持久化 grant → 链上锚定**（TASK-09 未做）——P 链 PARTIAL；
   E4 第 7 项 FAIL；CPDL 的 governance 面板暂不能显示真实 grant 生命周期
2. **CPDL 产品层**（/console 分页、Vehicle360、Activity 聚合）未实现——前端恢复的第二阶段
3. **KERI admin Recovery** 无 Cloud API 门面（operation 线程化债务）

## 一句话结论

> **KERI/Entity 是可信的"谁"、Operation 是稳定的"发生了什么"、Evidence 是可信的"如何证明"——这三段已经真实连通并全部通过验收；CPDL 只做产品化聚合而不制造真值——它的契约已冻结，实现（E2/E3）与 TASK-09 是前端恢复的真正剩余前置。**

---

# 四、提交链（本会话）

95b853f9 → b8fc8d5f(RM2 fix) → 53fd2ddd(harness) → 10cbf3b7(cards) → ec406362(E1 evidence)
→ f5d8dd55(A2 audit) → 217e784c(Wave-1 accepted)
→ fab19fa8(operationstate) → 912c3b24(TASK-05 tests) → 17264f88(TASK-05 docs)
→ 14e0aa47(TASK-06 impl) → 4831c905(TASK-06 tests) → 8d160a81(TASK-06 docs)
→ a7372528(TASK-07/08/10 impl) → 63eeb0d2(TASK-07/08/10 tests) → dee362e8(D1-D3 docs)
→ 0c80f877(test wiring sig) →（本报告）

---

# 五、Round 2 补充（2026-08-15 后续执行）

## C3 — TASK-09 Governance Auth Persistence ✅ PASS（本轮完成）

- up102: governance_authorization_grants 表（用户规格字段全集）
- AuthorizePublisher/AuthorizeVehicle: **DB 事务 = grant INSERT(PENDING_CHAIN) + RecordChainInTx audit + outbox.SubjectAuthorization 入队（原子）→ 返回真实 GOV-PUB-/GOV-VEH-<uuid8> grant_id + operation_id**（伪造 GRANT-PUB-<unix> 已消除）
- outbox writebackBusinessState 扩展: ANCHORED 回执 → state=ACTIVE + chain_tx_hash + chain_block_number（唯一 ACTIVE 路径）；FAILED → FAILED；PENDING_RECEIPT → 保持 PENDING_CHAIN（绝不 ACTIVE）
- GetAuthorization/ListAuthorizations 读真值表
- 验收: POST→grant_id→restart→GET 同一持久化 grant；RPC down → PENDING_CHAIN；revert → FAILED（两测试 PASS + 回归 PASS）

## E2/E3 — CPDL /console/* 实现 ✅ PASS（本轮完成）

- handlers/console.go:
  - GET /console/vehicles（游标分页 limit≤100 + has_more/next_cursor，确定性无重无漏）
  - GET /console/vehicles/{id}（Vehicle360：vehicle/binding/identity/governance_grants/operations_summary 块，各带 authority/source/freshness；无真实映射 → identity=UNKNOWN 诚实表达）
  - GET /console/vehicles/{id}/activity（operation_id 主轴时间线 + evidence 计数）
- router.go: /console 组（Auth + governance:read）——F1 数据客户端唯一入口
- 验收: 分页确定性（2 页无重复无遗漏）+ Vehicle360 标注 + Activity 主线（PASS）

## E4 — Frontend Readiness Gate ✅ **RELEASED（10/10）**

- 1/2/4/7/8 项从 FAIL → PASS（分页 API / Vehicle360 / Activity 主轴 / grant 重启读回 / console facade）
- **CLOUD CONSOLE PRODUCT DATA INTEGRATION = RELEASED → 允许正式推进前端（F1-F5）**

## 链最终判定（更新）

> **KERI/Entity（可信的"谁"）→ Operation（稳定的"发生了什么"）→ Evidence（可信的"如何证明"）→ Anchor/Settlement → CPDL /console（产品化聚合，不制造真值）——全部真实连通并验收。E4 RELEASED，前端恢复具备后端放行条件。**

## Round 2 提交
5807c054(up102+outbox) → 69b04f59(TASK-09 tests) → 23de46b6(TASK-09 docs) → 419f5956(console.go) → 8bc99321(E2/E3 tests) → b5ce0b1b(E4 RELEASED docs)
