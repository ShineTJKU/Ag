# AEGISDRIVE — BACKEND PRODUCTION REALITY AUDIT (FINAL REPORT)
Mode: STRICT READ-ONLY INDEPENDENT AUDIT | Date: 2026-08-15
AUDIT HEAD = 5e55621f296eee7b8229007ff71e7e792e3378ea (feature/rm2-01b-keri-go)
Scope: apps/cloud-api-go + apps/cloud-workers-go + apps/aegistrust-gateway-go + gateway-cpp (presence) + /console CPDL facade
Companion files: api_inventory.md · business_chain_matrix.md · frontend_dependency_matrix.md · runtime_matrix.md · mock_matrix.md · fake_placeholder_findings.md · git_status.txt · git_log.txt · docker_state.txt · runtime_processes.txt · db_readback.txt · http_smoke.txt · test_results.txt · grep_findings.txt · subagent_*.md

====================================================================
0. THE QUESTION THIS AUDIT ANSWERS
====================================================================
"如果现在 Cloud Console 真实调用这些后端能力，用户看到的是真实系统行为吗？"
答案：**部分是，部分不是。** 读取面（含 CPDL /console/*）绝大多数是真实 DB 查询、诚实空语义、诚实 UNKNOWN/NOT_CONFIGURED；但链上锚定面（Evidence anchor）、部分 OTA 治理 mutation 的鉴权、若干状态/遥测字段（chain_confirmed、peer ids、chain_connected、total_tx、placeholder hashes）、DK status 的 leases 子查询、以及 KERI checkpoint 依赖链，存在 fake/断链/未部署。生产进程（cloud-api、workers、redis、gateway）当前全部未运行，全部数据表为空。

====================================================================
1. AUDIT BASE (frozen)
====================================================================
- AUDIT_BRANCH=feature/rm2-01b-keri-go; AUDIT_HEAD=5e55621f (FRONTEND-F1 acceptance)
- Worktree: 19 worktrees; audit ran in primary checkout; user's uncommitted console-web F1 changes NOT touched
- RUNTIME_STATE: Besu (4 validators+rpc) UP 46min; KERI verifier UP 2h; MinIO UP; rm2-mysql UP (healthy) @33308; local mysqld @3306 unidentified (all dev creds denied); cloud-api/gateway-v2/workers/redis/aegisdrive-mysql EXITED 45h–2d

====================================================================
2. RUNTIME FACTS (all read-only, this round)
====================================================================
- Besu live: chainId=20261209, head≈1491, peers=4. **eth_getCode=0x for ALL registry contract addresses** (manifest deployedAt 2026-08-14 + compiled fallbacks). Only 0x0a379869ec5ae6af8377f55addd4496d1f555cd6 has code (control-state contract, NOT in manifest). Manifest deploy txs NOT FOUND on chain (block 58 has 0 txs). → chain re-deployed/reset WITHOUT registry contracts.
- MySQL aegisdrive_rm2_test: 189 tables, schema_migrations max=104; **working-tree migrations end at 102** (up103/104 + versions 60-63 not in source) → live DB migrated from a different revision (V2X-F12 / OPS-02).
- ALL business tables across ALL databases = 0 rows (vehicles, evidence_events, digital_key_grants, ota_campaigns, v2x_candidates, operations, settlement_record, …). Only config/permission/seed rows (permissions=23, role_permissions=23, users=1, risk rules, etc.) and 1-row test residues (governance_authorization_grants=1, ota_key_grants=1, kel_current_state=2, keri_control_outbox=4–8 PENDING/FAILED from external writer kb05-e3-worker, control_states=1–2 incl. synthetic ELEGACY).
- MinIO: bucket aegisdrive-ota EXISTS but EMPTY (0 objects).
- KERI verifier live @:8600: GET /v1/aids/{aid}/state → DAKO aid = ACTIVE-but-empty keys/event_digest; legacy-row = INVALID_AID.
- cloud-api NOT RUNNING → no live HTTP smoke of cloud-api (NOT_RUN). Formal acceptance tests (8 suites) PASSED on REAL MySQL (project test isolation) — see test_results.txt.

====================================================================
3. TOP FINDINGS (full list in fake_placeholder_findings.md)
====================================================================
CRITICAL (4):
1. EV-01 — Evidence anchor: live Besu has NO registry contract code; anchor-worker promotes ANCHORED on receipt 0x1 + block>0 with NO code-existence guard → records fake ANCHORED (real tx, zero on-chain persistence).
2. EV-02 — POST /evidence/anchor sends tx to ZERO ADDRESS (toAddr never assigned).
3. OTA-F02 — BindTargetECU / ExecuteSimulatedInstall / RegisterReleaseProposal: unauthenticated mutation routes (no JWT, no signature, no identity) — router comment claims handlers self-auth, false.
4. WG-01 — settlement-feedback-worker NEVER deployed → operations can never reach SETTLED/COMPLETED.

HIGH (10): VEH-F02 vehicle forced ACTIVE; VEH-F10 control_states synthetic identity surfaced as AUTHORITATIVE; DK-F1 status leases query broken (live 1054); DK-F2 chain_confirmed:true fabricated; OTA-F01 upload runtime unproven (MinIO empty); OTA-F03 permit/KERI checkpoint blocked; WG-02 no async loop running; WG-03 command PLANNED simulated; WG-04 v2x location SIMULATED in prod; V2X-F12 schema drift (104 vs 102).

MAJOR (30+): see fake_placeholder_findings.md — Vehicle360 missing DK/OTA/V2X blocks; 17 auth-only read endpoints (PII /auth/users); no evidence on DK authz; dual OTA campaign state machines; MARK_RISK fake; reputation empty-hash insert; three evidence writers; fabricated chain telemetry; placeholder on-chain hashes; gateway-v2 simulated execution; 6/10 workers never deployed; dead packages; stale API contract doc; CPDL frontend closure overstated; evidence submit UI dead-wired; etc.

====================================================================
4. CLASSIFICATION TALLY (per capability, 4 major domains + cross)
====================================================================
API COUNT = 162 routes registered (100 GET, 59 POST, 1 PATCH, 2 DELETE) + 129 frontend registry entries (7 PLANNED)
Per-capability classification across all audited capabilities (approx. 120 capability rows):
PRODUCTION_VERIFIED = 3 (RBAC seed mapping; /api/v2 SEC-01 boundary; keri-verifier live relay — plus anchor-worker historical)
PRODUCTION_WIRED = ~95
IMPLEMENTED_NOT_WIRED = 10 (gateway_runtime_states; up72 closed-loop tables; digital_key_lease suppression; settlement tables; ota_settlements/dual_receipts; trustevent guard; dead worker packages; frontend Vehicle360 consumer)
TEST_ONLY = 2 (digitalkeyofflinesvc evaluator; evidence legacy nil-writer fallback)
MOCK_ONLY = 3 (execute-sim ECU; v2x location provider; gateway-v2 execution plane — all honestly labelled SIMULATED)
PLACEHOLDER = 4 (MARK_RISK; legacy candidates/clear; aud-status static snapshot; Besu permissioning POSTs)
PLANNED = 2 (command chain AUD-09/10/11; 7 frontend registry PLANNED endpoints)
BROKEN = 2 (DK status leases leg; Evidence anchor on live chain)
UNKNOWN = 0
BLOCKED_BY_EXTERNAL = 3 (OTA permit/pre-state; offline DK checkpoint; KERI control→chain outbox)

SEVERITY: CRITICAL=4 · HIGH=10 · MAJOR=30 · MINOR=22 · INFO=10

====================================================================
5. DOMAIN VERDICTS
====================================================================
VEHICLE = PARTIAL_REAL (real DB reads/register/enroll; forced-ACTIVE VEH-F02; runtime_states dead VEH-F01; identity hazard VEH-F10; Vehicle360 missing blocks VEH-F09)
DIGITAL KEY = PARTIAL_REAL (ops/offline/reconcile chains real+strong; status BROKEN DK-F1; no evidence on P0-3 authz DK-F5; fabricated chain_confirmed DK-F2)
OTA = PARTIAL_REAL (upload/campaign/task code real; runtime unproven; permit blocked; dual state machines; 3 unauth mutation routes CRITICAL)
V2X = PARTIAL_REAL (ops state machine real; MARK_RISK fake; trust-events gap; location/witness simulated; closed-loop schema-only)
EVIDENCE = PARTIAL_REAL on read (real hash chain, honest reads) / **BROKEN on anchor** (EV-01/02; placeholder hashes EV-06)
SETTLEMENT = BROKEN/NOT_RUN (never deployed; fail-closed honest)
GOVERNANCE = PARTIAL_REAL (grant persistence+outbox+receipt-gated REAL; ACTIVE never observed; Besu grant tx has no target code; permissioning fake)
OPERATIONS = PARTIAL_REAL (canonical 16-state ledger real; 0 rows; settlement leg not running)
AUDIT = PARTIAL_REAL (real writer + unified aggregation; actor defaults SYSTEM; aud-status static snapshot)
CPDL (/console) = PRODUCTION_WIRED + HONEST (real cursor SQL, Vehicle360 blocks, operation_id activity; identity UNKNOWN honest; filter/sort NOT implemented; DK/OTA/V2X blocks absent)
BLOCKCHAIN = LIVE CHAIN, NO REGISTRY CONTRACTS (EV-01) — anchoring capability effectively absent

====================================================================
6. RUNTIME PROOF LIST (§35)
====================================================================
REAL_DB_VERIFIED = MySQL rm2_test schema/reads/migrations; RBAC seed; acceptance tests (8 suites PASS on real MySQL)
REAL_PROCESS_VERIFIED = Besu RPC, KERI verifier, MinIO, rm2-mysql (all live probes)
REAL_PROCESS_VERIFIED (cloud-api/workers) = NOT VERIFIED (processes down; workers only historical logs)
REAL_MINIO_VERIFIED = NOT VERIFIED (bucket empty — code real, objects absent)
REAL_BESU_VERIFIED (contracts) = **FAIL** (no code at registry addresses; manifest stale)
REAL_BESU_VERIFIED (anchor txs) = historical only (prior chain, receipts null after reset)
REAL_KERI_DEPENDENCY_VERIFIED = verifier live + relay fail-closed verified (test PASS); KERI→chain outbox FAILED (external writer)
RESTART_VERIFIED = MySQL persistence (schema+rows); grant read-back test PASS; JWT revocation NOT persisted (MINOR)

====================================================================
7. FIVE QUESTIONS (Q1–Q5)
====================================================================
Q1. 哪些 API"看起来有、实际不是真生产实现"？
- /evidence/anchor → 发往零地址（EV-02）；batch anchor → 链上无合约，anchor-worker 会记伪 ANCHORED（EV-01）
- /digital-key/status 的 leases 子聚合 → 查询列不存在，live 1054 被吞（DK-F1）
- /gateways/{id}/runtime → 表无写入者，恒 404（VEH-F01）
- /besu/permissioning/nodes/propose-add|remove → 无鉴权假成功 no-op（GOV-AUTHZ-04）
- /chain/contracts, /chain/peers, /besu/peers, /besu/metrics/summary → 硬编码/编造字段（EV-05）
- /evidence/status → chain_connected 硬编码 true（EV-04）；gateway profile → chain_confirmed:true 硬编码（DK-F2）
- /ota/ecus/bind-target, /ota/ecus/execute-sim, /ota/oem/release-proposals → 零鉴权 mutation（OTA-F02）
- /audit/aud-status → 静态快照（AUD-01）；/v2x/ops/candidates/{id}/action MARK_RISK → 只写审计不改状态（V2X-F01）
- /ota/campaigns/{id}/actions START → 与 /start 双状态机冲突，RUNNING 无法 key-grant（OTA-F04）
- frontend "提交测试事件"（EvidenceView）→ 必 401（FS-02）；DigitalKeyView "Create Request" → 绿色成功 toast 但未实现（FS-06）

Q2. 哪些只有 unit/mock/integration，没有 real runtime acceptance？
- 几乎所有 cloud-api 能力（进程未运行）——只有 CPDL E23、DK status、gov auth、opthread、RBAC、SEC-01、KERI-02 的集成测试在真实 MySQL 上 PASS
- OTA upload（MinIO 空）、evidence anchor（Besu 无合约）、settlement（从未部署）、6/10 workers（从未运行）、gateway-v2（SQLite+simulated，2 天前跑过）、projection-worker（从未运行）
- 历史证据：anchor-worker 在 45h 前的旧链上有真实 tx+ANCHORED 日志（WG-06），当前链不可复现

Q3. 哪些 API 返回成功但副作用未发生/无法证明？
- /besu/permissioning propose-add/remove → 假"proposed"（GOV-AUTHZ-04）
- /evidence/anchor → 零地址 tx "成功"（EV-02）；batch anchor → 无合约代码仍可 ANCHORED（EV-01）
- gateway profile → chain_confirmed:true 但从未链上确认（DK-F2）；valid_until 30 天假值（DK-F3）
- /v2x/ops/candidates/{id}/action MARK_RISK → 成功但 risk_level 未写（V2X-F01）
- /ota/oem/release-proposals、/ota/ecus/bind-target、/ota/ecus/execute-sim → 匿名成功写入（OTA-F02）
- /digital-key/status → 成功但 leases 恒空（DK-F1）；/evidence/status → chain_connected 恒 true（EV-04）
- reputation event → 成功但 evidence 行 payload_hash 为空、不可 merkle（V2X-F06）
- 多处审计写失败被吞（OTA-F08）、evidence 写失败被吞（V2X-F07）

Q4. F2/F3/F4/F5 分别可依赖哪些真实后端能力？
- F2：/console/vehicles（分页）、/console/vehicles/{id}（vehicle/binding/governance_grants/ops 块）、/console/vehicles/{id}/activity（operation_id 主线）、/fleet/*（真实 SQL）→ 可用，空/UNKNOWN 语义诚实。不可依赖：identity 块（数据危害 VEH-F10）、gateway runtime（404）、Vehicle360 的 DK/OTA/V2X/reputation 块（不存在）
- F3：/audit/unified（真实 4 源聚合）、/audit/user-operations、/evidence/* 读（真实）、/operations/{id}（真实）→ 可用。不可依赖：evidence anchor（EV-01/02）、前端提交证据（FS-02）
- F4：/ota/campaigns* + ops-detail/tasks（真实 ota_install_tasks）、releases 读、precheck（诚实 NOT_CHECKED）→ 可用（空语义）。不可依赖：permit/issue（KERI 阻塞）、actions START（F-04）、upload 运行时证明（MinIO 空）、三个无鉴权路由（必须禁用/修复）
- F5：/system/ops/health-matrix（诚实 NOT_CONFIGURED）、/runtime/matrix（自检 PASS 除外）、/fleet/status（语义标注）、/audit/aud-status（诚实静态）→ 可用。不可依赖：/chain/contracts（无合约）、/evidence/status chain_connected、/besu/* 指标（编造）、/digital-key/status leases

Q5. 继续大规模前端开发前必须先修的后端问题？
P0（阻断）：(1) 链上部署注册表合约或显式 fail-closed 锚定（EV-01/02）；(2) 三个无鉴权 OTA mutation 路由加鉴权或下线（OTA-F02）；(3) settlement-feedback-worker 部署（WG-01）；(4) DK status 1054 修复（DK-F1）；(5) gateway profile 移除 chain_confirmed/假过期（DK-F2/F3）
P1（高优先）：(6) vehicle 强制 ACTIVE 改为 receipt 驱动（VEH-F02）；(7) control_states 合成行清理+读取时校验（VEH-F10）；(8) OTA 双状态机统一（OTA-F04）；(9) MARK_RISK 真写 risk_level 或移除（V2X-F01）；(10) 17 个 Auth-only 读端点补 RBAC（GOV-AUTHZ-02）；(11) reputation evidence 走 PostEvent（V2X-F06）；(12) anchor 占位 hash 真值化（EV-06）；(13) migrations 漂移对齐（V2X-F12）
P2：Vehicle360 补 DK/OTA/V2X 块、trust-events 写入补齐、audit actor 语义、文档更新（api_interface_registry/capabilities.yaml）

====================================================================
8. FINAL SUMMARY (§37 format)
====================================================================
AUDIT HEAD = 5e55621f296eee7b8229007ff71e7e792e3378ea
WORKTREE = primary checkout (19 worktrees exist); user F1 frontend changes untouched
API COUNT = 162 routes (100 GET / 59 POST / 1 PATCH / 2 DELETE) + 129 frontend registry entries (7 PLANNED)
PRODUCTION_VERIFIED = 3 (RBAC seed; /api/v2 SEC-01; keri-verifier relay; anchor-worker historical)
PRODUCTION_WIRED = ~95
IMPLEMENTED_NOT_WIRED = 10
TEST_ONLY = 2
MOCK_ONLY = 3 (all honestly-labelled SIMULATED)
PLACEHOLDER = 4
PLANNED = 2
BROKEN = 2
UNKNOWN = 0
CRITICAL = 4 | HIGH = 10 | MAJOR = 30 | MINOR = 22 | INFO = 10

VEHICLE = PARTIAL_REAL
DIGITAL KEY = PARTIAL_REAL
OTA = PARTIAL_REAL
V2X = PARTIAL_REAL
EVIDENCE = READ REAL / ANCHOR BROKEN
SETTLEMENT = BROKEN (never deployed)
GOVERNANCE = PARTIAL_REAL
OPERATIONS = PARTIAL_REAL
AUDIT = PARTIAL_REAL
CPDL = PRODUCTION_WIRED + HONEST

F2 FRONTEND = PARTIAL
F3 FRONTEND = PARTIAL
F4 FRONTEND = PARTIAL
F5 FRONTEND = PARTIAL

REAL_DB = VERIFIED (schema/reads/tests) — data empty
REAL_PROCESS = VERIFIED for Besu/KERI/MinIO/mysql; NOT for cloud-api/workers (down)
REAL_MINIO = NOT VERIFIED (bucket empty)
REAL_BESU = CHAIN LIVE but REGISTRY CONTRACTS ABSENT (anchoring broken)
RESTART = DB persistence verified; service restart not tested

====================================================================
9. FINAL VERDICT (§38)
====================================================================
**BACKEND_PARTIALLY_REAL**

理由：代码层的生产接线质量高（几乎无内存仓库、无假 repository、无 TODO；PostEvent/outbox/CPDL/auth 均为真实实现，诚实空语义与 UNKNOWN/NOT_CONFIGURED 纪律贯彻，fail-closed 门控普遍），但"用户调用后真实世界发生什么"目前只能部分成立：
- 读取面：真实（空数据 → 空/UNKNOWN，诚实）。
- 变更面：部分真实（真实落库+审计+证据），但链上最终性不可证明（无合约）、settlement 不存在、KERI checkpoint 链断裂、多处字段编造、3 条无鉴权 mutation 路由、DK status 断。
- 运行时：cloud-api/workers/redis/gateway 全部未运行，任何 PRODUCTION_VERIFIED 都不可达成。

→ 不能判 BACKEND_PRODUCT_READY；因大量能力是真实接线且读取面诚实，也不是 BACKEND_NOT_PRODUCT_READY（代码可用、欠 runtime/链上/部署验证）。前端 F2-F5 可在"诚实空语义 + UNKNOWN 渲染 + 禁用已知 BROKEN/PLACEHOLDER 操作"约束下推进，但必须先处理 Q5 的 P0/P1 列表，否则页面会把 fake 状态当真实。

====================================================================
10. MOST IMPORTANT PRINCIPLE CHECK
====================================================================
- "我调用它以后，真实世界里到底发生了什么？" → 读取：真实 DB；锚定：链上无合约（伪 ANCHORED）；mutation：多数真实落库，3 条匿名可写；状态：ACTIVE 由 receipt 门控（诚实），但 vehicle 强制 ACTIVE 与 chain_confirmed 例外。
- "PASS 用的是 mock、real DB、real process 还是 real external？" → 本轮 8 套验收测试在 REAL MySQL 上 PASS；Besu 链真实但无合约；MinIO 空；KERI verifier 真实。
- "谁有权把它变成 ACTIVE，依据是什么，是否持久化，是否经过外部最终性，重启后能否证明？" → 治理授权：receipt 门控+持久化+测试证明（但链上无合约 → REAL_BESU 未证明）；vehicle：强制 ACTIVE（依据缺失，VEH-F02）；DK/OTA 状态：服务器权威（真实表），部分编造（chain_confirmed）。

END OF AUDIT (read-only; no fixes applied; no commit made).
