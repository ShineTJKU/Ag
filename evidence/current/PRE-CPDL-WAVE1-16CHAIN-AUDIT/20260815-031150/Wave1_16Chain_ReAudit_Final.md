# Wave-1 16 链独立复审（PRE-CPDL-WAVE1-16CHAIN-AUDIT）
- 日期: 2026-08-15 ｜ 基线: 95b853f9 + RM2（ec406362 之前的工作树真值）
- 性质: 只读复审（A2）。对照 Phase-1（a277159a）逐链复核 Wave-1 修复效果。
- 硬门: **BROKEN_LOOP = 0** ✅（Phase-1 唯一 BROKEN 链 B 已 CLOSED）

| 链 | 名称 | Phase-1 | Wave-1 复审 | 依据（当前 HEAD FILE:LINE） |
|---|---|---|---|---|
| A | Vehicle / Gateway Binding | CLOSED | **CLOSED** | 未改；已知非阻塞债（成功路径无 audit/evidence、revoke 回执不落库） |
| B | KERI Identity / Control State | BROKEN 🔴 | **CLOSED** ✅ | E1-R3b 11/11 + FI 3/3；router.go:363-381 认证；api_v2_projection.go 完整 envelope；keri/api.go 验证→KEL→sink；V2GetGovernance 读回（api_v2_projection.go:212-230）；K11 restart/rebuild |
| C | DK Online Authorization | PARTIAL | **PARTIAL**（安全门已修） | RBAC digital-key:operate（router.go:140,296,298）+ audit RecordInTx（digital_key_authorizations.go:132,330）；证据直插 payload_hash 仍在（digitalkeyopssvc/service.go:869）→ TASK-07 |
| D | DK Offline Lease | PARTIAL | **PARTIAL** | 未改；reconcile 闭环完整，issue 无 evidence/audit → 后续 |
| E | DK Revoke | PARTIAL | **PARTIAL**（安全门已修） | RBAC digital-key:revoke（router.go:142,302）；authorization revoke 无 evidence → TASK-07 |
| F | OTA Release Upload | PARTIAL | **PARTIAL**（安全门已修） | RBAC ota:upload/publish/anchor（router.go:148-155）；上传有 audit 无 evidence → 后续 |
| G | OTA Campaign / Install | CLOSED | **CLOSED** | 未改；RBAC ota:manage 覆盖（router.go:167-171） |
| H | V2X Candidate / Decision | PARTIAL | **PARTIAL** | 未改；candidates evidence_id/anchor 不回写（v2xopssvc/service.go:208,253,281 仅 support/status/expire）；EXPORT_EVIDENCE（v2x_ops.go:152-163）→ TASK-08 |
| I | V2X Reputation | CLOSED | **CLOSED** | 未改 |
| J | Reputation / Governance | CLOSED | **CLOSED** | 未改 |
| K | Evidence Ingest | CLOSED | **CLOSED** | 未改 |
| L | Evidence / Merkle / Anchor | CLOSED | **CLOSED** | 未改；verify-integrity 链视图 OnChainChecked 债务保留 |
| M | Settlement | CLOSED | **CLOSED** | 未改；canAdvance 9 vs 16 双轨债务 → TASK-05 |
| N | Operations Ledger | PARTIAL | **PARTIAL**（安全门已修） | /api/v2 全组认证 + 权限（router.go:363-381）；DK 在线仍不建 operations 行 → TASK-06 |
| O | Operator Audit | PARTIAL | **PARTIAL→接近 CLOSED**（actor 已修） | actor_id/username/type 恒填充（operator_audit_helpers.go:7-36；up100.go:24-26）；TestAuditActor 4/4；DK 离线双路径零审计债 → 后续 |
| P | Blockchain Governance / Registry | PARTIAL | **PARTIAL**（安全门已修） | RBAC governance:write（router.go:236-237）；Authorize* 仍伪造 grant 零持久化（governance_extra.go:559,576,634,651）→ TASK-09 |

**统计: CLOSED = 8（A/B/G/I/J/K/L/M）+ O 接近 CLOSED ｜ PARTIAL = 8（C/D/E/F/H/N/O/P，均安全门已修）｜ BROKEN = 0**

## Wave-1 四项修复逐一实证

1. **B KERI**: Trigger（POST /api/v2/control/events, router.go:366 identity:control）
   → Auth（SEC-01 全组认证）→ envelope（canonical/keriwire.go）→ verifier
   → 真实 KERI 验证 → durable KEL（durable.go）→ sink 派生 control state
   → governance projection（materializer）→ 读回（V2GetGovernance）→ restart/rebuild（K11）
   = E1-R3b 全部实证 PASS（详见 evidence/current/PRE-CPDL-KERI-02-E1/R3b-*/）
2. **/api/v2 安全边界**: router.go:363-381 全组 middleware.Auth + 权限；TestV2SecurityBoundary 5/5
3. **RBAC**: router.go 全路由 RequirePermission（digital-key/ota/v2x/evidence/governance/audit/operations）；TestRBACPermission 4/4
4. **Operator Actor**: operator_audit_helpers.go + up100.go（actor_type 列）；TestAuditActor 4/4

## 已知 PARTIAL 债务（不阻塞 Wave-1 Freeze；Wave-2 修复）
- C/E: DK evidence 直插（TASK-07）；E authorization revoke 无 evidence（TASK-07）
- H: V2X candidate↔evidence 回写（TASK-08）
- P: Authorize* 持久化（TASK-09）
- N: DK 在线 operation 线程化（TASK-06）
- M: 状态机双轨（TASK-05）
- D/F: issue/upload 无 evidence（后续）
- A: 成功路径 audit/evidence 债（后续）
- L: OnChainChecked 链视图注入（后续）
