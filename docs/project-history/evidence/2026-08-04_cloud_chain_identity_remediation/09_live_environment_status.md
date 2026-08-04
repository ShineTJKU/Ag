# 09_live_environment_status.md
- Besu RPC 127.0.0.1:8545: UNREACHABLE (chain not running)
- Docker daemon: NOT running
- MinIO 9000/9001: NOT listening
- MySQL 3306: LISTENING (native mysqld), credentials unknown -> read-only probe declined
- cloud-api/gateway/simulator: NOT listening
- Consequence: live enrollment E2E, on-chain registerEntity, receipt polling, migration execution -> BLOCKED
- Unit tests (hermetic + source guards) executed and passing; no mock results reported as live PASS
