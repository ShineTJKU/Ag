# AegisDrive 后端真实业务链全景审计（Phase 1）—— 主代理部分：OTA / Reputation

- 日期: 2026-08-14
- 性质: 只读调查（不设计 CPDL、不新增 API、不修改代码）
- 模板: 24 字段统一模板（见头部说明）
- 证据约定: 全部带 FILE:LINE；证据不全标 NOT_FOUND/UNKNOWN
- 说明: 本文件为主代理负责的链（F/G/J），其余 13 条链由并行子代理取证后合并

---

## 统一模板（24 字段）

1. Trigger/Entry 2. Actor 3. Subject 4. Input API 5. Authentication
6. Authorization/Policy Gates 7. Main Service 8. Worker 9. State Machine
10. Storage Tables 11. Decision Result 12. reason_code
13. Operation Record 14. Trust/Reputation Effect 15. Evidence Generation
16. Merkle/Batch 17. Blockchain Anchor 18. Settlement 19. Operator Audit
20. Read APIs 21. Correlation Keys 22. Failure Paths 23. Production Wiring
24. Closed-loop Verdict（CLOSED_LOOP 必须满足: Trigger→production API→handler/service/worker→persistent state→result→evidence/audit where required→read-back API）

---

## 链 F：OTA Release Upload

| # | 项 | 证据 |
|---|---|---|
| 1 | Trigger/Entry | 管理员上传固件包（multipart POST） |
| 2 | Actor | 运维管理员（publisher 前缀 OTA_PUBLISHER_） |
| 3 | Subject | firmware_release（release_id） |
| 4 | Input API | `POST /api/v1/ota/releases/upload`（router.go:146）→ UploadRelease（handlers/ota.go:27-137） |
| 5 | Authentication | JWT Auth 组（router.go:99-100） |
| 6 | Authorization/Policy Gates | 无 RequirePermission（仅 JWT）；请求级 GatewaySignature 中间件（router.go:85 用于 gateway 面） |
| 7 | Main Service | otasvc.UploadRelease（internal/application/otasvc/service.go） |
| 8 | Worker | 无（同步 HTTP 处理） |
| 9 | State Machine | firmware_releases.status: UPLOADED（service.go:225-266） |
| 10 | Storage Tables | firmware_releases + firmware_chunks + ota_encryption_metadata + MinIO |
| 11 | Decision Result | release 对象 + chunk_count + encryption_mode（ota.go:125-134） |
| 12 | reason_code | release.uploaded（audit 动作名，非风险码） |
| 13 | Operation Record | 无 operations 表行（无 operation_id） |
| 14 | Trust/Reputation Effect | 无 |
| 15 | Evidence Generation | 无 evidence_events（upload 本身不生成证据） |
| 16 | Merkle/Batch | Merkle root 服务端计算（service.go:153-169），chunks 带 hash |
| 17 | Blockchain Anchor | 无（上传不锚定；发布后 anchor 步骤才锚） |
| 18 | Settlement | 无 |
| 19 | Operator Audit | ✅ operator_audit_logs（service.go:297-300 release.uploaded；handler 另有 governance audit :123） |
| 20 | Read APIs | GET /ota/releases、GET /ota/releases/{id}、GET /ota/releases/{id}/chunks |
| 21 | Correlation Keys | release_id（→ later campaign_id） |
| 22 | Failure Paths | 重复 release_id→409 CONFLICT（ota.go:85）；multipart 解析失败→400 |
| 23 | Production Wiring | ✅ compose:cloud-api + MinIO |
| 24 | Closed-loop Verdict | **PARTIAL_LOOP**（上传有 audit 无 evidence；证据链在 publish/anchor 才建立） |

---

## 链 G：OTA Campaign / Install

| # | 项 | 证据 |
|---|---|---|
| 1 | Trigger/Entry | 创建 campaign（选目标车辆）→ 启动 → 每车安装 |
| 2 | Actor | 运维管理员 |
| 3 | Subject | campaign_id + vehicle_id（每车一 task） |
| 4 | Input API | `POST /api/v1/ota/campaigns`（router.go:164）CreateCampaign（ota_extra.go:410）；`POST /ota/campaigns/precheck`（router.go:267）PrecheckCampaign；`POST /ota/campaigns/{id}/actions`（router.go:280）PostCampaignAction（ops_aggregation.go:158）；`GET /ota/campaigns/{id}/tasks`（router.go:274）ListCampaignTasks（ops_aggregation.go:111） |
| 5 | Authentication | JWT Auth 组 |
| 6 | Authorization/Policy Gates | 无 RequirePermission（campaign actions）；发布/撤销 release 有 ota:publish/ota:revoke（router.go:150-151） |
| 7 | Main Service | otasvc.CreateCampaign + otainstalltaskssvc（ApplyAction/ListTasks/GetOpsDetail） |
| 8 | Worker | ota-worker（internal/ota/acceptgate.go:536、firststepgate.go:192 持久化单车门判定） |
| 9 | State Machine | campaign: CREATED→RUNNING→PAUSED→REVOKED/COMPLETED（applyCampaignStateTransition service.go:596-613）；task: PENDING→PRECHECKING→READY→RUNNING→INSTALL_SUCCESS/INSTALL_FAILED/SKIPPED/REVOKED（service.go:37-46） |
| 10 | Storage Tables | ota_campaigns + ota_install_tasks + ota_worker_results |
| 11 | Decision Result | 每车 status + reason_code + evidence_id + anchor（service.go:164-191） |
| 12 | reason_code | ACCEPT_OK/GATEWAY_ACCEPT_DENIED/RECEIPT_MISMATCH（ota/acceptgate.go:520-525）；gateway 结果 ALLOW/DENY→INSTALL_SUCCESS/FAILED（evidence.go:879-903） |
| 13 | Operation Record | 无独立 operations 行（campaign 维度） |
| 14 | Trust/Reputation Effect | 无直接 reputation 变化（OTA 安装不扣分） |
| 15 | Evidence Generation | ✅ gateway 上报 POST /evidence/events（gateway 签名）→ applyGatewayEvidenceSideEffects（handlers/evidence.go:138-199）→ UpdateFromGatewayInstallResult（:867-921）写 evidence_id 到 task |
| 16 | Merkle/Batch | ✅ 证据进 evidence_batches（evidence worker 批处理） |
| 17 | Blockchain Anchor | ✅ task.anchor_status/tx_hash/block_number（service.go:168） |
| 18 | Settlement | 无 settlement_record（OTA 链到 evidence 锚定为止） |
| 19 | Operator Audit | ✅ 每个 action 写 audit（service.go:727-735 campaign.*）；release.published/anchored |
| 20 | Read APIs | GET /ota/campaigns、/ota/campaigns/{id}、/ota/campaigns/{id}/ops-detail、/ota/campaigns/{id}/tasks |
| 21 | Correlation Keys | campaign_id → release_id → vehicle_id → task_id → evidence_id → batch_id → tx_hash |
| 22 | Failure Paths | 无 ACTIVE binding 车辆跳过 task（ota_extra.go:491-497）；INSTALL_FAILED→RETRY_FAILED 只作用于失败任务（service.go:643-698）；CLOSE 需全终态 |
| 23 | Production Wiring | ✅ compose:cloud-api + cloud-ota-worker |
| 24 | Closed-loop Verdict | **CLOSED_LOOP**（Trigger→API→handler→tasks 状态→evidence→anchor→read-back /tasks 全链） |

---

## 链 J：Reputation / Governance Change

| # | 项 | 证据 |
|---|---|---|
| 1 | Trigger/Entry | 业务事件（V2X 裁决/DK 异常/人工 apply）→ 声誉变化 |
| 2 | Actor | V2X worker / DK worker / 管理员（ApplyGovernanceReputationEvent） |
| 3 | Subject | subject_id（vehicle/gateway/publisher/v2x source/operator） |
| 4 | Input API | `POST /api/v1/governance/ops/reputation/{subject_id}/event`（router.go:326）ApplyGovernanceReputationEvent（governance_reputation.go）；`GET /governance/ops/reputation/{id}`（router.go:323）；`GET /governance/ops/reputation-events`（router.go:324）；`POST /governance/ops/reputation/{id}/checkpoint`（router.go:325） |
| 5 | Authentication | JWT Auth 组 |
| 6 | Authorization/Policy Gates | 无 RequirePermission |
| 7 | Main Service | reputationsvc（ApplyReputationEvent service.go:178-363 / GetReputation :367-398 / ListReputationEvents :401-467 / CreateCheckpoint） |
| 8 | Worker | V2X worker（authorityruntime/v2x.go:91-155 分数/状态计算）+ DK worker（REPUTATION 任务 digitalkey/worker.go:669-775） |
| 9 | State Machine | service_status: BANNED(≤0)/ISOLATED(<20)/LIMITED(<40)/ACTIVE_WITH_MONITORING(<70)/ACTIVE(≥70)（service.go:5-7）；trust_level 同构 |
| 10 | Storage Tables | entity_reputation（migrations.go:1123-1137）+ reputation_events（migrations.go:1142-1171，含 idempotency_key UNIQUE 防重扣） |
| 11 | Decision Result | ReputationState（score/trust_level/service_status/risk_level/last_event_id/last_reason_code/version，service.go:110-123） |
| 12 | reason_code | REPUTATION_EVENT_APPLIED + 业务码（V2X SPOOFING_DETECTED/FALSE_REPORT 等） |
| 13 | Operation Record | 无 operations 行 |
| 14 | Trust/Reputation Effect | 本链即声誉本身（score 变化） |
| 15 | Evidence Generation | ✅ best-effort evidence_events（service.go:312-319，payload 内嵌 score_before/after/reason_code） |
| 16 | Merkle/Batch | 证据可进 batch（经 evidence worker） |
| 17 | Blockchain Anchor | ✅ reputation_events.anchor_status/tx_hash/block_number（service.go:457-463 ANCHORED 诚实降级） |
| 18 | Settlement | 无 settlement_record |
| 19 | Operator Audit | ✅ writeOperatorAudit（governance_reputation.go:111/210 governance.reputation.checkpoint/event_applied） |
| 20 | Read APIs | GET /governance/ops/reputation/{id}、/governance/ops/reputation-events、/governance/ops/reputation-checkpoints/{id} |
| 21 | Correlation Keys | subject_id → reputation_event_id → evidence_id → batch_id → tx_hash |
| 22 | Failure Paths | 幂等键冲突（重放拒绝）；table missing→ErrTableMissing |
| 23 | Production Wiring | ✅ compose:cloud-api（V2X/DK worker 触发） |
| 24 | Closed-loop Verdict | **CLOSED_LOOP**（事件→reputation 状态→reputation_events 不可变链→evidence→锚定→read-back reputation-events） |

---

*主代理部分完成（F/G/J）。其余链（A/B/C/D/E/H/I/K/L/M/N/O/P）由并行子代理取证，合并后输出完整报告。*
