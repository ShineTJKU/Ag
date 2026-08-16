# AegisDrive Chain Data Troubleshooting (Runtime V1)

Task: AEGISDRIVE-RUNTIME-DEPLOYMENT-REPRODUCIBILITY-V1 · 2026-08-16

Fixed diagnosis order when ANY of these symptoms appear:
- "chain has data but API returns nothing"
- "contract seems to have disappeared"
- "/api/v1/chain/contracts count is wrong"
- "address has code but API still fails"

## HARD RULE: NEVER redeploy-first

READ FAILURE MUST NOT AUTO-TRIGGER CONTRACT REDEPLOYMENT. Historical
multi-round deployments only make identity confusion worse. The canonical
manifest is frozen; if the canonical contract is missing on-chain, the
deployment itself is broken and requires a controlled DEPLOYMENT CHANGE,
not an ad-hoc redeploy.

## Fixed diagnosis sequence

| step | check | how | pass criteria |
|------|-------|-----|--------------|
| 1 | runtime build identity | GET /runtime/info -> build.git_commit, image identity | matches the accepted commit + immutable tag |
| 2 | runtime config digest | GET /runtime/info -> config_digest | matches the deployment baseline config digest |
| 3 | RPC endpoint | the endpoint the process actually uses (BESU_RPC_URL / CHAIN_RPC_URL in /runtime/info) | reachable, returns eth_chainId |
| 4 | chain_id | eth_chainId | 0x1352959 (20261209) |
| 5 | genesis | eth_getBlockByNumber(0x0).hash | 0xd39b74dc6d5a6041c9afd68a213194c4edaf2b223e23bb01055bc03eb5740ddf |
| 6 | canonical manifest digest | /runtime/info -> chain_instance.genesis_hash + contract_count | genesis match + contract_count = 15 |
| 7 | expected contract address | manifest contract_address for the logical contract | non-zero, matches configs/chain file |
| 8 | eth_getCode | eth_getCode(address,'latest') | non-empty (not 0x) |
| 9 | direct contract read/log | eth_call / eth_getLogs against the canonical address | returns expected data |
| 10 | worker checkpoint | projection_cursor / chain_event_inbox for the domain | cursor at/near latest block, not stale |
| 11 | DB projection freshness | read model updated_at / last_processed_block | fresh |
| 12 | API result | GET the API endpoint | consistent with the direct read |

Only when steps 8-9 show the canonical contract truly missing on-chain does
the deployment require the explicit deploy-contracts phase (a DEPLOYMENT
CHANGE), never a silent auto-redeploy.

## Symptom -> first suspects

| symptom | first suspects (in order) |
|---------|---------------------------|
| API returns empty array for chain-backed data | wrong RPC endpoint (3), wrong chain (4-5), wrong manifest loaded (6), stale projection (10-11) |
| contract count = 10 instead of 15 | process loaded an old manifest / old binary (1, 2, 6) — the static 10-contract set was the pre-V1 root cause |
| address has code but API NOT_FOUND | wrong address source (6, 7), wrong ABI, event filter range, stale DB cache (10, 11) |
| reads fail after restart | identity drift: config digest (2), manifest path, worker checkpoint lost (10) |
| "contract fell off" after rebuild | image rebuilt from a different commit (1), manifest not mounted (6) |

## Never do

- Do NOT redeploy contracts on a read failure.
- Do NOT switch RPC endpoints "until one works" (8545 -> 8555 probing).
- Do NOT hand-copy contract addresses into env.
- Do NOT accept "blockchain occasionally unreadable" — locate the exact step.
- Do NOT write "contract missing" when the real answer is "wrong manifest/address".
