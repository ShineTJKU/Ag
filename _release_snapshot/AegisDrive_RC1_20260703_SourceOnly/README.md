# AegisDrive

AegisDrive is the formal project name. SafeRoadChain is retained only in migration references.

The active design keeps two cores:
1. Vehicle Information Gateway security logic
2. Blockchain trust infrastructure for identity, authorization, OTA, DigitalKey, V2X, and evidence

## Production Security Path (Python-free)

AegisDrive production security path is Python-free: Digital Key, V2X, OTA,
Evidence, Anchor, Command and Telemetry are handled by Go workers
(`apps/cloud-workers-go`) and the C++ Gateway (`apps/gateway-cpp`).

Python `vehicle-simulator` is optional demo/testbench only — it is a scenario
feeder, not a core security service, and is excluded from the default
`docker compose up` (use `--profile demo` to launch it). Python `packages/v2x`
and `packages/digital-key` are reference / golden-test sources, not runtime
dependencies. See `docs/architecture/aegisdrive_v2x_trust_runtime_boundary.md`
and `docs/architecture/aegisdrive_protocol_contract_v1.md` for the full
runtime boundary and protocol contract.
