# CPDL-0 权威矩阵（E1）

| 产品域 | AUTHORITY | DERIVED/AGGREGATED | 状态 |
|---|---|---|---|
| KERI Identity | kel_current_state（kel_*） | control_states → governance_subject_projection | ✅ CLOSED（E1-R3b） |
| DK 状态 | digital_key_grants + digital_key_requests.operation_id | /digital-key/status 聚合（TASK-10） | ✅ |
| DK 证据 | evidence_events（PostEvent 链） | batch/merkle/anchor | ✅（TASK-07） |
| V2X Candidate | v2x_candidates + evidence_id 回写 | EXPORT_EVIDENCE | ✅（TASK-08） |
| Operation | operations（canonical lifecycle TASK-05） | GET /operations/{id} + audit bundle | ✅ |
| OTA | ota_releases/campaigns/tasks | ops-detail | ✅ CLOSED |
| Settlement | settlement_record（up79 硬锚） | — | ✅ CLOSED |
| Governance grant | **零持久化（TASK-09 未做）** | — | 🔴 PARTIAL → E4 第 7 项 FAIL |
| Reputation | reputation_events | reputation API | ✅ |
