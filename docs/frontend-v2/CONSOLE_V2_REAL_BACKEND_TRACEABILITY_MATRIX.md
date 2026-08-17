# Console V2 real-backend traceability matrix

M9 records the production-shaped binding used by the V2 candidate. The
matrix separates endpoint reachability from authenticated business access:
the local Cloud API was reachable during acceptance, while protected domains
returned `401` without an existing operator session. No fixture data was used
in this matrix.

| Surface | Client route | Visible facts | Truth boundary | M9 observation |
| --- | --- | --- | --- | --- |
| Overview | `/api/v1/system/topology`, `/api/v1/system/health`, `/api/v1/fleet/live-status`, `/api/v1/evidence/status`, `/api/v1/runtime/matrix` | topology/fleet/evidence/runtime fields when returned | partial source becomes `UNKNOWN`; no node without lat/lng | public chain subfacts reachable; protected product fields degraded without JWT |
| Vehicles | `/console/vehicles?limit=20` | `vehicle_id`, model, owner, binding, summary, authority, freshness | record presence = `REGISTERED`; binding stays separate; no GPS means no markers | `401` without session; page shows `UNAVAILABLE`, no rows or pseudo-coordinates |
| Vehicle360 | `/console/vehicles/{id}`, `/console/vehicles/{id}/activity` | CPDL identity/binding and operation_id activity | `REGISTERED ≠ BOUND ≠ AVAILABLE ≠ AUTHORIZED`; missing blocks stay `UNKNOWN` | protected route is read-only and fails closed without JWT |
| Tasks | `/console/vehicles?limit=20` + `/console/vehicles/{id}/activity` | bounded CPDL activity projected to UI lifecycle | raw status retained; lifecycle is `DERIVED`; no global operation list | `401` without session; no board rows invented |
| Operation360 | `/api/v2/operations/{operation_id}/audit-bundle` | operation, stages, chain, governance fields | tx hash alone is not `ANCHORED`; detail is read-only | `401` without session; deep link stays unavailable |
| Monitoring | `/api/v1/runtime/matrix`, `/api/v1/fleet/status`, `/api/v1/fleet/topology` | current probes, fleet aggregate, topology facts | no history chart when no time-series API exists | `401` without session; no fake health or history |
| Security Operations | `/api/v1/fleet/security-stream` | recent security events and backend risk/result fields | no incident ledger, risk score, or response success without a contract | `401` without session; incident ledger remains `NOT_AVAILABLE` |
| Evidence | `/api/v1/evidence/status`, `/api/v1/evidence/events`, `/api/v1/evidence/batches`, `/api/v1/evidence/pending` | event/batch status and receipt fields | `ANCHORED` requires tx hash + positive block; proof/settlement stay unavailable without linkage | `401` without session; no fake proof or anchor |
| Chain / Network | `/api/v1/chain/status`, `/api/v1/chain/block/latest`, `/api/v1/besu/network`, `/api/v1/chain/peers`, `/api/v1/besu/validators`, `/api/v1/chain/contracts` | chain ID, latest block, QBFT, validator rows, peer count, contract code rows | peer count ≠ peer identities; latest block ≠ throughput history; no topology geometry | real browser data PASS: chain `20261209`, QBFT, latest block observed, 4 validators, peer count 4 |

## Session boundary

`V2ApiClient` forwards the accepted `aegisdrive_3d_token` bearer session when
present and always uses `credentials: include`. It does not mint, refresh,
or infer a token. A `401`/`403` therefore remains a failed authenticated
binding; it cannot activate `?fixture=1` or make a green state.

## Fixture boundary

`?fixture=1` is development-only and is not part of M9 primary acceptance.
Production route construction strips fixture context, and API errors never
fall back to fixture rows.
