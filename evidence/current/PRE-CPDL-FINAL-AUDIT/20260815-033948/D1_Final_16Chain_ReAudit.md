# PRE-CPDL 最终 16 链复审（D1，TASK-05..10 后）

- 日期: 2026-08-15 ｜ 基于 A2 复审 + Wave-2（TASK-05/06/07/08/10）实际结果
- 硬门: **BROKEN_LOOP = 0** ✅（维持）

| 链 | A2 判定 | Wave-2 后 | 依据 |
|---|---|---|---|
| A Vehicle/Binding | CLOSED | CLOSED（债保留） | 未改 |
| B KERI | CLOSED | **CLOSED** | E1-R3b 11/11 + FI 3/3 |
| C DK Online Authz | PARTIAL | **PARTIAL→改善**（RBAC+TASK-06 op 线程+TASK-07 证据入链） | digital_key_requests.operation_id；evidence 链哈希；grant anchor 读回仍待 |
| D DK Offline Lease | PARTIAL | PARTIAL | 未改（reconcile 闭环完整，issue evidence 债） |
| E DK Revoke | PARTIAL | **PARTIAL→改善**（op+证据入链） | TASK-06 revoke op + TASK-07 GRANT_REVOKED 证据链 |
| F OTA Upload | PARTIAL | PARTIAL | 未改（audit 有 evidence 无，债） |
| G OTA Campaign | CLOSED | CLOSED | 未改 |
| H V2X Candidate | PARTIAL | **PARTIAL→改善**（evidence_id 回写） | TASK-08: candidate.evidence_id 真实 + EXPORT 真实 id；anchor worker 接入仍待 |
| I V2X Reputation | CLOSED | CLOSED | 未改 |
| J Reputation/Gov | CLOSED | CLOSED | 未改 |
| K Evidence Ingest | CLOSED | CLOSED | 未改 |
| L Merkle/Anchor | CLOSED | CLOSED | 未改 |
| M Settlement | CLOSED | CLOSED | TASK-05 状态机已收敛（canAdvance 双轨消除） |
| N Operations | PARTIAL | **PARTIAL→改善** | TASK-06 DK 在线建 op；/api/v2 认证（SEC-01） |
| O Operator Audit | PARTIAL | **接近 CLOSED** | AUDIT-04 actor 恒填充 + TASK-06 audit 关联 op；离线双路径审计债 |
| P Governance | PARTIAL | PARTIAL | Authorize* 零持久化（**TASK-09 未做**，债务显式保留） |

## 结论
- BROKEN = 0；无 CPDL authority source 来自 BROKEN 链
- TASK-09（Governance Auth Persistence）未实施 → P 链保持 PARTIAL，诚实记录
- C/H/E 已从"接线断裂"变为"真值完整、仅缺锚定终局"，不污染 CPDL
