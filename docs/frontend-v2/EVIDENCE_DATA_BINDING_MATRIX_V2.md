# Console V2 M6 — Evidence data binding matrix

## Binding path

```text
GET /api/v1/evidence/{status,events,batches,pending}
        ↓
src/api/evidence.ts
        ↓
anchor receipt normalization
        ↓
src/view-models/evidence.ts
        ↓
EvidencePage.vue
```

## Accepted read surfaces

| Surface | Backend field | UI use | Authority / boundary |
| --- | --- | --- | --- |
| Status | `total_events`, `pending_anchor`, `anchored`, `total_batches`, `last_anchor_time` | KPI and lifecycle totals | backend status summary; event-row anchor counts are independently normalized |
| Chain observation | `chain_connected`, `chain_connected_status` | Chain read badge | current RPC observation only |
| Event list | `evidence_id`, `event_type`, entity fields, hashes, `anchor_status`, `tx_hash`, `block_number` | records table and selected facts | returned evidence event rows |
| Batch list | `batch_id`, `event_count`, `merkle_root`, `tx_hash`, `block_number`, `status` | batch registry | returned evidence batches |
| Pending list | `/evidence/pending` event rows | read contract coverage | no mutation or retry action |

## Truth rules

- `ANCHORED` is shown only when `anchor_status=ANCHORED`, `tx_hash` is non-empty, and `block_number > 0`.
- `anchor_status=ANCHORED` with a transaction hash but no positive block number becomes `PENDING_RECEIPT`.
- `anchor_status=ANCHORED` with neither receipt field becomes `BATCHED`.
- A transaction hash alone is never treated as an anchor receipt.
- Event-to-batch linkage and proof path are not present in the accepted event response. The UI displays `PROOF NOT_AVAILABLE` and never fabricates a Merkle path.
- Settlement is not projected from an event, batch, or transaction hash; the lifecycle step remains `—`.
- `?fixture=1` is a development-only browser QA fixture. Production API failure stays `UNAVAILABLE`.

## Explicitly not bound in M6

The Evidence page does not call POST anchor, batch-anchor, recovery, chain verification, tamper check, proof verification, or any other mutation endpoint. It also does not claim an incident link, threat score, confirmation count, or event-to-batch proof association without an accepted read field.
