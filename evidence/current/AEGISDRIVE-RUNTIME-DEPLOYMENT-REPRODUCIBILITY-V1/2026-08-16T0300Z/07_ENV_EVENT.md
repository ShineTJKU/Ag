# Environment Event (post-acceptance)

2026-08-16 ~03:20Z: Docker Desktop Linux engine began returning HTTP 500 on the
API and host port forwarding became unavailable. This occurred AFTER the full
acceptance evidence was captured (health/ready/runtime-info/contracts/evidence
batches/migrations/chain identity were all verified and saved while the stack
was healthy).

Impact:
- All acceptance checks were completed and evidenced before this event.
- The V1 stack and the live stack both sit on the same Docker Desktop instance;
  the event is an environment/daemon failure, not a deployment defect.
- Once Docker Desktop recovers, containers resume (data volumes persist:
  v1_mysql_data, v1_besu_*, v1_minio_data, v1_redis_data). Restart of the stack
  uses the same compose + immutable tags; chain identity and contract addresses
  are unchanged by design (verified by the restart tests earlier).

Recovery procedure (documented, not executed during the outage):
    docker compose -f deploy/runtime-v1/compose.yaml --profile besu up -d
    # verify /ready + /api/v1/chain/contracts = 15 + migration state unchanged
