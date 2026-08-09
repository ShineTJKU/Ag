# AegisDrive

AegisDrive is the formal project name. SafeRoadChain is retained only in migration references.

The active design keeps two cores:
1. Vehicle Information Gateway security logic
2. Blockchain trust infrastructure for identity, authorization, OTA, DigitalKey, V2X, and evidence

## Repository Layout

Keep the repository root reserved for entry-point documentation, package
manifests, workspace configuration, and top-level run scripts.

- `apps/`: cloud/control-plane applications and services.
- `cockpit-runtime/`: local cockpit, C++ gateway, and simulator runtime bundle.
- `configs/`: environment and chain configuration.
- `contracts/`: Solidity contracts, deployment scripts, and contract artifacts.
- `docs/`: architecture, deployment, testing, security, and report archives.
- `infra/`: Docker, Kubernetes, Besu, and deployment infrastructure.
- `packages/`: shared libraries and reference packages.
- `scripts/`: build, verification, packaging, operational scripts, and
  `scripts/entrypoints/` launch wrappers.
- `tests/`: repository-level tests.
- `artifacts/`: local build output, runtime state, logs, generated reports, and
  screenshots.
- `archive/`: historical source snapshots, backups, and release snapshots.
- `references/`: third-party or visual reference material that is useful for
  design and comparison but is not runtime source.
- `.workspace/`: local tool state for coding assistants and IDE helpers.

Older root-level reports and one-off verification files have been moved to
`docs/reports/root-archive/` and `scripts/verification/root-archive/`. See
`docs/reports/root-archive/README.md` for the archive map and
`docs/PROJECT_STRUCTURE.md` for the full placement guide.

Project management now lives in `docs/project-management/`. Start with
`docs/project-management/STATUS.md` for current blockers, roadmap, backlog, and
risk tracking.

## Production Security Path (Python-free)

AegisDrive production security path is Python-free: Digital Key, V2X, OTA,
Evidence, Anchor, Command and Telemetry are handled by Go workers
(`apps/cloud-workers-go`) and the local C++ Gateway
(`cockpit-runtime/gateway-cpp`).

Local cockpit, gateway, and vehicle simulation code is intentionally isolated in
`cockpit-runtime/` so it does not sit beside cloud/control-plane applications in
`apps/`.

Python `cockpit-runtime/vehicle-simulator` is optional demo/testbench only — it
is a scenario feeder, not a core security service, and is excluded from the default
`docker compose up` (use `--profile demo` to launch it). Python `packages/v2x`
and `packages/digital-key` are reference / golden-test sources, not runtime
dependencies. See `docs/architecture/aegisdrive_v2x_trust_runtime_boundary.md`
and `docs/architecture/aegisdrive_protocol_contract_v1.md` for the full
runtime boundary and protocol contract.
