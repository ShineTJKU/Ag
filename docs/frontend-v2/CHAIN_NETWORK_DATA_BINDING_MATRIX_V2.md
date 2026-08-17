# Console V2 M7 — Chain / Network data binding matrix

## Binding path

```text
GET /api/v1/chain/status
GET /api/v1/chain/block/latest
GET /api/v1/besu/network
GET /api/v1/chain/peers
GET /api/v1/besu/validators
GET /api/v1/chain/contracts
        ↓
src/api/chain.ts
        ↓
src/view-models/chain.ts
        ↓
ChainNetworkPage.vue
```

## Bound surfaces

| Surface | Source | UI representation | Truth boundary |
| --- | --- | --- | --- |
| Chain identity | `chain/status` + `besu/network` | chain id, network id, mode, protocol, consensus | current read snapshot |
| Latest block | `chain/block/latest` | height, hash, parent, tx count, gas, miner, observed time | latest block only |
| Validators | `besu/validators` | returned validator addresses and backend status | no rows are synthesized |
| Peer observation | `chain/peers` | peer count and `peers_available` | count is separate from identity, latency, region, and edges |
| Contract registry | `chain/contracts` | manifest rows and code/runtime verification fields | source and `UNKNOWN` values are preserved |

## Truth rules

- Peer identities are displayed only when the response says `peers_available=true` and returns peer rows. A peer count never becomes a peer list.
- No geographic topology, coordinates, latency, regional health, or graph edges are claimed; the accepted chain peer response does not provide them.
- `Block height` is the latest observed block. `Latest block tx` is not throughput.
- Throughput and recent history remain `NOT_AVAILABLE`; the accepted read contract does not expose a time-series or block-list endpoint.
- Contract verification is shown per returned row. `UNKNOWN` is not upgraded to healthy.
- The page is read-only. It does not call permissioning proposals, governance mutations, transaction submission, or contract actions.
- `?fixture=1` is development-only browser QA data and is never a production fallback.

## Intentionally excluded

`GET /api/v1/chain/metrics/summary` is not used for UI claims because its current backend implementation derives a fallback average block time and exposes a field named `total_tx` from block height. M7 does not present those values as observed throughput or history.
