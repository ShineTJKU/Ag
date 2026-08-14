# TASK: PRE-CPDL-GOVAUTH-09 — Governance Authorization Persistence

## 状态
| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED（用户 2026-08-15 长任务流 C3） |
| implementation_status | COMPLETE（up102 + Authorize 落库 + outbox 回执） |
| validation_status | PENDING（测试运行中） |
| integration_status | PENDING |
| acceptance_status | PENDING |

## 1. Problem
AuthorizePublisher/AuthorizeVehicle 返回伪造 GRANT-PUB-/GRANT-VEH- id + PENDING_CHAIN，
DB 零持久化（Phase-1 2.6）。GET /governance/authorizations/{id} 只读 ota_key_grants。

## 2. 实现
- up102: governance_authorization_grants（grant_id/subject_type/subject_id/domain/state/
  chain_status/chain_tx_hash/chain_block_number/granted_by/granted_at/expires_at/
  operation_id/revoked_*/created/updated）
- AuthorizePublisher/Vehicle: DB 事务 = INSERT grant(PENDING_CHAIN) + RecordChainInTx audit
  + outbox.SubjectAuthorization 入队（原子）→ 返回真实 grant_id + operation_id
- outbox writebackBusinessState SubjectAuthorization: ANCHORED → ACTIVE+tx+block；
  FAILED → FAILED；其余保持 PENDING_CHAIN
- GetAuthorization/ListAuthorizations 读 governance_authorization_grants

## 3. 验收（用户规格）
- POST → grant_id；restart；GET grant_id → 同一持久化 grant ✅（测试）
- RPC down → PENDING/BLOCKED；receipt revert → FAILED；绝不 ACTIVE ✅（测试）
