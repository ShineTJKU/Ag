# TASK-09 Governance Auth Persistence（ACCEPTANCE）

## VERDICT: PASS（TestGovernanceAuthzPersisted_RealDB + TestGovernanceGrant_AnchoredReceipt_PromotesActive）

## 用户验收对照
| 要求 | 结果 | 证据 |
|---|---|---|
| POST Authorize → grant_id | PASS | 返回真实 GOV-PUB-<uuid8>（不再是伪造 GRANT-PUB-<unix>） |
| DB 有持久化行 | PASS | governance_authorization_grants 行存在（PENDING_CHAIN/PENDING） |
| 禁止"生成 grant 返回 PENDING_CHAIN DB 什么也没有" | PASS（已消除） | up102 表 + 事务写入 |
| stop process → restart → GET grant_id 同一持久化 grant | PASS | fresh connection 读回同一行；GET /governance/authorizations/{id} 同值 |
| RPC down → PENDING/BLOCKED（绝不 ACTIVE） | PASS | ChainRegistry nil → 保持 PENDING_CHAIN；PENDING_RECEIPT 回执 → 保持 PENDING_CHAIN |
| receipt revert → FAILED/REVERTED | PASS | StatusFailed 回执 → state=FAILED |
| 真实回执 → ACTIVE | PASS | ANCHORED 回执 → ACTIVE + chain_tx_hash + chain_block_number |
| outbox 原子性 | PASS | grant INSERT + audit + outbox 同事务 |
| operation 线程化 | PASS | grant.operation_id = TASK-06 op |

## 变更
- up102.go（表）
- governance_extra.go AuthorizePublisher/AuthorizeVehicle（落库+audit+outbox）
- outbox.go writebackBusinessState SubjectAuthorization（治理授权表回执）
- governance_extra.go GetAuthorization/ListAuthorizations（读真值表）

## 链语义
- 唯一 ACTIVE 路径 = outbox worker pollReceipt 验证 receipt.success + block>0 后的
  writebackBusinessState(ANCHORED)——与 up79 硬锚同类"真实回执才可信"原则
