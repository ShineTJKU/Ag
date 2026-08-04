# 05_state_transition_matrix.md — 身份链上登记状态转换

## gateway_identities.chain_registration_status
| 状态 | 进入条件 | 退出条件 |
|---|---|---|
| PENDING_CHAIN_REGISTRATION | enrollment（chain registry 可用）/ up54 默认 | submitTx 成功（→TX_SUBMITTED）；up54 历史分类（→IDENTITY_REENROLL_REQUIRED）；worker 校验失败（→PERMANENT_FAILED） |
| CHAIN_UNAVAILABLE | enrollment 时 h.ChainRegistry==nil | 无自动退出（需重新 enrollment） |
| TX_SUBMITTED | 真实 raw tx 提交成功（receipt 已返回，含 tx hash） | pollReceipt 成功（→ACTIVE）；revert（→PERMANENT_FAILED） |
| ACTIVE | writebackBusinessState：receipt status≠0x0 且 block>0（唯一入口） | 无（终态；撤销走 REVOKED 语义/治理 RevokeEntity） |
| RETRYABLE_FAILED | 提交错误 / receipt nil（可重试） | 重试成功（→TX_SUBMITTED）；超重试上限（→PERMANENT_FAILED） |
| PERMANENT_FAILED | 校验失败 / 合约不可用 / revert / 重试耗尽 | 无自动退出（需重新 enrollment） |
| IDENTITY_REENROLL_REQUIRED | up54 历史分类（无真实公钥） | 重新 enrollment |

## 关键不变式
- ACTIVE 的唯一入口 = outbox writeback 成功 receipt 路径（outbox.go:577-606）。enrollment 不写 ACTIVE。
- chain_registration_status 与 key_status/status/binding_status/trust_status 同步更新
  （enrollment 显式写；writeback 成功/失败都同步），杜绝"链上失败但认证仍 ACTIVE"。
- 并发：outbox pollPending FOR UPDATE SKIP LOCKED + worker_id 盖章；receipt 幂等写回
  （COALESCE 保留首次 tx_hash）；重复消费不产生双交易（submitTx 前查现有 tx_hash 仅 reconcile）。

## outbox 状态映射
PENDING_SUBMIT → TX_SUBMITTED → PENDING_RECEIPT → ANCHORED | FAILED
                ↘ RETRY_PENDING → PENDING_SUBMIT（≤5 次）
chain_registration_status 映射：ANCHORED→ACTIVE；TX_SUBMITTED/PENDING_RECEIPT→TX_SUBMITTED；
RETRY_PENDING→RETRYABLE_FAILED；FAILED→PERMANENT_FAILED。
