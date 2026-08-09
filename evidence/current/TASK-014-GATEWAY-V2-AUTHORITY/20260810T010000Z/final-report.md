# Acceptance report

| Gate | Result | Evidence |
|---|---|---|
| Cloud RM2 snapshot/decision → signed permit | PASS | `PermitIssuer` test maps refs, policy, reason root and signs P-256 permit |
| Gateway actor signature + permit signature | PASS | service ingress and authority tests |
| Operation/actor/vehicle/gateway/domain/action/resource binding | PASS | `ErrPermitBinding` matrix |
| key-state sequence / capability epoch | PASS | stale sequence and propagation tests; fixed-zero guard |
| KERI control state | PASS | ACTIVE path and missing/non-2xx fail-closed tests |
| expiry / future timestamp | PASS | permit validation and AuthorityRuntime future-issued test |
| replay / durable consumption | PASS | SQLite unique permit/operation journal and replay test |
| production caller | PASS | Gateway service calls `VerifyAndConsume`; Cloud issuer is the only minting path |

No ALLOW path exists when control state is unavailable or rejected. The old Gateway
tree is unchanged by this task.
