# Restart Stability Evidence (Runtime V1)

| restart action | result |
|----------------|--------|
| cloud-api --force-recreate | ready=true, contracts=15, genesis 0xd39b74dc, schema_migrations unchanged (105 rows / max 115) |
| all workers --force-recreate | up, still processing |
| one Besu validator restart | chain continues (genesis unchanged) |
| all 4 validators + RPC restart | genesis 0xd39b74dc unchanged, latest block advancing (0x278 -> 0x2be), cloud-api ready=true, 6 anchored batches still readable via API |

Migrations: BEFORE restart rows=105 max=115; AFTER restart rows=105 max=115 — NO CHANGE
(verify-only application containers never mutate schema_migrations).

Contracts: anchor registry address identical before/after (0x43eb... on the V1
instance; 0xcc918b... canonical set on the live-chain existing deployment).
