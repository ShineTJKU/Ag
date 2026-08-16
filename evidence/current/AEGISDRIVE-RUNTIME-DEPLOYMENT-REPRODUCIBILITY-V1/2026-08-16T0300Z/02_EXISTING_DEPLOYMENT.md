# Existing-Deployment Scenario Evidence (read-only, live canonical chain)

Date: 2026-08-16 · V1 code (aegisdrive-cloud-api-go:v1-501fde37) pointed at the
LIVE canonical chain (RPC host.docker.internal:8545, chain 20261209 /
genesis 0xd39b74dc) with the LIVE canonical manifest (deploy/contracts/
deployment-manifest.json, deployment-A 0xcc918b... set). DB = isolated V1 db
(no live DB access). This is the EXISTING-UPGRADE gate: the new code must
accept the existing chain + contracts WITHOUT reset/redeploy.

## Result

- /ready: ready=true, contracts=15, genesis=0xd39b74dc...
- /api/v1/chain/contracts: 15/15 code_verified=true, source=manifest
- Addresses served are the CANONICAL deployment-A set (0xcc918b885bc108f83a80ddcc0265d52974e62535 ...) —
  NOT the old 10-address set the pre-V1 live process served.
- No chain reset, no contract redeploy, no DB writes (isolated DB).

## Significance

This closes RUNTIME-CONFIG-01: the pre-V1 live API exposed 10 old addresses
because the process loaded an old manifest and the static 10-name contract set.
The V1 code loads the canonical manifest, requires the exact 15-contract set,
verifies chain identity fail-closed, and serves exactly the canonical inventory.

## Cross-check: wrong-instance rejection

The same V1 code pointed at the LIVE chain with the V1-instance manifest is
BLOCKED (CONTRACT_CODE_MISSING for all 15) — a process can never silently run
against the wrong chain instance even when chain_id + genesis match.
