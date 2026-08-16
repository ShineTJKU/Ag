# Findings (Runtime V1 scope)

## P0 (must be 0)

OPEN P0 = 0

## P1 (must be 0)

OPEN P1 = 0

## P2 (technical debt — non-blocking, recorded)

1. P2_PROJECTION_INGEST_TOPICS: projection-worker Besu ingest router does not
   recognise the RoleGranted topic (0x2f8788...) emitted by role grants on the
   V1 chain, so those events are not projected to chain_event_inbox. The
   governance_subject_projection materializer (30s) works and the /api/v2
   governance read model serves (1 row). Fix later: extend the registry router
   topic map. Not a data-loss issue (anchoring/readback unaffected).
2. P2_WORKER_MINIDDL: anchor-worker applies a self-managed ALTER TABLE
   (ADD COLUMN updated_at) at startup — worker-performed DDL is outside the
   migration job. Idempotent and additive; consider moving into a migration.
3. P2_LIVE_SIGNER: the live runtime's signer (0x7e42dee4...) has no
   ANCHOR_WRITER_ROLE on the canonical deployment-A contracts; cutover needs
   the owner decision documented in CONTROLLED_CUTOVER_PLAN.md (option A/B).
4. P2_DOCKER_PROXY: Docker Desktop injects an unusable HTTP proxy into
   containers; Runtime V1 sets NO_PROXY for internal services. Documented in
   compose + runbook.
